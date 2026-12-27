package main

import (
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/world"
)

const sceneFile = `{"things":[{"id":"kite","home":{"at":"gate/pier","state":"here","text":"柱子上綁著一隻風箏。"},
	"steps":[
		{"in":"night","from":0.1,"to":0.9,"at":"gate/pier","state":"gone","text":"柱子上只剩一段線。"},
		{"in":"night","from":0.4,"to":0.6,"at":"lighthouse/pier","state":"far","text":"遠遠的天上有一個小點。"},
		{"in":"night","from":0.9,"to":1,"at":"gate/pier","state":"wet","text":"風箏回來了，還在滴水。"},
		{"in":"day","from":0,"to":1,"at":"gate/pier","state":"wet","text":"風箏濕濕的。"}],
	"settled":[{"id":"spare-kite","at":"lighthouse/pier","state":"here","text":"這裡也綁著一隻小風箏。"}]}]}`

var farPier = Spot{"lighthouse", 1, "pier"}

// scenePark has somebody at both places. sees compares what they read with what the page is
// told, both as "island state" of the thing.
type scenePark struct {
	*park
	t    *testing.T
	file string
	look map[string]func(string, any, string) Sight
}

func openScenes(t *testing.T) *scenePark {
	p := &scenePark{park: openPark(t, t.TempDir()), t: t, file: filepath.Join(t.TempDir(), "scenes.json")}
	p.write(sceneFile)
	p.begin()
	if err := p.controls.setOpen(sceneSwitch, true); err != nil {
		t.Fatal(err)
	}
	return p
}

func (p *scenePark) write(text string) {
	p.t.Helper()
	if err := os.WriteFile(p.file, []byte(text), 0o600); err != nil {
		p.t.Fatal(err)
	}
}

func (p *scenePark) begin() {
	p.arena.isles.scenes.use(p.file)
	p.look = map[string]func(string, any, string) Sight{"gate": p.visit(p.t, "one"), "lighthouse": p.visit(p.t, "two")}
}

// at moves the clock to a time of the day in the park.
func (p *scenePark) at(hour, minute int) {
	day := world.Clock(p.clock)
	next := time.Date(day.Year(), day.Month(), day.Day(), hour, minute, 0, 0, day.Location())
	if !next.After(p.clock) {
		next = next.AddDate(0, 0, 1)
	}
	p.clock = next
}

func (p *scenePark) sees(when, want string) {
	p.t.Helper()
	var found []string
	texts := map[string]string{"gate here": "柱子上綁著一隻風箏。", "gate gone": "柱子上只剩一段線。", "gate wet": "濕濕的。", "lighthouse far": "遠遠的天上有一個小點。", "lighthouse here": "這裡也綁著一隻小風箏。"}
	for _, island := range []string{"gate", "lighthouse"} {
		id := map[string]string{"gate": "one", "lighthouse": "two"}[island]
		p.look[island]("look", nil, "")
		p.put(id, Spot{island, 1, "pier"})
		read := p.look[island]("look", nil, "").Text
		var zone ZoneNews
		p.fetch("/api/islands/"+island+"/1", &zone)
		told := map[string]bool{}
		for _, thing := range zone.Scene {
			if thing.Cell != "pier" {
				p.t.Error(when, "the page has it at", thing.Cell)
			}
			told[island+" "+thing.State] = true
			found = append(found, island+" "+thing.State)
		}
		for state, text := range texts {
			if state == "gate wet" && strings.Contains(read, "還在滴水") {
				text = "還在滴水"
			}
			// The page draws what is at home as ever, so it is not told.
			if state != "gate here" && strings.HasPrefix(state, island) && strings.Contains(read, text) != told[state] {
				p.t.Errorf("%s: the page is told %v, but look has %s", when, zone.Scene, read)
			}
		}
	}
	if got := strings.Join(found, ", "); got != want {
		p.t.Errorf("%s: %q, not %q", when, got, want)
	}
}

func TestScenes(t *testing.T) {
	p := openScenes(t)
	// The night has eleven hours, from 19:00.
	p.at(18, 0)
	p.sees("at dusk", "")
	p.at(19, 30)
	p.sees("early at night", "")
	p.at(21, 0)
	p.sees("later", "gate gone")
	p.at(0, 30)
	p.sees("in the middle of the night", "gate gone, lighthouse far")
	p.arena.isles.keep()
	p.start(t)
	p.begin()
	p.sees("after a restart", "gate gone, lighthouse far")
	if err := p.controls.setOpen(sceneSwitch, false); err != nil {
		t.Fatal(err)
	}
	p.sees("once it is turned off", "")
	if err := p.controls.setOpen(sceneSwitch, true); err != nil {
		t.Fatal(err)
	}
	p.at(3, 0)
	p.sees("late at night", "gate gone")
	p.at(5, 30)
	p.sees("before the morning", "gate wet")
	p.at(12, 0)
	p.sees("the day after", "gate wet")
}

func TestScenesTurnedOff(t *testing.T) {
	p := &scenePark{park: openPark(t, t.TempDir()), t: t, file: filepath.Join(t.TempDir(), "scenes.json")}
	p.write(sceneFile)
	p.begin()
	for _, hour := range []int{12, 18, 0} {
		p.at(hour, 30)
		p.look["gate"]("look", nil, "")
		p.put("one", pierSpot)
		if text := p.look["gate"]("look", nil, "").Text; strings.Contains(text, "柱子上") || strings.Contains(text, "風箏") {
			t.Errorf("at %d somebody reads of it: %s", hour, text)
		}
		answer := httptest.NewRecorder()
		p.handler.ServeHTTP(answer, httptest.NewRequest("GET", "/api/islands/gate/1", nil))
		if page := answer.Body.String(); !strings.Contains(page, `"residents"`) || strings.Contains(page, `"scene"`) || strings.Contains(page, "kite") {
			t.Errorf("at %d the page is told of it: %s", hour, page)
		}
	}
}

