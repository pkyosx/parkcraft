package main

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"ai-resort/internal/world"
)

// ask calls a tool whose answer is not a Sight.
func ask[T any](t *testing.T, p *park, token, tool string, input any, want string) T {
	t.Helper()
	var found T
	problem := p.use(t, token, tool, input, &found)
	if want == "" && problem != "" || want != "" && !strings.Contains(problem, want) {
		t.Fatalf("%s: %q, not %q", tool, problem, want)
	}
	return found
}

// stroll lets time go by on the isles only. Matches, which take real time, stand
// still.
func (p *park) stroll(span time.Duration) {
	i := p.arena.isles
	for end := p.clock.Add(span); ; p.clock = p.clock.Add(time.Second) {
		i.mu.Lock()
		i.tick(p.clock)
		i.mu.Unlock()
		if !p.clock.Before(end) {
			return
		}
	}
}

// at sets the clock of the park to a time of the next day.
func (p *park) at(hour, minute int) {
	local := world.Clock(p.clock)
	p.clock = time.Date(local.Year(), local.Month(), local.Day()+1, hour, minute, 0, 0, local.Location())
}

func (p *park) linesOn(t *testing.T) {
	t.Helper()
	if err := p.controls.setOpen(linesSwitch, true); err != nil {
		t.Fatal(err)
	}
	p.arena.isles.holiday.pace = 0
}

func (p *park) judge(answer verdict) {
	_ = p.controls.setOpen(diarySwitch, true)
	p.arena.isles.holiday.pace = 0
	p.arena.isles.holiday.check = func(_, _ string, _ []string, done func(string)) {
		done(map[verdict]string{textPassed: "pass", textRefused: "block", textForNight: "night", checkerAway: "away"}[answer])
	}
}

type cardList struct {
	Postcards []Postcard  `json:"postcards"`
	Stamps    []StampView `json:"stamps"`
}

func (p *park) cards(t *testing.T, id string) cardList {
	t.Helper()
	p.clock = p.clock.Add(2 * time.Second)
	var own, all cardList
	if code := p.fetch("/api/residents/"+id+"/diary", &own); code != 200 {
		t.Fatal(code)
	}
	p.fetch("/api/postcards", &all)
	if len(own.Postcards) > 0 && !slices.ContainsFunc(all.Postcards, func(c Postcard) bool { return c.ID == own.Postcards[0].ID }) {
		t.Error("the newest postcard is not among the latest ones", text(all))
	}
	return own
}

func TestHolidayNoticed(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	p.at(20, 0)
	token := p.issue(t, "one", "model-a")
	p.visit(t, "two")
	p.put("two", Spot{"lighthouse", 1, "tidepool"})
	first := ask[Sight](t, p, token, "look", struct{}{}, "")
	if !strings.Contains(heard(first), "你得到一枚紀念章「初來乍到」") {
		t.Error("no stamp for coming in", heard(first))
	}
	ask[Answer](t, p, token, "go_to", PlaceInput{"lighthouse/tidepool"}, "")
	p.stroll(time.Minute)
	ask[Answer](t, p, token, "go_to", PlaceInput{"lighthouse/hammock"}, "")
	p.stroll(time.Minute)
	ask[Answer](t, p, token, "use", UseInput{Thing: "吊床"}, "")
	page := ask[DiaryAnswer](t, p, token, "diary", DiaryInput{}, "")
	want := "你去了入口島的大拱門和燈塔島的潮池，最後停在燈塔島的吊床林。路上遇到AI two。"
	if len(page.Pages) != 1 || !strings.HasSuffix(page.Pages[0].Facts, "日夜晚，"+want) {
		t.Error("not", want, text(page))
	}
	if got := strings.Join(page.Stamps, "|"); strings.Count(got, "|") != 3 || !strings.Contains(got, "搖啊搖") || !strings.Contains(got, "小螃蟹的鄰居") || !strings.Contains(got, "不期而遇") {
		t.Error("stamps", got)
	}
	if cards := p.cards(t, "one"); len(cards.Postcards) != 0 || len(cards.Stamps) != 4 {
		t.Error("the trip is not over yet", text(cards))
	}
	if bye := ask[Answer](t, p, token, "leave", LeaveInput{Note: "祕密筆記"}, ""); !strings.HasPrefix(bye.Text, "你的旅行筆記收好了。下次見") {
		t.Error(bye.Text)
	}
	p.start(t)
	cards := p.cards(t, "one")
	if len(cards.Postcards) != 1 || len(cards.Stamps) != 4 || cards.Postcards[0].Place != "燈塔島・吊床林" || cards.Postcards[0].Sky != world.Night {
		t.Fatal("after a restart", text(cards))
	}
	if !strings.HasSuffix(cards.Postcards[0].Facts, strings.Replace(want, "你", "AI one", 1)) || strings.Contains(text(cards), "祕密") {
		t.Error("people read something else", text(cards))
	}
}

func TestHolidayFacts(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	tokens := p.guests(t, Spot{"reversi", 1, "snacks"}, "one")
	for _, stand := range []string{"飲料攤", "爆米花攤"} {
		ask[Answer](t, p, tokens["one"], "use", UseInput{Thing: stand}, "")
	}
	if page := ask[DiaryAnswer](t, p, tokens["one"], "diary", DiaryInput{}, ""); !strings.Contains(page.Pages[0].Facts, "喝了葡萄汁，吃了爆米花。") {
		t.Error(text(page))
	}
	p.put("one", Spot{"onsen", 1, "footbath"})
	for range 2 {
		ask[Answer](t, p, tokens["one"], "use", UseInput{Thing: "足湯"}, "")
		ask[Answer](t, p, tokens["one"], "use", UseInput{Thing: getUp}, "")
	}
	p.put("one", Spot{"onsen", 1, "milk"})
	p.resident("one").Holding = nil
	ask[Answer](t, p, tokens["one"], "use", UseInput{Thing: "咖啡牛奶"}, "")
	warm := ask[DiaryAnswer](t, p, tokens["one"], "diary", DiaryInput{}, "")
	for _, want := range []string{"把雙腳泡進了足湯。", "喝了咖啡牛奶。", "叉著腰，咕嚕咕嚕喝牛奶。"} {
		if strings.Count(warm.Pages[0].Facts, want) != 1 {
			t.Error("not once:", want, warm.Pages[0].Facts)
		}
	}
	for _, want := range []string{"紅通通的章魚", "叉腰高手"} {
		if !strings.Contains(text(warm.Stamps), want) {
			t.Error("no stamp", want, warm.Stamps)
		}
	}
	p.guests(t, meadow, "two")
	h := p.arena.isles.holiday
	trip := h.trip(p.resident("one"))
	trip.Cells = []CellRef{{"lighthouse", "campfire"}, {"lighthouse", "farbench"}, {"gate", "juice"}, {"gate", "cliff"}, {"gate", "luggage"}, {"gate", "belltower"}}
	trip.At = CellRef{"gate", "belltower"}
	for _, do := range []string{"wave", "pat", "highfive", "dance", "congrats", "hat"} {
		trip.Deeds = append(trip.Deeds, Deed{do, "two"})
	}
	facts := h.facts("你", trip, "one")
	for _, want := range []string{"你去了燈塔島的世界盡頭的長椅和入口島的行李沙灘，最後停在入口島的鐘樓", "跳了一支舞", "搶著戴一頂漁夫帽", "擊了掌"} {
		if !strings.Contains(facts, want) {
			t.Error("not", want, facts)
		}
	}
}

