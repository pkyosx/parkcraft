package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"maps"
	"math"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"ai-resort/internal/world"
)

const (
	sceneSwitch = "scene-things"
	// sideSwitch is for the things that somebody on the staff has at hand, and only for them.
	sideSwitch = "side-things"
	// partSwitch is for what three residents do in the same night, each a part of it.
	partSwitch = "night-parts"
	// resultSwitch is for what stays once three have done it. Closing it takes that back.
	resultSwitch = "night-result"
	nightNews    = "night"
	mostScene    = 80
	// mostSaid is for the words that go with using a thing.
	mostSaid = 100
	// Nobody finds the right words by trying all of them.
	saidSpan = 10 * time.Minute
	saidSoon = 6
	saidADay = 100
)

var errSaidDay = errors.New("enough_today: 今天說得夠多了，明天再試。")

var errSaidLong = errors.New("too_long: words 最多 100 個字，而且只能是一般的文字。")

// sceneID is the form of an ID and of a state. A page draws what it has no picture for as ever.
var sceneID = regexp.MustCompile(`^[a-z][a-z0-9-]{1,19}$`)

// SceneThing is what the page draws of a thing. Look tells the same in words.
type SceneThing struct {
	ID    string `json:"id"`
	Cell  string `json:"cell"`
	State string `json:"state"`
	// Time is only for what happens once: the page is told a little earlier, so that everybody
	// sees it begin together.
	Time *time.Time `json:"time,omitempty"`
}

// sceneSight is a thing at a place, such as "gate/pier".
type sceneSight struct {
	At    string `json:"at"`
	State string `json:"state"`
	Text  string `json:"text"`
}

// sceneStep holds during a share of a part of the day, from 0 at its beginning to 1 at its end.
type sceneStep struct {
	sceneSight
	In string `json:"in"`
	// While is only for a thing that follows somebody. Empty means whatever they do.
	While string  `json:"while"`
	From  float64 `json:"from"`
	// To may be left out for the end.
	To float64 `json:"to"`
	// Since is the first moment of the step in real time. Left out, it has always been there.
	Since time.Time `json:"since"`
	// Done is 1, 2 or 3 for a step that holds only once that part is done, until the night ends.
	Done int `json:"done"`
}

const (
	// whileOut is from when they leave the island of the thing at night until they are there
	// again. Who left before the night began is not out.
	whileOut = "out"
	// whileAt is while they are out and at the place of the step.
	whileAt = "at"
	// whileBack is from then until the next night. Nobody stays out for longer than the night.
	whileBack = "back"
)

// outing is what somebody whom a thing follows did in a night.
type outing struct {
	Night time.Time `json:"night"`
	// Seen is set once they were on the island of the thing in that night.
	Seen bool `json:"seen,omitempty"`
	Out  bool `json:"out,omitempty"`
	Back bool `json:"back,omitempty"`
	// At is where they are while they are out, empty on a boat.
	At string `json:"at,omitempty"`
}

func (o outing) fits(step sceneStep) bool {
	switch step.While {
	case whileOut:
		return o.Out
	case whileAt:
		return o.Out && o.At == step.At
	case whileBack:
		return o.Back
	}
	return true
}

// sceneRing is something that happens once. Whoever is at one of the places hears of it.
type sceneRing struct {
	Time time.Time `json:"time"`
	At   string    `json:"at"`
	Hear []string  `json:"hear"`
	Text string    `json:"text"`
}

const (
	ringing = "ringing"
	// ringShown is how long the page is told of a ring before and after it.
	ringShown = 10 * time.Second
	// nightPause is between two notices of the same part.
	nightPause = 5 * time.Minute
	// nightRings is how often in an hour they wake somebody.
	nightRings = 6
	// ringLate is how late a ring may still come, after a restart.
	ringLate = time.Minute
)

