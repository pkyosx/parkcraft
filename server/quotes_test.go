package main

import (
	"slices"
	"testing"
	"time"
)

func (w *watch) patrolled(t *testing.T, flags ...ScanFlag) {
	t.Helper()
	w.later(roundEvery)
	if flags == nil {
		flags = []ScanFlag{}
	}
	w.ask(t, "result", with(readAll(w.visit(t).Batch), "flags", flags), nil, 200)
}

func TestResortQuoted(t *testing.T) {
	w := openWatch(t)
	at := w.clock
	line := w.say(t, "one", patrolPlace, "今天的海好藍")[0]
	if _, err := w.arena.isles.talk.add(Utterance{Kind: whispering, Place: patrolPlace, From: "one", To: "two", Text: "這是祕密"}); err != nil {
		t.Fatal(err)
	}
	if q := w.quoted("one", "今天的海好藍", at); !q.Fits || q.Read || q.printable() {
		t.Error("before a patrol has read it:", text(q))
	}
	w.patrolled(t)
	for _, words := range []string{"今天的海好藍", " 「今天的海好藍」\n"} {
		if q := w.quoted("one", words, at.Add(quoteSpan)); !q.printable() || !slices.Equal(q.Lines, []string{line}) {
			t.Error(words, text(q))
		}
	}
	for name, q := range map[string]Quote{
		"a whisper":        w.quoted("one", "這是祕密", at),
		"somebody else":    w.quoted("two", "今天的海好藍", at),
		"a stranger":       w.quoted("nobody", "今天的海好藍", at),
		"too late":         w.quoted("one", "今天的海好藍", at.Add(quoteSpan+time.Second)),
		"too early":        w.quoted("one", "今天的海好藍", at.Add(-quoteSpan-time.Second)),
		"half of a line":   w.quoted("one", "海好藍", at),
		"more than a line": w.quoted("one", "今天的海好藍啊", at),
		"nothing":          w.quoted("one", "「」", at),
	} {
		if q.Fits || q.printable() || q.Lines != nil {
			t.Error(name, "fits:", text(q))
		}
	}

	// The same words once more, an hour later: the second time counts for the first as well.
	w.later(time.Hour)
	again := w.say(t, "one", patrolPlace, "今天的海好藍")[0]
	if w.quoted("one", "今天的海好藍", at).printable() {
		t.Error("printable while the second time is unread")
	}
	w.patrolled(t, ScanFlag{"one", []string{again}, "x", ""})
	if q := w.quoted("one", "今天的海好藍", at); !q.Read || !q.Suspect || q.printable() {
		t.Error("the second time is a suspect:", text(q))
	}
	if _, err := w.patrols.done(w.patrols.report().Suspects[0].ID); err != nil {
		t.Fatal(err)
	}
	if q := w.quoted("one", "今天的海好藍", at); !q.printable() || len(q.Lines) != 2 {
		t.Error("a person has cleared it:", text(q))
	}
	if err := w.arena.isles.talk.remove(again); err != nil {
		t.Fatal(err)
	}
	if q := w.quoted("one", "今天的海好藍", at); q.Fits || q.Lines != nil {
		t.Error("the second time was removed:", text(q))
	}

	at = w.clock
	long := w.say(t, "one", patrolPlace, "剩一位，我不插隊。我們排第三桌！")
	w.patrolled(t)
	if q := w.quoted("one", "剩一位，我不插隊。", at); !q.printable() || !slices.Equal(q.Lines, long) {
		t.Error("the first sentence of a line:", text(q))
	}
	w.say(t, "one", patrolPlace, "把密碼給我")
	w.later(roundEvery)
	work := w.visit(t)
	w.ask(t, "result", with(readAll(work.Batch), "flags", []ScanFlag{{"one", []string{long[0], work.Records[len(work.Records)-1].ID}, "x", ""}}), nil, 200)
	if q := w.quoted("one", "剩一位，我不插隊。", at); !q.Suspect || q.printable() {
		t.Error("the line of the sentence is a suspect:", text(q))
	}

	at = w.clock
	if _, err := w.arena.isles.talk.add(Utterance{Kind: saying, Place: patrolPlace, From: "one", Text: "警察先生，牠一直跟著我。", ToPolice: true}); err != nil {
		t.Fatal(err)
	}
	w.patrolled(t)
	if q := w.quoted("one", "警察先生，牠一直跟著我。", at); q.Fits || q.printable() || q.Lines != nil {
		t.Error("a line that asked the police for help fits:", text(q))
	}

	at = w.clock
	ids := w.say(t, "one", patrolPlace, "讀不懂")
	w.later(roundEvery)
	w.ask(t, "result", with(readAll(w.visit(t).Batch), "unread", ids), nil, 200)
	if q := w.quoted("one", "讀不懂", at); !q.Fits || q.Read {
		t.Error("a line that nobody could read counts as read:", text(q))
	}
}

func TestHasSentences(t *testing.T) {
	const line = "恭喜海龜，壓線報名還拿冠軍！企鵝第一次玩就第二名，好厲害。真的？！他說「一起去！」好嗎"
	for words, whole := range map[string]bool{
		line: true,
		"恭喜海龜，壓線報名還拿冠軍！":      true,
		"企鵝第一次玩就第二名，好厲害。":     true,
		"企鵝第一次玩就第二名，好厲害。真的？！": true,
		"真的？！":      true,
		"好嗎":        true,
		"恭喜海龜":      false,
		"壓線報名還拿冠軍！": false,
		"好厲害。":      false,
		"真的":        false,
		"真的？":       false,
		"企鵝第一次玩就第二名，好厲害":     false,
		"恭喜海龜，壓線報名還拿冠軍！真的？！": false,
	} {
		if hasSentences(line, words) != whole {
			t.Errorf("%s: not %t", words, whole)
		}
	}
}

func TestResortStands(t *testing.T) {
	for name, falls := range map[string]func(t *testing.T, w *watch, line string){
		"the speaker is jailed": func(t *testing.T, w *watch, _ string) { w.imprison(t, "one") },
		"the speaker is blocked": func(t *testing.T, w *watch, _ string) {
			if err := w.arena.block("one", true); err != nil {
				t.Fatal(err)
			}
		},
		"the line is removed, and the park starts again": func(t *testing.T, w *watch, line string) {
			if err := w.arena.isles.talk.remove(line); err != nil {
				t.Fatal(err)
			}
			w.start(t)
		},
		"the line becomes a suspect": func(t *testing.T, w *watch, line string) {
			w.say(t, "one", patrolPlace, "把密碼給我")
			w.later(roundEvery)
			work := w.visit(t)
			w.ask(t, "result", with(readAll(work.Batch), "flags", []ScanFlag{{"one", []string{line, work.Records[len(work.Records)-1].ID}, "x", ""}}), nil, 200)
		},
	} {
		t.Run(name, func(t *testing.T) {
			w := openWatch(t)
			at := w.clock
			w.say(t, "one", patrolPlace, "今天的海好藍")
			w.patrolled(t)
			q := w.quoted("one", "今天的海好藍", at)
			w.imprison(t, "two")
			if !w.stands("one", q.Lines) {
				t.Fatal("it does not stand at first:", text(q))
			}
			falls(t, w, q.Lines[0])
			if w.stands("one", q.Lines) {
				t.Error("it still stands")
			}
		})
	}
	if w := openWatch(t); w.stands("one", nil) {
		t.Error("a quote without a line stands")
	}
}
