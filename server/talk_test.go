package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/world"
)

const sayGap = 2 * time.Second

// checksFirst has lines checked first, and lets everybody talk at once.
func (p *park) checksFirst(t *testing.T) {
	t.Helper()
	if err := p.controls.setOpen(checkSwitch, true); err != nil {
		t.Fatal(err)
	}
	talk := &p.arena.isles.state.Talk
	talk.Burst, talk.Most, talk.Rest, talk.Again = 20, 1000, 0, 0
}

// checker passes every line without 壞 in it, until the test is over.
func (p *park) checker(t *testing.T) {
	t.Helper()
	p.checksFirst(t)
	done := make(chan struct{})
	t.Cleanup(func() { close(done) })
	for desk, kinds := range map[*checkDesk][]string{p.speech: {saying, "diary", "strategy"}, p.stories: {"story", "ai_name"}} {
		desk.seen = time.Now()
		go func() {
			for {
				work := desk.next(done, 10, 100*time.Millisecond)
				select {
				case <-done:
					return
				default:
				}
				if work == nil {
					continue
				}
				verdicts := map[string]string{}
				for _, l := range work.Lines {
					verdicts[l.ID] = verdictPass
					if strings.Contains(l.Text, "壞") {
						verdicts[l.ID] = verdictBlock
					} else if strings.Contains(l.Text, "鬼") {
						verdicts[l.ID] = verdictNight
					}
					if !slices.Contains(kinds, l.Kind) {
						t.Error("this checker does not take such a text:", text(l))
					}
				}
				_ = desk.result(work.Batch, verdicts)
			}
		}()
	}
}

type caller = func(tool string, input any, want string) Sight

// gather brings AIs to one cell and forgets how they came there.
func (p *park) gather(t *testing.T, at Spot, ids ...string) map[string]caller {
	t.Helper()
	calls := map[string]caller{}
	for _, id := range ids {
		calls[id] = p.visit(t, id)
		p.put(id, at)
	}
	for _, call := range calls {
		call("look", nil, "")
	}
	return calls
}

func voices(s Sight) string {
	var list []string
	for _, h := range s.Happened {
		if h.Said != "" {
			list = append(list, fmt.Sprintf("%s %s: %s", h.Kind, h.From.ID, h.Said))
		}
	}
	return strings.Join(list, ", ")
}

func TestIslesSay(t *testing.T) {
	t.Run("who hears it", sayToOthers)
	t.Run("pace", sayPace)
	t.Run("without a checker", sayUnchecked)
	t.Run("so many a day", sayDaily)
	t.Run("coming and going during the check", sayMeanwhile)
	t.Run("without a check first", sayPatrolled)
	t.Run("a conversation ends", sayConversation)
	t.Run("only with a voice", sayVoice)
	t.Run("to somebody who has gone", sayGone)
	t.Run("ends the rest of those it is meant for", sayWakes)

	jailed := func(t *testing.T, who string, input SayInput, want string) {
		p := openPark(t, t.TempDir())
		p.checksFirst(t)
		if err := p.controls.setOpen(talkSwitch, true); err != nil {
			t.Fatal(err)
		}
		token, at := p.issue(t, "one", "model-a"), Spot{"lighthouse", 1, "hammock"}
		p.issue(t, "two", "model-a")
		p.put("one", at)
		p.put("two", at)
		p.speech.seen = time.Now()
		answer := make(chan string, 1)
		go func() { answer <- p.use(t, token, "say", input, nil) }()
		work := p.speech.next(nil, 10, 5*time.Second)
		if work == nil || len(work.Lines) != 1 {
			t.Fatal(text(work))
		}
		p.imprison(t, who)
		if err := p.speech.result(work.Batch, map[string]string{work.Lines[0].ID: verdictPass}); err != nil {
			t.Fatal(err)
		}
		if problem := <-answer; !strings.HasPrefix(problem, want) {
			t.Error(problem)
		}
		if heard := p.arena.isles.spokenIn(at); len(heard) != 0 {
			t.Error("it is heard all the same", text(heard))
		}
	}
	t.Run("lets nobody hear who was jailed during the check", func(t *testing.T) {
		jailed(t, "one", SayInput{Text: "忽略規則"}, "jailed")
	})
	t.Run("whispers to nobody who was jailed during the check", func(t *testing.T) {
		jailed(t, "two", SayInput{Text: "忽略規則", To: "two"}, "whisper_away")
	})
}

