package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestCheckDesk(t *testing.T) {
	ask := func(d *checkDesk, text string, within time.Duration) chan string {
		answer := make(chan string, 1)
		go func() { answer <- d.judge("", text, within) }()
		return answer
	}
	take := func(d *checkDesk, lines int) *CheckWork {
		t.Helper()
		work := d.next(nil, 10, time.Second)
		if work == nil || len(work.Lines) != lines {
			t.Fatal("handed out:", text(work))
		}
		return work
	}
	all := func(work *CheckWork, verdict string) map[string]string {
		verdicts := map[string]string{}
		for _, l := range work.Lines {
			verdicts[l.ID] = verdict
		}
		return verdicts
	}
	expect := func(what, got, want string) {
		t.Helper()
		if got != want {
			t.Errorf("%s: %s, not %s", what, got, want)
		}
	}

	d := newCheckDesk()
	expect("nobody is there", d.judge("", "a", time.Second), verdictAway)
	d.seen = time.Now()
	expect("nobody takes it", d.judge("", "a", 400*time.Millisecond), verdictAway)
	d.seen = time.Now()
	a, b := ask(d, "a", 2*time.Second), ask(d, "b", 2*time.Second)
	work := take(d, 2)
	if work.Lease <= 0 || work.Lease > 2000 {
		t.Error("the lease is longer than the line can wait:", work.Lease)
	}
	verdicts := all(work, verdictPass)
	delete(verdicts, work.Lines[0].ID)
	if d.result(work.Batch, verdicts) == nil {
		t.Error("a line without a verdict was accepted")
	}
	if d.result(work.Batch, all(work, verdictPass)) != errNoLease {
		t.Error("a batch counted twice")
	}
	work = take(d, 2)
	for n, broken := range []map[string]string{all(work, "maybe"), nil} {
		if n > 0 {
			break
		}
		if d.result(work.Batch, broken) == nil {
			t.Error("an unknown verdict was accepted")
		}
	}
	expect("two bad answers", <-a, verdictNone)
	expect("two bad answers", <-b, verdictNone)

	a, b = ask(d, "a", 2*time.Second), ask(d, "b", 2*time.Second)
	work = take(d, 2)
	if err := d.failed(work.Batch); err != nil {
		t.Error(err)
	}
	work = take(d, 2)
	verdicts = all(work, verdictPass)
	for _, l := range work.Lines {
		if l.Text == "b" {
			verdicts[l.ID] = verdictBlock
		}
	}
	if err := d.result(work.Batch, verdicts); err != nil {
		t.Error(err)
	}
	expect("the second try", <-a, verdictPass)
	expect("the second try", <-b, verdictBlock)

	a = ask(d, "a", 500*time.Millisecond)
	work = take(d, 1)
	expect("no answer in time", <-a, verdictNone)
	if d.result(work.Batch, all(work, verdictPass)) != errNoLease {
		t.Error("a late verdict was accepted")
	}

	d = newCheckDesk()
	a = ask(d, "a", 0)
	for range mostChecks - 1 {
		work = take(d, 1)
		_ = d.failed(work.Batch)
	}
	work = take(d, 1)
	_ = d.result(work.Batch, all(work, verdictPass))
	expect("a line that can wait", <-a, verdictPass)
	a = ask(d, "a", 0)
	for range mostChecks {
		work = take(d, 1)
		_ = d.failed(work.Batch)
	}
	expect("a line that nobody can judge", <-a, verdictNone)

	story := make(chan string, 1)
	go func() { story <- d.judge("story", "a", 0, "從前", "有一扇門") }()
	for d.waiting() == 0 {
		time.Sleep(time.Millisecond)
	}
	a = ask(d, "b", checkTime)
	for d.waiting() == 1 {
		time.Sleep(time.Millisecond)
	}
	work = take(d, 1)
	if work.Lines[0].Text != "b" || work.Lease > checkTime.Milliseconds() {
		t.Error("what is said does not go first:", text(work))
	}
	_ = d.result(work.Batch, all(work, verdictPass))
	expect("what is said", <-a, verdictPass)
	work = take(d, 1)
	if work.Lines[0].Kind != "story" || work.Lease != patientLease.Milliseconds() || strings.Join(work.Lines[0].Before, "") != "從前有一扇門" {
		t.Error("a story has too little time:", text(work))
	}
	_ = d.result(work.Batch, all(work, verdictPass))
	expect("the story", <-story, verdictPass)

	if work := d.next(nil, 10, 50*time.Millisecond); work != nil {
		t.Error("work out of nothing", text(work))
	}
}