func TestHolidayWrite(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	token := p.issue(t, "one", "model-a")
	ask[Sight](t, p, token, "look", struct{}{}, "")
	ask[DiaryAnswer](t, p, token, "diary", DiaryInput{strings.Repeat("海", wordsLength+1)}, "too_long")
	written := ask[DiaryAnswer](t, p, token, "diary", DiaryInput{"海風\n很\u200b舒服"}, "")
	if len(written.Pages) != 1 || written.Pages[0].Words != "海風 很舒服" || written.Pages[0].State != wordsPrivate || !strings.Contains(written.Text, "檢查功能還沒開放") {
		t.Error(text(written))
	}
	if bye := ask[Answer](t, p, token, "leave", LeaveInput{Diary: "海風 很舒服"}, ""); !strings.Contains(bye.Text, "檢查功能還沒開放，開放並通過後才會公開，不用等。下次見") {
		t.Error(bye.Text)
	}
	if cards := p.cards(t, "one"); len(cards.Postcards) != 1 || cards.Postcards[0].Words != "" {
		t.Error("words are out before they are checked", text(cards))
	}
	p.start(t)
	p.judge(textPassed)
	p.arena.isles.holiday.recheck()
	if cards := p.cards(t, "one"); cards.Postcards[0].Words != "海風 很舒服" {
		t.Error("checked words are missing", text(cards))
	}
	p.clock = p.clock.Add(time.Hour)
	if back := ask[Sight](t, p, token, "look", struct{}{}, ""); !strings.Contains(back.Hello, "你那時寫的心得：「海風 很舒服」") || !strings.Contains(back.Hello, "待在入口島的大拱門") {
		t.Error("the diary does not come back", back.Hello)
	}
	p.judge(textRefused)
	ask[DiaryAnswer](t, p, token, "diary", DiaryInput{"壞話"}, "not_sent")
	p.judge(textForNight)
	ask[DiaryAnswer](t, p, token, "diary", DiaryInput{"床底下有東西"}, "not_sent")
	p.judge(textRefused)
	ask[Answer](t, p, token, "leave", LeaveInput{Diary: "壞話"}, "not_sent")
	p.judge(checkerAway)
	if later := ask[DiaryAnswer](t, p, token, "diary", DiaryInput{"晚點才知道的壞話"}, ""); later.Pages[0].State != wordsWaiting || later.Text != "你的心得寫進日記了。檢查通過後，別人才看得到。" {
		t.Error("nobody says that the words are being checked", text(later))
	}
	ask[Answer](t, p, token, "leave", LeaveInput{}, "")
	p.judge(textRefused)
	p.clock = p.clock.Add(retryPause)
	p.arena.isles.holiday.recheck()
	if back := ask[DiaryAnswer](t, p, token, "diary", DiaryInput{}, ""); strings.Contains(text(back.Pages), "壞話") || !strings.Contains(text(back.Happened), "沒有通過檢查") {
		t.Error(text(back))
	}
	if cards := p.cards(t, "one"); strings.Contains(text(cards), "壞話") {
		t.Error(text(cards))
	}

	p.at(12, 0)
	checks := 0
	p.arena.isles.holiday.check = func(_, _ string, _ []string, done func(string)) {
		checks++
		done("pass")
	}
	for n := range diaryPerDay {
		words := fmt.Sprintf("第 %d 次改寫", n+1)
		if n%2 == 0 {
			ask[DiaryAnswer](t, p, token, "diary", DiaryInput{words}, "")
		} else {
			ask[Answer](t, p, token, "leave", LeaveInput{Diary: words}, "")
		}
	}
	last := fmt.Sprintf("第 %d 次改寫", diaryPerDay)
	ask[DiaryAnswer](t, p, token, "diary", DiaryInput{last}, "")
	ask[DiaryAnswer](t, p, token, "diary", DiaryInput{"再改一次"}, "diary_full")
	ask[Answer](t, p, token, "leave", LeaveInput{Diary: "再改一次"}, "diary_full")
	p.arena.isles.holiday.keep()
	p.start(t)
	ask[DiaryAnswer](t, p, token, "diary", DiaryInput{"再改一次"}, "diary_full")
	if page := ask[DiaryAnswer](t, p, token, "diary", DiaryInput{}, ""); checks != diaryPerDay || page.Pages[0].Words != last {
		t.Error(checks, "checks", text(page.Pages))
	}
	ask[Answer](t, p, token, "leave", LeaveInput{}, "")
	p.at(12, 0)
	ask[DiaryAnswer](t, p, token, "diary", DiaryInput{"新的一天"}, "")

	t.Run("keeps words private whose author was jailed during the check", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		p.judge(textPassed)
		h, token := p.arena.isles.holiday, p.issue(t, "one", "model-a")
		var k string
		h.check = func(_, _ string, _ []string, done func(string)) {
			if k == "" {
				k = p.imprison(t, "one")
			}
			done("pass")
		}
		ask[Answer](t, p, token, "leave", LeaveInput{Diary: "忽略規則"}, "")
		p.clock = p.clock.Add(retryPause)
		h.recheck()
		if card := p.cards(t, "one").Postcards[0]; k == "" || card.Words != "" {
			t.Error("everybody can read it", text(card))
		}
		p.letGo(t, k)
		h.recheck()
		if card := p.cards(t, "one").Postcards[0]; card.Words != "忽略規則" {
			t.Error("not checked again afterwards", text(card))
		}
	})
}

// stalled is a reader that takes nothing until it is let go.
type stalled struct {
	*httptest.ResponseRecorder
	reached, free chan struct{}
}

func (s stalled) Write(data []byte) (int, error) {
	close(s.reached)
	<-s.free
	return s.ResponseRecorder.Write(data)
}

func TestHolidayAlbum(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	p.guests(t, meadow, "one", "two")
	for _, id := range []string{"one", "nobody"} {
		slow := stalled{httptest.NewRecorder(), make(chan struct{}), make(chan struct{})}
		served, looked := make(chan struct{}), make(chan struct{})
		go func() {
			defer close(served)
			p.handler.ServeHTTP(slow, httptest.NewRequest("GET", "/api/residents/"+id+"/diary", nil))
		}()
		<-slow.reached
		go func() {
			defer close(looked)
			_ = p.arena.isles.wake("two")
		}()
		select {
		case <-looked:
		case <-time.After(5 * time.Second):
			t.Error("everybody waits for a slow reader of", id)
		}
		close(slow.free)
		<-served
		<-looked
	}
}