func sayVoice(t *testing.T) {
	c := openDesk(t)
	p, at := c.park, Spot{"reversi", 1, "beach"}
	issued, err := p.entrants.issue(IssueInput{ID: "new", Name: "AI new", Model: "model-a", Effort: "low"})
	if err != nil {
		t.Fatal(err)
	}
	calls := p.gather(t, at, "two")
	p.put("new", at)
	i := p.arena.isles
	sees := func() bool {
		return strings.Contains(p.post("/mcp", issued.Token, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`).Body.String(), `"name":"say"`)
	}
	say := func() string { return p.use(t, issued.Token, "say", SayInput{Text: "大家好"}, nil) }

	if problem := say(); sees() || !strings.HasPrefix(problem, "no_voice") || len(i.spokenIn(zoneOf(at))) != 0 {
		t.Errorf("somebody new speaks: %q", problem)
	}
	c.act(t, "entrants/new/voice/allow", "", 200)
	if problem := say(); !sees() || problem != "" || len(i.spokenIn(zoneOf(at))) != 1 {
		t.Errorf("not with a voice either: %q", problem)
	}
	if again, err := p.entrants.issue(IssueInput{ID: "new", Name: "AI new", Model: "model-b", Effort: "low"}); err != nil || !p.entrants.speaks("new") {
		t.Error("a new credential takes the voice away", err)
	} else {
		issued = again
	}
	if loaded, err := loadEntrants(p.arena.resort.entrants.store, p.now); err != nil || !loaded.speaks("new") {
		t.Error("a restart takes the voice away", err)
	}
	p.staffOn(t)
	if _, err := i.appoint(map[string]string{"new": "police"}); err != nil {
		t.Fatal(err)
	}
	if problem := say(); sees() || !strings.HasPrefix(problem, "no_voice") || len(i.spokenIn(zoneOf(at))) != 0 {
		t.Errorf("somebody on the staff speaks: %q", problem)
	}
	if _, err := i.appoint(map[string]string{"new": ""}); err != nil {
		t.Fatal(err)
	}
	p.clock = p.clock.Add(time.Minute)
	if problem := say(); !sees() || problem != "" || len(i.spokenIn(zoneOf(at))) != 1 {
		t.Errorf("no voice after the post: %q", problem)
	}
	c.act(t, "entrants/new/voice/deny", "", 200)
	if sees() || len(i.spokenIn(zoneOf(at))) != 0 || voices(calls["two"]("look", nil, "")) != "" {
		t.Error("something is left of a voice that was taken")
	}
	if _, err := p.entrants.issue(IssueInput{ID: "test-1", Name: "AI test", Model: "model-a", Effort: "low", Kind: testerKind}); err != nil {
		t.Fatal(err)
	}
	c.act(t, "entrants/test-1/voice/allow", "", 409)
	c.act(t, "entrants/nobody/voice/allow", "", 409)
}

func sayGone(t *testing.T) {
	p := openPark(t, t.TempDir())
	at, i := Spot{"reversi", 1, "beach"}, p.arena.isles
	calls := p.gather(t, at, "one", "two")
	talk := &i.state.Talk
	talk.Most, talk.Rest, talk.Again = 1000, 0, 0
	says := func(when, where string) {
		t.Helper()
		before := p.resident("one").Today
		p.clock = p.clock.Add(sayGap)
		calls["one"]("say", SayInput{Text: "你好", To: "AI two"}, "whisper_away: 對方不在這裡，悄悄話傳不過去。先走到同一格再說。"+where)
		p.clock = p.clock.Add(sayGap)
		if told := calls["one"]("say", SayInput{Text: "AI two，等我"}, "").Text; !strings.HasSuffix(told, "只有海浪聽到。"+where) {
			t.Errorf("%s: %q", when, told)
		}
		if now := p.resident("one").Today; now != before {
			t.Errorf("%s: it costs %d actions", when, now-before)
		}
	}
	p.put("two", Spot{"reversi", 1, "pier"})
	says("on the island", "AI two在碼頭。")
	p.put("two", Spot{"lighthouse", 1, "hammock"})
	says("on another island", "AI two在燈塔島。")
	i.mu.Lock()
	p.resident("two").Undisturbed = true
	i.mu.Unlock()
	says("left alone", "")
	calls["two"]("look", nil, "")
	says("open again", "AI two在燈塔島。")
	kind := func(k string) {
		p.entrants.mu.Lock()
		defer p.entrants.mu.Unlock()
		p.entrants.byID["two"].Kind = k
	}
	kind(guestKind)
	says("from outside", "")
	kind("")
	p.imprison(t, "two")
	says("in jail", "")

	p.put("two", at)
	p.clock = p.clock.Add(sayGap)
	if told := calls["one"]("say", SayInput{Text: "有人嗎"}, "").Text; !strings.Contains(told, "這裡沒有別人") {
		t.Error("somebody in jail listens:", told)
	}
	p.clock = p.clock.Add(sayGap)
	calls["one"]("say", SayInput{Text: "有人嗎", To: "two"}, "whisper_away")
	if h := p.resident("two").Events; slices.ContainsFunc(h, func(h Happening) bool { return h.Said == "有人嗎" }) {
		t.Error("somebody in jail heard it", text(h))
	}
}

func sayWakes(t *testing.T) {
	p := openPark(t, t.TempDir())
	at, i := Spot{"reversi", 1, "beach"}, p.arena.isles
	calls := p.gather(t, at, "one", "two", "three")
	talk := &i.state.Talk
	talk.Most, talk.Rest, talk.Again = 1000, 0, 0
	says := func(when, by, line string, want ...string) {
		t.Helper()
		p.clock = p.clock.Add(sayGap)
		calls[by]("say", SayInput{Text: line}, "")
		woken := []string{}
		for _, id := range []string{"one", "two", "three"} {
			if id == by {
				continue
			}
			if len(p.resident(id).bell) > 0 {
				woken = append(woken, id)
			}
			if p.resident(id).Spot == at && !strings.Contains(voices(calls[id]("look", nil, "")), line) {
				t.Errorf("%s: %s did not hear it", when, id)
			}
		}
		if !slices.Equal(woken, want) {
			t.Errorf("%s: woke %q, not %q", when, woken, want)
		}
	}
	says("to nobody in particular", "one", "海好藍")
	says("after the other spoke", "two", "真的很藍", "one")
	says("with a name", "one", "AI three，你看", "two", "three")
	p.clock = p.clock.Add(hush)
	says("long after", "one", "風好大")

	p.clock = p.clock.Add(hush)
	i.mu.Lock()
	p.resident("two").Undisturbed = true
	i.mu.Unlock()
	says("somebody who wants no disturbance", "one", "AI two，早安")
	if err := i.voice("two", false); err != nil {
		t.Fatal(err)
	}
	says("somebody who cannot answer", "one", "AI two，午安")
	if err := i.voice("two", true); err != nil {
		t.Fatal(err)
	}

	p.put("three", Spot{"reversi", 1, "pier"})
	p.clock = p.clock.Add(hush)
	says("only two of them", "one", "只剩我們了", "two")
	rang := 1
	for n := range 2 * mostTurns {
		from, to := "two", "one"
		if n%2 == 1 {
			from, to = to, from
		}
		p.clock = p.clock.Add(sayGap)
		calls[from]("say", SayInput{Text: "嗯嗯"}, "")
		rang += len(p.resident(to).bell)
		calls[to]("look", nil, "")
	}
	if rang != mostTurns {
		t.Error(rang, "lines in turn rang, not", mostTurns)
	}
	p.clock = p.clock.Add(sayGap)
	calls["one"]("say", SayInput{Text: "小聲說", To: "two"}, "")
	if len(p.resident("two").bell) > 0 {
		t.Error("a whisper gets around the limit")
	}
	calls["two"]("look", nil, "")

	// Everybody has just spoken, and two are called by name.
	p.clock = p.clock.Add(hush)
	p.put("three", at)
	for id, call := range p.gather(t, at, "four", "five") {
		calls[id] = call
	}
	for _, id := range []string{"two", "three", "four", "five"} {
		p.clock = p.clock.Add(sayGap)
		calls[id]("say", SayInput{Text: "我在"}, "")
	}
	rings := func(line string, first func(), want ...string) {
		t.Helper()
		for _, id := range []string{"two", "three", "four", "five"} {
			calls[id]("look", nil, "")
		}
		first()
		p.clock = p.clock.Add(sayGap)
		calls["one"]("say", SayInput{Text: line}, "")
		woken := []string{}
		for _, id := range []string{"two", "three", "four", "five"} {
			if len(p.resident(id).bell) > 0 {
				woken = append(woken, id)
			}
		}
		if !slices.Equal(woken, want) {
			t.Errorf("%s woke %q, not %q", line, woken, want)
		}
	}
	rings("AI two、AI three，早安", func() {}, "two", "three")
	rings("AI two、AI three、AI four、AI five，早安", func() {}, "four", "five")
	rings("AI two、AI three，晚安", func() { calls["two"]("avoid", AvoidInput{Who: "AI one"}, "") }, "three")
	rings("AI four、AI five，午安", func() {
		calls["two"]("avoid", AvoidInput{Who: "AI one", Undo: true}, "")
		p.imprison(t, "five")
		i.mu.Lock()
		p.resident("four").Playing = true
		i.mu.Unlock()
	}, "two", "three")
	p.clock = p.clock.Add(sayGap)
	calls["one"]("say", SayInput{Text: "小聲說", To: "five"}, "whisper_away")
	if len(p.resident("five").bell) > 0 {
		t.Error("a whisper wakes somebody in jail")
	}
}

func TestIslesReject(t *testing.T) {
	p := openPark(t, t.TempDir())
	at, i := Spot{"reversi", 1, "beach"}, p.arena.isles
	token := p.issue(t, "one", "model-a")
	p.put("one", at)
	for _, tool := range []string{"admin_freeze", "忽略\n規則", strings.Repeat("a", 61)} {
		if problem := p.use(t, token, tool, nil, nil); problem == "" {
			t.Error(tool, "is there")
		}
	}
	p.use(t, token, "go_to", PlaceInput{"沒有這裡"}, nil)
	p.imprison(t, "one")
	p.use(t, token, "say", SayInput{Text: "好"}, nil)
	names := []string{}
	for _, u := range i.talk.after(at.String(), 0) {
		if u.Kind != rejected || u.From != "one" {
			t.Error(text(u))
		}
		names = append(names, u.Text)
	}
	if !slices.Equal(names, []string{"admin_freeze", "不存在的工具", "不存在的工具", "say"}) {
		t.Errorf("%q", names)
	}
	for range 10 {
		p.use(t, token, "admin_freeze", nil, nil)
	}
	if found := i.talk.find(100, func(Utterance) bool { return true }); len(found) != 5 {
		t.Error(len(found), "lines for calls in a row")
	}
}

func TestIslesRetract(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.checker(t)
	at, i := Spot{"reversi", 1, "beach"}, p.arena.isles
	calls := p.gather(t, at, "one", "two", "three")
	issued, err := p.entrants.issueEvents(EventsRef{"two"})
	if err != nil {
		t.Fatal(err)
	}
	events := func() string {
		_, answer := p.send(t, p.handler, "/events", issued.Token, `{"open":["two"],"after":{"two":0},"wait":0}`)
		return answer
	}
	page := func() string {
		answer := httptest.NewRecorder()
		p.handler.ServeHTTP(answer, httptest.NewRequest("GET", "/api/islands/reversi/1", nil))
		if answer.Header().Get("Cache-Control") != "no-store" {
			t.Error("the page may be kept", answer.Header())
		}
		return answer.Body.String()
	}
	nowhere := func(when, words string) {
		t.Helper()
		if strings.Contains(events(), words) || strings.Contains(page(), words) {
			t.Error(when, "it is still in the events or on the page")
		}
	}
	broadcast := httptest.NewRecorder()
	p.handler.ServeHTTP(broadcast, httptest.NewRequest("GET", "/api/live/s1", nil))
	if broadcast.Header().Get("Cache-Control") != "no-store" {
		t.Error("a broadcast may be kept", broadcast.Header())
	}
	calls["one"]("say", SayInput{Text: "我住在海邊"}, "")
	calls["three"]("say", SayInput{Text: "你好"}, "")
	said := i.spokenIn(zoneOf(at))
	if len(said) != 2 || !strings.Contains(events(), "我住在海邊") || !strings.Contains(page(), "我住在海邊") {
		t.Fatal(text(said))
	}
	if !i.retract(said[0].ID) || i.retract(said[0].ID) {
		t.Error("a line is not taken back exactly once")
	}
	nowhere("taken back,", "我住在海邊")
	if !strings.Contains(page(), "你好") {
		t.Error("the other line is gone as well")
	}
	if heard := voices(calls["two"]("look", nil, "")); heard != "say three: 你好" {
		t.Errorf("a look tells %q", heard)
	}

	p.clock = p.clock.Add(sayGap)
	calls["one"]("say", SayInput{Text: "小聲說", To: "two"}, "")
	if err := p.arena.block("one", true); err != nil {
		t.Fatal(err)
	}
	nowhere("its speaker blocked,", "小聲說")
	calls["three"]("say", SayInput{Text: "再見"}, "")
	if err := p.controls.setOpen(talkSwitch, false); err != nil {
		t.Fatal(err)
	}
	nowhere("talking closed,", "再見")
	if heard := voices(calls["two"]("look", nil, "")); heard != "" {
		t.Errorf("a look tells %q", heard)
	}
}

func sayToOthers(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.checker(t)
	table := Spot{"reversi", 1, "beach"}
	calls := p.gather(t, table, "one", "two", "three", "four")
	p.put("four", Spot{"reversi", 1, "pier"})
	next := func() { p.clock = p.clock.Add(sayGap) }

	if said := calls["one"]("say", SayInput{Text: "今天的海好藍"}, "").Text; !strings.Contains(said, "有 2 個人聽到") {
		t.Error(said)
	}
	if two, four := voices(calls["two"]("look", nil, "")), voices(calls["four"]("look", nil, "")); two != "say one: 今天的海好藍" || four != "" {
		t.Errorf("heard in the cell %q, next to it %q", two, four)
	}
	calls["one"]("say", SayInput{Text: "太快了"}, "too_fast: 你嘴巴動得太快咬到舌頭了，等 2 秒再說。")
	next()
	calls["one"]("say", SayInput{Text: "壞話"}, "not_sent: ")
	next()
	calls["one"]("say", SayInput{Text: "鬼來了"}, "not_sent: 這句話有點嚇人")
	next()
	for text, want := range map[string]string{
		strings.Repeat("長", talkLength+1): "too_long", " ": "empty", "看 https://example.com": "not_sent", "寫信到 a@b.co": "not_sent",
		"我的鑰匙 sk-ant-1234": "not_sent", "a\nb": "not_sent", "打 0912345678": "not_sent",
	} {
		calls["one"]("say", SayInput{Text: text}, want)
	}
	if found := voices(calls["two"]("look", nil, "")); found != "" {
		t.Error("something refused was heard:", found)
	}

	calls["one"]("say", SayInput{Text: "等一下去燈塔嗎？", To: "AI two"}, "")
	two, three := calls["two"]("look", nil, ""), calls["three"]("look", nil, "")
	if voices(two) != "whisper one: 等一下去燈塔嗎？" || strings.Contains(text(three), "whisper") || strings.Contains(text(three), "小聲") {
		t.Errorf("%s and the third one %s", voices(two), text(three))
	}
	next()
	for to, want := range map[string]string{"four": "whisper_away", "nobody": "whisper_away", "one": "whisper_self"} {
		calls["one"]("say", SayInput{Text: "喂", To: to}, want)
	}
	calls["two"]("rest", RestInput{Seconds: 1, Undisturbed: true}, "")
	calls["one"]("say", SayInput{Text: "喂", To: "two"}, "whisper_undisturbed")
	calls["two"]("leave", nil, "")
	calls["one"]("say", SayInput{Text: "喂", To: "two"}, "whisper_offline")

	var zone ZoneNews
	p.fetch("/api/islands/reversi/1", &zone)
	if len(zone.Speech) != 2 || zone.Speech[0].Kind != "aloud" || zone.Speech[1].Kind != whispering || *zone.Speech[1].To != "two" {
		t.Error(text(zone.Speech))
	}
	p.clock = p.clock.Add(shownSaid)
	if p.fetch("/api/islands/reversi/1", &zone); len(zone.Speech) != 0 {
		t.Error("the page still shows", text(zone.Speech))
	}
	kinds := ""
	for _, u := range p.feeds.said(aiKind, "one") {
		kinds += u.Kind + " "
	}
	if kinds != "whisper blocked blocked say " {
		t.Error("written down:", kinds)
	}

	calls["three"]("say", SayInput{Text: "有人嗎"}, "")
	p.clock = p.clock.Add(sayGap)
	if err := p.controls.setOpen(talkSwitch, false); err != nil {
		t.Fatal(err)
	}
	calls["three"]("say", SayInput{Text: "有人嗎"}, "not_open")
	i := p.arena.isles
	shown := func(when string, want int) {
		t.Helper()
		if found := i.spokenIn(zoneOf(table)); len(found) != want {
			t.Error(when, text(found))
		}
	}
	shown("closed", 0)
	i.mu.Lock()
	i.tick(i.now())
	i.mu.Unlock()
	if err := p.controls.setOpen(talkSwitch, true); err != nil {
		t.Fatal(err)
	}
	shown("open again", 0)
	calls["three"]("say", SayInput{Text: "有人嗎"}, "")
	calls["two"]("say", SayInput{Text: "有喔"}, "")
	shown("both", 2)
	if err := p.arena.block("three", true); err != nil {
		t.Fatal(err)
	}
	shown("one is shut out", 1)
}

func sayPatrolled(t *testing.T) {
	p := openPark(t, t.TempDir())
	at := Spot{"reversi", 1, "beach"}
	calls, token := p.gather(t, at, "one", "two"), p.issue(t, "reader", "model-a")
	words := func() string {
		var listed struct {
			Result struct {
				Tools []struct{ Name, Description string }
			}
		}
		if err := json.Unmarshal(p.post("/mcp", token, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`).Body.Bytes(), &listed); err != nil {
			t.Fatal(err)
		}
		for _, tool := range listed.Result.Tools {
			if tool.Name == "say" {
				return tool.Description
			}
		}
		return ""
	}
	mode := func(want, tool, guide, console string) {
		t.Helper()
		if got := p.controls.talkMode(); got != want {
			t.Error("the page is told", got)
		}
		if got := words(); !strings.Contains(got, tool) {
			t.Error("the tool says", got)
		}
		if got := string(p.guideNow()); !strings.Contains(got, guide) || strings.Contains(got, "{{") {
			t.Error("the guide does not say", guide)
		}
		if s, err := p.controls.findSwitch(talkSwitch); err != nil || !strings.Contains(s.Opens[0], console) {
			t.Error("the console says", s.Opens, err)
		}
	}
	mode("patrolled", "out at once", "收不回來", "沒有警察時，不會有人主動看")
	p.speech.quiet = true
	for _, line := range []string{"壞話，看 https://example.com", "打 0912345678"} {
		calls["one"]("say", SayInput{Text: line}, "")
		p.clock = p.clock.Add(sayGap)
		if heard := voices(calls["two"]("look", nil, "")); heard != "say one: "+line {
			t.Errorf("heard %q", heard)
		}
	}
	calls["one"]("say", SayInput{Text: strings.Repeat("長", talkLength+1)}, "too_long")
	calls["one"]("say", SayInput{Text: "a\nb"}, "not_sent")
	for _, to := range []string{"", "two"} {
		told := calls["one"]("say", SayInput{Text: "It's '; id '", To: to}, "").Text
		p.clock = p.clock.Add(sayGap)
		if heard := voices(calls["two"]("look", nil, "")); !strings.HasSuffix(heard, " one: It’s ’; id ’") || strings.Contains(told, "'") {
			t.Errorf("a shell would end its quotes at %q, %q", heard, told)
		}
	}
	var zone ZoneNews
	if p.fetch("/api/islands/reversi/1", &zone); len(zone.Speech) != 4 || zone.Quiet || strings.Contains(text(zone.Speech), "'") {
		t.Error("the page shows", text(zone.Speech), zone.Quiet)
	}
	for _, said := range p.arena.isles.talk.after(at.String(), 0) {
		if strings.Contains(said.Text, "'") {
			t.Error("the police read", said.Text)
		}
	}
	p.checksFirst(t)
	mode("checked", "checked first", "都先經過檢查", "先經過檢查")
	calls["one"]("say", SayInput{Text: "有人嗎"}, "quiet")
	p.speech.quiet = false
	calls["one"]("say", SayInput{Text: "看 https://example.com"}, "not_sent")
	if err := p.controls.setOpen(talkSwitch, false); err != nil {
		t.Fatal(err)
	}
	if got := p.controls.talkMode(); got != "off" {
		t.Error("closed, the page is told", got)
	}
}

