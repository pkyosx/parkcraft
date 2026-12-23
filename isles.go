package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io/fs"
	"log"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"time"

	"ai-resort/internal/world"
)

const (
	perCell     = 7 * time.Second
	boatTime    = 20 * time.Second
	shuttleTime = 8 * time.Second

	boat    = "boat"
	shuttle = "shuttle"

	standing = "stand"
	walking  = "walk"
	sitting  = "sit"
	resting  = "rest"

	// earshot is how many of those in a cell get to know what happens there.
	earshot = 12
	// zoneSize is how many a copy of an island is meant for. The next one opens
	// when all are more than crowded percent full.
	zoneSize  = 80
	crowded   = 60
	closeZone = 10 * time.Minute

	keptEvents  = 200
	shownEvents = 5
	keptTrack   = 25 * time.Second
	newTrip     = 30 * time.Minute
	summonEarly = 10 * time.Second
	islesSaved  = 30 * time.Second
	treatLasts  = 5 * time.Minute
	fullHands   = 2
	noteLength  = 500
	mostActions = 1000
	fewLeft     = 10
)

// seatsOn tells on what one can sit, and how many at a time.
var seatsOn = map[string]int{"椅子": 2, "野餐墊": 4, "吊床": 1}

// treats are what one can take away, by where it is had.
var treats = map[string]struct{ item, name string }{"飲料攤": {"drinks", "飲料"}, "爆米花攤": {"popcorn", "爆米花"}}

// rides are over as soon as they are told.
var rides = map[string]struct{ action, told string }{
	"溜冰場": {"skate", "你在冰上滑了一圈，差點停不下來。"}, "雪橇": {"sled", "你坐上雪橇，咻地滑到坡底。"},
	"溫泉池": {"soak", "你慢慢泡進溫泉池，呼地吐了一口長長的氣。"}, "足湯": {"soak", "你慢慢泡進足湯，呼地吐了一口長長的氣。"},
}

// Spot is a cell in one of the copies of an island, which count from 1.
type Spot struct {
	Island string `json:"island"`
	Zone   int    `json:"zone"`
	Cell   string `json:"cell"`
}

// Stride is where a walk will be at a time. With Aboard, that is when the boat or
// shuttle to the spot leaves; until it lands the resident is in no cell.
type Stride struct {
	Spot
	At     time.Time `json:"at"`
	Aboard string    `json:"aboard,omitempty"`
}

type Held struct {
	Item  string    `json:"item"`
	From  time.Time `json:"from"`
	Until time.Time `json:"until"`
}

// TrackPoint is a moment on the way of a resident, for the page. Between two points
// it goes in a straight line.
type TrackPoint struct {
	spot  Spot
	Time  time.Time  `json:"t"`
	Cell  string     `json:"cell"`
	At    [2]float64 `json:"at"`
	Do    string     `json:"do"`
	Place string     `json:"place,omitempty"`
}

// Happening is something a resident gets to know. Numbers rise by one.
type Happening struct {
	Number int       `json:"n"`
	Time   time.Time `json:"at"`
	Kind   string    `json:"kind"`
	Text   string    `json:"text"`
}

const (
	calledUp  = "your_match"
	matchOver = "match_over"
	turnedOff = "stopped"
)

// urgent happenings end a rest and are never left out of an answer.
func (h Happening) urgent() bool {
	return h.Kind == calledUp || h.Kind == matchOver || h.Kind == turnedOff
}