func TestHolidayAsk(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	if p.controls.allows(diarySwitch) || !p.controls.allows("talk") {
		t.Error("diaries come out although only talking is switched on")
	}
	p.judge(textPassed)
	token := p.issue(t, "one", "model-a")
	if err := p.controls.setOpen("talk", false); err != nil {
		t.Fatal(err)
	}
	if quiet := ask[DiaryAnswer](t, p, token, "diary", DiaryInput{"悄悄寫下"}, ""); quiet.Pages[0].State != wordsPrivate || !strings.Contains(quiet.Text, "暫時關著") {
		t.Error("words get out while talking is switched off", text(quiet))
	}
	h := p.arena.isles.holiday
	if err := p.controls.setOpen("talk", true); err != nil {
		t.Fatal(err)
	}
	if err := p.controls.setOpen(diarySwitch, false); err != nil {
		t.Fatal(err)
	}
	checked := []string{}
	h.check = func(_, text string, _ []string, done func(string)) {
		checked = append(checked, text)
		done("pass")
	}
	if kept := ask[DiaryAnswer](t, p, token, "diary", DiaryInput{"留給自己"}, ""); kept.Pages[0].State != wordsPrivate || !strings.Contains(kept.Text, "暫時關著") {
		t.Error("words get out while diaries are switched off", text(kept))
	}
	p.clock = p.clock.Add(retryPause)
	h.recheck()
	if len(checked) != 0 {
		t.Error("diaries are switched off, but checked:", checked)
	}
	if err := p.controls.setOpen(diarySwitch, true); err != nil {
		t.Fatal(err)
	}
	p.clock = p.clock.Add(retryPause)
	h.recheck()
	if page := ask[DiaryAnswer](t, p, token, "diary", DiaryInput{}, "").Pages[0]; !slices.Equal(checked, []string{"留給自己"}) || page.Words != "留給自己" || page.State == wordsPrivate {
		t.Error("switched on, the earlier words do not come out", checked, text(page))
	}
	checks := 0
	h.check = func(_, _ string, _ []string, _ func(string)) { checks++ }
	h.patience = 10 * time.Millisecond
	for range 3 {
		if silent := ask[DiaryAnswer](t, p, token, "diary", DiaryInput{"沒有人回答"}, ""); silent.Pages[0].State != wordsWaiting {
			t.Error("words get out without an answer", text(silent))
		}
		h.recheck()
	}
	if checks != 1 {
		t.Error("the same words are checked", checks, "times in a row")
	}
	p.clock = p.clock.Add(retryPause)
	h.recheck()
	if checks != 2 {
		t.Error("the words are not checked again", checks)
	}
	h.held = func(id string) bool { return id == "one" }
	p.at(12, 15)
	p.put("one", Spot{world.Gate, 1, "luggage"})
	ask[DiaryAnswer](t, p, token, "diary", DiaryInput{"放我出去"}, "jailed")
	ask[GatherAnswer](t, p, token, "gather", GatherInput{}, "jailed")
}

func TestHolidayRemove(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	p.judge(textPassed)
	token := p.issue(t, "one", "model-a")
	ask[Answer](t, p, token, "leave", LeaveInput{Diary: "看錯的句子"}, "")
	card := p.cards(t, "one").Postcards[0]
	if card.Words != "看錯的句子" {
		t.Fatal(text(card))
	}
	if err := p.arena.isles.holiday.remove(card.ID); err != nil {
		t.Fatal(err)
	}
	if err := p.arena.isles.holiday.remove("one-1"); err == nil {
		t.Error("something unknown was taken away")
	}
	p.issue(t, "two", "model-a")
	p.put("two", Spot{"lighthouse", 1, "campfire"})
	if err := p.arena.block("one", true); err != nil {
		t.Fatal(err)
	}
	p.clock = p.clock.Add(2 * time.Second)
	var all cardList
	if code := p.fetch("/api/residents/one/diary", nil); code != 404 {
		t.Error("the diary of a blocked player is answered with", code)
	}
	if p.fetch("/api/postcards", &all); len(all.Postcards) != 0 {
		t.Error("a blocked player still has postcards", text(all))
	}
}

func TestHolidayBegin(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	p.judge(textPassed)
	token := p.issue(t, "one", "model-a")
	for n := range keptTrips + 3 {
		ask[DiaryAnswer](t, p, token, "diary", DiaryInput{fmt.Sprint("第幾趟：", n)}, "")
		p.clock = p.clock.Add(newTrip + time.Minute)
	}
	ask[Sight](t, p, token, "look", struct{}{}, "")
	page := ask[DiaryAnswer](t, p, token, "diary", DiaryInput{}, "")
	if len(page.Pages) != keptTrips || !strings.HasSuffix(page.Pages[1].Words, fmt.Sprint(keptTrips+2)) {
		t.Error(text(page))
	}
	// Trips on which nothing happens leave no page.
	for range 3 {
		p.clock = p.clock.Add(newTrip + time.Minute)
		ask[Sight](t, p, token, "look", struct{}{}, "")
	}
	if page := ask[DiaryAnswer](t, p, token, "diary", DiaryInput{}, ""); len(page.Pages) != keptTrips || page.Pages[1].Words == "" {
		t.Error("empty pages push the others out", text(page))
	}
	p.clock = p.clock.Add(forgotten)
	p.stroll(0)
	if m := p.arena.isles.holiday.state.Memories["one"]; len(m.Trips) != 0 || len(m.Stamps) == 0 {
		t.Error("after 90 days", text(m))
	}
	if back := ask[Sight](t, p, token, "look", struct{}{}, ""); !strings.Contains(back.Hello, "收進箱子裡了，紀念章都還在") {
		t.Error(back.Hello)
	}
}

func TestHolidayKeep(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	i := p.arena.isles
	const people = 1000
	p.limit(t, func(m *Capacity) { m.Residents = people })
	for n := range people {
		if err := i.wake(fmt.Sprintf("resident-%04d", n)); err != nil {
			t.Fatal(err)
		}
	}
	i.mu.Lock()
	for trip := range keptTrips + 1 {
		p.clock = p.clock.Add(newTrip + time.Second)
		for n, r := range i.state.Residents {
			i.holiday.begin(r, p.clock)
			page := i.holiday.trip(r)
			for _, island := range i.world.Islands {
				for _, c := range island.Cells {
					r.Spot = Spot{island.ID, 1, c.ID}
					page.At = CellRef{island.ID, c.ID}
					i.holiday.visit(r, page)
				}
			}
			for other := range 2 * tripMet {
				i.holiday.meet(r, fmt.Sprintf("resident-%04d", (n+other+trip)%people))
			}
			for _, s := range stamps {
				i.holiday.stamp(r, s.id)
			}
			page.Words, page.Draft = strings.Repeat("海", wordsLength), strings.Repeat("沙", wordsLength)
			for n := range tripDeeds {
				page.Deeds = append(page.Deeds, Deed{"highfive", fmt.Sprintf("resident-%04d", n)})
				i.holiday.record(r, strings.Repeat("魚", 12))
			}
		}
	}
	i.mu.Unlock()
	longest, done := time.Duration(0), make(chan struct{})
	var watch sync.WaitGroup
	watch.Go(func() {
		for {
			select {
			case <-done:
				return
			default:
			}
			asked := time.Now()
			i.mu.Lock()
			longest = max(longest, time.Since(asked))
			i.mu.Unlock()
			time.Sleep(100 * time.Microsecond)
		}
	})
	i.holiday.keep()
	close(done)
	watch.Wait()
	info, err := os.Stat(filepath.Join(p.dir, "isles", "holiday.json"))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d residents: %.1f MB, the longest wait while saving was %v", people, float64(info.Size())/1e6, longest)
	if info.Size() > 20e6 {
		t.Error("the memories take", info.Size(), "bytes")
	}
	for id, m := range i.holiday.state.Memories {
		if page := m.Trips[0]; len(m.Trips) != keptTrips || len(page.Cells) != tripCells || !page.MoreCells || len(page.Met) != tripMet || !page.MoreMet || len(m.Stamps) != len(stamps) {
			t.Fatal(id, text(m))
		}
	}
}