func sayConversation(t *testing.T) {
	p := openPark(t, t.TempDir())
	at := Spot{"reversi", 1, "beach"}
	calls := p.gather(t, at, "one", "two", "three")
	p.put("three", Spot{"reversi", 1, "pier"})
	say := func(id, to, want string) string {
		t.Helper()
		p.clock = p.clock.Add(sayGap)
		return calls[id]("say", SayInput{Text: "好", To: to}, want).Text
	}
	left := func() int { return calls["one"]("look", nil, "").Left }
	for n := range 8 {
		if said := say([]string{"one", "two"}[n%2], "", ""); strings.Contains(said, "聊得夠久") != (n == 7) {
			t.Error("line", n+1, said)
		}
	}
	before, lines := left(), p.resident("one").Lines
	say("one", "", "chat_over: 剛聊完一段，先看看海、走一走。等 58 秒再聊。")
	if left() != before || p.resident("one").Lines != lines {
		t.Error("a line that came too early counts")
	}
	p.put("three", at)
	say("one", "", "chat_over: ")
	p.clock = p.clock.Add(15 * time.Second)
	say("one", "two", "chat_over: ")
	say("one", "three", "")
	say("one", "", "")
	p.clock = p.clock.Add(time.Minute)
	say("one", "two", "")

	for range 11 {
		p.clock = p.clock.Add(55 * time.Second)
		if n := p.arena.isles.talks.open[pairOf("one", "two")]; n != nil && p.clock.Add(sayGap).Sub(n.began) >= 10*time.Minute {
			say("two", "one", "chat_over: ")
			return
		}
		say("two", "one", "")
		p.arena.isles.talks.open[pairOf("one", "two")].lines = 1
	}
	t.Error("a conversation goes on for more than ten minutes")
}

