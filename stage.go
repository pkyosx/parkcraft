package main

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"math/rand/v2"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"ai-resort/internal/avatar"
	"ai-resort/internal/hearts"
	"ai-resort/internal/spec"
)

// island is where one game is played, with everything that differs from game to
// game in queueing, showing and rating.
type island struct {
	game, name string
	// intro is the time before the first move, step the time between moves and
	// rest the extra time after a trick.
	intro, step, rest time.Duration
	// events is how many a match usually has. Public times are guessed from it,
	// because the real length would tell how a match ends.
	events int
	// enough matches earn a place in the ranking.
	enough       int
	doubt, floor float64
	lowWins      bool
	// house holds the fixed ratings of our own scripts, from the official matches
	// r1 and r8.
	house map[string]float64
}

var islands = []island{
	{game: "reversi", name: "黑白棋島", intro: 4500 * time.Millisecond, step: 1500 * time.Millisecond, events: 61, enough: 10, doubt: 250, floor: 60,
		house: map[string]float64{"reversi-corner": 1135, "reversi-mobility": 1443, "reversi-scout": 1538, "reversi-search": 1884}},
	{game: "hearts", name: "傷心小棧島", intro: 4 * time.Second, step: 2 * time.Second, rest: time.Second, events: 57, enough: 20, doubt: 120, floor: 30, lowWins: true,
		house: map[string]float64{"hearts-cautious": 1431, "hearts-planner": 1527, "hearts-memory": 1542}},
}

const (
	liveShow   = "live"
	exhibition = "exhibition"

	scheduled = "scheduled"
	playing   = "playing"
	over      = "over"
	calledOff = "called_off"

	gather = time.Minute
	fillUp = 90 * time.Second
	// liveDelay is how far viewers are behind the server. Nothing that tells a
	// result comes out before they have seen the last move.
	liveDelay = 8 * time.Second
	// resultHold keeps the final position on the table.
	resultHold  = liveDelay
	readyBefore = 30 * time.Second
	// callBefore gives players time to walk to the table.
	callBefore   = time.Minute
	clearTable   = time.Minute
	keptShows    = 10 * time.Minute
	leavePause   = 5 * time.Minute
	leavesPerDay = 3
	// shortWait is how much longer entrants may wait so that a table is not empty.
	shortWait = 15 * time.Second

	retryAfter      = 30 * time.Second
	mostTries       = 6
	mostFailures    = 2
	keptExhibitions = 50
	keptNews        = 20
	mostTables      = 20
)

func (i island) offsets(count int) []time.Duration {
	list := make([]time.Duration, count)
	for n := 1; n < count; n++ {
		list[n] = list[n-1] + i.step
		if n == 1 {
			list[n] = i.intro
		}
		// Hearts opens with the deal and four passes; then tricks have four cards.
		if n > 5 && (n-5)%hearts.Seats == 0 {
			list[n] += i.rest
		}
	}
	return list
}

func (i island) usual() time.Duration { return i.offsets(i.events)[i.events-1] }

// Waiter is an entrant's avatar in a queue. Its version is fixed on joining.
type Waiter struct {
	Entrant string    `json:"entrant"`
	Avatar  string    `json:"avatar"`
	Version int       `json:"version"`
	Game    string    `json:"game"`
	Since   time.Time `json:"since"`
	// First puts players of a show that was called off ahead of all others.
	First bool `json:"first,omitempty"`
	// Failed counts matches that could not be played.
	Failed int `json:"failed,omitempty"`
}

// Table has a number for good, whatever the settings say later.
type Table struct {
	Number int    `json:"number"`
	Game   string `json:"game"`
	Nth    int    `json:"nth"`
}

type News struct {
	Time    time.Time `json:"time"`
	Type    string    `json:"type"`
	Name    string    `json:"name"`
	Author  string    `json:"author,omitempty"`
	Game    string    `json:"game"`
	Version int       `json:"version,omitempty"`
	From    string    `json:"from,omitempty"`
	To      string    `json:"to,omitempty"`
}

type stageState struct {
	Paused bool `json:"paused"`
	// AtOnce is how many tables play at the same time, PerGame how many of them
	// may play the same game.
	AtOnce  int                    `json:"at_once"`
	PerGame int                    `json:"per_game"`
	Tables  []Table                `json:"tables"`
	Queue   []Waiter               `json:"queue"`
	Left    map[string][]time.Time `json:"left"`
	News    []News                 `json:"news"`
	// Dropped tells entrants why they lost their place in a queue.
	Dropped map[string]string `json:"dropped,omitempty"`
}

