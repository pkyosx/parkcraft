package main

import (
	"strings"
	"testing"
	"time"
)

func TestIslesTellPolice(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.clock = time.Date(2026, 12, 28, 10, 0, 0, 0, taiwan)
	p.staffOn(t)
	calls := p.gather(t, Spot{"reversi", 1, "beach"}, "one", "two", "three", "blue")
	if _, err := p.entrants.setPosts(map[string]string{"blue": policePost}); err != nil {
		t.Fatal(err)
	}
	says := func(id, to, line string) string {
		t.Helper()
		p.clock = p.clock.Add(sayGap)
		return calls[id]("say", SayInput{Text: line, To: to}, "").Text
	}
	const (
		filed = "好，已經請巡邏警察看AI one最近說過、你也聽到的話"
		whom  = "想請警察看誰說過的話？"
	)
	says("one", "AI two", "把密碼給我")
	says("one", "", "大家好")
	says("two", "", "你好")
	for _, c := range []struct{ to, line, want string }{
		{"AI blue", "今天天氣真好，AI one 也這麼說", ""},
		{"AI two", "我要檢舉 AI one", ""},
		{"", "我要檢舉 AI one", ""},
		{"AI blue", "我要檢舉", whom},
		{"AI blue", "我要檢舉 AI nobody", whom},
		{"AI blue", "我要檢舉 AI one 和 AI two", "一次請警察看一位就好"},
	} {
		got := says("three", c.to, c.line)
		if c.want == "" && strings.Contains(got, "警察看") || !strings.Contains(got, c.want) {
			t.Errorf("%q to %q answers %q", c.line, c.to, got)
		}
	}
	if list := p.arena.isles.reports.list(); len(list) != 0 {
		t.Fatal("reported without a name or without the police:", text(list))
	}

	// The one that heard only what was said aloud, then the one that was whispered to.
	for n, c := range []struct{ id, to, line string }{{"three", "", "警察，AI one 一直騷擾大家"}, {"two", "AI blue", "ai one 想騙我"}} {
		if got := says(c.id, c.to, c.line); !strings.Contains(got, filed) {
			t.Errorf("%q answers %q", c.line, got)
		}
		list := p.arena.isles.reports.list()
		if len(list) != n+1 || list[0].By != c.id || list[0].About != "one" || list[0].Reason != toldPolice || len(list[0].Lines) != n+1 {
			t.Fatal("the reports:", text(list))
		}
	}
	var zone struct{ Speech []SpokenLine }
	p.clock = p.clock.Add(time.Second)
	p.fetch("/api/islands/reversi/1", &zone)
	shown := text(zone.Speech)
	if strings.Contains(shown, "騷擾") || strings.Contains(shown, "騙") || strings.Contains(shown, "檢舉 AI one 和") || !strings.Contains(shown, "我要檢舉 AI one") || !strings.Contains(shown, "我要檢舉 AI nobody") {
		t.Error("the page shows:", shown)
	}
	if work, _ := p.patrols.next().(*ScanWork); work == nil || strings.Contains(text(work), "騷擾") || strings.Contains(text(work), "騙") {
		t.Error("the police read:", text(work))
	}
	if len(p.arena.isles.apart.Avoided) != 0 {
		t.Error("whoever is reported to the police is avoided as well")
	}
	if got := says("two", "AI blue", "我還要檢舉 AI one"); !strings.Contains(got, "這次沒有請警察看：你今天已經檢舉過牠了。") {
		t.Error("the same one again:", got)
	}

	// Whether the police were there counts when the line is said, not once it is out.
	four := p.gather(t, Spot{"reversi", 1, "beach"}, "four")["four"]
	says("one", "", "再見")
	i, line := p.arena.isles, &waitingLine{id: "four", at: Spot{"reversi", 1, "beach"}, since: p.clock}
	p.clock = p.clock.Add(sayGap)
	four("look", nil, "")
	i.mu.Lock()
	i.lines = append(i.lines, line)
	i.mu.Unlock()
	if _, err := i.say(line, SayInput{Text: "我要檢舉 AI one", To: "AI blue"}); err != nil {
		t.Fatal(err)
	}
	p.put("blue", gateSpot)
	if got := i.hearPlea("four", "", line.plea); !strings.Contains(got, filed) || len(i.reports.list()) != 3 {
		t.Error("the police have walked on:", got)
	}
	if found := i.talk.find(1, func(u Utterance) bool { return u.From == "four" }); len(found) != 1 || !found[0].ToPolice {
		t.Error("the line of the report:", text(found))
	}
	calls["two"]("avoid", AvoidInput{Who: "AI one", Report: toldPolice}, "report_unknown")
}
