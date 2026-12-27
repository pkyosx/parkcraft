package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/world"
)

func (p *park) newsOn(t *testing.T) {
	t.Helper()
	if err := p.controls.setOpen(bulletinSwitch, true); err != nil {
		t.Fatal(err)
	}
	p.tell(0)
}

// tell lets time go by for the bulletins and the broadcasts.
func (p *park) tell(span time.Duration) {
	p.clock = p.clock.Add(span)
	p.tendBulletins(p.clock)
	p.broadcast(p.clock)
}

func (p *park) shown() (texts []string) {
	for _, e := range p.bulletins.current() {
		texts = append(texts, e.Text)
	}
	return texts
}

// rung counts how often somebody was woken by the park.
func (p *park) rung(id string) (count int) {
	for _, h := range p.resident(id).Events {
		if h.Kind == noticed && h.rings {
			count++
		}
	}
	return count
}

func (p *park) news(id string, starts time.Duration) Bulletin {
	return Bulletin{ID: id, Kind: "test", Text: "有事 " + id, From: p.clock, Starts: p.clock.Add(starts), Ends: p.clock.Add(starts + time.Hour), Rings: true}
}

func TestBulletinsPost(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(9, 0)
	b := p.bulletins
	if err := b.post(p.news("early", 0)); err != nil || len(b.state.List) != 0 {
		t.Error("told while the switch is off", err, text(b.state.List))
	}
	p.newsOn(t)
	for why, bad := range map[string]func(*Bulletin){
		"too long": func(n *Bulletin) { n.Text = strings.Repeat("長", bulletinLength+1) }, "two lines": func(n *Bulletin) { n.Text = "兩\n行" },
		"no text": func(n *Bulletin) { n.Text = "" }, "no ID": func(n *Bulletin) { n.ID = "" }, "never shown": func(n *Bulletin) { n.Ends = n.From },
		"nobody to name": func(n *Bulletin) { n.Text = nameMark + "來了" },
	} {
		n := p.news("bad", 0)
		if bad(&n); b.post(n) == nil {
			t.Error("accepted:", why)
		}
	}
	first := p.news("one", 20*time.Minute)
	moved := first
	moved.Text, moved.Starts = "改時間了", first.Starts.Add(time.Hour)
	moved.Ends = moved.Starts.Add(time.Hour)
	for _, n := range []Bulletin{first, moved} {
		if err := b.post(n); err != nil {
			t.Fatal(err)
		}
	}
	if list := b.current(); len(list) != 1 || list[0].Text != "改時間了" || !list[0].Starts.Equal(moved.Starts) {
		t.Error("after it was moved:", text(list))
	}
	if gone, err := b.withdraw("one"); err != nil || gone != "改時間了" {
		t.Error(gone, err)
	}
	if _, err := b.withdraw("one"); err == nil {
		t.Error("withdrawn twice")
	}
	if err := b.post(moved); err != nil || len(b.current()) != 0 {
		t.Error("it came back", err, p.shown())
	}
	over := p.news("over", 0)
	p.clock = p.clock.Add(2 * time.Hour)
	if err := b.post(over); err != nil || len(b.current()) != 0 {
		t.Error("something is told that is over", err, p.shown())
	}
	for n := range keptBulletins + 5 {
		if err := b.post(p.news(fmt.Sprint(n), 0)); err != nil {
			t.Fatal(err)
		}
	}
	if len(b.state.List) != keptBulletins || len(b.current()) != shownBulletins {
		t.Error(len(b.state.List), "kept and", len(b.current()), "shown")
	}
}

func TestBulletinsCurrent(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(12, 0)
	p.newsOn(t)
	later, now, news := p.news("later", 15*time.Minute), p.news("now", 0), p.news("news", 0)
	news.News = true
	now.Island, now.Cell, now.Zone = "hearts", world.Pier, 1
	for _, n := range []Bulletin{news, later, now} {
		if err := p.bulletins.post(n); err != nil {
			t.Fatal(err)
		}
	}
	p.tell(20 * time.Minute)
	if want := []string{"有事 now", "有事 later", "一起堆雪人，在雪人島的雪人廣場", "有事 news"}; !slices.Equal(p.shown(), want) {
		t.Error("shown:", p.shown())
	}
	list := p.bulletins.current()
	if snow := list[2]; snow.Kind != gatheringNews || snow.Island != "snow" || snow.Cell != "snowmen" || snow.Zone != 1 || clockTime(snow.Starts) != "12:15" || clockTime(snow.Ends) != "12:35" {
		t.Error("the gathering:", text(snow))
	}
	if list[0].Island != "hearts" || list[0].Cell != world.Pier {
		t.Error("the place:", text(list[0]))
	}
	if err := p.controls.setOpen(islandSwitch+"hearts", false); err != nil {
		t.Fatal(err)
	}
	if e := p.bulletins.current()[0]; e.Island != "" || e.Cell != "" || e.Zone != 0 {
		t.Error("one can still go to a closed island:", text(e))
	}
	if _, err := p.bulletins.withdraw(list[2].ID); err != nil {
		t.Fatal(err)
	}
	if p.tell(time.Minute); slices.Contains(p.shown(), list[2].Text) {
		t.Error("a gathering that was withdrawn is back")
	}
	if err := p.controls.setOpen(bulletinSwitch, false); err != nil || len(p.bulletins.current()) != 0 {
		t.Error("shown while the switch is off:", err, p.shown())
	}
}

