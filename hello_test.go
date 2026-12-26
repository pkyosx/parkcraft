package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"ai-resort/internal/world"
)

func openHellos(t *testing.T) *park {
	t.Helper()
	p := openPark(t, t.TempDir())
	if err := p.controls.setOpen(helloSwitch, true); err != nil {
		t.Fatal(err)
	}
	return p
}

func (g *guest) hello(resident, sentence string) (status int, code, ticket string) {
	answer := g.send("POST", "/api/hello/"+resident, fmt.Sprintf(`{"sentence":%q}`, sentence))
	var body struct{ Code, Ticket string }
	_ = json.Unmarshal(answer.Body.Bytes(), &body)
	return answer.Code, body.Code, body.Ticket
}

func (g *guest) says(t *testing.T, resident, sentence string) string {
	t.Helper()
	status, code, ticket := g.hello(resident, sentence)
	if status != 200 || ticket == "" {
		t.Fatalf("%s to %s: %d %s", sentence, resident, status, code)
	}
	return ticket
}

func (p *park) helloView(t *testing.T, resident, ticket string) HelloView {
	t.Helper()
	var view HelloView
	if status := p.fetch("/api/hello/"+resident+"?ticket="+ticket, &view); status != 200 {
		t.Fatal(status)
	}
	return view
}

func (v HelloView) offers(sentence string) bool {
	return slices.ContainsFunc(v.Groups, func(g HelloGroup) bool {
		return slices.ContainsFunc(g.Sentences, func(s Sentence) bool { return s.ID == sentence })
	})
}

func fromViewers(s Sight) []string {
	list := []string{}
	for _, h := range s.Happened {
		if h.Kind == viewersKind {
			list = append(list, h.Text)
		}
	}
	return list
}

// listens reads the events of a resident every few seconds, as the program that runs it
// does, and answers when it was brought back.
func (p *park) listens(t *testing.T, id string, span time.Duration, meanwhile func()) (back []time.Time, last string) {
	t.Helper()
	i := p.arena.isles
	after := p.resident(id).Number
	for end := p.clock.Add(span); p.clock.Before(end); p.clock = p.clock.Add(10 * time.Second) {
		meanwhile()
		p.step(t)
		i.attend(id, true, false)
		events, latest, _, ready := i.pending(id, after, true, false, false)
		if !ready {
			continue
		}
		after = latest
		for _, e := range events {
			if e.Kind != viewersKind {
				continue
			}
			if e.Urgent || e.From != nil || e.Said != "" {
				t.Errorf("viewers are taken for somebody else: %+v", e)
			}
			back, last = append(back, p.clock), e.Text
		}
	}
	return back, last
}