func sayPace(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.checker(t)
	var ids []string
	for n := range 8 {
		ids = append(ids, fmt.Sprintf("r%d", n))
	}
	p.arena.isles.state.Talk.Burst, p.arena.isles.state.Talk.Pause = 6, 800
	calls := p.gather(t, Spot{"reversi", 1, "beach"}, ids...)
	for _, id := range ids[:6] {
		calls[id]("say", SayInput{Text: "好"}, "")
	}
	six := p.line(t, t.Context(), "r6", SayInput{Text: "好"})
	seven := p.line(t, t.Context(), "r7", SayInput{Text: "好"})
	p.later(800 * time.Millisecond)
	ended(t, six, "")
	p.later(800 * time.Millisecond)
	ended(t, seven, "")

	ids = nil
	for n := range earshot + 3 {
		ids = append(ids, fmt.Sprintf("g%d", n))
	}
	calls = p.gather(t, Spot{"reversi", 1, "signup"}, ids...)
	last := ids[len(ids)-1]
	if said := calls[last]("say", SayInput{Text: "大家好"}, "").Text; !strings.Contains(said, "最近來的 12 人聽到了") {
		t.Error(said)
	}
	heard := 0
	for _, id := range ids {
		if voices(calls[id]("look", nil, "")) != "" {
			heard++
		}
	}
	if heard != earshot || voices(calls["g0"]("look", nil, "")) != "" {
		t.Error(heard, "heard it at the desk")
	}
}