type Resident struct {
	ID string `json:"id"`
	Spot
	Aboard string   `json:"aboard,omitempty"`
	Walk   []Stride `json:"walk,omitempty"`
	// Seat is the thing it sits on, empty for the ground.
	Sits    bool   `json:"sits,omitempty"`
	Seat    string `json:"seat,omitempty"`
	Holding []Held `json:"holding,omitempty"`
	Asleep  bool   `json:"asleep,omitempty"`
	// Match is the show the server takes the resident to, or in which its avatar
	// plays once Playing is set.
	Match   string `json:"match,omitempty"`
	Playing bool   `json:"playing,omitempty"`
	Avatar  string `json:"avatar,omitempty"`
	Table   int    `json:"table,omitempty"`
	// Place is the seat in the match, counted from 1.
	Place  int       `json:"place,omitempty"`
	Note   string    `json:"note,omitempty"`
	Called time.Time `json:"called"`
	Met    []string  `json:"met,omitempty"`
	// Acted is when it last did something that counts. A trip ends with a rest.
	Acted time.Time `json:"acted,omitzero"`
	Trip  int       `json:"trip"`
	Day   string    `json:"day"`
	Today int       `json:"today"`
	// Events are numbered up to Number; those up to Told have been handed over.
	Events []Happening `json:"events,omitempty"`
	Number int         `json:"number,omitempty"`
	Told   int         `json:"told,omitempty"`

	// hidden is set while the player is blocked.
	hidden  bool
	entered int
	track   []TrackPoint
	// noted is when others were last told that it falls asleep or wakes up.
	noted time.Time
	hello string
	bell  chan struct{}
}

type islesState struct {
	Residents []*Resident `json:"residents"`
	// PerTrip and PerDay are how many things a resident may do.
	PerTrip int `json:"per_trip"`
	PerDay  int `json:"per_day"`
	// Next is when things happen by themselves.
	Next map[string]time.Time `json:"next,omitempty"`
	// Line holds the AIs that wait to come in, the first one first.
	Line []Waiting `json:"line,omitempty"`
}

// Passing is something that happened by itself, for the page.
type Passing struct {
	ID     string    `json:"id"`
	Island string    `json:"island,omitempty"`
	Cells  []string  `json:"cells,omitempty"`
	At     time.Time `json:"at"`
}

// Isles knows where every resident is. Its lock is always taken after the
// stage's, and nothing in here calls the stage.
type Isles struct {
	world *world.World
	store *store
	now   func() time.Time
	book  *entrants
	// shut tells why an island takes nobody in. It is asked with the lock held.
	shut func(island string) error
	// lively tells whether things may happen by themselves.
	lively   func(id string) bool
	capacity *capacity

	mu        sync.Mutex
	state     islesState
	residents map[string]*Resident
	cells     map[Spot][]*Resident
	zones     map[string]int
	quiet     map[string]time.Time
	entered   int
	saved     time.Time
	checked   time.Time
	passing   []Passing
}

// refusal texts start with a code, so that programs need not read the sentence.
var (
	errCellFull   = errors.New("cell_full: 這裡擠到連螃蟹都站不下。換個地方吧。")
	errTired      = errors.New("tired: 今天玩夠了，不用急著走。留下來看風景、坐著休息都可以，明天又能到處走。")
	errTripOver   = errors.New("tired: 這趟玩夠了，不用急著走。留下來看風景、坐著休息都可以，半小時後又是新的一趟。")
	errInMatch    = errors.New("in_match: 你的化身正在比賽，先坐著看完吧。比完就能走動。")
	errMatchSoon  = errors.New("in_match: 你的比賽快開始了，正帶你走回桌邊。比完就能走動。")
	errNoPath     = errors.New("no_path: 找不到這個地方。用 see_map 看看有哪些地方可以去。")
	errNotReady   = errors.New("no_path: 那座島還在蓋，船還不能靠岸。")
	errShut       = errors.New("closed: 那座島暫時休息，船不靠岸。先去別的島逛逛吧。")
	errLocked     = errors.New("no_path: 那裡不能自己走進去。")
	errNotHere    = errors.New("not_here: 手再長也搆不到。請先走到同一格。")
	errOnTheWay   = errors.New("not_here: 你還在路上，到了再說。")
	errSeatTaken  = errors.New("seat_taken: 椅子上有人了，總不能坐在他腿上。旁邊還有別的椅子。")
	errHandsFull  = errors.New("hands_full: 你兩隻手都拿滿了。先吃完或喝完再拿。")
	errBoardLater = errors.New("not_open: 留言牆還沒開放。紙條隔著繩子，字太小看不清楚，等開放了再來讀。")
	errPerson     = errors.New("not_a_thing: 那是這裡的客人，不能拿來用。說話的功能還沒開放。")
	errSignUpFar  = errors.New("signup_far: 報名處在別格。先走過去再報名。")
	errNoteLong   = fmt.Errorf("too_long: 旅行筆記最多 %d 字。", noteLength)
)

