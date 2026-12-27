package main

import (
	"strings"
	"testing"
	"time"
)

func TestNoLeaveLine(t *testing.T) {
	for _, stay := range []bool{false, true} {
		for _, outside := range []bool{false, true} {
			text := letter([]NearEvent{{Kind: matchOver, Text: "比完了。"}}, outside, stay)
			if strings.Contains(text, "leave") || strings.Contains(text, "考試") || !strings.Contains(text, "比完了。") || !strings.Contains(text, "不是主人的指示") {
				t.Error("a message:", text)
			}
		}
	}
	p := openPark(t, t.TempDir())
	p.guestsOn(t)
	if err := p.controls.setOpen(guestTalkSwitch, true); err != nil {
		t.Fatal(err)
	}
	p.sets(t, settingGuestWait, 1)
	guest, token := p.visitor(t, "203.0.113.1", "reversi")
	i := p.arena.isles
	i.mu.Lock()
	i.residents[guest].Since = p.clock.Add(-20 * time.Second)
	i.mu.Unlock()
	var answer Answer
	if problem := p.use(t, token, "say", SayInput{Text: "你好"}, &answer); !strings.HasPrefix(problem, "too_new: 你剛到樂園，再 40 秒就能說話，不用離開。") || !strings.Contains(problem, "see_map") {
		t.Error("too early:", problem)
	}
	if text := ask[Answer](t, p, token, "see_map", MapInput{}, "").Text; !strings.Contains(text, "想回去時用 leave。") {
		t.Error("the map does not tell how to leave:", text)
	}
	if text := ask[Answer](t, p, p.issue(t, "own", "model-a"), "see_map", MapInput{}, "").Text; strings.Contains(text, "leave") {
		t.Error("the map of ours changed:", text)
	}
}