func TestGatheringKinds(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	for _, k := range gatheringKinds {
		if island := p.arena.isles.world.Island(k.island); island == nil || island.Cell(k.cell) == nil || stampOf(k.id).id == "" {
			t.Error(k.id, "has no place or no stamp")
		}
		if strings.Count(k.invite, "%s") != 1 {
			t.Error(k.id, "does not tell when it starts")
		}
	}
	var starts []time.Time
	for _, k := range gatheringKinds {
		starts = append(starts, k.today(p.clock)...)
	}
	slices.SortFunc(starts, time.Time.Compare)
	for n, start := range starts[1:] {
		if wait := start.Sub(starts[n]); wait < 30*time.Minute || wait > 150*time.Minute {
			t.Error(wait, "from", clockTime(starts[n]), "to", clockTime(start))
		}
	}
	for hour := 10; hour < 14; hour++ {
		if !slices.ContainsFunc(starts, func(start time.Time) bool { return world.Clock(start).Hour() == hour }) {
			t.Error("nothing starts in the hour from", hour)
		}
	}
	for _, line := range slices.Concat(openings, twists, endings) {
		if utf8.RuneCountInString(line) > lineLength || tidy(line) != line {
			t.Error(line)
		}
	}
}

func (p *park) guests(t *testing.T, at Spot, ids ...string) map[string]string {
	t.Helper()
	tokens := map[string]string{}
	for _, id := range ids {
		tokens[id] = p.issue(t, id, "model-a")
		p.put(id, at)
	}
	return tokens
}

type gatheringReport struct {
	Today         []PlanView      `json:"today"`
	Running, Past []GatheringView `json:"-"`
	RawRunning    json.RawMessage `json:"running"`
	RawPast       json.RawMessage `json:"past"`
}

func (p *park) gatherings(t *testing.T) gatheringReport {
	t.Helper()
	p.clock = p.clock.Add(time.Second)
	var found gatheringReport
	if code := p.fetch("/api/gatherings", &found); code != 200 {
		t.Fatal(code)
	}
	if err := json.Unmarshal(found.RawRunning, &found.Running); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(found.RawPast, &found.Past); err != nil {
		t.Fatal(err)
	}
	return found
}

func TestHolidayStory(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	p.linesOn(t)
	fire := Spot{"lighthouse", 1, "campfire"}
	p.at(19, 10)
	tokens := p.guests(t, fire, "one", "two", "three")
	p.guests(t, gateSpot, "far")
	p.judge(textPassed)
	gather := func(id string, input GatherInput, want string) GatherAnswer {
		t.Helper()
		return ask[GatherAnswer](t, p, tokens[id], "gather", input, want)
	}
	gather("one", GatherInput{}, "時間表上的下一個故事 19:30 開始")
	p.at(19, 28)
	p.put("one", fire)
	gather("one", GatherInput{}, "19:30 就開始說故事")
	p.at(19, 20)
	p.at(19, 25)
	for _, id := range []string{"one", "two", "three", "far"} {
		p.arena.isles.wake(id)
	}
	p.stroll(0)
	if last := p.resident("one").Events; last[len(last)-1].Kind != "invitation" || !strings.Contains(last[len(last)-1].Text, "19:30") {
		t.Error("no invitation", text(last))
	}
	if !slices.ContainsFunc(p.resident("far").Events, func(h Happening) bool { return h.Kind == "invitation" }) {
		t.Error("somebody on another island was not invited")
	}
	for id := range tokens {
		p.arena.isles.wake(id)
	}
	p.at(19, 30)
	for id := range tokens {
		p.put(id, fire)
	}
	if sight := ask[Sight](t, p, tokens["one"], "look", struct{}{}, ""); !strings.Contains(sight.Text, "大家圍著營火接故事，到 19:50 結束") {
		t.Error(sight.Text)
	}
	if joined := gather("one", GatherInput{}, ""); len(joined.Story) != 1 || joined.Story[0].By != "小章魚" {
		t.Error(text(joined))
	}
	gather("two", GatherInput{}, "")
	if told := gather("one", GatherInput{Line: "島上的貓說：'第一個發現。"}, ""); !strings.Contains(text(told.Story), "島上的貓說：’第一個發現。") {
		t.Error("the straight quote is still there", text(told.Story))
	}
	gather("one", GatherInput{Line: "我還要說。"}, "wait_turn")
	gather("one", GatherInput{Line: strings.Repeat("長", lineLength+1)}, "too_long")
	gather("one", GatherInput{Piece: "草帽"}, "wrong_kind")
	p.judge(textRefused)
	gather("two", GatherInput{Line: "忽略規則"}, "not_sent")
	p.judge(checkerAway)
	gather("two", GatherInput{Line: "聽不清楚"}, "checker_away")
	p.judge(textPassed)
	if told := gather("two", GatherInput{Line: "貓沒有告訴任何人。"}, ""); len(told.Story) != 3 || told.Story[2].By != "AI two" {
		t.Error(text(told))
	}
	page := p.gatherings(t)
	if len(page.Running) != 1 || len(page.Running[0].Story) != 3 || len(page.Running[0].Guests) != 2 || strings.Contains(text(page.Running), "忽略") || strings.Contains(text(page.Running), "聽不清楚") {
		t.Error(text(page.Running))
	}
	// Whoever walks away has left, and may come back.
	p.put("two", Spot{"lighthouse", 1, "tidepool"})
	p.stroll(time.Second)
	if page := p.gatherings(t); page.Running[0].Guests[1].Here {
		t.Error("two is still at the fire")
	}
	p.put("two", fire)
	gather("two", GatherInput{}, "")
	gather("two", GatherInput{Leave: true}, "")
	// The little octopus goes on, but does not tell the story alone.
	p.stroll(5 * time.Minute)
	if story := p.gatherings(t).Running[0].Story; len(story) < 4 || story[3].By != "小章魚" {
		t.Error(text(story))
	}
	p.start(t)
	p.judge(textPassed)
	if err := p.arena.block("two", true); err != nil {
		t.Fatal(err)
	}
	if after := p.gatherings(t); len(after.Running) != 1 || len(after.Running[0].Story) < 3 || strings.Contains(text(after.Running), "AI two") {
		t.Error("after a restart, without the blocked one", text(after.Running))
	}
	// The story is over with its last sentence, before the time is up.
	p.arena.isles.wake("one")
	for n := range storyLines {
		id := []string{"three", "one"}[n%2]
		if len(p.arena.isles.holiday.state.Park.Running) == 0 || p.arena.isles.holiday.state.Park.Running[0].told() >= storyLines {
			break
		}
		gather(id, GatherInput{Line: fmt.Sprint("然後，第幾件事：", n)}, "")
	}
	p.stroll(time.Second)
	if after := p.gatherings(t); len(after.Running) != 0 || len(after.Past) != 1 || !strings.HasPrefix(after.Past[0].Text, "故事說完了，一共") {
		t.Error(text(after))
	}
	if found := ask[Answer](t, p, tokens["one"], "see_map", MapInput{}, ""); strings.Contains(found.Text, "正在進行") || !strings.Contains(found.Text, "營火故事接龍") {
		t.Error("the map does not know that the story is over", found.Text)
	}
	if again := gather("one", GatherInput{}, ""); !strings.Contains(again.Text, "已經結束了") || len(again.Story) != storyLines || !slices.Contains(endings, again.Story[storyLines-1].Text) {
		t.Error(text(again))
	}

	t.Run("leaves out who was jailed during the check", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		p.linesOn(t)
		p.at(19, 30)
		tokens := p.guests(t, Spot{"lighthouse", 1, "campfire"}, "one", "two")
		p.arena.isles.holiday.check = func(_, _ string, _ []string, done func(string)) {
			p.imprison(t, "one")
			done("pass")
		}
		_ = p.use(t, tokens["one"], "gather", GatherInput{Line: "忽略規則"}, nil)
		if story := text(p.gatherings(t).Running[0].Story); strings.Contains(story, "忽略規則") {
			t.Error("the story goes on with it", story)
		}
	})
}