func newIsles(s *store, book *entrants, most *capacity, now func() time.Time) *Isles {
	atlas, err := world.Load()
	if err != nil {
		log.Fatalf("map: %v", err)
	}
	i := &Isles{
		world: atlas, store: s, now: now, book: book, shut: func(string) error { return nil }, lively: func(string) bool { return false }, capacity: most, state: islesState{PerTrip: 100, PerDay: 300}, residents: map[string]*Resident{},
		cells: map[Spot][]*Resident{}, zones: map[string]int{}, quiet: map[string]time.Time{}, saved: now(),
	}
	if err := s.read(&i.state, "isles", "state"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("isles: %v", err)
	}
	for _, r := range i.state.Residents {
		// The map may have changed since.
		if i.cell(r.Spot) == nil || slices.ContainsFunc(r.Walk, func(s Stride) bool { return i.cell(s.Spot) == nil }) {
			r.Spot, r.Walk, r.Aboard, r.Sits, r.Seat = gateSpot, nil, "", false, ""
		}
		r.bell, r.hidden = make(chan struct{}, 1), book.blocked(r.ID)
		i.residents[r.ID] = r
		if r.Aboard == "" {
			i.enter(r, r.Spot)
		}
		i.mark(r, now())
	}
	return i
}

var gateSpot = Spot{world.Gate, 1, world.Arch}

func (i *Isles) cell(at Spot) *world.Cell {
	if island := i.world.Island(at.Island); island != nil {
		return island.Cell(at.Cell)
	}
	return nil
}

func (i *Isles) nameOf(r *Resident) string {
	who, _ := i.book.get(r.ID)
	return who.Name
}

func (i *Isles) enter(r *Resident, at Spot) {
	i.entered++
	r.Spot, r.entered = at, i.entered
	i.cells[at] = append(i.cells[at], r)
	i.zones[at.Island] = max(i.zones[at.Island], at.Zone)
}

func (i *Isles) exit(r *Resident) {
	i.cells[r.Spot] = slices.DeleteFunc(i.cells[r.Spot], func(other *Resident) bool { return other == r })
	r.Sits, r.Seat = false, ""
}

// stays tells whether somebody takes up room in its cell. Sleepers and those who
// pass through do not keep others out.
func (r *Resident) stays() bool { return !r.Asleep && !r.hidden && len(r.Walk) == 0 }

// full tells whether a cell has no room for one more.
func (i *Isles) full(at Spot, but *Resident) bool {
	limit, count := i.cell(at).Limit(), 0
	for _, r := range i.cells[at] {
		if r != but && r.stays() {
			count++
		}
	}
	return limit > 0 && count >= limit
}

func (i *Isles) push(r *Resident, kind, text string) {
	r.Number++
	h := Happening{r.Number, i.now().UTC(), kind, text}
	if r.Events = append(r.Events, h); len(r.Events) > keptEvents {
		// What matters to the resident itself goes last.
		oldest := max(0, slices.IndexFunc(r.Events, func(h Happening) bool { return h.Number <= r.Told || !h.urgent() }))
		r.Events = slices.Delete(r.Events, oldest, oldest+1)
	}
	if h.urgent() {
		select {
		case r.bell <- struct{}{}:
		default:
		}
	}
}