// sceneEntry has a home, or is held by somebody, or only rings.
type sceneEntry struct {
	ID   string     `json:"id"`
	Home sceneSight `json:"home"`
	// Held is the post of who has it at hand while no step puts it elsewhere.
	Held  string      `json:"held"`
	Rings []sceneRing `json:"rings"`
	// Follows is the post of somebody on the staff.
	Follows string      `json:"follows"`
	Steps   []sceneStep `json:"steps"`
	// Together settles the thing when the first three have done all parts in one night.
	Together bool `json:"together"`
	// Settled is what there is in addition once the thing stays home for good.
	Settled []struct {
		ID string `json:"id"`
		sceneSight
		// Hides is a piece of what the place says of itself that is not true any more.
		Hides string `json:"hides"`
	} `json:"settled"`
}

// scenes moves things about with the parts of the day. The file is one of its own beside
// the server: what is in it must never be in the repository, an answer or a log. The lock
// is taken last.
type scenes struct {
	store *store
	open  func() bool
	// side tells whether the things at hand may be elsewhere.
	side  func() bool
	parts func() bool
	// barred tells who may not take part.
	barred func(id string) bool
	trios  *trios
	atlas  *world.World
	sky    func(time.Time) string

	mu     sync.Mutex
	path   string
	read   fileMark
	things []sceneEntry
	// night has the parts and their words.
	night sceneBook
	// wrong counts by the part and by who said something else.
	wrong map[string]int
	// met is the night in which somebody last read First, by the same key.
	met map[string]time.Time
	// said is when somebody last said something with a thing, and today how often.
	said  map[string][]time.Time
	today map[string]int
	day   string
	// counted is how many different ones were needed when it was last looked for them.
	counted int
	// noticed is when everybody last heard of each part.
	noticed [3]time.Time
	settled map[string]time.Time
	outings map[string]outing
	// rung is by the thing and the time.
	rung map[string]bool
	// broken is set while nobody knows what has been settled.
	broken bool
	// The part of the day is measured once a minute, however many pages ask.
	minute, begin, end time.Time
	period             string
}

func newScenes(s *store, atlas *world.World) *scenes {
	c := &scenes{store: s, atlas: atlas, open: func() bool { return false }, side: func() bool { return false }, parts: func() bool { return false }, barred: func(string) bool { return false }, trios: newTrios(s), wrong: map[string]int{}, met: map[string]time.Time{}, said: map[string][]time.Time{}, today: map[string]int{}, sky: world.Sky, settled: map[string]time.Time{}, outings: map[string]outing{}, rung: map[string]bool{}}
	if err := s.read(&c.settled, "scenes"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Printf("things stay where they are, what was settled cannot be read: %v", err)
		c.broken = true
	}
	if c.settled == nil {
		c.settled = map[string]time.Time{}
	}
	if err := s.read(&c.outings, "scene-outings"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Printf("who is out tonight cannot be read: %v", err)
	}
	if c.outings == nil {
		c.outings = map[string]outing{}
	}
	if err := s.read(&c.rung, "scene-rung"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Printf("what has rung cannot be read: %v", err)
	}
	if c.rung == nil {
		c.rung = map[string]bool{}
	}
	return c
}

func (c *scenes) manage(all *controls) {
	all.startClosed(sceneSwitch)
	all.add(Switch{ID: sceneSwitch, Title: "場景變化", Ready: true, Effects: []string{"島上的景物馬上回到平常的樣子。", "再打開時，會從當下的時段接著變化。"}})
	c.open = func() bool { return all.allows(sceneSwitch) }
	all.startClosed(sideSwitch)
	all.add(Switch{ID: sideSwitch, Title: "手邊小物", Ready: true, Effects: []string{"員工手邊的東西馬上回到平常的樣子。", "島上其他景物不受影響。"}})
	c.side = func() bool { return all.allows(sideSwitch) }
	all.startClosed(partSwitch)
	all.add(Switch{ID: partSwitch, Title: "夜晚的回應", Ready: true, Effects: []string{"夜晚做的事不再讓景物有反應，也不再記錄。", "已經永久改變的景物會維持。"}})
	c.parts = func() bool { return all.allows(partSwitch) }
	all.add(Switch{ID: resultSwitch, Title: "夜晚的結果", Ready: true, Effects: []string{"還原已經完成的結果，島上回到完成以前的樣子，今晚做過的也重新算起。", "關著的時候不會完成。再打開後，要重新完成。", "完成過的紀錄留在檔案裡，但不再算數。"}})
	c.trios.open = func() bool { return all.allows(resultSwitch) }
}