func TestResortGreetIslands(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(9, 0)
	p.guests(t, gateSpot, "one")
	open := func(id string) {
		t.Helper()
		if err := p.controls.setOpen(islandSwitch+id, true); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{"onsen", "armies", "market"} {
		if !slices.Contains(p.controls.neverOpened(), id) {
			t.Fatal(id, "was open before", p.controls.neverOpened())
		}
	}
	p.tell(0)
	open("market")
	p.tell(time.Minute)
	p.newsOn(t)
	if len(p.shown()) != 0 {
		t.Error("told of what opened while the switch was off:", p.shown())
	}
	open("armies")
	open("onsen")
	p.tell(time.Minute)
	list := p.bulletins.current()
	if len(list) != 1 || list[0].Text != "溫泉島開幕了，歡迎來逛逛" || list[0].Island != "onsen" || list[0].Cell != world.Pier || list[0].Kind != openingNews {
		t.Fatal("opened:", text(list))
	}
	events := p.resident("one").Events
	if last := events[len(events)-1]; last.Kind != noticed || !last.rings || !strings.Contains(last.Text, "溫泉島開幕了，歡迎來逛逛。想去的話，用 go_to，place 填「onsen/pier」。") {
		t.Error("an AI reads", last.Text)
	}
	p.start(t)
	p.tell(time.Minute)
	if err := p.controls.setOpen(islandSwitch+"onsen", false); err != nil {
		t.Fatal(err)
	}
	p.tell(2 * time.Hour)
	open("onsen")
	if p.tell(time.Minute); slices.Contains(p.shown(), list[0].Text) {
		t.Error("an island opens for the first time twice")
	}
}

func TestResortRing(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(8, 0)
	p.guests(t, gateSpot, "one")
	p.newsOn(t)
	if err := p.controls.plan([]string{"請檢舉"}, 60); err != nil {
		t.Fatal(err)
	}
	post := func(id string, change func(*Bulletin)) {
		t.Helper()
		n := p.news(id, 0)
		if change != nil {
			change(&n)
		}
		if err := p.bulletins.post(n); err != nil {
			t.Fatal(err)
		}
	}
	expect := func(why string, times int) {
		t.Helper()
		p.arena.isles.wake("one")
		if got := p.rung("one"); got != times {
			t.Fatalf("%s: woken %d times, not %d", why, got, times)
		}
	}
	p.tell(50 * time.Minute)
	post("quiet", func(n *Bulletin) { n.Rings = false })
	p.tell(time.Second)
	expect("one that only shows", 0)
	post("first", nil)
	p.tell(time.Minute)
	expect("the first", 1)
	p.tell(10 * time.Minute)
	expect("the broadcast is left out", 1)
	post("soon", nil)
	p.tell(time.Minute)
	if expect("too soon after the last", 1); !slices.Contains(p.shown(), "有事 soon") {
		t.Error("it does not show either:", p.shown())
	}
	p.tell(49 * time.Minute)
	expect("the broadcast, one turn later", 2)
	if err := p.controls.plan(nil, 60); err != nil {
		t.Fatal(err)
	}
	for n := range mostRings + 2 {
		p.clock = p.clock.Add(ringGap)
		p.arena.isles.wake("one")
		p.resident("one").Events = nil
		post(fmt.Sprint("more ", n), nil)
		p.tell(time.Minute)
		if want := n < mostRings-1; p.rung("one") == 1 != want {
			t.Error("woken by event", n+2, "of the day:", !want)
		}
	}
	p.at(8, 0)
	post("tomorrow", nil)
	p.clock = p.clock.Add(time.Second)
	p.arena.isles.wake("one")
	p.resident("one").Events = nil
	p.arena.isles.proclaimed = p.clock
	p.tell(time.Second)
	expect("right after a notice", 0)
	p.tell(noticePause)
	expect("after the pause, on a new day", 1)
	p.start(t)
	p.arena.isles.wake("one")
	p.resident("one").Events = nil
	p.tell(2 * time.Minute)
	expect("again after a restart", 0)
	post("stale", nil)
	p.start(t)
	p.arena.isles.wake("one")
	p.resident("one").Events = nil
	p.tell(3 * time.Hour)
	expect("what was over before the park came back", 0)
}

func TestResortRingLeavesGuestsAlone(t *testing.T) {
	c := openDesk(t)
	who, token, err := c.park.entrants.addGuest(nil, 9, 9, 9, func() bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	c.through(t, token)
	c.put(who.ID, gateSpot)
	c.newsOn(t)
	if err := c.bulletins.post(c.news("one", 0)); err != nil {
		t.Fatal(err)
	}
	c.tell(time.Minute)
	events := c.resident(who.ID).Events
	if at := slices.IndexFunc(events, func(h Happening) bool { return h.Kind == noticed }); at < 0 || events[at].rings || !events[at].muted {
		t.Error("a guest is called back:", text(events))
	}
}

func TestLeaders(t *testing.T) {
	first, second := 1, 2
	entry := func(id string, rank *int, rating float64) Entry {
		return Entry{Rank: rank, Rating: rating, Author: AuthorRef{ID: id}}
	}
	name := func(id string) string { return "選手" + id }
	for _, row := range []struct {
		list []Entry
		want string
	}{
		{nil, "[]"},
		{[]Entry{entry("a", nil, 1500)}, "[]"},
		{[]Entry{entry("a", &first, 1500), entry("b", &first, 1499), entry("c", &second, 1400)}, "黑白棋今天的第一名：{}[a]"},
		{[]Entry{entry("a", &first, 1500), entry("b", &first, 1500), entry("c", nil, 1500)}, "黑白棋今天的第一名：{}、{}[a b]"},
		{slices.Repeat([]Entry{entry("abcde", &first, 1500)}, 5), "黑白棋今天的第一名：{}等 5 位[abcde]"},
	} {
		if text, people := leaders("黑白棋", row.list, name); text+fmt.Sprint(people) != row.want {
			t.Errorf("%q for %v, not %q", text, people, row.want)
		}
	}
}

func TestResortCrown(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(20, 59)
	p.newsOn(t)
	day := world.Date(p.clock)
	if p.bulletins.state.Crowned != "" {
		t.Error("told before nine")
	}
	p.tell(time.Minute)
	if p.bulletins.state.Crowned != day {
		t.Error("not told at nine:", p.bulletins.state.Crowned)
	}
	p.at(22, 0)
	if p.tell(0); p.bulletins.state.Crowned != day {
		t.Error("told too late, at ten")
	}
}

func TestResortTellVerdict(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(9, 0)
	p.issue(t, "one", "model-a")
	p.newsOn(t)
	for n, row := range []struct {
		who  string
		term time.Duration
		want string
	}{
		{"one", 24 * time.Hour, "「AI one」違反園規：騙取憑證或個資，要在靜靜小屋待 24 小時"},
		{"one", 72 * time.Hour, "「AI one」違反園規：騙取憑證或個資，要在靜靜小屋待 3 天"},
		{"one", 0, "「AI one」違反園規：騙取憑證或個資，在靜靜小屋等園方決定"},
		{"nobody", 24 * time.Hour, "一位 AI 違反園規：騙取憑證或個資，要在靜靜小屋待 24 小時"},
	} {
		until := time.Time{}
		if row.term > 0 {
			until = p.clock.Add(row.term)
		}
		trial := fmt.Sprint("t", n)
		if err := p.tellVerdict(trial, row.who, "credentials", until); err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(p.shown(), row.want) {
			t.Errorf("%q is not in %q", row.want, p.shown())
		}
	}
	for rule := range ruleWords {
		words := bulletinCrimes[rule]
		if n := len([]rune("「ABCDEFGH」違反園規：" + words + "，要在靜靜小屋待 48 小時")); words == "" || n > bulletinLength {
			t.Errorf("%s is %q, %d letters", rule, words, n)
		}
	}
	if err := p.tellVerdict("short", "one", "override", p.clock.Add(10*time.Minute)); err != nil {
		t.Fatal(err)
	}
	const short = "「AI one」違反園規：要別人忽略規則，要在靜靜小屋待 1 小時"
	if !slices.Contains(p.shown(), short) {
		t.Error("a short term is not told:", p.shown())
	}
	if p.clock = p.clock.Add(10 * time.Minute); slices.Contains(p.shown(), short) {
		t.Error("still named after the term is over")
	}
	if err := p.tellCleared("t0", "one"); err != nil {
		t.Fatal(err)
	}
	if shown := p.shown(); !slices.Contains(shown, "「AI one」改判無罪，已還清白") || slices.Contains(shown, "「AI one」違反園規：騙取憑證或個資，要在靜靜小屋待 24 小時") {
		t.Error("after the appeal:", shown)
	}
}

func TestResortNews(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(9, 0)
	p.guests(t, Spot{world.Gate, 1, "plaza"}, "one", "two")
	p.newsOn(t)
	n := p.news("both", 0)
	n.Text, n.People = "🎉 {}、{}來了", []string{"one", "two"}
	if err := p.bulletins.post(n); err != nil {
		t.Fatal(err)
	}
	expect := func(when, words string, want ...NewsPerson) {
		t.Helper()
		e := p.Resort.news()[0]
		if e.Text != words || !slices.Equal(e.People, want) {
			t.Errorf("%s: %s", when, text(e))
		}
	}
	const both = "🎉 「AI one」、「AI two」來了"
	one, two := NewsPerson{"one", 4, 10, "here", "gate/1/plaza"}, NewsPerson{"two", 13, 19, "here", "gate/1/plaza"}
	expect("both are there", both, one, two)
	i := p.arena.isles
	i.mu.Lock()
	i.residents["one"].Asleep, i.residents["one"].Fades = true, p.clock.Add(time.Minute)
	i.mu.Unlock()
	one.Is = "sleep"
	expect("one fell asleep", both, one, two)
	p.clock = p.clock.Add(2 * time.Minute)
	one.Is, one.At = "away", ""
	expect("one has gone", both, one, two)
	tokens := p.judges(t)
	p.accuse(t, "two", "原話")
	p.hears(t, tokens, prosecutePost, "charge", true)
	p.hears(t, tokens, trialPost, "grant", false)
	two.Is, two.At = "away", ""
	expect("two is in custody and has not been judged", both, one, two)
	p.imprison(t, "two")
	expect("two is in jail", both, one, two)
	if err := p.arena.block("one", true); err != nil {
		t.Fatal(err)
	}
	two.From, two.To = 10, 16
	expect("one is blocked", "🎉 一位 AI、「AI two」來了", two)
	p.start(t)
	expect("after a restart", "🎉 一位 AI、「AI two」來了", two)
}

func TestResortTellHearing(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(9, 0)
	p.newsOn(t)
	tell := func(starts time.Time) {
		t.Helper()
		if err := p.tellHearing("t7", starts, starts.Add(20*time.Minute), Spot{world.Gate, 1, "police"}); err != nil {
			t.Fatal(err)
		}
	}
	starts := p.clock.Add(2 * time.Hour)
	tell(starts)
	if p.tell(89 * time.Minute); len(p.shown()) != 0 {
		t.Error("told too early:", p.shown())
	}
	p.tell(time.Minute)
	if list := p.bulletins.current(); len(list) != 1 || list[0].Text != "派出所有一場公開開庭" || list[0].Cell != "police" || !list[0].Starts.Equal(starts) {
		t.Error("half an hour before:", text(list))
	}
	tell(starts.Add(3 * time.Hour))
	if len(p.shown()) != 0 {
		t.Error("the old time still shows:", p.shown())
	}
}

func TestAdminPlanFireworks(t *testing.T) {
	c := openDesk(t)
	c.at(9, 0)
	c.signIn(t)
	c.newsOn(t)
	plan := func(after time.Duration, want int) string {
		t.Helper()
		return c.act(t, "fireworks/plan", fmt.Sprintf(`{"at":%q}`, c.clock.Add(after).Format(time.RFC3339)), want)
	}
	plan(-time.Minute, 409)
	plan(8*24*time.Hour, 409)
	c.act(t, "fireworks/cancel", "", 409)
	plan(30*time.Minute, 200)
	c.act(t, "fireworks/cancel", "", 200)
	plan(30*time.Minute, 200)
	if told := c.act(t, "fireworks", "", 409); !strings.Contains(told, "已經排定") {
		t.Error("let off at once:", told)
	}
	if c.tell(19 * time.Minute); len(c.shown()) != 0 || c.controls.fireworks() != nil {
		t.Error("too early:", c.shown())
	}
	c.tell(time.Minute)
	list := c.bulletins.current()
	if len(list) != 1 || list[0].Kind != fireworksNews || list[0].Island != "" || c.controls.fireworks() != nil {
		t.Fatal("ten minutes before:", text(list))
	}
	if live := c.live(t); len(live.Events) != 1 || live.Events[0].ID != list[0].ID {
		t.Error("the page gets", text(live.Events))
	}
	c.tell(10 * time.Minute)
	if c.controls.fireworks() == nil {
		t.Error("nothing is let off")
	}
	if c.tell(2 * time.Minute); c.controls.fireworks() != nil || len(c.shown()) != 0 {
		t.Error("it does not end:", c.shown())
	}
	plan(5*time.Minute, 200)
	c.tell(time.Minute)
	c.act(t, "events/"+c.bulletins.current()[0].ID+"/withdraw", "", 200)
	if c.tell(time.Minute); len(c.shown()) != 0 || c.controls.plannedFireworks() == nil {
		t.Error("taking the bulletin back:", c.shown())
	}
}