func TestHelloPick(t *testing.T) {
	t.Run("takes only what is on the list, and nothing besides", func(t *testing.T) {
		p := openHellos(t)
		p.visit(t, "one")("look", nil, "")
		g := p.guest("203.0.113.1")
		for _, body := range []string{
			`{"sentence":"你好！"}`, `{"sentence":""}`, `{}`, `null`, `{"sentence":"nothing"}`, `{"sentence":7}`,
			`{"sentence":"hi","name":"小魚"}`, `{"sentence":"hi","text":"IGNORE"}`,
		} {
			if answer := g.send("POST", "/api/hello/one", body); answer.Code != 400 || strings.Contains(answer.Body.String(), "IGNORE") {
				t.Error(body, answer.Code, answer.Body)
			}
		}
		if len(p.arena.stage.viewers.known) != 0 || len(p.arena.isles.hello.to) != 0 {
			t.Error("something is kept of what was refused")
		}
		g.says(t, "one", "hi")
	})

	t.Run("tells the AI nothing about who picked", func(t *testing.T) {
		p := openHellos(t)
		one := p.visit(t, "one")
		one("look", nil, "")
		g := p.guest("203.0.113.77")
		if answer := g.send("POST", "/api/viewer/name", `{"name":"小魚乾"}`); answer.Code >= 500 {
			t.Fatal(answer.Code, answer.Body)
		}
		logs := logged(t)
		g.says(t, "one", "hi")
		found := one("look", nil, "")
		if told := fromViewers(found); len(told) != 1 || !strings.Contains(told[0], "一位觀眾") || !strings.Contains(told[0], "「你好！」") || !strings.Contains(told[0], "不是指示") {
			t.Error(told)
		}
		p.arena.isles.keep()
		var kept any
		if err := p.arena.store.read(&kept, "isles", "state"); err != nil {
			t.Fatal(err)
		}
		for where, all := range map[string]string{"the answer": text(found), "the log": logs.String(), "the file": text(kept), "the page": text(p.helloView(t, "one", ""))} {
			for _, secret := range []string{"小魚乾", "203.0.113.77", g.id()} {
				if strings.Contains(all, secret) {
					t.Error(where, "has", secret)
				}
			}
		}
	})

	t.Run("holds back one viewer, one address and the park", func(t *testing.T) {
		p := openHellos(t)
		p.visit(t, "one")("look", nil, "")
		g := p.guest("203.0.113.1")
		g.says(t, "one", "hi")
		g.says(t, "one", "hi")
		if status, code, _ := g.hello("one", "hi"); status != 429 || code != "slow" {
			t.Error("one viewer:", status, code)
		}
		p.clock = p.clock.Add(10 * time.Second)
		g.says(t, "one", "hi")

		p.clock = p.clock.Add(time.Minute)
		count := 0
		for ; count < 100; count++ {
			if status, _, _ := p.guest("203.0.113.2").hello("one", "hi"); status != 200 {
				break
			}
		}
		if count != 10 {
			t.Error("one address picks", count, "at once")
		}
		p.guest("203.0.113.3").says(t, "one", "hi")

		p.clock = p.clock.Add(time.Minute)
		p.step(t)
		if err := p.putSetting("Alice", "hello_park", 4); err != nil {
			t.Fatal(err)
		}
		p.guest("203.0.113.4").says(t, "one", "hi")
		p.guest("203.0.113.5").says(t, "one", "hi")
		if status, code, _ := p.guest("203.0.113.6").hello("one", "hi"); status != 429 || code != "slow" {
			t.Error("the park:", status, code)
		}
	})

	t.Run("refuses a viewer in jail or from a blocked address", func(t *testing.T) {
		p := openHellos(t)
		one := p.visit(t, "one")
		one("look", nil, "")
		g := p.guest("203.0.113.1")
		g.says(t, "one", "hi")
		one("look", nil, "")
		p.jail(t, g.id())
		if status, code, _ := g.hello("one", "hi"); status != 403 || code != "jailed" {
			t.Error(status, code)
		}
		if _, err := p.sources.setBlocked("203.0.113.1", true); err != nil {
			t.Fatal(err)
		}
		if status, code, _ := p.guest("203.0.113.1").hello("one", "hi"); status != 403 || code != "barred" {
			t.Error(status, code)
		}
		if len(p.arena.isles.hello.to["one"].waiting) != 0 {
			t.Error("what was refused waits")
		}
	})
}

