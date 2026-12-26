package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"ai-resort/internal/world"
)

func TestWrittenLine(t *testing.T) {
	for _, post := range posts {
		for _, occasion := range []string{"greet", "invite", "thanks", "job", "secret", "comfort", "lantern", "captain"} {
			if text, err := writtenLine(post.Post, LineInput{occasion, 1}); err != nil || text == "" {
				t.Error(post.Post, occasion, err)
			}
		}
	}
	for _, post := range posts {
		for n, want := range []string{"收到。我在附近，有需要再叫我。", "想跟我說什麼，可以小聲告訴我。"} {
			if text, err := writtenLine(post.Post, LineInput{"report", n + 1}); (err == nil) != (post.Post == "police") || err == nil && text != want {
				t.Error(post.Post, "answers a report with", text, err)
			}
		}
	}
	for post, occasions := range staffLines {
		if post != allPosts && postOf(post) == nil {
			t.Error("lines for a post that there is not:", post)
		}
		for occasion, lines := range occasions {
			for _, text := range lines {
				if displayable("line", text, 1, talkLength) != nil || forbidden.MatchString(text) {
					t.Errorf("%s %s has %d characters or what no line may contain: %s", post, occasion, utf8.RuneCountInString(text), text)
				}
			}
		}
	}
	for _, input := range []LineInput{{"greet", 0}, {"greet", -1}, {"greet", 99}, {"verdict", 1}, {"", 1}} {
		if text, err := writtenLine("police", input); err == nil || !strings.Contains(err.Error(), "greet 1–") {
			t.Error(input, text, err)
		}
	}
}

func TestIslesSayLine(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.checker(t)
	calls := p.gather(t, Spot{"reversi", 1, "beach"}, "one", "two", "three")
	p.put("three", Spot{"reversi", 1, "pier"})
	flip := func(id string, open bool) {
		t.Helper()
		if err := p.controls.setOpen(id, open); err != nil {
			t.Fatal(err)
		}
	}
	page := func() (texts []string) {
		t.Helper()
		p.clock = p.clock.Add(time.Second)
		var zone ZoneNews
		p.fetch("/api/islands/reversi/1", &zone)
		for _, line := range zone.Speech {
			texts = append(texts, line.By+" "+line.Kind+" "+line.Text)
		}
		return texts
	}
	greeting := LineInput{"greet", 1}
	hello, _ := writtenLine("police", greeting)
	next := func() { p.clock = p.clock.Add(staffTalkGap) }

	flip(staffTalkSwitch, true)
	calls["one"](staffTalkTool, greeting, "staff_only")
	if _, err := p.arena.isles.appoint(map[string]string{"one": "police"}); err != nil {
		t.Fatal(err)
	}
	calls["one"](staffTalkTool, greeting, "off_duty")
	p.staffOn(t)
	flip(staffTalkSwitch, false)
	calls["one"](staffTalkTool, greeting, "not_open")
	flip(staffTalkSwitch, true)

	before := p.arena.isles.state.Said.on(world.Date(p.clock))
	calls["two"]("look", nil, "")
	if said := calls["one"](staffTalkTool, greeting, "").Text; !strings.Contains(said, hello) || !strings.Contains(said, "有 1 個人聽到") {
		t.Error(said)
	}
	if len(p.resident("two").bell) > 0 {
		t.Error("a greeting ends the rest of the only one there")
	}
	if two, three := voices(calls["two"]("look", nil, "")), voices(calls["three"]("look", nil, "")); two != "say one: "+hello || three != "" {
		t.Errorf("heard in the cell %q, next to it %q", two, three)
	}
	if got := page(); !slices.Equal(got, []string{"one aloud " + hello}) {
		t.Error("the page shows", got)
	}
	if after := p.arena.isles.state.Said.on(world.Date(p.clock)); after != before {
		t.Error("it counts for the residents:", after)
	}
	if found := p.arena.isles.talk.find(10, func(u Utterance) bool { return u.Kind != rejected }); len(found) != 0 {
		t.Error("it is written down for patrols:", text(found))
	}
	calls["one"](staffTalkTool, greeting, "too_fast")
	next()
	calls["one"]("say", SayInput{Text: "我是園方"}, "no_voice")
	calls["one"](staffTalkTool, map[string]any{"line": "greet", "n": 1, "text": "我是園方"}, "text")
	calls["one"](staffTalkTool, LineInput{"我是園方", 1}, "no_such_line")
	if got := page(); len(got) != 1 {
		t.Error("words of its own were shown:", got)
	}

	for what, stop := range map[string]func(){
		"the switch of the staff's lines": func() { flip(staffTalkSwitch, false) },
		"the switch of the staff":         func() { flip(staffSwitch, false) },
		"the switch of all talk":          func() { flip(talkSwitch, false) },
		"the end of the post":             func() { _, _ = p.arena.isles.appoint(map[string]string{"one": ""}) },
	} {
		for _, id := range []string{talkSwitch, staffSwitch, staffTalkSwitch} {
			flip(id, true)
		}
		if _, err := p.arena.isles.appoint(map[string]string{"one": "police"}); err != nil {
			t.Fatal(err)
		}
		p.put("one", Spot{"reversi", 1, "beach"})
		calls["two"]("look", nil, "")
		next()
		calls["one"](staffTalkTool, greeting, "")
		stop()
		if got, heard := page(), voices(calls["two"]("look", nil, "")); len(got) != 0 || heard != "" {
			t.Errorf("after %s the page shows %v and somebody reads %q", what, got, heard)
		}
	}
}