func (s stageState) clone() stageState {
	s.Tables, s.Queue, s.News = slices.Clone(s.Tables), slices.Clone(s.Queue), slices.Clone(s.News)
	s.Left, s.Dropped = maps.Clone(s.Left), maps.Clone(s.Dropped)
	return s
}

// Show is one match with a time on a table. It is played shortly before it
// starts and then shown move by move, so its result is known here long before
// anybody may read it.
type Show struct {
	ID      string          `json:"id"`
	Kind    string          `json:"kind"`
	Game    Release         `json:"game"`
	Rules   json.RawMessage `json:"rules"`
	Spec    string          `json:"spec"`
	Limits  avatar.Limits   `json:"limits"`
	Avatars []AvatarRef     `json:"avatars"`
	Pairing Pairing         `json:"pairing"`
	Waiters []Waiter        `json:"waiters,omitempty"`
	Status  string          `json:"status"`
	Created time.Time       `json:"created"`
	Table   int             `json:"table,omitempty"`
	Start   time.Time       `json:"start,omitzero"`
	Ended   time.Time       `json:"ended,omitzero"`
	Scores  []int           `json:"scores,omitempty"`
	Winners []int           `json:"winners,omitempty"`
	Faults  []int           `json:"faults,omitempty"`
	Error   string          `json:"error,omitempty"`

	spec    *spec.Spec
	ready   bool
	offsets []time.Duration
	events  []json.RawMessage
	tries   int
	tried   time.Time
	// log is kept here until the show has a name.
	log Log
}

func (show *Show) result(seat int) string {
	switch {
	case slices.Contains(show.Winners, seat+1):
		return "won"
	case len(show.Winners) == 0:
		return "drawn"
	}
	return "lost"
}

func (show *Show) end() time.Time { return show.Start.Add(show.offsets[len(show.offsets)-1]) }

func (show *Show) aired(now time.Time) int {
	count := 0
	for count < len(show.offsets) && !show.Start.Add(show.offsets[count]).After(now) {
		count++
	}
	return count
}

func (show *Show) seatOf(entrant string) int {
	return slices.IndexFunc(show.Avatars, func(ref AvatarRef) bool { return ref.Author.ID == entrant })
}

// Stage runs the live shows: queues, the schedule, the tables and the ratings.
// Its lock is always taken before the arena's.
type Stage struct {
	arena *Arena
	store *store
	now   func() time.Time
	// audience has its own lock.
	audience *audience

	mu     sync.Mutex
	state  stageState
	last   int
	active []*Show
	over   []*Show
	logs   map[string]Log
	specs  map[string]*spec.Spec
	boards map[string]*board
	on     map[int]*Show
	// next has an exhibition of each game that is ready but not announced yet.
	next      map[string]*Show
	computing bool
	clocked   time.Time
	// held is when a game may be scheduled again after that has failed.
	held map[string]time.Time
	// latest and played are kept up to date so that no request has to go through
	// every show there ever was.
	latest map[string]*Show
	played map[string][]*Show

	answers map[string]answer
}

var showID = regexp.MustCompile(`^s\d+$`)

func newStage(a *Arena) *Stage {
	s := &Stage{
		arena: a, store: a.store, now: func() time.Time { return a.resort.now() }, audience: newAudience(func() time.Time { return a.resort.now() }),
		state: stageState{AtOnce: max(2, len(islands)), PerGame: 1, Left: map[string][]time.Time{}},
		logs:  map[string]Log{}, specs: map[string]*spec.Spec{}, boards: map[string]*board{}, on: map[int]*Show{}, next: map[string]*Show{}, answers: map[string]answer{},
		held: map[string]time.Time{}, latest: map[string]*Show{}, played: map[string][]*Show{},
	}
	for _, place := range islands {
		s.boards[place.game] = newBoard(place)
	}
	if err := s.store.read(&s.state, "live", "state"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("live shows: %v", err)
	}
	if s.state.Dropped == nil {
		s.state.Dropped = map[string]string{}
	}
	s.store.each("live/specs/*", func(name string, data []byte) error {
		contract, err := spec.Parse(data)
		if err == nil {
			s.specs[name] = contract
		}
		return err
	})
	var clock struct{ At time.Time }
	if err := s.store.read(&clock, "live", "clock"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Printf("live shows go on without counting the time the server was off: %v", err)
	}
	s.store.each("live/shows/*", func(name string, data []byte) error {
		number, _ := strconv.Atoi(strings.TrimPrefix(name, "s"))
		s.last = max(s.last, number)
		show := &Show{}
		if err := json.Unmarshal(data, show); err != nil {
			return err
		}
		if show.ID != name || s.specs[show.Spec] == nil {
			return errors.New("not a complete show")
		}
		show.spec = s.specs[show.Spec]
		switch {
		case a.resort.retired[show.Game.ID]:
		case show.Status == over:
			s.over = append(s.over, show)
		case show.Status != calledOff:
			s.active = append(s.active, show)
		}
		return nil
	})
	slices.SortFunc(s.over, func(x, y *Show) int { return cmp.Or(x.Ended.Compare(y.Ended), s.number(x)-s.number(y)) })
	slices.SortFunc(s.active, func(x, y *Show) int { return s.number(x) - s.number(y) })
	for _, show := range s.over {
		if show.Kind == liveShow {
			s.count(show)
		}
		s.on[show.Table] = show
	}
	off := time.Duration(0)
	if !clock.At.IsZero() {
		off = max(0, s.now().Sub(clock.At))
	}
	s.resume(off)
	// Without this, a server that fails to start would count the same time twice.
	s.wind(s.now())
	s.tidy()
	return s
}