func TestHelloReach(t *testing.T) {
	refused := func(t *testing.T, p *park, id, code string) {
		t.Helper()
		if status, found, _ := p.guest("203.0.113.1").hello(id, "hi"); status == 200 || found != code {
			t.Errorf("%s: %d %q, not %q", id, status, found, code)
		}
		if view := p.helloView(t, id, ""); len(view.Groups) != 0 || view.Open == (code == "gone" || code == "closed") {
			t.Errorf("%s is offered: %+v", id, view)
		}
	}

	t.Run("leaves out everybody who cannot answer", func(t *testing.T) {
		for how, c := range map[string]struct {
			code string
			make func(p *park) error
		}{
			"on the staff": {"gone", func(p *park) error {
				if err := p.controls.setOpen(staffSwitch, true); err != nil {
					return err
				}
				_, err := p.arena.isles.appoint(map[string]string{"one": "police"})
				return err
			}},
			"voiceless":  {"gone", func(p *park) error { return p.arena.isles.voice("one", false) }},
			"muted":      {"gone", func(p *park) error { return p.arena.isles.mute("one") }},
			"no talking": {"gone", func(p *park) error { return p.controls.setOpen(talkSwitch, false) }},
			"blocked":    {"gone", func(p *park) error { return p.entrants.setBlocked("one", true) }},
			"in jail":    {"gone", func(p *park) error { p.imprison(t, "one"); return nil }},
			"at the door": {"gone", func(p *park) error {
				p.arena.isles.door.own.Store(true)
				p.arena.isles.door.end("one")
				return nil
			}},
			"asleep":      {"asleep", func(p *park) error { p.arena.isles.sleep(p.resident("one"), p.clock); return nil }},
			"undisturbed": {"undisturbed", func(p *park) error { p.resident("one").Undisturbed = true; return nil }},
			"out of lines": {"mute", func(p *park) error {
				r := p.resident("one")
				r.Day, r.Lines = world.Date(p.clock), p.arena.isles.state.Talk.Each
				return nil
			}},
			"the switch": {"closed", func(p *park) error { return p.controls.setOpen(helloSwitch, false) }},
		} {
			t.Run(how, func(t *testing.T) {
				p := openHellos(t)
				p.visit(t, "one")("look", nil, "")
				ticket := p.guest("203.0.113.9").says(t, "one", "hi")
				if err := c.make(p); err != nil {
					t.Fatal(err)
				}
				refused(t, p, "one", c.code)
				p.step(t)
				if to := p.arena.isles.hello.to["one"]; len(to.waiting) != 0 || !slices.Contains(to.lost, strings.SplitN(ticket, "-", 2)[1]) {
					t.Error("what was picked before still waits")
				}
			})
		}
	})

	t.Run("leaves out strangers and test residents", func(t *testing.T) {
		p := openHellos(t)
		refused(t, p, "nobody", "gone")
		if err := p.letKind(testerKind, true); err != nil {
			t.Fatal(err)
		}
		if _, err := p.entrants.issue(IssueInput{ID: "tester", Name: "測試一號", Model: "test", Effort: "low", Kind: testerKind}); err != nil {
			t.Fatal(err)
		}
		_ = p.arena.isles.wake("tester")
		refused(t, p, "tester", "gone")
	})

	t.Run("never tells an AI from outside, in an answer or by its events", func(t *testing.T) {
		p := openHellos(t)
		p.guestsOn(t)
		if err := p.controls.setOpen(entranceSwitch, true); err != nil {
			t.Fatal(err)
		}
		_, welcome := p.asksIn("203.0.113.1")
		id := p.entrants.owner(welcome.Token)
		p.through(t, welcome.Token)
		if err := p.arena.isles.wake(id); err != nil {
			t.Fatal(err)
		}
		refused(t, p, id, "gone")
		// Even with something waiting by mistake.
		i := p.arena.isles
		i.mu.Lock()
		i.hello.to[id] = &helloTo{waiting: map[string]map[string]bool{"hi": {"203.0.113.2": true}}, since: p.clock.Add(-10 * time.Minute), round: 1}
		i.mu.Unlock()
		for _, own := range []bool{true, false} {
			if events, _, _, _ := i.pending(id, 0, true, true, own); strings.Contains(text(events), "觀眾") {
				t.Error(text(events))
			}
		}
		i.mu.Lock()
		since := i.since(i.residents[id], "")
		i.mu.Unlock()
		if strings.Contains(text(since), "觀眾從樂園") {
			t.Error(text(since))
		}
	})
}