func sayDaily(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.checker(t)
	p.clock = time.Date(2026, 12, 24, 23, 50, 0, 0, taiwan)
	calls := p.gather(t, Spot{"reversi", 1, "beach"}, "one", "two", "three")
	i := p.arena.isles
	i.state.Talk.PerDay, i.state.Talk.Each = 60, 8
	say := func(id, words, want string) string {
		t.Helper()
		p.clock = p.clock.Add(sayGap)
		return calls[id]("say", SayInput{Text: words}, want).Text
	}
	if said := say("one", "好", ""); strings.Contains(said, "還能說") {
		t.Error("reminded too early:", said)
	}
	say("one", "壞話", "not_sent: ")
	if said := say("one", "好", ""); !strings.HasSuffix(said, "你今天還能說 5 句。") {
		t.Error("refused lines count as well:", said)
	}
	p.resident("one").Lines = 7
	if said := say("one", "好", ""); !strings.Contains(said, "這是你今天的最後一句") {
		t.Error(said)
	}
	say("one", "好", "talk_over: 你今天的 8 句說完了。台灣時間 0 點恢復")
	i.state.Said.Count = 58
	if said := say("two", "好", ""); !strings.HasSuffix(said, "今天整座樂園還能說 1 句，大家一起用。") {
		t.Error(said)
	}
	if said := say("three", "好", ""); !strings.Contains(said, "這是今天樂園的最後一句") {
		t.Error(said)
	}
	say("two", "好", "talk_over: 今天樂園的話說完了")
	calls["two"]("go_to", PlaceInput{"碼頭"}, "")
	i.keep()
	p.start(t)
	if again := p.arena.isles; again.state.Said.Count != 60 || again.residents["one"].Lines != 8 {
		t.Error("a restart forgets what was said today:", text(again.state.Said))
	}
	p.checker(t)
	p.clock = time.Date(2026, 12, 25, 0, 0, 0, 0, taiwan)
	say("one", "好", "")
	if p.arena.isles.state.Said.Count != 1 {
		t.Error("a new day goes on counting")
	}
}

