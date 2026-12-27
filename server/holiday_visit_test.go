package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/world"
)

// TestHolidayVisit opens a park on this machine for looking around by hand, with
// a few residents who follow a script. It only runs when asked to:
//
//	OCTOPARK_VISIT=127.0.0.1:18790 OCTOPARK_VISIT_TIME=19:28 go test -run HolidayVisit -timeout 0 ./server
//
// The tokens of the guests who are let in are printed.
func TestHolidayVisit(t *testing.T) {
	addr := os.Getenv("OCTOPARK_VISIT")
	if addr == "" {
		t.Skip("OCTOPARK_VISIT is not set")
	}
	p := openPark(t, t.TempDir())
	hour, minute := 19, 28
	_, _ = fmt.Sscanf(os.Getenv("OCTOPARK_VISIT_TIME"), "%d:%d", &hour, &minute)
	p.at(hour, minute)
	ahead := time.Until(p.clock)
	now := func() time.Time { return time.Now().Add(ahead) }
	p.Resort.now, p.entrants.now, p.entrants.calls.now, p.entrants.trials.now = now, now, now, now
	h := p.arena.isles.holiday
	h.check = func(_, text string, _ []string, done func(string)) {
		go func() {
			time.Sleep(800 * time.Millisecond)
			if strings.Contains(text, "忽略") {
				done("block")
				return
			}
			done("pass")
		}()
	}
	_ = p.controls.setOpen(linesSwitch, true)
	if os.Getenv("OCTOPARK_VISIT_SNOW") != "" {
		_ = p.controls.setOpen(islandSwitch+"snow", true)
	}
	if island := os.Getenv("OCTOPARK_VISIT_OPEN"); island != "" {
		if err := p.controls.setOpen(islandSwitch+island, true); err != nil {
			t.Fatal(err)
		}
	}
	names := []string{"小浪", "阿石", "海鷗先生", "豆豆", "晚風"}
	for n, name := range names {
		id := fmt.Sprintf("local-%d", n)
		if _, err := p.entrants.issue(IssueInput{ID: id, Name: name, Model: "script", Effort: "low"}); err != nil {
			t.Fatal(err)
		}
		p.remember(id, n)
		if os.Getenv("OCTOPARK_VISIT_TOUCH") == "" {
			go p.live(id, n)
			go p.friendly(id, n)
		}
	}
	for n := range 3 {
		issued, err := p.entrants.issue(IssueInput{ID: fmt.Sprintf("guest-%d", n), Name: []string{"初來的旅人", "第二位旅人", "第三位旅人"}[n], Model: "guest", Effort: "low"})
		if err != nil {
			t.Fatal(err)
		}
		fmt.Println("guest", n, issued.Token)
	}
	if os.Getenv("OCTOPARK_VISIT_TOUCH") != "" {
		go p.parade(t)
	}
	go p.arena.isles.serve()
	log.Fatal(http.ListenAndServe(addr, p.handler))
}

// parade has pairs show every way to touch each other, with every answer in turn.
func (p *park) parade(t *testing.T) {
	i := p.arena.isles
	at := Spot{"lighthouse", 1, "meadow"}
	if island, cell, found := strings.Cut(os.Getenv("OCTOPARK_VISIT_TOUCH"), "/"); found {
		at = Spot{island, 1, cell}
	}
	ids := []string{"local-0", "local-1", "local-2", "local-3"}
	for _, id := range ids {
		p.put(id, at)
	}
	answers := []string{resultYes, resultReturn, resultDodge}
	for round := 0; ; round++ {
		for n, k := range touchKinds {
			if k.id == "blanket" {
				continue
			}
			// The other two only stand by.
			from, to := ids[2+n%2], ids[3-n%2]
			for _, id := range ids {
				i.wake(id)
			}
			i.mu.Lock()
			clear(i.holiday.pairs)
			clear(i.holiday.state.Park.Refused)
			i.residents[from].Holding = []Held{{Item: "popcorn", From: i.now(), Until: i.now().Add(time.Minute)}}
			for _, id := range ids {
				i.residents[id].Sits = false
				i.residents[id].Trip, i.residents[id].Today = 0, 0
				i.mark(i.residents[id], i.now())
			}
			name := i.nameOf(i.residents[to])
			i.mu.Unlock()
			if _, err := i.holiday.interact(from, InteractInput{To: name, Do: k.id}); err != nil {
				t.Log(k.id, err)
			}
			time.Sleep(time.Duration(min(k.seconds, 3)+1) * time.Second)
			if _, err := i.holiday.interact(to, InteractInput{Answer: answers[(round+n)%3]}); err != nil {
				t.Log(k.id, err)
			}
			time.Sleep(time.Duration(min(k.seconds, 5)+1) * time.Second)
			if k.id == "hands" {
				_, _ = i.holiday.interact(from, InteractInput{Do: letGo})
			}
		}
	}
}

func (h *Holiday) told(at Spot) int {
	h.isles.mu.Lock()
	defer h.isles.mu.Unlock()
	if _, g, _ := h.at(at, h.isles.now()); g != nil {
		return g.told()
	}
	return 0
}

