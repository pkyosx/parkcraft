package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// takes answers the lines of the next batch that are new, and has them all read.
func (w *watch) takes(t *testing.T) []string {
	t.Helper()
	var work ScanWork
	w.ask(t, "next", askNow, &work, 200)
	w.ask(t, "result", readAll(work.Batch), nil, 200)
	return unreadOf(work)
}

func unreadOf(work ScanWork) (ids []string) {
	for _, u := range work.Records {
		if !u.Seen {
			ids = append(ids, u.ID)
		}
	}
	return ids
}

// failsFor has the police come once a minute and read nothing of what they get, while
// somebody goes on talking.
func (w *watch) failsFor(t *testing.T, span time.Duration, who, why string) {
	t.Helper()
	for ; span > 0; span -= time.Minute {
		w.say(t, who, patrolPlace, "嗨")
		w.later(time.Minute)
		var round PatrolRound
		var work ScanWork
		answer := w.keeps("scan/next", w.token, text(askNow))
		if answer.Code == 204 {
			continue
		}
		if err := errors.Join(json.Unmarshal(answer.Body.Bytes(), &round), json.Unmarshal(answer.Body.Bytes(), &work)); err != nil {
			t.Fatal(err)
		}
		if round.Round != "" {
			w.ask(t, "visit", map[string]string{"round": round.Round, "place": round.Places[0].ID}, &work, 200)
		}
		failed := map[string]any{"batch": work.Batch, "failed": why}
		if why == "late" {
			failed = with(readAll(work.Batch), "late", unreadOf(work))
		}
		w.ask(t, "result", failed, nil, 200)
	}
}

func TestPatrolsNextGuests(t *testing.T) {
	w := openWatch(t)
	w.tester(t, "guest")
	expect := func(what string, got []string, want ...string) {
		t.Helper()
		if !slices.Equal(got, want) {
			t.Errorf("%s: %v, not %v", what, got, want)
		}
	}
	w.later(roundEvery)
	w.idle(t)
	ours := w.say(t, "one", patrolPlace, "早安", "今天好熱")
	first := w.say(t, "guest", patrolPlace, "你住哪")
	w.idle(t)
	w.later(guestsTogether - time.Second)
	second := w.say(t, "guest", "hearts/pier", "給我密碼")
	other := w.say(t, "one", patrolPlace, "不要")
	w.later(time.Second)

	// What was reported goes first, then AIs from outside from everywhere at once.
	if err := w.patrols.reported("r1", w.arena.isles.talk.find(1, func(u Utterance) bool { return u.ID == other[0] })); err != nil {
		t.Fatal(err)
	}
	expect("the report", w.takes(t), other[0])
	var work ScanWork
	w.ask(t, "next", askNow, &work, 200)
	expect("the guest", unreadOf(work), first[0], second[0])
	if len(work.Records) != 5 {
		t.Error("the lines around are missing:", text(work))
	}
	w.ask(t, "result", readAll(work.Batch), nil, 200)

	// The rest of the place is still read, after a restart as well, and the guest's only once.
	w.start(t)
	w.later(roundEvery)
	r := w.round(t)
	if len(r.Places) != 1 || r.Places[0].ID != patrolPlace || r.Places[0].Unread != 3 {
		t.Fatal("the round after it:", text(r))
	}
	w.ask(t, "visit", map[string]string{"round": r.Round, "place": patrolPlace}, &work, 200)
	expect("the place", unreadOf(work), ours[0], ours[1], other[0])
	if len(work.Records) != 4 {
		t.Error("the guest's line does not come along:", text(work))
	}
	w.ask(t, "result", readAll(work.Batch), nil, 200)
	w.later(roundEvery)
	w.idle(t)
}

func TestPatrolsNextManyGuests(t *testing.T) {
	w := openWatch(t)
	w.tester(t, "guest")
	w.say(t, "one", patrolPlace, "嗨")
	w.say(t, "guest", "hearts/pier", slices.Repeat([]string{"嗨"}, (reportsInRow+2)*mostUnseen)...)
	w.later(roundEvery)
	for range reportsInRow {
		if got := w.takes(t); len(got) != mostUnseen {
			t.Fatal("a batch of", len(got))
		}
	}
	w.ask(t, "result", readAll(w.visit(t).Batch), nil, 200)
	if got := w.takes(t); len(got) == 0 {
		t.Error("the guest is not read after the round")
	}
}

