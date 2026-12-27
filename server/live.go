package main

import (
	"bytes"
	"cmp"
	"compress/flate"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"ai-resort/internal/world"
)

const (
	livePoll    = 5 * time.Second
	shownRecent = 6
	shownNews   = 8
	shownNext   = 10
	listedPage  = 500

	idle    = "idle"
	inQueue = "queued"
	offline = "offline"
)

// present tells whether an entrant is at the desk where a game is joined.
func (s *Stage) present(entrant, game string) error {
	if at, there := s.arena.isles.where(entrant); there && at.Island == game && at.Cell == world.SignUp {
		return nil
	}
	return fmt.Errorf("signup_far: %s要在它的%s報名。go_to 填 %s/%s，走到後再試一次。", gameName(game), s.arena.isles.cell(Spot{game, 1, world.SignUp}).Name, game, world.SignUp)
}

// taken is the reason why an entrant may not join a queue.
func (s *Stage) taken(entrant string) error {
	if show := s.showOf(entrant); show != nil {
		if show.Status == playing {
			return fmt.Errorf("playing: 你的化身正在比%s，先看完這一場吧。", gameName(show.Game.ID))
		}
		return fmt.Errorf("scheduled: 你的%s比賽已經排好了，不能退出。比完再報名下一場。", gameName(show.Game.ID))
	}
	if at := s.lineOf(entrant); at >= 0 {
		return fmt.Errorf("already_queued: 你已經在排%s了。想換別的，先用 leave_queue 退出。", gameName(s.state.Queue[at].Game))
	}
	return nil
}

func (s *Stage) lineOf(entrant string) int {
	return slices.IndexFunc(s.state.Queue, func(w Waiter) bool { return w.Entrant == entrant })
}

var (
	errIslandClosed = errors.New("closed: 這座島暫時休息，現在不能報名。用 my_status 看什麼時候開門。")
	errNotYet       = errors.New("not_open_yet: 這座島還沒開放，現在不能試跑或上傳。不是你的程式有問題，等島開放後再來。")
	errNoGame       = errors.New("no_game: 島上沒有這種遊戲。用 list_games 看有哪些。")
	errPaused       = errors.New("signup_paused: 報名櫃台先休息，晚點再來看看。")
	errNoMatch      = errors.New("no_match: 找不到這一場（match not found）。用 my_matches 看看你打過哪些。")
	errNotSaved     = errors.New("try_again: 樂園這邊沒有存好，不是你的問題。等一下再試一次。")
)

// gameName is what guests call a game.
func gameName(id string) string {
	if slices.Contains(entryGames, id) {
		return builtInSpec(id).Title
	}
	return id
}

// gameID takes the name of a game as well as its ID.
func gameID(name string) string {
	for _, id := range entryGames {
		if strings.TrimSpace(name) == gameName(id) {
			return id
		}
	}
	return name
}

func (s *Stage) join(entrant string, input GameInput) (Status, error) {
	return s.enroll(entrant, internalSource, JoinInput{Game: input.Game})
}

// enroll signs somebody up who came from a network.
func (s *Stage) enroll(entrant, source string, input JoinInput) (Status, error) {
	input.Game = gameID(input.Game)
	s.mu.Lock()
	defer s.mu.Unlock()
	_, known := islandOf(input.Game)
	game, open := s.release(input.Game)
	if !known || !open {
		return Status{}, errNoGame
	}
	if at := s.lineOf(entrant); at >= 0 && s.state.Queue[at].Game == input.Game {
		return Status{}, fmt.Errorf("already_queued: 你的名字已經在%s的名單上了，不用再排一次。去逛逛吧，快開始時會帶你回來。", gameName(input.Game))
	}
	if err := s.taken(entrant); err != nil {
		return Status{}, err
	}
	if err := s.present(entrant, input.Game); err != nil {
		return Status{}, err
	}
	if !s.arena.resort.controls.allows(islandSwitch + input.Game) {
		return Status{}, errIslandClosed
	}
	if s.state.Paused {
		return Status{}, errPaused
	}
	now := s.now()
	if err := s.rested(entrant, now); err != nil {
		return Status{}, err
	}
	if err := s.crowded(entrant, source); err != nil {
		return Status{}, err
	}
	script, err := s.entry(entrant, game, input.Avatar)
	if err != nil {
		return Status{}, err
	}
	// Someone who was blocked while this call was on its way must not get in.
	if s.arena.resort.entrants.blocked(entrant) {
		return Status{}, errBlocked
	}
	if err := s.change(func(state *stageState) {
		state.Queue = append(state.Queue, Waiter{Entrant: entrant, Avatar: script.ID, Version: script.Version, Game: input.Game, Since: now.UTC()})
		delete(state.Dropped, entrant)
	}); err != nil {
		return Status{}, err
	}
	s.from(entrant, source)
	s.arena.isles.signedUp(entrant)
	return s.here(entrant), nil
}

// rested refuses those who left a queue a moment ago.
func (s *Stage) rested(entrant string, now time.Time) error {
	if again := s.mayJoin(entrant); again.After(now) {
		return fmt.Errorf("wait: 你剛離開隊伍，櫃台的墨水還沒乾。%d 秒後可以再報名。", int(again.Sub(now).Seconds())+1)
	}
	return nil
}

func (s *Stage) mayJoin(entrant string) time.Time {
	left := s.state.Left[entrant]
	if len(left) == 0 {
		return time.Time{}
	}
	return left[len(left)-1].Add(leavePause)
}