// use names the file. Without a good one nothing moves.
func (c *scenes) use(path string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.path, c.read = path, fileMark{size: -1}
	c.refresh()
}

// refresh reads the file again if it has changed. The lock is held.
func (c *scenes) refresh() {
	if c.path == "" {
		return
	}
	mark := fileMark{}
	if info, err := os.Stat(c.path); err == nil {
		mark = fileMark{info.Size(), info.ModTime()}
	}
	if mark == c.read {
		return
	}
	c.read = mark
	c.things, c.night = nil, sceneBook{}
	if book, err := loadScenes(c.path, c.atlas); err == nil {
		c.things, c.night = book.Things, *book
	} else {
		log.Printf("things stay where they are, their file cannot be used: %v", err)
	}
}

type sceneBook struct {
	Things []sceneEntry `json:"things"`
	Parts  []scenePart  `json:"parts"`
	// Again is for who has done another part tonight.
	Again string `json:"again"`
	// OneMore ends a notice when all parts are done, but not by enough different ones.
	OneMore string `json:"one_more"`
	// Finished tells everybody that three have done it.
	Finished string `json:"finished"`
	// People is how many different ones it takes from some time on, three before that.
	People []struct {
		Since time.Time `json:"since"`
		Count int       `json:"count"`
	} `json:"people"`
	// Ends is when it is completed even if nobody has done it.
	Ends time.Time `json:"ends"`
}

func (b *sceneBook) needed(now time.Time) int {
	count := len(trioBook{}.Parts)
	for _, change := range b.People {
		if !now.Before(change.Since) {
			count = change.Count
		}
	}
	return count
}

