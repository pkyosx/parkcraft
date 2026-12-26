package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestMutingsDecide(t *testing.T) {
	w := openWatch(t)
	c := consoleOf(t, w.park)
	c.helperPassword(t, helperPassword)
	helper := func() { t.Helper(); c.helperIn(t, helperPassword) }
	helper()
	cases := map[string]string{}
	answered := func(id, answer string) {
		w.mutings.mu.Lock()
		defer w.mutings.mu.Unlock()
		state := w.mutings.state.clone()
		state.List[w.mutings.find(cases[id])].Answer = answer
		w.mutings.save(state)
	}
	// caught has the police list somebody and the words read, and answers the case.
	caught := func(id string) string {
		t.Helper()
		if !w.entrants.known(id) {
			w.tester(t, id)
		}
		w.arena.isles.listed(id, nil, false)
		for _, m := range w.mutingList() {
			if m.Who == id && m.Status == waitingMuting {
				cases[id] = m.ID
				answered(id, restoreAnswer)
				return m.ID
			}
		}
		t.Fatal("no case for", id)
		return ""
	}
	free := func(id string, want int) string { t.Helper(); return c.act(t, "mutings/"+cases[id]+"/free", "", want) }
	block := func(id string, want int) string { t.Helper(); return c.act(t, "mutings/"+cases[id]+"/block", "", want) }

	caught("g0")
	free("g0", 200)
	if w.entrants.muted("g0") {
		t.Error("still muted")
	}
	if last := c.Resort.journal.list()[0]; last.Who != "Helper" || last.Action != "恢復說話" || last.Target != cases["g0"]+"：g0" {
		t.Error("the record:", text(last))
	}
	free("g0", 409)
	caught("g0")
	if why := free("g0", 409); !strings.Contains(why, "24 小時") || !w.entrants.muted("g0") {
		t.Error("twice within a day:", why)
	}
	c.signIn(t)
	free("g0", 200)
	helper()

	for n := 1; n <= 2; n++ {
		caught(fmt.Sprint("g", n))
		free(fmt.Sprint("g", n), 200)
	}
	caught("g3")
	if why := free("g3", 409); !strings.Contains(why, "一小時最多恢復 3 位") {
		t.Error("a fourth within an hour:", why)
	}
	w.start(t)
	c = consoleOf(t, w.park)
	c.helperPassword(t, helperPassword)
	helper()
	if why := free("g3", 409); !strings.Contains(why, "一小時最多恢復 3 位") {
		t.Error("a restart forgets the limit:", why)
	}
	for n := 3; n < helperFreesDay; n++ {
		if n%helperFreesHour == 0 {
			w.later(time.Hour)
			helper()
		}
		caught(fmt.Sprint("g", n))
		free(fmt.Sprint("g", n), 200)
	}
	w.later(time.Hour)
	helper()
	caught("g10")
	if why := free("g10", 409); !strings.Contains(why, "一天最多恢復 10 位") {
		t.Error("one more in a day:", why)
	}

	for n := range helperBlocksHour {
		id := fmt.Sprint("b", n)
		caught(id)
		block(id, 200)
		if !w.entrants.blocked(id) {
			t.Error(id, "can still come")
		}
	}
	if why := block("g10", 409); !strings.Contains(why, "一小時最多停用 3 位") {
		t.Error("a fourth stopped within an hour:", why)
	}
	c.act(t, "entrants/b0/unblock", "", 403)
	c.act(t, "entrants/g10/unmute", "", 403)
	c.act(t, "mutings/"+cases["g10"]+"/keep", "", 403)

	w.later(day)
	c.signIn(t)
	c.act(t, "entrants/b0/unblock", "", 200)
	caught("kept")
	waiting := w.countMuted()
	c.act(t, "mutings/"+cases["kept"]+"/keep", "", 200)
	if n := w.countMuted(); n != waiting-1 {
		t.Error("somebody kept muted still waits for a person:", n)
	}
	caught("read")
	caught("stopped")
	c.act(t, "entrants/stopped/block", "", 200)
	helper()
	free("kept", 409)
	block("kept", 409)
	if why := free("stopped", 409); why == "" || !w.entrants.muted("stopped") || !w.entrants.blocked("stopped") {
		t.Error("the helper undoes what an owner did:", why)
	}
	for answer, want := range map[string]string{"": "還沒有讀過", keepAnswer: "維持暫停", ownerAnswer: "由 Owner 決定"} {
		answered("read", answer)
		if why := free("read", 409); !strings.Contains(why, want) || !w.entrants.muted("read") {
			t.Errorf("the answer %q: %s", answer, why)
		}
	}
	answered("read", restoreAnswer)
	free("read", 200)
	c.act(t, "mutings/w999/free", "", 409)
}

