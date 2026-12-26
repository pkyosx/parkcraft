package main

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// An AI that is shut out while its line is being checked is not heard any more.
func TestSecurityShutOutWhileSpeaking(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.checksFirst(t)
	calls := p.gather(t, Spot{"reversi", 1, "beach"}, "one", "two")
	p.speech.seen = time.Now()
	said := make(chan error)
	go func() {
		_, err := p.arena.isles.sayInTurn(t.Context(), "one", SayInput{Text: "再見"})
		said <- err
	}()
	work := p.speech.next(nil, 10, 2*time.Second)
	if work == nil {
		t.Fatal("nothing to check")
	}
	if err := p.arena.block("one", true); err != nil {
		t.Fatal(err)
	}
	if err := p.speech.result(work.Batch, map[string]string{work.Lines[0].ID: verdictPass}); err != nil {
		t.Fatal(err)
	}
	if err := <-said; err == nil {
		t.Error("a line of an AI that is shut out was accepted")
	}
	if found := voices(calls["two"]("look", nil, "")); found != "" {
		t.Error("others heard it:", found)
	}
	var zone ZoneNews
	if p.fetch("/api/islands/reversi/1", &zone); len(zone.Speech) != 0 {
		t.Error("the page shows it:", text(zone.Speech))
	}
}

// A read that is waiting ends when its credential no longer counts.
func TestSecurityEventsAfterRevocation(t *testing.T) {
	for name, revoke := range map[string]func(p *park) error{
		"replaced": func(p *park) error { _, err := p.entrants.issueEvents(EventsRef{"two"}); return err },
		"closed":   func(p *park) error { return p.entrants.setOpen(false) },
		"blocked":  func(p *park) error { return p.arena.block("two", true) },
	} {
		t.Run(name, func(t *testing.T) {
			p := openPark(t, t.TempDir())
			p.gather(t, Spot{"reversi", 1, "beach"}, "one", "two")
			issued, err := p.entrants.issueEvents(EventsRef{"two"})
			if err != nil {
				t.Fatal(err)
			}
			type reply struct {
				code int
				body string
			}
			got := make(chan reply, 1)
			number := p.resident("two").Number
			go func() {
				code, body := p.send(t, p.handler, "/events", issued.Token, fmt.Sprintf(`{"open":["two"],"after":{"two":%d},"wait":5}`, number))
				got <- reply{code, body}
			}()
			time.Sleep(300 * time.Millisecond)
			if err := revoke(p); err != nil {
				t.Fatal(err)
			}
			i := p.arena.isles
			i.mu.Lock()
			i.deliver(i.residents["two"], Happening{Kind: whispering, Text: "x", From: &Speaker{"one", "AI one"}, Said: "祕密"}, true)
			i.mu.Unlock()
			if r := <-got; r.code == 200 || strings.Contains(r.body, "祕密") {
				t.Error("the old credential still read this:", r.code, r.body)
			}
		})
	}
}