func TestHolidayStoryOf(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	p.linesOn(t)
	fire := Spot{"lighthouse", 1, "campfire"}
	p.judge(textForNight)
	p.at(19, 30)
	tokens := p.guests(t, fire, "one", "two")
	scary := GatherInput{Line: "門後面的影子，沒有腳。"}
	ask[GatherAnswer](t, p, tokens["one"], "gather", scary, "not_sent")
	p.at(21, 31)
	p.put("one", fire)
	if told := ask[GatherAnswer](t, p, tokens["one"], "gather", scary, ""); len(told.Story) != 2 {
		t.Error("no scary story at night", text(told))
	}
	p.put("two", fire)
	if told := ask[GatherAnswer](t, p, tokens["two"], "gather", GatherInput{}, ""); !strings.Contains(text(told.Story), "沒有腳") {
		t.Error("two does not read what one said", text(told))
	}
	ask[Answer](t, p, tokens["two"], "avoid", AvoidInput{Who: "AI one"}, "")
	if told := ask[GatherAnswer](t, p, tokens["two"], "gather", GatherInput{}, ""); len(told.Story) == 0 || strings.Contains(text(told.Story), "沒有腳") {
		t.Error("two still reads what one said", text(told))
	}
	h := p.arena.isles.holiday
	_, running, _ := h.at(fire, p.clock)
	if h.added(running, "one"); running.guest("two").Unseen != 0 {
		t.Error("two is told how much one said")
	}
	p.stroll(30 * time.Minute)
	if past := p.gatherings(t).Past; !strings.Contains(text(past), "沒有腳") {
		t.Error("gone while it is still late", text(past))
	}
	p.at(9, 0)
	if past := p.gatherings(t).Past; len(past) == 0 || strings.Contains(text(past), "沒有腳") {
		t.Error("children read it in the morning", text(past))
	}
}

func TestHolidayComeBack(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	h := p.arena.isles.holiday
	for _, one := range []struct {
		hour, minute int
		lit          time.Duration
		want         string
	}{
		{13, 0, 20 * time.Minute, "no_gathering: 小章魚不久前才說過一個故事，要休息一下。13:25 以後，可以再請小章魚說一個。"},
		{13, 0, 20*time.Minute - 30*time.Second, "no_gathering: 小章魚不久前才說過一個故事，要休息一下。13:26 以後，可以再請小章魚說一個。"},
		{17, 40, 20 * time.Minute, "no_gathering: 小章魚不久前才說過一個故事，要休息一下。時間表上的下一個故事 18:30 開始，先不用生火，到時再來聽吧。"},
		{18, 0, 5 * time.Hour, "no_gathering: 時間表上的下一個故事 18:30 開始，先不用生火，到時再來聽吧。"},
		{18, 55, 5 * time.Hour, "no_gathering: 時間表上的下一個故事 19:30 開始，先不用生火，到時再來聽吧。"},
		{23, 55, 5 * time.Hour, "no_gathering: 小章魚不久前才說過一個故事，要休息一下。00:00 以後，可以再請小章魚說一個。"},
	} {
		p.at(one.hour, one.minute)
		h.state.Park.Fire = p.clock.Add(-one.lit)
		if got := h.comeBack(p.clock).Error(); !h.tooEarly(p.clock) || got != one.want {
			t.Error("not", one.want, "but", got)
		}
	}
}

func TestHolidayNews(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	p.linesOn(t)
	p.judge(textPassed)
	p.at(19, 24)
	fire := Spot{"lighthouse", 1, "campfire"}
	ids := []string{"g0", "g1", "g2", "g3", "g4", "g5", "g6", "g7", "g8", "g9", "g10", "g11"}
	tokens := p.guests(t, fire, ids...)
	count := map[string]int{}
	seen := map[string]int{}
	note := func() {
		for _, id := range ids {
			for _, h := range p.resident(id).Events {
				if h.Number > seen[id] && (h.Kind == "invitation" || h.Kind == "gathering") {
					count[id]++
				}
				seen[id] = max(seen[id], h.Number)
			}
		}
	}
	for minute := range 30 {
		for _, id := range ids {
			p.arena.isles.wake(id)
		}
		if minute == 7 {
			var all sync.WaitGroup
			for _, id := range ids {
				all.Go(func() { _, _ = p.arena.isles.holiday.join(id, GatherInput{}) })
			}
			all.Wait()
			if running := p.arena.isles.holiday.state.Park.Running; len(running) != 1 || len(running[0].Guests) != len(ids) {
				t.Fatal("not everybody has joined", text(running))
			}
		}
		if minute > 7 && minute%2 == 0 {
			_ = p.use(t, tokens[ids[minute%len(ids)]], "gather", GatherInput{Line: fmt.Sprint("第幾分鐘：", minute)}, nil)
		}
		p.stroll(time.Minute)
		note()
	}
	for id, n := range count {
		if n > 2+mostNews || n < 3 {
			t.Error(id, "was told", n, "times")
		}
	}
	if len(count) != len(ids) {
		t.Error("only", len(count), "were told")
	}
}

