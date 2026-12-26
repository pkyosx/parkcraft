// Package world holds the map of the park and finds ways through it. It knows
// places, not who is there.
package world

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

//go:embed world.json
var data []byte

const (
	Open = "open"
	// Shut islands are on the map but take nobody in until the console opens them.
	Shut = "closed"
	Pier = "pier"

	Gate   = "gate"
	Arch   = "arch"
	SignUp = "signup"
	Jail   = "jail"

	Day   = "day"
	Dusk  = "dusk"
	Night = "night"

	leastText = 8
	mostText  = 60
	mostIntro = 80
	mostStay  = 12
)

type Cell struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Col      int               `json:"col"`
	Row      int               `json:"row"`
	Ground   string            `json:"ground"`
	Things   []string          `json:"things"`
	Visitors bool              `json:"visitors"`
	Exits    map[string]string `json:"exits"`
	Text     map[string]string `json:"text"`
}

// Limit is how many can stay in a cell. Zero means no limit: nobody may be kept
// out of the park, off a boat, from the desk where matches are joined, or of jail.
func (c *Cell) Limit() int {
	if c.ID == Arch || c.ID == Pier || c.ID == SignUp || c.ID == Jail {
		return 0
	}
	return mostStay
}

// Table answers which match table of its zone stands here, counted from 1.
func (c *Cell) Table() int {
	for _, thing := range c.Things {
		if number, found := strings.CutPrefix(thing, tablePrefix); found {
			n, _ := strconv.Atoi(number)
			return n
		}
	}
	return 0
}

const tablePrefix = "比賽桌 "

type Island struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Status string  `json:"status"`
	Intro  string  `json:"intro"`
	Afar   string  `json:"seen_from_afar,omitempty"`
	Cells  []*Cell `json:"cells"`
}

func (i *Island) Cell(id string) *Cell {
	at := slices.IndexFunc(i.Cells, func(c *Cell) bool { return c.ID == id })
	if at < 0 {
		return nil
	}
	return i.Cells[at]
}

// Desk tells whether matches are joined here. Not every island has a game.
func (i *Island) Desk() bool { return i.Cell(SignUp) != nil }

// Tables is how many match tables one copy of the island has.
func (i *Island) Tables() int {
	count := 0
	for _, c := range i.Cells {
		if c.Table() > 0 {
			count++
		}
	}
	return count
}

func (i *Island) TableCell(nth int) *Cell {
	at := slices.IndexFunc(i.Cells, func(c *Cell) bool { return c.Table() == nth })
	if at < 0 {
		return nil
	}
	return i.Cells[at]
}

type Rumour struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Afar string `json:"seen_from_afar"`
}

const (
	WholePark = "park"
	OneIsland = "island"
	SomeCells = "cells"
)

// Ambient is something that happens in the park by itself now and then: once a
// day, or again after some minutes between the least and the most.
type Ambient struct {
	ID      string              `json:"id"`
	Name    string              `json:"name"`
	Periods []string            `json:"periods"`
	Scope   string              `json:"scope"`
	Cells   map[string][]string `json:"cells,omitempty"`
	Every   []int               `json:"every_minutes,omitempty"`
	PerDay  int                 `json:"per_day,omitempty"`
	Text    string              `json:"text"`
}

// Islands lists where it happens on its own schedule. Empty means everywhere at
// once.
func (a Ambient) Islands(w *World) []string {
	if a.Scope == WholePark {
		return []string{""}
	}
	var list []string
	for _, island := range w.Islands {
		if a.Scope == OneIsland || len(a.Cells[island.ID]) > 0 {
			list = append(list, island.ID)
		}
	}
	return list
}

// Next draws when it happens again. between answers a random number from 0 up to
// the given one.
func (a Ambient) Next(now time.Time, between func(int) int) time.Time {
	if a.PerDay == 0 {
		return now.Add(time.Duration(a.Every[0]*60+between((a.Every[1]-a.Every[0])*60+1)) * time.Second)
	}
	local := now.In(parkTime)
	var left []time.Time
	for days := 0; len(left) == 0; days++ {
		start := time.Date(local.Year(), local.Month(), local.Day()+1, 0, 0, 0, 0, parkTime).AddDate(0, 0, days)
		for minute := range 24 * 60 {
			if at := start.Add(time.Duration(minute) * time.Minute); slices.Contains(a.Periods, Sky(at)) {
				left = append(left, at)
			}
		}
	}
	return left[between(len(left))]
}

