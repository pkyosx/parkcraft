package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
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
	return errSignUpFar
}

// taken is the reason why an entrant may not join a queue.
func (s *Stage) taken(entrant string) error {
	if show := s.showOf(entrant); show != nil {
		if show.Status == playing {
			return fmt.Errorf("your avatar is playing %s right now; wait until the match is over", show.Game.ID)
		}
		return fmt.Errorf("your avatar has a scheduled match of %s and can no longer withdraw; wait until it is over", show.Game.ID)
	}
	if at := s.lineOf(entrant); at >= 0 {
		return fmt.Errorf("your avatar is in the queue for %s; use leave_queue first", s.state.Queue[at].Game)
	}
	return nil
}

func (s *Stage) lineOf(entrant string) int {
	return slices.IndexFunc(s.state.Queue, func(w Waiter) bool { return w.Entrant == entrant })
}

var errIslandClosed = errors.New("this island is closed right now; my_status tells when it is open again")

func (s *Stage) join(entrant string, input GameInput) (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, known := islandOf(input.Game); !known {
		return Status{}, errors.New("no such game; join reversi or hearts")
	}
	if at := s.lineOf(entrant); at >= 0 && s.state.Queue[at].Game == input.Game {
		return Status{}, fmt.Errorf("you have already joined and are in the queue for %s; there is nothing more to do", input.Game)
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
		return Status{}, errors.New("sign-ups are paused right now; try again later")
	}
	now := s.now()
	if again := s.mayJoin(entrant); again.After(now) {
		return Status{}, fmt.Errorf("you left a queue a moment ago; you can join again in %d seconds", int(again.Sub(now).Seconds())+1)
	}
	s.arena.mu.Lock()
	script, err := s.arena.find(avatarID(entrant, input.Game))
	s.arena.mu.Unlock()
	if err != nil {
		return Status{}, errors.New("you have no avatar for this game yet; use submit_avatar")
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
	s.arena.isles.signedUp(entrant)
	return s.here(entrant), nil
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
		return Status{}, errors.New("you are not in a queue")
	}
	now := s.now()
	left := slices.DeleteFunc(slices.Clone(s.state.Left[entrant]), func(t time.Time) bool { return now.Sub(t) >= day })
	if len(left) >= leavesPerDay {
		return Status{}, fmt.Errorf("you have left a queue %d times in 24 hours; this match has to be played", leavesPerDay)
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
	Ended time.Time `json:"ended_at"`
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
	Draw    *time.Time `json:"draws_at,omitempty" jsonschema:"when players are drawn from the queue; whoever has waited longest always plays"`
	Fill    *time.Time `json:"fills_at,omitempty" jsonschema:"when our own avatars take the empty seats, unless the table fills up earlier"`
	Starts  *time.Time `json:"starts_at,omitempty" jsonschema:"expected start; it moves when earlier matches take longer"`
	Wait    *int       `json:"starts_in_seconds,omitempty" jsonschema:"seconds until the expected start"`
	Show    string     `json:"show,omitempty"`
	Table   int        `json:"table,omitempty"`
	Now     string     `json:"match_now,omitempty" jsonschema:"what viewers see of your match right now"`
	Again   *time.Time `json:"can_join_at,omitempty" jsonschema:"when you can join a queue again after leaving one"`
	// Dropped is shown to the entrant alone.
	Dropped string     `json:"dropped_from_queue,omitempty" jsonschema:"why you lost your place in the queue"`
	Last    *LastMatch `json:"last,omitempty" jsonschema:"your latest finished match"`
	News    []string   `json:"park_news,omitempty" jsonschema:"what is going on all over the park"`
}

func (s *Stage) status(entrant string) Status {
	now := s.now()
	who, _ := s.arena.resort.entrants.get(entrant)
	at, _ := s.arena.isles.where(entrant)
	report := Status{State: idle, Online: now.Sub(who.Used) < onlineFor, Island: at.Island, Place: at.String()}
	if show := s.showOf(entrant); show != nil {
		report.State, report.Game, report.Version, report.Show = show.Status, show.Game.ID, show.Avatars[show.seatOf(entrant)].Version, show.ID
		if show.Status == playing {
			start := show.Start
			report.Starts, report.Table = &start, show.Table
		} else {
			plan := s.plan(now, true)
			if at, ok := plan[show]; ok {
				start := at.start.UTC()
				report.Starts, report.Table = &start, at.table
			}
		}
	} else if at := s.lineOf(entrant); at >= 0 {
		w := s.state.Queue[at]
		report.State, report.Game, report.Version, report.Since = inQueue, w.Game, w.Version, &w.Since
		if game, open := s.release(w.Game); open {
			var since []time.Time
			for _, other := range s.state.Queue {
				if other.Game == w.Game {
					since = append(since, other.Since)
				}
			}
			slices.SortFunc(since, time.Time.Compare)
			report.Waiting, report.Missing = len(since), max(0, seatsOf(game)-len(since))
			report.Draw, report.Fill = drawing(since, seatsOf(game))
			report.Starts = s.foresee(w, game, since, now)
		}
	} else if !report.Online {
		report.State = offline
	}
	if report.Starts != nil && report.State != playing {
		wait := max(0, int(math.Ceil(report.Starts.Sub(now).Seconds())))
		report.Wait = &wait
	}
	if again := s.mayJoin(entrant); again.After(now) {
		report.Again = &again
	}
	if show := s.latest[entrant]; show != nil {
		report.Last = &LastMatch{show.ID, show.Game.ID, show.Ended}
	}
	return report
}

// here is the status of an entrant who is calling right now.
func (s *Stage) here(entrant string) Status {
	report := s.status(entrant)
	report.Dropped, report.News = s.state.Dropped[entrant], s.arena.resort.controls.news()
	if at := slices.IndexFunc(s.state.Tables, func(t Table) bool { return t.Number == report.Table }); report.State == playing && at >= 0 {
		report.Now = s.sightOf(s.state.Tables[at].Game, s.state.Tables[at].Nth).line
	}
	if report.Online = true; report.State == offline {
		report.State = idle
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
		ref := latest.ref()
		t := b.tallies[id]
		if t == nil {
			t = newBoard(b.island).of(ref)
		}
		e := Entry{
			ID: id, Name: latest.Name, Style: latest.Style, House: ref.House, Disabled: a.disabled(ref), Author: ref.Author,
			Version: latest.Version, Model: latest.Model, Effort: latest.Effort, Rating: tenth(t.rating), Uncertainty: tenth(z95 * t.doubt),
			Matches: t.matches, Opponents: []OpponentScore{}, Versions: []VersionScore{},
		}
		if !e.House {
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
		return Ranking{}, errors.New("no ranking for that game")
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
}

type LivePlayer struct {
	ID      string      `json:"id"`
	Name    string      `json:"name"`
	Version int         `json:"version"`
	House   bool        `json:"house"`
	Model   string      `json:"model,omitempty"`
	Effort  string      `json:"effort,omitempty"`
	Author  *LiveAuthor `json:"author,omitempty"`
	Score   *int        `json:"score,omitempty"`
	Winner  *bool       `json:"winner,omitempty"`
}

func (s *Stage) player(ref AvatarRef) LivePlayer {
	p := LivePlayer{ID: ref.ID, Name: ref.Name, Version: ref.Version, House: ref.House, Model: ref.Model, Effort: ref.Effort}
	if ref.Author.ID != "" {
		who, _ := s.arena.resort.entrants.get(ref.Author.ID)
		p.Author = &LiveAuthor{ref.Author, who.color()}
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

type LiveReport struct {
	// Now is left to the handler: viewers set their clocks by it, so it must
	// not be as old as the kept answer.
	Now      time.Time      `json:"now,omitzero"`
	Delay    int64          `json:"delay_ms"`
	Poll     int64          `json:"poll_ms"`
	Paused   bool           `json:"sign_ups_paused"`
	Tables   []LiveTable    `json:"tables"`
	Schedule []LiveNext     `json:"schedule"`
	Waiting  []LiveQueue    `json:"waiting"`
	Recent   []LiveResult   `json:"recent"`
	News     []News         `json:"news"`
	Totals   map[string]int `json:"totals"`
	// Closed lists islands that take nobody in. Matches that are on go on.
	Closed    []string `json:"closed"`
	Notice    *Notice  `json:"notice"`
	Fireworks *Span    `json:"fireworks"`
	Version   string   `json:"version"`
}

// drawing tells when players are drawn from a queue, given since when each one has
// waited, longest first.
func drawing(since []time.Time, seats int) (draw, fill *time.Time) {
	if len(since) == 0 {
		return nil, nil
	}
	last := since[0].Add(fillUp)
	if len(since) < seats {
		return nil, &last
	}
	if at := since[seats-1].Add(gather); at.Before(last) {
		last = at
	}
	return &last, nil
}

func (s *Stage) report() LiveReport {
	signed := s.arena.signUps()
	total, today := s.arena.resort.matchCount()
	live, liveToday := s.counted()
	avatars := len(s.arena.resort.avatars())
	uploads := s.arena.uploads()
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	park := s.arena.resort.controls
	r := LiveReport{
		Closed: park.closedIslands(), Notice: park.notice(), Fireworks: park.fireworks(),
		Delay: liveDelay.Milliseconds(), Poll: livePoll.Milliseconds(), Paused: s.state.Paused,
		Tables: []LiveTable{}, Schedule: []LiveNext{}, Waiting: []LiveQueue{}, Recent: []LiveResult{}, News: []News{},
		Totals:  map[string]int{"entrants": len(signed.Entrants), "avatars": avatars, "matches": total, "today": today, "live_matches": live, "live_today": liveToday, "online": s.arena.online(), "viewers": s.audience.count()},
		Version: parkVersion,
	}
	plan := s.plan(now, true)
	follow := map[int]time.Time{}
	for _, show := range s.waiting() {
		at, ok := plan[show]
		if !ok {
			continue
		}
		if first, known := follow[at.table]; !known || at.start.Before(first) {
			follow[at.table] = at.start.UTC()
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
		if !open || table.Nth > s.state.PerGame && show == nil {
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
			if script, err := s.arena.find(fmt.Sprintf("%s@%d", w.Avatar, w.Version)); err == nil && w.Game == place.game {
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
			queue.Draw, queue.Fill = drawing(since, queue.Seats)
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
			if script.AuthorName == "" || titles[script.Game] == "" {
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
	b := Broadcast{Show: id, Table: show.Table, Island: show.Game.ID, From: from, Events: []json.RawMessage{}}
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
	at   time.Time
	data []byte
}

// shared answers the same report to everybody who asks within a second, so that
// the number of viewers makes no difference to the matches. Only now is fresh.
func (s *Stage) shared(w http.ResponseWriter, key string, build func() any) {
	s.mu.Lock()
	kept := s.answers[key]
	s.mu.Unlock()
	if now := s.now(); now.Sub(kept.at).Abs() >= time.Second {
		data, _ := json.Marshal(build())
		kept = answer{now, data}
		s.mu.Lock()
		s.answers[key] = kept
		s.mu.Unlock()
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = fmt.Fprintf(w, `{"now":%q,%s`, s.now().UTC().Format(time.RFC3339Nano), kept.data[1:])
}

func (s *Stage) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/live", s.audience.open(func(w http.ResponseWriter, _ *http.Request) {
		s.shared(w, "live", func() any { return s.report() })
	}))
	mux.HandleFunc("GET /api/live/{show}", s.audience.open(func(w http.ResponseWriter, req *http.Request) {
		from, _ := strconv.Atoi(req.URL.Query().Get("from"))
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
	if at < 0 {
		return MyResults{}, errors.New("you have no avatar for this game yet; use submit_avatar")
	}
	mine := MyResults{Entry: report.Standings[at], Game: game}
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
	Game     string `json:"game" jsonschema:"hearts or reversi"`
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
}

// matches lists finished matches of one entrant, newest first. In hearts, won
// means the lowest score at the table.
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
		if len(list) == limit || show.Kind != liveShow || show.Game.ID != input.Game || seat < 0 ||
			input.Version != 0 && show.Avatars[seat].Version != input.Version || input.Result != "" && input.Result != show.result(seat) ||
			input.Opponent != "" && !slices.ContainsFunc(show.Avatars, func(ref AvatarRef) bool { return ref.ID == input.Opponent }) {
			continue
		}
		match := MyMatch{Match: show.ID, Ended: show.Ended, Seat: seat + 1, Scores: show.Scores, Result: show.result(seat), Faults: show.Faults[seat]}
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
			row.Players = append(row.Players, MatchPlayer{Name: ref.Name, Version: ref.Version, Score: show.Scores[i]})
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
	AtOnce      int `json:"at_once"`
	PerGame     int `json:"per_game"`
	Most        int `json:"most_tables"`
}

func (s *Stage) overview() Overview {
	s.mu.Lock()
	defer s.mu.Unlock()
	o := Overview{Paused: s.state.Paused, Queued: len(s.state.Queue), AtOnce: s.state.AtOnce, PerGame: s.state.PerGame, Most: mostTables}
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
		default:
			o.Exhibitions++
		}
	}
	return o
}