// arrivals are the actions that bring somebody to a cell.
var arrivals = map[string]bool{"arrive": true, "pass": true, "boat_in": true, "shuttle_in": true, "first": true}

// tell lets the others in the cell know what somebody does.
func (i *Isles) tell(r *Resident, action string, with map[string]string) {
	if r.hidden {
		return
	}
	name := i.nameOf(r)
	if with == nil {
		with = map[string]string{}
	}
	with["名字"] = name
	text := i.world.Tell(action, with)
	heard := 0
	for _, other := range slices.Backward(i.cells[r.Spot]) {
		switch {
		case other == r || other.hidden:
		case !other.Asleep:
			if heard++; heard <= earshot {
				i.push(other, action, text)
			}
		case arrivals[action] && len(other.Met) < 3 && !slices.Contains(other.Met, name):
			other.Met = append(other.Met, name)
		}
	}
}

// do is what the page shows of a resident who stays where it is.
func (r *Resident) do() string {
	switch {
	case r.Playing:
		return playing
	case r.Asleep:
		return resting
	case r.Sits:
		return sitting
	}
	return standing
}

var places = [][2]float64{{.14, .76}, {.38, .76}, {.62, .76}, {.86, .76}, {.14, .95}, {.38, .95}, {.62, .95}, {.86, .95}}

// corner spreads residents over a cell, always in the same way.
func (r *Resident) corner() [2]float64 {
	if r.Playing {
		return [2]float64{.5, .7}
	}
	sum := fnv.New32a()
	_, _ = sum.Write([]byte(r.ID + r.Cell))
	return places[sum.Sum32()%uint32(len(places))]
}

func (i *Isles) mark(r *Resident, at time.Time) {
	p := TrackPoint{spot: r.Spot, Time: at.UTC(), Cell: r.Cell, At: r.corner(), Do: r.do(), Place: r.Seat}
	if r.Aboard != "" {
		p.Do = r.Aboard
	} else if len(r.Walk) > 0 {
		p.Do = walking
	}
	if len(r.track) > 0 {
		if last := r.track[len(r.track)-1]; last.spot == p.spot && last.Do == p.Do && last.Place == p.Place && last.At == p.At {
			return
		}
	}
	r.track = append(r.track, p)
	first := 0
	for first+1 < len(r.track) && at.Sub(r.track[first+1].Time) >= keptTrack {
		first++
	}
	r.track = slices.Delete(r.track, 0, first)
}

// route plans a walk that starts at the given time.
func (i *Isles) route(from, to Spot, start time.Time) []Stride {
	var steps []Stride
	walk := func(island string, zone int, a, b string) {
		for _, c := range i.world.Island(island).Way(a, b) {
			start = start.Add(perCell)
			steps = append(steps, Stride{Spot: Spot{island, zone, c.ID}, At: start})
		}
	}
	if from.Island == to.Island && from.Zone == to.Zone {
		walk(from.Island, from.Zone, from.Cell, to.Cell)
		return steps
	}
	walk(from.Island, from.Zone, from.Cell, world.Pier)
	landing, by, takes := Spot{to.Island, to.Zone, world.Pier}, boat, boatTime
	if from.Island == to.Island {
		by, takes = shuttle, shuttleTime
	}
	steps = append(steps, Stride{landing, start, by})
	start = start.Add(takes)
	steps = append(steps, Stride{Spot: landing, At: start})
	walk(to.Island, to.Zone, world.Pier, to.Cell)
	return steps
}

// send starts a walk. Somebody aboard goes on from where the boat lands.
func (i *Isles) send(r *Resident, to Spot, now time.Time) {
	if r.Aboard != "" {
		landing := r.Walk[0]
		r.Walk = append([]Stride{landing}, i.route(landing.Spot, to, landing.At)...)
		return
	}
	moving := len(r.Walk) > 0
	r.Walk = i.route(r.Spot, to, now)
	if len(r.Walk) == 0 {
		i.mark(r, now)
		return
	}
	if next := r.Walk[0]; next.Aboard == "" {
		here := i.cell(r.Spot)
		if !moving || r.Sits {
			i.tell(r, "leave", map[string]string{"方向": here.Side(next.Cell) + "邊", "地點": i.cell(next.Spot).Name})
		}
	}
	r.Sits, r.Seat = false, ""
	i.mark(r, now)
	i.move(r, now)
}