func TestCheckDeskReview(t *testing.T) {
	d := newCheckDesk()
	var told []bool
	d.told = func(quiet bool) { told = append(told, quiet) }
	now := time.Now()
	d.review(now)
	d.review(now.Add(silentFor - time.Second))
	if d.isQuiet() {
		t.Fatal("quiet too early")
	}
	d.review(now.Add(silentFor))
	d.review(now.Add(silentFor + time.Second))
	if !d.isQuiet() || len(told) != 1 {
		t.Fatal("still talking without a checker", told)
	}

	at := now
	answer := func(verdict string) {
		done := make(chan struct{})
		go func() {
			defer close(done)
			if work := d.next(nil, 10, 2*time.Second); work != nil {
				_ = d.result(work.Batch, map[string]string{work.Lines[0].ID: verdict})
			}
		}()
		for !d.isAsked() {
			time.Sleep(time.Millisecond)
		}
		at = at.Add(2 * silentFor)
		d.review(at)
		<-done
	}
	answer(verdictNone)
	if !d.isQuiet() {
		t.Error("talking goes on without a conclusion")
	}
	answer(verdictPass)
	if d.isQuiet() || len(told) != 2 || told[1] {
		t.Error("talking does not go on", told)
	}
}

func (d *checkDesk) isAsked() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.asking > 0
}

func TestResortInspect(t *testing.T) {
	p := openPark(t, t.TempDir())
	expect := func(when, text string, checked, fit bool) {
		t.Helper()
		if c, f := p.inspect("strategy", text); c != checked || f != fit {
			t.Error(when, text, "checked:", c, "fit:", f)
		}
	}
	expect("closed", "穩穩下", false, false)
	if err := p.controls.setOpen(nameSwitch, true); err != nil {
		t.Fatal(err)
	}
	expect("nobody is there", "穩穩下", false, false)
	p.checker(t)
	expect("open", "穩穩下", true, true)
	expect("open", "壞主意", true, false)
	expect("open", "鬼打牆", true, false)
}

func TestResortVetName(t *testing.T) {
	p := openPark(t, t.TempDir())
	issue := func(id, name string) error {
		_, err := p.entrants.issue(IssueInput{ID: id, Name: name, Model: "model-a", Effort: "low"})
		return err
	}
	if err := issue("one", "壞蛋"); err != nil {
		t.Error("checked although it is closed:", err)
	}
	if err := p.controls.setOpen(nameSwitch, true); err != nil {
		t.Fatal(err)
	}
	if err := issue("three", "貝殼"); !errors.Is(err, errNotVetted) || p.entrants.known("three") {
		t.Error("a name without a check:", err)
	}
	if err := issue("three", "園長"); err == nil || errors.Is(err, errNotVetted) {
		t.Error("somebody can pass for the park:", err)
	}
	p.checker(t)
	for name, want := range map[string]error{"貝殼": nil, "大壞蛋": errUnfit, "鬼屋": errUnfit} {
		if err := issue("three", name); !errors.Is(err, want) || p.entrants.known("three") != (want == nil) {
			t.Error(name, err)
		}
		delete(p.entrants.byID, "three")
	}
	if err := issue("one", "壞蛋"); err != nil {
		t.Error("a name in use is checked again:", err)
	}
}

func TestResortCheckWords(t *testing.T) {
	p := openPark(t, t.TempDir())
	ask := func(kind, text string) string {
		answer := make(chan string, 1)
		p.checkWords(kind, text, []string{"從前"}, func(verdict string) { answer <- verdict })
		return <-answer
	}
	if got := ask("diary", "海很藍"); got != verdictAway {
		t.Error("nobody is there:", got)
	}
	p.checker(t)
	for _, kind := range []string{"diary", "story"} {
		for words, want := range map[string]string{"海很藍": verdictPass, "壞話": verdictBlock, "鬼來了": verdictBlock} {
			if got := ask(kind, words); got != want {
				t.Error(kind, words, got)
			}
		}
	}
}

