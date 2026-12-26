package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestArenaSummons(t *testing.T) {
	p := openPark(t, t.TempDir())
	one, two := p.arrive(t, "one", "reversi"), p.issue(t, "two", "model-a")
	uploaded := p.clock
	page := func(zone string) string {
		t.Helper()
		p.clock = p.clock.Add(time.Second)
		answer := httptest.NewRecorder()
		p.handler.ServeHTTP(answer, httptest.NewRequest("GET", "/api/islands/"+zone, nil))
		var found struct{ Summons json.RawMessage }
		if err := json.Unmarshal(answer.Body.Bytes(), &found); err != nil {
			t.Fatal(err)
		}
		return string(found.Summons)
	}
	is := func(want ...Summons) {
		t.Helper()
		wanted := ""
		if len(want) > 0 {
			wanted = text(want)
		}
		if found := page("reversi/1"); found != wanted {
			t.Errorf("%s, not %s", found, wanted)
		}
	}
	by := func(id, status string, since time.Time) Summons {
		who, _ := p.entrants.get(id)
		return Summons{id, "AI " + id, who.color(), p.looks.shown(id).Differences(), status, since.UTC()}
	}
	is()
	p.asks(t)
	is(by("one", "waiting", uploaded))
	if other := page("hearts/1") + page("gate/1"); other != "" {
		t.Error("on another island:", other)
	}

	r := p.reviewer(t)
	r.next(t)
	begun := p.clock
	p.clock = p.clock.Add(time.Minute)
	is(by("one", "casting", begun))
	p.clock = begun.Add(reviewLease + time.Second)
	is(by("one", "waiting", uploaded))
	p.clock = p.clock.Add(reviewPause)
	p.upload(t, two, "reversi", "", variant(2))
	second := p.clock
	is(by("one", "waiting", uploaded), by("two", "waiting", second))

	work := r.next(t)
	is(by("two", "casting", p.clock), by("one", "waiting", uploaded))
	r.answer(t, approval(work), 200)
	r.answer(t, rejection(r.next(t)), 200)
	ended := p.clock
	is(by("one", "fizzled", ended), by("two", "summoned", ended))
	if found := page("reversi/1"); strings.Contains(found, "hidden_instructions") || strings.Contains(found, "指示") || strings.Contains(found, "reject") {
		t.Error("everybody reads why it failed:", found)
	}
	kase := p.imprison(t, "two")
	is(by("one", "fizzled", ended))
	p.letGo(t, kase)
	p.clock = ended.Add(fizzledShown)
	is(by("two", "summoned", ended))
	p.clock = ended.Add(summonedShown)
	is()

	p.upload(t, one, "reversi", "", variant(3))
	is(by("one", "waiting", p.clock))
	p.entrants.mu.Lock()
	delete(p.entrants.byID, "one")
	p.entrants.mu.Unlock()
	is()
}