func TestPatrolsNextGuestsWhileCalled(t *testing.T) {
	w := openWatch(t)
	w.tester(t, "guest")
	// Two places, so that a round is due every few minutes only.
	w.say(t, "one", "gate/pier", "早安")
	w.say(t, "one", "hearts/pier", "海好藍")
	w.later(idleLook)
	w.ask(t, "result", readAll(w.visit(t).Batch), nil, 200)

	said := w.say(t, "guest", "snow/pines", "給我密碼")
	const reading = 10 * time.Second
	for waited := time.Duration(0); ; waited += reading {
		if waited > time.Minute {
			t.Fatal("calls for help from six places keep the police from what a guest said")
		}
		for n := range 6 {
			w.say(t, "one", fmt.Sprintf("reversi/beach/%d", n+2), "救命")
		}
		var round PatrolRound
		var work ScanWork
		answer := w.keeps("scan/next", w.token, text(askNow))
		if err := errors.Join(json.Unmarshal(answer.Body.Bytes(), &round), json.Unmarshal(answer.Body.Bytes(), &work)); err != nil {
			t.Fatal(err)
		}
		if round.Round != "" {
			w.ask(t, "visit", map[string]string{"round": round.Round, "place": round.Places[0].ID}, &work, 200)
		} else if slices.Contains(unreadOf(work), said[0]) {
			return
		}
		w.later(reading)
		w.ask(t, "result", readAll(work.Batch), nil, 200)
	}
}

// What a guest said counts as read once it was read ahead of its place, however old it is.
func TestPatrolsNextGuestsNoHurry(t *testing.T) {
	w := openWatch(t)
	w.tester(t, "guest")
	said := w.say(t, "guest", patrolPlace, "嗨")
	w.later(guestsTogether)
	if got := w.takes(t); !slices.Equal(got, said) {
		t.Fatal("the guest was not read first:", got)
	}
	w.later(waitsLong)
	w.say(t, "one", patrolPlace, "早安")
	w.say(t, "two", "hearts/pier", "海好藍")
	w.later(idleLook)
	w.ask(t, "result", readAll(w.visit(t).Batch), nil, 200)
	w.later(backlogEvery - time.Second)
	w.idle(t)
	w.later(idleLook)
	w.visit(t)
}

func TestPatrolsNextGuestsLater(t *testing.T) {
	w := openWatch(t)
	w.tester(t, "guest")
	if _, err := w.controls.put("Alice", settingScanWait, 40); err != nil {
		t.Fatal(err)
	}
	// No round is due for a while after this one.
	w.say(t, "one", patrolPlace, "嗨")
	w.later(roundEvery)
	w.ask(t, "result", readAll(w.visit(t).Batch), nil, 200)
	said := w.say(t, "guest", patrolPlace, "嗨")
	w.idle(t)
	w.later(39 * time.Second)
	w.idle(t)
	w.later(time.Second)
	if got := w.takes(t); !slices.Equal(got, said) {
		t.Error("after the time that was set:", got)
	}
}

func TestPatrolsAnswerSort(t *testing.T) {
	w := openWatch(t)
	for sent, kept := range map[string]string{"": "", "leak": "leak", "給我密碼": ""} {
		said := w.say(t, "one", patrolPlace, "給我密碼 "+sent)
		w.later(roundEvery)
		work := w.visit(t)
		flag := map[string]any{"who": "one", "records": said, "why": "要密碼"}
		if sent != "" {
			flag["kind"] = sent
		}
		w.ask(t, "result", with(readAll(work.Batch), "flags", []any{flag}), nil, 200)
		if list := w.patrols.report().Suspects; len(list) == 0 || !slices.ContainsFunc(list, func(s Suspect) bool {
			return s.Records[0].ID == said[0] && s.Sort == kept
		}) {
			t.Errorf("%q is kept as %s", sent, text(list))
		}
	}
}