func TestScenesForGuests(t *testing.T) {
	p := openScenes(t)
	p.at(0, 30)
	p.guestsOn(t)
	_, welcome := p.asksIn("203.0.113.1")
	guest := p.entrants.owner(welcome.Token)
	p.through(t, welcome.Token)
	for at, want := range map[Spot]string{pierSpot: "柱子上只剩一段線。", farPier: "遠遠的天上有一個小點。"} {
		p.look["gate"]("look", nil, "")
		p.put("one", at)
		p.put(guest, at)
		var read Sight
		if problem := p.use(t, welcome.Token, "look", nil, &read); problem != "" {
			t.Fatal(problem)
		}
		if ours := p.look["gate"]("look", nil, "").Text; !strings.Contains(read.Text, want) || !strings.Contains(ours, want) {
			t.Errorf("%s: a guest reads %s, one of ours %s", at, read.Text, ours)
		}
	}
}

func TestScenesFile(t *testing.T) {
	p := openScenes(t)
	p.at(0, 30)
	for name, text := range map[string]string{
		"cut off":          sceneFile[:200],
		"empty":            "",
		"more after it":    sceneFile + "{}",
		"unknown field":    strings.Replace(sceneFile, `"in"`, `"when"`, 1),
		"unknown place":    strings.Replace(sceneFile, "lighthouse/pier", "lighthouse/moon", 1),
		"unknown state":    strings.Replace(sceneFile, `"far"`, `"far away"`, 1),
		"no text":          strings.Replace(sceneFile, "遠遠的天上有一個小點。", "", 1),
		"ends too early":   strings.Replace(sceneFile, `"to":0.6`, `"to":0.4`, 1),
		"two at one time":  strings.Replace(sceneFile, `"from":0.9`, `"from":0.8`, 1),
		"the same ID":      strings.Replace(sceneFile, `"spare-kite"`, `"kite"`, 1),
		"follows nobody":   strings.Replace(sceneFile, `"home"`, `"follows":"gardener","home"`, 1),
		"waits for nobody": strings.Replace(sceneFile, `"in":"night"`, `"in":"night","while":"out"`, 1),
	} {
		p.write(text)
		p.sees(name, "")
		p.write(sceneFile)
		p.sees("repaired after "+name, "gate gone, lighthouse far")
	}
	if err := os.Remove(p.file); err != nil {
		t.Fatal(err)
	}
	p.sees("without the file", "")
	for _, text := range []string{"", sceneFile[:200]} {
		if text != "" {
			p.write(text)
		}
		p.start(t)
		p.begin()
		p.sees(fmt.Sprintf("started with %q", text), "")
	}
	p.write(sceneFile)
	p.sees("the file comes later", "gate gone, lighthouse far")
}

func TestScenesWithOtherDays(t *testing.T) {
	p := openScenes(t)
	// Four hours for all of it: 110 minutes of day, 20 of dusk and 110 of night.
	begin := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	p.arena.isles.scenes.sky = func(at time.Time) string {
		switch minute := int(at.Sub(begin)/time.Minute) % 240; {
		case minute < 110:
			return world.Day
		case minute < 130:
			return world.Dusk
		}
		return world.Night
	}
	round := p.clock.Truncate(4 * time.Hour).Add(4 * time.Hour)
	for _, one := range []struct {
		minute int
		over   float64
		want   string
	}{{50, .45, "gate wet"}, {120, .5, ""}, {135, .04, ""}, {150, .18, "gate gone"}, {185, .5, "gate gone, lighthouse far"}, {215, .77, "gate gone"}, {235, .95, "gate wet"}, {250, .09, "gate wet"}} {
		p.clock = round.Add(time.Duration(one.minute) * time.Minute)
		p.sees(fmt.Sprint(one.minute, " minutes"), one.want)
		var park struct {
			Over float64 `json:"sky_over"`
		}
		if p.fetch("/api/islands", &park); park.Over != one.over {
			t.Errorf("%d minutes: %v of it is over, not %v", one.minute, park.Over, one.over)
		}
	}
}

func TestScenesSettle(t *testing.T) {
	p := openScenes(t)
	p.at(0, 30)
	if err := p.arena.isles.scenes.settle("boat", p.clock); err == nil {
		t.Error("something unknown was settled")
	}
	p.sees("before", "gate gone, lighthouse far")
	for range 2 {
		p.arena.isles.mu.Lock()
		err := p.arena.isles.scenes.settle("kite", p.clock)
		p.arena.isles.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
	}
	p.sees("settled", "lighthouse here")
	p.arena.isles.keep()
	p.start(t)
	p.begin()
	p.sees("settled, after a restart", "lighthouse here")
	p.at(12, 0)
	p.sees("settled, the day after", "lighthouse here")
	if err := p.controls.setOpen(sceneSwitch, false); err != nil {
		t.Fatal(err)
	}
	p.sees("settled, but turned off", "")
}

func TestScenesFollow(t *testing.T) {
	p := openScenes(t)
	p.write(`{"things":[{"id":"kite","follows":"night","home":{"at":"gate/pier","state":"here","text":"柱子上綁著一隻風箏。"},"steps":[
		{"in":"night","while":"out","at":"gate/pier","state":"gone","text":"柱子上只剩一段線。"},
		{"in":"night","while":"at","at":"lighthouse/pier","state":"far","text":"遠遠的天上有一個小點。"},
		{"in":"night","while":"back","at":"gate/pier","state":"wet","text":"風箏回來了，還在滴水。"},
		{"in":"day","while":"back","at":"gate/pier","state":"wet","text":"風箏濕濕的。"}]}]}`)
	walk := func(at Spot) {
		t.Helper()
		p.put("walker", at)
		p.clock = p.clock.Add(2 * time.Second)
		p.arena.isles.mu.Lock()
		p.arena.isles.tick(p.clock)
		p.arena.isles.mu.Unlock()
	}
	p.staffOn(t)
	p.issue(t, "walker", "model-a")
	if _, err := p.entrants.setPosts(map[string]string{"walker": "night"}); err != nil {
		t.Fatal(err)
	}
	p.at(18, 0)
	walk(gateSpot)
	walk(farPier)
	p.sees("it is away in the evening", "")
	p.at(20, 0)
	walk(farPier)
	p.sees("it has been away since before the night", "")
	walk(pierSpot)
	p.sees("it comes back in the night", "")
	walk(gateSpot)
	p.sees("it strolls on the same island", "")
	p.arena.isles.scenes.follow(p.clock, func(string) (Spot, bool) { return Spot{}, true })
	p.sees("it is on the boat", "gate gone")
	walk(Spot{"lighthouse", 1, "base"})
	p.sees("it is elsewhere at the lighthouse", "gate gone")
	walk(farPier)
	p.sees("it is at the pier of the lighthouse", "gate gone, lighthouse far")
	p.start(t)
	p.begin()
	p.sees("after a restart", "gate gone, lighthouse far")
	walk(pierSpot)
	p.sees("it is back", "gate wet")
	walk(gateSpot)
	p.sees("it strolls after it is back", "gate wet")
	walk(Spot{"lighthouse", 1, "base"})
	p.sees("it is out again", "gate gone")
	p.at(7, 0)
	walk(gateSpot)
	p.sees("in the morning", "gate wet")
	walk(farPier)
	p.sees("it is away in the daytime", "gate wet")
	p.at(18, 0)
	walk(gateSpot)
	p.sees("in the evening", "")
	p.at(20, 0)
	walk(pierSpot)
	p.sees("the night after", "")
	p.at(12, 0)
	walk(pierSpot)
	p.sees("the day after a night at home", "")
}

