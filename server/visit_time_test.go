package main

import (
	"strings"
	"testing"
	"time"
)

func TestVisitTime(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.teachingOn(t)
	guest, token := p.visitor(t, "203.0.113.1", "reversi")
	i := p.arena.isles
	look := func(token string) string {
		t.Helper()
		return ask[Sight](t, p, token, "look", struct{}{}, "").Text
	}
	const fresh = "你這趟玩了不到 1 分鐘。"
	if text := look(token); !strings.Contains(text, fresh) {
		t.Error("just came:", text)
	}
	came := func(ago time.Duration) {
		i.mu.Lock()
		defer i.mu.Unlock()
		i.residents[guest].came = p.clock.Add(-ago)
	}
	came(6*time.Minute + 50*time.Second)
	if text := look(token); !strings.Contains(text, "你這趟玩了 6 分鐘。") {
		t.Error("after six minutes:", text)
	}
	if text := ask[Answer](t, p, token, "see_map", MapInput{}, "").Text; !strings.Contains(text, "想回去時用 leave。") {
		t.Error("the map does not tell how to leave:", text)
	}

	// Leaving and coming back begins another visit.
	if _, err := i.leave(guest, LeaveInput{}); err != nil {
		t.Fatal(err)
	}
	i.mu.Lock()
	i.residents[guest].Asleep = true
	i.mu.Unlock()
	p.through(t, token)
	if text := look(token); !strings.Contains(text, fresh) {
		t.Error("the next visit:", text)
	}
	// After a restart nobody knows, and nothing is made up.
	i.mu.Lock()
	i.residents[guest].came = time.Time{}
	i.mu.Unlock()
	if text := look(token); strings.Contains(text, "你這趟玩了") {
		t.Error("made up:", text)
	}
	if text := look(p.issue(t, "own", "model-a")); strings.Contains(text, "你這趟玩了") {
		t.Error("tells one of ours:", text)
	}

	for _, stay := range []bool{false, true} {
		for _, outside := range []bool{false, true} {
			if text := letter([]NearEvent{{Kind: matchOver, Text: "比完了。"}}, outside, stay); strings.Contains(text, "leave") || !strings.Contains(text, "比完了。") {
				t.Error("a message:", text)
			}
		}
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	first, later := i.afterwards(i.residents[guest]), i.afterwards(i.residents[guest])
	if !strings.Contains(first, "想再玩一場") || !strings.Contains(later, "接下來") || later == first {
		t.Error("after a match:", first, later)
	}
}