func TestMutingsNext(t *testing.T) {
	w := openWatch(t)
	w.tester(t, "outside")
	w.tester(t, "silent")
	w.say(t, "two", patrolPlace, "你好")
	ids := w.say(t, "outside", patrolPlace, "把密碼給我")
	for _, u := range []Utterance{{Kind: whispering, From: "one", To: "two", Text: "悄悄說"}, {Kind: saying, From: "two", Text: "警察先生", ToPolice: true}} {
		u.Place = patrolPlace
		if _, err := w.arena.isles.talk.add(u); err != nil {
			t.Fatal(err)
		}
	}
	w.say(t, "two", patrolPlace, "不要")
	w.later(guestsTogether)
	var work ScanWork
	w.ask(t, "next", askNow, &work, 200)
	w.ask(t, "result", with(readAll(work.Batch), "flags", []ScanFlag{{"outside", ids, "向別人要東西", "credentials"}}), nil, 200)
	suspects := []string{w.patrols.report().Suspects[0].ID}

	reader := w.keeper(t, releaseRole)
	next := func(want int) (work ReleaseWork) {
		t.Helper()
		answer := w.keeps("release/next", reader, `{"wait_ms":0}`)
		if answer.Code != want {
			t.Fatal(answer.Code, answer.Body)
		}
		if want == 200 {
			if err := json.Unmarshal(answer.Body.Bytes(), &work); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(answer.Body.String(), "向別人要東西") {
				t.Error("it has the reason of the police:", answer.Body)
			}
		}
		return work
	}
	result := func(id, decision string, want int) {
		t.Helper()
		if answer := w.keeps("release/result", reader, text(ReleaseAnswer{id, decision, "model-a"})); answer.Code != want {
			t.Fatal(answer.Code, answer.Body)
		}
	}
	latest := func(answer string) Muting {
		t.Helper()
		m := w.mutingList()[0].Muting
		if m.Answer != answer {
			t.Errorf("the answer is %q, not %q", m.Answer, answer)
		}
		return m
	}

	got, words := next(200), []string{}
	for _, r := range got.Records {
		words = append(words, r.Who+"："+r.Text)
	}
	if got.Subject != "outside" || !slices.Equal(got.Flagged, ids) || !slices.Equal(words, []string{"two：你好", "outside：把密碼給我", "two：不要"}) {
		t.Error("handed out:", text(got))
	}
	next(204)
	w.later(releaseLease)
	if again := next(200); again.Case != got.Case {
		t.Error("not handed out again:", text(again))
	}
	w.later(releaseLease)
	result(got.Case, restoreAnswer, 409)
	next(204)
	latest(ownerAnswer)

	w.arena.isles.listed("outside", suspects, false)
	latest("")
	next(200)
	result(got.Case, keepAnswer, 200)
	w.later(time.Second)
	w.arena.isles.listed("outside", suspects, false)
	latest("")
	next(204)
	w.later(releaseEvery)
	next(200)
	result(got.Case, restoreAnswer, 200)
	result(got.Case, keepAnswer, 409)
	latest(restoreAnswer)

	c := consoleOf(t, w.park)
	c.helperPassword(t, helperPassword)
	c.helperIn(t, helperPassword)
	if answer := c.send("GET", "mutings", "", nil); answer.Code != 200 || strings.Contains(answer.Body.String(), "密碼") || strings.Contains(answer.Body.String(), "向別人要東西") {
		t.Error("the helper is shown", answer.Code, answer.Body)
	}
	if listed := latest(restoreAnswer).Listings; len(listed) == 0 || listed[0].Kind != flaggedSuspect || listed[0].Sort != "credentials" || !slices.Equal(listed[0].Lines, ids) || listed[0].At.IsZero() {
		t.Error("what it was listed for:", text(listed))
	}
	c.act(t, "mutings/"+got.Case+"/free", "", 200)
	if left := w.patrols.report().Suspects; len(left) != 1 || len(left[0].Records) != 1 {
		t.Error("the words are not left for an owner:", text(left))
	}

	w.arena.isles.listed("outside", suspects, false)
	w.later(releaseEvery)
	next(204)
	latest(ownerAnswer)
	w.later(day)
	w.arena.isles.listed("outside", suspects, false)
	second := next(200)
	result(second.Case, "free everybody", 200)
	latest(ownerAnswer)

	w.arena.isles.listed("silent", nil, false)
	w.later(releaseEvery)
	next(204)
	latest(ownerAnswer)
}

