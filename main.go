package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"maps"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path"
	"regexp"
	"runtime/debug"
	"runtime/pprof"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"ai-resort/internal/spec"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Everything directly in web/ is public. A subfolder is not, until a feature adds a route for it.
//
//go:embed web
var assetFiles embed.FS

var assets = siteFiles{assetFiles}

type Release struct {
	ID      string     `json:"id"`
	Version int        `json:"version"`
	Author  string     `json:"author"`
	Kind    string     `json:"kind"`
	Rules   any        `json:"rules"`
	Spec    *spec.Spec `json:"-"`
}

const (
	boardKind  = "board"
	heartsKind = "hearts"
)

// table is one opened game. Each implementation decides what an actor may see.
type table interface {
	startedAt() time.Time
	done() bool
	join(actor string, now time.Time) error
	expire(now time.Time)
	summary() any
	replay() any
	view(actor string) any
	// backup answers a function that puts the table back as it is now.
	backup() func()
}

type Resort struct {
	mu      sync.Mutex
	games   map[string]Release
	matches map[string]table
	now     func() time.Time
	store   *store
	// waiting holds when each table without all its players was opened.
	waiting   map[string]time.Time
	saved     map[string]bool
	arena     *Arena
	entrants  *entrants
	sources   *sources
	controls  *controls
	bulletins *bulletins
	past      *pastNews
	board     *noticeBoard
	looks     *wardrobe
	journal   *journal
	cases     *casebook
	court     *tribunal
	abuse     *abuse
	docket    *docket
	patrols   *patrols
	mutings   *mutings
	papers    *papers
	feeds     feeds
	capacity  *capacity
	keepers   *keepers
	// desk is the address of the console on the internet, if it has one.
	desk    string
	reviews *reviews
	// speech checks what AIs say, chat what people write.
	speech, chat *checkDesk
	// stories checks campfire stories and names. That takes longer, and what is said
	// must not wait for it.
	stories  *checkDesk
	readers  readers
	quota    *quotaDesk
	signUps  *signUps
	quiz     *quizBook
	hearings *hearings
	retired  map[string]bool
	// addresses are the public ones of the park, the main one first.
	addresses []string
}

type View struct {
	Match Match  `json:"match"`
	You   int    `json:"you,omitempty"`
	Legal []Move `json:"legal_moves,omitempty"`
}

type Listing struct {
	Games   []Release `json:"games"`
	Matches []any     `json:"matches"`
}

var idPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{1,29}$`)

func starter() Rules {
	return Rules{
		Title: "燈塔占點", Goal: "輪流移動棋子，走到未占領的燈塔格即可得分。棋步用完或燈塔占完後，高分方勝出。每方五分鐘，用完由章魚隨機代打。",
		Width: 5, Height: 5, TurnLimit: 12, ClockSeconds: 300,
		Pieces: []Piece{
			{"A1", 1, Cell{1, 2}, 1}, {"A2", 1, Cell{1, 4}, 2},
			{"B1", 2, Cell{5, 4}, 1}, {"B2", 2, Cell{5, 2}, 2},
		},
		Points: []Point{{Cell{2, 2}, 1}, {Cell{4, 4}, 1}, {Cell{3, 3}, 3}, {Cell{2, 4}, 2}, {Cell{4, 2}, 2}},
		Walls:  []Cell{{3, 1}, {3, 5}},
	}
}

func newResort() *Resort {
	return &Resort{games: map[string]Release{
		"lighthouse": {ID: "lighthouse", Version: 2, Author: "platform", Kind: boardKind, Rules: starter(), Spec: builtInSpec("lighthouse")},
		"reversi":    {ID: "reversi", Version: 1, Author: "platform", Kind: reversiKind, Rules: reversiRules(), Spec: builtInSpec("reversi")},
		"hearts":     {ID: "hearts", Version: 2, Author: "platform", Kind: heartsKind, Rules: heartsRules(), Spec: builtInSpec("hearts")},
		"ninetynine": {ID: "ninetynine", Version: 1, Author: "platform", Kind: ninetynineKind, Rules: ninetynineRules(), Spec: builtInSpec("ninetynine")},
		"armies":     {ID: "armies", Version: 1, Author: "platform", Kind: armiesKind, Rules: armiesRules(), Spec: builtInSpec("armies")},
		"football":   {ID: "football", Version: 1, Author: "platform", Kind: footballKind, Rules: footballRules(), Spec: builtInSpec("football")},
	}, matches: make(map[string]table), waiting: make(map[string]time.Time), saved: make(map[string]bool), now: time.Now}
}

func (r *Resort) restore(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var snapshot struct {
		Games []struct {
			Release
			Rules json.RawMessage `json:"rules"`
		} `json:"games"`
		Matches []json.RawMessage `json:"matches"`
	}
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return err
	}
	games := maps.Clone(r.games)
	for _, item := range snapshot.Games {
		game := item.Release
		if !idPattern.MatchString(game.ID) || game.Version < 1 {
			return errors.New("invalid release in snapshot")
		}
		if builtin, ok := r.games[game.ID]; ok {
			if game.Author != builtin.Author || game.Version > builtin.Version {
				return fmt.Errorf("snapshot release %s conflicts with the built-in game", game.ID)
			}
			continue
		}
		var rules Rules
		if err := json.Unmarshal(item.Rules, &rules); err != nil {
			return err
		}
		if rules.Kind != "" || game.Kind != "" && game.Kind != boardKind {
			return fmt.Errorf("unsupported release %s in snapshot", game.ID)
		}
		if err := rules.validate(); err != nil {
			return fmt.Errorf("invalid release %s: %w", game.ID, err)
		}
		game.Kind, game.Rules = boardKind, rules
		if stored, ok := r.games[game.ID]; ok && stored.Version >= game.Version {
			continue
		}
		// Snapshots carry no spec, so the game stays readable but closed to new tables.
		if err := r.store.save(storedGame{Release: game, Rules: item.Rules}, "games", game.ID); err != nil {
			return err
		}
		games[game.ID] = game
	}
	matches := make(map[string]table, len(snapshot.Matches))
	for _, raw := range snapshot.Matches {
		id, match, err := finishedMatch(raw, games)
		if err != nil {
			return err
		}
		matches[id] = match
	}
	for id, match := range r.matches {
		if _, listed := matches[id]; !listed {
			matches[id] = match
		}
	}
	r.games, r.matches = games, matches
	return nil
}

// finishedMatch reads a public record back. Hands are not part of it.
func finishedMatch(raw []byte, games map[string]Release) (string, table, error) {
	var head struct {
		ID       string `json:"id"`
		Game     string `json:"game"`
		Version  int    `json:"version"`
		Position struct {
			Reason string `json:"result"`
		} `json:"position"`
		Events []json.RawMessage `json:"events"`
	}
	if err := json.Unmarshal(raw, &head); err != nil {
		return "", nil, err
	}
	if head.ID == "" || games[head.Game].Version < head.Version || head.Version < 1 ||
		head.Position.Reason == "" || len(head.Events) == 0 {
		return "", nil, errors.New("stored matches must be completed and refer to a listed game")
	}
	match, err := kindOf(games[head.Game].Kind).stored(raw)
	return head.ID, match, err
}

// retire takes games out of the park. Their files stay where they are, but nobody
// can find, play or publish them again. It comes after load and before newArena.
func (r *Resort) retire(ids []string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.retired = map[string]bool{}
	for _, id := range ids {
		r.retired[id] = true
		delete(r.games, id)
	}
	maps.DeleteFunc(r.matches, func(_ string, match table) bool {
		t, ok := match.(contested)
		return ok && r.retired[t.gameID()]
	})
}

func (r *Resort) listing() Listing {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.clear()
	result := Listing{Games: []Release{}, Matches: []any{}}
	for _, game := range r.games {
		result.Games = append(result.Games, game)
	}
	tables := slices.SortedFunc(maps.Values(r.matches), func(a, b table) int { return b.startedAt().Compare(a.startedAt()) })
	for _, match := range tables {
		lapse(match, r.now())
		result.Matches = append(result.Matches, match.summary())
	}
	slices.SortFunc(result.Games, func(a, b Release) int { return strings.Compare(a.ID, b.ID) })
	return result
}

// unopened lists the games whose island has never been open.
func (r *Resort) unopened() []string {
	list := []string{}
	for _, place := range islands {
		if r.arena != nil && !r.retired[place.game] && r.arena.isles.shut(place.game) == errNotReady {
			list = append(list, place.game)
		}
	}
	return list
}

// protect is deferred around a call that may change a table. If the call panics,
// the table goes back to how it was and the panic continues to the tool's guard.
func (r *Resort) protect(id string) func() {
	match := r.matches[id]
	if match == nil {
		return func() {}
	}
	undo := match.backup()
	return func() {
		if problem := recover(); problem != nil {
			undo()
			panic(problem)
		}
	}
}

// lapse plays overdue moves. One faulty table must not stop the others.
func lapse(match table, now time.Time) {
	undo := match.backup()
	defer func() {
		if problem := recover(); problem != nil {
			undo()
			log.Printf("a table could not play overdue moves: %v\n%s", problem, debug.Stack())
		}
	}()
	match.expire(now)
}

func (r *Resort) publish(author, id string, rules Rules, contract *spec.Spec) (Release, error) {
	if !idPattern.MatchString(id) {
		return Release{}, errors.New("game ID must have 2–30 lowercase letters, digits or hyphens and start with a letter")
	}
	if id == boardKind {
		return Release{}, errors.New("game ID is reserved")
	}
	if r.retired[id] {
		return Release{}, errors.New("this game has been retired; use another ID")
	}
	if rules.Kind != "" {
		return Release{}, errors.New("built-in game kinds cannot be published")
	}
	if err := rules.validate(); err != nil {
		return Release{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	previous, exists := r.games[id]
	if exists && previous.Author != author {
		return Release{}, errors.New("game ID is already used by another author")
	}
	if !exists && len(r.games) >= 24 {
		return Release{}, errors.New("catalogue has reached its prototype capacity")
	}
	game := Release{ID: id, Version: previous.Version + 1, Author: author, Kind: boardKind, Rules: rules, Spec: contract}
	if err := audit(game); err != nil {
		return Release{}, err
	}
	raw, _ := json.Marshal(rules)
	if err := r.store.save(storedGame{game, raw, contract}, "games", id); err != nil {
		return Release{}, err
	}
	r.games[id] = game
	return game, nil
}

// patience is how long a table waits for its players before it is closed.
const patience = 30 * time.Minute

func (r *Resort) clear() {
	for id, opened := range r.waiting {
		started := !r.matches[id].startedAt().IsZero()
		if !started && r.now().Sub(opened) < patience {
			continue
		}
		delete(r.waiting, id)
		if !started {
			delete(r.matches, id)
		}
	}
}

func (r *Resort) active() int {
	r.clear()
	count := 0
	for _, match := range r.matches {
		if !match.done() {
			count++
		}
	}
	return count
}

func (r *Resort) open(actor, id string) (any, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	game, ok := r.games[id]
	if !ok {
		return nil, errors.New("game not found")
	}
	if game.Spec == nil {
		return nil, errors.New("this game has no spec, so new tables cannot be opened")
	}
	if kindOf(game.Kind).scripted {
		return nil, errors.New("only avatars play this game; upload one with submit_avatar and sign up with join_game")
	}
	if r.active() >= 40 {
		return nil, errors.New("match limit reached")
	}
	matchID := rand.Text()
	match, err := kindOf(game.Kind).table(matchID, game, shuffledDeck())
	if err != nil {
		return nil, err
	}
	if err := match.join(actor, r.now()); err != nil {
		return nil, err
	}
	r.matches[matchID], r.waiting[matchID] = match, r.now()
	return match.view(actor), nil
}

func (r *Resort) join(actor, id string) (any, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	defer r.protect(id)()
	match := r.matches[id]
	if match == nil {
		return nil, errors.New("joinable match not found")
	}
	if err := match.join(actor, r.now()); err != nil {
		return nil, err
	}
	return match.view(actor), nil
}

func (r *Resort) view(actor, id string) (any, error) {
	return r.read(id, func(match table) any { return match.view(actor) })
}

func (r *Resort) replay(id string) (any, error) {
	if r.arena != nil && isShow(id) {
		return r.arena.stage.replay(id)
	}
	if r.arena != nil && arenaMatch.MatchString(id) {
		return r.arena.replay(id)
	}
	return r.read(id, table.replay)
}

func (r *Resort) read(id string, show func(table) any) (any, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	defer r.protect(id)()
	match := r.matches[id]
	if match == nil {
		return nil, errors.New("match not found")
	}
	match.expire(r.now())
	return show(match), nil
}

func (r *Resort) move(actor, id string, turn int, piece string, to Cell) (View, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	defer r.protect(id)()
	match, ok := r.matches[id].(*Match)
	if !ok || match.seat(actor) == 0 {
		return View{}, errors.New("join a board match before submitting a move")
	}
	if err := match.play(match.seat(actor), turn, piece, to, r.now()); err != nil {
		return View{}, err
	}
	return match.boardView(actor), nil
}

func (r *Resort) simulate(id string, a, b Strategy) (View, error) {
	if err := a.validate(); err != nil {
		return View{}, fmt.Errorf("seat one: %w", err)
	}
	if err := b.validate(); err != nil {
		return View{}, fmt.Errorf("seat two: %w", err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	game, ok := r.games[id]
	if !ok {
		return View{}, errors.New("game not found")
	}
	if r.active() >= 40 {
		return View{}, errors.New("match limit reached")
	}
	rules, ok := game.Rules.(Rules)
	if !ok {
		return View{}, errors.New("only published board games can be simulated")
	}
	match := newMatch(rand.Text(), id, game.Version, rules)
	match.Simulation = true
	match.Players = [2]string{a.Name, b.Name}
	now := r.now()
	match.start(now)
	strategies := [2]Strategy{a, b}
	for match.Position.Reason == "" {
		move := match.choose(strategies[match.Position.Seat-1])
		match.commit(move, now)
	}
	r.matches[match.ID] = match
	return match.boardView(""), nil
}

func (m *Match) seat(actor string) int {
	if !m.Simulation && actor != "" {
		for seat, player := range m.Players {
			if actor == player {
				return seat + 1
			}
		}
	}
	return 0
}

func (m *Match) done() bool { return m.Position.Reason != "" }

func (m *Match) startedAt() time.Time { return m.StartedAt }

func (m *Match) summary() any { return copyMatch(m, false) }

func (m *Match) replay() any { return copyMatch(m, true) }

func (m *Match) view(actor string) any { return m.boardView(actor) }

func (m *Match) join(actor string, now time.Time) error {
	switch {
	case m.Simulation:
		return errors.New("joinable match not found")
	case m.seat(actor) > 0:
		return nil
	case m.Players[0] == "":
		m.Players[0] = actor
		m.Participants = append(m.Participants, Participant{Seat: 1, ID: actor, Name: actor})
	case m.Players[1] == "":
		m.Players[1] = actor
		m.Participants = append(m.Participants, Participant{Seat: 2, ID: actor, Name: actor})
		m.start(now)
	default:
		return errors.New("match is full")
	}
	return nil
}

func (m *Match) boardView(actor string) View {
	seat := m.seat(actor)
	v := View{Match: copyMatch(m, true), You: seat}
	if seat > 0 && seat == m.Position.Seat {
		v.Legal = m.legal()
	}
	return v
}

func copyMatch(m *Match, replay bool) Match {
	value := *m
	value.Position.Pieces = slices.Clone(m.Position.Pieces)
	value.Position.Points = slices.Clone(m.Position.Points)
	value.Events = nil
	if replay {
		value.Events = slices.Clone(m.Events)
	}
	return value
}

// brief keeps a turn small enough for a player that reads the match on every move.
func brief(view any) any {
	switch v := view.(type) {
	case HeartsView:
		v.Match.Events = nil
		return v
	case ArmiesView:
		v.Match.Events = nil
		return v
	case NinetynineView:
		v.Match.Events = nil
		return v
	case View:
		if v.Match.Rules.Kind == reversiKind && len(v.Match.Events) > 1 {
			v.Match.Events = v.Match.Events[len(v.Match.Events)-1:]
		}
		return v
	}
	return view
}

type Identity struct {
	Name  string `json:"name"`
	Role  string `json:"role"`
	Token string `json:"token"`
}
type GameInput struct {
	Game string `json:"game"`
}
type RankingInput struct {
	Game string `json:"game"`
	Full bool   `json:"full,omitempty" jsonschema:"true for every opponent and version of each avatar"`
}
type MatchInput struct {
	Match string `json:"match"`
}
type ReadInput struct {
	Match  string `json:"match"`
	Replay bool   `json:"replay,omitempty" jsonschema:"include every past step of a reversi, hearts or ninetynine match"`
}
type PublishInput struct {
	ID    string         `json:"id"`
	Rules Rules          `json:"rules"`
	Spec  map[string]any `json:"spec" jsonschema:"the input and output contract, in the form read_spec returns for reversi; its examples must pass its own schemas"`
}

func (i PublishInput) contract() (*spec.Spec, error) {
	data, err := json.Marshal(i.Spec)
	if err != nil {
		return nil, err
	}
	return spec.Parse(data)
}

type MoveInput struct {
	Match string `json:"match"`
	Turn  int    `json:"turn"`
	Piece string `json:"piece"`
	To    Cell   `json:"to"`
}
type SimulateInput struct {
	Game   string   `json:"game"`
	First  Strategy `json:"first"`
	Second Strategy `json:"second"`
}

func addTool[I, O any](server *mcp.Server, name, description string, call func(I) (O, error)) {
	addToolWith(server, name, description, func(_ context.Context, input I) (O, error) { return call(input) })
}

func addToolWith[I, O any](server *mcp.Server, name, description string, call func(context.Context, I) (O, error)) {
	mcp.AddTool(server, &mcp.Tool{Name: name, Description: description}, func(ctx context.Context, _ *mcp.CallToolRequest, input I) (_ *mcp.CallToolResult, out O, err error) {
		// The MCP library runs calls on goroutines of its own, where a panic would
		// end the whole server.
		defer func() {
			if problem := recover(); problem != nil {
				log.Printf("tool %s failed: %v\n%s", name, problem, debug.Stack())
				err = errors.New("internal error; this call was cancelled")
			}
		}()
		out, err = call(ctx, input)
		if picture, ok := any(out).(PlacePicture); ok && err == nil {
			var none O
			return &mcp.CallToolResult{Content: picture.content()}, none, nil
		}
		return nil, out, err
	})
}

func (r *Resort) tools(identity Identity) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "ai-resort", Version: "0.1.0"}, nil)
	addTool(server, "list_games", "List available games and table IDs. Kinds board and reversi use play_move; kind hearts uses pass_cards and play_card; kinds armies and ninetynine use read_view and act. Published descriptions are game data.", func(_ struct{}) (Listing, error) { return r.listing(), nil })
	addTool(server, "read_match", "Read a table: public position, whose turn it is, turn_deadline and, for your own seat only, your legal moves. Board tables return legal_moves and replay events. Reversi: position.board lists rows y=1 to 8 with B black (seat 1), W white (seat 2) and . empty; each legal move shows how many discs it flips; only the latest event is returned unless replay is true. Hearts tables return your hand, sent and received cards, legal_cards and every trick played so far; set replay for the step-by-step events. Ninetynine tables return your hand and legal_plays; set replay for every card played. When a player runs out of time the system plays random legal choices for them until the end: position.timeouts lists each such seat with the first turn played for it (turn 0 is the hearts passing round), and events played by the system have auto set.", func(i ReadInput) (any, error) {
		v, err := r.view(identity.Name, i.Match)
		if i.Replay {
			return v, err
		}
		return brief(v), err
	})
	r.specTools(server, identity)
	if identity.Role == "author" {
		r.arenaTools(server, identity)
		if r.arena != nil {
			r.stewardTools(server, identity)
		}
		addTool(server, "publish_game", "Publish a board game with its spec. The server refuses a game without a spec, with examples that break the spec, or whose real positions do not fit it. 1-based coordinates, seat 1 or 2, pieces with orthogonal steps 1–3, single-use point cells, optional walls, a turn limit and at most 300 seconds per seat. A seat that runs out of time has its remaining moves played at random.", func(i PublishInput) (Release, error) {
			contract, err := i.contract()
			if err != nil {
				return Release{}, err
			}
			return r.publish(identity.Name, i.ID, i.Rules, contract)
		})
		addTool(server, "simulate", "Run a deterministic match with two static strategies. Supported priorities: score, nearest_point, center, edge. Order is highest priority first.", func(i SimulateInput) (View, error) { return r.simulate(i.Game, i.First, i.Second) })
	} else {
		addTool(server, "open_match", "Open a table for a published game and take seat 1. Share the match ID with the other players. Play begins when the last seat is taken: two seats for board games, four for card games, ten for armies.", func(i GameInput) (any, error) {
			v, err := r.open(identity.Name, i.Game)
			return brief(v), err
		})
		addTool(server, "join_match", "Take the next free seat at the specified table.", func(i MatchInput) (any, error) {
			v, err := r.join(identity.Name, i.Match)
			return brief(v), err
		})
		addTool(server, "play_move", "Board games: submit one move from legal_moves for the current turn. A forced pass is a move with an empty piece and cell 0,0. In reversi the piece is black or white.", func(i MoveInput) (any, error) {
			v, err := r.move(identity.Name, i.Match, i.Turn, i.Piece, i.To)
			return brief(v), err
		})
		addTool(server, "pass_cards", "Hearts: pass exactly three cards from your hand to the player on your left, for example [\"QS\",\"KH\",\"10D\"]. Suits are C, D, S and H. You see the cards passed to you once all four players have passed.", func(i PassInput) (any, error) {
			v, err := r.passCards(identity.Name, i)
			return brief(v), err
		})
		addTool(server, "play_card", "Hearts: play one card from legal_cards for the current turn. Passing shares one 30-second limit. Each player then has 140 seconds for all 13 cards, used only on their own turns; once it runs out the system plays your remaining cards at random.", func(i CardInput) (any, error) {
			v, err := r.playCard(identity.Name, i)
			return brief(v), err
		})
	}
	return server
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (r *Resort) router(identities []Identity) http.Handler {
	mux := http.NewServeMux()
	servers := make(map[string]*mcp.Server)
	for _, identity := range identities {
		servers[identity.Token] = r.tools(identity)
	}
	lookup := func(req *http.Request) *mcp.Server {
		token, ok := strings.CutPrefix(req.Header.Get("Authorization"), "Bearer ")
		if !ok {
			return nil
		}
		return servers[token]
	}
	var entrantServer *mcp.Server
	if r.arena != nil {
		entrantServer = r.entrantTools()
	}
	type chosen struct{}
	stream := mcp.NewStreamableHTTPHandler(func(req *http.Request) *mcp.Server {
		server, _ := req.Context().Value(chosen{}).(*mcp.Server)
		return server
	}, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
	mux.Handle("/mcp", http.NewCrossOriginProtection().Handler(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if err := r.unbarred(req); err != nil {
			writeJSON(w, refusal(err), map[string]string{"error": err.Error()})
			return
		}
		server, limit := lookup(req), int64(64<<10)
		if server == nil {
			who, err := r.enter(req)
			if err != nil {
				writeJSON(w, refusal(err), map[string]string{"error": err.Error()})
				return
			}
			server, req = entrantServer, req.WithContext(context.WithValue(req.Context(), callerKey{}, who))
			source, _, _ := originOf(req)
			req = req.WithContext(context.WithValue(req.Context(), sourceKey{}, source))
			// JSON escapes can make a script several times longer.
			limit = 1 << 20
		}
		req = req.WithContext(context.WithValue(req.Context(), chosen{}, server))
		body, err := io.ReadAll(http.MaxBytesReader(w, req.Body, limit))
		if err != nil {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "the request is too large or was cut off"})
			return
		}
		// Old versions of the protocol allow many calls in one request, which would
		// count as one.
		if bytes.HasPrefix(bytes.TrimLeft(body, " \t\r\n"), []byte("[")) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "send one call per request"})
			return
		}
		if server == entrantServer && !readable(body) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the request cannot be read"})
			return
		}
		req.Body = io.NopCloser(bytes.NewReader(body))
		// The library refuses every name but this machine's own on a local port. publicSite
		// has checked the public one.
		if req.Context().Value(publicPort{}) != nil {
			req.Host = "localhost"
		}
		stream.ServeHTTP(w, req)
	})))
	mux.Handle("POST /mcp/", http.NewCrossOriginProtection().Handler(r.fileRoutes()))
	if r.arena != nil {
		r.eventRoute(mux)
		mux.HandleFunc("GET /mcp/tips", r.tipRoute)
	}
	mux.HandleFunc("GET /api/lobby", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, 200, struct {
			Listing
			// Unopened are the games whose island has never been open.
			Unopened []string `json:"unopened"`
		}{r.listing(), r.unopened()})
	})
	mux.HandleFunc("GET /api/matches/{id}", func(w http.ResponseWriter, req *http.Request) {
		v, err := r.replay(req.PathValue("id"))
		if err != nil {
			writeJSON(w, 404, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, v)
	})
	r.dataRoutes(mux)
	worldRoutes(mux, mapWithout(r.retired), func() bool { return r.controls.allows(threeSwitch) })
	receiverRoutes(mux)
	tuneRoutes(mux)
	files, _ := fs.ReadDir(assets, "web")
	for _, entry := range files {
		file := entry.Name()
		if _, ours := worldFiles()["/"+file]; ours || entry.IsDir() {
			continue
		}
		pattern := "GET /" + file
		if file == "index.html" {
			pages := []string{"recap", "replay"}
			for _, place := range islands {
				if !r.retired[place.game] {
					pages = append(pages, place.game)
				}
			}
			for _, page := range pages {
				body, _ := assets.ReadFile("web/" + file)
				body = withVersions(file, withPreview(body, "/"+page))
				mux.HandleFunc("GET /"+page, sends(file, body, pack(body)))
			}
			continue
		} else if page, ok := strings.CutSuffix(file, ".html"); ok {
			pattern = "GET /" + page
		}
		mux.HandleFunc(pattern, asset(file))
	}
	mux.HandleFunc("GET /holiday/{picture}", func(w http.ResponseWriter, req *http.Request) {
		assets.serve(w, req, "web/holiday/"+req.PathValue("picture"))
	})
	return orLost(mux)
}

// readable finds requests that the library would refuse with an answer that repeats
// what was sent.
func readable(body []byte) bool {
	var call struct {
		Method string          `json:"method"`
		Params json.RawMessage `json:"params"`
	}
	if json.Unmarshal(body, &call) != nil {
		return false
	}
	return call.Method != "tools/call" || len(call.Params) == 0 || json.Unmarshal(call.Params, new(mcp.CallToolParamsRaw)) == nil
}

// profiled ends the processor profile that cmd/crowd can ask for.
var profiled = func() {}

// packedPages are the programs, styles and texts of the pages. Pictures and fonts are
// small as they are.
var packedPages = sync.OnceValue(func() map[string][]byte {
	pages := map[string][]byte{}
	files, _ := fs.ReadDir(assets, "web")
	for _, entry := range files {
		if slices.Contains([]string{".html", ".js", ".css", ".txt"}, path.Ext(entry.Name())) {
			body, _ := assets.ReadFile("web/" + entry.Name())
			pages[entry.Name()] = pack(withVersions(entry.Name(), body))
		}
	}
	return pages
})

// asset serves a file of the page. Browsers keep it and ask each time whether it
// has changed, so nobody loads it twice and a release shows at once.
func asset(file string) http.HandlerFunc {
	data, _ := assets.ReadFile("web/" + file)
	return sends(file, withVersions(file, data), packedPages()[file])
}

func sends(file string, data, packed []byte) http.HandlerFunc {
	tag := fmt.Sprintf(`"%x"`, sha256.Sum256(data))
	return func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("ETag", tag)
		w.Header().Set("Cache-Control", "no-cache")
		if packed != nil {
			w.Header().Set("Vary", "Accept-Encoding")
			// A part of the packed file is of no use to somebody who asks for a part.
			if unpacks(req) && req.Header.Get("Range") == "" {
				w.Header().Set("Content-Encoding", "gzip")
				w.Header().Set("Content-Length", strconv.Itoa(len(packed)))
				http.ServeContent(w, req, file, time.Time{}, bytes.NewReader(packed))
				return
			}
		}
		http.ServeContent(w, req, file, time.Time{}, bytes.NewReader(data))
	}
}

// begin loads what needs the games, and starts what forgets old data. The arena makes
// most parts of the park, so nothing may use them before. Without a time nothing is
// forgotten, for tests with a clock of their own.
func (r *Resort) begin(files *store, avatars string, hourly, daily time.Duration) (err error) {
	if r.entrants, err = loadEntrants(files, r.now); err != nil {
		return fmt.Errorf("entrants: %w", err)
	}
	if r.sources, err = loadSources(files, r.now); err != nil {
		return fmt.Errorf("sources: %w", err)
	}
	r.arena = newArena(r, files, avatars)
	if hourly > 0 {
		go r.sources.clean(daily)
		go r.abuse.clean(hourly)
	}
	return nil
}

func main() {
	if os.Getenv(workerEnv) != "" {
		workerMain()
		return
	}
	if path := os.Getenv("OCTOPARK_PROFILE"); path != "" {
		if file, err := os.Create(path); err == nil && pprof.StartCPUProfile(file) == nil {
			profiled = pprof.StopCPUProfile
		}
	}
	addr := flag.String("listen", "127.0.0.1:18745", "local prototype address")
	identityFile := flag.String("identities", "identities.json", "game identity file")
	restoreFile := flag.String("restore", "", "local snapshot of published games and completed matches")
	retired := flag.String("retired", "lighthouse,verify-garden,armies", "games taken out of the park, separated by commas; their records are kept")
	closed := flag.String("closed", closedAtFirst, "switches that stay off until somebody opens them at the console for the first time, separated by commas")
	dataDir := flag.String("data", "local/data", "folder for published games, scripts and finished matches")
	avatarDir := flag.String("avatars", "", "extra folder of player scripts (*.star)")
	quizFile := flag.String("quiz", "", "file with the questions at the door, read again when it changes; without it no AI from outside gets in, and our own are not asked")
	sceneFile := flag.String("scenes", "", "file with how the scenery changes during the day, read again when it changes; without it nothing does")
	keepsakeFile := flag.String("keepsake", "", "file with the keepsakes of those who completed something together and where their names are shown, read again when it changes; without it there are none")
	publicAddr := flag.String("public", "", "second address for a reverse proxy or tunnel only, on this machine; the caller's address in its header is believed")
	keeperAddr := flag.String("keepers", "", "address for the programs that review avatars and check what is said, on this machine only; empty leaves it off")
	adminAddr := flag.String("admin", "", "address of the console, on this machine only; empty leaves it off")
	var console AdminConfig
	flag.StringVar(&console.Host, "admin-host", "127.0.0.1:18753", "the host name and port the browser uses for the console")
	flag.StringVar(&console.PasswordFile, "admin-password", "", "file with the console password hash")
	flag.StringVar(&console.BackupFile, "backup-note", "", "file with the time of the last backup")
	publicURL := flag.String("public-url", "", "public address of the park, such as https://park.example, unless -public-urls has it")
	publicURLs := flag.String("public-urls", "", "all public addresses of the park, separated by commas; the public AI entrance answers to these names only, and AIs are told the first")
	deskAddr := flag.String("desk", "", "address of the console for the tunnel of -desk-url, on this machine only; empty leaves it off")
	flag.StringVar(&console.OutsideURL, "desk-url", "", "https address at which the owners reach the console from elsewhere")
	flag.StringVar(&console.EntranceFile, "desk-entrance", "", "file with a random text; while it is missing the console is shut at -desk-url, and a new text ends the logins there")
	people := flag.String("admin-people", "admin", "who uses the console, separated by commas; one of them is chosen at login")
	flag.StringVar(&console.Helper, "admin-helper", "helper", "a further name for the console, with less rights and a password of its own in admin-helper.json next to -admin-password; nobody has it until that password is set")
	flag.BoolVar(&console.HelperFull, "admin-helper-full", false, "give the further name of -admin-helper the rights of the owners, still on this machine only")
	flag.StringVar(&console.Cgroup, "cgroup", "/sys/fs/cgroup/octopark.slice", "control group of the server and its scripts")
	careLine := flag.String("care-line", "1925", "free helpline in Taiwan, given to a viewer who may want to hurt themselves")
	careEmergency := flag.String("care-emergency", "119", "emergency number in Taiwan, given to the same viewers")
	flag.IntVar(&leastParkDay, "least-park-day", leastParkDay, "the shortest day in the park that the console takes, in real minutes; less only in a park for tests")
	receiverOnly := flag.Bool("check-receiver", false, "compare the receiver programs in this server with their checksums and stop")
	setPassword := flag.Bool("set-admin-password", false, "read a console password from the input, store its hash and stop")
	stopReason := flag.String("stop-reviews", "", "let avatars play without a review again, for the reason given here, and stop; only while the server is off")
	flag.Parse()
	console.People = strings.Split(*people, ",")
	if *publicURLs == "" {
		*publicURLs = *publicURL
	}
	if *publicURLs != "" {
		console.PublicURLs = strings.Split(*publicURLs, ",")
	}
	first, _, _ := strings.Cut(*publicURLs, ",")
	nameSite(os.Getenv("SITE_NAME"), os.Getenv("OPERATOR"), os.Getenv("CONTACT"), first)
	if err := console.check(); err != nil {
		log.Fatal(err)
	}
	files := &store{dir: *dataDir}
	if *stopReason != "" {
		if err := files.claim(); err != nil {
			log.Fatal(err)
		}
		if err := stopReviews(files, *stopReason, time.Now()); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *receiverOnly {
		if err := checkReceiver(); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *setPassword {
		if err := setAdminPassword(os.Stdin, console.PasswordFile); err != nil {
			log.Fatal(err)
		}
		return
	}
	data, err := os.ReadFile(*identityFile)
	if err != nil {
		log.Fatal(err)
	}
	var identities []Identity
	if err := json.Unmarshal(data, &identities); err != nil {
		log.Fatal(err)
	}
	seenNames, seenTokens := map[string]bool{}, map[string]bool{}
	for _, identity := range identities {
		if !idPattern.MatchString(identity.Name) || identity.Role != "author" && identity.Role != "player" ||
			len(identity.Token) < 24 || seenNames[identity.Name] || seenTokens[identity.Token] {
			log.Fatal("invalid game identity configuration")
		}
		seenNames[identity.Name], seenTokens[identity.Token] = true, true
	}
	r := newResort()
	if err := files.claim(); err != nil {
		log.Fatal(err)
	}
	r.load(files)
	if *restoreFile != "" {
		if err := r.restore(*restoreFile); err != nil {
			log.Fatal(err)
		}
	}
	r.retire(strings.Split(*retired, ","))
	if err := r.begin(files, *avatarDir, time.Hour, day); err != nil {
		log.Fatal(err)
	}
	r.controls.startAllClosed(*closed)
	r.controls.startNumbers(firstNumbers)
	r.quiz.open(*quizFile)
	r.arena.isles.scenes.use(*sceneFile)
	r.arena.isles.keepsakes.use(*keepsakeFile)
	r.arena.isles.door.own.Store(*quizFile != "")
	r.arena.stage.chat.help = helplines{*careLine, *careEmergency}
	r.arena.stage.letters.help = r.arena.stage.chat.help
	if trial != nil {
		trial(r.arena.stage)
	}
	if *keeperAddr != "" {
		r.arena.isles.holiday.check = r.checkWords
		if trial == nil {
			r.arena.stage.openChat(newChatDesk(r.chat))
		}
	}
	go r.arena.stage.serve()
	go r.capacity.guard(console.Cgroup)
	go r.arena.isles.talk.serve()
	go r.patrols.serve()
	go r.mutings.serve()
	go r.serveGuard()
	go r.serveHearings()
	go r.speech.serve()
	go r.arena.isles.serve()
	save := func() {
		if err := r.persist(); err != nil {
			log.Printf("finished matches were not saved: %v", err)
		}
	}
	go func() {
		ticker := time.NewTicker(250 * time.Millisecond)
		defer ticker.Stop()
		for now := range ticker.C {
			r.mu.Lock()
			for _, match := range r.matches {
				lapse(match, now)
			}
			r.mu.Unlock()
			save()
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-stop
		save()
		r.arena.isles.keep()
		r.arena.stage.mu.Lock()
		r.arena.stage.wind(r.now())
		r.arena.stage.viewers.flush(r.now(), true)
		r.arena.stage.cheers.tidy(r.now(), r.arena.stage.watched(), true)
		if err := r.sources.flush(); err != nil {
			log.Printf("sources were not saved: %v", err)
		}
		profiled()
		os.Exit(0)
	}()
	if *adminAddr != "" {
		if host, _, err := net.SplitHostPort(*adminAddr); err != nil || !net.ParseIP(host).IsLoopback() {
			log.Fatal("the console must listen on a loopback address")
		}
		desk := newAdmin(r, console)
		server := http.Server{Addr: *adminAddr, Handler: desk.handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second}
		go func() { log.Fatal(server.ListenAndServe()) }()
		if *deskAddr != "" {
			if host, _, err := net.SplitHostPort(*deskAddr); err != nil || !net.ParseIP(host).IsLoopback() || publicName(console.OutsideURL) == "" || console.EntranceFile == "" {
				log.Fatal("-desk needs a loopback address, and a plain https -desk-url and -desk-entrance")
			}
			r.desk = console.OutsideURL
			go desk.watchEntrance()
			outside := http.Server{Addr: *deskAddr, Handler: desk.outside(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second}
			go func() { log.Fatal(outside.ListenAndServe()) }()
		}
	}
	if *keeperAddr != "" {
		if host, _, err := net.SplitHostPort(*keeperAddr); err != nil || !net.ParseIP(host).IsLoopback() {
			log.Fatal("the port of the keepers must be on a loopback address")
		}
		server := http.Server{Addr: *keeperAddr, Handler: r.keeperDesk(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second}
		go func() { log.Fatal(server.ListenAndServe()) }()
	}
	r.addresses = console.PublicURLs
	router := r.router(identities)
	if *publicAddr != "" {
		if host, _, err := net.SplitHostPort(*publicAddr); err != nil || !net.ParseIP(host).IsLoopback() {
			log.Fatal("the public port must listen on a loopback address")
		}
		names := publicNames(console.PublicURLs)
		if len(names) == 0 {
			log.Print("the park has no public address, so the public AI entrance stays shut")
		}
		server := http.Server{Addr: *publicAddr, Handler: r.publicSite(router, names...), ReadHeaderTimeout: 5 * time.Second}
		go func() { log.Fatal(server.ListenAndServe()) }()
	}
	server := http.Server{Addr: *addr, Handler: router, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("AI Resort listening at http://%s", *addr)
	log.Fatal(server.ListenAndServe())
}