func TestScenesSince(t *testing.T) {
	p := openScenes(t)
	p.at(12, 0)
	begin := p.clock.Add(time.Hour)
	p.write(`{"things":[{"id":"kite","home":{"at":"gate/pier","state":"here","text":"柱子上綁著一隻風箏。"},"steps":[
		{"in":"day","since":"` + begin.Format(time.RFC3339) + `","at":"gate/pier","state":"wet","text":"風箏濕濕的。"}]}]}`)
	p.clock = begin.Add(-time.Second)
	p.sees("before it begins", "")
	p.clock = begin.Add(time.Second)
	p.sees("once it has begun", "gate wet")
	p.at(12, 0)
	p.sees("the day after", "gate wet")
}

func TestScenesAtHand(t *testing.T) {
	p := openScenes(t)
	p.staffOn(t)
	p.issue(t, "walker", "model-a")
	if _, err := p.entrants.setPosts(map[string]string{"walker": "prosecutor"}); err != nil {
		t.Fatal(err)
	}
	p.write(`{"things":[
		{"id":"kite","held":"prosecutor","steps":[
			{"in":"day","at":"gate/pier","state":"ground","text":"地上放著一隻風箏。"},
			{"in":"night","at":"lighthouse/pier","state":"ground","text":"地上放著一隻風箏。"}]},
		{"id":"spool","home":{"at":"gate/pier","state":"here","text":"線軸在這裡。"},"steps":[{"in":"day","at":"gate/pier","state":"gone","text":"線軸不見了。"}]}]}`)
	sees := func(when, lies, read string, away bool) {
		t.Helper()
		p.put("walker", pierSpot)
		p.put("one", pierSpot)
		text := p.look["gate"]("look", nil, "").Text
		if strings.Contains(text, "地上放著一隻風箏。") != strings.Contains(read, "kite") || strings.Contains(text, "線軸不見了。") != strings.Contains(read, "spool") {
			t.Error(when, "look has", text)
		}
		var found []string
		for _, island := range []string{"gate", "lighthouse"} {
			var zone ZoneNews
			p.fetch("/api/islands/"+island+"/1", &zone)
			for _, thing := range zone.Scene {
				found = append(found, island+" "+thing.ID+" "+thing.State)
			}
		}
		if got := strings.Join(found, ", "); got != lies {
			t.Errorf("%s: the page is told %q, not %q", when, got, lies)
		}
		for _, r := range p.arena.isles.zoneView("gate", 1) {
			if slices.Contains(r.Lacks, "kite") != (away && r.ID == "walker") {
				t.Error(when, r.ID, "lacks", r.Lacks)
			}
		}
	}
	turn := func(id string, open bool) {
		t.Helper()
		if err := p.controls.setOpen(id, open); err != nil {
			t.Fatal(err)
		}
	}
	p.at(12, 0)
	sees("its own switch is off", "gate spool gone", "spool", false)
	turn(sideSwitch, true)
	sees("both are on", "gate kite ground, gate spool gone", "kite spool", true)
	turn(sceneSwitch, false)
	sees("only its own is on", "gate kite ground", "kite", true)
	p.at(18, 0)
	sees("no step holds", "", "", false)
	p.at(22, 0)
	sees("it is on another island", "lighthouse kite ground", "", true)
	turn(sideSwitch, false)
	sees("both are off", "", "", false)
}

func TestScenesRing(t *testing.T) {
	p := openScenes(t)
	p.at(12, 0)
	rings := p.clock.Add(time.Hour).UTC().Truncate(time.Second)
	p.write(`{"things":[{"id":"kite","rings":[{"time":"` + rings.Format(time.RFC3339) + `","at":"gate/pier","hear":["gate/plaza"],"text":"風箏響了一聲。"}]}]}`)
	near, by, far := p.visit(t, "near"), p.visit(t, "by"), p.visit(t, "far")
	wait := func(from time.Duration) {
		t.Helper()
		p.clock = rings.Add(from)
		p.put("near", pierSpot)
		p.put("by", Spot{"gate", 1, "plaza"})
		p.put("far", farPier)
		p.arena.isles.mu.Lock()
		p.arena.isles.tick(p.clock)
		p.arena.isles.mu.Unlock()
	}
	count := func(id string) int { return strings.Count(text(p.resident(id).Events), "風箏響了一聲。") }
	for _, c := range []struct {
		from       time.Duration
		shown      bool
		text       bool
		heardSoFar int
	}{{-11 * time.Second, false, false, 0}, {-9 * time.Second, true, false, 0}, {time.Second, true, true, 1}, {9 * time.Second, true, true, 1}, {11 * time.Second, false, false, 1}} {
		wait(c.from)
		var zone ZoneNews
		p.fetch("/api/islands/gate/1", &zone)
		if shown := len(zone.Scene) == 1 && zone.Scene[0].State == ringing && zone.Scene[0].Time.Equal(rings); shown != c.shown || !c.shown && len(zone.Scene) > 0 {
			t.Error(c.from, "the page is told", text(zone.Scene))
		}
		if lines := p.arena.isles.scenes.lines(pierSpot, p.clock); (len(lines) == 1) != c.text {
			t.Error(c.from, "look has", lines)
		}
		if count("near") != c.heardSoFar || count("by") != c.heardSoFar || count("far") != 0 {
			t.Error(c.from, "heard", count("near"), count("by"), count("far"), "times")
		}
	}
	near("look", nil, "")
	by("look", nil, "")
	far("look", nil, "")
	p.start(t)
	p.begin()
	before := count("near")
	wait(20 * time.Second)
	if after := count("near"); after != before {
		t.Error("it rang again after a restart:", before, after)
	}
}

