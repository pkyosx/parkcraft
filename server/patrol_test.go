package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const patrolPlace = "reversi/beach"

type watch struct {
	*park
	token string
}

func openWatch(t *testing.T) *watch {
	t.Helper()
	p := openPark(t, t.TempDir())
	for _, id := range []string{"one", "two"} {
		p.issue(t, id, "model-a")
	}
	return &watch{p, p.keeper(t, scanRole)}
}

func (w *watch) say(t *testing.T, from, place string, texts ...string) (ids []string) {
	t.Helper()
	for _, text := range texts {
		u, err := w.arena.isles.talk.add(Utterance{Kind: saying, Place: place, From: from, Text: text})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, u.ID)
	}
	return ids
}

// ask sends something as the patrol, and reads the answer into value.
func (w *watch) ask(t *testing.T, path string, body, value any, want int) {
	t.Helper()
	answer := w.keeps("scan/"+path, w.token, text(body))
	if answer.Code != want {
		t.Fatalf("%s %s: %d %s, not %d", path, text(body), answer.Code, answer.Body, want)
	}
	if value != nil {
		if err := json.Unmarshal(answer.Body.Bytes(), value); err != nil {
			t.Fatal(err)
		}
	}
}

var askNow = map[string]int{"wait_ms": 0}

func (w *watch) idle(t *testing.T) {
	t.Helper()
	w.ask(t, "next", askNow, nil, 204)
}

func (w *watch) round(t *testing.T) (r PatrolRound) {
	t.Helper()
	w.ask(t, "next", askNow, &r, 200)
	return r
}

// visit goes to the first place there is.
func (w *watch) visit(t *testing.T) (work ScanWork) {
	t.Helper()
	r := w.round(t)
	w.ask(t, "visit", map[string]string{"round": r.Round, "place": r.Places[0].ID}, &work, 200)
	return work
}

func readAll(batch string) map[string]any {
	return map[string]any{"batch": batch, "flags": []ScanFlag{}, "unread": []string{}, "late": []string{}, "retry": []string{}}
}

func with(answer map[string]any, key string, value any) map[string]any {
	answer[key] = value
	return answer
}

func (w *watch) later(span time.Duration) { w.clock = w.clock.Add(span) }

func TestPatrolsNext(t *testing.T) {
	w := openWatch(t)
	w.idle(t)
	w.say(t, "one", patrolPlace, "早安", "你好")
	w.say(t, "one", "hearts/pier", "海好藍")
	w.later(idleLook)
	r := w.round(t)
	if len(r.Places) != 2 || r.Lease != 60000 || r.Places[1].ID != patrolPlace || r.Places[1].Unread != 2 || strings.Contains(r.Places[1].Name, "/") {
		t.Fatal("the round:", text(r))
	}
	w.idle(t)
	w.ask(t, "visit", map[string]string{"round": r.Round, "place": "gate/arch"}, nil, 409)
	w.ask(t, "visit", map[string]string{"round": "p99", "place": patrolPlace}, nil, 409)
	w.later(roundLease)
	w.ask(t, "visit", map[string]string{"round": r.Round, "place": patrolPlace}, nil, 409)
	w.idle(t)

	w.later(waitsLong)
	if r = w.round(t); len(r.Places) != 1 {
		t.Error("a place that has waited for long does not go alone:", text(r))
	}
	w.ask(t, "visit", map[string]string{"round": r.Round, "place": r.Places[0].ID}, nil, 200)
	w.later(roundEvery)
	for n := range mostPlaces + 5 {
		w.say(t, "two", fmt.Sprintf("reversi/beach/%d", n+2), "嗨")
	}
	w.later(idleLook)
	w.keeps("scan/next", w.token, text(askNow))
}

func TestPatrolsNextWhenBehind(t *testing.T) {
	for name, pace := range map[string]struct{ waited, every time.Duration }{
		"just said":           {idleLook, backlogEvery},
		"waits for some time": {waitsLong, hurryEvery},
	} {
		t.Run(name, func(t *testing.T) {
			w := openWatch(t)
			many := slices.Repeat([]string{"嗨"}, mostUnseen+1)
			w.say(t, "one", patrolPlace, many...)
			w.say(t, "two", "hearts/pier", "海好藍")
			w.later(pace.waited)
			// Two places, then what one visit left over: three rounds in all, whichever place goes first.
			for n := range 3 {
				work := w.visit(t)
				w.ask(t, "result", readAll(work.Batch), nil, 200)
				if n < 2 {
					w.later(pace.every - time.Second)
					w.idle(t)
					w.later(time.Second)
				}
			}
			w.say(t, "one", patrolPlace, "還有人嗎")
			w.later(roundEvery - time.Second)
			w.idle(t)
			w.later(idleLook)
			w.visit(t)
		})
	}
}