type World struct {
	Version    int               `json:"version"`
	Islands    []*Island         `json:"islands"`
	ComingSoon []Rumour          `json:"coming_soon"`
	Actions    map[string]string `json:"actions"`
	// Uses tells what comes of using a thing that the program has no rule for.
	Uses    map[string]string `json:"uses"`
	Ambient []Ambient         `json:"ambient"`

	lines    []line
	passages map[string][]*Passage
}

// Load reads the map that is built into the program.
func Load() (*World, error) { return parse(Rename(data), lineData) }

// Rename puts the name of the park into the map.
var Rename = func(text []byte) []byte { return text }

func parse(data, lines []byte) (*World, error) {
	w := &World{}
	if err := json.Unmarshal(data, w); err != nil {
		return nil, err
	}
	if err := w.readLines(lines); err != nil {
		return nil, err
	}
	return w, w.check()
}

func (w *World) Island(id string) *Island {
	at := slices.IndexFunc(w.Islands, func(i *Island) bool { return i.ID == id })
	if at < 0 {
		return nil
	}
	return w.Islands[at]
}

// sides are the directions in the order in which they are told.
var sides = []struct {
	name, back string
	col, row   int
}{{"北", "南", 0, -1}, {"東", "西", 1, 0}, {"南", "北", 0, 1}, {"西", "東", -1, 0}}

type Exit struct {
	Side string
	Cell *Cell
}

func (i *Island) Exits(c *Cell) []Exit {
	var list []Exit
	for _, side := range sides {
		if to, ok := c.Exits[side.name]; ok {
			list = append(list, Exit{side.name, i.Cell(to)})
		}
	}
	return list
}

// Side tells in which direction the neighbour lies.
func (c *Cell) Side(neighbour string) string {
	for _, side := range sides {
		if c.Exits[side.name] == neighbour {
			return side.name
		}
	}
	return ""
}

// Way lists the cells to walk through, without the first and with the last.
func (i *Island) Way(from, to string) []*Cell {
	before := map[string]string{from: ""}
	line := []string{from}
	for n := 0; n < len(line) && line[n] != to; n++ {
		for _, exit := range i.Exits(i.Cell(line[n])) {
			if _, seen := before[exit.Cell.ID]; !seen {
				before[exit.Cell.ID] = line[n]
				line = append(line, exit.Cell.ID)
			}
		}
	}
	if _, found := before[to]; !found {
		return nil
	}
	var way []*Cell
	for at := to; at != from; at = before[at] {
		way = append(way, i.Cell(at))
	}
	slices.Reverse(way)
	return way
}

var parkTime = time.FixedZone("Asia/Taipei", 8*60*60)

// Clock is the time in Taiwan. ParkClock tells how late it is in the park.
func Clock(now time.Time) time.Time { return now.In(parkTime) }

// Date is the day in Taiwan. All limits per day go by it, however fast the park's days pass.
func Date(now time.Time) string { return now.In(parkTime).Format(time.DateOnly) }

// Evening is a night by day, for shows that need the dark. From and Until are minutes after
// midnight. Clocks and dates do not change with it.
type Evening struct {
	// Since keeps the sky of times before as it was.
	Since       time.Time `json:"since"`
	From, Until int
}

// eveningDusk is how many minutes of dusk come before it.
const eveningDusk = 10

var evening atomic.Pointer[Evening]

// SetEvening makes it dark early on every day from Since on. Nil ends that.
func SetEvening(e *Evening) { evening.Store(e) }

// EveningOf answers when the early night of a day begins and ends. It is false without one.
func EveningOf(now time.Time) (from, until time.Time, dark bool) {
	e := evening.Load()
	if e == nil {
		return from, until, false
	}
	y, m, d := now.In(parkTime).Date()
	from, until = time.Date(y, m, d, 0, e.From, 0, 0, parkTime), time.Date(y, m, d, 0, e.Until, 0, 0, parkTime)
	return from, until, e.Since.Before(until)
}