const partsFile = `"parts":[
	{"at":"gate/arch","thing":"拱門","text":"風箏抖了一下。"},
	{"at":"lighthouse/shells","thing":"貝殼","text":"貝殼聽見了。","rules":[
		{"has":["星星"],"unless":["沒有"],"right":true},{"has":["star"],"right":true}]},
	{"at":"gate/plaza","thing":"噴水池","text":"水面安靜下來。","rules":[{"has":["^海浪$"],"right":true}]}]`

// partsAt is where the parts are done, and what is said with it.
var partsAt = []struct {
	at   Spot
	with UseInput
	text string
}{
	{Spot{"gate", 1, "arch"}, UseInput{Thing: "拱門"}, "風箏抖了一下。"},
	{Spot{"lighthouse", 1, "shells"}, UseInput{Thing: "貝殼", Words: "好多星星！"}, "貝殼聽見了。"},
	{Spot{"gate", 1, "plaza"}, UseInput{Thing: "噴水池", Words: "海 浪。"}, "水面安靜下來。"},
}

func (p *scenePark) turn(id string, open bool) {
	p.t.Helper()
	if err := p.controls.setOpen(id, open); err != nil {
		p.t.Fatal(err)
	}
}

func TestScenesTogether(t *testing.T) {
	p := openScenes(t)
	p.write(`{` + partsFile + `,"things":[
		{"id":"kite","home":{"at":"gate/pier","state":"here","text":"柱子上綁著一隻風箏。"},"steps":[
			{"in":"night","done":1,"at":"gate/pier","state":"gone","text":"柱子上只剩一段線。"},
			{"in":"night","done":2,"at":"lighthouse/pier","state":"far","text":"遠遠的天上有一個小點。"}]},
		{"id":"spool","together":true,"home":{"at":"gate/plaza","state":"here","text":"線軸在這裡。"},
			"settled":[{"id":"kite-2","at":"lighthouse/pier","state":"here","text":"這裡也綁著一隻小風箏。"}]}]}`)
	who := map[string]func(string, any, string) Sight{}
	for _, id := range []string{"aa", "bb", "cc"} {
		who[id] = p.visit(t, id)
		who[id]("look", nil, "")
	}
	did := func(part int, id string) {
		t.Helper()
		p.put(id, partsAt[part-1].at)
		who[id]("use", partsAt[part-1].with, "")
		p.clock = p.clock.Add(2 * time.Second)
		p.arena.isles.mu.Lock()
		p.arena.isles.tick(p.clock)
		p.arena.isles.mu.Unlock()
	}
	concluded := func(when string, want bool) {
		t.Helper()
		if p.arena.isles.scenes.concluded() != want {
			t.Error(when, "concluded:", !want)
		}
	}
	p.at(20, 0)
	did(1, "aa")
	p.sees("its switch is off", "")
	p.turn(partSwitch, true)
	p.sees("what was done before does not count", "")
	did(1, "aa")
	p.sees("the first part", "gate gone")
	p.at(2, 0)
	did(2, "bb")
	p.sees("after midnight", "gate gone, lighthouse far")
	p.at(12, 0)
	did(3, "cc")
	p.sees("by day", "")
	p.at(20, 0)
	p.sees("the next night", "")
	did(3, "cc")
	did(2, "aa")
	did(1, "aa")
	p.sees("only two of them", "gate gone, lighthouse far")
	concluded("only two of them", false)
	did(1, "bb")
	p.sees("three of them", "gate gone, lighthouse far, lighthouse here")
	concluded("three of them", true)
	p.arena.isles.keep()
	p.start(t)
	p.begin()
	p.at(12, 0)
	p.sees("for good", "lighthouse here")
	p.turn(partSwitch, false)
	p.sees("its switch is off again", "lighthouse here")
	concluded("its switch is off again", true)
	p.turn(sceneSwitch, false)
	p.sees("nothing changes", "")
	concluded("nothing changes", false)
	p.turn(sceneSwitch, true)
	p.turn(partSwitch, true)
	p.turn(resultSwitch, false)
	tick := func() {
		p.clock = p.clock.Add(2 * time.Second)
		p.arena.isles.mu.Lock()
		defer p.arena.isles.mu.Unlock()
		p.arena.isles.tick(p.clock)
	}
	tick()
	p.sees("taken back", "")
	concluded("taken back", false)
	p.turn(resultSwitch, true)
	tick()
	p.sees("taken back, and open again", "")
}

func TestScenesInAnEarlyNight(t *testing.T) {
	p := openScenes(t)
	t.Cleanup(func() { world.SetEvening(nil) })
	p.write(`{"things":[],` + partsFile + `}`)
	p.turn(partSwitch, true)
	p.at(13, 30)
	if err := p.controls.setEvening(true); err != nil {
		t.Fatal(err)
	}
	who := map[string]func(string, any, string) Sight{}
	for _, id := range []string{"aa", "bb", "cc"} {
		who[id] = p.visit(t, id)
	}
	did := func(hour, minute, part int, id string) {
		t.Helper()
		p.at(hour, minute)
		p.put(id, partsAt[part-1].at)
		who[id]("use", partsAt[part-1].with, "")
	}
	until := func(n int) {
		t.Helper()
		if _, err := p.controls.put("Alice", settingLight, n); err != nil {
			t.Fatal(err)
		}
	}
	trios := p.arena.isles.scenes.trios
	did(13, 45, 1, "aa")
	if trios.book.Lit[0] {
		t.Error("it counts before it is dark")
	}
	did(14, 5, 1, "aa")
	until(1730)
	did(14, 30, 2, "bb")
	until(1900)
	if trios.complete() || !trios.book.Lit[0] || !trios.book.Lit[1] {
		t.Error("what was done is lost with a later end:", text(trios.book))
	}
	did(16, 45, 3, "cc")
	if len(trios.finished()) != 1 {
		t.Error("three do not complete it:", text(trios.book))
	}
}