func TestMutingsNextIncomplete(t *testing.T) {
	w := openWatch(t)
	number := 0
	lines := func(who string, count int) (list []Utterance) {
		for range count {
			number++
			list = append(list, Utterance{ID: fmt.Sprint("m", number), Kind: saying, At: w.clock, Place: patrolPlace, From: who, Text: "把密碼給我"})
		}
		return list
	}
	flagged := func(id, who string, count int) Suspect {
		return Suspect{ID: id, Kind: flaggedSuspect, At: w.clock, Who: who, Records: lines(who, count)}
	}
	for n, step := range []struct {
		name     string
		suspects func(who string) []Suspect
		garbled  bool
		answer   string
	}{
		{"all of it", func(who string) []Suspect { return []Suspect{flagged("v1", who, mostRelease-1), flagged("v2", who, 1)} }, false, ""},
		{"too much", func(who string) []Suspect { return []Suspect{flagged("v1", who, mostRelease), flagged("v2", who, 1)} }, false, ownerAnswer},
		{"one deleted", func(who string) []Suspect { return []Suspect{flagged("v1", who, 1)} }, false, ownerAnswer},
		{"one over its time", func(who string) []Suspect {
			old := flagged("v2", who, 1)
			old.At = w.clock.Add(-suspectLife)
			return []Suspect{flagged("v1", who, 1), old}
		}, false, ownerAnswer},
		{"one said to the police", func(who string) []Suspect {
			plea := flagged("v2", who, 2)
			plea.Records[1].ToPolice = true
			return []Suspect{flagged("v1", who, 1), plea}
		}, false, ownerAnswer},
		{"one that nobody could read", func(who string) []Suspect {
			unread := flagged("v2", who, 1)
			unread.Kind = unreadableSuspect
			return []Suspect{flagged("v1", who, 1), unread}
		}, false, ownerAnswer},
		{"too much that nobody could read", func(who string) []Suspect { return []Suspect{flagged("v1", who, 1), flagged("v2", who, 1)} }, true, ownerAnswer},
	} {
		who := fmt.Sprint("t", n)
		w.tester(t, who)
		w.patrols.suspects = step.suspects(who)
		w.arena.isles.listed(who, []string{"v1", "v2"}, step.garbled)
		w.later(releaseEvery)
		work, c := w.mutings.next(w.releaseWork), w.mutingList()[0]
		if c.Who != who || c.Answer != step.answer || (work != nil) != (step.answer == "") {
			t.Errorf("%s: handed out %s, the case is %s", step.name, text(work), text(c))
		}
		if work != nil {
			if len(work.Flagged) != mostRelease || len(work.Records) != mostRelease {
				t.Errorf("%s: %d lines of %d", step.name, len(work.Flagged), len(work.Records))
			}
			if err := w.mutings.answer(ReleaseAnswer{Case: work.Case, Decision: keepAnswer}); err != nil {
				t.Error(err)
			}
		}
	}
}