func loadScenes(path string, atlas *world.World) (*sceneBook, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var file sceneBook
	reader := json.NewDecoder(bytes.NewReader(data))
	reader.DisallowUnknownFields()
	if err := reader.Decode(&file); err != nil {
		// The error of the decoder could quote the file.
		return nil, errors.New("the file is not a list of things")
	}
	if _, err := reader.Token(); err != io.EOF {
		return nil, errors.New("there is more after the list of things")
	}
	ids := map[string]bool{}
	fresh := func(id string) bool {
		known := ids[id]
		ids[id] = true
		return sceneID.MatchString(id) && !known
	}
	good := func(s sceneSight) bool {
		island, cell, _ := strings.Cut(s.At, "/")
		place := atlas.Island(island)
		return place != nil && place.Cell(cell) != nil && sceneID.MatchString(s.State) &&
			strings.TrimSpace(s.Text) != "" && !strings.ContainsAny(s.Text, "\r\n") && utf8.RuneCountInString(s.Text) <= mostScene
	}
	for n, thing := range file.Things {
		if !fresh(thing.ID) {
			return nil, fmt.Errorf("thing %d: its ID is wrong", n+1)
		}
		switch homeless := (thing.Home == sceneSight{}) && thing.Follows == "" && len(thing.Settled) == 0 && !thing.Together; {
		case thing.Held != "":
			if !homeless || postOf(thing.Held) == nil || len(thing.Steps) == 0 || len(thing.Rings) > 0 {
				return nil, fmt.Errorf("thing %d: nobody can have it at hand", n+1)
			}
		case len(thing.Rings) > 0:
			if !homeless || len(thing.Steps) > 0 {
				return nil, fmt.Errorf("thing %d: what rings does nothing else", n+1)
			}
		case !good(thing.Home):
			return nil, fmt.Errorf("thing %d: its home is wrong", n+1)
		}
		for k, ring := range thing.Rings {
			for _, at := range append([]string{ring.At}, ring.Hear...) {
				if !good(sceneSight{At: at, State: ringing, Text: ring.Text}) || ring.Time.IsZero() {
					return nil, fmt.Errorf("thing %d: ring %d is wrong", n+1, k+1)
				}
			}
		}
		if thing.Follows != "" && postOf(thing.Follows) == nil {
			return nil, fmt.Errorf("thing %d: it follows nobody", n+1)
		}
		for k := range thing.Steps {
			if thing.Steps[k].To == 0 {
				thing.Steps[k].To = 1
			}
			step := thing.Steps[k]
			if step.While != "" && (thing.Follows == "" || !slices.Contains([]string{whileOut, whileAt, whileBack}, step.While)) {
				return nil, fmt.Errorf("thing %d: step %d waits for nobody", n+1, k+1)
			}
			if !good(step.sceneSight) || step.In != world.Day && step.In != world.Dusk && step.In != world.Night || step.From < 0 || step.From >= step.To || step.To > 1 {
				return nil, fmt.Errorf("thing %d: step %d is wrong", n+1, k+1)
			}
			if step.Done != 0 && (step.Done < 1 || step.Done > 3 || step.In != world.Night) {
				return nil, fmt.Errorf("thing %d: step %d is of no part", n+1, k+1)
			}
			for _, other := range thing.Steps[:k] {
				if other.At == step.At && other.In == step.In && other.From < step.To && step.From < other.To && (step.While == "" || other.While == "" || (step.While == whileBack) == (other.While == whileBack)) {
					return nil, fmt.Errorf("thing %d: step %d is at the same time and place as another", n+1, k+1)
				}
			}
		}
		for k, more := range thing.Settled {
			if !fresh(more.ID) || !good(more.sceneSight) {
				return nil, fmt.Errorf("thing %d: what there is once it is settled is wrong at %d", n+1, k+1)
			}
			if more.Hides != "" && !hidesSome(atlas, more.At, more.Hides) {
				return nil, fmt.Errorf("thing %d: what is hidden once it is settled is wrong at %d", n+1, k+1)
			}
		}
	}
	if n := len(file.Parts); n != 0 && n != len(trioBook{}.Parts) {
		return nil, errors.New("a night has three parts or none")
	}
	for n, part := range file.Parts {
		if err := part.check(atlas, good); err != nil {
			return nil, fmt.Errorf("part %d: %w", n+1, err)
		}
		if part.Notice != "" && (file.OneMore == "" || slices.ContainsFunc(file.Parts, func(p scenePart) bool { return p.Missing == "" })) {
			return nil, fmt.Errorf("part %d: its notice cannot tell what is missing", n+1)
		}
	}
	if len(file.Parts) == 0 && (len(file.People) > 0 || !file.Ends.IsZero()) {
		return nil, errors.New("a night without parts does not end")
	}
	for n, change := range file.People {
		if change.Since.IsZero() || n > 0 && !change.Since.After(file.People[n-1].Since) || change.Count < 1 || change.Count > len(trioBook{}.Parts) {
			return nil, fmt.Errorf("the number of people is wrong at %d", n+1)
		}
	}
	for _, text := range []string{file.Again, file.OneMore, file.Finished} {
		if text != "" && (len(file.Parts) == 0 || !good(sceneSight{At: file.Parts[0].At, State: "done", Text: text})) {
			return nil, errors.New("a line of the night is wrong")
		}
	}
	return &file, nil
}

// scenePart is one of the three parts of a night. It is done by using a thing, and with
// rules only by saying what fits with it.
type scenePart struct {
	At    string `json:"at"`
	Thing string `json:"thing"`
	// Rules are tried in order on what bareWords leaves. The first that fits decides, and
	// what fits none does not count.
	Rules []wordRule `json:"rules"`
	// Text is for whoever did it.
	Text string `json:"text"`
	// First is for who said nothing with it, and for whatever did not fit the first time in
	// a night. Wrong is for what does not fit after that: once, twice and so on, and the
	// last one stays. Early follows the usual answer to words before the night.
	First string   `json:"first"`
	Wrong []string `json:"wrong"`
	Early string   `json:"early"`
	// Notice tells everybody that it was done, and Missing that it is still to be done.
	Notice  string `json:"notice"`
	Missing string `json:"missing"`
	// Once leaves it at one notice a night.
	Once bool `json:"notice_once"`
}

type wordRule struct {
	Has    []wordPattern `json:"has"`
	Unless []wordPattern `json:"unless"`
	Right  bool          `json:"right"`
	// Text takes the place of what is told for the wrong words.
	Text string `json:"text"`
}

type wordPattern struct{ *regexp.Regexp }