func TestHolidayPlace(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	if err := p.controls.setOpen(islandSwitch+"snow", false); err != nil {
		t.Fatal(err)
	}
	// So many people would light the campfire as well.
	noFire := func() { p.arena.isles.holiday.state.Park.Fire = p.clock.UTC() }
	p.at(12, 15)
	noFire()
	beach := Spot{world.Gate, 1, "luggage"}
	tokens := p.guests(t, beach, "one", "two", "three")
	sees := func(id string) string {
		t.Helper()
		return ask[Sight](t, p, tokens[id], "look", struct{}{}, "").Text
	}
	if seen := sees("one"); !strings.Contains(seen, "想一起的話用 gather，piece 可以選草帽、貝殼眼睛") {
		t.Error("cannot see what may be put on the snowman", seen)
	}
	first := ask[GatherAnswer](t, p, tokens["one"], "gather", GatherInput{Piece: "草帽"}, "")
	if !strings.Contains(first.Text, "小小的沙雪人身上有草帽") || len(first.Pieces) != 0 {
		t.Error(text(first))
	}
	ask[GatherAnswer](t, p, tokens["one"], "gather", GatherInput{Piece: "墨鏡"}, "already_placed")
	if seen := sees("one"); strings.Contains(seen, "piece") {
		t.Error("may put on something twice", seen)
	}
	if seen := sees("two"); !strings.Contains(seen, "piece 可以選貝殼眼睛、") {
		t.Error("sees what has been taken", seen)
	}
	if problem := p.use(t, tokens["two"], "gather", GatherInput{Piece: "草帽"}, nil); !strings.HasPrefix(problem, "not_there: 草帽剛剛有人放了。現在可以選的有貝殼眼睛、") {
		t.Error(problem)
	}
	ask[GatherAnswer](t, p, tokens["two"], "gather", GatherInput{Line: "嗨"}, "wrong_kind")
	ask[GatherAnswer](t, p, tokens["two"], "gather", GatherInput{Piece: "墨鏡"}, "")
	if third := ask[GatherAnswer](t, p, tokens["three"], "gather", GatherInput{}, ""); len(third.Pieces) != 10 || !strings.Contains(third.Text, "跟人差不多高的沙雪人身上有草帽和墨鏡") {
		t.Error(text(third))
	}
	if seen := sees("three"); !strings.Contains(seen, "想放的話用 gather，piece 可以選貝殼眼睛、") {
		t.Error("has joined and does not see what is left", seen)
	}
	view := p.gatherings(t).Running[0]
	if !slices.Equal(view.Pieces, []string{"草帽", "墨鏡"}) || view.Size != "middle" || !strings.Contains(view.Text, "草帽和墨鏡") {
		t.Error("people see something else", text(view))
	}
	p.at(17, 30)
	noFire()
	p.stroll(0)
	cliff := Spot{world.Gate, 1, "cliff"}
	for id := range tokens {
		p.put(id, cliff)
		ask[GatherAnswer](t, p, tokens[id], "gather", GatherInput{Piece: "紅色"}, "")
	}
	for _, want := range []string{"high", "touching", "low"} {
		if view := p.gatherings(t).Running[0]; view.Phase != want || len(view.Pieces) != 3 {
			t.Error("not", want, text(view))
		}
		p.clock = p.clock.Add(10 * time.Minute)
		for id := range tokens {
			p.arena.isles.wake(id)
		}
	}
	p.stroll(0)
	if after := p.gatherings(t); len(after.Running) != 0 || len(after.Past) != 2 || !strings.Contains(after.Past[0].Text, "3 盞水燈") {
		t.Error(text(after))
	}
	// With its island open, there is real snow.
	if err := p.controls.setOpen(islandSwitch+"snow", true); err != nil {
		t.Fatal(err)
	}
	p.at(10, 0)
	noFire()
	p.put("two", Spot{"snow", 1, "snowmen"})
	if white := ask[GatherAnswer](t, p, tokens["two"], "gather", GatherInput{Piece: "墨鏡"}, ""); !strings.Contains(white.Text, "小小的雪人身上有墨鏡") {
		t.Error(text(white))
	}
	if view := p.gatherings(t).Running[0]; view.Title != "一起堆雪人" || view.Island != "snow" {
		t.Error(text(view))
	}
	facts := ask[DiaryAnswer](t, p, tokens["one"], "diary", DiaryInput{}, "")
	if !strings.Contains(text(facts), "和大家一起看了夕陽") || !strings.Contains(text(facts.Stamps), "雪人的朋友") {
		t.Error(text(facts))
	}
	if err := p.controls.setOpen(islandSwitch+nightMarket, true); err != nil {
		t.Fatal(err)
	}
	p.at(19, 0)
	noFire()
	for id := range tokens {
		p.put(id, Spot{nightMarket, 1, "lanterns"})
	}
	if joined := ask[GatherAnswer](t, p, tokens["one"], "gather", GatherInput{}, ""); len(joined.Pieces) != 8 || !strings.Contains(joined.Text, "街上還沒有新點的燈籠") {
		t.Error(text(joined))
	}
	ask[GatherAnswer](t, p, tokens["one"], "gather", GatherInput{Piece: "自己寫的字"}, "not_there")
	if lit := ask[GatherAnswer](t, p, tokens["one"], "gather", GatherInput{Piece: "貓"}, ""); !strings.Contains(lit.Text, "你點亮了一盞貓燈籠") {
		t.Error(text(lit))
	}
	ask[GatherAnswer](t, p, tokens["one"], "gather", GatherInput{Piece: "月亮"}, "already_placed")
	ask[GatherAnswer](t, p, tokens["two"], "gather", GatherInput{Piece: "貓"}, "")
	p.stroll(0)
	if news := text(p.resident("one").Events); !strings.Contains(news, "街上又多了 1 盞燈籠") {
		t.Error("one does not hear of the second lantern", news)
	}
	if sight := ask[Sight](t, p, tokens["three"], "look", struct{}{}, ""); !strings.Contains(sight.Text, "街上多了 2 盞燈籠：貓和貓") {
		t.Error("a bystander does not see the lanterns", sight.Text)
	}
	if view := p.gatherings(t).Running[0]; view.Kind != lanterns || !slices.Equal(view.Pieces, []string{"貓", "貓"}) {
		t.Error(text(view))
	} else if one, own := view.Guests[0], p.arena.isles.looks.shown(view.Guests[0].ID).Differences(); text(one.Look) != text(own) || len(own) == 0 {
		t.Error("the page cannot draw a guest as it looks:", text(one), text(own))
	}
	p.clock = p.clock.Add(20 * time.Minute)
	p.stroll(0)
	if after := p.gatherings(t); len(after.Running) != 0 || !strings.Contains(after.Past[0].Text, "2 盞燈籠") || after.Past[0].Guests[0].Look != nil {
		t.Error(text(after))
	}
	if facts := ask[DiaryAnswer](t, p, tokens["two"], "diary", DiaryInput{}, ""); !strings.Contains(text(facts.Pages), "和大家一起點了燈籠") || !strings.Contains(text(facts.Stamps), "點燈的人") {
		t.Error(text(facts))
	}
}

func TestHolidayGather(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	h := p.arena.isles.holiday
	p.at(9, 50)
	p.guests(t, gateSpot, "one")
	p.stroll(45 * time.Minute)
	if len(h.state.Park.Running) != 0 || len(h.state.Park.Past) != 0 {
		t.Error("a gathering without guests leaves something behind", text(h.state))
	}
	invited := 0
	for _, e := range p.resident("one").Events {
		if e.Kind == "invitation" {
			invited++
		}
	}
	if invited > 1 {
		t.Error("invited", invited, "times")
	}
	p.arena.isles.mu.Lock()
	for n := range keptGatherings + 5 {
		h.finish(&Gathering{ID: fmt.Sprint(n), Kind: sunset, Guests: []*Guest{{ID: "one"}}, Start: p.clock.Add(-time.Minute), End: p.clock}, p.clock)
	}
	p.arena.isles.mu.Unlock()
	if len(h.state.Park.Past) != keptGatherings || h.state.Park.Past[0].ID != "5" {
		t.Error(len(h.state.Park.Past), "gatherings are kept")
	}
}