func (s *Stage) number(show *Show) int {
	n, _ := strconv.Atoi(strings.TrimPrefix(show.ID, "s"))
	return n
}

// resume goes on from the moment the server stopped: every time that had not
// come yet moves by as long as the server was off.
func (s *Stage) resume(off time.Duration) {
	for i := range s.state.Queue {
		s.state.Queue[i].Since = s.state.Queue[i].Since.Add(off)
	}
	for _, show := range s.active {
		for i := range show.Waiters {
			show.Waiters[i].Since = show.Waiters[i].Since.Add(off)
		}
		if show.Status == playing {
			show.Start = show.Start.Add(off)
		}
		var entry Log
		err := s.store.read(&entry, "live", "logs", show.ID)
		if err == nil {
			err = s.fill(show, entry)
		}
		switch {
		case show.Status != playing:
		case err == nil:
			s.on[show.Table] = show
		default:
			// The same seed gives the same match.
			log.Printf("show %s starts again: %v", show.ID, err)
			show.Status, show.Table, show.Start = scheduled, 0, time.Time{}
		}
		s.keep(show)
	}
	s.keepState()
}

// tidy brings the parts together that were saved one after the other.
func (s *Stage) tidy() {
	s.state.Queue = slices.DeleteFunc(s.state.Queue, func(w Waiter) bool { return s.showOf(w.Entrant) != nil })
	s.furnish()
	for _, id := range s.waitingIDs() {
		if s.arena.resort.entrants.blocked(id) {
			s.drop(id)
		}
	}
}

func (s *Stage) waitingIDs() []string {
	ids := map[string]bool{}
	for _, w := range s.state.Queue {
		ids[w.Entrant] = true
	}
	for _, show := range s.active {
		for _, w := range show.Waiters {
			ids[w.Entrant] = true
		}
	}
	return slices.Sorted(maps.Keys(ids))
}

// furnish gives every game as many tables as the settings allow.
func (s *Stage) furnish() {
	for nth := 1; nth <= s.state.PerGame; nth++ {
		for _, place := range islands {
			if !slices.ContainsFunc(s.state.Tables, func(t Table) bool { return t.Game == place.game && t.Nth == nth }) {
				s.state.Tables = append(s.state.Tables, Table{len(s.state.Tables) + 1, place.game, nth})
			}
		}
	}
}

func (s *Stage) keep(show *Show) {
	if err := s.store.save(show, "live", "shows", show.ID); err != nil {
		log.Printf("show %s was not saved: %v", show.ID, err)
	}
}

func (s *Stage) keepState() {
	if err := s.store.save(s.state, "live", "state"); err != nil {
		log.Printf("the state of the live shows was not saved: %v", err)
	}
}

// change saves what a person or an AI asked for before it counts.
func (s *Stage) change(edit func(*stageState)) error {
	state := s.state.clone()
	edit(&state)
	if err := s.store.save(state, "live", "state"); err != nil {
		log.Printf("the state of the live shows was not saved: %v", err)
		return errors.New("this could not be saved; try again later")
	}
	s.state = state
	return nil
}

func islandOf(game string) (island, bool) {
	at := slices.IndexFunc(islands, func(i island) bool { return i.game == game })
	if at < 0 {
		return island{}, false
	}
	return islands[at], true
}

// run dresses a show up as a run of one match, which is what the tools for
// replays, turns and retries work on.
func (s *Stage) run(show *Show) Run {
	return Run{
		ID: show.ID, Author: platform, Game: show.Game, Rules: show.Rules, Spec: show.spec, Avatars: show.Avatars,
		Limits: show.Limits, Status: complete, Created: show.Start, Total: 1, Done: 1,
	}
}