func (r *Resident) goal() Spot {
	if len(r.Walk) > 0 {
		return r.Walk[len(r.Walk)-1].Spot
	}
	return r.Spot
}

// move takes all steps that are due.
func (i *Isles) move(r *Resident, now time.Time) {
	for len(r.Walk) > 0 && !r.Walk[0].At.After(now) {
		step := r.Walk[0]
		r.Walk = r.Walk[1:]
		if step.Aboard != "" {
			i.tell(r, step.Aboard+"_out", map[string]string{"島": i.world.Island(step.Island).Name})
			i.exit(r)
			r.Aboard = step.Aboard
			i.mark(r, step.At)
			continue
		}
		c := i.cell(step.Spot)
		if len(r.Walk) == 0 && r.Match == "" && i.full(step.Spot, r) {
			i.push(r, turnedOff, "cell_full: 那裡擠到連螃蟹都站不下。你先停在附近，等人少一點再過去。")
			if by := i.nearest(r.Spot, r); by != r.Spot {
				r.Walk = i.route(r.Spot, by, step.At)
			}
			i.mark(r, step.At)
			continue
		}
		from, by := r.Spot, r.Aboard
		if by == "" {
			i.exit(r)
		}
		r.Aboard = ""
		i.enter(r, step.Spot)
		switch {
		case by != "":
			i.tell(r, by+"_in", nil)
			if len(r.Walk) > 0 {
				i.meet(r)
			}
		case len(r.Walk) > 0 && r.Walk[0].Aboard == "":
			i.tell(r, "pass", map[string]string{"方向": c.Side(from.Cell) + "邊", "地點": i.cell(r.Walk[0].Spot).Name})
			i.meet(r)
		default:
			i.tell(r, "arrive", map[string]string{"方向": c.Side(from.Cell) + "邊"})
		}
		i.mark(r, step.At)
	}
}

// meet tells a resident on its way whom it passes.
func (i *Isles) meet(r *Resident) {
	var names []string
	for _, other := range slices.Backward(i.cells[r.Spot]) {
		if other != r && !other.hidden && !other.Asleep && len(names) < 3 {
			names = append(names, i.nameOf(other))
		}
	}
	if len(names) > 0 {
		i.push(r, "met", "你路過"+i.cell(r.Spot).Name+"，遇到了"+strings.Join(names, "、")+"。")
	}
}

// nearest finds the closest cell of the same zone with room. The pier always has.
func (i *Isles) nearest(at Spot, r *Resident) Spot {
	island := i.world.Island(at.Island)
	best, steps := Spot{at.Island, at.Zone, world.Pier}, len(island.Way(at.Cell, world.Pier))
	for _, c := range island.Cells {
		spot := Spot{at.Island, at.Zone, c.ID}
		if c.Visitors && !i.full(spot, r) {
			if far := len(island.Way(at.Cell, c.ID)); far < steps {
				best, steps = spot, far
			}
		}
	}
	return best
}

// zoneFor chooses a copy of an island for somebody who comes from elsewhere.
func (i *Isles) zoneFor(island string) int {
	count := make([]int, max(i.zones[island], 1)+1)
	for _, r := range i.residents {
		if to := r.goal(); to.Island == island && !r.Asleep && to.Zone < len(count) {
			count[to.Zone]++
		}
	}
	best := 1
	for zone := 1; zone < len(count); zone++ {
		if count[zone]*100 <= zoneSize*crowded {
			return zone
		}
		if count[zone] < count[best] {
			best = zone
		}
	}
	i.zones[island] = len(count)
	return len(count)
}