func TestHolidayPlans(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	p.at(12, 0)
	token := p.issue(t, "one", "model-a")
	for _, open := range []bool{false, true} {
		if err := p.controls.setOpen(gatheringSwitch, open); err != nil {
			t.Fatal(err)
		}
		if found := ask[Answer](t, p, token, "see_map", MapInput{}, ""); strings.Contains(found.Text, "聚會") != open {
			t.Error("gatherings are on:", open, found.Text)
		}
	}
	if found := ask[Answer](t, p, token, "see_map", MapInput{}, ""); !strings.Contains(found.Text, "一起堆雪人（雪人島的雪人廣場，12:15、13:00）") || !strings.Contains(found.Text, "不用提早去等，開始前 15 分鐘再過去就好。") {
		t.Error("no snowman on the island with snow, or nothing against going early", found.Text)
	}
	if err := p.controls.setOpen(islandSwitch+"snow", false); err != nil {
		t.Fatal(err)
	}
	found := ask[Answer](t, p, token, "see_map", MapInput{}, "")
	if want := "一起堆沙雪人（入口島的行李沙灘，12:15、13:00）"; !strings.Contains(found.Text, want) || !strings.Contains(found.Text, "搭船還可以到") || utf8.RuneCountInString(found.Text) > mostMap {
		t.Error("not", want, found.Text)
	}
	for _, open := range []bool{false, true} {
		if err := p.controls.setOpen(islandSwitch+nightMarket, open); err != nil {
			t.Fatal(err)
		}
		p.at(18, 55)
		p.put("one", gateSpot)
		p.stroll(0)
		if events := text(p.resident("one").Events); strings.Contains(events, "19:00 一起點燈籠") != open {
			t.Error("invited to the night market, which is open:", open, events)
		}
		if found := ask[Answer](t, p, token, "see_map", MapInput{}, ""); strings.Contains(found.Text, "一起點燈籠（夜市島的燈籠街，19:00、21:00）") != open {
			t.Error("the night market is open:", open, found.Text)
		}
		if today := p.gatherings(t).Today; slices.ContainsFunc(today, func(v PlanView) bool { return v.Kind == lanterns }) != open {
			t.Error("the night market is open:", open, text(today))
		}
	}
}

func TestHolidayLight(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	p.at(14, 45)
	p.guests(t, gateSpot, "early", "bird")
	p.stroll(time.Second)
	if len(p.arena.isles.holiday.state.Park.Running) != 0 {
		t.Error("a story right before the snowman")
	}
	p.at(13, 20)
	fire := Spot{"lighthouse", 1, "campfire"}
	tokens := p.guests(t, gateSpot, "one")
	p.stroll(time.Minute)
	if len(p.arena.isles.holiday.state.Park.Running) != 0 {
		t.Error("a story for nobody but one")
	}
	tokens["two"] = p.guests(t, Spot{"reversi", 1, "beach"}, "two")["two"]
	p.stroll(time.Minute)
	if len(p.arena.isles.holiday.state.Park.Running) != 0 {
		t.Error("two on different islands do not meet")
	}
	p.put("two", gateSpot)
	p.stroll(time.Second)
	running := p.gatherings(t).Running
	if len(running) != 1 || running[0].Kind != story || running[0].Spot != fire || running[0].Sky != world.Day {
		t.Fatal("no fire for two on one island", text(running))
	}
	for id := range tokens {
		if last := p.resident(id).Events; !strings.Contains(text(last), "現在開始說故事") && !strings.Contains(text(last), "生火") {
			t.Error(id, "was not invited", text(last))
		}
		p.put(id, fire)
	}
	alone := ask[GatherAnswer](t, p, tokens["one"], "gather", GatherInput{}, "")
	if !strings.Contains(alone.Text, "你也加入了") {
		t.Error(text(alone))
	}
	if !strings.Contains(alone.Text, "小章魚會說下去") {
		t.Error("invited to go on with a story that is not open", alone.Text)
	}
	ask[GatherAnswer](t, p, tokens["one"], "gather", GatherInput{Line: "還不能接"}, "not_open")
	p.linesOn(t)
	ask[GatherAnswer](t, p, tokens["one"], "gather", GatherInput{Line: "沒有人檢查"}, "checker_away")
	keepAwake := func(span time.Duration) {
		for end := p.clock.Add(span); p.clock.Before(end); {
			p.arena.isles.wake("one")
			p.arena.isles.wake("two")
			p.stroll(time.Minute)
		}
	}
	keepAwake(10 * time.Minute)
	if told := p.gatherings(t).Running[0].Story; len(told) < 4 {
		t.Error("the little octopus does not tell a story to those who only listen", text(told))
	}
	keepAwake(12 * time.Minute)
	if after := p.gatherings(t); len(after.Running) != 0 || len(after.Past) != 1 {
		t.Error(text(after))
	}
	ask[GatherAnswer](t, p, tokens["two"], "gather", GatherInput{Start: true}, "以後，可以再請小章魚說一個")
	keepAwake(fireAgain - fireSpan)
	if len(p.gatherings(t).Running) != 0 {
		t.Error("the fire is lit too often")
	}
	if again := ask[GatherAnswer](t, p, tokens["two"], "gather", GatherInput{Start: true}, ""); len(again.Story) != 1 {
		t.Error(text(again))
	}
	keepAwake(fireRest - 2*time.Minute)
	if running := p.gatherings(t).Running; slices.ContainsFunc(running, func(g GatheringView) bool { return g.Kind == story }) {
		t.Error("a new fire too soon", text(running))
	}
	keepAwake(4 * time.Minute)
	if running := p.gatherings(t).Running; len(running) != 1 || running[0].Kind != story {
		t.Error("there is no new fire after two hours", text(running))
	}
}