// book makes a show from avatars, seated at random.
func (s *Stage) book(kind string, game Release, refs []AvatarRef, now time.Time) (*Show, error) {
	rules, err := rulesOf(game)
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(game.Spec)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(data)
	name := hex.EncodeToString(sum[:8])
	if s.specs[name] == nil {
		if err := s.store.save(game.Spec, "live", "specs", name); err != nil {
			return nil, err
		}
		s.specs[name] = game.Spec
	}
	refs = slices.Clone(refs)
	rand.Shuffle(len(refs), func(i, j int) { refs[i], refs[j] = refs[j], refs[i] })
	seats := make([]int, len(refs))
	for i := range seats {
		seats[i] = i
	}
	show := &Show{
		Kind: kind, Game: game, Rules: rules, Spec: name, spec: s.specs[name], Limits: avatar.DefaultLimits, Avatars: refs, Status: scheduled, Created: now.UTC(),
		Pairing: Pairing{Index: 1, Seats: seats, Seed: freshSeed(), Opening: openingFor(game)},
	}
	show.Game.Rules = nil
	return show, nil
}

func (s *Stage) name(show *Show) {
	s.last++
	show.ID = fmt.Sprintf("s%d", s.last)
}

func (s *Stage) release(game string) (Release, bool) {
	r := s.arena.resort
	r.mu.Lock()
	defer r.mu.Unlock()
	release, ok := r.games[game]
	return release, ok && release.Spec != nil
}

// tick moves everything on to the given time. Nothing else starts, ends or
// schedules a show.
func (s *Stage) tick(now time.Time) {
	s.settle(now)
	s.forget(now)
	s.match(now)
	s.begin(now)
	s.usher(now)
	s.prepare(now)
	if now.Sub(s.clocked) >= 5*time.Second {
		s.wind(now)
	}
}

// wind records that the server is running, for resume.
func (s *Stage) wind(now time.Time) {
	s.clocked = now
	if err := s.store.save(map[string]time.Time{"At": now.UTC()}, "live", "clock"); err != nil {
		log.Printf("the clock of the live shows was not saved: %v", err)
	}
}

func (s *Stage) serve() {
	for range time.Tick(250 * time.Millisecond) {
		s.mu.Lock()
		s.tick(s.now())
		s.mu.Unlock()
		// What is known of viewers goes away even when nobody asks.
		s.audience.count()
	}
}

// settle publishes the results of shows that viewers have seen to the end.
func (s *Stage) settle(now time.Time) {
	for _, show := range slices.Clone(s.active) {
		if show.Status != playing || now.Before(show.end().Add(liveDelay)) {
			continue
		}
		show.Status, show.Ended = over, show.end().UTC()
		s.keep(show)
		s.active = slices.DeleteFunc(s.active, func(other *Show) bool { return other == show })
		s.over = append(s.over, show)
		if show.Kind != liveShow {
			s.prune()
			continue
		}
		before := s.places(show.Game.ID)
		s.count(show)
		title := s.titleOf(show.Game.ID)
		for id, e := range s.places(show.Game.ID) {
			if from, to := before[id].places(), e.places(); !e.House && from != "" && to != "" && from != to {
				s.state.News = append(s.state.News, News{Time: show.Ended, Type: "rank", Name: e.Name, Game: title, From: from, To: to})
			}
		}
		s.state.News = s.state.News[max(0, len(s.state.News)-keptNews):]
		s.keepState()
	}
}

// count takes a finished live show into the ratings.
func (s *Stage) count(show *Show) {
	s.boards[show.Game.ID].add(show)
	s.played[show.Game.ID] = append(s.played[show.Game.ID], show)
	for _, ref := range show.Avatars {
		if ref.Author.ID != "" {
			s.latest[ref.Author.ID] = show
		}
	}
}

// counted tells how many live shows are over, in all and today.
func (s *Stage) counted() (total, today int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	for _, list := range s.played {
		total += len(list)
		for _, show := range slices.Backward(list) {
			if !sameDay(show.Ended, now) {
				break
			}
			today++
		}
	}
	return total, today
}

// forget frees what viewers can no longer ask for.
func (s *Stage) forget(now time.Time) {
	for _, show := range slices.Backward(s.over) {
		if now.Sub(show.Ended) < keptShows {
			continue
		}
		if show.events == nil {
			return
		}
		show.events, show.offsets = nil, nil
	}
}

func (s *Stage) places(game string) map[string]Entry {
	list := map[string]Entry{}
	for _, e := range s.standings(game) {
		list[e.ID] = e
	}
	return list
}

// prune forgets old exhibitions, which go on day and night and count for nothing.
func (s *Stage) prune() {
	count := 0
	for _, show := range s.over {
		if show.Kind == exhibition {
			count++
		}
	}
	s.over = slices.DeleteFunc(s.over, func(show *Show) bool {
		if show.Kind != exhibition || count <= keptExhibitions {
			return false
		}
		count--
		s.discard(show)
		return true
	})
}