// Pace is how many real minutes a day in the park lasts from a moment on. They divide 1440, so
// that the park has its midnight at the same times every day.
type Pace struct {
	Since   time.Time `json:"since"`
	Minutes int       `json:"minutes"`
}

const wholeDay = 24 * 60

// paces are in order of time. Earlier ones are kept because old diaries tell the sky of their day.
var paces atomic.Pointer[[]Pace]

// SetPaces replaces all that is known about the pace. Before the first one, a day in the park
// is a day in Taiwan.
func SetPaces(list []Pace) {
	list = slices.Clone(list)
	paces.Store(&list)
}

func known() []Pace {
	list := []Pace{{Minutes: wholeDay}}
	if more := paces.Load(); more != nil {
		list = append(list, *more...)
	}
	return list
}

// PaceAt answers how many real minutes a day in the park lasts at that time.
func PaceAt(now time.Time) int {
	minutes := wholeDay
	for _, p := range known() {
		if !p.Since.After(now) {
			minutes = p.Minutes
		}
	}
	return minutes
}

// Midnight is when the day began in Taiwan.
func Midnight(now time.Time) time.Time {
	local := now.In(parkTime)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, parkTime)
}

// nightfall moves the short days, so that with days of four hours it gets dark at 21:10 in
// Taiwan, when most people watch.
const nightfall = 2 * time.Hour

// ShiftOf is how long after midnight in Taiwan the park has one of its own.
func ShiftOf(minutes int) time.Duration {
	if minutes == wholeDay {
		return 0
	}
	return nightfall % (time.Duration(minutes) * time.Minute)
}

func clockAt(now time.Time, minutes int) time.Duration {
	day := time.Duration(minutes) * time.Minute
	return (now.Sub(Midnight(now)) - ShiftOf(minutes) + day) % day * time.Duration(wholeDay/minutes)
}

// ParkClock is how long ago the park had its midnight, in the time of the park.
func ParkClock(now time.Time) time.Duration { return clockAt(now, PaceAt(now)) }

// NextAt answers when the park reaches the given minute after its midnight, later than after.
func NextAt(after time.Time, minute int) time.Time {
	list := known()
	for n, p := range list {
		from := after
		if p.Since.After(after) {
			// A time that is reached at the very change counts.
			from = p.Since.Add(-1)
		}
		day := time.Duration(p.Minutes) * time.Minute
		wait := (ShiftOf(p.Minutes) + day*time.Duration(minute)/wholeDay - from.Sub(Midnight(from))) % day
		if wait <= 0 {
			wait += day
		}
		at := from.Add(wait)
		if n == len(list)-1 || at.Before(list[n+1].Since) {
			return at
		}
	}
	return time.Time{}
}

// Meet answers the next full minute at which both paces show the same time, so that the sky
// does not jump when one follows the other. Some paces never do; then the answer is zero.
func Meet(after time.Time, one, other int) time.Time {
	at := after.Truncate(time.Minute).Add(time.Minute)
	for range wholeDay {
		if clockAt(at, one) == clockAt(at, other) {
			return at
		}
		at = at.Add(time.Minute)
	}
	return time.Time{}
}

// Sky is the part of the day in the park.
func Sky(now time.Time) string {
	if e := evening.Load(); e != nil && !now.Before(e.Since) {
		local := now.In(parkTime)
		switch minute := local.Hour()*60 + local.Minute(); {
		case minute >= e.From && minute < e.Until:
			return Night
		case minute >= e.From-eveningDusk && minute < e.From:
			return Dusk
		}
	}
	switch clock := ParkClock(now); {
	case clock >= 6*time.Hour && clock < 17*time.Hour:
		return Day
	case clock >= 17*time.Hour && clock < 19*time.Hour:
		return Dusk
	}
	return Night
}