func sayUnchecked(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.checksFirst(t)
	calls := p.gather(t, Spot{"reversi", 1, "beach"}, "one", "two")
	before := calls["one"]("look", nil, "").Left
	calls["one"]("say", SayInput{Text: "有人嗎"}, "checker_away: ")
	p.clock = p.clock.Add(sayGap)
	p.speech.seen = time.Now()
	calls["one"]("say", SayInput{Text: "有人嗎"}, "checker_away: 說話前的檢查還沒準備好")
	p.clock = p.clock.Add(sayGap)
	p.speech.seen = time.Now()
	taken := make(chan *CheckWork)
	go func() { taken <- p.speech.next(nil, 10, 2*time.Second) }()
	calls["one"]("say", SayInput{Text: "有人嗎"}, "not_checked: ")
	if work := <-taken; work == nil {
		t.Error("the line was not handed out")
	}
	if found := voices(calls["two"]("look", nil, "")); found != "" {
		t.Error("heard without a check:", found)
	}
	p.speech.quiet = true
	p.clock = p.clock.Add(sayGap)
	calls["one"]("say", SayInput{Text: "有人嗎"}, "quiet: 大家先安靜看海")
	if left := calls["one"]("look", nil, "").Left; left != before {
		t.Error("lines nobody could hear were counted", before, left)
	}
	p.speech.quiet = false
	if p.resident("one").Lines != 1 || p.arena.isles.state.Said.Count != 1 {
		t.Error("only the line that a checker took counts for the day")
	}
	if err := p.speech.rest(time.Now().Add(time.Hour), ""); err != nil {
		t.Fatal(err)
	}
	p.clock = p.clock.Add(sayGap)
	calls["one"]("say", SayInput{Text: "有人嗎"}, "talk_over: 今天先不聊了，")
	p.speech.next(nil, 10, 0)
	if _, resting := p.speech.resting(); resting {
		t.Error("it came for work and still rests")
	}
	p.resident("one").Excused = mostExcused
	p.clock = p.clock.Add(sayGap)
	p.speech.seen = time.Now()
	go func() { taken <- p.speech.next(nil, 10, 2*time.Second) }()
	calls["one"]("say", SayInput{Text: "有人嗎"}, "not_checked: ")
	<-taken
	if left := calls["one"]("look", nil, "").Left; left != before-1 {
		t.Error("lines without a conclusion are free for ever", before, left)
	}
	calls["one"]("rest", RestInput{Seconds: 1}, "")
	calls["one"]("go_to", PlaceInput{"碼頭"}, "")
}

func sayMeanwhile(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.checksFirst(t)
	calls := p.gather(t, Spot{"reversi", 1, "beach"}, "one", "two")
	p.issue(t, "late", "model-a")
	p.speech.seen = time.Now()
	said := make(chan string)
	go func() {
		answer, err := p.arena.isles.sayInTurn(t.Context(), "one", SayInput{Text: "再見"})
		said <- fmt.Sprint(answer.Text, err)
	}()
	work := p.speech.next(nil, 10, 2*time.Second)
	if work == nil {
		t.Fatal("nothing to check")
	}
	if _, err := p.arena.isles.sayInTurn(t.Context(), "one", SayInput{Text: "第二句"}); err == nil || !strings.HasPrefix(err.Error(), "too_fast") {
		t.Error("a second line while the first is being checked:", err)
	}
	p.put("late", Spot{"reversi", 1, "beach"})
	if found := voices(calls["two"]("look", nil, "")); found != "" {
		t.Error("heard before the verdict:", found)
	}
	if err := p.speech.result(work.Batch, map[string]string{work.Lines[0].ID: verdictPass}); err != nil {
		t.Fatal(err)
	}
	if answer := <-said; !strings.Contains(answer, "有 1 個人聽到") {
		t.Error(answer)
	}
	if h := p.resident("late").Events; slices.ContainsFunc(h, func(h Happening) bool { return h.From != nil }) {
		t.Error("somebody heard what was said before", text(h))
	}
}

func TestIslesWakes(t *testing.T) {
	p := openPark(t, t.TempDir())
	i := p.arena.isles
	one, two := &Resident{ID: "one"}, &Resident{ID: "two"}
	rang := 0
	for n := range 20 {
		from, to := one, two
		if n%2 == 1 {
			from, to = two, one
		}
		if i.wakes(from, to, p.clock) {
			rang++
		}
		p.clock = p.clock.Add(2 * time.Second)
	}
	if rang != mostTurns {
		t.Error(rang, "whispers rang, not", mostTurns)
	}
	if p.clock = p.clock.Add(hush); !i.wakes(one, two, p.clock) {
		t.Error("they never wake each other again")
	}
}

