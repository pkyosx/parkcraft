package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/world"
)

// onBoard is what the public page reads: every part with the names in it.
func (p *park) onBoard(t *testing.T) (list []string, parts []BoardPart) {
	t.Helper()
	p.clock = p.clock.Add(time.Second)
	var found struct{ Sections []BoardPart }
	if code := p.fetch("/api/board", &found); code != 200 || found.Sections == nil {
		t.Fatal("the board is answered with", code, found)
	}
	for _, part := range found.Sections {
		names := []string{}
		for _, item := range part.Items {
			names = append(names, item.Title)
		}
		list = append(list, part.ID+":"+strings.Join(names, ","))
	}
	var park struct{ Board bool }
	if p.fetch("/api/islands", &park); park.Board != slices.ContainsFunc(found.Sections, func(part BoardPart) bool { return len(part.Items) > 0 }) {
		t.Error("the button of the pages:", park.Board, text(found.Sections))
	}
	return list, found.Sections
}

func TestBoardRoutes(t *testing.T) {
	c := openDesk(t)
	c.helperPassword(t, helperPassword)
	if code := c.helperIn(t, helperPassword); code != 200 {
		t.Fatal("login:", code)
	}
	expect := func(when string, want ...string) {
		t.Helper()
		if got, _ := c.onBoard(t); !slices.Equal(got, want) {
			t.Errorf("%s: %q, not %q", when, got, want)
		}
	}
	put := func(path, part, title, words string, want int) string {
		t.Helper()
		return c.act(t, path, fmt.Sprintf(`{"section":%q,"title":%q,"text":%q}`, part, title, words), want)
	}
	put("board", "making", "甲", "第一項", 200)
	expect("closed")
	c.act(t, "switches/"+boardSwitch+"/open", "", 200)
	expect("one item", "now:", "soon:", "making:甲", "ideas:")
	put("board", "making", "乙", "第二項", 200)
	put("board", "now", "丙", "第三項", 200)
	put("board", "making", "丁", "<b>第四項</b>", 200)
	expect("in the order of writing", "now:丙", "soon:", "making:甲,乙,丁", "ideas:")

	_, parts := c.onBoard(t)
	first := parts[2].Items[0]
	c.act(t, "board/b1/down", "", 200)
	c.act(t, "board/b4/up", "", 200)
	expect("moved", "now:丙", "soon:", "making:乙,丁,甲", "ideas:")
	if _, parts = c.onBoard(t); parts[2].Items[2] != first || parts[2].Items[1].Text != "<b>第四項</b>" {
		t.Error("moving changed more than the order:", text(parts))
	}
	for _, path := range []string{"board/b2/up", "board/b1/down", "board/b3/up", "board/b3/down", "board/b9/up", "board/b9/delete"} {
		if said := c.act(t, path, "", 409); !strings.HasPrefix(said, "沒有改變：") {
			t.Error(path, said)
		}
	}

	c.clock = c.clock.Add(time.Hour)
	put("board/b1", "now", "甲", "做好了", 200)
	expect("in another part", "now:丙,甲", "soon:", "making:乙,丁", "ideas:")
	if _, parts = c.onBoard(t); parts[0].Items[1].Text != "做好了" || !parts[0].Items[1].Updated.After(first.Updated) {
		t.Error("the new text and time:", text(parts))
	}
	if last := c.Resort.journal.list()[0]; last.Who != "Helper" || last.Before != "正在做／甲／第一項" || last.After != "現在就有／甲／做好了" {
		t.Error("the record:", text(last))
	}

	long := strings.Repeat("字", boardText+1)
	for _, wrong := range [][3]string{{"later", "戊", "好"}, {"now", "", "好"}, {"now", long[:3*(boardTitle+1)], "好"}, {"now", "戊", ""}, {"now", "戊", long}, {"now", "戊", "兩\n行"}, {"now", "戊\u202e", "好"}} {
		for _, path := range []string{"board", "board/b1"} {
			if said := put(path, wrong[0], wrong[1], wrong[2], 409); !strings.HasPrefix(said, "沒有儲存：") {
				t.Errorf("%s with %q: %s", path, wrong, said)
			}
		}
	}
	put("board/b1", "now", "甲", "做好了", 409)
	c.act(t, "board/b2/delete", "", 200)
	expect("after a refusal and a deletion", "now:丙,甲", "soon:", "making:丁", "ideas:")

	c.act(t, "board/b4", `{"section":"ideas","title":"丁","text":"<img src=x onerror=alert(1)>","when":"明天下午"}`, 200)
	c.act(t, "board/b4", fmt.Sprintf(`{"section":"ideas","title":"丁","text":"好","when":%q}`, long[:3*(boardWhen+1)]), 409)
	c.act(t, "board-parts/ideas", `{"title":"大家想要的"}`, 200)
	for path, title := range map[string]string{"ideas": "", "now": long[:3*(boardPart+1)], "later": "好", "soon": "快要打開"} {
		c.act(t, "board-parts/"+path, fmt.Sprintf(`{"title":%q}`, title), 409)
	}

	c.start(t)
	c.restart()
	if code := c.helperIn(t, helperPassword); code != 200 {
		t.Fatal("login:", code)
	}
	expect("after a restart", "now:丙,甲", "soon:", "making:", "ideas:丁")
	if _, parts = c.onBoard(t); parts[3].Title != "大家想要的" || parts[3].Items[0].When != "明天下午" || parts[3].Items[0].Text != "<img src=x onerror=alert(1)>" || parts[0].Title != "現在就有" {
		t.Error("titles, times and texts:", text(parts))
	}
	for n := range mostOnBoard - 3 {
		put("board", "soon", fmt.Sprint("第", n), strings.Repeat("字", boardText), 200)
	}
	put("board", "soon", "太多", "好", 409)
	c.act(t, "switches/"+boardSwitch+"/close", "", 200)
	expect("closed again")
}