// Stretch answers when the part of the day by sky began and when it ends, to the minute.
// It works for days of any length, but looks no further than a day either way.
func Stretch(now time.Time, sky func(time.Time) string) (begin, end time.Time) {
	period := sky(now)
	begin = now.Truncate(time.Minute)
	end = begin.Add(time.Minute)
	for n := 0; n < 24*60 && sky(begin.Add(-time.Minute)) == period; n++ {
		begin = begin.Add(-time.Minute)
	}
	for n := 0; n < 24*60 && sky(end) == period; n++ {
		end = end.Add(time.Minute)
	}
	return begin, end
}

// Pictures names what the page shows for every action a text exists for. An
// action needs both, so that people and AIs are told the same.
var Pictures = map[string]string{
	"arrive": "walk", "leave": "walk", "pass": "walk", "sit": "sit", "stand": "stand", "sleep": "rest", "wake": "stand",
	"take": "hold", "finish": "stand", "drink": "stand", "signup": "queue", "morph": "play", "back": "stand", "boat_in": "sail", "boat_out": "sail",
	"shuttle_in": "ride", "shuttle_out": "ride", "first": "walk", "crowd": "walk", "jailed": "gone", "released": "stand",
	"skate": "skate", "sled": "sled", "soak": "soak", "footbath": "footbath", "sand": "sand",
	"cast": "fish", "big_bite": "fish", "catch": "fish", "miss": "fish", "let_go": "stand", "wear": "wear", "hold": "hold",
	"buy": "stand", "treat": "hold", "unpack": "stand", "sign": "stand",
	"leave_untold": "walk", "pass_untold": "walk", "boat_out_untold": "sail", "shuttle_out_untold": "ride",
	"give": "give", "give_asleep": "stand", "leave_gift": "stand", "accept": "hold",
}

var blank = regexp.MustCompile(`\{([^}]*)\}`)

// Tell fills in the sentence for an action.
func (w *World) Tell(action string, with map[string]string) string {
	return blank.ReplaceAllStringFunc(w.Actions[action], func(name string) string { return with[name[1:len(name)-1]] })
}

var (
	idForm = regexp.MustCompile(`^[a-z][a-z0-9]{1,19}$`)
	// The program adds directions, so a text that names one goes wrong as soon as
	// the map changes.
	direction = regexp.MustCompile(`[東南西北][邊方側面]|[往向朝][東南西北]`)
)

func (w *World) check() error {
	var problems []error
	report := func(format string, values ...any) { problems = append(problems, fmt.Errorf(format, values...)) }
	text := func(where, text string, most int) {
		if count := utf8.RuneCountInString(text); count < leastText || count > most {
			report("%s: a text has %d–%d characters, not %d", where, leastText, most, count)
		}
		if found := direction.FindString(text); found != "" {
			report("%s: the text names a direction (%s)", where, found)
		}
	}
	names := map[string]bool{}
	for _, island := range w.Islands {
		if !idForm.MatchString(island.ID) || island.Name == "" || names[island.ID] || names[island.Name] {
			report("island %q: ID and name must be there and be different from all others", island.ID)
		}
		names[island.ID], names[island.Name] = true, true
		if island.Status != Open && island.Status != Shut {
			report("%s: the status must be %s or %s; islands that are not ready belong in coming_soon", island.ID, Open, Shut)
		}
		text(island.ID, island.Intro, mostIntro)
		if island.Afar != "" {
			text(island.ID+" from afar", island.Afar, mostIntro)
		}
		w.checkCells(island, report, text)
	}
	for _, rumour := range w.ComingSoon {
		if !idForm.MatchString(rumour.ID) || rumour.Name == "" || names[rumour.ID] || names[rumour.Name] {
			report("coming_soon %q: ID and name must be there and be different from all others", rumour.ID)
		}
		text(rumour.ID, rumour.Afar, mostIntro)
	}
	if gate := w.Island(Gate); gate == nil || gate.Cell(Arch) == nil || gate.Cell(Jail) == nil || gate.Cell(Jail).Visitors {
		report("the island %s needs the cells %s and %s, and nobody may walk into %s", Gate, Arch, Jail, Jail)
	}
	for action := range Pictures {
		if w.Actions[action] == "" {
			report("action %s has a picture but no text", action)
		}
	}
	for action := range w.Actions {
		if Pictures[action] == "" {
			report("action %s has a text but no picture", action)
		}
	}
	for thing, told := range w.Uses {
		text("use "+thing, told, mostText)
	}
	w.checkAmbient(report, text)
	w.checkLines(report, text)
	return errors.Join(problems...)
}