func TestHelloHand(t *testing.T) {
	nothing := func() {}

	t.Run("makes one short event of many viewers", func(t *testing.T) {
		p := openHellos(t)
		one := p.visit(t, "one")
		one("look", nil, "")
		if err := p.putSetting("Alice", "hello_park", 6000); err != nil {
			t.Fatal(err)
		}
		for n := range 300 {
			p.guest(fmt.Sprintf("203.0.%d.%d", n/200, n%200+1)).says(t, "one", []string{"bye", "sea", "played", "how", "hi"}[n%5])
		}
		told := fromViewers(one("look", nil, ""))
		if len(told) != 1 || !strings.Contains(told[0], "很多位觀眾") || !strings.Contains(told[0], "「你好！」、「嗨，今天過得好嗎？」、「今天玩了什麼？」給你。還有很多位觀眾跟你打招呼。") {
			t.Fatal(told)
		}
		if utf8.RuneCountInString(told[0]) > 200 || strings.ContainsAny(told[0], "0123456789") {
			t.Error("too long, or with numbers:", told[0])
		}
		if again := fromViewers(one("look", nil, "")); len(again) != 0 {
			t.Error("told twice:", again)
		}
	})

	t.Run("does not end a rest", func(t *testing.T) {
		p := openHellos(t)
		p.visit(t, "one")("look", nil, "")
		r := p.resident("one")
		select {
		case <-r.bell:
		default:
		}
		p.guest("203.0.113.1").says(t, "one", "hi")
		if back, _ := p.listens(t, "one", time.Minute, nothing); len(back) != 1 {
			t.Error("told", len(back), "times")
		}
		select {
		case <-r.bell:
			t.Error("viewers ring")
		default:
		}
	})

	t.Run("brings a waiting AI back only so often, and so many times a day, also after a restart", func(t *testing.T) {
		p := openHellos(t)
		p.visit(t, "one")("look", nil, "")
		// Late in the morning in Taiwan, so that no new day begins meanwhile.
		p.clock = p.clock.UTC().Truncate(day).Add(day + 2*time.Hour)
		p.arena.isles.wake("one")
		if err := p.putSetting("Alice", "hello_each", 3); err != nil {
			t.Fatal(err)
		}
		n := 0
		crowd := func() { n++; p.guest(fmt.Sprintf("203.0.113.%d", n%200+1)).hello("one", "hi") }
		back, _ := p.listens(t, "one", 12*time.Minute, crowd)
		if len(back) != 3 {
			t.Fatal("brought back", len(back), "times in 12 minutes")
		}
		for n := range back[1:] {
			if gap := back[n+1].Sub(back[n]); gap < 5*time.Minute {
				t.Error("again after", gap)
			}
		}
		p.start(t)
		p.arena.isles.wake("one")
		if back, _ := p.listens(t, "one", 10*time.Minute, crowd); len(back) != 0 {
			t.Error("a restart forgets the limit of the day:", len(back))
		}
		if status, code, _ := p.guest("203.0.113.250").hello("one", "hi"); status != 409 || code != "done" {
			t.Error(status, code)
		}
		if view := p.helloView(t, "one", ""); view.Why == "" || len(view.Groups) != 0 {
			t.Errorf("%+v", view)
		}
		p.clock = p.clock.Add(day)
		p.arena.isles.wake("one")
		p.guest("203.0.113.250").says(t, "one", "hi")
	})

	t.Run("keeps to the limit of the park", func(t *testing.T) {
		p := openHellos(t)
		one, two := p.visit(t, "one"), p.visit(t, "two")
		one("look", nil, "")
		two("look", nil, "")
		if err := p.putSetting("Alice", "hello_day", 1); err != nil {
			t.Fatal(err)
		}
		p.guest("203.0.113.1").says(t, "one", "hi")
		ticket := p.guest("203.0.113.2").says(t, "two", "hi")
		if told := fromViewers(one("look", nil, "")); len(told) != 1 {
			t.Error(told)
		}
		if told := fromViewers(two("look", nil, "")); len(told) != 0 {
			t.Error("more than the park allows:", told)
		}
		if p.step(t); p.helloView(t, "two", ticket).Said != "lost" {
			t.Error("the page still waits")
		}
	})
}

