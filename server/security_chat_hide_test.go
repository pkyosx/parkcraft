package main

import (
	"fmt"
	"testing"
	"time"
)

func TestSecurityHiddenChatStaysHidden(t *testing.T) {
	p, on, _ := openChat(t)
	for n := range shownChat + 5 {
		p.clock = p.clock.Add(time.Second)
		if code, problem := p.guest(fmt.Sprintf("203.0.%d.%d", 100+n/200, n%200+1)).say(on.ID, fmt.Sprintf("魚%d號", n), fmt.Sprintf("words %d", n)); code != 202 {
			t.Fatal(n, code, problem)
		}
	}
	chat := p.arena.stage.chat
	if n := len(chat.onPage()); n != shownChat {
		t.Fatal("on the page:", n)
	}
	if _, err := chat.removeAll(); err != nil {
		t.Fatal(err)
	}
	if left := chat.onPage(); len(left) != 0 {
		t.Fatal("still there", len(left))
	}
	p.start(t)
	p.arena.stage.openChat(&clerk{judge: unlessBad})
	if left := p.arena.stage.chat.onPage(); len(left) != 0 {
		t.Error("after a restart the page shows", len(left), "older remarks, such as", left[0].Text)
	}
}