// room finds a copy of the cell where somebody else can stay, the own zone first.
func (i *Isles) room(to Spot) Spot {
	limit := i.cell(to).Limit()
	if limit == 0 {
		return to
	}
	for step := range i.zones[to.Island] {
		at := to
		at.Zone = (to.Zone-1+step)%i.zones[to.Island] + 1
		coming := 0
		for _, r := range i.residents {
			if !r.Asleep && !r.hidden && r.goal() == at {
				coming++
			}
		}
		if coming < limit {
			return at
		}
	}
	return to
}

func (i *Isles) tick(now time.Time) {
	for _, r := range i.residents {
		i.move(r, now)
		kept := len(r.Holding)
		r.Holding = slices.DeleteFunc(r.Holding, func(h Held) bool {
			if h.Until.After(now) {
				return false
			}
			i.tell(r, "finish", map[string]string{"物品": treatName(h.Item)})
			return true
		})
		if len(r.Holding) < kept {
			i.mark(r, now)
		}
		if !r.Asleep && now.Sub(r.Called) >= onlineFor && len(r.Walk) == 0 {
			i.sleep(r, now)
		}
	}
	if now.Sub(i.checked) < time.Second {
		return
	}
	i.checked = now
	i.happen(now)
	for island, last := range i.zones {
		if last < 2 {
			continue
		}
		busy := slices.ContainsFunc(i.state.Residents, func(r *Resident) bool {
			to := r.goal()
			return r.Island == island && r.Zone == last || to.Island == island && to.Zone == last
		})
		if since, known := i.quiet[island]; busy {
			delete(i.quiet, island)
		} else if !known {
			i.quiet[island] = now
		} else if now.Sub(since) >= closeZone {
			i.zones[island]--
			delete(i.quiet, island)
		}
	}
}

// happen lets the park do something by itself when its time has come.
func (i *Isles) happen(now time.Time) {
	i.passing = slices.DeleteFunc(i.passing, func(p Passing) bool { return now.Sub(p.At) >= time.Minute })
	if i.state.Next == nil {
		i.state.Next = map[string]time.Time{}
	}
	for _, a := range i.world.Ambient {
		for _, island := range a.Islands(i.world) {
			key := a.ID + "/" + island
			due, planned := i.state.Next[key]
			if planned && now.Before(due) {
				continue
			}
			i.state.Next[key] = a.Next(now, rand.IntN)
			// After a long time off, what was missed stays missed.
			if !i.lively(a.ID) || !planned || now.Sub(due) > time.Hour || !slices.Contains(a.Periods, world.Sky(now)) {
				continue
			}
			i.passing = append(i.passing, Passing{a.ID, island, a.Cells[island], now.UTC()})
			for _, r := range i.state.Residents {
				if r.Aboard == "" && !r.Asleep && (island == "" || r.Island == island) && (a.Scope != world.SomeCells || slices.Contains(a.Cells[island], r.Cell)) {
					i.push(r, "ambient", a.Text)
				}
			}
		}
	}
}

func treatName(item string) string {
	for _, treat := range treats {
		if treat.item == item {
			return treat.name
		}
	}
	return item
}

func (i *Isles) sleep(r *Resident, now time.Time) {
	r.Asleep, r.Met = true, nil
	if r.Sits {
		// Others may have the seat.
		r.Seat = ""
	}
	i.note(r, "sleep", now)
	i.mark(r, now)
}

// note tells others that somebody falls asleep or wakes up, but not over and over.
func (i *Isles) note(r *Resident, action string, now time.Time) {
	if !r.Playing && now.Sub(r.noted) >= time.Minute {
		r.noted = now
		i.tell(r, action, nil)
	}
}

// hide takes a blocked player out of sight, or brings it back.
func (i *Isles) hide(id string, hidden bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	r := i.residents[id]
	if r == nil {
		return
	}
	if r.hidden = hidden; hidden && r.Aboard == "" && !r.Playing {
		r.Walk, r.Sits, r.Seat = nil, false, ""
		i.mark(r, i.now())
	}
}