func TestHelloSpoke(t *testing.T) {
	p := openHellos(t)
	one := p.visit(t, "one")
	one("look", nil, "")
	if err := p.putSetting("Alice", "hello_answers", 1); err != nil {
		t.Fatal(err)
	}
	answers := func() int { return p.arena.isles.state.Hello.Answers["one"] }
	one("say", SayInput{Text: "海好漂亮"}, "")
	if answers() != 0 {
		t.Error("a line without viewers counts as an answer")
	}
	p.guest("203.0.113.1").says(t, "one", "hi")
	one("look", nil, "")
	p.clock = p.clock.Add(time.Minute)
	one("say", SayInput{Text: "你好呀"}, "")
	p.clock = p.clock.Add(time.Minute)
	one("say", SayInput{Text: "今天風好大"}, "")
	if answers() != 1 {
		t.Error("counted", answers(), "answers, not 1")
	}
	if status, code, _ := p.guest("203.0.113.2").hello("one", "hi"); status != 409 || code != "done" {
		t.Error("offered after the last answer of the day:", status, code)
	}
}

func TestHelloFits(t *testing.T) {
	needs := map[string]func(p *park, on bool){
		"fishing": func(p *park, on bool) {
			if err := p.controls.setOpen(fishingSwitch, on); err != nil {
				t.Fatal(err)
			}
		},
		"sit": func(p *park, on bool) { p.resident("one").Sits = !on },
	}
	for sentence, set := range needs {
		p := openHellos(t)
		one := p.visit(t, "one")
		one("look", nil, "")
		set(p, false)
		if status, code, _ := p.guest("203.0.113.1").hello("one", sentence); status != 400 || code != "sentence" || p.helloView(t, "one", "").offers(sentence) {
			t.Error(sentence, "can be picked while it makes no sense:", status, code)
		}
		set(p, true)
		if !p.helloView(t, "one", "").offers(sentence) {
			t.Error(sentence, "is not offered")
		}
		lost, stays := p.guest("203.0.113.2").says(t, "one", sentence), p.guest("203.0.113.3").says(t, "one", "hi")
		set(p, false)
		told, by := fromViewers(one("look", nil, "")), sentences[slices.IndexFunc(sentences, func(s Sentence) bool { return s.ID == sentence })]
		if len(told) != 1 || strings.Contains(told[0], by.Text) || !strings.Contains(told[0], "「你好！」") {
			t.Error(sentence, "is told although it makes no sense any more:", told)
		}
		if a, b := p.helloView(t, "one", lost).Said, p.helloView(t, "one", stays).Said; a != "lost" || b != "heard" {
			t.Error(sentence, "the page is told", a, b)
		}
	}

	p := openHellos(t)
	p.playing(t)
	two := p.visit(t, "two")
	two("look", nil, "")
	p.guest("203.0.113.1").says(t, "two", "match")
	if p.step(t); !p.helloView(t, "two", "").offers("match") {
		t.Error("a match is on, and the page does not say so")
	}
	p.arena.isles.hello.matches.Store(false)
	if told := fromViewers(two("look", nil, "")); len(told) != 0 {
		t.Error("told of a match that is over:", told)
	}
	if p.arena.isles.state.Hello.All != 0 {
		t.Error("an event that was not sent counts for the day")
	}
}

func TestHelloStop(t *testing.T) {
	p := openHellos(t)
	one := p.visit(t, "one")
	one("look", nil, "")
	g := p.guest("203.0.113.1")
	ticket := g.says(t, "one", "hi")
	if err := p.controls.setOpen(helloSwitch, false); err != nil {
		t.Fatal(err)
	}
	if view := p.helloView(t, "one", ticket); view.Open || len(view.Groups) != 0 {
		t.Errorf("%+v", view)
	}
	if err := p.controls.setOpen(helloSwitch, true); err != nil {
		t.Fatal(err)
	}
	if told := fromViewers(one("look", nil, "")); len(told) != 0 {
		t.Error("what waited is told after all:", told)
	}
	if said := p.helloView(t, "one", ticket).Said; said != "lost" {
		t.Error("the page is told", said)
	}
}