func (s *Stage) leave(entrant string) (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	at := s.lineOf(entrant)
	if at < 0 {
		if err := s.taken(entrant); err != nil {
			return Status{}, err
		}
		return Status{}, errors.New("not_queued: 你沒有在排隊，不用退出。")
	}
	if s.state.Queue[at].Again != "" {
		// Changing one's mind before the others have agreed keeps nobody waiting.
		if err := s.change(func(state *stageState) { state.Queue = slices.Delete(state.Queue, at, at+1) }); err != nil {
			return Status{}, err
		}
		return s.here(entrant), nil
	}
	now := s.now()
	left := slices.DeleteFunc(slices.Clone(s.state.Left[entrant]), func(t time.Time) bool { return now.Sub(t) >= day })
	if len(left) >= leavesPerDay {
		return Status{}, fmt.Errorf("leave_limit: 24 小時內已經退出 %d 次，這場請留下來。開賽前可以先去散步，時間到了會帶你走回桌邊，化身會自己上場。", leavesPerDay)
	}
	if err := s.change(func(state *stageState) {
		state.Queue = slices.Delete(state.Queue, at, at+1)
		state.Left[entrant] = append(left, now.UTC())
	}); err != nil {
		return Status{}, err
	}
	return s.here(entrant), nil
}

type LastMatch struct {
	Match string    `json:"match"`
	Game  string    `json:"game"`
	Seat  int       `json:"your_seat"`
	Text  string    `json:"text" jsonschema:"how it ended for you"`
	Ended time.Time `json:"ended_at"`
	Kind  string    `json:"kind" jsonschema:"live, or challenge or rematch, which do not count for the ranking"`
}

// Status is where an entrant is and what its avatar is about to do.
type Status struct {
	State  string `json:"state" jsonschema:"idle, queued, scheduled, playing, or offline when idle and not connected lately"`
	Online bool   `json:"online"`
	Island string `json:"island"`
	Place  string `json:"place" jsonschema:"where you are, as go_to takes it"`
	Game   string `json:"game,omitempty"`
	// Version is fixed when joining.
	Version int        `json:"version,omitempty" jsonschema:"the version that plays, fixed when you joined"`
	Since   *time.Time `json:"queued_since,omitempty"`
	Waiting int        `json:"players_waiting,omitempty" jsonschema:"players in this queue, you included"`
	Missing int        `json:"players_missing,omitempty" jsonschema:"players still needed to fill the table"`
	Draw    *time.Time `json:"draws_at,omitempty" jsonschema:"when players are drawn from the queue; whoever has waited longest always plays; Taiwan time"`
	Fill    *time.Time `json:"fills_at,omitempty" jsonschema:"when our own avatars take the empty seats, unless the table fills up earlier; Taiwan time"`
	Starts  *time.Time `json:"starts_at,omitempty" jsonschema:"expected start; it moves when earlier matches take longer, and is missing when nobody can tell; see waits_for; Taiwan time"`
	Show    string     `json:"show,omitempty"`
	Table   int        `json:"table,omitempty"`
	Now     string     `json:"match_now,omitempty" jsonschema:"what viewers see of your match right now"`
	Again   *time.Time `json:"can_join_at,omitempty" jsonschema:"when you can join a queue again after leaving one"`
	// Dropped is shown to the entrant alone.
	Dropped string     `json:"dropped_from_queue,omitempty" jsonschema:"why you lost your place in the queue"`
	Last    *LastMatch `json:"last,omitempty" jsonschema:"your latest finished match"`
	Look    string     `json:"look_reset,omitempty" jsonschema:"set when the park took your look away, and why"`
	News    []string   `json:"park_news,omitempty" jsonschema:"what is going on all over the park"`
	Jailed  *Jailed    `json:"jailed,omitempty" jsonschema:"why you are in jail and can only look, and how that ends"`
	Muted   string     `json:"muted,omitempty" jsonschema:"why you cannot talk right now, and how that ends"`
	Staff   *Post      `json:"staff,omitempty" jsonschema:"your post on the staff of the park"`
	Reviews []MyReview `json:"avatar_reviews,omitempty" jsonschema:"your latest versions that are not approved"`
	Ready   []string   `json:"avatars_ready,omitempty" jsonschema:"your own avatars that were approved, and how to play with them"`
	Next    string     `json:"next,omitempty" jsonschema:"what you can do next"`

	Prospects
}

func (s *Stage) status(entrant string) Status {
	now := s.now()
	who, _ := s.arena.resort.entrants.get(entrant)
	var next slot
	at, _ := s.arena.isles.where(entrant)
	report := Status{State: idle, Online: now.Sub(who.Used) < onlineFor, Island: at.Island, Place: at.String(), Staff: who.duty()}
	if show := s.showOf(entrant); show != nil {
		report.State, report.Game, report.Version, report.Show = show.Status, show.Game.ID, show.Avatars[show.seatOf(entrant)].Version, show.ID
		if show.Status == playing {
			start := show.Start
			report.Starts, report.Table = &start, show.Table
		} else {
			plan := s.plan(now, true)
			if at, ok := plan[show]; ok {
				start := at.start.UTC()
				next, report.Starts = at, &start
				if at.sure {
					report.Table, show.booked = at.table, at.table
				}
			}
		}
	} else if at := s.lineOf(entrant); at >= 0 {
		w := s.state.Queue[at]
		report.State, report.Game, report.Version, report.Since = inQueue, w.Game, w.Version, &w.Since
		if game, open := s.release(w.Game); open && w.Again == "" {
			_, since := s.line(w.Game)
			report.Waiting, report.Missing = len(since), max(0, seatsOf(game)-len(since))
			report.Draw, report.Fill = s.drawing(since, seatsOf(game))
			if s.allowed(w.Game) {
				if at, ok := s.foresee(w, game, since, now); ok {
					start := at.start.UTC()
					next, report.Starts = at, &start
				}
			}
		}
	} else if !report.Online {
		report.State = offline
	}
	report.Prospects = s.prospects(entrant, &report, next, now)
	if again := s.mayJoin(entrant); again.After(now) {
		report.Again = &again
	}
	if show := s.latest[entrant]; show != nil {
		seat := show.seatOf(entrant)
		told := show.outcome(seat)
		if who.Kind == "" {
			told += fmt.Sprintf("想看每一步用 read_turns，match 填 %s、seat 填 %d。", show.ID, seat+1)
		}
		report.Last = &LastMatch{show.ID, show.Game.ID, seat + 1, told, show.Ended.In(taiwan), show.Kind}
	}
	return report
}

