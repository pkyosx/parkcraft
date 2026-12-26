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
	"ai-resort/internal/spec"
)

// island is where one game is played, with everything that differs from game to
// game in queueing, showing and rating.
type island struct {
	game, name string
	// intro is the time before the first move, step the time between moves and
	// rest the extra time after a trick.
	intro, step, rest time.Duration
	// usual is how long a match usually takes. Public times are guessed from it,
	// because the real length would tell how a match ends.
	usual time.Duration
	// enough matches earn a place in the ranking.
	enough       int
	doubt, floor float64
	// early lets players try and upload programs before the island has ever been open.
	early bool
	// tables is how many the island has room for; 0 leaves it to the settings.
	tables int
	// house holds the fixed ratings of our own scripts, from the official matches
	// r1 and r8, and for ninety-nine from 192 more. hearts-moon
	// came later: its 80 matches against the other three were fitted with their
	// ratings unchanged. Those for football come from its tournament test with 16
	// rounds.
	house map[string]float64
	// shown is our avatar in the example of a challenge, where it is not the strongest.
	shown string
}

var islands = []island{
	{game: "reversi", name: "黑白棋島", intro: 4500 * time.Millisecond, step: 1500 * time.Millisecond, usual: 85600*time.Millisecond + 3*momentHold, enough: 10, doubt: 250, floor: 60,
		house: map[string]float64{"reversi-corner": 1135, "reversi-mobility": 1443, "reversi-scout": 1538, "reversi-search": 1884}},
	{game: "hearts", name: "傷心小棧島", intro: 4 * time.Second, step: 2 * time.Second, rest: time.Second, usual: 105*time.Second + momentHold + queenHold, enough: 20, doubt: 120, floor: 30,
		house: map[string]float64{"hearts-cautious": 1431, "hearts-planner": 1527, "hearts-memory": 1542, "hearts-moon": 1496}},
	{game: ninetynineKind, name: "九九島", early: true, intro: 4 * time.Second, step: 1800 * time.Millisecond, rest: 700 * time.Millisecond, usual: 161 * time.Second, enough: 20, doubt: 120, floor: 30,
		house: map[string]float64{"ninetynine-counter": 1499, "ninetynine-pusher": 1487, "ninetynine-saver": 1514}},
	{game: armiesKind, name: "泡泡島", intro: 4 * time.Second, step: 5 * time.Second, rest: 1500 * time.Millisecond, usual: 184 * time.Second, enough: 20, doubt: 250, floor: 60, tables: 1},
	{game: "football", name: "足球島", intro: 6 * time.Second, step: 500 * time.Millisecond, rest: 9 * time.Second, usual: 226 * time.Second, enough: 10, doubt: 250, floor: 60, tables: 1,
		house: map[string]float64{"football-rush": 1569, "football-wall": 1584, "football-passer": 1346}, shown: "football-rush"},
}

// pair names the strongest and the weakest of our own avatars, for an example of a
// challenge; both are empty where there are none.
func (i island) pair() (best, other string) {
	ids := slices.SortedFunc(maps.Keys(i.house), func(a, b string) int { return cmp.Compare(i.house[b], i.house[a]) })
	if len(ids) < 2 {
		return "", ""
	}
	return ids[0], ids[len(ids)-1]
}

// open tells whether the island uses its nth table when every game may have perGame.
func (i island) open(nth, perGame int) bool { return nth <= i.most(perGame) }

func (i island) most(perGame int) int {
	if i.tables > 0 {
		return min(i.tables, perGame)
	}
	return perGame
}

// mates tells whether two places at the table belong together.
func (i island) mates(a, b int) bool {
	team := kindOf(i.game).team
	return a/team == b/team
}