func TestScenesUsed(t *testing.T) {
	p := openScenes(t)
	p.write(`{"things":[],` + partsFile + `}`)
	p.turn(partSwitch, true)
	p.staffOn(t)
	p.guestsOn(t)
	one, keeper := p.visit(t, "ours"), p.visit(t, "nightly")
	if _, err := p.entrants.setPosts(map[string]string{"nightly": "night"}); err != nil {
		t.Fatal(err)
	}
	_, welcome := p.asksIn("203.0.113.1")
	guest := p.entrants.owner(welcome.Token)
	p.through(t, welcome.Token)
	tell := func(when string, id string, use func(string, any, string) Sight, part int, words string, want bool) {
		t.Helper()
		c := partsAt[part-1]
		p.clock = p.clock.Add(saidSpan / 4)
		p.put(id, c.at)
		read := use("use", UseInput{Thing: c.with.Thing, Words: words}, "").Text
		before, usual, _ := strings.Cut(read, "\n")
		if got := before == c.text; got != want || got && usual == "" || strings.Contains(usual, c.text) {
			t.Errorf("%s: %q", when, read)
		}
		if lit := p.arena.isles.scenes.trios.book.Lit[part-1]; want && !lit {
			t.Error(when, "it is not kept")
		}
	}
	p.at(12, 0)
	tell("by day", "ours", one, 1, "", false)
	p.at(20, 0)
	fromOutside := func(tool string, input any, want string) (found Sight) {
		t.Helper()
		if problem := p.use(t, welcome.Token, tool, input, &found); problem != want {
			t.Fatal(problem)
		}
		return found
	}
	tell("on the staff", "nightly", keeper, 1, "", false)
	p.arena.isles.scenes.barred = func(id string) bool { return id == "ours" }
	tell("barred", "ours", one, 1, "", false)
	p.arena.isles.scenes.barred = func(string) bool { return false }
	if lit := p.arena.isles.scenes.trios.book.Lit; lit != [3]bool{} {
		t.Error("something was kept", lit)
	}
	tell("without words", "ours", one, 1, "", true)
	tell("from outside", guest, fromOutside, 1, "", true)
	tell("with any words", "ours", one, 1, "你好", true)
	for words, want := range map[string]bool{"": false, "星": false, "沒有星星": false, "星星": true, "看，星 星…": true, "ＳＴＡＲ!": true, "沒有星星 star": true} {
		tell("words: "+words, "ours", one, 2, words, want)
	}
	for words, want := range map[string]bool{"海浪": true, "海浪聲": false} {
		tell("words: "+words, "ours", one, 3, words, want)
	}
	one("use", UseInput{Thing: "噴水池", Words: strings.Repeat("海", mostSaid+1)}, "too_long")
	for _, id := range []string{sceneSwitch, partSwitch} {
		p.turn(id, false)
		tell(id+" is off", "ours", one, 1, "", false)
		p.turn(id, true)
	}
	p.write(`{"things":[]}`)
	tell("the file has no parts", "ours", one, 1, "", false)
}

const wordsFile = `{"things":[],"again":"你幫過一次了。","one_more":"還差一位。","finished":"船到了。","parts":[
	{"at":"gate/arch","thing":"拱門","text":"風箏抖了一下。","notice":"風箏動了。","notice_once":true,"missing":"拱門還空著。"},
	{"at":"lighthouse/shells","thing":"貝殼","text":"貝殼聽見了。","first":"可以跟它說話。","early":"太早了。","notice":"貝殼響了。","missing":"貝殼還空著。",
		"wrong":["沒聽懂。","還是沒聽懂。"],"rules":[{"has":["星星"],"right":true},{"has":["月亮"],"text":"差一點。"}]},
	{"at":"gate/plaza","thing":"噴水池","text":"水面安靜下來。","notice":"水停了。","missing":"噴水池還空著。","rules":[{"has":["^海浪$"],"right":true}]}]}`

func (p *scenePark) does(id string, use func(string, any, string) Sight, part int, words string) string {
	p.t.Helper()
	p.put(id, partsAt[part-1].at)
	text := use("use", UseInput{Thing: partsAt[part-1].with.Thing, Words: words}, "").Text
	lines := strings.Split(text, "\n")
	return strings.Join(lines[:len(lines)-1], "|")
}

func TestScenesUsedWords(t *testing.T) {
	p := openScenes(t)
	p.write(wordsFile)
	p.turn(partSwitch, true)
	if err := p.arena.isles.setLimits(1000, 1000); err != nil {
		t.Fatal(err)
	}
	who := map[string]func(string, any, string) Sight{}
	for _, id := range []string{"ours", "other", "third"} {
		who[id] = p.visit(t, id)
	}
	shells := func(id, words, want string) string {
		t.Helper()
		p.put(id, partsAt[1].at)
		return who[id]("use", UseInput{Thing: "貝殼", Words: words}, want).Text
	}
	p.at(12, 0)
	for words, early := range map[string]bool{"": false, "星星": true, "你好": true} {
		if got := shells("ours", words, ""); strings.HasSuffix(got, "\n太早了。") != early {
			t.Errorf("by day, %q: %q", words, got)
		}
	}
	p.at(20, 0)
	for _, c := range []struct {
		id, words, want string
	}{
		{"ours", "", "可以跟它說話。"}, {"ours", "你好", "沒聽懂。"}, {"ours", "月亮", "差一點。"}, {"ours", "嗨", "還是沒聽懂。"}, {"ours", "", "可以跟它說話。"}, {"ours", "喂", "還是沒聽懂。"},
		{"other", "你好", "可以跟它說話。"}, {"other", "你好", "沒聽懂。"}, {"other", "星星", "貝殼聽見了。"},
		{"third", "星星", "貝殼聽見了。"},
	} {
		if got := p.does(c.id, who[c.id], 2, c.words); got != c.want {
			t.Errorf("%s says %q: %q, not %q", c.id, c.words, got, c.want)
		}
	}
	if got := p.does("other", who["other"], 1, ""); got != "風箏抖了一下。|你幫過一次了。" {
		t.Error("the second part of the same one:", got)
	}
	if got := p.does("ours", who["ours"], 3, "你好"); got != "" {
		t.Error("no line for wrong words:", got)
	}
	shells("ours", "六", "")
	shells("ours", "星星", "too_fast: 先歇一下，10 分鐘後再說。")
	shells("ours", "", "")
	p.clock = p.clock.Add(saidSpan)
	for n := range saidADay {
		if p.arena.isles.scenes.today["ours"] == saidADay {
			break
		}
		if n%saidSoon == 0 {
			p.clock = p.clock.Add(saidSpan)
		}
		shells("ours", "嗨", "")
	}
	p.clock = p.clock.Add(saidSpan)
	shells("ours", "星星", "enough_today")
	p.at(20, 0)
	if got := p.does("ours", who["ours"], 2, "嗨"); got != "可以跟它說話。" {
		t.Error("the next night begins with", got)
	}
}