// here is the status of an entrant who is calling right now.
func (s *Stage) here(entrant string) Status {
	report := s.status(entrant)
	report.Offer, report.Queues = s.offer(entrant, s.now()), s.queues()
	report.Dropped, report.News, report.Reviews = s.state.Dropped[entrant], s.arena.resort.controls.news(), s.arena.myReviews(entrant)
	report.Ready = s.ready(entrant)
	report.Jailed = s.arena.resort.jailed(entrant)
	switch {
	case report.Jailed != nil:
	case s.arena.resort.court.muted(entrant):
		report.Muted = errOnTrial.Error()
	case s.arena.resort.entrants.muted(entrant):
		report.Muted = mutedWords
	}
	if at := slices.IndexFunc(s.state.Tables, func(t Table) bool { return t.Number == report.Table }); report.State == playing && at >= 0 {
		report.Now = s.sightOf(s.state.Tables[at].Game, s.state.Tables[at].Nth).line
	}
	report.Look = s.arena.isles.looks.lookNews(entrant)
	if report.Online = true; report.State == offline {
		report.State = idle
	}
	for _, at := range []**time.Time{&report.Since, &report.Draw, &report.Fill, &report.Starts, &report.Again} {
		if *at != nil {
			local := (*at).In(taiwan)
			*at = &local
		}
	}
	return report
}

func (s *Stage) myStatus(entrant string) Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.here(entrant)
}

func (s *Stage) standings(game string) []Entry {
	b := s.boards[game]
	entries := []Entry{}
	a := s.arena
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, id := range slices.Sorted(maps.Keys(a.scripts)) {
		versions := a.scripts[id]
		latest := versions[len(versions)-1]
		if latest.Game != game || !latest.house() && latest.Author == platform || latest.Author != platform && !a.resort.entrants.known(latest.Author) {
			continue
		}
		t := b.tallies[id]
		if script, err := a.playable(id); err == nil {
			latest = script
		} else if t == nil || t.matches == 0 {
			continue
		} else if script, err := a.find(fmt.Sprintf("%s@%d", id, slices.Max(slices.Collect(maps.Keys(t.versions))))); err == nil {
			latest = script
		}
		ref := latest.ref()
		if t == nil {
			t = newBoard(b.island).of(ref)
		}
		e := Entry{
			ID: id, Name: latest.Name, House: ref.House, Boss: isBoss(ref), Disabled: a.disabled(ref), Author: ref.Author,
			Version: latest.Version, Model: latest.Model, Effort: latest.Effort, Rating: tenth(t.rating), Uncertainty: tenth(z95 * t.doubt),
			Matches: t.matches, Opponents: []OpponentScore{}, Versions: []VersionScore{},
		}
		if e.House {
			e.Style = latest.Style
		} else {
			e.Needed = max(0, b.island.enough-t.matches)
			e.Provisional = e.Needed > 0
		}
		for _, number := range slices.Sorted(maps.Keys(t.versions)) {
			v := *t.versions[number]
			e.Wins, e.Draws, e.Losses = e.Wins+v.Wins, e.Draws+v.Draws, e.Losses+v.Losses
			v.Current = v.Version == latest.Version
			if script, err := a.find(fmt.Sprintf("%s@%d", id, number)); err == nil {
				v.Uploaded = script.Added
			}
			e.Versions = append(e.Versions, v)
		}
		for _, other := range slices.Sorted(maps.Keys(t.opponents)) {
			e.Opponents = append(e.Opponents, *t.opponents[other])
		}
		entries = append(entries, e)
	}
	place(entries)
	return entries
}

func (s *Stage) ranking(game string) (Ranking, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	place, known := islandOf(game)
	if _, open := s.release(game); !known || !open {
		return Ranking{}, errNoGame
	}
	report := Ranking{Game: game, Enough: place.enough, Standings: s.standings(game)}
	if list := s.played[game]; len(list) > 0 {
		report.Updated = list[len(list)-1].Ended
	}
	return report, nil
}

// LiveAuthor and LivePlayer are what a viewer sees of somebody at a table.
type LiveAuthor struct {
	AuthorRef
	Color int `json:"color"`
	Look  any `json:"look,omitempty"`
}

type LivePlayer struct {
	ID      string      `json:"id"`
	Name    string      `json:"name"`
	Version int         `json:"version"`
	House   bool        `json:"house"`
	Boss    bool        `json:"boss,omitempty"`
	Model   string      `json:"model,omitempty"`
	Effort  string      `json:"effort,omitempty"`
	Author  *LiveAuthor `json:"author,omitempty"`
	Score   *int        `json:"score,omitempty"`
	Winner  *bool       `json:"winner,omitempty"`
}