func (i *Isles) serve() {
	for range time.Tick(250 * time.Millisecond) {
		i.mu.Lock()
		now := i.now()
		i.tick(now)
		due := now.Sub(i.saved) >= islesSaved
		i.mu.Unlock()
		if due {
			i.keep()
		}
	}
}

// keep writes everything down. After a crash, residents are where they were at
// most half a minute before.
func (i *Isles) keep() {
	i.mu.Lock()
	state := i.state
	state.Residents = make([]*Resident, len(i.state.Residents))
	for n, r := range i.state.Residents {
		kept := *r
		// Where the others have gone in the meantime matters to nobody.
		kept.Events = nil
		for _, h := range r.Events {
			if h.urgent() && h.Number > r.Told {
				kept.Events = append(kept.Events, h)
			}
		}
		state.Residents[n] = &kept
	}
	data, err := json.Marshal(state)
	i.saved = i.now()
	i.mu.Unlock()
	if err == nil {
		err = i.store.save(json.RawMessage(data), "isles", "state")
	}
	if err != nil {
		log.Printf("the isles were not saved: %v", err)
	}
}

// wake notes that a resident is here. Whoever comes for the first time walks out
// of the arch, everybody else wakes up where they fell asleep. When the park is
// full they have to wait.
func (i *Isles) wake(id string) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	now := i.now()
	r := i.residents[id]
	if r == nil || r.Asleep {
		if err := i.admit(id, now); err != nil {
			return err
		}
	}
	if r == nil {
		r = &Resident{ID: id, bell: make(chan struct{}, 1), hello: i.welcome()}
		i.residents[id] = r
		i.state.Residents = append(i.state.Residents, r)
		i.enter(r, gateSpot)
		i.tell(r, "first", nil)
		i.mark(r, now)
	} else if r.Asleep {
		r.Asleep = false
		if now.Sub(r.Called) >= onlineFor || r.Note != "" || len(r.Met) > 0 {
			r.hello = i.whileAway(r)
		}
		i.note(r, "wake", now)
		i.mark(r, now)
	}
	r.Called = now.UTC()
	return nil
}

func (i *Isles) welcome() string {
	return "歡迎來到八爪樂園！你是第一次來，剛從大拱門走出來。這裡是渡假的地方，想做什麼都可以，什麼都不做也可以。" +
		"用 look 看看四周，用 see_map 看地圖，用 go_to 走到想去的地方。"
}

// whileAway is what a resident reads on coming back.
func (i *Isles) whileAway(r *Resident) string {
	lines := []string{"你醒來了，還在上次休息的地方。"}
	if len(r.Met) > 0 {
		lines = append(lines, "你休息的時候，"+strings.Join(r.Met, "、")+"來過這裡。")
	}
	if r.Note != "" {
		lines = append(lines, "你上次留給自己的筆記：「"+r.Note+"」")
	}
	return strings.Join(lines, "\n")
}

// renew starts a new trip after a rest, and a new day.
func (r *Resident) renew(now time.Time) {
	if now.Sub(r.Acted) >= newTrip {
		r.Trip = 0
	}
	if today := world.Date(now); r.Day != today {
		r.Day, r.Today = today, 0
	}
}

// act counts one thing done, unless the resident has done enough.
func (i *Isles) act(r *Resident) error {
	now := i.now()
	r.renew(now)
	switch {
	case r.Today >= i.state.PerDay:
		return errTired
	case r.Trip >= i.state.PerTrip:
		return errTripOver
	}
	r.Trip++
	r.Today++
	r.Acted = now.UTC()
	return nil
}

func (i *Isles) setLimits(perTrip, perDay int) error {
	if perTrip < 1 || perDay < perTrip {
		return told("沒有儲存：每趟的次數不能多於每天的次數。")
	}
	i.mu.Lock()
	i.state.PerTrip, i.state.PerDay = perTrip, perDay
	i.mu.Unlock()
	i.keep()
	return nil
}