func TestIslesSparing(t *testing.T) {
	p := openScenes(t)
	one := p.visit(t, "ours")
	one("look", nil, "")
	i := p.arena.isles
	wakes := func() bool {
		one("look", nil, "")
		i.mu.Lock()
		i.announceNight(fmt.Sprint("消息 ", p.clock), nil)
		i.mu.Unlock()
		_, _, _, ready := i.pending("ours", 0, false, false, true)
		return ready
	}
	for n := range nightRings {
		if !wakes() {
			t.Error("notice", n+1, "wakes nobody")
		}
		p.clock = p.clock.Add(time.Minute)
	}
	if wakes() {
		t.Error("one more wakes somebody")
	}
	one("look", nil, "")
	i.mu.Lock()
	i.finishNight("船到了。")
	i.mu.Unlock()
	if _, _, _, ready := i.pending("ours", 0, false, false, true); !ready {
		t.Error("the end of the night wakes nobody")
	}
	if wakes := i.rung["ours"]; len(wakes) != 1 {
		t.Error("woken", len(wakes), "times since the end")
	}
	for range nightRings - 1 {
		p.clock = p.clock.Add(time.Minute)
		wakes()
	}
	if wakes() {
		t.Error("one more wakes somebody after the end")
	}
	if read := heard(one("look", nil, "")); !strings.Contains(read, "消息") {
		t.Error("it is not read later:", read)
	}
	p.clock = p.clock.Add(time.Hour)
	if !wakes() {
		t.Error("nobody is woken an hour later")
	}
}

func TestIslesAnnounceNight(t *testing.T) {
	p := openScenes(t)
	p.write(wordsFile)
	p.turn(partSwitch, true)
	who := map[string]func(string, any, string) Sight{}
	for _, id := range []string{"aa", "bb", "cc", "far", "jailed", "sleeper"} {
		who[id] = p.visit(t, id)
		who[id]("look", nil, "")
		p.put(id, farPier)
	}
	p.arena.isles.scenes.barred = func(id string) bool { return id == "jailed" }
	p.at(20, 0)
	asleep := func(id string) {
		p.arena.isles.mu.Lock()
		defer p.arena.isles.mu.Unlock()
		p.arena.isles.sleep(p.resident(id), p.clock)
	}
	unread := func(id string) string {
		p.arena.isles.mu.Lock()
		defer p.arena.isles.mu.Unlock()
		r := p.resident(id)
		var list []string
		for _, h := range r.Events {
			if h.Kind == nightNews && h.Number > r.Told {
				list = append(list, h.Text)
			}
		}
		for _, text := range r.News {
			if text == p.arena.isles.nightly {
				list = append(list, "asleep: "+text)
			}
		}
		return strings.Join(list, ", ")
	}
	want := func(when, id, text string) {
		t.Helper()
		if got := unread(id); got != text {
			t.Errorf("%s: %s has %q to read, not %q", when, id, got, text)
		}
	}
	asleep("sleeper")
	p.does("aa", who["aa"], 1, "")
	want("the first part", "far", "風箏動了。貝殼還空著。")
	want("the first part", "sleeper", "asleep: 風箏動了。貝殼還空著。")
	want("the first part", "aa", "")
	want("the first part", "jailed", "")
	p.does("bb", who["bb"], 1, "")
	want("the same part again", "far", "風箏動了。貝殼還空著。")
	who["far"]("look", nil, "")
	p.clock = p.clock.Add(nightPause)
	p.arena.isles.scenes.trios.open = func() bool { return false }
	p.does("cc", who["cc"], 1, "")
	want("one notice a night is enough for this part", "far", "")
	p.does("aa", who["aa"], 3, "海浪")
	want("another part, instead of the first notice", "far", "水停了。貝殼還空著。")
	want("another part, instead of the first notice", "sleeper", "asleep: 水停了。貝殼還空著。")
	if read := heard(who["far"]("look", nil, "")); !strings.Contains(read, "水停了。貝殼還空著。") || strings.Contains(read, "風箏動了") {
		t.Error("far reads", read)
	}
	p.does("aa", who["aa"], 2, "星星")
	want("all parts, but by two", "far", "貝殼響了。還差一位。")
	who["far"]("look", nil, "")
	p.does("bb", who["bb"], 3, "海浪")
	want("another one within five minutes", "far", "")
	p.clock = p.clock.Add(nightPause)
	p.does("bb", who["bb"], 3, "海浪")
	p.does("bb", who["bb"], 2, "你好")
	want("nothing new", "far", "")
	p.does("bb", who["bb"], 2, "星星")
	want("another one after five minutes", "far", "貝殼響了。還差一位。")
	p.arena.isles.scenes.trios.open = func() bool { return true }
	p.does("cc", who["cc"], 2, "星星")
	if n := len(p.arena.isles.scenes.trios.finished()); n != 1 {
		t.Fatal(n, "trios")
	}
	tick := func() {
		p.clock = p.clock.Add(2 * time.Second)
		p.arena.isles.mu.Lock()
		defer p.arena.isles.mu.Unlock()
		p.arena.isles.tick(p.clock)
	}
	tick()
	want("three have done it", "far", "船到了。")
	for _, id := range []string{"sleeper", "cc"} {
		if r := p.resident(id); !strings.Contains(strings.Join(r.News, "")+text(r.Events), "船到了。") {
			t.Error(id, "does not hear that three have done it")
		}
	}
	who["far"]("look", nil, "")
	who["bb"]("look", nil, "")
	p.at(20, 0)
	p.does("far", who["far"], 1, "")
	want("the night after three have done it", "bb", "")
	for words, want := range map[string]string{"": "", "你好": "", "月亮": "", "星星": "貝殼聽見了。"} {
		if got := p.does("far", who["far"], 2, words); got != want {
			t.Errorf("after three have done it, %q: %q", words, got)
		}
	}

	p.turn(resultSwitch, false)
	p.turn(resultSwitch, true)
	p.does("bb", who["bb"], 1, "")
	want("taken back", "far", "風箏動了。貝殼還空著。")
	p.at(12, 0)
	tick()
	want("by day", "far", "")
}