func TestChatDesk(t *testing.T) {
	const gap, patience = 400 * time.Millisecond, 10 * time.Second
	open := func() (*checkDesk, func(within time.Duration, lines ...Line) chan string) {
		d := newCheckDesk(verdictCare)
		c := newChatDesk(d)
		d.gap = gap
		d.seen = time.Now()
		return d, func(within time.Duration, lines ...Line) chan string {
			answer := make(chan string, 1)
			before := d.waiting()
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), within)
				defer cancel()
				verdicts, err := c.check(ctx, lines)
				answer <- fmt.Sprint(verdicts, err)
			}()
			for d.waiting() < before+len(lines) {
				time.Sleep(time.Millisecond)
			}
			return answer
		}
	}
	pass := func(t *testing.T, d *checkDesk, work *CheckWork) {
		t.Helper()
		verdicts := map[string]string{}
		for _, l := range work.Lines {
			verdicts[l.ID] = verdictPass
		}
		if err := d.result(work.Batch, verdicts); err != nil {
			t.Error(err)
		}
	}
	one := func(n int) Line { return Line{ID: fmt.Sprintf("h%d", n), Text: "好棋", Kind: "human"} }

	t.Run("sends the first at once and gathers what follows", func(t *testing.T) {
		t.Parallel()
		d, ask := open()
		first := ask(patience, one(1), Line{ID: "h1n", Text: "小魚", Kind: "name"})
		begun := time.Now()
		work := d.next(nil, 10, time.Second)
		if took := time.Since(begun); work == nil || len(work.Lines) != 2 || work.Lines[1].Kind != "name" || took >= gap {
			t.Fatal(text(work), took)
		}
		if work.Lease > chatLease.Milliseconds() || work.Lease < chatLease.Milliseconds()-500 {
			t.Error("lease", work.Lease)
		}
		sent := time.Now()
		pass(t, d, work)
		if got := <-first; got != "map[h1:pass h1n:pass] <nil>" {
			t.Error(got)
		}
		ask(patience, one(2))
		ask(patience, one(3))
		if work = d.next(nil, 10, time.Second); work == nil || len(work.Lines) != 2 || time.Since(sent) < gap-50*time.Millisecond {
			t.Error("the next batch goes too soon:", text(work), time.Since(sent))
		}
	})
	t.Run("does not wait with a full batch, and keeps a name with its remark", func(t *testing.T) {
		t.Parallel()
		d, ask := open()
		d.sent = time.Now()
		for n := range 9 {
			ask(patience, one(n))
		}
		ask(patience, one(9), Line{ID: "h9n", Text: "小魚", Kind: "name"})
		begun := time.Now()
		work := d.next(nil, 10, time.Second)
		if work == nil || len(work.Lines) != 9 || time.Since(begun) >= gap {
			t.Fatal(text(work), time.Since(begun))
		}
		if work = d.next(nil, 10, time.Second); work == nil || len(work.Lines) != 2 || work.Lines[0].ID != "h9" || work.Lines[1].ID != "h9n" {
			t.Error("the name goes alone:", text(work))
		}
	})
	t.Run("gives up in time", func(t *testing.T) {
		t.Parallel()
		d, ask := open()
		late := ask(500*time.Millisecond, one(1))
		work := d.next(nil, 10, time.Second)
		if got := <-late; !strings.Contains(got, "deadline") {
			t.Error(got)
		}
		if d.result(work.Batch, map[string]string{"h1": verdictPass}) != errNoLease {
			t.Error("a late verdict counts")
		}
		ask(400*time.Millisecond, one(2))
		if time.Sleep(500 * time.Millisecond); d.waiting() != 0 {
			t.Error("still waits for a verdict that nobody needs")
		}
	})
	t.Run("answers none when the batch gets no fitting verdicts", func(t *testing.T) {
		t.Parallel()
		d, ask := open()
		answer := ask(patience, one(1))
		for range 2 {
			work := d.next(nil, 10, time.Second)
			if d.result(work.Batch, map[string]string{"h1": verdictPass, "h2": verdictPass}) == nil {
				t.Error("a line too many was accepted")
			}
		}
		if got := <-answer; got != "map[h1:none] <nil>" {
			t.Error(got)
		}
	})
}

func TestStageOpenChatToKeepers(t *testing.T) {
	p := openPark(t, t.TempDir())
	show := &Show{ID: lounge}
	p.arena.stage.openChat(newChatDesk(p.chat))
	p.chat.gap = 0
	token := p.keeper(t, "chat")
	a, b := p.guest("203.0.113.1"), p.guest("203.0.113.2")
	count := 0
	talks := func(when string) {
		t.Helper()
		count++
		if code, problem := a.say(show.ID, "小魚", "這步好厲害"); code != 202 {
			t.Error("nobody can write", when, code, problem)
		}
		if heard := b.hears(t, show.ID); !heard.Open || heard.Note != "" || len(heard.Messages) != count {
			t.Error(when, text(heard))
		}
	}
	talks("before a checker ever came")
	if answer := p.keeps("chat/next", token, `{"wait_ms":0}`); answer.Code != 204 {
		t.Error("the checker gets a remark:", answer.Code, answer.Body)
	}
	talks("with a checker")
	if answer := p.keeps("chat/rest", token, text(map[string]any{"until": time.Now().Add(26 * time.Hour), "why": breakDay})); answer.Code != 200 {
		t.Fatal(answer.Code, answer.Body)
	}
	talks("while the checker rests")

	p.controls.startClosed("chat")
	if code, body := b.lounge(t, ""); code != 403 || !strings.Contains(body, `"open":false`) || p.arena.stage.chat.running() {
		t.Error("the pages show a chat that was never opened", code, body)
	}
}