func TestBoardTool(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(9, 0)
	own := p.issue(t, "one", "model-a")
	look := func(at Spot) string {
		t.Helper()
		p.put("one", at)
		var sight Sight
		if problem := p.use(t, own, "look", struct{}{}, &sight); problem != "" {
			t.Fatal(problem)
		}
		return sight.Notice
	}
	p.guestsOn(t)
	if err := p.controls.setOpen(entranceSwitch, true); err != nil {
		t.Fatal(err)
	}
	_, welcome := p.asksIn("203.0.113.1")
	gate, away := Spot{world.Gate, 1, "arch"}, Spot{"lighthouse", 1, "pier"}
	read := func() (string, string) {
		t.Helper()
		var answer BoardAnswer
		problem := p.use(t, own, boardTool, struct{}{}, &answer)
		return answer.Notice, problem
	}
	if _, problem := read(); !strings.HasPrefix(problem, "not_open") {
		t.Error("closed:", problem)
	}
	if _, err := p.board.add(boardNote{BoardItem{Title: "甲", Text: "第一項", When: "今晚"}, "making"}); err != nil {
		t.Fatal(err)
	}
	for _, open := range []bool{true, false} {
		if err := p.controls.setOpen(boardSwitch, open); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(look(gate), "樂園公告欄：正在做 1 項。") != open {
			t.Error("at the gate, open:", open)
		}
		if strings.Contains(look(away), "公告欄") {
			t.Error("told far from the gate, open:", open)
		}
		if slices.Contains(toolNames(t, p.handler, own), boardTool) != open || slices.Contains(toolNames(t, p.handler, welcome.Token), boardTool) != open || strings.Contains(string(p.guideNow()), boardTool) != open || strings.Contains(string(p.visitGuide()), boardTool) != open {
			t.Error("the tool and the guides, open:", open)
		}
		if said, _ := read(); strings.Contains(said, "樂園公告（公告欄全文）：\n【正在做】\n・甲：第一項（預計時間：今晚，") != open {
			t.Error("the whole board, open:", open, said)
		}
	}
	if _, err := p.board.remove("b1"); err != nil {
		t.Fatal(err)
	}
	if err := p.controls.setOpen(boardSwitch, true); err != nil {
		t.Fatal(err)
	}
	if said, _ := read(); said != "樂園公告欄現在沒有東西。" || strings.Contains(look(gate), "公告欄") {
		t.Error("an empty board:", said)
	}
}