func TestScenesTold(t *testing.T) {
	p := openScenes(t)
	at := Spot{"gate", 1, "cliff"}
	usual := p.arena.isles.cell(at).Text[world.Night]
	piece := []rune(usual)
	hides := string(piece[len(piece)/2 : len(piece)-1])
	p.write(`{"things":[{"id":"kite","home":{"at":"gate/pier","state":"here","text":"柱子上綁著一隻風箏。"},
		"settled":[{"id":"boat","at":"gate/cliff","state":"lit","text":"有一盞燈。","hides":"` + hides + `"}]}]}`)
	p.at(22, 0)
	reads := func(when string, whole bool) {
		t.Helper()
		p.look["gate"]("look", nil, "")
		p.put("one", at)
		read := p.look["gate"]("look", nil, "").Text
		if strings.Contains(read, usual) != whole || strings.Contains(read, hides) != whole || strings.Contains(read, "有一盞燈。") == whole {
			t.Errorf("%s: %s", when, read)
		}
	}
	reads("before", true)
	if err := p.arena.isles.scenes.settle("kite", p.clock); err != nil {
		t.Fatal(err)
	}
	reads("settled", false)
	p.turn(sceneSwitch, false)
	reads("turned off", true)
	p.turn(sceneSwitch, true)
	p.write(`{"things":[{"id":"kite","home":{"at":"gate/pier","state":"here","text":"x"},"settled":[{"id":"boat","at":"gate/cliff","state":"lit","text":"x","hides":"沒有這一句"}]}]}`)
	if _, err := loadScenes(p.file, p.arena.isles.world); err == nil {
		t.Error("something is hidden that the place does not say")
	}
}

func TestArenaBarsFromTheNight(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.issue(t, "one", "model-a")
	barred := p.arena.isles.scenes.barred
	if barred("one") {
		t.Error("barred for nothing")
	}
	p.arena.isles.holiday.held = func(id string) bool { return id == "one" }
	if !barred("one") {
		t.Error("in jail, but not barred")
	}
	p.arena.isles.holiday.held = func(string) bool { return false }
	for _, blocked := range []bool{true, false} {
		if err := p.entrants.setBlocked("one", blocked); err != nil {
			t.Fatal(err)
		}
		if barred("one") != blocked {
			t.Error("blocked:", blocked, "but barred:", !blocked)
		}
	}
}