// match draws players from the queues. Whoever has waited longest always plays.
func (s *Stage) match(now time.Time) {
	s.weed()
	for _, place := range islands {
		for now.After(s.held[place.game]) && s.arena.resort.controls.allows(islandSwitch+place.game) {
			var line []Waiter
			for _, w := range s.state.Queue {
				if w.Game == place.game {
					line = append(line, w)
				}
			}
			var since []time.Time
			for _, w := range line {
				since = append(since, w.Since)
			}
			slices.SortFunc(since, time.Time.Compare)
			slices.SortStableFunc(line, func(a, b Waiter) int {
				if a.First != b.First {
					if a.First {
						return -1
					}
					return 1
				}
				return a.Since.Compare(b.Since)
			})
			game, open := s.release(place.game)
			if !open || len(line) == 0 {
				break
			}
			seats := seatsOf(game)
			full := len(line) >= seats && now.Sub(since[seats-1]) >= gather
			if !full && now.Sub(since[0]) < fillUp {
				break
			}
			if !s.schedule(game, s.draw(line, seats), now) {
				s.held[place.game] = now.Add(retryAfter)
			}
		}
	}
}

// weed takes players out of the queues whose script cannot be read any more.
func (s *Stage) weed() {
	kept := len(s.state.Queue)
	s.arena.mu.Lock()
	s.state.Queue = slices.DeleteFunc(s.state.Queue, func(w Waiter) bool {
		_, err := s.arena.find(fmt.Sprintf("%s@%d", w.Avatar, w.Version))
		if err != nil {
			log.Printf("%s leaves the queue: %v", w.Entrant, err)
			s.state.Dropped[w.Entrant] = "the version you signed up with can no longer be read; upload your avatar again and join again"
		}
		return err != nil
	})
	s.arena.mu.Unlock()
	if len(s.state.Queue) < kept {
		s.keepState()
	}
}

// draw takes the first in line, then those who are owed a match, then others at
// random, if possible not those the first one has just met.
func (s *Stage) draw(line []Waiter, seats int) []Waiter {
	met := map[string]bool{}
	for _, show := range slices.Backward(s.over) {
		if show.Kind == liveShow && show.Game.ID == line[0].Game && show.seatOf(line[0].Entrant) >= 0 {
			for _, ref := range show.Avatars {
				met[ref.ID] = true
			}
			break
		}
	}
	others := slices.Clone(line[1:])
	rand.Shuffle(len(others), func(i, j int) { others[i], others[j] = others[j], others[i] })
	slices.SortStableFunc(others, func(a, b Waiter) int {
		switch {
		case a.First != b.First && a.First:
			return -1
		case a.First != b.First:
			return 1
		case met[a.Avatar] == met[b.Avatar]:
			return 0
		case met[b.Avatar]:
			return -1
		}
		return 1
	})
	return append([]Waiter{line[0]}, others[:min(len(others), seats-1)]...)
}

func (s *Stage) schedule(game Release, players []Waiter, now time.Time) bool {
	fail := func(err error) bool {
		log.Printf("a live show of %s was not scheduled: %v", game.ID, err)
		return false
	}
	var refs []AvatarRef
	s.arena.mu.Lock()
	for _, w := range players {
		script, err := s.arena.find(fmt.Sprintf("%s@%d", w.Avatar, w.Version))
		if err != nil {
			s.arena.mu.Unlock()
			return fail(err)
		}
		refs = append(refs, script.ref())
	}
	s.arena.mu.Unlock()
	house := s.arena.houseScripts(game)
	missing := seatsOf(game) - len(refs)
	if missing > len(house) {
		return fail(errors.New("not enough players of our own"))
	}
	for _, at := range rand.Perm(len(house))[:missing] {
		refs = append(refs, house[at].ref())
	}
	show, err := s.book(liveShow, game, refs, now)
	if err != nil {
		return fail(err)
	}
	show.Waiters = players
	s.name(show)
	if err := s.store.save(show, "live", "shows", show.ID); err != nil {
		return fail(err)
	}
	s.active = append(s.active, show)
	s.state.Queue = slices.DeleteFunc(s.state.Queue, func(w Waiter) bool { return s.showOf(w.Entrant) == show })
	s.keepState()
	return true
}

func (s *Stage) showOf(entrant string) *Show {
	for _, show := range s.active {
		if show.Kind == liveShow && show.seatOf(entrant) >= 0 {
			return show
		}
	}
	return nil
}

func (s *Stage) waiting() []*Show {
	return slices.DeleteFunc(slices.Clone(s.active), func(show *Show) bool { return show.Status != scheduled })
}