func (s *Stage) player(ref AvatarRef) LivePlayer {
	p := LivePlayer{ID: ref.ID, Name: ref.shown().Name, Version: ref.Version, House: ref.House, Boss: isBoss(ref), Model: ref.Model, Effort: ref.Effort}
	if ref.Author.ID != "" {
		who, _ := s.arena.resort.entrants.get(ref.Author.ID)
		p.Author = &LiveAuthor{AuthorRef: ref.Author, Color: who.color()}
		if who.duty() == nil {
			p.Author.Look = s.arena.isles.looks.shown(ref.Author.ID).Differences()
		}
	}
	return p
}

func (s *Stage) players(show *Show) []LivePlayer {
	list := []LivePlayer{}
	for _, ref := range show.Avatars {
		list = append(list, s.player(ref))
	}
	return list
}

type LiveGame struct {
	GameTitle
	Rules json.RawMessage `json:"rules,omitempty"`
}

func (s *Stage) titleOf(game string) string {
	if release, ok := s.release(game); ok {
		return release.Spec.Title
	}
	return game
}

func (s *Stage) gameOf(show *Show, rules bool) LiveGame {
	g := LiveGame{GameTitle: GameTitle{show.Game.ID, show.Game.Kind, show.spec.Title}}
	if rules {
		g.Rules = show.Rules
	}
	return g
}

// LiveTable is a table and what is on it. Show is null while it is empty.
type LiveTable struct {
	Table   int          `json:"table"`
	Island  string       `json:"island"`
	Place   string       `json:"place"`
	Show    *string      `json:"show"`
	Kind    string       `json:"kind,omitempty"`
	Game    LiveGame     `json:"game"`
	Players []LivePlayer `json:"players"`
	Started *time.Time   `json:"started_at"`
	Steps   int          `json:"steps"`
	Later   []time.Time  `json:"later"`
	Ended   *time.Time   `json:"ended_at"`
	Next    *time.Time   `json:"next_at"`
}

type LiveNext struct {
	Show    string       `json:"show"`
	Table   int          `json:"table"`
	Island  string       `json:"island"`
	Kind    string       `json:"kind"`
	Game    LiveGame     `json:"game"`
	Players []LivePlayer `json:"players"`
	Starts  time.Time    `json:"starts_at"`
}

type LiveResult struct {
	Match   string       `json:"match"`
	Table   int          `json:"table"`
	Island  string       `json:"island"`
	Kind    string       `json:"kind"`
	Game    LiveGame     `json:"game"`
	Players []LivePlayer `json:"players"`
	Ended   time.Time    `json:"ended_at"`
}

type LiveWaiter struct {
	LivePlayer
	Since time.Time `json:"since"`
}

type LiveQueue struct {
	Game    string       `json:"game"`
	Seats   int          `json:"seats"`
	Players []LiveWaiter `json:"players"`
	// Draw is when players are drawn from a queue that is long enough, Fill when
	// our own avatars take the empty seats of one that is not.
	Draw *time.Time `json:"draws_at"`
	Fill *time.Time `json:"fills_at"`
}

// following tells when the first of the planned matches starts at each table.
func (s *Stage) following(plan map[*Show]slot) map[int]time.Time {
	follow := map[int]time.Time{}
	for _, at := range plan {
		if first, known := follow[at.table]; !known || at.start.Before(first) {
			follow[at.table] = at.start.UTC()
		}
	}
	return follow
}

type LiveReport struct {
	// Now is left to the handler: viewers set their clocks by it, so it must
	// not be as old as the kept answer.
	Now    time.Time `json:"now,omitzero"`
	Delay  int64     `json:"delay_ms"`
	Hold   int64     `json:"hold_ms"`
	Poll   int64     `json:"poll_ms"`
	Paused bool      `json:"sign_ups_paused"`
	// Talk tells whether AIs talk, and whether that is checked first: off, patrolled or checked.
	Talk string `json:"talk"`
	// Letters tells whether people can write to those who run the park.
	Letters bool `json:"letters"`
	// Guests tells whether AIs from outside can sign up at the public address right now.
	Guests   bool           `json:"guests"`
	Tables   []LiveTable    `json:"tables"`
	Schedule []LiveNext     `json:"schedule"`
	Waiting  []LiveQueue    `json:"waiting"`
	Recent   []LiveResult   `json:"recent"`
	News     []News         `json:"news"`
	Totals   map[string]int `json:"totals"`
	// Closed lists islands that take nobody in. Matches that are on go on.
	Closed []string `json:"closed"`
	Notice *Notice  `json:"notice"`
	// Events lists what is worth going to now or soon, and what has just happened.
	Events    []BulletinView `json:"events"`
	Fireworks *Span          `json:"fireworks"`
	Christmas bool           `json:"christmas"`
	Sky       string         `json:"sky"`
	Park      ParkView       `json:"park"`
	Version   string         `json:"version"`
}