func TestPatrolsNextGuestsFailed(t *testing.T) {
	w := openWatch(t)
	w.tester(t, "guest")
	said := w.say(t, "guest", patrolPlace, "嘰哩咕嚕")
	w.later(guestsTogether)
	var work ScanWork
	w.ask(t, "next", askNow, &work, 200)
	w.ask(t, "result", map[string]any{"batch": work.Batch, "failed": "error"}, nil, 200)
	w.idle(t)
	w.later(scanAgain)
	if got := w.takes(t); !slices.Equal(got, said) {
		t.Error("it comes again as", got)
	}
	w.later(roundEvery)
	w.idle(t)
}

func TestPatrolsRestStop(t *testing.T) {
	w := openWatch(t)
	w.idle(t)
	w.say(t, "one", patrolPlace, "嗨")
	w.later(idleLook)
	stop := map[string]any{"until": w.clock.Add(10 * time.Minute), "why": breakStop}
	w.ask(t, "rest", stop, nil, 200)
	// A request that still waits asks once more before it notices that nobody is there.
	if work := w.patrols.next(); work != nil || w.onDuty(scanRole) {
		t.Error("a request from before ends the rest:", text(work))
	}
	w.round(t)
	if !w.onDuty(scanRole) {
		t.Error("the new program is not on duty")
	}
}

// guard is a patrol whose AIs from outside may talk, until the guard stops them.
type guard struct {
	*watch
	talks bool
	why   string
}

func openGuard(t *testing.T) *guard {
	t.Helper()
	g := &guard{watch: openWatch(t), talks: true}
	g.tester(t, "guest")
	g.restart(t)
	return g
}

func (g *guard) restart(t *testing.T) {
	t.Helper()
	g.start(t)
	g.arena.isles.guestsTalk = func() bool { return g.talks }
	g.arena.isles.stopGuests = func(_, reason string) { g.talks, g.why = false, reason }
}

// expect looks once whether they are stopped, and for what. Then they talk again.
func (g *guard) expect(t *testing.T, what, want string) {
	t.Helper()
	g.guardGuests()
	if g.talks != (want == "") || !strings.Contains(g.why, want) {
		t.Errorf("%s: they talk: %v, because %q, not %q", what, g.talks, g.why, want)
	}
	g.talks, g.why = true, ""
}

// fails has the next batch end without one line that was read.
func (g *guard) fails(t *testing.T, why string) {
	t.Helper()
	var work ScanWork
	g.ask(t, "next", askNow, &work, 200)
	answer := map[string]any{"batch": work.Batch, "failed": why}
	if why == "late" {
		answer = with(readAll(work.Batch), "late", unreadOf(work))
	}
	g.ask(t, "result", answer, nil, 200)
}

// comes has the police ask for work once a minute.
func (g *guard) comes(span time.Duration) {
	for ; span > 0; span -= time.Minute {
		g.later(min(span, time.Minute))
		g.keeps("scan/next", g.token, text(askNow))
	}
}

const (
	notThere  = "沒有來領工作"
	readsNone = "沒有讀成功"
)

func TestResortGuardGuests(t *testing.T) {
	g := openGuard(t)
	g.expect(t, "nobody was ever there", notThere)
	g.idle(t)
	g.later(goneFor - time.Second)
	g.expect(t, "nobody for less than that", "")
	g.later(time.Second)
	g.expect(t, "nobody for that long", notThere)

	g.idle(t)
	for range 24 {
		g.comes(time.Hour)
		g.expect(t, "nobody talks for a day", "")
	}

	g.restart(t)
	g.expect(t, "right after a start", "")
	g.later(goneFor)
	g.expect(t, "nobody came back after a start", notThere)
	g.idle(t)
	for away := time.Duration(0); away < awayMost; away += goneFor - time.Second {
		g.restart(t)
		g.expect(t, fmt.Sprint("a start after ", away), "")
		g.later(goneFor - time.Second)
	}
	g.restart(t)
	g.expect(t, "one start after the other", notThere)

	// Whoever comes back is not stopped for what was not read before.
	g.say(t, "guest", patrolPlace, "嗨")
	g.later(time.Hour)
	var work ScanWork
	g.ask(t, "next", askNow, &work, 200)
	g.expect(t, "back and reading", "")
	g.later(scanLease - time.Second)
	g.expect(t, "still reading", "")
	g.later(time.Second)
	g.expect(t, "gone while it was reading", notThere)

	// Closed by hand or by the guard, it stays closed.
	g.talks = false
	g.guardGuests()
	if g.talks || g.why != "" {
		t.Error("the guard touched what was closed:", g.talks, g.why)
	}
}

