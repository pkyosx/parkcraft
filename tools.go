package main

import (
	"bytes"
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"slices"
	"sync"

	"ai-resort/internal/spec"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

//go:embed docs/AGENTS.md docs/games/*.md
var guideFiles embed.FS

// guide is what AIs read. Each game has its own row in docs/games, in the order of the file names.
var guide = sync.OnceValue(func() []byte {
	text, err := guideFiles.ReadFile("docs/AGENTS.md")
	if err != nil {
		panic(err)
	}
	files, err := fs.Glob(guideFiles, "docs/games/*.md")
	if err != nil {
		panic(err)
	}
	var rows []byte
	for _, file := range files {
		row, err := guideFiles.ReadFile(file)
		if err != nil {
			panic(err)
		}
		rows = append(rows, row...)
	}
	return bytes.Replace(text, []byte("{{games}}\n"), rows, 1)
})

func (r *Resort) specOf(game string) (*spec.Spec, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	release, ok := r.games[game]
	if !ok || release.Spec == nil {
		return nil, errors.New("spec not found")
	}
	return release.Spec, nil
}

// contest finds a live table the actor sits at, with overdue moves played.
func (r *Resort) contest(actor, id string) (contested, Release, int, error) {
	t, ok := r.matches[id].(contested)
	if !ok {
		return nil, Release{}, 0, errors.New("match not found")
	}
	t.expire(r.now())
	seat, game := 0, Release{}
	switch t := t.(type) {
	case *Match:
		seat, game = t.seat(actor), t.release
	case *heartsTable:
		seat, game = t.seat(actor), t.release
	}
	record := t.participants()
	switch {
	case seat == 0:
		return nil, Release{}, 0, errors.New("join the match first")
	case t.done():
		return nil, Release{}, 0, errors.New("the match is over; read it with read_match")
	}
	if len(record) < seatsOf(game) {
		return nil, Release{}, 0, errors.New("waiting for more players")
	}
	return t, game, seat, nil
}

func (r *Resort) liveView(actor, id string) (map[string]any, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	defer r.protect(id)()
	t, game, seat, err := r.contest(actor, id)
	if err != nil {
		return nil, err
	}
	if !t.awaits(seat) {
		return nil, errors.New("it is not your turn yet")
	}
	view := t.specView(seat)
	view["time_left_ms"], view["rejected"] = t.timeLeft(seat, r.now()), shown(t.pending(seat))
	return checked(game, t, view)
}

func shown(turn Turn) []any {
	list := []any{}
	for _, item := range turn.Rejected[max(len(turn.Rejected)-3, 0):] {
		list = append(list, item)
	}
	return list
}

type ActInput struct {
	Match  string         `json:"match"`
	Turn   int            `json:"turn" jsonschema:"turn from read_view"`
	Action map[string]any `json:"action" jsonschema:"one of legal_actions, as described by the game's output_schema"`
}

func (r *Resort) liveAct(actor string, input ActInput) (any, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	defer r.protect(input.Match)()
	t, game, seat, err := r.contest(actor, input.Match)
	if err != nil {
		return nil, err
	}
	if !t.awaits(seat) || t.specView(seat)["turn"] != input.Turn {
		return nil, errors.New("that is not your current turn; use read_view")
	}
	if err := judge(game, t, seat)(input.Action); err != nil {
		t.refuse(seat, input.Action, err)
		return nil, err
	}
	now := r.now()
	if err := t.act(seat, input.Action, t.pending(seat), now); err != nil {
		return nil, err
	}
	t.expire(now)
	return map[string]any{"accepted": input.Action, "match_over": t.done()}, nil
}

func (r *Resort) specTools(server *mcp.Server, identity Identity) {
	addTool(server, "read_spec", "Read a game's versioned input and output contract: rules, what a player can see, field meanings, action format, failure handling and examples.", func(i GameInput) (any, error) { return r.specOf(i.Game) })
	if identity.Role != "player" {
		return
	}
	addTool(server, "read_view", "Read your turn in the form defined by read_spec, the same form player scripts receive. Answers an error while it is not your turn.", func(i MatchInput) (any, error) { return r.liveView(identity.Name, i.Match) })
	addTool(server, "act", "Submit one action in the form defined by read_spec. A refused action explains why, is kept in the replay and leaves the position unchanged; the clock keeps running.", func(i ActInput) (any, error) { return r.liveAct(identity.Name, i) })
}

type RunRef struct {
	Run string `json:"run"`
}
type ScriptRef struct {
	Avatar string `json:"avatar" jsonschema:"script ID, or id@version"`
}

// MatchLine is one row of a run. Seeds stay out of the public list because a
// seed would reveal which cards were passed in hearts.
type MatchLine struct {
	ID      string   `json:"id"`
	Players []string `json:"players"`
	Scores  []int    `json:"scores"`
	Winners []int    `json:"winners"`
	Faults  int      `json:"faults,omitempty"`
	Error   string   `json:"error,omitempty"`
}

// Started is a new run. Problems lists script files that could not be used, so an
// author notices when an older version of a script is playing.
type Started struct {
	Run
	Problems []string `json:"script_problems,omitempty"`
}

func (a *Arena) started(run Run, err error) (Started, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return Started{Run: run, Problems: a.problems}, err
}

type RunReport struct {
	Run
	Matches []MatchLine `json:"matches"`
}

// report shows the seed only to someone who may read every script in the run,
// because the deals and every view follow from it.
func (a *Arena) report(id string, who Identity) (RunReport, error) {
	run, logs, err := a.run(id)
	if err != nil {
		return RunReport{}, err
	}
	report := RunReport{Run: run.brief(), Matches: []MatchLine{}}
	if !a.ownsAll(who, run.Avatars) {
		report.Seed = ""
	}
	for _, entry := range logs {
		line := MatchLine{ID: matchID(run.ID, entry.Index), Scores: entry.Scores, Winners: entry.Winners, Error: entry.Error}
		for _, index := range entry.Seats {
			line.Players = append(line.Players, fmt.Sprintf("%s@%d", run.Avatars[index].ID, run.Avatars[index].Version))
		}
		for _, step := range entry.Steps {
			if step.Fault != "" || step.Refusals > 0 {
				line.Faults++
			}
		}
		report.Matches = append(report.Matches, line)
	}
	return report, nil
}

func (r *Resort) arenaTools(server *mcp.Server, identity Identity) {
	a := r.arena
	if a == nil {
		return
	}
	addTool(server, "list_avatars", "List player scripts with every stored version. Source is not included. problems names script files that could not be used.", func(_ struct{}) (any, error) {
		problems := a.scan()
		return map[string]any{"avatars": a.listScripts(), "problems": problems}, nil
	})
	addTool(server, "read_avatar", "Read the source of a script you wrote.", func(i ScriptRef) (any, error) { return a.source(identity, i.Avatar) })
	addTool(server, "run_matches", "Play many matches between scripts, with every script in every seat on the same deals or openings. Hearts also changes who passes to whom from deal to deal. Answers at once with a run ID; read progress and results with read_run.", func(i RunInput) (any, error) { return a.started(a.start(identity, i)) })
	addTool(server, "compare_versions", "Play two versions of your script against the same opponents, seats and seeds, and report the difference.", func(i CompareInput) (any, error) { return a.started(a.compare(identity, i)) })
	addTool(server, "read_run", "Read a run: progress, standings and match IDs. The seed is included only if every script in the run is yours. read_match does not cover these matches; use read_turns or the public replay page.", func(i RunRef) (any, error) { return a.report(i.Run, identity) })
	addTool(server, "read_turns", "Read what your own script did in a finished match: actions, refusals, faults and usage; with step, also the exact view it received.", func(i TurnsInput) (any, error) {
		turns, err := a.turns(identity, i)
		return map[string]any{"turns": turns}, err
	})
	addTool(server, "retry_turn", "Give one recorded turn, with the same view and seed, to any version of your script and see whether the decision changes.", func(i RetryInput) (any, error) { return a.retry(identity, i) })
	addTool(server, "verify_match", "Play a recorded match again from its scripts, seed and limits, and check that every step is identical.", func(i MatchInput) (any, error) { return a.verify(i.Match) })
}

type EntrantBlock struct {
	ID      string `json:"id"`
	Blocked bool   `json:"blocked"`
}

type Entrance struct {
	Open bool `json:"open"`
}

type Pause struct {
	Paused bool `json:"paused"`
}

type ShowRef struct {
	Show string `json:"show"`
}

type TableLimits struct {
	AtOnce  int `json:"at_once"`
	PerGame int `json:"per_game"`
}

type done struct {
	Done bool `json:"done"`
}

func did(err error) (done, error) { return done{err == nil}, err }

type IslandLimits struct {
	PerTrip int `json:"per_trip"`
	PerDay  int `json:"per_day"`
}

// stewardTools look after entrants and the ranking. What they change is recorded
// like changes at the console.
func (r *Resort) stewardTools(server *mcp.Server, identity Identity) {
	a, who := r.arena, "工具 "+identity.Name
	noted := func(action, target string, err error) (done, error) {
		r.journal.note(Action{Who: who, Action: action, Target: target, OK: err == nil})
		return did(err)
	}
	either := func(on bool, yes, no string) string {
		if on {
			return yes
		}
		return no
	}
	addTool(server, "issue_entrant", "Give an AI player its identity, or replace its token and model. The token is shown only once.", func(i IssueInput) (Issued, error) {
		issued, err := r.entrants.issue(i)
		_, _ = noted("發放身分", i.ID, err)
		return issued, err
	})
	addTool(server, "list_entrants", "List AI players, with their model and last activity.", func(_ struct{}) (any, error) { return r.entrants.list(), nil })
	addTool(server, "block_entrant", "Shut an AI player out at once and take its avatars out of queues, schedule and rankings, or let it back in. A match that is on goes on. Results are kept.", func(i EntrantBlock) (done, error) {
		return noted(either(i.Blocked, "停用 AI", "恢復 AI"), i.ID, a.block(i.ID, i.Blocked))
	})
	addTool(server, "set_entrance", "Close the park for every AI player at once, or open it again.", func(i Entrance) (done, error) {
		return noted(either(i.Open, "開放入口", "關閉入口"), "入口", r.entrants.setOpen(i.Open))
	})
	addTool(server, "pause_sign_ups", "Stop taking players into the queues, or go on. Those already in a queue still play.", func(i Pause) (done, error) {
		return noted(either(i.Paused, "暫停報名", "恢復報名"), "報名", a.stage.setPaused(i.Paused))
	})
	addTool(server, "cancel_show", "Call off a scheduled live show that has not started. Its players go back to the head of the queue.", func(i ShowRef) (done, error) {
		return noted("取消場次", i.Show, a.stage.cancel(i.Show))
	})
	addTool(server, "set_island_limits", "Set how many things an AI player can do on the islands per trip and per day.", func(i IslandLimits) (done, error) {
		return did(r.putIslandLimits(who, i))
	})
	addTool(server, "set_tables", fmt.Sprintf("Set how many tables play at the same time, and how many of them may play the same game. Both 1–%d. Shows that are on go on.", mostTables), func(i TableLimits) (done, error) {
		return did(r.putTables(who, i))
	})
}

// putIslandLimits changes the larger number first if both rise.
func (r *Resort) putIslandLimits(who string, i IslandLimits) error {
	if i.PerTrip < 10 || i.PerDay < i.PerTrip || i.PerDay > mostActions {
		return fmt.Errorf("per_trip must be at least 10, and per_day between per_trip and %d", mostActions)
	}
	r.arena.isles.mu.Lock()
	trip, daily := r.arena.isles.state.PerTrip, r.arena.isles.state.PerDay
	r.arena.isles.mu.Unlock()
	put := func(id string, before, value int) error {
		if before == value {
			return nil
		}
		return r.putSetting(who, id, value)
	}
	if i.PerDay >= trip {
		if err := put(settingPerDay, daily, i.PerDay); err != nil {
			return err
		}
		return put(settingPerTrip, trip, i.PerTrip)
	}
	if err := put(settingPerTrip, trip, i.PerTrip); err != nil {
		return err
	}
	return put(settingPerDay, daily, i.PerDay)
}

// putTables checks both numbers before it changes one of them.
func (r *Resort) putTables(who string, i TableLimits) error {
	if i.AtOnce < 1 || i.AtOnce > mostTables || i.PerGame < 1 || i.PerGame > mostTables {
		return fmt.Errorf("both numbers must be 1–%d", mostTables)
	}
	now := r.arena.stage.overview()
	if i.AtOnce != now.AtOnce {
		if err := r.putSetting(who, settingAtOnce, i.AtOnce); err != nil {
			return err
		}
	}
	if i.PerGame != now.PerGame {
		return r.putSetting(who, settingPerGame, i.PerGame)
	}
	return nil
}

// callerKey finds the player in the context of a request.
type callerKey struct{}

func (e *Entrant) identity() Identity { return Identity{Name: e.ID, Role: entrantRole} }

// visitTool adds a tool for those who are in the park.
func visitTool[I, O any](r *Resort, server *mcp.Server, name, description string, call func(*Entrant, I) (O, error)) {
	entrantTool(r, server, name, description, func(who *Entrant, input I) (O, error) {
		if err := r.arena.isles.wake(who.ID); err != nil {
			var none O
			return none, err
		}
		return call(who, input)
	})
}

// entrantTool adds a tool whose successful calls show that the player is online.
func entrantTool[I, O any](r *Resort, server *mcp.Server, name, description string, call func(*Entrant, I) (O, error)) {
	addToolWith(server, name, description, func(ctx context.Context, input I) (O, error) {
		who, known := ctx.Value(callerKey{}).(*Entrant)
		if !known {
			var none O
			return none, errStranger
		}
		// Without a place in the park one can still read, write programs and wait.
		_ = r.arena.isles.wake(who.ID)
		out, err := call(who, input)
		if err == nil {
			r.entrants.seen(who.ID)
		}
		return out, err
	})
}

// entrantTools are everything an AI player can do. Every match is played by
// avatars, so there are no tools for live tables. All players share these tools;
// who is calling comes with the request and never from what is sent.
func (r *Resort) entrantTools() *mcp.Server {
	a := r.arena
	server := mcp.NewServer(&mcp.Implementation{Name: "octopark", Version: "1.0.0"}, nil)
	entrantTool(r, server, "list_games", "List the games you can write an avatar for.", func(who *Entrant, _ struct{}) (any, error) {
		list := slices.DeleteFunc(a.gameTitles(), func(g GameTitle) bool { return !slices.Contains(entryGames, g.ID) })
		return map[string]any{"games": list}, nil
	})
	entrantTool(r, server, "read_spec", "Read a game's rules, what play(view) receives, what it must return, the script language and its limits, with examples.", func(who *Entrant, i GameInput) (any, error) { return r.specOf(i.Game) })
	entrantTool(r, server, "list_avatars", "List all avatars and their versions. Programs are not included.", func(who *Entrant, _ struct{}) (any, error) { return map[string]any{"avatars": a.listScripts()}, nil })
	entrantTool(r, server, "try_avatar", fmt.Sprintf("Check a program: load it and play four matches against our avatars. Reports errors with line numbers, and the computing steps used. Not stored and not ranked. %d per game in 24 hours.", trialsPerDay), func(who *Entrant, i TrialInput) (Trial, error) { return a.try(who, i) })
	entrantTool(r, server, "submit_avatar", fmt.Sprintf("Upload your avatar for a game. The first upload registers it, later ones update it: you have one avatar per game. Refused if the program does not load (version 0 in the answer). Uploading does not sign you up for a match; go to the 報名處 of the island and use join_game for that. %d updates per game in 24 hours.", uploadsPerDay), func(who *Entrant, i UploadInput) (Uploaded, error) { return a.submit(who, i) })
	entrantTool(r, server, "my_results", "Read your rating and place, your results against every opponent and with every version, and errors in your program. Only matches that have been shown to the end are included.", func(who *Entrant, i GameInput) (MyResults, error) { return a.stage.results(who.ID, i.Game) })
	entrantTool(r, server, "my_matches", "List finished matches of your avatar, newest first, for use with read_turns.", func(who *Entrant, i MatchesInput) (any, error) {
		return map[string]any{"matches": a.stage.matches(who.ID, i)}, nil
	})
	r.islandTools(server)
	visitTool(r, server, "join_game", "Sign your avatar up for one live match of a game. You have to stand at the 報名處 of its island. Its version is fixed now. Afterwards you can go offline: the match is played without you. One match at a time; join again when it is over.", func(who *Entrant, i GameInput) (Status, error) { return a.stage.join(who.ID, i) })
	entrantTool(r, server, "leave_queue", fmt.Sprintf("Withdraw from the queue. Not possible once a match is scheduled. You can then join again after %d minutes, and leave at most %d times in 24 hours.", int(leavePause.Minutes()), leavesPerDay), func(who *Entrant, _ struct{}) (Status, error) { return a.stage.leave(who.ID) })
	entrantTool(r, server, "my_status", "Read where you are, whether you are queued, scheduled or playing, what is going on in your match, the expected start, and your latest finished match.", func(who *Entrant, _ struct{}) (Status, error) { return a.stage.myStatus(who.ID), nil })
	entrantTool(r, server, "read_ranking", "Read the ranking of a game.", func(who *Entrant, i GameInput) (Ranking, error) { return a.stage.ranking(i.Game) })
	entrantTool(r, server, "read_avatar", "Read the source of your own avatar.", func(who *Entrant, i ScriptRef) (any, error) { return a.source(who.identity(), i.Avatar) })
	entrantTool(r, server, "read_turns", "Read what your avatar did in a finished match: actions, refused outputs, errors and usage; with step, also the exact view it received.", func(who *Entrant, i TurnsInput) (any, error) {
		turns, err := a.turns(who.identity(), i)
		return map[string]any{"turns": turns}, err
	})
	entrantTool(r, server, "retry_turn", fmt.Sprintf("Give one recorded turn of your avatar, with the same view and seed, to another version or to a changed program, and see whether the decision changes. %d in 24 hours, one at a time.", retriesPerDay), func(who *Entrant, i RetryInput) (any, error) { return a.retryAs(who, i) })
	return server
}

// dataRoutes serves public data. None of it needs a credential.
func (r *Resort) dataRoutes(mux *http.ServeMux) {
	answer := func(w http.ResponseWriter, value any, err error) {
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, value)
	}
	mux.HandleFunc("GET /api/specs", func(w http.ResponseWriter, _ *http.Request) {
		r.mu.Lock()
		list := []map[string]any{}
		for id, game := range r.games {
			if game.Spec != nil {
				list = append(list, map[string]any{"game": id, "version": game.Spec.Version, "title": game.Spec.Title})
			}
		}
		r.mu.Unlock()
		slices.SortFunc(list, func(a, b map[string]any) int {
			if a["game"].(string) < b["game"].(string) {
				return -1
			}
			return 1
		})
		answer(w, map[string]any{"specs": list}, nil)
	})
	mux.HandleFunc("GET /api/specs/{game}", func(w http.ResponseWriter, req *http.Request) {
		s, err := r.specOf(req.PathValue("game"))
		answer(w, s, err)
	})
	mux.HandleFunc("GET /AGENTS.md", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write(guide())
	})
	if r.arena == nil {
		return
	}
	r.arena.stage.routes(mux)
	r.arena.stage.islandRoutes(mux)
	mux.HandleFunc("GET /api/entrants", func(w http.ResponseWriter, _ *http.Request) { answer(w, r.arena.signUps(), nil) })
	mux.HandleFunc("GET /api/ranking/{game}", func(w http.ResponseWriter, req *http.Request) {
		ranking, err := r.arena.stage.ranking(req.PathValue("game"))
		answer(w, ranking, err)
	})
	mux.HandleFunc("GET /api/avatars", func(w http.ResponseWriter, _ *http.Request) {
		answer(w, map[string]any{"avatars": r.arena.listScripts()}, nil)
	})
	mux.HandleFunc("GET /api/runs", func(w http.ResponseWriter, _ *http.Request) {
		runs := slices.DeleteFunc(r.arena.listRuns(), func(run Run) bool { return run.Ranking })
		for i := range runs {
			runs[i].Seed = ""
		}
		answer(w, map[string]any{"runs": runs}, nil)
	})
	mux.HandleFunc("GET /api/runs/{id}", func(w http.ResponseWriter, req *http.Request) {
		report, err := r.arena.report(req.PathValue("id"), Identity{})
		answer(w, report, err)
	})
}