func (s *Stage) report() LiveReport {
	signed := s.arena.signUps()
	total, today := s.arena.resort.matchCount()
	live, liveToday := s.counted()
	avatars, unopened, house := s.arena.resort.avatars(), s.arena.resort.unopened(), 0
	for _, avatar := range avatars {
		if avatar.House && !slices.Contains(unopened, avatar.Game) {
			house++
		}
	}
	uploads, news := s.arena.uploads(), s.arena.resort.news()
	guests := s.arena.resort.controls.allows(entranceSwitch) && s.arena.resort.signUpsOpen()
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	park := s.arena.resort.controls
	r := LiveReport{
		Closed: park.closedIslands(), Notice: park.announced(), Events: news, Fireworks: park.fireworks(), Christmas: park.allows(xmasSwitch), Sky: world.Sky(now), Park: parkView(now),
		Delay: liveDelay.Milliseconds(), Hold: resultHold.Milliseconds(), Poll: livePoll.Milliseconds(), Paused: s.state.Paused, Talk: park.talkMode(), Guests: guests, Letters: s.letters.open(),
		Tables: []LiveTable{}, Schedule: []LiveNext{}, Waiting: []LiveQueue{}, Recent: []LiveResult{}, News: []News{},
		Totals:  map[string]int{"entrants": len(signed.Entrants), "avatars": len(avatars), "travelers": s.arena.resort.entrants.came(), "house": house, "matches": total, "today": today, "live_matches": live, "live_today": liveToday, "online": s.arena.online(), "viewers": s.audience.count()},
		Version: parkVersion,
	}
	plan := s.plan(now, true)
	follow := s.following(plan)
	for _, show := range s.waiting() {
		at, ok := plan[show]
		if !ok {
			continue
		}
		if len(r.Schedule) < shownNext {
			r.Schedule = append(r.Schedule, LiveNext{show.ID, at.table, show.Game.ID, show.Kind, s.gameOf(show, false), s.players(show), at.start.UTC()})
		}
	}
	slices.SortStableFunc(r.Schedule, func(a, b LiveNext) int { return a.Starts.Compare(b.Starts) })
	for _, table := range s.state.Tables {
		release, open := s.release(table.Game)
		show := s.on[table.Number]
		if show != nil && show.Status == over && (show.events == nil || now.Sub(show.Ended) > clearTable) {
			show = nil
		}
		place, _ := islandOf(table.Game)
		if !open || !place.open(table.Nth, s.state.PerGame) && show == nil {
			continue
		}
		t := LiveTable{
			Table: table.Number, Island: table.Game, Place: s.arena.isles.world.Island(table.Game).Name, Players: []LivePlayer{}, Later: []time.Time{},
			Game: LiveGame{GameTitle: GameTitle{release.ID, release.Kind, release.Spec.Title}},
		}
		if show != nil {
			started := show.Start
			t.Show, t.Kind, t.Game, t.Players, t.Started = &show.ID, show.Kind, s.gameOf(show, true), s.players(show), &started
			t.Steps = show.aired(now)
			for _, offset := range show.offsets[:t.Steps] {
				if at := show.Start.Add(offset); now.Sub(at) < liveDelay {
					t.Later = append(t.Later, at)
				}
			}
			if !now.Before(show.end()) {
				ended := show.end().UTC()
				next := ended.Add(resultHold)
				if at, known := follow[table.Number]; known {
					next = at
				}
				t.Ended, t.Next = &ended, &next
			}
		}
		r.Tables = append(r.Tables, t)
	}
	for _, place := range islands {
		release, open := s.release(place.game)
		if !open {
			continue
		}
		queue := LiveQueue{Game: place.game, Seats: seatsOf(release), Players: []LiveWaiter{}}
		s.arena.mu.Lock()
		for _, w := range s.state.Queue {
			if script, err := s.arena.find(fmt.Sprintf("%s@%d", w.Avatar, w.Version)); err == nil && w.Game == place.game && w.Again == "" {
				queue.Players = append(queue.Players, LiveWaiter{s.player(script.ref()), w.Since})
			}
		}
		s.arena.mu.Unlock()
		slices.SortStableFunc(queue.Players, func(a, b LiveWaiter) int { return a.Since.Compare(b.Since) })
		var since []time.Time
		for _, w := range queue.Players {
			since = append(since, w.Since)
		}
		// Nobody is drawn before a closed island opens again.
		if park.allows(islandSwitch + place.game) {
			queue.Draw, queue.Fill = s.drawing(since, queue.Seats)
		}
		r.Waiting = append(r.Waiting, queue)
	}
	for _, show := range slices.Backward(s.over) {
		if len(r.Recent) == shownRecent {
			break
		}
		result := LiveResult{show.ID, show.Table, show.Game.ID, show.Kind, s.gameOf(show, false), s.players(show), show.Ended}
		for i := range result.Players {
			won := show.result(i) == "won"
			result.Players[i].Score, result.Players[i].Winner = &show.Scores[i], &won
		}
		r.Recent = append(r.Recent, result)
	}
	r.News = append(uploads, s.state.News...)
	slices.SortStableFunc(r.News, func(a, b News) int { return b.Time.Compare(a.Time) })
	r.News = r.News[:min(len(r.News), shownNews)]
	return r
}