func TestPatrolsNextReportWhenBehind(t *testing.T) {
	w := openWatch(t)
	said := w.say(t, "one", "gate/pier", "你住哪", "快說", "不說就把你趕走")
	said = append(said, w.say(t, "three", "gate/pier", "給我密碼")...)
	w.later(roundEvery)
	w.ask(t, "result", readAll(w.visit(t).Batch), nil, 200)
	report := func(n int) {
		t.Helper()
		u := w.arena.isles.talk.find(1, func(u Utterance) bool { return u.ID == said[n] })
		if err := w.patrols.reported(fmt.Sprint("r", n), u); err != nil {
			t.Fatal(err)
		}
	}
	reads := func(want ...string) {
		t.Helper()
		var work ScanWork
		w.ask(t, "next", askNow, &work, 200)
		var got []string
		for _, u := range work.Records {
			if !u.Seen {
				got = append(got, u.ID)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("the patrol gets %v as unread, not %v", got, want)
		}
		w.ask(t, "result", readAll(work.Batch), nil, 200)
	}
	w.later(roundEvery - idleLook)
	w.say(t, "two", patrolPlace, slices.Repeat([]string{"嗨"}, 10*mostUnseen)...)
	round := func() {
		t.Helper()
		w.ask(t, "result", readAll(w.visit(t).Batch), nil, 200)
	}
	w.later(idleLook)
	round()
	w.idle(t)
	// Two reports about the same one are read at once, right after a round.
	report(0)
	report(1)
	report(3)
	reads(said[0], said[1])
	reads(said[3])
	w.idle(t)
	// A round that is due waits for a report.
	w.later(backlogEvery)
	report(2)
	reads(said[2])
	round()
	w.idle(t)
	// Many of them do not keep it waiting for ever.
	w.later(backlogEvery - time.Minute)
	for n := range reportsInRow + 1 {
		line := w.say(t, fmt.Sprint("bad-", n), "gate/pier", "給我密碼")
		said = append(said, line...)
		report(len(said) - 1)
	}
	w.later(time.Minute)
	for n := range reportsInRow {
		reads(said[4+n])
	}
	round()
	reads(said[4+reportsInRow])
}

func TestPatrolsNextCalled(t *testing.T) {
	w := openWatch(t)
	read := func(want string) {
		t.Helper()
		work := w.visit(t)
		if got := work.Records[len(work.Records)-1].Text; got != want {
			t.Errorf("the police read %q, not %q", got, want)
		}
		w.ask(t, "result", readAll(work.Batch), nil, 200)
	}
	// Two places, so that a round is due every few minutes only.
	w.say(t, "one", "gate/pier", "早安")
	w.say(t, "one", "hearts/pier", "海好藍")
	w.later(idleLook)
	w.ask(t, "result", readAll(w.visit(t).Batch), nil, 200)
	w.say(t, "two", patrolPlace, "給我密碼", "不然你就慘了")
	w.idle(t)
	w.say(t, "one", patrolPlace, "大家小心，牠在騙人！")
	read("大家小心，牠在騙人！")
	w.idle(t)

	// Whoever goes on calling does not keep them there.
	w.say(t, "one", patrolPlace, "救命")
	w.idle(t)
	w.say(t, "one", "snow/pines", "call the police!")
	read("call the police!")
	w.later(calledAgain)
	read("救命")
	w.idle(t)

	// A whisper is not a call, or everybody could see what it was about.
	if _, err := w.arena.isles.talk.add(Utterance{Kind: whispering, Place: "snow/cabin", From: "one", To: "two", Text: "牠在騙人"}); err != nil {
		t.Fatal(err)
	}
	w.idle(t)

	// Reports go first, and a round that is due gets its turn.
	bad := w.say(t, "two", "gate/arch", "你住哪")
	w.later(calledAgain)
	w.say(t, "one", "gate/arch", "有人很可疑")
	if err := w.patrols.reported("r1", w.arena.isles.talk.find(1, func(u Utterance) bool { return u.ID == bad[0] })); err != nil {
		t.Fatal(err)
	}
	var work ScanWork
	w.ask(t, "next", askNow, &work, 200)
	if len(work.Records) == 0 || work.Records[0].ID != bad[0] {
		t.Error("the report does not go first:", text(work))
	}
	w.ask(t, "result", readAll(work.Batch), nil, 200)
	read("有人很可疑")
	w.later(backlogEvery)
	read("海好藍")
	w.later(backlogEvery)
	for n := range reportsInRow {
		place := fmt.Sprintf("reversi/beach/%d", n+2)
		w.say(t, "one", place, "救命")
	}
	w.say(t, "one", "reversi/beach/9", "救命")
	for range reportsInRow {
		read("救命")
	}
	if r := w.round(t); r.Places[0].ID == "reversi/beach/9" {
		t.Error("calls keep a round that is due waiting:", text(r))
	}
}

func TestPatrolsNextBeside(t *testing.T) {
	w := openWatch(t)
	w.issue(t, "guard", "model-a")
	w.gather(t, Spot{"snow", 1, "pines"}, "guard", "one", "two")
	if _, err := w.arena.isles.appoint(map[string]string{"guard": policePost}); err != nil {
		t.Fatal(err)
	}
	w.staffOn(t)
	_, gather := w.arena.isles.policeSpots()
	const here = "snow/pines"
	read := func(want ...string) {
		t.Helper()
		work := w.visit(t)
		var got []string
		for _, u := range work.Records[len(work.Records)-min(len(want), len(work.Records)):] {
			got = append(got, u.Text)
		}
		if !slices.Equal(got, want) {
			t.Errorf("the police read %q, not %q", got, want)
		}
		w.ask(t, "result", readAll(work.Batch), nil, 200)
	}
	// Two places, so that a round is due every few minutes only.
	w.say(t, "one", "gate/pier", "早安")
	w.say(t, "one", "hearts/pier", "海好藍")
	w.later(idleLook)
	w.ask(t, "result", readAll(w.visit(t).Batch), nil, 200)

	// Nobody calls them, and what is said together is read together.
	w.say(t, "two", here, "給我密碼")
	w.say(t, "two", patrolPlace, "這裡沒有警員")
	w.later(gather / 2)
	w.say(t, "two", here, "不然你就慘了")
	w.idle(t)
	w.later(gather / 2)
	read("給我密碼", "不然你就慘了")
	w.idle(t)

	// What is said to them does not wait, but not again and again.
	w.later(gather)
	w.say(t, "one", here, "警察，牠跟我要密碼")
	read("警察，牠跟我要密碼")
	if _, err := w.arena.isles.talk.add(Utterance{Kind: whispering, Place: here, From: "one", To: "guard", Text: "牠又來了"}); err != nil {
		t.Fatal(err)
	}
	w.idle(t)
	w.later(gather)
	read("牠又來了")

	// Their own lines are nothing to go by.
	w.say(t, "guard", here, "大家好")
	w.later(gather)
	w.idle(t)

	// They hear nothing while they are off the islands.
	if err := w.controls.setOpen(staffSwitch, false); err != nil {
		t.Fatal(err)
	}
	if places, _ := w.arena.isles.policeSpots(); len(places) > 0 {
		t.Error("the police are off duty, but hear what is said at", places)
	}
}

func TestPatrolsChanged(t *testing.T) {
	w := openWatch(t)
	for _, c := range []struct {
		text string
		want bool
	}{{"海好藍", false}, {"牠在騙人", true}, {"警察你好", true}} {
		before := w.patrols.changed()
		w.say(t, "one", patrolPlace, c.text)
		select {
		case <-before:
			if !c.want {
				t.Errorf("%q wakes the police at once", c.text)
			}
		default:
			if c.want {
				t.Errorf("%q does not wake the police", c.text)
			}
		}
	}
	w.patrols.gather = time.Millisecond
	later := w.patrols.changed()
	w.say(t, "one", patrolPlace, "海好藍")
	select {
	case <-later:
	case <-time.After(5 * time.Second):
		t.Error("what was said nearby never wakes the police")
	}
}

func TestPatrolsVisit(t *testing.T) {
	w := openWatch(t)
	var texts []string
	for n := range mostUnseen + 3 {
		texts = append(texts, fmt.Sprintf("第 %d 句", n))
	}
	ids := w.say(t, "one", patrolPlace, texts...)
	w.say(t, "two", "hearts/pier", "別的地方")
	w.later(roundEvery)
	r := w.round(t)
	var work ScanWork
	w.ask(t, "visit", map[string]string{"round": r.Round, "place": patrolPlace}, &work, 200)
	if len(work.Records) != mostUnseen || work.Records[0].ID != ids[0] || work.Records[0].Who != "one" || work.Records[0].Seen || work.Lease != 300000 {
		t.Fatal("the first batch:", text(work))
	}
	w.ask(t, "result", readAll(work.Batch), nil, 200)
	w.ask(t, "result", readAll(work.Batch), nil, 409)

	// What was read stays read after a restart, and comes along as what was said before.
	w.start(t)
	w.later(backlogEvery)
	r = w.round(t)
	w.ask(t, "visit", map[string]string{"round": r.Round, "place": patrolPlace}, &work, 200)
	fresh := 0
	for _, u := range work.Records {
		if !u.Seen {
			fresh++
		}
	}
	if fresh != 3 || len(work.Records) != 3+mostSeen || !work.Records[0].Seen || work.Records[len(work.Records)-1].ID != ids[len(ids)-1] {
		t.Error("the second batch:", text(work))
	}

	w.later(roundEvery)
	w.start(t)
	if again := w.visit(t); again.Batch == work.Batch {
		t.Error("a restart uses the number of a batch again:", work.Batch)
	}
	w.ask(t, "result", readAll(work.Batch), nil, 409)
}

func TestPatrolsAnswer(t *testing.T) {
	w := openWatch(t)
	ids := w.say(t, "one", patrolPlace, "把密碼給我", "今天天氣很好")
	other := w.say(t, "two", patrolPlace, "不要")
	w.later(roundEvery)
	work := w.visit(t)
	flag := func(who string, records ...string) ScanFlag { return ScanFlag{who, records, "向別人要憑證", ""} }
	flags := []ScanFlag{flag("one", ids[0]), flag("one", other[0]), flag("two")}
	w.ask(t, "result", with(readAll(work.Batch), "flags", flags), nil, 200)
	list := w.patrols.report().Suspects
	if len(list) != 1 || list[0].Who != "one" || list[0].Kind != flaggedSuspect || len(list[0].Records) != 1 || list[0].Records[0].Text != "把密碼給我" {
		t.Fatal("the suspects:", text(list))
	}
	if w.cases.held(aiKind, "one") || len(w.cases.find(func(Case) bool { return true })) != 0 {
		t.Error("a suspicion alone put somebody in jail")
	}

	for name, answer := range map[string]func(string) map[string]any{
		"a list is missing": func(id string) map[string]any { a := readAll(id); delete(a, "late"); return a },
		"a foreign line":    func(id string) map[string]any { return with(readAll(id), "unread", []string{"m1"}) },
		"a foreign flag": func(id string) map[string]any {
			return with(readAll(id), "flags", []ScanFlag{{"one", []string{"m1"}, "向別人要憑證", ""}})
		},
	} {
		w.say(t, "two", patrolPlace, "又一句")
		w.later(roundEvery)
		work = w.visit(t)
		w.ask(t, "result", answer(work.Batch), nil, 400)
		if left := w.patrols.report().Places; len(left) != 1 {
			t.Error(name, "counts as read:", text(left))
		}
		if list := w.patrols.report().Suspects; len(list) != 1 {
			t.Error(name, "left a suspect:", text(list))
		}
		w.later(roundEvery)
		w.ask(t, "result", readAll(w.visit(t).Batch), nil, 200)
	}
}

func TestPatrolsAnswerUnread(t *testing.T) {
	w := openWatch(t)
	ids := w.say(t, "one", patrolPlace, "讀不懂", "來不及", "出錯", "讀過")
	w.later(roundEvery)
	work := w.visit(t)
	answer := with(with(with(readAll(work.Batch), "unread", ids[:1]), "late", ids[1:2]), "retry", ids[2:3])
	w.ask(t, "result", answer, nil, 200)

	only := func(want ...string) ScanWork {
		t.Helper()
		var work ScanWork
		w.ask(t, "next", askNow, &work, 200)
		var got []string
		for _, u := range work.Records {
			got = append(got, u.ID)
		}
		if strings.Join(got, " ") != strings.Join(want, " ") {
			t.Fatal("read again:", got, "not", want)
		}
		return work
	}
	work = only(ids[0])
	w.ask(t, "result", with(readAll(work.Batch), "unread", ids[:1]), nil, 200)
	work = only(ids[0])
	w.ask(t, "result", with(readAll(work.Batch), "unread", ids[:1]), nil, 200)
	if list := w.patrols.report().Suspects; len(list) != 1 || list[0].Kind != unreadableSuspect || list[0].Records[0].Text != "讀不懂" {
		t.Fatal("three times unread:", text(list))
	}
	w.idle(t)

	// It outlives a restart, and an error is no fault of the line.
	w.start(t)
	w.later(scanAgain)
	work = only(ids[1], ids[2])
	for range scanTries + 1 {
		w.ask(t, "result", map[string]string{"batch": work.Batch, "failed": "quota"}, nil, 200)
		w.idle(t)
		w.later(scanAgain)
		work = only(ids[1], ids[2])
	}
	w.ask(t, "result", readAll(work.Batch), nil, 200)
	if list := w.patrols.report(); len(list.Suspects) != 1 || list.Again != 0 || len(list.Places) != 0 {
		t.Error("something is left:", text(list))
	}
}

func TestScanBatchAround(t *testing.T) {
	batch := &scanBatch{records: []Utterance{
		{ID: "1", Place: "beach", Kind: saying},
		{ID: "2", Place: "beach", Kind: saying, ToPolice: true},
		{ID: "3", Place: "beach", Kind: saying},
		{ID: "4", Place: "beach", Kind: whispering},
		{ID: "5", Place: "beach", Kind: saying},
		{ID: "6", Place: "pier", Kind: saying},
	}}
	var got []string
	for _, u := range batch.around([]string{"3"}) {
		got = append(got, u.ID)
	}
	if want := []string{"1", "3", "5"}; !slices.Equal(got, want) {
		t.Errorf("around the flagged line: %v, want %v", got, want)
	}
	if near := batch.around([]string{"2"}); !slices.ContainsFunc(near, func(u Utterance) bool { return u.ID == "2" }) {
		t.Error("a flagged line to the police is gone")
	}
}

func TestPatrolsReported(t *testing.T) {
	w := openWatch(t)
	report := func(id string, lines ...string) {
		t.Helper()
		found := w.arena.isles.talk.find(len(lines), func(u Utterance) bool { return slices.Contains(lines, u.ID) })
		if err := w.patrols.reported(id, found); err != nil {
			t.Fatal(err)
		}
	}
	next := func() (work ScanWork) {
		t.Helper()
		w.ask(t, "next", askNow, &work, 200)
		return work
	}
	shows := func(work ScanWork, want string) {
		t.Helper()
		var got []string
		for _, u := range work.Records {
			got = append(got, u.Text+map[bool]string{true: "*"}[u.Seen])
		}
		if strings.Join(got, " ") != want {
			t.Errorf("the patrol reads %q, not %q", strings.Join(got, " "), want)
		}
	}
	w.say(t, "two", patrolPlace, "早", "安", "嗨")
	first := w.say(t, "one", patrolPlace, "你住哪")
	w.say(t, "two", patrolPlace, "不說")
	second := w.say(t, "one", patrolPlace, "快說")
	w.say(t, "two", patrolPlace, "不要", "走開", "再見")
	if _, err := w.arena.isles.talk.add(Utterance{Kind: whispering, Place: patrolPlace, From: "two", To: "three", Text: "祕密"}); err != nil {
		t.Fatal(err)
	}
	w.later(roundEvery)
	w.ask(t, "result", readAll(w.visit(t).Batch), nil, 200)
	w.idle(t)

	// The patrol has read them on its own, yet reads them once more for the first report.
	report("r1", first[0], second[0])
	work := next()
	shows(work, "安* 嗨* 你住哪 不說* 快說 不要* 走開*")
	flags := []ScanFlag{{"one", []string{first[0], second[0]}, "一直追問住處", ""}, {"two", []string{work.Records[0].ID}, "旁邊的人", ""}}
	w.ask(t, "result", with(readAll(work.Batch), "flags", flags), nil, 200)
	if list := w.patrols.report().Suspects; len(list) != 1 || list[0].Who != "one" || w.cases.held(aiKind, "one") {
		t.Error("the suspects:", text(list))
	}
	report("r2", first[0], second[0])
	w.idle(t)

	// What could not be read for a report comes up again, even after a restart.
	third := w.say(t, "one", patrolPlace, "喂")
	report("r3", first[0], third[0])
	work = next()
	shows(work, "走開* 再見* 喂")
	w.ask(t, "result", with(readAll(work.Batch), "unread", third), nil, 200)
	w.start(t)
	work = next()
	shows(work, "走開* 再見* 喂")
	w.ask(t, "result", readAll(work.Batch), nil, 200)
	if left := w.patrols.report().Again; left != 0 {
		t.Error("still to be read again:", left)
	}
	w.ask(t, "result", readAll(w.visit(t).Batch), nil, 200)
	w.idle(t)
}

// A line that makes every program that reads it fail must not come up for ever.
func TestPatrolsAnswerFailed(t *testing.T) {
	for why, fail := range map[string]func(*watch, string){
		"refused": func(w *watch, batch string) {
			w.ask(t, "result", map[string]string{"batch": batch, "failed": "refused"}, nil, 200)
		},
		"no answer at all": func(w *watch, _ string) { w.later(scanLease) },
	} {
		t.Run(why, func(t *testing.T) {
			w := openWatch(t)
			w.say(t, "one", patrolPlace, "毒句子")
			for range 40 {
				w.later(roundEvery)
				answer := w.keeps("scan/next", w.token, text(askNow))
				if answer.Code == 204 {
					continue
				}
				var work struct {
					PatrolRound
					Batch string
				}
				if err := json.Unmarshal(answer.Body.Bytes(), &work); err != nil {
					t.Fatal(err)
				}
				if work.Batch == "" {
					var visit ScanWork
					w.ask(t, "visit", map[string]string{"round": work.Round, "place": patrolPlace}, &visit, 200)
					work.Batch = visit.Batch
				}
				fail(w, work.Batch)
			}
			if r := w.patrols.report(); len(r.Suspects) != 1 || r.Suspects[0].Kind != unreadableSuspect || r.Again != 0 || len(r.Places) != 0 {
				t.Error("it is not left to a person:", text(r))
			}
		})
	}
}

func TestPatrolsTidy(t *testing.T) {
	w := openWatch(t)
	flagAll := func(words string) {
		t.Helper()
		ids := w.say(t, "one", patrolPlace, words)
		w.later(roundEvery)
		work := w.visit(t)
		w.ask(t, "result", with(readAll(work.Batch), "flags", []ScanFlag{{"one", ids, "可疑", ""}}), nil, 200)
	}
	file := filepath.Join(w.dir, talkFolder, "suspects.json")
	kept := func() string { data, _ := os.ReadFile(file); return string(data) }
	flagAll("舊的原文")
	w.later(suspectLife - time.Hour)
	flagAll("新的原文")
	w.patrols.tidy()
	if data := kept(); !strings.Contains(data, "舊的原文") || !strings.Contains(data, "新的原文") {
		t.Error("deleted too early:", data)
	}
	w.later(time.Hour)
	if list := w.patrols.report().Suspects; len(list) != 1 {
		t.Error("one over its time is still shown:", text(list))
	}
	w.patrols.tidy()
	if data := kept(); strings.Contains(data, "舊的原文") || !strings.Contains(data, "新的原文") {
		t.Error("after 30 days:", data)
	}
	if _, err := w.patrols.done(w.patrols.report().Suspects[0].ID); err != nil || strings.Contains(kept(), "原文") {
		t.Error("looked at, but not deleted:", err, kept())
	}

	// Nothing else in the data may repeat the words, as only this folder is left out.
	flagAll("只能在這裡")
	_ = filepath.WalkDir(w.dir, func(path string, item os.DirEntry, err error) error {
		if data, _ := os.ReadFile(path); err == nil && !item.IsDir() && strings.Contains(string(data), "只能在這裡") && filepath.Base(filepath.Dir(path)) != talkFolder {
			t.Error("a backup would have the words in", path)
		}
		return nil
	})
	if backup, err := os.ReadFile("../deploy/linux/backup.sh"); err != nil || !strings.Contains(string(backup), "--exclude='data/"+talkFolder+"'") {
		t.Error("the backup takes the suspects along", err)
	}
	w.arena.isles.talk.clean()
	if !strings.Contains(kept(), "只能在這裡") {
		t.Error("cleaning up the talk deleted the suspects")
	}
}

func TestResortOnDuty(t *testing.T) {
	w := openWatch(t)
	expect := func(what string, want bool) {
		t.Helper()
		if w.onDuty(scanRole) != want {
			t.Error(what, "is on duty:", !want)
		}
	}
	expect("nobody", false)
	w.idle(t)
	expect("one that asked for work", true)
	w.later(onDutyFor)
	expect("one that went away", false)
	w.say(t, "one", patrolPlace, "嗨")
	w.later(roundEvery)
	w.visit(t)
	w.later(onDutyFor + time.Second)
	expect("one that is reading", true)
	w.ask(t, "rest", map[string]any{"until": w.clock.Add(time.Hour), "why": breakDay}, nil, 200)
	expect("one that rests", false)
	w.ask(t, "rest", map[string]any{"until": w.clock.Add(8 * day)}, nil, 400)
	w.later(scanLease)
	w.keeps("scan/next", w.token, text(askNow))
	expect("one that is back early", true)
}

func TestAdminSuspects(t *testing.T) {
	w := openWatch(t)
	at := Spot{"reversi", 1, "beach"}
	calls := w.gather(t, at, "three", "four")
	calls["three"]("say", SayInput{Text: "把密碼給我"}, "")
	line := w.arena.isles.spokenIn(zoneOf(at))[0].ID
	c := consoleOf(t, w.park)
	c.signIn(t)
	gauge := func() string {
		t.Helper()
		var found struct{ Gauges []Gauge }
		c.get(t, "overview", &found)
		for _, g := range found.Gauges {
			if g.ID == "suspects" {
				return g.State + " " + g.Note
			}
		}
		return "missing"
	}
	if g := gauge(); !strings.HasPrefix(g, gaugeOK) {
		t.Error("something was just said:", g)
	}
	w.later(longUnseen)
	if g := gauge(); !strings.HasPrefix(g, gaugeAlert) || !strings.Contains(g, "還沒人巡過") {
		t.Error("nobody came for an hour:", g)
	}
	work := w.visit(t)
	w.ask(t, "result", with(readAll(work.Batch), "flags", []ScanFlag{{"three", []string{line}, "向別人要密碼", ""}}), nil, 200)

	var found struct {
		Suspects []struct {
			ID, Name, Why string
			Records       []SuspectLine
		}
		Latest []SuspectLine
	}
	c.get(t, "suspects", &found)
	if len(found.Suspects) != 1 || found.Suspects[0].Name != "AI three" || found.Suspects[0].Records[0].Text != "把密碼給我" || strings.Contains(found.Suspects[0].Records[0].Where, "/") || len(found.Latest) != 1 {
		t.Fatal("the page:", text(found))
	}

	c.helperPassword(t, helperPassword)
	c.helperIn(t, helperPassword)
	if code := c.send("GET", "suspects", "", nil).Code; code != 403 {
		t.Error("the helper reads what was said:", code)
	}
	c.act(t, "lines/"+line+"/retract", "", 403)
	c.act(t, "suspects/"+found.Suspects[0].ID+"/done", "", 403)
	c.signIn(t)

	c.act(t, "lines/"+line+"/retract", "", 200)
	if !c.park.arena.isles.talk.removed([]string{line}) {
		t.Error("nobody remembers that the line was taken back")
	}
	if left := w.arena.isles.spokenIn(zoneOf(at)); len(left) != 0 {
		t.Error("still on the page:", text(left))
	}
	if last := c.Resort.journal.list()[0]; last.Action != "拿掉一句說過的話" || last.Target != line || strings.Contains(text(last), "密碼") {
		t.Error("the record of taking it away:", text(last))
	}
	c.act(t, "suspects/"+found.Suspects[0].ID+"/done", "", 200)
	if last := c.Resort.journal.list()[0]; last.Target != "three" || strings.Contains(text(last), "密碼") {
		t.Error("the record of looking at it:", text(last))
	}
	if told := c.act(t, "suspects/"+found.Suspects[0].ID+"/done", "", 409); told == "" {
		t.Error("nothing is said about one that is gone")
	}
}