type slot struct {
	table int
	start time.Time
}

// plan foretells table and time of every scheduled show, in order. For the
// public it knows only the usual length of a match, until viewers have seen the
// last move.
func (s *Stage) plan(now time.Time, public bool) map[*Show]slot {
	return s.planned(s.waiting(), now, public)
}

func (s *Stage) planned(shows []*Show, now time.Time, public bool) map[*Show]slot {
	free := map[int]time.Time{}
	var busy []time.Time
	for number, show := range s.on {
		until := show.Ended
		if show.Status == playing {
			if until = show.end(); public && now.Before(until.Add(liveDelay)) {
				until = show.Start.Add(s.boards[show.Game.ID].island.usual())
				if until.Before(now) {
					until = now
				}
			}
		}
		if until = until.Add(resultHold); until.After(now) {
			free[number] = until
			busy = append(busy, until)
		}
	}
	slices.SortFunc(busy, time.Time.Compare)
	busy = busy[max(0, len(busy)-s.state.AtOnce):]
	for len(busy) < s.state.AtOnce {
		busy = append([]time.Time{now}, busy...)
	}
	later := func(a, b time.Time) time.Time {
		if a.After(b) {
			return a
		}
		return b
	}
	plan := map[*Show]slot{}
	for _, show := range shows {
		var best slot
		for _, table := range s.state.Tables {
			if table.Game != show.Game.ID || table.Nth > s.state.PerGame {
				continue
			}
			from := show.Created
			if show.Kind == liveShow {
				from = from.Add(callBefore)
			}
			if start := later(later(now, from), later(free[table.Number], busy[0])); best.table == 0 || start.Before(best.start) {
				best = slot{table.Number, start}
			}
		}
		if best.table == 0 {
			continue
		}
		plan[show] = best
		until := best.start.Add(s.boards[show.Game.ID].island.usual() + resultHold)
		free[best.table], busy[0] = until, until
		slices.SortFunc(busy, time.Time.Compare)
	}
	return plan
}

// begin puts shows on air that are ready and have a free table.
func (s *Stage) begin(now time.Time) {
	s.makeWay(now)
	held := map[string]bool{}
	for _, show := range s.waiting() {
		plan := s.plan(now, false)
		if at, ok := plan[show]; ok && show.ready && !held[show.Game.ID] && !at.start.After(now) {
			s.air(show, at.table, now)
		} else {
			// Shows of one game keep their order.
			held[show.Game.ID] = true
		}
	}
	for _, place := range islands {
		if show := s.next[place.game]; show != nil && show.ready && s.vacant(place, now) {
			s.announce(show, now)
		}
	}
}

func (s *Stage) announce(show *Show, now time.Time) {
	delete(s.next, show.Game.ID)
	s.name(show)
	if err := s.store.save(show.log, "live", "logs", show.ID); err != nil {
		log.Printf("an exhibition was not saved: %v", err)
		return
	}
	if s.store == nil {
		s.logs[show.ID] = show.log
	}
	show.log, show.Created = Log{}, now.UTC()
	s.active = append(s.active, show)
	s.keep(show)
}

// occupying are the shows that are on, still on their table or announced.
func (s *Stage) occupying(now time.Time) []*Show {
	shows := s.waiting()
	for _, show := range s.on {
		if show.Status == playing || now.Before(show.Ended.Add(resultHold)) {
			shows = append(shows, show)
		}
	}
	return shows
}

// vacant tells whether a game has a table for an exhibition that would not keep
// entrants waiting.
func (s *Stage) vacant(place island, now time.Time) bool {
	game, open := s.release(place.game)
	shows := s.occupying(now)
	if !open || len(shows) >= s.state.AtOnce || !s.arena.resort.controls.allows(islandSwitch+place.game) {
		return false
	}
	tables := 0
	for _, table := range s.state.Tables {
		if table.Game == place.game && table.Nth <= s.state.PerGame {
			tables++
		}
	}
	for _, show := range shows {
		if show.Game.ID == place.game {
			tables--
		}
	}
	if tables < 1 {
		return false
	}
	var since []time.Time
	for _, w := range s.state.Queue {
		if w.Game == place.game {
			since = append(since, w.Since)
		}
	}
	slices.SortFunc(since, time.Time.Compare)
	draw, fill := drawing(since, seatsOf(game))
	if draw == nil {
		draw = fill
	}
	return draw == nil || !now.Add(place.usual()+resultHold).After(draw.Add(shortWait))
}