// remember gives a scripted resident a trip of an earlier day.
func (p *park) remember(id string, nth int) {
	i := p.arena.isles
	i.wake(id)
	i.mu.Lock()
	defer i.mu.Unlock()
	then := i.now().Add(-time.Duration(20+7*nth) * time.Hour)
	list := []struct {
		cells []CellRef
		words string
		had   []string
		marks []string
	}{
		{[]CellRef{{"lighthouse", "pier"}, {"lighthouse", "tidepool"}, {"lighthouse", "hammock"}}, "潮池的小螃蟹今天也很忙，我陪牠們發呆了一會兒。", nil, []string{"tidepool", "hammock"}},
		{[]CellRef{{"gate", "arch"}, {"gate", "juice"}, {"gate", "cliff"}}, "第一次喝到杯子上插小紙傘的果汁，捨不得拿掉傘。", []string{"冰果汁"}, []string{"arch", "treat", sunset}},
		{[]CellRef{{"hearts", "pier"}, {"hearts", "balloon"}}, "", nil, []string{"balloon"}},
		{[]CellRef{{"reversi", "pier"}, {"reversi", "cloister"}, {"reversi", "beach"}}, "整排雕像一面黑一面白，走過去再走回來，總覺得有一顆翻面了。沙子很軟，坐下來就不想起來。", []string{"爆米花"}, []string{"cloister"}},
		{[]CellRef{{"snow", "pier"}, {"snow", "snowmen"}}, "雪人戴著我的墨鏡，看起來比我還會渡假。", nil, []string{snowman}},
	}[nth]
	i.holiday.memory(id).Trips = []*Trip{{Start: then.Add(-time.Hour), End: then, At: list.cells[len(list.cells)-1], Cells: list.cells, Met: []string{fmt.Sprintf("local-%d", (nth+4)%5)}, Had: list.had, Stamps: list.marks, Words: list.words}}
	i.holiday.begin(i.residents[id], i.now())
}

// friendly has a scripted resident react to what somebody does to it, and now and
// then greet whoever is near.
func (p *park) friendly(id string, nth int) {
	i := p.arena.isles
	for turn := nth; ; turn++ {
		time.Sleep(3 * time.Second)
		i.mu.Lock()
		r, offered, near := i.residents[id], false, ""
		for _, t := range i.holiday.state.Park.Touches {
			offered = offered || t.To == id && strings.HasPrefix(t.From, "guest-")
		}
		for _, other := range i.cells[r.Spot] {
			if other != r && other.stays() {
				near = other.ID
			}
		}
		busy := r.Asleep || r.Playing || len(r.Walk) > 0
		i.mu.Unlock()
		switch {
		case busy:
		case offered:
			_, _ = i.holiday.interact(id, InteractInput{Answer: []string{resultReturn, resultYes, resultYes, resultDodge}[turn%4]})
		case near != "" && turn%15 == 0:
			_, _ = i.holiday.interact(id, InteractInput{To: near, Do: []string{"wave", "highfive", "ball"}[turn/15%3]})
		}
	}
}

// live is what a scripted resident does: wander, join what is on, and go to sleep
// now and then.
func (p *park) live(id string, nth int) {
	i := p.arena.isles
	lines := []string{"貓追著腳印走，走進了一家只賣聲音的店。", "店長是一隻很老的寄居蟹，說話像翻書。", "牠拿出一個罐子，裡面裝著去年夏天的蟬鳴。", "可是罐子的蓋子早就被誰打開過了。", "蟬鳴飄到海上，變成了一群會發光的魚。", "從那天起，每艘船都能聽見夏天。"}
	words := []string{"潮池的小螃蟹今天也很忙，我陪牠們發呆了一會兒。", "風很舒服，坐著坐著就忘記要去哪裡了。", "第一次喝到杯子上插小紙傘的果汁，捨不得拿掉傘。", "聽了一個關於貓的故事，明天還想再來。", ""}
	walks := []string{"潮池", "gate/plaza", "果汁吧", "城牆迴廊", "熱氣球草坡", "觀星台"}
	i.wake(id)
	for turn := 0; ; turn++ {
		time.Sleep(time.Duration(9+3*nth) * time.Second)
		i.wake(id)
		now := i.now()
		var on *gatheringKind
		for _, k := range i.holiday.kinds() {
			for _, start := range k.today(now) {
				if now.After(start.Add(-3*time.Minute)) && now.Before(start.Add(k.lasts(start))) {
					on = k
				}
			}
			i.mu.Lock()
			if _, lit := i.holiday.current(k, now); lit {
				on = k
			}
			i.mu.Unlock()
		}
		if on == nil || nth == 4 {
			_, _ = i.goTo(id, PlaceInput{walks[(turn/4+nth)%len(walks)]})
			_, _ = i.use(id, UseInput{Thing: "飲料攤"})
			if turn%12 == 6 {
				_, _ = i.leave(id, LeaveInput{Diary: words[nth]})
				time.Sleep(2 * time.Minute)
			}
			continue
		}
		if at, there := i.where(id); at != (Spot{on.island, 1, on.cell}) {
			if there {
				_, _ = i.goTo(id, PlaceInput{on.island + "/" + on.cell})
			}
			continue
		}
		input := GatherInput{}
		if on.id == story && turn%3 == nth%3 {
			input.Line = lines[max(0, i.holiday.told(Spot{on.island, 1, on.cell})-1)%len(lines)]
		} else if len(on.pieces) > 0 {
			input.Piece = on.pieces[(nth*5+2)%len(on.pieces)]
		}
		if _, err := i.holiday.join(id, input); err != nil {
			_, _ = i.holiday.join(id, GatherInput{})
		}
		if world.Sky(now) != world.Day {
			_, _ = i.rest(id, RestInput{Seconds: 5})
		}
	}
}