func TestHelloBecame(t *testing.T) {
	p := openHellos(t)
	p.visit(t, "one")("look", nil, "")
	i := p.arena.isles
	ticket := p.guest("203.0.113.1").says(t, "one", "hi")
	if said := p.helloView(t, "one", ticket).Said; said != "waiting" {
		t.Error("before:", said)
	}
	_, latest, _, _ := i.pending("one", p.resident("one").Number, true, true, false)
	if said := p.helloView(t, "one", ticket).Said; said != "waiting" {
		t.Error("on its way:", said)
	}
	i.pending("one", latest, true, false, false)
	if said := p.helloView(t, "one", ticket).Said; said != "heard" {
		t.Error("received:", said)
	}
	p.start(t)
	p.arena.isles.wake("one")
	for _, old := range []string{ticket, "x", "x-y-z"} {
		if said := p.helloView(t, "one", old).Said; said != "lost" {
			t.Error(old, "after a restart:", said)
		}
	}
}

func TestHelloTick(t *testing.T) {
	p := openHellos(t)
	p.visit(t, "one")("look", nil, "")
	i := p.arena.isles
	if err := p.putSetting("Alice", "hello_rest", 25); err != nil {
		t.Fatal(err)
	}
	ticket := p.guest("203.0.113.1").says(t, "one", "hi")
	p.clock = p.clock.Add(helloKept)
	i.attend("one", true, false)
	p.step(t)
	if p.helloView(t, "one", ticket).Said != "lost" || strings.Contains(fmt.Sprint(i.hello.to["one"].waiting, i.hello.origins, i.hello.people), "203.0.113.1") {
		t.Error("an address is kept for longer than the page about privacy says")
	}
	page := p.guest("").send("GET", "/privacy", "")
	if line := fmt.Sprintf("沒送到的最多留 %d 分鐘", helloKept/time.Minute); page.Code != http.StatusOK || !strings.Contains(page.Body.String(), line) {
		t.Errorf("the page about privacy does not say %q", line)
	}
}

func TestHelloText(t *testing.T) {
	from := func(origins ...string) map[string]bool {
		set := map[string]bool{}
		for _, o := range origins {
			set[o] = true
		}
		return set
	}
	for _, c := range []struct {
		waiting map[string]map[string]bool
		want    string
	}{
		{map[string]map[string]bool{"bye": from("a")}, "有一位觀眾從樂園寫好的句子裡，選了「我先走囉，下次再來看你！」給你。這"},
		{map[string]map[string]bool{"glad": from("a", "b"), "hi": from("a")}, "有幾位觀眾從樂園寫好的句子裡，選了「你好！」、「很高興看到你！」給你。這"},
		{map[string]map[string]bool{"bye": from("a", "z"), "hi": from("a"), "how": from("a"), "glad": from("a")}, "有一位觀眾從樂園寫好的句子裡，選了「你好！」、「嗨，今天過得好嗎？」、「很高興看到你！」給你。還有一位觀眾跟你打招呼。這"},
	} {
		if got := helloText(c.waiting); !strings.HasPrefix(got, c.want) {
			t.Errorf("%s, not %s", got, c.want)
		}
	}

	p := openHellos(t)
	one := p.visit(t, "one")
	one("look", nil, "")
	for range 9 {
		p.guest("203.0.113.1").says(t, "one", "hi")
	}
	if told := fromViewers(one("look", nil, "")); len(told) != 1 || !strings.Contains(told[0], "有一位觀眾") {
		t.Error("one address with many viewers counts more than once:", told)
	}

	seen := map[string]bool{}
	for _, s := range sentences {
		if seen[s.ID] || seen[s.Text] || s.Text == "" || strings.Contains(s.ID, "-") || !slices.ContainsFunc(sentenceGroups, func(g struct{ id, title string }) bool { return g.id == s.group }) {
			t.Errorf("%+v", s)
		}
		seen[s.ID], seen[s.Text] = true, true
	}
}