const (
	liveShow   = "live"
	exhibition = "exhibition"

	scheduled = "scheduled"
	playing   = "playing"
	over      = "over"
	calledOff = "called_off"

	gather = time.Minute
	// liveDelay is how far viewers are behind the server. Nothing that tells a
	// result comes out before they have seen the last move.
	liveDelay = 8 * time.Second
	// resultHold keeps the final position on the table, counted from the last move
	// and not from when the result is out. Who looks at a table is liveDelay behind
	// and has only the rest of it.
	resultHold  = 20 * time.Second
	readyBefore = 30 * time.Second
	// callBefore gives players time to walk to the table.
	callBefore   = time.Minute
	clearTable   = time.Minute
	keptShows    = 10 * time.Minute
	leavePause   = 5 * time.Minute
	leavesPerDay = 3

	retryAfter      = 30 * time.Second
	mostTries       = 6
	mostFailures    = 2
	keptExhibitions = 50
	keptNews        = 20
	mostTables      = 6
	usualNotice     = 30
	mostNotice      = 60
)

// offsets are the times of events from the start, given how long each one stays.
func (i island) offsets(pauses []time.Duration) []time.Duration {
	list := make([]time.Duration, len(pauses))
	for n := 1; n < len(list); n++ {
		list[n] = list[n-1] + pauses[n-1]
		if n == 1 {
			list[n] = i.intro
		}
	}
	return list
}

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
	// Again names the show whose players this one wants to meet again. Until they
	// have decided, it is not in line for other matches.
	Again string `json:"again,omitempty"`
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
	// Last is the highest number a show ever had. A show that was called off may
	// leave no file, and its number must not be given to another one.
	Last   int  `json:"last_show,omitempty"`
	Paused bool `json:"paused"`
	// AtOnce is how many exhibitions play at the same time, PerGame how many of them
	// may play the same game.
	AtOnce  int `json:"at_once"`
	PerGame int `json:"per_game"`
	// Notice is how many seconds a show is announced before it starts.
	Notice int      `json:"notice_seconds"`
	Tables []Table  `json:"tables"`
	Queue  []Waiter `json:"queue"`
	// Counted is for the queue.
	Counted Counted                `json:"counted,omitzero"`
	Left    map[string][]time.Time `json:"left"`
	News    []News                 `json:"news"`
	// Dropped tells entrants why they lost their place in a queue.
	Dropped map[string]string `json:"dropped,omitempty"`

	matchmaking
}

func (s stageState) clone() stageState {
	s.Tables, s.Queue, s.News = slices.Clone(s.Tables), slices.Clone(s.Queue), slices.Clone(s.News)
	s.Left, s.Dropped = maps.Clone(s.Left), maps.Clone(s.Dropped)
	s.Challenged = maps.Clone(s.Challenged)
	return s
}