// makeWay calls announced exhibitions off that stand in the way of entrants: on
// a table of the same game, or on the last places that are free at all.
func (s *Stage) makeWay(now time.Time) {
	waiting := s.waiting()
	over := len(s.occupying(now)) - s.state.AtOnce
	wanted := map[string]bool{}
	for _, show := range waiting {
		if show.Kind == liveShow {
			wanted[show.Game.ID] = true
		}
	}
	for _, show := range slices.Backward(waiting) {
		if show.Kind == exhibition && len(wanted) > 0 && (wanted[show.Game.ID] || over > 0) {
			s.callOff(show)
			over--
		}
	}
}

func (s *Stage) air(show *Show, table int, now time.Time) {
	show.Status, show.Table, show.Start = playing, table, now.UTC()
	s.on[table] = show
	s.keep(show)
}

// prepare plays the next match that will soon be on, one at a time.
func (s *Stage) prepare(now time.Time) {
	if s.computing {
		return
	}
	due := func(show *Show) bool { return !show.ready && now.Sub(show.tried) >= retryAfter }
	plan := s.plan(now, false)
	for _, show := range s.waiting() {
		if at, ok := plan[show]; ok && due(show) && at.start.Sub(now) <= readyBefore {
			s.compute(show, now)
			return
		}
	}
	for _, place := range islands {
		if !s.arena.resort.controls.allows(islandSwitch + place.game) {
			delete(s.next, place.game)
			continue
		}
		if s.next[place.game] == nil {
			s.next[place.game] = s.exhibit(place, now)
		}
		if show := s.next[place.game]; show != nil && due(show) {
			s.compute(show, now)
			return
		}
	}
}

// exhibit books a match between avatars of the park, as far as it has enough.
func (s *Stage) exhibit(place island, now time.Time) *Show {
	game, open := s.release(place.game)
	if !open {
		return nil
	}
	var refs []AvatarRef
	house := s.arena.houseScripts(game)
	for _, at := range rand.Perm(len(house))[:min(len(house), seatsOf(game))] {
		refs = append(refs, house[at].ref())
	}
	// An exhibition counts for nothing, so the yardstick may take a last free seat.
	if spare, ok := s.arena.yardstick(game); ok && len(refs) == seatsOf(game)-1 {
		refs = append(refs, spare)
	}
	if len(refs) < seatsOf(game) {
		return nil
	}
	show, err := s.book(exhibition, game, refs, now)
	if err != nil {
		log.Printf("no exhibition: %v", err)
		return nil
	}
	return show
}

func (s *Stage) compute(show *Show, now time.Time) {
	s.computing, show.tried = true, now
	show.tries++
	run := s.run(show)
	go func() {
		entry, err := s.arena.once(&run, show.Pairing)
		s.mu.Lock()
		defer s.mu.Unlock()
		s.computing = false
		if show.Status != scheduled {
			return
		}
		if err == nil && entry.Error == "" {
			err = s.fill(show, entry)
		}
		if err == nil && entry.Error == "" && show.ID != "" {
			err = s.store.save(entry, "live", "logs", show.ID)
		}
		switch {
		case err != nil:
			show.ready = false
			log.Printf("show %s could not be played: %v", show.ID, err)
			if show.tries < mostTries {
				return
			}
			entry.Error = "the match could not be played"
		case entry.Error == "":
			if show.ID == "" {
				show.log = entry
				return
			}
			if s.store == nil {
				s.logs[show.ID] = entry
			}
			s.keep(show)
			return
		}
		log.Printf("show %s was called off: %s", show.ID, entry.Error)
		if show.ID == "" {
			delete(s.next, show.Game.ID)
			return
		}
		show.Error = entry.Error
		s.excuse(show)
	}()
}

// fill takes over the result of a match and what will be shown of it.
func (s *Stage) fill(show *Show, entry Log) error {
	events, err := s.events(show, entry)
	if err != nil {
		return err
	}
	show.events, show.offsets = events, s.boards[show.Game.ID].island.offsets(len(events))
	show.Scores, show.Winners, show.Faults = entry.Scores, entry.Winners, make([]int, len(show.Avatars))
	for _, step := range entry.Steps {
		if step.Fault != "" || step.Refusals > 0 {
			show.Faults[step.Seat-1]++
		}
	}
	show.ready = true
	return nil
}

// record rebuilds the public account of a show.
func (s *Stage) record(show *Show, entry Log) (any, error) {
	run := s.run(show)
	job, err := s.arena.job(&run)
	if err != nil {
		return nil, err
	}
	entry.Steps = slices.Clone(entry.Steps)
	for i := range entry.Steps {
		if step := &entry.Steps[i]; show.Avatars[step.Seat-1].Author.ID != "" {
			step.Detail = nil
		}
	}
	t, err := job.rebuild(show.ID, entry, len(entry.Steps), show.Start)
	if err != nil {
		return nil, err
	}
	return t.replay(), nil
}

