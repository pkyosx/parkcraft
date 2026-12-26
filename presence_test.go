package main

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

func TestIslesEverybody(t *testing.T) {
	p := openPark(t, t.TempDir())
	i := p.arena.isles
	at := Spot{"reversi", 1, "beach"}
	for _, id := range []string{"stands", "sits", "walks", "sails", "plays", "sleeps", "gone", "blocked", "jailed", "police", "visits"} {
		p.issue(t, id, "model-a")
		p.put(id, at)
	}
	tester, err := p.entrants.issue(IssueInput{ID: "test", Name: "AI test", Model: "none", Effort: "low", Kind: testerKind})
	if err != nil || tester.Token == "" {
		t.Fatal(err)
	}
	// From outside, and not through the exam at the door yet, so it goes to sleep.
	p.guestsOn(t)
	p.entrants.byID["visits"].Kind = guestKind
	p.limit(t, func(m *Capacity) { m.Testers = 1 })
	p.put("test", at)
	if err := p.controls.setOpen(staffSwitch, true); err != nil {
		t.Fatal(err)
	}
	if _, err := i.appoint(map[string]string{"police": "police"}); err != nil {
		t.Fatal(err)
	}
	i.mu.Lock()
	next := []Stride{{Spot: Spot{"reversi", 1, "pier"}, At: p.clock.Add(time.Minute)}}
	p.resident("sits").Sits = true
	p.resident("walks").Walk = next
	p.resident("sails").Walk, p.resident("sails").Aboard = next, boat
	p.resident("plays").Match, p.resident("plays").Playing, p.resident("plays").Table = "s1", true, 3
	for id, fades := range map[string]time.Duration{"sleeps": time.Minute, "gone": -time.Minute} {
		p.resident(id).Asleep, p.resident(id).Fades = true, p.clock.Add(fades)
	}
	i.mu.Unlock()
	if err := p.arena.block("blocked", true); err != nil {
		t.Fatal(err)
	}
	p.imprison(t, "jailed")
	p.clock = p.clock.Add(time.Second)
	// Whoever is in jail goes out of sight within a second, not at once.
	i.mu.Lock()
	i.tick(p.clock)
	i.mu.Unlock()

	var park struct{ Who []json.RawMessage }
	p.fetch("/api/islands", &park)
	found := map[string]string{}
	for _, raw := range park.Who {
		var w Whereabouts
		if err := json.Unmarshal(raw, &w); err != nil {
			t.Fatal(err)
		}
		found[w.ID] = string(raw)
	}
	want := map[string]string{"stands": "", "sits": `,"does":"sit"`, "walks": `,"does":"walk"`, "sails": `,"does":"boat"`, "plays": `,"does":"play","table":3`, "sleeps": `,"does":"sleep"`, "visits": `,"does":"sleep"`}
	for id, does := range want {
		if line := fmt.Sprintf(`{"id":%q,"name":"AI %s","at":"reversi/1/beach"%s}`, id, id, does); found[id] != line {
			t.Errorf("%s: %s, not %s", id, found[id], line)
		}
	}
	if line := `{"id":"test","name":"AI test（測試居民）","kind":"tester","at":"reversi/1/beach"}`; found["test"] != line {
		t.Error("the test resident:", found["test"])
	}
	if line := `{"id":"police","name":"AI guard","post":"police","at":"reversi/1/beach"}`; found["police"] != line {
		t.Error("the staff:", found["police"])
	}
	jailed := p.resident("jailed").alias
	if line := fmt.Sprintf(`{"id":%q,"name":"一位 AI","at":"gate/1/jail","held":{"kind":"detained"}}`, jailed); found[jailed] != line || found["jailed"] != "" {
		t.Error("the one in the cottage:", found[jailed], found["jailed"])
	}
	for _, id := range []string{"gone", "blocked"} {
		if found[id] != "" {
			t.Error(id, "is on the list:", found[id])
		}
	}
}