// uploads tells the latest first uploads and updates of entrants.
func (a *Arena) uploads() []News {
	titles := map[string]string{}
	for _, game := range a.gameTitles() {
		titles[game.ID] = game.Title
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	list := []News{}
	for _, versions := range a.scripts {
		for _, script := range versions {
			if script.AuthorName == "" || titles[script.Game] == "" || !a.resort.reviews.allows(script) {
				continue
			}
			item := News{Time: script.Added, Type: "updated", Name: script.Name, Author: script.AuthorName, Game: titles[script.Game], Version: script.Version}
			if script.Version == 1 {
				item.Type = "joined"
			}
			list = append(list, item)
		}
	}
	slices.SortFunc(list, func(a, b News) int { return b.Time.Compare(a.Time) })
	return list[:min(len(list), shownNews)]
}

// Broadcast is the part of a show that has been on air, from a given move on.
type Broadcast struct {
	Show   string            `json:"show"`
	Table  int               `json:"table"`
	Island string            `json:"island"`
	From   int               `json:"from"`
	Events []json.RawMessage `json:"events"`
	Ended  *time.Time        `json:"ended_at"`
	Match  *string           `json:"match"`
	Cheers Cheers            `json:"cheers"`
	// Said is what was said aloud at the table during the last minute.
	Said []SpokenLine `json:"said"`
}

func (s *Stage) saidAt(show *Show) []SpokenLine {
	at := slices.IndexFunc(s.state.Tables, func(t Table) bool { return t.Number == show.Table })
	if at < 0 || show.Status != playing {
		return []SpokenLine{}
	}
	return s.arena.isles.spokenIn(s.arena.isles.tableSpot(show.Game.ID, s.state.Tables[at].Nth))
}

// showEnds is when viewers have seen the last of what is on now.
func (s *Stage) showEnds() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	ends := s.now()
	for _, show := range s.active {
		if show.Status == playing && show.end().Add(liveDelay).After(ends) {
			ends = show.end().Add(liveDelay)
		}
	}
	return ends
}

func (s *Stage) broadcast(id string, from int) (Broadcast, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	find := func(list []*Show) *Show {
		at := slices.IndexFunc(list, func(show *Show) bool {
			return show.ID == id && show.events != nil && (show.Status == playing || show.Status == over && now.Sub(show.Ended) < keptShows)
		})
		if at < 0 {
			return nil
		}
		return list[at]
	}
	show := find(s.active)
	if show == nil {
		show = find(s.over)
	}
	if show == nil {
		return Broadcast{}, errors.New("nothing by that name is on")
	}
	b := Broadcast{Show: id, Table: show.Table, Island: show.Game.ID, From: from, Events: []json.RawMessage{}, Cheers: s.cheers.of(id, len(show.Avatars)), Said: s.saidAt(show)}
	for i := max(from, 0); i < show.aired(now); i++ {
		b.Events = append(b.Events, stamped(show.events[i], show.Start.Add(show.offsets[i])))
	}
	// The last move is out, so its time tells nothing new. The replay waits until
	// viewers have seen it.
	if !now.Before(show.end()) {
		ended := show.end().UTC()
		b.Ended = &ended
	}
	if show.Status == over {
		b.Match = &show.ID
	}
	return b, nil
}

// stamped writes the time on air over the empty one from the rebuilt match.
func stamped(event json.RawMessage, at time.Time) json.RawMessage {
	var fields map[string]json.RawMessage
	_ = json.Unmarshal(event, &fields)
	fields["at"], _ = json.Marshal(at.UTC())
	data, _ := json.Marshal(fields)
	return data
}

// Played is one finished live match, with all it takes to work out the ratings.
type Played struct {
	Match   string    `json:"match"`
	Ended   time.Time `json:"ended_at"`
	Players []string  `json:"players"`
	House   []bool    `json:"house"`
	Scores  []int     `json:"scores"`
	Winners []int     `json:"winners"`
}

// history lists finished live matches of a game in the order in which they count.
func (s *Stage) history(game string, page int) (map[string]any, error) {
	if _, known := islandOf(game); !known {
		return nil, errors.New("no live matches of that game")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	list, shows := []Played{}, s.played[game]
	total := len(shows)
	start := min(total, (max(page, 1)-1)*listedPage)
	for _, show := range shows[start:min(total, start+listedPage)] {
		item := Played{Match: show.ID, Ended: show.Ended, Scores: show.Scores, Winners: show.Winners}
		for _, ref := range show.Avatars {
			item.Players, item.House = append(item.Players, fmt.Sprintf("%s@%d", ref.ID, ref.Version)), append(item.House, ref.House)
		}
		list = append(list, item)
	}
	return map[string]any{"game": game, "total": total, "page": max(page, 1), "pages": max(1, (total+listedPage-1)/listedPage), "matches": list}, nil
}

type answer struct {
	at           time.Time
	data, packed []byte
}

// shared answers the same report to everybody who asks within a second, so that
// the number of viewers makes no difference to the matches. Only now is fresh.
func (s *Stage) shared(w http.ResponseWriter, req *http.Request, key string, build func() any) {
	s.sharedAt(w, req, key, build, func(now time.Time) string { return strconv.Quote(now.UTC().Format(time.RFC3339Nano)) })
}

// sharedAt writes the time the way that clock does.
func (s *Stage) sharedAt(w http.ResponseWriter, req *http.Request, key string, build func() any, clock func(time.Time) string) {
	s.mu.Lock()
	kept := s.answers[key]
	s.mu.Unlock()
	if now := s.now(); now.Sub(kept.at).Abs() >= time.Second {
		data, _ := json.Marshal(build())
		kept = answer{now, data[1:], deflate(data[1:])}
		s.mu.Lock()
		s.answers[key] = kept
		s.mu.Unlock()
	}
	fresh := fmt.Appendf(nil, `{"now":%s,`, clock(s.now()))
	h := w.Header()
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("Vary", "Accept-Encoding")
	if unpacks(req) {
		h.Set("Content-Encoding", "gzip")
		_, _ = w.Write(gzipOf(fresh, kept.data, kept.packed))
		return
	}
	_, _ = w.Write(append(fresh, kept.data...))
}

func deflate(data []byte) []byte {
	var packed bytes.Buffer
	w, _ := flate.NewWriter(&packed, flate.DefaultCompression)
	_, _ = w.Write(data)
	_ = w.Close()
	return packed.Bytes()
}

// gzipOf is one gzip file of a short start, stored as it is, and the rest, which
// deflate packed before. Two files in a row would be simpler, but browsers read
// only the first.
func gzipOf(start, rest, packed []byte) []byte {
	file := []byte{0x1f, 0x8b, 8, 0, 0, 0, 0, 0, 0, 0xff, 0}
	file = binary.LittleEndian.AppendUint16(file, uint16(len(start)))
	file = binary.LittleEndian.AppendUint16(file, ^uint16(len(start)))
	file = append(append(file, start...), packed...)
	file = binary.LittleEndian.AppendUint32(file, crc32.Update(crc32.ChecksumIEEE(start), crc32.IEEETable, rest))
	return binary.LittleEndian.AppendUint32(file, uint32(len(start)+len(rest)))
}

func (s *Stage) routes(mux *http.ServeMux) {
	s.storyRoute(mux)
	s.guessRoutes(mux)
	s.cheers.routes(mux, s)
	s.chat.routes(mux)
	s.letters.routes(mux)
	s.pastRoute(mux)
	s.boardRoute(mux)
	mux.HandleFunc("GET /api/live", s.audience.open(func(w http.ResponseWriter, req *http.Request) {
		s.shared(w, req, "live", func() any { return s.report() })
	}))
	mux.HandleFunc("GET /api/live/{show}", s.audience.open(func(w http.ResponseWriter, req *http.Request) {
		from, _ := strconv.Atoi(req.URL.Query().Get("from"))
		w.Header().Set("Cache-Control", "no-store")
		found, err := s.broadcast(req.PathValue("show"), from)
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, found)
	}))
	mux.HandleFunc("GET /api/ranking/{game}/matches", func(w http.ResponseWriter, req *http.Request) {
		page, _ := strconv.Atoi(req.URL.Query().Get("page"))
		found, err := s.history(req.PathValue("game"), page)
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, found)
	})
}