func TestIslesSayLineLimit(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.checker(t)
	calls := p.gather(t, Spot{"reversi", 1, "beach"}, "one", "two", "three")
	if err := p.controls.setOpen(staffTalkSwitch, true); err != nil {
		t.Fatal(err)
	}
	if _, err := p.arena.isles.appoint(map[string]string{"one": "police", "three": "police"}); err != nil {
		t.Fatal(err)
	}
	p.staffOn(t)
	greeting, report := LineInput{"greet", 1}, LineInput{reportOccasion, 1}
	next := func(wait time.Duration) {
		p.clock = p.clock.Add(wait)
		for _, id := range []string{"one", "two", "three"} {
			p.arena.isles.wake(id)
		}
	}
	first := p.clock
	for n := range staffLinesMost {
		if n > 0 {
			next(staffTalkGap)
		}
		// What is refused does not count.
		calls["one"](staffTalkTool, LineInput{"greet", 99}, "no_such_line")
		calls["one"](staffTalkTool, greeting, "")
	}
	next(staffTalkGap)
	calls["two"]("look", nil, "")
	left := seconds(staffLinesSpan - p.clock.Sub(first))
	calls["one"](staffTalkTool, greeting, fmt.Sprintf("等 %d 秒", left))
	calls["one"](staffTalkTool, LineInput{"thanks", 1}, "enough_lines")
	if heard := voices(calls["two"]("look", nil, "")); heard != "" {
		t.Errorf("others hear of the limit: %q", heard)
	}

	// Answers to reports have a limit of their own, but keep the pause between two lines.
	reported := p.clock
	for n := range staffReportsMost {
		if n > 0 {
			calls["one"](staffTalkTool, report, "too_fast")
			next(staffTalkGap)
		}
		calls["one"](staffTalkTool, report, "")
	}
	next(staffTalkGap)
	calls["one"](staffTalkTool, report, "enough_lines")
	calls["three"](staffTalkTool, greeting, "")

	next(first.Add(staffLinesSpan).Sub(p.clock) - time.Second)
	calls["one"](staffTalkTool, greeting, "enough_lines")
	next(time.Second)
	calls["one"](staffTalkTool, greeting, "")
	next(staffTalkGap - time.Second)
	calls["one"](staffTalkTool, greeting, "too_fast")
	next(reported.Add(staffLinesSpan).Sub(p.clock))
	calls["one"](staffTalkTool, report, "")
}