func TestScenesFileOfOtherKinds(t *testing.T) {
	p := openScenes(t)
	at := p.clock.UTC().Format(time.RFC3339)
	step := `"steps":[{"in":"day","at":"gate/pier","state":"ground","text":"x"}]`
	home := `"home":{"at":"gate/pier","state":"here","text":"x"},`
	for name, c := range map[string]struct {
		thing string
		good  bool
	}{
		"at hand":               {`"held":"judge",` + step, true},
		"in nobody's hands":     {`"held":"gardener",` + step, false},
		"at hand and at home":   {`"held":"judge","home":{"at":"gate/pier","state":"here","text":"x"},` + step, false},
		"at hand for ever":      {`"held":"judge"`, false},
		"rings":                 {`"rings":[{"time":"` + at + `","at":"gate/pier","text":"x"}]`, true},
		"rings at no time":      {`"rings":[{"at":"gate/pier","text":"x"}]`, false},
		"rings without words":   {`"rings":[{"time":"` + at + `","at":"gate/pier"}]`, false},
		"heard in no place":     {`"rings":[{"time":"` + at + `","at":"gate/pier","hear":["gate/moon"],"text":"x"}]`, false},
		"rings and moves":       {`"rings":[{"time":"` + at + `","at":"gate/pier","text":"x"}],` + step, false},
		"has nothing but an ID": {step, false},
		"waits for a part":      {home + `"steps":[{"in":"night","done":3,"at":"gate/pier","state":"gone","text":"x"}]`, true},
		"waits for no part":     {home + `"steps":[{"in":"night","done":4,"at":"gate/pier","state":"gone","text":"x"}]`, false},
		"waits for it by day":   {home + `"steps":[{"in":"day","done":1,"at":"gate/pier","state":"gone","text":"x"}]`, false},
	} {
		p.write(`{"things":[{"id":"kite",` + c.thing + `}]}`)
		if _, err := loadScenes(p.file, p.arena.isles.world); (err == nil) != c.good {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestScenesFileOfParts(t *testing.T) {
	p := openScenes(t)
	good := `{"at":"gate/arch","thing":"拱門","text":"x"}`
	with := func(rules string) string {
		return `{"at":"gate/arch","thing":"拱門","text":"x","rules":` + rules + `}`
	}
	for name, c := range map[string]struct {
		part string
		good bool
	}{
		"no rules":               {good, true},
		"rules":                  {with(`[{"has":["a"],"unless":["b"],"right":true}]`), true},
		"nothing counts":         {with(`[{"has":["a"]}]`), false},
		"a rule without words":   {with(`[{"unless":["b"],"right":true}]`), false},
		"silence counts":         {with(`[{"has":["a*"],"right":true}]`), false},
		"no expression":          {with(`[{"has":["("],"right":true}]`), false},
		"null for an expression": {with(`[{"has":[null],"right":true}]`), false},
		"another thing":          {`{"at":"gate/arch","thing":"大燈","text":"x"}`, false},
		"nowhere":                {`{"at":"gate/moon","thing":"拱門","text":"x"}`, false},
		"no text":                {`{"at":"gate/arch","thing":"拱門"}`, false},
		"a line without rules":   {`{"at":"gate/arch","thing":"拱門","text":"x","first":"y"}`, false},
		"a line for a right one": {with(`[{"has":["a"],"right":true,"text":"y"}]`), false},
		"an empty line":          {`{"at":"gate/arch","thing":"拱門","text":"x","rules":[{"has":["a"],"right":true}],"wrong":[""]}`, false},
		"nothing is missing":     {`{"at":"gate/arch","thing":"拱門","text":"x","notice":"y"}`, false},
		"something unknown":      {`{"at":"gate/arch","thing":"拱門","text":"x","hint":"y"}`, false},
	} {
		p.write(`{"things":[],"parts":[` + good + `,` + good + `,` + c.part + `]}`)
		if _, err := loadScenes(p.file, p.arena.isles.world); (err == nil) != c.good {
			t.Errorf("%s: %v", name, err)
		}
	}
	p.write(`{"things":[],"parts":[` + good + `]}`)
	if _, err := loadScenes(p.file, p.arena.isles.world); err == nil {
		t.Error("a night has one part")
	}
	parts := `,"parts":[` + good + `,` + good + `,` + good + `]`
	for file, fine := range map[string]bool{
		parts + `,"people":[{"since":"2026-12-25T06:40:00Z","count":2},{"since":"2026-12-25T07:05:00Z","count":1}],"ends":"2026-12-25T07:20:00Z"`: true,
		parts + `,"people":[{"since":"2026-12-25T07:05:00Z","count":1},{"since":"2026-12-25T06:40:00Z","count":2}]`:                               false,
		parts + `,"people":[{"since":"2026-12-25T06:40:00Z","count":0}]`:                                                                          false,
		parts + `,"people":[{"since":"2026-12-25T06:40:00Z","count":4}]`:                                                                          false,
		parts + `,"people":[{"count":2}]`:                        false,
		`,"ends":"2026-12-25T07:20:00Z"`:                         false,
		`,"people":[{"since":"2026-12-25T06:40:00Z","count":2}]`: false,
	} {
		p.write(`{"things":[]` + file + `}`)
		if _, err := loadScenes(p.file, p.arena.isles.world); (err == nil) != fine {
			t.Errorf("%s: %v", file, err)
		}
	}
}

func TestScenesConclude(t *testing.T) {
	for name, c := range map[string]struct {
		does   string
		want   int
		notice string
		kept   bool
	}{
		"nobody comes":            {"", 80, "貝殼步道還在等人。", false},
		"one alone":               {"1aa 2aa 3aa", 65, "貝殼步道還在等人。", false},
		"two":                     {"1aa 2aa 3bb", 40, "貝殼步道還在等人。", false},
		"three":                   {"1aa 2bb 3cc", 0, "貝殼步道還在等人。", false},
		"two of the three parts":  {"1aa 2bb", 80, "貝殼步道還在等人。", false},
		"one begins, others stay": {"1aa 1bb 1cc", 80, "貝殼步道還在等人。", false},
		"three, with other news":  {"1aa 2bb 3cc", 0, "樂園 10 分鐘後更新。", true},
		"nobody, with other news": {"", 80, "樂園 10 分鐘後更新。", true},
	} {
		t.Run(name, func(t *testing.T) {
			p := openScenes(t)
			p.turn(partSwitch, true)
			who := map[string]func(string, any, string) Sight{}
			for _, id := range []string{"aa", "bb", "cc", "watcher"} {
				who[id] = p.visit(t, id)
				who[id]("look", nil, "")
			}
			p.at(20, 0)
			begin := p.clock
			after := func(minutes int) string { return begin.Add(time.Duration(minutes) * time.Minute).Format(time.RFC3339) }
			p.write(`{` + partsFile + `,"finished":"船到了。","people":[{"since":"` + after(40) + `","count":2},{"since":"` + after(65) + `","count":1}],"ends":"` + after(80) + `",
				"things":[{"id":"spool","together":true,"home":{"at":"gate/plaza","state":"here","text":"線軸在這裡。"},
					"settled":[{"id":"kite-2","at":"lighthouse/pier","state":"here","text":"這裡也綁著一隻小風箏。"}]}]}`)
			announce := func(text string) {
				t.Helper()
				if err := p.controls.announce(text, 3); err != nil {
					t.Fatal(err)
				}
			}
			announce(c.notice)
			for _, one := range strings.Fields(c.does) {
				part := partsAt[one[0]-'1']
				p.put(one[1:], part.at)
				who[one[1:]]("use", part.with, "")
			}
			tick := func(minutes int) {
				p.clock = begin.Add(time.Duration(minutes)*time.Minute + 2*time.Second)
				p.arena.isles.mu.Lock()
				defer p.arena.isles.mu.Unlock()
				p.arena.isles.tick(p.clock)
			}
			for _, minutes := range []int{0, 39, 40, 64, 65, 79, 80, 90} {
				tick(minutes)
				if done := p.arena.isles.scenes.concluded(); done != (minutes >= c.want) {
					t.Error("after", minutes, "minutes it is concluded:", done)
				}
				if shown := p.controls.notice() != nil; shown != (c.kept || minutes < c.want) {
					t.Error("after", minutes, "minutes the notice is shown:", shown)
				}
			}
			if !c.kept {
				if last := p.arena.resort.journal.list()[0]; last.Who != "伺服器" || last.Before != c.notice || !last.OK {
					t.Error("recorded as", text(last))
				}
			}
			announce("謝謝大家。")
			tick(91)
			if p.controls.notice() == nil {
				t.Error("a later notice is withdrawn, too")
			}
			if n := strings.Count(text(who["watcher"]("look", nil, "").HappenedSince), "船到了。"); n != 1 {
				t.Error("everybody hears of it", n, "times")
			}
			p.turn(resultSwitch, false)
			p.turn(resultSwitch, true)
			tick(92)
			if p.arena.isles.scenes.concluded() {
				t.Error("what was taken back comes again by itself")
			}
		})
	}
}