func (p *wordPattern) UnmarshalJSON(data []byte) (err error) {
	var text string
	if err = json.Unmarshal(data, &text); err == nil {
		p.Regexp, err = regexp.Compile(text)
	}
	return err
}

func (r wordRule) fits(words string) bool {
	has := func(p wordPattern) bool { return p.MatchString(words) }
	return !slices.ContainsFunc(r.Unless, has) && !slices.ContainsFunc(r.Has, func(p wordPattern) bool { return !has(p) })
}

// takes answers whether the words fit, and the line of the rule that decided.
func (p scenePart) takes(words string) (bool, string) {
	if len(p.Rules) == 0 {
		return true, ""
	}
	n := slices.IndexFunc(p.Rules, func(r wordRule) bool { return r.fits(words) })
	if n < 0 {
		return false, ""
	}
	return p.Rules[n].Right, p.Rules[n].Text
}

// bareWords leaves out the case, the width, spaces and punctuation.
func bareWords(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsPunct(r) || unicode.IsSymbol(r) {
			return -1
		}
		return r
	}, bare(text))
}

func (p scenePart) check(atlas *world.World, good func(sceneSight) bool) error {
	line := func(text string) bool { return good(sceneSight{At: p.At, State: "done", Text: text}) }
	if !line(p.Text) {
		return errors.New("its place or text is wrong")
	}
	for _, text := range append([]string{p.First, p.Early, p.Notice, p.Missing}, p.Wrong...) {
		if text != "" && !line(text) {
			return errors.New("one of its lines is wrong")
		}
	}
	if len(p.Rules) == 0 && (p.First != "" || p.Early != "" || len(p.Wrong) > 0) || slices.Contains(p.Wrong, "") {
		return errors.New("a line for words has no use")
	}
	island, cell, _ := strings.Cut(p.At, "/")
	if !slices.Contains(atlas.Island(island).Cell(cell).Things, p.Thing) {
		return errors.New("the thing is not there")
	}
	if len(p.Rules) > 0 && !slices.ContainsFunc(p.Rules, func(r wordRule) bool { return r.Right }) {
		return errors.New("nothing that is said counts")
	}
	for _, r := range p.Rules {
		// An expression that is null in the file has none.
		for _, one := range append(slices.Clone(r.Has), r.Unless...) {
			if one.Regexp == nil || one.MatchString("") {
				return errors.New("a rule takes silence")
			}
		}
		if len(r.Has) == 0 {
			return errors.New("a rule takes everything")
		}
		if r.Text != "" && (r.Right || !line(r.Text)) {
			return errors.New("the line of a rule is wrong")
		}
	}
	return nil
}

type sceneView struct {
	SceneThing
	text string
	// usual is set while a thing is as the page draws it anyway.
	usual bool
}