// Counted is the time without a server that has been made up for already. A server that
// is stopped again before it winds the clock must not count that time twice.
type Counted struct {
	Since time.Time `json:"since"`
	Until time.Time `json:"until"`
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
	Endings []string        `json:"endings,omitempty"`
	Error   string          `json:"error,omitempty"`
	Counted Counted         `json:"counted,omitzero"`

	spec    *spec.Spec
	ready   bool
	offsets []time.Duration
	events  []json.RawMessage
	tries   int
	tried   time.Time
	told    alreadyTold
	// booked is the table that players have been told, which stays the same.
	booked int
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

// outcome tells one player in words how the match ended.
func (show *Show) outcome(seat int) string {
	result := show.result(seat)
	mine, others := show.Avatars[seat].shown().Name, []string{}
	for i, ref := range show.Avatars {
		if i != seat {
			others = append(others, fmt.Sprintf("「%s」%d", ref.shown().Name, show.Scores[i]))
		}
	}
	if kind := kindOf(show.Game.Kind); kind.sides != nil {
		mate, rival := seat/kind.team, 1-seat/kind.team
		how := map[string]string{"won": "獲勝", "drawn": "平手", "lost": "落敗"}[result]
		return fmt.Sprintf("「%s」的%s以 %d 比 %d %s，對手是%s。", mine, kind.sides[mate], show.Scores[seat], show.Scores[rival*kind.team], how, kind.sides[rival])
	}
	if len(others) == 1 {
		other := 1 - seat
		how := map[string]string{"won": "贏了", "drawn": "和", "lost": "輸給"}[result] + "「" + show.Avatars[other].shown().Name + "」"
		if result == "drawn" {
			how += "打成平手"
		}
		return fmt.Sprintf("「%s」以 %d 比 %d %s。", mine, show.Scores[seat], show.Scores[other], how)
	}
	return fmt.Sprintf("「%s」%s，得分 %d。其他人：%s。", mine, map[string]string{"won": "獲勝", "drawn": "平手", "lost": "落敗"}[result], show.Scores[seat], strings.Join(others, "、"))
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
	active []*Show
	over   []*Show
	logs   map[string]Log
	specs  map[string]*spec.Spec
	boards map[string]*board
	on     map[int]*Show
	exhibitions
	computing bool
	clocked   time.Time
	// held is when a game may be scheduled again after that has failed.
	held map[string]time.Time
	// latest and played are kept up to date so that no request has to go through
	// every show there ever was.
	latest map[string]*Show
	// networks is where those come from who have challenged.
	networks map[string]string
	// fed is when a network from outside last had a match that counts.
	fed    map[string]time.Time
	played map[string][]*Show
	// perm draws who sits in the matches that the park makes up.
	perm func(n int) []int

	answers map[string]answer
	guesses *guessBook
	viewers *viewers
	cheers  *cheers
	chat    *chat
	letters *letters
}

var showID = regexp.MustCompile(`^s\d+$`)

func newStage(a *Arena) *Stage {
	s := &Stage{
		arena: a, store: a.store, now: func() time.Time { return a.resort.now() }, audience: newAudience(func() time.Time { return a.resort.now() }),
		state: stageState{AtOnce: usualAtOnce, PerGame: 1, Notice: usualNotice, Left: map[string][]time.Time{}},
		logs:  map[string]Log{}, specs: map[string]*spec.Spec{}, boards: map[string]*board{}, on: map[int]*Show{}, answers: map[string]answer{},
		guesses: loadGuesses(a.store), held: map[string]time.Time{}, latest: map[string]*Show{}, networks: map[string]string{}, fed: map[string]time.Time{}, played: map[string][]*Show{}, perm: rand.Perm,
	}
	for _, place := range islands {
		s.boards[place.game] = newBoard(place)
	}
	s.openCrowd()
	s.openMatchmaking()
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
		s.state.Last = max(s.state.Last, number)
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
		switch show.Kind {
		case liveShow:
			s.count(show)
		case challenge, rematch:
			s.remember(show)
		}
		s.on[show.Table] = show
	}
	off := time.Duration(0)
	if !clock.At.IsZero() {
		off = max(0, s.now().Sub(clock.At))
	}
	s.resume(off, clock.At)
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
func (s *Stage) resume(off time.Duration, since time.Time) {
	now := s.now()
	once := func(c *Counted) time.Duration {
		if since.IsZero() || off == 0 {
			return 0
		}
		gone := off
		if c.Since.Equal(since) {
			gone = max(0, now.Sub(c.Until))
		}
		c.Since, c.Until = since, now
		return gone
	}
	gone := once(&s.state.Counted)
	for i := range s.state.Queue {
		s.state.Queue[i].Since = s.state.Queue[i].Since.Add(gone)
	}
	for _, show := range s.active {
		off := once(&show.Counted)
		for i := range show.Waiters {
			show.Waiters[i].Since = show.Waiters[i].Since.Add(off)
		}
		if show.Status == playing {
			show.Start = show.Start.Add(off)
		} else {
			show.Created = show.Created.Add(off)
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

// furnish gives every game as many tables as the settings and challenges allow.
func (s *Stage) furnish() {
	for nth := 1; nth <= max(s.state.PerGame, guestTables); nth++ {
		for _, place := range islands {
			if !s.arena.resort.retired[place.game] && place.open(nth, max(s.state.PerGame, guestTables)) && !slices.ContainsFunc(s.state.Tables, func(t Table) bool { return t.Game == place.game && t.Nth == nth }) {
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
		return errNotSaved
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
		Kind: kind, Game: game, Rules: rules, Spec: name, spec: s.specs[name], Limits: limitsOf(game), Avatars: refs, Status: scheduled, Created: now.UTC(),
		Pairing: Pairing{Index: 1, Seats: seats, Seed: freshSeed(), Opening: openingFor(game)},
	}
	show.Game.Rules = nil
	return show, nil
}

func (s *Stage) name(show *Show) {
	s.state.Last++
	show.ID = fmt.Sprintf("s%d", s.state.Last)
	s.keepState()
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
	s.confine()
	s.expel()
	s.match(now)
	s.begin(now)
	s.usher(now)
	s.prepare(now)
	s.guesses.flush(s.store, now)
	if now.Sub(s.clocked) >= 5*time.Second {
		s.wind(now)
	}
}

// wind records that the server is running, for resume.
func (s *Stage) wind(now time.Time) {
	s.clocked = now
	s.arena.resort.reviews.flush()
	if err := s.store.save(map[string]time.Time{"At": now.UTC()}, "live", "clock"); err != nil {
		log.Printf("the clock of the live shows was not saved: %v", err)
	}
}

func (s *Stage) serve() {
	for range time.Tick(250 * time.Millisecond) {
		s.mu.Lock()
		s.tick(s.now())
		s.mu.Unlock()
		s.tendCrowd(s.now())
		s.arena.resort.papers.tend(s.now())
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
		s.guesses.settle(show)
		if show.Kind != liveShow {
			s.remember(show)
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
	s.remember(show)
}

// remember keeps the latest match of every entrant.
func (s *Stage) remember(show *Show) {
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
	s.reunite(now)
	for _, place := range islands {
		for now.After(s.held[place.game]) && s.allowed(place.game) {
			line, since := s.line(place.game)
			slices.SortStableFunc(line, func(a, b Waiter) int {
				if a.First != b.First {
					if a.First {
						return -1
					}
					return 1
				}
				return s.since(a).Compare(s.since(b))
			})
			game, open := s.release(place.game)
			if !open || len(line) == 0 {
				break
			}
			seats := seatsOf(game)
			draw, fill := s.drawing(since, seats)
			if draw == nil {
				draw = fill
			}
			if now.Before(*draw) {
				break
			}
			drawn := s.draw(line, seats)
			if !s.schedule(liveShow, game, drawn, nil, now) {
				s.held[place.game] = now.Add(retryAfter)
				continue
			}
			s.had(drawn, now)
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
	line = s.strangers(slices.Clone(line))
	others := line[1:]
	rand.Shuffle(len(others), func(i, j int) { others[i], others[j] = others[j], others[i] })
	slices.SortStableFunc(others, func(a, b Waiter) int {
		switch {
		case a.First != b.First && a.First:
			return -1
		case a.First != b.First:
			return 1
		case s.since(a).After(a.Since) != s.since(b).After(b.Since):
			if s.since(b).After(b.Since) {
				return -1
			}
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

// schedule books a match for players. Those of our avatars that are named in with
// take the empty seats first.
func (s *Stage) schedule(kind string, game Release, players []Waiter, with []string, now time.Time) bool {
	fail := func(err error) bool {
		log.Printf("a live show of %s was not scheduled: %v", game.ID, err)
		return false
	}
	var refs []AvatarRef
	s.arena.mu.Lock()
	for _, w := range players {
		script, err := s.arena.find(fmt.Sprintf("%s@%d", w.Avatar, w.Version))
		if err == nil && !s.arena.resort.reviews.allows(script) {
			err = errNotReviewed
		}
		if err != nil {
			s.arena.mu.Unlock()
			return fail(err)
		}
		refs = append(refs, script.ref())
	}
	s.arena.mu.Unlock()
	house := s.arena.houseScripts(game)
	level, missing := s.level(game.ID, refs), seatsOf(game)-len(refs)
	house = slices.DeleteFunc(house, func(script Script) bool {
		known := missing > 0 && slices.Contains(with, script.ID)
		if known {
			refs, missing = append(refs, script.ref()), missing-1
		}
		return known && kindOf(game.Kind).team == 1
	})
	if missing > mostSeats(game, house) {
		return fail(errors.New("not enough players of our own"))
	}
	refs = append(refs, s.near(game.ID, house, level, missing)...)
	show, err := s.book(kind, game, refs, now)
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
		if show.Kind != exhibition && show.seatOf(entrant) >= 0 {
			return show
		}
	}
	return nil
}

func (s *Stage) waiting() []*Show {
	return slices.DeleteFunc(slices.Clone(s.active), func(show *Show) bool { return show.Status != scheduled })
}

func (s *Stage) air(show *Show, table int, now time.Time) {
	show.Status, show.Table, show.Start = playing, table, now.UTC()
	s.on[table] = show
	s.keep(show)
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
	t, err := s.table(show, entry)
	if err != nil {
		return err
	}
	if show.events, err = aired(t); err != nil {
		return err
	}
	show.offsets = s.offsets(show, t)
	if teller, ok := t.(interface{ endings(names []string) []string }); ok {
		names := []string{}
		for _, ref := range show.Avatars {
			names = append(names, ref.shown().Name)
		}
		show.Endings = teller.endings(names)
	}
	show.Scores, show.Winners, show.Faults = entry.Scores, entry.Winners, make([]int, len(show.Avatars))
	for _, step := range entry.Steps {
		if step.Fault != "" || step.Refusals > 0 {
			show.Faults[step.Seat-1]++
		}
	}
	show.ready = true
	return nil
}

// table rebuilds the table of a show as it was at the end.
func (s *Stage) table(show *Show, entry Log) (contested, error) {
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
	t, err := job.shown().rebuild(show.ID, entry, len(entry.Steps), show.Start)
	if err == nil {
		mark(t)
	}
	return t, err
}

// aired is what the audience sees while a show is on, without the reasons for
// refused moves, which can hint at hidden cards.
func aired(t contested) ([]json.RawMessage, error) {
	var list []json.RawMessage
	for _, event := range t.broadcast() {
		data, err := json.Marshal(event)
		if err != nil {
			return nil, err
		}
		list = append(list, data)
	}
	return list, nil
}

func (s *Stage) offsets(show *Show, t contested) []time.Duration {
	place := s.boards[show.Game.ID].island
	return place.offsets(t.pauses(place))
}

// callOff takes a scheduled show back. The caller decides who queues again.
func (s *Stage) callOff(show *Show) {
	show.Status = calledOff
	s.guesses.drop(show.ID)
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
	s.uncount(show)
	if show.Kind == challenge {
		s.refund(show)
		s.callOff(show)
		return
	}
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
	if show.Kind == challenge {
		s.giveBack(show, "")
		for _, w := range show.Waiters {
			if w.Avatar == avatarID(w.Entrant, w.Game) {
				s.state.Dropped[w.Entrant] += ", and check your avatar with try_avatar if this keeps happening"
			}
		}
		s.keepState()
		return
	}
	s.uncount(show)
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

// stepOut takes somebody out of the queue who will not be there for a while. A
// match that is scheduled is played.
func (s *Stage) stepOut(entrant string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := len(s.state.Queue)
	s.state.Queue = slices.DeleteFunc(s.state.Queue, func(w Waiter) bool { return w.Entrant == entrant })
	if len(s.state.Queue) < kept {
		s.keepState()
	}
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

// setPerGame leaves the other number as it is stored, so that it does not count as chosen.
func (s *Stage) setPerGame(perGame int) error {
	s.mu.Lock()
	atOnce := s.state.AtOnce
	s.mu.Unlock()
	return s.setTables(atOnce, perGame)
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

func (s *Stage) setNotice(seconds int) error {
	if seconds < 0 || seconds > mostNotice {
		return fmt.Errorf("the notice must be 0–%d seconds", mostNotice)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.change(func(state *stageState) { state.Notice = seconds })
}

// finished finds a show that has been shown to the end. Until then it does not
// exist for anybody.
func (s *Stage) finished(id string) (*Show, Log, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	at := slices.IndexFunc(s.over, func(show *Show) bool { return show.ID == id })
	if at < 0 {
		return nil, Log{}, errNoMatch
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
	t, err := s.table(show, entry)
	if err != nil {
		return nil, err
	}
	var at []time.Time
	for _, offset := range s.offsets(show, t) {
		at = append(at, show.Start.Add(offset))
	}
	return t.dated(show.Kind, s.players(show), at), nil
}