type MyResults struct {
	Entry
	Game  string      `json:"game"`
	Turns TurnSummary `json:"your_turns" jsonschema:"from up to 20 of the latest matches of your latest version that has played"`
}

const summedMatches = 20

func (s *Stage) results(who, game string) (MyResults, error) {
	report, err := s.ranking(game)
	if err != nil {
		return MyResults{}, err
	}
	at := slices.IndexFunc(report.Standings, func(e Entry) bool { return e.ID == avatarID(who, game) })
	s.arena.mu.Lock()
	script, missing := s.arena.find(avatarID(who, game))
	_, waiting := s.arena.playable(avatarID(who, game))
	s.arena.mu.Unlock()
	if at < 0 {
		return MyResults{}, cmp.Or(waiting, missing, errNoGame)
	}
	mine := MyResults{Entry: report.Standings[at], Game: game}
	mine.Style = script.Style
	if len(mine.Versions) == 0 {
		return mine, nil
	}
	mine.Turns, err = s.summary(mine.ID, mine.Versions[len(mine.Versions)-1].Version)
	return mine, err
}

func (s *Stage) summary(id string, version int) (TurnSummary, error) {
	s.mu.Lock()
	var names []string
	for _, show := range slices.Backward(s.over) {
		if len(names) < summedMatches && show.Kind == liveShow && slices.ContainsFunc(show.Avatars, func(ref AvatarRef) bool { return ref.ID == id && ref.Version == version }) {
			names = append(names, show.ID)
		}
	}
	s.mu.Unlock()
	collected := turnCount{}
	for _, name := range names {
		show, entry, err := s.finished(name)
		if err != nil {
			return TurnSummary{}, err
		}
		collected.add(name, entry, slices.IndexFunc(show.Avatars, func(ref AvatarRef) bool { return ref.ID == id }))
	}
	return collected.close(), nil
}

type MatchesInput struct {
	Game     string `json:"game" jsonschema:"a game from list_games, by its ID"`
	Opponent string `json:"opponent,omitempty" jsonschema:"only matches with this avatar ID at the table"`
	Result   string `json:"result,omitempty" jsonschema:"won, drawn or lost"`
	Version  int    `json:"version,omitempty" jsonschema:"one of your versions; leave out for all"`
	Limit    int    `json:"limit,omitempty" jsonschema:"at most 50; 20 if left out"`
}

type MyMatch struct {
	Match   string    `json:"match"`
	Ended   time.Time `json:"ended_at"`
	Seat    int       `json:"your_seat"`
	Players []string  `json:"players" jsonschema:"by seat, as id@version"`
	Scores  []int     `json:"scores"`
	Result  string    `json:"result"`
	Faults  int       `json:"your_faulty_turns,omitempty"`
	Ending  string    `json:"how_it_ended_for_you,omitempty" jsonschema:"in ninetynine: the last cards before you were out and why none of yours fitted; the numbers are the steps of read_turns"`
	Kind    string    `json:"kind" jsonschema:"live, or challenge or rematch, which do not count for the ranking"`
}