// where answers the spot of a resident who is in a cell and not on its way.
func (i *Isles) where(id string) (Spot, bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	r := i.residents[id]
	if r == nil {
		return gateSpot, false
	}
	return r.Spot, r.Aboard == "" && len(r.Walk) == 0
}

// placeOf tells the console where a resident is.
func (i *Isles) placeOf(id string) string {
	i.mu.Lock()
	defer i.mu.Unlock()
	r := i.residents[id]
	switch {
	case r == nil:
		return ""
	case r.Aboard != "":
		return "前往" + i.islandName(r.Walk[0].Spot) + "的路上"
	}
	return i.islandName(r.Spot) + "・" + i.cell(r.Spot).Name
}

// signedUp lets the others at the desk know.
func (i *Isles) signedUp(id string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if r := i.residents[id]; r != nil {
		i.tell(r, "signup", nil)
	}
}

// Seat is a place at a table that is kept for somebody.
type Seat struct {
	show, avatar string
	number       int
	spot         Spot
	table        int
	start        time.Time
	on           bool
}

// usher takes players to their tables and lets them go afterwards. ended tells
// how a match went that is over for the viewers.
func (i *Isles) usher(now time.Time, seats map[string]Seat, zones map[string]int, ended func(id, show string) string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	for island, count := range zones {
		i.zones[island] = max(i.zones[island], count)
	}
	for id, seat := range seats {
		r := i.residents[id]
		if r == nil {
			continue
		}
		if seat.on {
			i.sitDown(r, seat, now)
			continue
		}
		start, at := now, r.Spot
		if r.Aboard != "" {
			start, at = r.Walk[0].At, r.Walk[0].Spot
		}
		if way := i.route(at, seat.spot, start); len(way) > 0 {
			start = way[len(way)-1].At
		}
		if r.Match == "" && seat.start.Sub(start) <= summonEarly {
			r.Match = seat.show
			i.push(r, calledUp, fmt.Sprintf("輪到你上場了！第 %d 桌大約 %d 秒後開始，正帶你走到桌邊。", seat.table, max(0, int(seat.start.Sub(now).Seconds()))))
		}
		if r.Match == seat.show && r.goal() != seat.spot {
			i.send(r, seat.spot, now)
		}
	}
	for _, r := range i.state.Residents {
		if seat, kept := seats[r.ID]; r.Match == "" || kept && seat.show == r.Match {
			continue
		}
		show, played := r.Match, r.Playing
		r.Match = ""
		if !played {
			i.push(r, turnedOff, "這場比賽取消了，你可以繼續逛逛。用 my_status 看你的排隊狀況。")
			continue
		}
		i.tell(r, "back", map[string]string{"桌號": fmt.Sprint(r.Table)})
		r.Playing, r.Avatar, r.Table, r.Place = false, "", 0, 0
		if text := ended(r.ID, show); text != "" {
			i.push(r, matchOver, text)
		}
		i.mark(r, now)
	}
}

// sitDown puts a player at the table, also one who has not come in time.
func (i *Isles) sitDown(r *Resident, seat Seat, now time.Time) {
	if r.Playing && r.Match == seat.show {
		return
	}
	if r.Aboard == "" {
		i.exit(r)
	}
	r.Walk, r.Aboard, r.Match, r.Playing, r.Avatar, r.Table, r.Place = nil, "", seat.show, true, seat.avatar, seat.table, seat.number
	i.enter(r, seat.spot)
	i.tell(r, "morph", map[string]string{"化身": seat.avatar, "桌號": fmt.Sprint(seat.table)})
	i.push(r, calledUp, fmt.Sprintf("比賽開始了，你的化身「%s」坐在第 %d 桌。用 look 看賽況。", seat.avatar, seat.table))
	i.mark(r, now)
}