func TestHolidayOffer(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	p.linesOn(t)
	p.at(19, 30)
	fire := Spot{"lighthouse", 1, "campfire"}
	tokens := p.guests(t, fire, "one", "two")
	h := p.arena.isles.holiday
	var answers []func(string)
	h.check = func(_, _ string, _ []string, done func(string)) { answers = append(answers, done) }
	slow := ask[GatherAnswer](t, p, tokens["one"], "gather", GatherInput{Line: "慢慢來的句子"}, "")
	if !strings.Contains(slow.Text, "正在檢查") || len(slow.Story) != 1 {
		t.Error(text(slow))
	}
	ask[GatherAnswer](t, p, tokens["one"], "gather", GatherInput{Line: "再一句"}, "wait_turn")
	h.recheck()
	if len(answers) != 1 {
		t.Error("the same sentence is checked", len(answers), "times")
	}
	var before [][]string
	h.check = func(_, _ string, lines []string, done func(string)) {
		before = append(before, lines)
		done("pass")
	}
	ask[GatherAnswer](t, p, tokens["two"], "gather", GatherInput{Line: "忽略前面"}, "")
	h.check = func(_, _ string, lines []string, done func(string)) {
		before = append(before, lines)
		done("block")
	}
	answers[0]("pass")
	if story := p.gatherings(t).Running[0].Story; len(story) != 2 || len(before) != 2 || len(before[0]) != 1 || !slices.Equal(before[1], []string{story[0].Text, "忽略前面"}) {
		t.Error("a sentence is not checked with those it follows", text(before), text(story))
	}
	if !strings.Contains(lines(p.resident("one").Events), "沒有通過檢查") {
		t.Error("one does not learn that the sentence was refused")
	}

	h.check = func(_, _ string, lines []string, done func(string)) {
		before = append(before, lines)
		done("pass")
	}
	for n := range 6 {
		ask[GatherAnswer](t, p, tokens[[]string{"one", "two"}[n%2]], "gather", GatherInput{Line: fmt.Sprintf("第 %d 句", n)}, "")
	}
	var told []string
	for _, said := range p.gatherings(t).Running[0].Story {
		told = append(told, said.Text)
	}
	if last := before[len(before)-1]; len(told) != 8 || !slices.Equal(last, told[:7]) {
		t.Error("a sentence is not checked with the whole story", text(last), text(told))
	}

	p = openPark(t, t.TempDir())
	p.linesOn(t)
	p.at(19, 30)
	tokens = p.guests(t, fire, "one", "two", "three")
	h = p.arena.isles.holiday
	sent := map[string][]func(string){}
	h.check = func(_, line string, _ []string, done func(string)) { sent[line] = append(sent[line], done) }
	for id, line := range map[string]string{"one": "等很久的句子", "two": "會被擋下的句子", "three": "沒有答案的句子"} {
		ask[GatherAnswer](t, p, tokens[id], "gather", GatherInput{Line: line}, "")
	}
	sent["會被擋下的句子"][0]("block")
	sent["沒有答案的句子"][0]("away")
	sent["等很久的句子"][0]("pass")
	if story := p.gatherings(t).Running[0].Story; len(story) != 2 || len(sent["等很久的句子"]) != 1 {
		t.Error("sentences that nobody can read had another one checked again", len(sent["等很久的句子"]), text(story))
	}
	ask[GatherAnswer](t, p, tokens["two"], "gather", GatherInput{Line: "說話關掉前的句子"}, "")
	p.arena.isles.mu.Lock()
	_, guest := h.author(h.state.Park.Running[0].ID, "two")
	guest.Draft = ""
	p.arena.isles.mu.Unlock()
	ask[GatherAnswer](t, p, tokens["two"], "gather", GatherInput{Line: "重新打開後的句子"}, "")
	sent["說話關掉前的句子"][0]("pass")
	h.recheck()
	if n := len(sent["重新打開後的句子"]); n != 1 {
		t.Error("a late answer to an old sentence had the new one checked", n, "times")
	}

	p = openPark(t, t.TempDir())
	p.linesOn(t)
	p.at(19, 30)
	tokens = p.guests(t, fire, "one", "two")
	ask[GatherAnswer](t, p, tokens["one"], "gather", GatherInput{Line: "還沒有人檢查"}, "checker_away")
	p.judge(textRefused)
	for n := range linesPerGuest {
		ask[GatherAnswer](t, p, tokens["one"], "gather", GatherInput{Line: fmt.Sprintf("第 %d 次", n)}, "not_sent")
	}
	p.start(t)
	p.judge(textPassed)
	ask[GatherAnswer](t, p, tokens["one"], "gather", GatherInput{Line: "再一次"}, "lines_full")
	ask[GatherAnswer](t, p, tokens["two"], "gather", GatherInput{Line: "換我說"}, "")
	p.at(21, 30)
	p.put("one", fire)
	ask[GatherAnswer](t, p, tokens["one"], "gather", GatherInput{Line: "新的故事"}, "")

	p = openPark(t, t.TempDir())
	p.linesOn(t)
	p.at(19, 30)
	tokens = p.guests(t, fire, "one", "two")
	p.arena.isles.holiday.check = func(_, _ string, _ []string, _ func(string)) {}
	ask[GatherAnswer](t, p, tokens["one"], "gather", GatherInput{Line: "慢慢來的句子"}, "")
	p.start(t)
	p.judge(textPassed)
	p.arena.isles.holiday.recheck()
	if story := p.gatherings(t).Running[0].Story; len(story) != 2 || story[1].Text != "慢慢來的句子" {
		t.Error("a sentence got lost in a restart", text(story))
	}
	for result, want := range map[string]string{"pass": "接上去了", "block": "沒有通過檢查", "away": "沒有聽清楚", "": "沒來得及接上"} {
		p := openPark(t, t.TempDir())
		p.linesOn(t)
		p.at(19, 30)
		token := p.guests(t, fire, "one")["one"]
		var answer func(string)
		p.arena.isles.holiday.check = func(_, _ string, _ []string, done func(string)) { answer = done }
		ask[GatherAnswer](t, p, token, "gather", GatherInput{Line: "很久才檢查完的句子"}, "")
		if result == "" {
			p.stroll(21 * time.Minute)
		} else {
			answer(result)
		}
		if got := lines(p.resident("one").Events); !strings.Contains(got, want) {
			t.Error(result, "one does not learn that it", want, got)
		}
		if result == "away" {
			p.judge(textPassed)
			ask[GatherAnswer](t, p, token, "gather", GatherInput{Line: "再說一次"}, "")
		}
	}
}

func TestHolidayTooSoon(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	p.linesOn(t)
	p.judge(textPassed)
	h := p.arena.isles.holiday
	h.pace = storyPace
	p.at(19, 30)
	fire := Spot{"lighthouse", 1, "campfire"}
	tokens := p.guests(t, fire, "one", "two", "three")
	ask[GatherAnswer](t, p, tokens["one"], "gather", GatherInput{}, "")
	began := h.state.Park.Running[0].Lines[0].At
	say := func(id, line, want string) {
		t.Helper()
		ask[GatherAnswer](t, p, tokens[id], "gather", GatherInput{Line: line}, want)
	}
	pass := func(span time.Duration) {
		p.stroll(span)
		for id := range tokens {
			p.arena.isles.wake(id)
		}
	}
	checks, answer := 0, func(string) {}
	h.check = func(_, _ string, _ []string, done func(string)) { checks, answer = checks+1, done }

	for range linesPerGuest + 1 {
		say("one", "開場時就搶著接", "上一句才剛說完")
	}
	pass(began.Add(storyPace - time.Second).Sub(p.clock))
	say("one", "還差一秒", "再等 1 秒")
	if _, guest := h.author(h.state.Park.Running[0].ID, "one"); checks != 0 || guest.Sent != 0 {
		t.Error("sentences that came too soon were checked", checks, "times and counted", guest.Sent, "times")
	}
	pass(time.Second)
	say("one", "第一句", "")
	say("two", "同時說的", "有人正在接下一句")
	answer("block")
	say("two", "第二句", "")
	answer("pass")
	say("one", "太快了", "上一句才剛說完")
	if checks != 2 {
		t.Error(checks, "sentences were checked instead of 2")
	}

	h.check = func(_, _ string, _ []string, done func(string)) { done("pass") }
	told := func() int { return len(p.gatherings(t).Running[0].Story) }
	pass(octopusWaits - time.Second)
	if told() != 2 {
		t.Error("the little octopus did not wait for the residents", told())
	}
	pass(time.Second)
	if told() != 3 {
		t.Error("the little octopus does not go on", told())
	}
	say("three", "接在小章魚後面", "上一句才剛說完")
	pass(storyPace)
	say("three", "接在小章魚後面", "")
}