// events are what the audience sees while a show is on, without the reasons for
// refused moves, which can hint at hidden cards.
func (s *Stage) events(show *Show, entry Log) ([]json.RawMessage, error) {
	record, err := s.record(show, entry)
	if err != nil {
		return nil, err
	}
	var list []json.RawMessage
	add := func(event any) {
		data, _ := json.Marshal(event)
		list = append(list, data)
	}
	switch record := record.(type) {
	case Match:
		for _, event := range record.Events {
			event.Turn = event.masked()
			add(event)
		}
	case HeartsRecord:
		for _, event := range record.Events {
			event.Turn = event.masked()
			add(event)
		}
	default:
		err = errors.New("this game cannot be shown")
	}
	return list, err
}

// callOff takes a scheduled show back. The caller decides who queues again.
func (s *Stage) callOff(show *Show) {
	show.Status = calledOff
	s.active = slices.DeleteFunc(s.active, func(other *Show) bool { return other == show })
	if show.Kind == exhibition {
		s.discard(show)
		return
	}
	s.keep(show)
}

// discard removes an exhibition. Nobody misses one, and they go on day and night.
func (s *Stage) discard(show *Show) {
	delete(s.logs, show.ID)
	s.store.remove("live", "shows", show.ID)
	s.store.remove("live", "logs", show.ID)
}

// cancel calls a show off before it starts. Its players keep their waiting time,
// so they are first in line again.
func (s *Stage) cancel(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	at := slices.IndexFunc(s.active, func(show *Show) bool { return show.ID == id && show.Status == scheduled })
	if at < 0 {
		return errors.New("no scheduled show with that ID")
	}
	s.giveBack(s.active[at], "")
	return nil
}

func (s *Stage) giveBack(show *Show, without string) {
	for _, w := range show.Waiters {
		if w.Entrant != without {
			w.First = true
			s.state.Queue = append(s.state.Queue, w)
		}
	}
	s.keepState()
	s.callOff(show)
}

// excuse calls off a show that could not be played. It is not known whose script
// is to blame, so everybody gets another chance, but not without end.
func (s *Stage) excuse(show *Show) {
	for _, w := range show.Waiters {
		if w.Failed++; w.Failed >= mostFailures {
			s.state.Dropped[w.Entrant] = "your last matches could not be played, perhaps because your avatar takes too long; check it with try_avatar and join again"
			continue
		}
		w.First = true
		s.state.Queue = append(s.state.Queue, w)
	}
	s.keepState()
	s.callOff(show)
}

// drop takes an entrant out of the queue and the schedule. A show that is on
// goes on and counts.
func (s *Stage) drop(entrant string) {
	s.state.Queue = slices.DeleteFunc(s.state.Queue, func(w Waiter) bool { return w.Entrant == entrant })
	if show := s.showOf(entrant); show != nil && show.Status == scheduled {
		s.giveBack(show, entrant)
		return
	}
	s.keepState()
}

func (s *Stage) setPaused(paused bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.change(func(state *stageState) { state.Paused = paused })
}

func (s *Stage) setTables(atOnce, perGame int) error {
	if atOnce < 1 || atOnce > mostTables || perGame < 1 || perGame > mostTables {
		return fmt.Errorf("both numbers must be 1–%d", mostTables)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	before := s.state.clone()
	s.state.AtOnce, s.state.PerGame = atOnce, perGame
	s.furnish()
	after := s.state
	s.state = before
	return s.change(func(state *stageState) { *state = after })
}

// finished finds a show that has been shown to the end. Until then it does not
// exist for anybody.
func (s *Stage) finished(id string) (*Show, Log, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	at := slices.IndexFunc(s.over, func(show *Show) bool { return show.ID == id })
	if at < 0 {
		return nil, Log{}, errors.New("match not found")
	}
	entry, kept := s.logs[id]
	if !kept {
		if err := s.store.read(&entry, "live", "logs", id); err != nil {
			return nil, Log{}, err
		}
	}
	return s.over[at], entry, nil
}

func (s *Stage) replay(id string) (any, error) {
	show, entry, err := s.finished(id)
	if err != nil {
		return nil, err
	}
	record, err := s.record(show, entry)
	offsets := s.boards[show.Game.ID].island.offsets
	switch r := record.(type) {
	case Match:
		r.Show = show.Kind
		for i, offset := range offsets(len(r.Events)) {
			r.Events[i].At = show.Start.Add(offset)
		}
		return r, err
	case HeartsRecord:
		r.Show = show.Kind
		for i, offset := range offsets(len(r.Events)) {
			r.Events[i].At = show.Start.Add(offset)
		}
		return r, err
	}
	return nil, err
}