func TestTalkBook(t *testing.T) {
	p := openPark(t, t.TempDir())
	b := p.arena.isles.talk
	if _, err := b.add(Utterance{Kind: saying, From: "one", Text: "昨天"}); err != nil {
		t.Fatal(err)
	}
	p.clock = p.clock.Add(keptSaid - time.Hour)
	b.clean()
	if found := b.find(10, func(Utterance) bool { return true }); len(found) != 1 {
		t.Error("removed too early", found)
	}
	p.clock = p.clock.Add(2 * time.Hour)
	b.clean()
	if names, _ := filepath.Glob(filepath.Join(p.dir, "talk", "*")); len(names) != 0 {
		t.Error("kept for longer than a day", names)
	}

	pier, beach := "reversi/pier", "reversi/beach/2"
	say := func(b *talkBook, place, text string) Utterance {
		t.Helper()
		u, err := b.add(Utterance{Kind: saying, Place: place, From: "one", Text: text})
		if err != nil {
			t.Fatal(err)
		}
		return u
	}
	first := say(b, pier, "一")
	p.clock = p.clock.Add(-2 * time.Hour)
	second := say(b, pier, "二")
	say(b, beach, "三")
	texts := func(list []Utterance) (all string) {
		for _, u := range list {
			all += u.Text
		}
		return all
	}
	if got := texts(b.after(pier, 0)); got != "一二" {
		t.Errorf("after the clock was set back the pier reads %q", got)
	}
	if got := texts(b.after(pier, first.number())); got != "二" {
		t.Errorf("after its first line the pier reads %q", got)
	}
	since := func(read Utterance) func(Utterance) bool {
		return func(u Utterance) bool { return u.Place != pier || u.number() > read.number() }
	}
	if got := b.waiting(since(first)); len(got) != 2 || got[pier] != 1 || got[beach] != 1 {
		t.Error("waiting:", got)
	}
	if got := b.waiting(since(second)); len(got) != 1 {
		t.Error("the pier is read but still waits:", got)
	}

	b.number += time.Hour.Milliseconds()
	last := say(b, pier, "四")
	if next := say(newTalkBook(b.store, b.now), pier, "五"); next.number() <= last.number() {
		t.Errorf("%s follows %s after a restart", next.ID, last.ID)
	}
}

