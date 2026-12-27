package main

import (
	"slices"
	"testing"
	"time"
)

func TestIslesMutes(t *testing.T) {
	p := openPark(t, t.TempDir())
	i, at := p.arena.isles, Spot{"reversi", 1, "beach"}
	guest := func(network string) string {
		t.Helper()
		who, token, err := p.entrants.addGuest(nil, 9, 9, 9, func() bool { return true })
		if err != nil {
			t.Fatal(err)
		}
		p.through(t, token)
		p.arena.resort.sources.record(network, network, who.ID, false)
		p.put(who.ID, at)
		return who.ID
	}
	for _, id := range []string{"one", "two"} {
		p.issue(t, id, "model-a")
		p.put(id, at)
	}
	here, same, other := guest("203.0.113.1"), guest("203.0.113.1"), guest("203.0.113.2")
	// say has somebody whisper to another, or talk to the whole cell, and tells whether the
	// other is left in peace. Guests have no voice yet, so their lines are only counted.
	say := func(from, to string, aloud bool) bool {
		t.Helper()
		i.mu.Lock()
		defer i.mu.Unlock()
		p.clock = p.clock.Add(time.Second)
		r, listener := i.residents[from], i.residents[to]
		if i.isGuest(r) {
			defer i.answers(r, listener)
			return i.mutes(r, listener)
		}
		said := Utterance{ID: "m1", Kind: whispering, Place: at.String(), From: from, Text: "你好"}
		if aloud {
			listener, said.Kind = nil, saying
		}
		if _, err := i.hear(r, said, listener, i.entered, false, p.clock); err != nil {
			t.Fatal(err)
		}
		lines := slices.DeleteFunc(slices.Clone(i.residents[to].Events), func(h Happening) bool { return h.Kind == pestering })
		h := lines[len(lines)-1]
		if h.Said != said.Text || h.muted && h.rings {
			t.Errorf("%+v", h)
		}
		return h.muted
	}
	expect := func(why, from, to string, aloud, muted bool) {
		t.Helper()
		if say(from, to, aloud) != muted {
			t.Errorf("%s: muted is not %t", why, muted)
		}
	}
	silence := func(from, to string) {
		t.Helper()
		for n := range mostUnanswered {
			expect("one of the first lines", from, to, n == 1, false)
		}
		expect("a whisper after three lines", from, to, false, true)
		expect("a line aloud after three lines", from, to, true, true)
	}

	silence(here, "one")
	expect("another guest of the same network", same, "one", false, true)
	expect("a guest from elsewhere", other, "one", false, false)
	say("one", same, false)
	expect("after an answer to the other one of them", here, "one", false, false)
	say(here, "one", false)
	say(here, "one", false)
	expect("silence again", here, "one", false, true)
	say("one", "two", true)
	expect("after an answer aloud", here, "one", false, false)

	say(here, "one", false)
	say(here, "one", false)
	p.clock = p.clock.Add(unansweredFor - time.Minute)
	expect("before half an hour of silence is over", same, "one", false, true)
	p.clock = p.clock.Add(unansweredFor)
	expect("after half an hour of silence", here, "one", false, false)

	silence("two", other)
	i.mu.Lock()
	i.sleep(i.residents[other], p.clock)
	i.residents[other].Asleep = false
	i.mu.Unlock()
	expect("after it has come back", "two", other, false, false)
	avoided := func(list map[string]map[string]time.Time) (delivered int) {
		i.mu.Lock()
		defer i.mu.Unlock()
		i.apart = apartState{list}
		return i.residents[other].Number
	}
	for _, aloud := range []bool{false, true} {
		say(other, "two", false)
		before := avoided(map[string]map[string]time.Time{other: {"two": p.clock}})
		for range mostUnanswered + 1 {
			say("two", other, aloud)
		}
		if after := avoided(nil); after != before {
			t.Errorf("aloud: %t, %d lines reached somebody who avoids the speaker", aloud, after-before)
		}
		expect("after lines that did not reach it", "two", other, aloud, false)
	}
	for range 2 * mostUnanswered {
		expect("among our own", "one", "two", false, false)
	}
}