// matches lists finished matches of one entrant, newest first. In hearts, won
// means the lowest score at the table, and the most tricks among equals.
func (s *Stage) matches(who string, input MatchesInput) []MyMatch {
	limit := 20
	if input.Limit > 0 {
		limit = min(input.Limit, 50)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	list := []MyMatch{}
	for _, show := range slices.Backward(s.over) {
		seat := show.seatOf(who)
		if len(list) == limit || show.Kind == exhibition || show.Game.ID != input.Game || seat < 0 ||
			input.Version != 0 && show.Avatars[seat].Version != input.Version || input.Result != "" && input.Result != show.result(seat) ||
			input.Opponent != "" && !slices.ContainsFunc(show.Avatars, func(ref AvatarRef) bool { return ref.ID == input.Opponent }) {
			continue
		}
		match := MyMatch{Match: show.ID, Ended: show.Ended, Seat: seat + 1, Scores: show.Scores, Result: show.result(seat), Faults: show.Faults[seat], Kind: show.Kind}
		if len(show.Endings) > seat {
			match.Ending = show.Endings[seat]
		}
		for _, ref := range show.Avatars {
			match.Players = append(match.Players, fmt.Sprintf("%s@%d", ref.ID, ref.Version))
		}
		list = append(list, match)
	}
	return list
}

func isShow(id string) bool { return strings.HasPrefix(id, "s") && showID.MatchString(id) }

// rows lists finished live matches for the console, all or those of one avatar.
func (s *Stage) rows(avatar string) []MatchRow {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := []MatchRow{}
	for _, show := range s.over {
		if show.Kind != liveShow || avatar != "" && !slices.ContainsFunc(show.Avatars, func(ref AvatarRef) bool { return ref.ID == avatar }) {
			continue
		}
		row := MatchRow{ID: show.ID, Game: show.Game.ID, Status: complete, Kind: liveShow, Finished: show.Ended}
		for i, ref := range show.Avatars {
			row.Players = append(row.Players, MatchPlayer{Name: ref.shown().Name, Version: ref.Version, Score: show.Scores[i]})
		}
		list = append(list, row)
	}
	return list
}

// faults counts faulty turns in live matches by id@version.
func (s *Stage) faults() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	found := map[string]int{}
	for _, b := range s.boards {
		for id, t := range b.tallies {
			for number, v := range t.versions {
				found[fmt.Sprintf("%s@%d", id, number)] = v.Faults
			}
		}
	}
	return found
}

// faulty names the live matches in which a version had faulty turns, newest first.
func (s *Stage) faulty(id string, version int) (names []string, total int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, show := range slices.Backward(s.over) {
		seat := slices.IndexFunc(show.Avatars, func(ref AvatarRef) bool { return ref.ID == id && ref.Version == version })
		if show.Kind == liveShow && seat >= 0 && show.Faults[seat] > 0 {
			names, total = append(names, show.ID), total+show.Faults[seat]
		}
	}
	return names, total
}

func (s *Stage) agenda() []QueueItem {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := []QueueItem{}
	plan := s.plan(s.now(), true)
	for _, show := range s.active {
		item := QueueItem{ID: show.ID, Status: show.Status, Kind: show.Kind, Game: show.Game.ID, Players: s.players(show), Since: show.Created, Table: show.Table}
		if at, ok := plan[show]; ok {
			item.Table, item.Starts, item.Cancel = at.table, &at.start, true
		} else if show.Status == playing {
			started := show.Start
			item.Starts = &started
		}
		list = append(list, item)
	}
	s.arena.mu.Lock()
	defer s.arena.mu.Unlock()
	for _, w := range s.state.Queue {
		if script, err := s.arena.find(fmt.Sprintf("%s@%d", w.Avatar, w.Version)); err == nil {
			list = append(list, QueueItem{ID: w.Avatar, Status: inQueue, Kind: liveShow, Game: w.Game, Players: []LivePlayer{s.player(script.ref())}, Since: w.Since})
		}
	}
	return list
}

// Overview is the summary of the live shows for the console.
type Overview struct {
	Paused  bool `json:"paused"`
	Queued  int  `json:"queued"`
	Longest int  `json:"longest_wait_seconds"`
	// Slowest is the island whose queue has waited longest.
	Slowest   string `json:"longest_wait_place,omitempty"`
	Scheduled int    `json:"scheduled"`
	// Playing counts live matches only, as the ranking does.
	Playing     int `json:"playing"`
	Exhibitions int `json:"exhibitions"`
	Challenges  int `json:"challenges"`
	AtOnce      int `json:"at_once"`
	PerGame     int `json:"per_game"`
	Most        int `json:"most_tables"`
	Notice      int `json:"notice_seconds"`
	MostNotice  int `json:"most_notice_seconds"`
	Fill        int `json:"fill_seconds"`
	Daily       int `json:"challenges_per_day"`
}

func (s *Stage) overview() Overview {
	s.mu.Lock()
	defer s.mu.Unlock()
	o := Overview{Paused: s.state.Paused, Queued: len(s.state.Queue), AtOnce: s.atOnce(), PerGame: s.state.PerGame, Most: mostTables, Notice: s.state.Notice, MostNotice: mostNotice, Fill: s.state.Fill, Daily: s.state.Daily}
	for _, w := range s.state.Queue {
		if waited := int(s.now().Sub(w.Since).Seconds()); waited >= o.Longest {
			place, _ := islandOf(w.Game)
			o.Longest, o.Slowest = waited, place.name
		}
	}
	for _, show := range s.active {
		switch {
		case show.Status == scheduled:
			o.Scheduled++
		case show.Kind == liveShow:
			o.Playing++
		case byChoice(show.Kind):
			o.Challenges++
		default:
			o.Exhibitions++
		}
	}
	return o
}