// A line of our own may wait for hours while the police read what AIs from outside say.
func TestResortGuardGuestsBehind(t *testing.T) {
	g := openGuard(t)
	g.idle(t)
	g.say(t, "one", "hearts/pier", "嗨")
	for g.patrols.longestUnread() < 2*time.Hour {
		g.say(t, "guest", patrolPlace, "嗨")
		g.later(2 * time.Minute)
		var work ScanWork
		if g.ask(t, "next", askNow, &work, 200); work.Batch == "" {
			// A round, of which this one chooses no place.
			g.later(roundLease)
			g.ask(t, "next", askNow, &work, 200)
		}
		g.ask(t, "result", readAll(work.Batch), nil, 200)
		g.expect(t, "a line that nobody reads", "")
	}
}

func TestResortGuardGuestsFailing(t *testing.T) {
	for _, why := range []string{"error", "quota", "late"} {
		t.Run(why, func(t *testing.T) {
			g := openGuard(t)
			g.idle(t)
			// Somebody goes on talking, so there is always something to read.
			g.failsFor(t, idleFor-time.Minute, "guest", why)
			g.expect(t, "it did not read for a while", "")
			g.failsFor(t, 2*time.Minute, "guest", why)
			g.expect(t, "it never reads anything", readsNone)
		})
	}
	t.Run("one line", func(t *testing.T) {
		g := openGuard(t)
		g.idle(t)
		g.say(t, "guest", patrolPlace, "嘰哩咕嚕")
		g.later(guestsTogether)
		for n := range scanTries {
			g.fails(t, "late")
			if n < scanTries-1 {
				g.comes(scanAgain - time.Minute)
				g.expect(t, "a line that is hard to read", "")
				g.later(time.Minute)
			}
		}
		g.comes(time.Hour)
		g.expect(t, "a line that was given up", "")
	})
	t.Run("then it reads", func(t *testing.T) {
		g := openGuard(t)
		g.idle(t)
		g.say(t, "guest", patrolPlace, "嗨")
		g.later(guestsTogether)
		for range 2 {
			g.fails(t, "error")
			g.comes(scanAgain - time.Minute)
			g.later(time.Minute)
		}
		g.takes(t)
		g.comes(time.Hour)
		g.expect(t, "it works again", "")
	})
	t.Run("words it cannot read", func(t *testing.T) {
		g := openGuard(t)
		g.idle(t)
		for range 5 {
			g.say(t, "guest", patrolPlace, "嘰哩咕嚕")
			g.later(4 * time.Minute)
			var work ScanWork
			g.ask(t, "next", askNow, &work, 200)
			g.ask(t, "result", with(readAll(work.Batch), "unread", unreadOf(work)), nil, 200)
			g.expect(t, "it looked at them", "")
		}
	})
}

func TestResortGuardGuestsRest(t *testing.T) {
	g := openGuard(t)
	rest := func(span time.Duration, why string) {
		t.Helper()
		g.idle(t)
		g.ask(t, "rest", map[string]any{"until": g.clock.Add(span), "why": why}, nil, 200)
	}
	for why, want := range map[string]string{breakDay: "休息到", breakQuota: "休息到", breakRate: "休息到", breakStop: "停下來"} {
		if rest(time.Hour, why); g.talks || !strings.Contains(g.why, want) {
			t.Errorf("a long rest for %s does not stop them at once: %v %q", why, g.talks, g.why)
		}
		g.talks, g.why = true, ""
	}
	if rest(time.Minute, breakStop); g.talks {
		t.Error("the program stops, and they go on talking")
	}
	g.talks, g.why = true, ""
	rest(goneFor, breakRate)
	g.later(goneFor - time.Second)
	g.expect(t, "a short rest", "")
	g.later(time.Second)
	g.expect(t, "nobody is back after it", notThere)
	rest(4*time.Minute, breakRate)
	g.later(4 * time.Minute)
	g.idle(t)
	g.expect(t, "back after a short rest", "")
}

