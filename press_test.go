package main

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func TestIslesSayForPress(t *testing.T) {
	p := openPark(t, t.TempDir())
	at := Spot{"reversi", 1, "beach"}
	calls := p.gather(t, at, "reporter-1", "reporter-2", "editor-1", "one", "two")
	i := p.arena.isles
	i.state.Talk = TalkPace{Burst: 9, Pause: 1, PerSecond: 99, Gather: 10, PerDay: 500, Each: 30, Gap: 1, Most: 99, Minutes: 99}
	say := func(by, text, asking string, done bool, want string) string {
		t.Helper()
		p.clock = p.clock.Add(time.Minute)
		for _, call := range calls {
			call("look", nil, "")
		}
		p.rested(by)
		return calls[by]("say", SayInput{Text: text, Asking: asking, Done: done}, want).Text
	}

	say("reporter-1", "請問一下", "", false, "press_asking: ")
	say("reporter-1", "請問一下", "nobody", false, "press_asking: ")
	say("reporter-1", "請問一下", "reporter-1", false, "press_asking: ")
	p.put("two", Spot{"reversi", 1, "pier"})
	say("reporter-1", "請問一下", "two", false, "press_asking: ")
	calls["reporter-1"]("say", SayInput{Text: "小聲說", To: "one", Asking: "editor-1"}, "press_asking: ")
	if said := voices(calls["one"]("look", nil, "")); said != "" {
		t.Error("something refused was heard:", said)
	}

	for n := range mostToSubject {
		if told := say("reporter-1", "請問一下", []string{"one", "AI one"}[n%2], false, ""); !strings.Contains(told, "有 3 個人聽到") {
			t.Error(told)
		}
	}
	asked := i.talk.find(100, func(u Utterance) bool { return u.From == "reporter-1" })
	if len(asked) != mostToSubject || slices.ContainsFunc(asked, func(u Utterance) bool { return u.Asking != "one" }) {
		t.Error("the park does not know whom each line was for:", text(asked))
	}
	say("reporter-1", "再問一題", "one", false, "press_subject: ")
	say("reporter-2", "換我問", "one", false, "")
	say("reporter-2", "謝謝你", "one", true, "")
	say("reporter-2", "還有一題", "one", false, "press_done: ")
	if told := say("reporter-1", "", "two", true, ""); !strings.HasPrefix(told, "記下來了") || p.resident("reporter-1").Lines != mostToSubject {
		t.Error("done with somebody who has walked away:", told, p.resident("reporter-1").Lines)
	}
	p.put("two", at)
	say("reporter-1", "請問一下", "two", false, "press_done: ")
	say("reporter-1", "", "editor-1", false, "empty: ")

	i.state.Talk.Most, i.state.Talk.Rest = 1, 600
	say("reporter-2", "請問一下", "two", false, "")
	say("reporter-2", "祝你玩得開心", "two", true, "chat_over: ")
	i.state.Talk.Most, i.state.Talk.Rest = 99, 0
	say("reporter-2", "還有一題", "two", false, "press_done: ")
	p.put("one", Spot{"reversi", 1, "pier"})
	say("editor-1", "祝你玩得開心", "one", true, "press_asking: ")
	p.put("one", at)
	say("editor-1", "還有一題", "one", false, "press_done: ")

	i.keep()
	p.start(t)
	i = p.arena.isles
	say("reporter-1", "請問一下", "two", false, "press_done: ")
	for range mostReporterLines - mostToSubject {
		say("reporter-1", "回報主編", "editor-1", false, "")
	}
	say("reporter-1", "回報主編", "editor-1", false, "talk_over: 你今天的 11 句說完了")
	for range mostEditorLines {
		say("editor-1", "辛苦了", "reporter-1", false, "")
	}
	say("editor-1", "辛苦了", "reporter-1", false, "talk_over: 你今天的 6 句說完了")

	say("one", "大家好", "two", false, "")
	if own := i.talk.find(1, func(u Utterance) bool { return u.From == "one" }); len(own) != 1 || own[0].Asking != "" {
		t.Error("only the paper tells whom it asks:", text(own))
	}
	p.clock = p.clock.Add(day)
	p.step(t)
	if len(i.state.Press) != 0 {
		t.Error("yesterday's interviews are still there:", text(i.state.Press))
	}
	say("reporter-1", "請問一下", "two", false, "")
	say("reporter-1", "請問一下", "one", false, "")

	for id, want := range map[string]bool{"reporter-1": true, "editor-1": true, "one": false} {
		token := p.issue(t, id, "model-a")
		list := p.post("/mcp", token, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`).Body.String()
		if !strings.Contains(list, `"name":"say"`) || strings.Contains(list, `"asking"`) != want || strings.Contains(list, `"done"`) != want {
			t.Errorf("%s reads about the fields of the paper: not %t", id, want)
		}
	}
}