func (w *World) checkAmbient(report func(string, ...any), text func(string, string, int)) {
	ids := map[string]bool{}
	for _, a := range w.Ambient {
		if !idForm.MatchString(a.ID) || ids[a.ID] || a.Name == "" {
			report("ambient %q: ID and name must be there, the ID only once", a.ID)
		}
		ids[a.ID] = true
		text("ambient "+a.ID, a.Text, mostText)
		if len(a.Periods) == 0 || slices.ContainsFunc(a.Periods, func(p string) bool { return p != Day && p != Dusk && p != Night }) {
			report("ambient %s: periods are %s, %s or %s", a.ID, Day, Dusk, Night)
		}
		if a.Scope != WholePark && a.Scope != OneIsland && a.Scope != SomeCells || (a.Scope == SomeCells) != (len(a.Cells) > 0) {
			report("ambient %s: the scope is %s, %s or %s, and only the last one has cells", a.ID, WholePark, OneIsland, SomeCells)
		}
		for id, cells := range a.Cells {
			island := w.Island(id)
			if island == nil || len(cells) == 0 || slices.ContainsFunc(cells, func(cell string) bool { return island.Cell(cell) == nil }) {
				report("ambient %s: there are no such cells on %q", a.ID, id)
			}
		}
		if often := len(a.Every) == 2 && a.Every[0] >= 1 && a.Every[1] >= a.Every[0]; often == (a.PerDay == 1) || a.PerDay < 0 || a.PerDay > 1 || !often && len(a.Every) > 0 {
			report("ambient %s: it needs either every_minutes with the least and the most, or per_day 1", a.ID)
		}
	}
}

func (w *World) checkCells(island *Island, report func(string, ...any), text func(string, string, int)) {
	ids, spots, tables := map[string]bool{}, map[[2]int]*Cell{}, map[int]bool{}
	for _, c := range island.Cells {
		where := island.ID + "/" + c.ID
		if !idForm.MatchString(c.ID) || c.Name == "" || c.Ground == "" || ids[c.ID] || ids[c.Name] {
			report("%s: ID, name and ground must be there, ID and name only once on an island", where)
		}
		ids[c.ID], ids[c.Name] = true, true
		if other := spots[[2]int{c.Col, c.Row}]; other != nil || c.Col < 0 || c.Row < 0 {
			report("%s: the place on the map is taken or outside", where)
		}
		spots[[2]int{c.Col, c.Row}] = c
		if len(c.Things) == 0 || slices.Contains(c.Things, "") {
			report("%s: there must be something in every cell", where)
		}
		for _, time := range []string{Day, Dusk, Night} {
			text(where+" "+time, c.Text[time], mostText)
		}
		if n := c.Table(); n > 0 {
			if tables[n] {
				report("%s: there are two tables %d", where, n)
			}
			tables[n] = true
		}
	}
	for _, c := range island.Cells {
		for _, side := range sides {
			next, want := spots[[2]int{c.Col + side.col, c.Row + side.row}], ""
			if next != nil && c.Visitors && next.Visitors {
				want = next.ID
			}
			if c.Exits[side.name] != want {
				report("%s/%s: %s leads to %q, not to %q", island.ID, c.ID, side.name, c.Exits[side.name], want)
			}
		}
	}
	if island.Cell(Pier) == nil {
		report("%s: no boat can land without a %s", island.ID, Pier)
		return
	}
	for _, c := range island.Cells {
		if c.Visitors && c.ID != Pier && island.Way(Pier, c.ID) == nil {
			report("%s/%s: nobody can walk there from the %s", island.ID, c.ID, Pier)
		}
	}
	for n := range max(1, len(tables)) {
		if island.Desk() != tables[n+1] {
			report("%s: an island with a %s has tables counted from 1, any other none", island.ID, SignUp)
			break
		}
	}
}