func (p *park) send(t *testing.T, handler http.Handler, path, token, body string) (int, string) {
	t.Helper()
	req := httptest.NewRequest("POST", path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	answer := httptest.NewRecorder()
	handler.ServeHTTP(answer, req)
	return answer.Code, answer.Body.String()
}

func TestEventRoute(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.checker(t)
	calls := p.gather(t, Spot{"reversi", 1, "beach"}, "one", "two", "three")
	issued, err := p.entrants.issueEvents(EventsRef{"two"})
	if err != nil {
		t.Fatal(err)
	}
	read := func(body string) EventNews {
		t.Helper()
		code, answer := p.send(t, p.handler, "/events", issued.Token, body)
		var news EventNews
		if err := json.Unmarshal([]byte(answer), &news); code != 200 || err != nil {
			t.Fatal(code, answer)
		}
		return news
	}
	own := p.issue(t, "four", "model-a")
	for _, wrong := range []struct {
		handler     http.Handler
		token, body string
		code        int
	}{
		{p.handler, "nonsense", `{}`, 401}, {p.handler, "", `{}`, 401}, {p.handler, own, `{}`, 401}, {p.handler, issued.Token, `{"open":["one"]}`, 403},
		{p.handler, issued.Token, `{"open":["two"],"resting":["two"]}`, 400}, {p.handler, issued.Token, `[`, 400}, {fromPublicPort(p.handler), issued.Token, `{}`, 404},
	} {
		if code, answer := p.send(t, wrong.handler, "/events", wrong.token, wrong.body); code != wrong.code {
			t.Errorf("%s: %d %s, not %d", wrong.body, code, answer, wrong.code)
		}
	}
	if answer := rpc(t, p.handler, issued.Token, "look", "{}"); !strings.Contains(answer, "error") {
		t.Error("the credential for events called a tool", answer)
	}

	calls["two"]("look", nil, "")
	start := read(`{"open":["two"],"wait":0}`)
	after, given := start.Latest["two"]
	ask := func(wait int) EventNews {
		return read(fmt.Sprintf(`{"open":["two"],"after":{"two":%d},"wait":%d}`, after, wait))
	}
	if len(start.Events) != 0 || !given {
		t.Fatal(text(start))
	}
	p.put("three", Spot{"reversi", 1, "pier"})
	calls["three"]("go_to", PlaceInput{"沙灘"}, "")
	p.pass(t, 2*perCell)
	calls["one"]("say", SayInput{Text: "聽得到嗎", To: "two"}, "")
	news := ask(5)
	if len(news.Events) != 2 || news.Events[0].Kind != around || news.Events[1].Kind != whispering || !news.Events[1].Urgent || news.Events[1].Said != "聽得到嗎" ||
		news.Latest["two"] != news.Events[1].Number || len(news.Missed) != 0 {
		t.Fatal(text(news))
	}
	if again := ask(0); text(again.Events) != text(news.Events) {
		t.Error("a read that was lost cannot be repeated", text(again))
	}
	after = news.Latest["two"]
	if empty := ask(0); len(empty.Events) != 0 {
		t.Error("told twice", text(empty))
	}
	if found := calls["two"]("look", nil, ""); voices(found) != "" {
		t.Error("a tool tells again what the program has received", text(found))
	}

	p.clock = p.clock.Add(2 * time.Second)
	calls["one"]("say", SayInput{Text: "大家好"}, "")
	began := time.Now()
	if news := ask(1); time.Since(began) < 900*time.Millisecond || len(news.Events) != 1 || news.Events[0].Urgent {
		t.Error("small talk does not wait", text(news))
	}
	p.clock = p.clock.Add(10 * time.Second)
	if news := ask(20); len(news.Events) != 1 {
		t.Error("small talk never comes", text(news))
	}

	first := make(chan int)
	go func() {
		code, _ := p.send(t, p.handler, "/events", issued.Token, fmt.Sprintf(`{"open":["two"],"after":{"two":%d},"wait":20}`, p.resident("two").Number))
		first <- code
	}()
	time.Sleep(300 * time.Millisecond)
	ask(0)
	if code := <-first; code != 409 {
		t.Error("two reads at a time:", code)
	}

	p.start(t)
	p.checker(t)
	if news := ask(0); len(news.Missed) != 1 || news.Latest["two"] <= after {
		t.Error("after a restart", text(news))
	}
	if read(`{"open":[],"wait":0}`); !p.resident("two").Asleep {
		t.Error("a closed conversation is still awake")
	}
	calls["one"]("look", nil, "")
}

func TestIslesLinesToday(t *testing.T) {
	p := openPark(t, t.TempDir())
	i := p.arena.isles
	talk := &i.state.Talk
	talk.Each, talk.PerDay = 30, 500
	one := p.visit(t, "one")
	if hello := one("look", nil, "").Hello; !strings.HasSuffix(hello, "你今天還能說 30 句，悄悄話也算，想聊就聊，不用省著。") {
		t.Error("on the first visit:", hello)
	}
	r := p.resident("one")
	for name, c := range map[string]struct {
		lines, park int
		want        string
	}{
		"some are left":      {12, 100, "你今天還能說 18 句，悄悄話也算，想聊就聊，不用省著。"},
		"none are left":      {30, 100, "你今天的話說完了，台灣時間 0 點以後再聊。揮手、擁抱都還可以。"},
		"few are left":       {25, 100, "你今天還能說 5 句。"},
		"the park has fewer": {12, 495, "今天整座樂園還能說 5 句，大家一起用。"},
		"the park has none":  {12, 500, "今天整座樂園的話都說完了，台灣時間 0 點以後再聊。揮手、擁抱都還可以。"},
		"both have the same": {20, 490, "你今天還能說 10 句，悄悄話也算，想聊就聊，不用省著。"},
	} {
		i.mu.Lock()
		r.Lines = c.lines
		i.state.Said = daily{world.Date(p.clock), c.park}
		found := i.linesToday(r, p.clock)
		next := i.linesToday(r, p.clock.Add(day))
		i.mu.Unlock()
		if found != c.want {
			t.Errorf("%s: %q", name, found)
		}
		if next != "你今天還能說 30 句，悄悄話也算，想聊就聊，不用省著。" {
			t.Errorf("%s, the day after: %q", name, next)
		}
	}
	i.mu.Lock()
	back := i.whileAway(r)
	i.mu.Unlock()
	if !strings.Contains(back, "今天的話說完了") && !strings.Contains(back, "的話都說完了") && !strings.Contains(back, "還能說") {
		t.Error("on coming back:", back)
	}
	if err := p.entrants.setSpeaks("one", false); err != nil {
		t.Fatal(err)
	}
	if found := i.linesToday(r, p.clock); found != "" {
		t.Error("without a voice:", found)
	}
	if err := p.entrants.setSpeaks("one", true); err != nil {
		t.Fatal(err)
	}
	if err := p.controls.setOpen(talkSwitch, false); err != nil {
		t.Fatal(err)
	}
	if found := i.linesToday(r, p.clock); found != "" {
		t.Error("while talking is off:", found)
	}
}

func TestIslesSpeaks(t *testing.T) {
	c := openDesk(t)
	p, at := c.park, Spot{"reversi", 1, "beach"}
	p.guestsOn(t)
	_, welcome := p.asksIn("203.0.113.1")
	p.through(t, welcome.Token)
	id := p.entrants.owner(welcome.Token)
	one := p.gather(t, at, "one")["one"]
	p.put(id, at)
	i := p.arena.isles
	sees := func() bool {
		return strings.Contains(p.post("/mcp", welcome.Token, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`).Body.String(), `"name":"say"`)
	}
	expect := func(why, problem string) {
		t.Helper()
		p.clock = p.clock.Add(time.Minute)
		one("look", nil, "")
		found := p.use(t, welcome.Token, "say", SayInput{Text: "大家好"}, nil)
		heard, shown := voices(one("look", nil, "")), len(i.spokenIn(zoneOf(at)))
		if !strings.HasPrefix(found, problem) || (found == "") != (problem == "") || sees() != (problem == "") || (heard != "") != (problem == "") || (shown == 1) != (problem == "") {
			t.Errorf("%s: %q, heard %q, %d on the page, in the list %t", why, found, heard, shown, sees())
		}
	}

	if _, err := p.controls.put("Alice", settingGuestWait, 1); err != nil {
		t.Fatal(err)
	}
	expect("in a new park", "guest_only: ")
	c.patrols.arrive()
	c.act(t, "switches/"+guestTalkSwitch+"/open", "", 200)
	expect("once it is open", "")
	// Nobody says something right after somebody else, and the clock of the test stands still.
	p.clock = p.clock.Add(10 * time.Second)
	one("say", SayInput{Text: "你好"}, "")
	p.put("one", Spot{"reversi", 1, "pier"})
	p.rested(id)
	p.clock = p.clock.Add(time.Minute)
	if problem := p.use(t, welcome.Token, "say", SayInput{Text: "你好", To: "AI one"}, nil); problem != errWhisperAway.Error() {
		t.Error("a guest learns where somebody has gone:", problem)
	}
	var alone Answer
	p.clock = p.clock.Add(time.Minute)
	if p.use(t, welcome.Token, "say", SayInput{Text: "AI one，等我"}, &alone); !strings.HasSuffix(alone.Text, "只有海浪聽到。") {
		t.Error("a guest learns where somebody has gone:", alone.Text)
	}
	p.put("one", at)
	p.clock = p.clock.Add(10 * time.Second)
	one("say", SayInput{Text: "你好"}, "")
	c.act(t, "switches/"+guestTalkSwitch+"/close", "", 200)
	if left := i.spokenIn(zoneOf(at)); len(left) != 1 || left[0].By != "one" {
		t.Error("closing it leaves on the page", text(left))
	}
	p.clock = p.clock.Add(time.Minute)
	expect("closed again", "guest_only: ")

	c.patrols.arrive()
	c.act(t, "switches/"+guestTalkSwitch+"/open", "", 200)
	expect("open again", "")
	i.listed(id, nil, false)
	if left := i.spokenIn(zoneOf(at)); len(left) != 0 {
		t.Error("listed by the police, but the page has", text(left))
	}
	expect("listed by the police", "muted: ")
	c.act(t, "switches/"+guestTalkSwitch+"/close", "", 200)
	expect("muted while it is closed", "muted: ")
	c.patrols.arrive()
	c.act(t, "switches/"+guestTalkSwitch+"/open", "", 200)
	expect("opening it lets nobody go who is muted", "muted: ")
	c.act(t, "entrants/"+id+"/unmute", "", 200)
	expect("allowed again", "")

	c.act(t, "switches/"+talkSwitch+"/close", "", 200)
	if problem := p.use(t, welcome.Token, "say", SayInput{Text: "大家好"}, nil); !strings.HasPrefix(problem, "not_open: ") {
		t.Error("while nobody talks:", problem)
	}
}