// at lists what there is to see of the things on an island.
func (c *scenes) at(island string, now time.Time) []sceneView {
	open, side := c.open(), c.side()
	if !open && !side {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.refresh()
	if c.broken || len(c.things) == 0 {
		return nil
	}
	var list []sceneView
	add := func(id string, s sceneSight, usual bool) {
		if place, cell, _ := strings.Cut(s.At, "/"); place == island {
			list = append(list, sceneView{SceneThing{ID: id, Cell: cell, State: s.State}, s.Text, usual})
		}
	}
	for _, thing := range c.things {
		if thing.Held != "" {
			for _, step := range c.holding(thing, now) {
				if side {
					add(thing.ID, step.sceneSight, false)
				}
			}
			continue
		} else if !open {
			continue
		}
		for _, ring := range thing.Rings {
			if past := now.Sub(ring.Time); past < -ringShown || past >= ringShown {
				continue
			} else if past < 0 {
				ring.Text = ""
			}
			before := len(list)
			if add(thing.ID, sceneSight{ring.At, ringing, ring.Text}, false); len(list) > before {
				at := ring.Time.UTC()
				list[before].Time = &at
			}
		}
		if len(thing.Rings) > 0 {
			continue
		}
		if _, done := c.settled[thing.ID]; done {
			add(thing.ID, thing.Home, true)
			for _, more := range thing.Settled {
				add(more.ID, more.sceneSight, false)
			}
			continue
		}
		home, usual := thing.Home, true
		for _, step := range c.holding(thing, now) {
			if step.At == home.At {
				home, usual = step.sceneSight, false
			} else {
				add(thing.ID, step.sceneSight, false)
			}
		}
		add(thing.ID, home, usual)
	}
	return list
}

// holding lists the steps of a thing that hold now. The lock is held.
func (c *scenes) holding(thing sceneEntry, now time.Time) []sceneStep {
	period, share := c.measure(now)
	var list []sceneStep
	for _, step := range thing.Steps {
		if step.In == period && share >= step.From && share < step.To && !now.Before(step.Since) && c.outings[thing.ID].fits(step) &&
			(step.Done == 0 || c.parts() && c.trios.lit(step.Done-1, c.begin)) {
			list = append(list, step)
		}
	}
	return list
}

// lacking lists what somebody on the staff does not have at hand, although they do usually.
func (c *scenes) lacking(post string, now time.Time) []string {
	if !c.side() {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.refresh()
	if c.broken {
		return nil
	}
	var list []string
	for _, thing := range c.things {
		if thing.Held == post && len(c.holding(thing, now)) > 0 {
			list = append(list, thing.ID)
		}
	}
	return list
}

// ring lets hear what rings now, once. hear is told the places, such as "gate/pier".
func (c *scenes) ring(now time.Time, hear func(places []string, text string)) {
	if !c.open() {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.refresh()
	for _, thing := range c.things {
		for _, ring := range thing.Rings {
			key := thing.ID + " " + ring.Time.UTC().Format(time.RFC3339)
			if past := now.Sub(ring.Time); past < 0 || past >= ringLate || c.rung[key] {
				continue
			}
			c.rung[key] = true
			if err := c.store.save(c.rung, "scene-rung"); err != nil {
				log.Printf("it was not saved that something has rung: %v", err)
			}
			hear(append([]string{ring.At}, ring.Hear...), ring.Text)
		}
	}
}

// nightTold is what somebody reads before and after the usual answer to using a thing, and
// what everybody else is to know. With Finished, that is for everybody.
type nightTold struct {
	Before, After, Notice string
	Finished              bool
}

// used is for a thing that a part of the night is done with. Parts are done only at night.
func (c *scenes) used(at Spot, thing, words, id string, outside bool, now time.Time) (told nightTold, err error) {
	if !c.open() || !c.parts() || c.barred(id) {
		return told, nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.refresh()
	n := slices.IndexFunc(c.night.Parts, func(p scenePart) bool { return p.At == at.Island+"/"+at.Cell && p.Thing == thing })
	if n < 0 || c.broken {
		return told, nil
	}
	part := c.night.Parts[n]
	words = bareWords(words)
	period, _ := c.measure(now)
	// Nothing is looked for any more once three have done it.
	complete, needed := c.trios.complete(), c.night.needed(now)
	if words != "" && len(part.Rules) > 0 && !(complete && period != world.Night) {
		if err := c.maySay(id, now); err != nil {
			return told, err
		}
	}
	if right, line := part.takes(words); period != world.Night {
		if words != "" && !complete {
			told.After = part.Early
		}
		return told, nil
	} else if !right {
		if !complete {
			told.Before = c.hint(n, id, words, line)
		}
		return told, nil
	}
	news, err := c.trios.did(n, id, outside, needed, c.begin, now)
	if err != nil {
		log.Printf("a part of the night was not saved: %v", err)
		return told, nil
	}
	told.Before = part.Text
	switch {
	case news.Trio != nil:
		told.Notice, told.Finished = c.night.Finished, !complete
	case complete:
	default:
		if news.Again && c.night.Again != "" {
			told.Before += "\n" + c.night.Again
		}
		if part.Notice != "" && (news.First || news.New && !part.Once && now.Sub(c.noticed[n]) >= nightPause) {
			c.noticed[n] = now
			if told.Notice = part.Notice + c.night.OneMore; news.Missing >= 0 {
				told.Notice = part.Notice + c.night.Parts[news.Missing].Missing
			}
		}
	}
	if complete {
		told.Notice = ""
	}
	return told, nil
}

// hint answers those who did not say what a part takes. line is that of the rule that fits.
func (c *scenes) hint(n int, id, words, line string) string {
	part, key := c.night.Parts[n], fmt.Sprint(n, " ", id)
	switch {
	case part.First != "" && (words == "" || !c.met[key].Equal(c.begin)):
		c.met[key] = c.begin
		return part.First
	case words == "" || line != "" || len(part.Wrong) == 0:
		return line
	}
	c.wrong[key]++
	return part.Wrong[min(c.wrong[key], len(part.Wrong))-1]
}

// maySay counts what somebody says with things, unless it was too often.
func (c *scenes) maySay(id string, now time.Time) error {
	if day := world.Date(now); day != c.day {
		c.day = day
		clear(c.today)
	}
	maps.DeleteFunc(c.said, func(_ string, times []time.Time) bool { return now.Sub(times[len(times)-1]) >= saidSpan })
	recent := slices.DeleteFunc(c.said[id], func(at time.Time) bool { return now.Sub(at) >= saidSpan })
	switch {
	case c.today[id] >= saidADay:
		return errSaidDay
	case len(recent) >= saidSoon:
		c.said[id] = recent
		wait := recent[0].Add(saidSpan).Sub(now)
		return fmt.Errorf("too_fast: 先歇一下，%d 分鐘後再說。", int((wait+time.Minute-1)/time.Minute))
	}
	c.said[id] = append(recent, now)
	c.today[id]++
	return nil
}

// dark tells whether it is night.
func (c *scenes) dark(now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	period, _ := c.measure(now)
	return period == world.Night
}

// conclude settles what waits for the first trio, and unsettles it once that was taken
// back. It is asked again and again, so that a restart in between loses nothing. It
// tells whether the night was completed just now, by the time alone.
func (c *scenes) conclude(now time.Time) (text string, completed bool) {
	if c.trios.broken {
		return
	}
	active := c.open() && c.parts()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.refresh()
	if c.broken {
		return
	}
	complete := c.trios.complete()
	if active && !complete {
		completed = c.byTime(now)
		text, complete = c.night.Finished, completed
	}
	if complete && !active {
		return
	}
	next := maps.Clone(c.settled)
	for _, thing := range c.things {
		if _, done := next[thing.ID]; !thing.Together || done == complete {
			continue
		} else if complete {
			next[thing.ID] = now.UTC()
		} else {
			delete(next, thing.ID)
		}
	}
	if len(next) == len(c.settled) {
		return
	}
	if err := c.store.save(next, "scenes"); err != nil {
		log.Printf("what three have done changed nothing yet: %v", err)
		return
	}
	c.settled = next
	return
}

// byTime completes the night when fewer are needed than before, or when it is over. The
// lock is held.
func (c *scenes) byTime(now time.Time) bool {
	if len(c.night.Parts) == 0 {
		return false
	}
	if needed := c.night.needed(now); needed != c.counted {
		c.measure(now)
		done, err := c.trios.recount(needed, c.begin, now)
		if err != nil {
			log.Printf("the end of the night was not saved: %v", err)
			return false
		}
		c.counted = needed
		if done {
			return true
		}
	}
	if c.night.Ends.IsZero() || now.Before(c.night.Ends) {
		return false
	}
	done, err := c.trios.end(c.night.Ends, now)
	if err != nil {
		log.Printf("the end of the night was not saved: %v", err)
	}
	return done
}

// partPlaces lists the names of the places where the parts of the night are done.
func (c *scenes) partPlaces() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	var names []string
	for _, part := range c.night.Parts {
		island, cell, _ := strings.Cut(part.At, "/")
		names = append(names, c.atlas.Island(island).Cell(cell).Name)
	}
	return names
}

// concluded tells whether the islands look as they do once three have done all parts.
func (c *scenes) concluded() bool {
	if !c.open() {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.refresh()
	return !c.broken && slices.ContainsFunc(c.things, func(thing sceneEntry) bool {
		_, done := c.settled[thing.ID]
		return thing.Together && done
	})
}

// measure answers the part of the day and how much of it is over, from 0 to 1. The lock is held.
func (c *scenes) measure(now time.Time) (string, float64) {
	period := c.sky(now)
	if minute := now.Truncate(time.Minute); period != c.period || !minute.Equal(c.minute) {
		c.period, c.minute = period, minute
		c.begin, c.end = world.Stretch(now, c.sky)
	}
	return period, float64(now.Sub(c.begin)) / float64(c.end.Sub(c.begin))
}

// over is how much of the part of the day is over, in hundredths, for all to know.
func (c *scenes) over(now time.Time) float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, share := c.measure(now)
	return math.Floor(share*100) / 100
}

// shown is what the page is told.
func (c *scenes) shown(island string, now time.Time) []SceneThing {
	var list []SceneThing
	for _, view := range c.at(island, now) {
		if !view.usual {
			list = append(list, view.SceneThing)
		}
	}
	return list
}

// lines is what somebody reads who looks around.
func (c *scenes) lines(at Spot, now time.Time) []string {
	var list []string
	for _, view := range c.at(at.Island, now) {
		if view.Cell == at.Cell && view.text != "" {
			list = append(list, view.text)
		}
	}
	return list
}

// told is what a place says of itself, without what is not true any more.
func (c *scenes) told(at Spot, text string) string {
	if !c.open() {
		return text
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.refresh()
	if c.broken {
		return text
	}
	for _, thing := range c.things {
		if _, done := c.settled[thing.ID]; !done {
			continue
		}
		for _, more := range thing.Settled {
			if more.Hides != "" && more.At == at.Island+"/"+at.Cell {
				text = strings.ReplaceAll(text, more.Hides, "")
			}
		}
	}
	return text
}

// hidesSome tells whether a place says a piece at any time of the day, and more than that.
func hidesSome(atlas *world.World, at, piece string) bool {
	island, cell, _ := strings.Cut(at, "/")
	found := false
	for _, text := range atlas.Island(island).Cell(cell).Text {
		found = found || strings.Contains(text, piece)
		if strings.Trim(strings.ReplaceAll(text, piece, ""), "。， ") == "" {
			return false
		}
	}
	return found
}

// follow notes where those are whom things follow. where answers no island for somebody on
// a boat, and false for somebody nobody can see.
func (c *scenes) follow(now time.Time, where func(post string) (Spot, bool)) {
	if !c.open() {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.refresh()
	changed := false
	for _, thing := range c.things {
		if _, done := c.settled[thing.ID]; done || thing.Follows == "" {
			continue
		}
		before := c.outings[thing.ID]
		after := before
		if period, _ := c.measure(now); period != world.Night {
			if after.Out {
				after.Out, after.Back, after.At = false, true, ""
			}
			if now.Sub(after.Night) > 24*time.Hour {
				after = outing{}
			}
		} else {
			if !after.Night.Equal(c.begin) {
				after = outing{Night: c.begin.UTC()}
			}
			if spot, seen := where(thing.Follows); seen {
				after.move(spot, thing.Home.At)
			}
		}
		if after != before {
			c.outings[thing.ID], changed = after, true
		}
	}
	if changed {
		// Unsaved, they are only taken for not having been out after a restart.
		if err := c.store.save(c.outings, "scene-outings"); err != nil {
			log.Printf("who is out tonight was not saved: %v", err)
		}
	}
}

func (o *outing) move(spot Spot, home string) {
	island, _, _ := strings.Cut(home, "/")
	if spot.Island == island {
		o.Seen, o.Back, o.Out, o.At = true, o.Back || o.Out, false, ""
	} else if o.Seen {
		o.Out, o.Back, o.At = true, false, ""
		if spot.Island != "" {
			o.At = spot.Island + "/" + spot.Cell
		}
	}
}

// settle keeps a thing home for good and brings what comes with it. It may be called with
// the lock of the isles held, and again.
func (c *scenes) settle(id string, now time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.refresh()
	if c.broken {
		return errors.New("what was settled cannot be read")
	}
	if _, done := c.settled[id]; done {
		return nil
	}
	if !slices.ContainsFunc(c.things, func(thing sceneEntry) bool { return thing.ID == id }) {
		return errors.New("there is no such thing")
	}
	c.settled[id] = now.UTC()
	if err := c.store.save(c.settled, "scenes"); err != nil {
		delete(c.settled, id)
		return err
	}
	return nil
}