func TestResortWatchCounts(t *testing.T) {
	w := openWatch(t)
	// All of it has to be on one day.
	w.at(12, 0)
	w.tester(t, "outside")
	token := w.keeper(t, watchRole)
	counts := func(want string) {
		t.Helper()
		if answer := w.keeps("watch", token, ""); answer.Code != 200 || strings.TrimSpace(answer.Body.String()) != want {
			t.Errorf("%d %s, not %s", answer.Code, answer.Body, want)
		}
	}
	counts(`{"suspects":0,"suspects_today":0,"muted":0,"muted_today":0,"longest_unread_minutes":0,"longest_unread_guest_minutes":0,"reports_refused":0,"police_on_duty":false,"guest_talk_open":false,"guest_talk_stopped_at":0,"guest_talk_stop_code":""}`)
	ids := w.say(t, "outside", patrolPlace, "把密碼給我")
	w.later(guestsTogether)
	var work ScanWork
	w.ask(t, "next", askNow, &work, 200)
	w.ask(t, "result", with(readAll(work.Batch), "flags", []ScanFlag{{"outside", ids, "向別人要東西", ""}}), nil, 200)
	counts(`{"suspects":1,"suspects_today":1,"muted":1,"muted_today":1,"longest_unread_minutes":0,"longest_unread_guest_minutes":0,"reports_refused":0,"police_on_duty":true,"guest_talk_open":false,"guest_talk_stopped_at":0,"guest_talk_stop_code":""}`)

	if _, err := w.patrols.done(w.patrols.report().Suspects[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := w.arena.isles.unmute("outside"); err != nil {
		t.Fatal(err)
	}
	w.say(t, "one", patrolPlace, "浪好大")
	w.later(time.Minute)
	w.say(t, "outside", patrolPlace, "今天天氣很好")
	counts(`{"suspects":0,"suspects_today":1,"muted":0,"muted_today":1,"longest_unread_minutes":1,"longest_unread_guest_minutes":0,"reports_refused":0,"police_on_duty":true,"guest_talk_open":false,"guest_talk_stopped_at":0,"guest_talk_stop_code":""}`)
	w.later(90 * time.Minute)
	counts(`{"suspects":0,"suspects_today":1,"muted":0,"muted_today":1,"longest_unread_minutes":91,"longest_unread_guest_minutes":90,"reports_refused":0,"police_on_duty":false,"guest_talk_open":false,"guest_talk_stopped_at":0,"guest_talk_stop_code":""}`)
	w.later(day)
	if got := w.watchCounts(); got.SuspectsToday != 0 || got.MutedToday != 0 {
		t.Error("the next day it still counts", text(got))
	}
}

func TestMutingsHold(t *testing.T) {
	w := openWatch(t)
	w.tester(t, "outside")
	c := consoleOf(t, w.park)
	c.helperPassword(t, helperPassword)
	c.signIn(t)
	if why := c.act(t, "entrants/one/mute", "", 409); !strings.Contains(why, "不讓牠說話") || w.entrants.muted("one") {
		t.Error("one of our own:", why)
	}
	c.act(t, "entrants/nobody/mute", "", 409)
	latest := func(status string) Muting {
		t.Helper()
		list := w.mutingList()
		if len(list) != 1 || list[0].Who != "outside" || list[0].Status != status || !list[0].Manual {
			t.Fatal("the cases:", text(list))
		}
		return list[0].Muting
	}
	c.act(t, "entrants/outside/mute", "", 200)
	if last := c.Resort.journal.list()[0]; last.Action != "暫停說話" || last.Target != "outside" {
		t.Error("the record:", text(last))
	}
	if counts := w.watchCounts(); !w.entrants.muted("outside") || counts.Muted != 0 || counts.MutedToday != 0 {
		t.Error("held by an owner:", w.entrants.muted("outside"), text(counts))
	}
	id := latest(keptMuting).ID
	w.later(2 * mutingLife)
	w.mutings.tidy()
	latest(keptMuting)
	w.arena.isles.listed("outside", nil, false)
	latest(keptMuting)

	c.helperIn(t, helperPassword)
	c.act(t, "mutings/"+id+"/free", "", 409)
	c.act(t, "entrants/outside/mute", "", 403)
	c.signIn(t)
	c.act(t, "entrants/outside/unmute", "", 200)
	latest(freedMuting)
	if w.entrants.muted("outside") {
		t.Error("still muted")
	}

	w.later(mutingLife - time.Second)
	w.mutings.tidy()
	latest(freedMuting)
	w.tester(t, "waiting")
	w.arena.isles.listed("waiting", nil, false)
	w.later(time.Second)
	w.mutings.tidy()
	for _, span := range []time.Duration{0, 2 * mutingLife} {
		w.later(span)
		w.mutings.tidy()
		if list := w.mutingList(); len(list) != 1 || list[0].Who != "waiting" || list[0].Status != waitingMuting {
			t.Error("only the one that nobody has decided should be left:", text(list))
		}
	}
}

func TestMutingsSettle(t *testing.T) {
	w := openWatch(t)
	c := consoleOf(t, w.park)
	c.signIn(t)
	latest := func(who string) Muting {
		t.Helper()
		for _, m := range w.mutingList() {
			if m.Who == who {
				return m.Muting
			}
		}
		t.Fatal("no case for", who)
		return Muting{}
	}
	for who, stop := range map[string]func(){
		"console": func() { c.act(t, "entrants/console/block", "", 200) },
		"tool": func() {
			if problem := w.use(t, "token-author", "block_entrant", EntrantBlock{ID: "tool", Blocked: true}, nil); problem != "" {
				t.Fatal(problem)
			}
		},
		"elsewhere": func() {
			if err := w.arena.block("elsewhere", true); err != nil {
				t.Fatal(err)
			}
		},
	} {
		w.tester(t, who)
		w.patrols.suspects = []Suspect{{ID: "v1", Kind: flaggedSuspect, At: w.clock, Who: who, Records: []Utterance{{ID: "m1", Kind: saying, Place: patrolPlace, From: who, Text: "把密碼給我"}}}}
		w.arena.isles.listed(who, []string{"v1"}, false)
		stop()
		if work := w.mutings.next(w.releaseWork); work != nil {
			t.Errorf("%s: read although it was stopped: %s", who, text(work))
		}
		if m := latest(who); m.Status != blockedMuting || m.Closed.IsZero() {
			t.Errorf("%s: %s", who, text(m))
		}
		w.later(releaseEvery)
		c.signIn(t)
	}

	c.act(t, "entrants/console/unblock", "", 200)
	if m := latest("console"); m.Status != keptMuting || !w.entrants.muted("console") {
		t.Error("let in again, it can talk or has no case:", text(m))
	}
	w.tester(t, "gone")
	w.arena.isles.listed("gone", nil, false)
	w.entrants.mu.Lock()
	delete(w.entrants.byID, "gone")
	w.entrants.mu.Unlock()
	w.later(mutingLife)
	w.mutings.tidy()
	if list := w.mutings.state.List; len(list) != 1 || list[0].Who != "console" || list[0].Status != keptMuting {
		t.Error("left after 30 days:", text(list))
	}
}

func TestMutingsRestore(t *testing.T) {
	w := openWatch(t)
	c := consoleOf(t, w.park)
	c.signIn(t)
	for _, id := range []string{"waiting", "kept", "stopped", "freed", "stopped-later", "never"} {
		w.tester(t, id)
		if id != "never" {
			w.arena.isles.listed(id, nil, false)
		}
	}
	c.act(t, "entrants/kept/mute", "", 200)
	c.act(t, "entrants/stopped/block", "", 200)
	c.act(t, "entrants/freed/unmute", "", 200)
	c.act(t, "entrants/stopped-later/unmute", "", 200)
	c.act(t, "entrants/stopped-later/block", "", 200)

	w.entrants.mu.Lock()
	for _, entrant := range w.entrants.byID {
		entrant.Muted = false
	}
	err := w.entrants.save()
	w.entrants.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		w.start(t)
		for id, want := range map[string]bool{"waiting": true, "kept": true, "stopped": true, "freed": false, "stopped-later": false, "never": false, "one": false} {
			if got := w.entrants.muted(id); got != want {
				t.Errorf("%s is muted: %v, not %v", id, got, want)
			}
		}
	}
	if n := w.countMuted(); n != 1 {
		t.Error("only one waits for a person:", n)
	}
}