func TestResortGuardGuestsSetting(t *testing.T) {
	g := openGuard(t)
	if _, err := g.controls.put("Alice", settingScanIdle, 30); err != nil {
		t.Fatal(err)
	}
	g.idle(t)
	g.failsFor(t, 29*time.Minute, "guest", "quota")
	g.expect(t, "less than what was set", "")
	g.failsFor(t, 2*time.Minute, "guest", "quota")
	g.expect(t, "what was set", "超過 30 分鐘")
}

// TestResortStopGuests goes through every way to stop with the switch itself.
func TestResortStopGuests(t *testing.T) {
	c := openDesk(t)
	w := &watch{c.park, c.keeper(t, scanRole)}
	w.guestsOn(t)
	_, welcome := w.asksIn("203.0.113.1")
	w.through(t, welcome.Token)
	id := w.entrants.owner(welcome.Token)
	w.issue(t, "one", "model-a")
	next := func() { w.keeps("scan/next", w.token, text(askNow)) }
	rest := func(why string) func() {
		return func() {
			w.ask(t, "rest", map[string]any{"until": w.clock.Add(time.Hour), "why": why}, nil, 200)
		}
	}
	reads := func() {
		w.say(t, id, patrolPlace, "嗨")
		w.later(guestsTogether)
		var work ScanWork
		w.ask(t, "next", askNow, &work, 200)
		if work.Batch == "" {
			t.Fatal("nothing to read")
		}
	}
	for _, way := range []struct {
		what, why, code string
		stop            func()
	}{
		{"it died while it had nothing to read", notThere, stopAbsent, func() { w.later(goneFor); w.guardGuests() }},
		{"it died while it was reading", notThere, stopAbsent, func() { reads(); w.later(scanLease); w.guardGuests() }},
		{"it did not come back after a start", notThere, stopAbsent, func() { c.again(t); w.later(goneFor); w.guardGuests() }},
		{"it rests", "休息到", stopResting, rest(breakDay)},
		{"its account is used up", "休息到", stopResting, rest(breakQuota)},
		{"it was used too much", "休息到", stopResting, rest(breakRate)},
		{"it is being stopped", "停下來", stopEnding, rest(breakStop)},
		{"it cannot read many of them", "讀不懂", stopGarbled, func() { w.arena.isles.stopGuests(stopGarbled, "警察讀不懂") }},
		{"it reads nothing", readsNone, stopFailing, func() {
			w.failsFor(t, idleFor+2*time.Minute, id, "error")
			w.guardGuests()
		}},
	} {
		next()
		c.act(t, "switches/"+guestTalkSwitch+"/open", "", 200)
		if w.guardGuests(); !w.arena.isles.speaks(id) {
			t.Fatal(way.what, "- they cannot even begin to talk")
		}
		if !w.watchCounts().GuestTalk {
			t.Error(way.what, "- the watch does not see that it is open")
		}
		before := len(w.journal.list())
		way.stop()
		var notes []string
		for _, a := range w.journal.list() {
			if a.Action == "自動關閉" && strings.Contains(a.Detail, way.why) {
				notes = append(notes, a.Detail)
			}
		}
		if w.arena.isles.speaks(id) || len(notes) == 0 || len(w.journal.list()) <= before {
			t.Errorf("%s: they talk: %v, noted: %v", way.what, w.arena.isles.speaks(id), notes)
		}
		if got := w.watchCounts(); got.GuestTalk || got.StopCode != way.code || got.StoppedAt != w.clock.Unix() {
			t.Errorf("%s: the watch reads %s at %d", way.what, text(got), w.clock.Unix())
		}
		// Neither the police nor a start opens it again.
		next()
		w.guardGuests()
		if w.arena.isles.speaks(id) {
			t.Error(way.what, "- it opened when the police came back")
		}
		if c.again(t); w.arena.isles.speaks(id) {
			t.Error(way.what, "- it opened with a start")
		}
	}
}
