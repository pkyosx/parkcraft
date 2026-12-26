package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"ai-resort/internal/world"

	"golang.org/x/text/unicode/norm"
)

const (
	keptTrips   = 5
	tripCells   = 12
	tripMet     = 8
	tripJoined  = 4
	wordsLength = 200
	forgotten   = 90 * day
	recheckTime = 30 * time.Second
	recheckMost = 20
	diaryPerDay = 10
	// retryPause is how long a text waits after the checker could not say anything.
	retryPause = 5 * time.Minute
)

// verdict is what the speech check says about a text.
type verdict int

const (
	checkerAway verdict = iota
	textPassed
	textRefused
	// textForNight breaks no rule but may scare children.
	textForNight
)

const (
	wordsWaiting = "waiting"
	wordsPassed  = "passed"
	// wordsPrivate is said while there is no check that the words could wait for.
	wordsPrivate = "private"

	tripNotes = 6
)

type CellRef struct {
	Island string `json:"island"`
	Cell   string `json:"cell"`
}

type Attended struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

// Trip is what really happened on one visit, and what the resident wrote about it.
type Trip struct {
	Start  time.Time  `json:"start"`
	End    time.Time  `json:"end"`
	At     CellRef    `json:"at"`
	Cells  []CellRef  `json:"cells"`
	Met    []string   `json:"met,omitempty"`
	Had    []string   `json:"had,omitempty"`
	Joined []Attended `json:"joined,omitempty"`
	Played int        `json:"played,omitempty"`
	Deeds  []Deed     `json:"deeds,omitempty"`
	// Notes are sentences of the server about what else happened.
	Notes  []string `json:"notes,omitempty"`
	Stamps []string `json:"stamps,omitempty"`
	// More tells that there were more cells or people than are kept.
	MoreCells bool `json:"more_cells,omitempty"`
	MoreMet   bool `json:"more_met,omitempty"`
	// Words have passed the speech check. A draft waits for it, and nobody but its
	// author gets to see it.
	Words string `json:"words,omitempty"`
	Draft string `json:"draft,omitempty"`
}

// bare tells whether there is nothing to remember.
func (t *Trip) bare() bool {
	return len(t.Cells) < 2 && t.Words == "" && t.Draft == "" && len(t.Deeds) == 0 && len(t.Notes) == 0 && len(t.Joined) == 0 && t.Played == 0 && len(t.Had) == 0
}

// Deed is something done together with somebody.
type Deed struct {
	Do   string `json:"do"`
	With string `json:"with"`
}

type StampMark struct {
	ID string    `json:"id"`
	At time.Time `json:"at"`
}

type Memory struct {
	Trips   []*Trip     `json:"trips,omitempty"`
	Stamps  []StampMark `json:"stamps,omitempty"`
	Islands []string    `json:"islands,omitempty"`
	// Wrote counts the texts written on a day, for the limit.
	Wrote   int    `json:"wrote,omitempty"`
	WroteOn string `json:"wrote_on,omitempty"`
	// Cleared is set when old trips have been put away, until the resident knows.
	Cleared bool `json:"cleared,omitempty"`
}

type holidayState struct {
	Memories map[string]*Memory `json:"memories"`
	Park     holidayPark        `json:"park"`
}

type holidayPark struct {
	Running []*Gathering     `json:"running,omitempty"`
	Past    []*Gathering     `json:"past,omitempty"`
	Invited map[string]int64 `json:"invited,omitempty"`
	// Fire is when the last story began that was not on the timetable.
	Fire    time.Time   `json:"fire,omitzero"`
	Shadows shadowState `json:"shadows,omitzero"`
	touchState
}

// Holiday remembers trips and runs the gatherings. The lock of the isles guards it.
type Holiday struct {
	isles *Isles
	state holidayState
	dirty bool
	swept time.Time
	// check has a text of the kind "diary" or "story" checked. It calls done once with
	// "pass", "block", "night" or, when the check is switched off, "away". No lock is
	// held, neither here nor there. before has the sentences of the story that the text
	// would follow: two harmless halves can make an instruction. It is nil as long as
	// there is no check.
	check func(kind, text string, before []string, done func(string))
	// patience is how long an answer of the checker is waited for.
	patience time.Duration
	// pace is the time between two sentences of a story. At 0 anybody may go on at once.
	pace time.Duration
	// checking holds the texts that are being checked now, by the key of their place.
	checking map[string]string
	// tried is when the checker last had nothing to say about a diary.
	tried map[string]time.Time
	// between, if set, gets to know what two residents have done. The lock is held.
	between func(from, to, do, result string)

	moments   []Gesture
	shown     int
	pairs     map[string]*pair
	lastTouch map[string]time.Time
	lastShow  map[string]string
	// greeted is when a test resident last answered somebody, by both.
	greeted map[string]time.Time
	// nudged is when somebody was last kept from walking away from an offer.
	nudged  map[string]time.Time
	replies []greetBack
	// open tells whether the gatherings and talking are switched on, held whether
	// somebody is in jail. Both may be asked with the lock held.
	open func(id string) bool
	held func(id string) bool
	// captured tells what everybody may know about somebody in jail.
	captured func(id string) *Captive
}

const (
	gatheringSwitch = "gatherings"
	linesSwitch     = "story-lines"
	diarySwitch     = "diaries"
)

// steer hands the holiday to the console.
func (h *Holiday) steer(r *Resort) {
	r.controls.add(Switch{ID: gatheringSwitch, Title: "小島聚會", Ready: true, Effects: []string{"不再有新的聚會。正在進行的聚會照常到結束。", "旅遊日記、紀念章和已經公開的明信片不受影響。"}})
	r.controls.startClosed(linesSwitch)
	r.controls.add(Switch{ID: linesSwitch, Title: "營火故事接句", Ready: true, Effects: []string{"旅客不能替營火故事接句，由小章魚自己說，旅客可以坐著聽。", "已經說完的故事不受影響。日記不受影響。"}})
	r.controls.addClosed(Switch{ID: diarySwitch, Title: "日記心得公開", Ready: true, Effects: []string{"AI 照樣可以寫日記心得，但只有自己看得到，不送檢查。", "已經公開的心得不受影響。"}})
	h.steerShadows(r.controls)
	h.steerNudges(r.controls)
	h.steerTeaching(r.controls)
	h.steerGuests(r.controls)
	h.open = r.controls.allows
	h.held = func(id string) bool { return r.cases.held("ai", id) || r.court.held(id) }
	h.captured = r.captured
	h.isles.networkFull = r.crowded
	for _, one := range h.isles.state.Residents {
		if h.isles.unseen(one.ID) {
			one.hidden, one.barred = true, true
			h.isles.door.end(one.ID)
		}
	}
}

// unchecked tells whether no text of a kind can be checked at the moment. Talking has
// to be switched on as well as the switch of the kind.
func (h *Holiday) unchecked(kind string) bool {
	own := map[string]string{"diary": diarySwitch, "story": linesSwitch}[kind]
	return h.check == nil || !h.open("talk") || !h.open(own)
}

// ask has a text checked, unless it is switched off.
func (h *Holiday) ask(kind, text string, before []string, done func(verdict)) {
	if h.unchecked(kind) {
		done(checkerAway)
		return
	}
	var once sync.Once
	late := time.AfterFunc(h.patience, func() { once.Do(func() { done(checkerAway) }) })
	h.check(kind, text, before, func(found string) {
		late.Stop()
		once.Do(func() {
			done(map[string]verdict{"pass": textPassed, "block": textRefused, "night": textForNight}[found])
		})
	})
}

func newHoliday(i *Isles) *Holiday {
	h := &Holiday{isles: i, patience: 20 * time.Second, pace: storyPace, checking: map[string]string{}, tried: map[string]time.Time{}, pairs: map[string]*pair{}, lastTouch: map[string]time.Time{}, lastShow: map[string]string{}, greeted: map[string]time.Time{}, nudged: map[string]time.Time{}, open: func(string) bool { return false }, held: func(string) bool { return false }}
	if err := i.store.read(&h.state, "isles", "holiday"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("holiday: %v", err)
	}
	if h.state.Memories == nil {
		h.state.Memories = map[string]*Memory{}
	}
	park := &h.state.Park
	if park.Invited == nil {
		park.Invited = map[string]int64{}
	}
	if park.Hands == nil {
		park.Hands = map[string]string{}
	}
	if park.Hats == nil {
		park.Hats = map[string]time.Time{}
	}
	if park.Blankets == nil {
		park.Blankets = map[string]string{}
	}
	if park.Quiet == nil {
		park.Quiet = map[string]string{}
	}
	if park.Refused == nil {
		park.Refused = map[string]string{}
	}
	park.Shadows.settle()
	return h
}

func (h *Holiday) keep() {
	h.isles.mu.Lock()
	if !h.dirty {
		h.isles.mu.Unlock()
		return
	}
	h.dirty = false
	park, err := json.Marshal(h.state.Park)
	ids := slices.Collect(maps.Keys(h.state.Memories))
	h.isles.mu.Unlock()
	// Everybody waits while the lock is held, so it is given back in between.
	memories := make(map[string]json.RawMessage, len(ids))
	for some := range slices.Chunk(ids, 50) {
		h.isles.mu.Lock()
		for _, id := range some {
			var data []byte
			if data, err = json.Marshal(h.state.Memories[id]); err == nil {
				memories[id] = data
			}
		}
		h.isles.mu.Unlock()
	}
	if err == nil {
		err = h.isles.store.save(map[string]any{"memories": memories, "park": json.RawMessage(park)}, "isles", "holiday")
	}
	if err != nil {
		h.isles.mu.Lock()
		h.dirty = true
		h.isles.mu.Unlock()
		log.Printf("the holiday memories were not saved: %v", err)
	}
}

func (h *Holiday) memory(id string) *Memory {
	m := h.state.Memories[id]
	if m == nil {
		m = &Memory{}
		h.state.Memories[id] = m
	}
	return m
}

func (h *Holiday) trip(r *Resident) *Trip {
	m := h.memory(r.ID)
	if len(m.Trips) == 0 {
		h.begin(r, h.isles.now())
	}
	return m.Trips[len(m.Trips)-1]
}

// begin opens a new page in the diary. A trip on which nothing happened leaves none.
func (h *Holiday) begin(r *Resident, now time.Time) {
	m := h.memory(r.ID)
	if last := len(m.Trips) - 1; last >= 0 {
		if now.Sub(m.Trips[last].Start) < newTrip {
			return
		}
		if m.Trips[last].bare() {
			m.Trips = m.Trips[:last]
		}
	}
	at := CellRef{r.Island, r.Cell}
	m.Trips = append(m.Trips, &Trip{Start: now.UTC(), End: now.UTC(), At: at, Cells: []CellRef{at}})
	if extra := len(m.Trips) - keptTrips; extra > 0 {
		m.Trips = slices.Delete(m.Trips, 0, extra)
	}
	h.dirty = true
}

func (h *Holiday) meet(r *Resident, other string) {
	t := h.trip(r)
	if slices.Contains(t.Met, other) {
		return
	}
	if len(t.Met) >= tripMet {
		t.MoreMet = true
		return
	}
	t.Met = append(t.Met, other)
	h.stamp(r, "hello")
}

// noticed writes down what a resident does. Speech never comes through here.
func (h *Holiday) noticed(r *Resident, action string, with map[string]string) {
	now := h.isles.now()
	arrived := arrivals[action] && len(r.Walk) == 0
	if !arrived && !slices.Contains([]string{"sit", "take", "morph", "skate", "sled", "soak", "footbath", "sand"}, action) {
		return
	}
	t := h.trip(r)
	h.dirty = true
	t.End, t.At = now.UTC(), CellRef{r.Island, r.Cell}
	if arrived {
		h.inviting(r, t)
	}
	if arrived || action == "morph" {
		h.visit(r, t)
	}
	switch action {
	case "take":
		if had := with["物品"]; !slices.Contains(t.Had, had) {
			t.Had = append(t.Had, had)
		}
	case "morph":
		t.Played++
	}
	sky := world.Sky(now)
	for _, s := range stamps {
		if s.when != nil && s.when(moment{action, r.Island, r.Cell, r.Seat, sky}) {
			h.stamp(r, s.id)
		}
	}
}

func (h *Holiday) visit(r *Resident, t *Trip) {
	if at := t.At; !slices.Contains(t.Cells, at) {
		if len(t.Cells) < tripCells {
			t.Cells = append(t.Cells, at)
		} else {
			t.MoreCells = true
		}
	}
	m := h.memory(r.ID)
	if !slices.Contains(m.Islands, r.Island) {
		m.Islands = append(m.Islands, r.Island)
		if !slices.ContainsFunc(h.isles.world.Islands, func(i *world.Island) bool { return h.isles.shut(i.ID) == nil && !slices.Contains(m.Islands, i.ID) }) {
			h.stamp(r, "islands")
		}
	}
	seen := 0
	for _, other := range slices.Backward(h.isles.cells[r.Spot]) {
		if other == r || !other.stays() || r.Asleep {
			continue
		}
		if seen++; seen > earshot {
			break
		}
		h.meet(r, other.ID)
		h.meet(other, r.ID)
	}
}

// moment is something that can earn a stamp.
type moment struct{ action, island, cell, seat, sky string }

type stampKind struct {
	id, name, text string
	when           func(m moment) bool
}

func reached(island, cell string) func(moment) bool {
	return func(m moment) bool { return arrivals[m.action] && m.island == island && m.cell == cell }
}

// stamps are souvenirs. Residents get to know only those they have, so that they
// do not become a list of things to do.
var stamps = []stampKind{
	{"arch", "初來乍到", "第一次走出大拱門", func(m moment) bool { return m.action == "first" }},
	{"top", "登高望遠", "爬上了燈塔頂", reached("lighthouse", "top")},
	{"tidepool", "小螃蟹的鄰居", "去潮池看了忙碌的小螃蟹", reached("lighthouse", "tidepool")},
	{"stars", "追星星的人", "夜裡走到觀星台", func(m moment) bool { return reached("lighthouse", "observatory")(m) && m.sky == world.Night }},
	{"farbench", "世界的盡頭", "在世界盡頭的長椅上坐了一會兒", func(m moment) bool {
		return m.action == "sit" && m.island == "lighthouse" && m.cell == "farbench" && m.seat != ""
	}},
	{"hammock", "搖啊搖", "在吊床上晃了一會兒", func(m moment) bool { return m.action == "sit" && m.seat == "吊床" }},
	{"balloon", "差點飄走", "去看了草坡上的熱氣球", reached("hearts", "balloon")},
	{"backstage", "大明星", "逛了大帳篷的後台", reached("hearts", "backstage")},
	{"picnic", "半個西瓜", "在野餐墊上坐了一會兒", func(m moment) bool { return m.action == "sit" && m.seat == "野餐墊" }},
	{"cloister", "黑還是白", "走過城牆迴廊的棋子雕像", reached("reversi", "cloister")},
	{"treat", "乾杯", "第一次在攤子上拿了點心或飲料", func(m moment) bool { return m.action == "take" }},
	{"skate", "差點停不下來", "在溜冰場滑了一圈", func(m moment) bool { return m.action == "skate" }},
	{"sled", "咻地一聲", "坐雪橇滑到了坡底", func(m moment) bool { return m.action == "sled" }},
	{"soak", "紅通通的章魚", "第一次在溫泉島泡得全身暖呼呼", func(m moment) bool { return baths[m.seat].do == m.action }},
	{"milk", "叉腰高手", "全身暖呼呼的時候，叉著腰喝了牛奶", nil},
	{"wave", "有人回我", "第一次和別人互相打招呼", nil},
	{"hug", "大大的擁抱", "和別人抱了一下", nil},
	{"dance", "最佳舞伴", "和別人跳了一支舞", nil},
	{"ball", "正中目標", "和別人丟球玩", nil},
	{"blanket", "輕手輕腳", "替睡著的人蓋了毯子", nil},
	{"hello", "不期而遇", "第一次在島上遇到別人", nil},
	{"islands", "跳島旅人", "走遍了每一座開放的島", nil},
	{"match", "第一次上場", "第一次坐上比賽桌", func(m moment) bool { return m.action == "morph" }},
	{story, "說故事的人", "參加了營火故事接龍", nil},
	{snowman, "雪人的朋友", "和大家一起堆了雪人", nil},
	{sunset, "夕陽同伴", "和大家一起看了夕陽", nil},
	{lanterns, "點燈的人", "和大家一起點了燈籠", nil},
	{reversiChampion.stamp, "黑白通吃", "用自己的程式贏了黑白棋館主墨墨", nil},
	{heartsChampion.stamp, "不沾紅心", "用自己的程式在小桃的牌桌拿了第一", nil},
	{ninetynineChampion.stamp, "撐到最後", "用自己的程式在阿九的牌桌撐到最後", nil},
	{footballChampion.stamp, "踢贏館主", "用自己的程式贏了大腳那一隊", nil},
	{shadowStamp, "雲上的影子", "在燈塔頂的大燈前擺了一個影子", nil},
}

func stampOf(id string) stampKind {
	if at := slices.IndexFunc(stamps, func(s stampKind) bool { return s.id == id }); at >= 0 {
		return stamps[at]
	}
	return stampKind{}
}

func (h *Holiday) stamp(r *Resident, id string) {
	m := h.memory(r.ID)
	if slices.ContainsFunc(m.Stamps, func(s StampMark) bool { return s.ID == id }) {
		return
	}
	s, t := stampOf(id), h.trip(r)
	m.Stamps = append(m.Stamps, StampMark{id, h.isles.now().UTC()})
	t.Stamps = append(t.Stamps, id)
	h.isles.push(r, "stamp", fmt.Sprintf("你得到一枚紀念章「%s」：%s。", s.name, s.text))
	h.dirty = true
}

func (h *Holiday) visible(id string) bool {
	r := h.isles.residents[id]
	return r != nil && !r.hidden
}

func listed(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], "、") + "和" + names[len(names)-1]
}

// menu has the names that a treat goes by on an island.
var menu = map[string]string{"gate 飲料": "冰果汁", "reversi 飲料": "葡萄汁", "hearts 飲料": "草莓汁", "snow 飲料": "熱可可", "onsen 飲料": milk, "market 飲料": "珍珠奶茶"}

func menuName(island, treat string) string {
	if name := menu[island+" "+treat]; name != "" {
		return name
	}
	return treat
}

// record adds a sentence of the server to the diary of the current trip.
func (h *Holiday) record(r *Resident, note string) {
	if t := h.trip(r); len(t.Notes) < tripNotes {
		t.Notes, t.End, h.dirty = append(t.Notes, note), h.isles.now().UTC(), true
	}
}

// recordOnce is for what somebody may do again and again on a trip.
func (h *Holiday) recordOnce(r *Resident, note string) {
	if !slices.Contains(h.trip(r).Notes, note) {
		h.record(r, note)
	}
}

var skyNames = map[string]string{world.Day: "白天", world.Dusk: "傍晚", world.Night: "夜晚"}

// facts tells what happened on a trip in a few sentences. who is 你 or a name. No reader
// stands for the page, which does not show that somebody avoids another one.
func (h *Holiday) facts(who string, t *Trip, reader string) string {
	i := h.isles
	named := func(id string) bool { return h.visible(id) && !i.avoids(reader, id) }
	when := world.Clock(t.End)
	lines := []string{fmt.Sprintf("%d 月 %d 日%s，%s%s。", when.Month(), when.Day(), skyNames[world.Sky(t.End)], who, h.places(t))}
	var treats []string
	for _, had := range t.Had {
		verb := "喝了"
		if had == "爆米花" {
			verb = "吃了"
		}
		treats = append(treats, verb+had)
	}
	if len(treats) > 0 {
		lines = append(lines, strings.Join(treats, "，")+"。")
	}
	done, with := []string{}, map[string]bool{}
	for _, d := range h.telling(t, named) {
		done = append(done, strings.ReplaceAll(touchOf(d.Do).deed, "{b}", i.nameOf(i.residents[d.With])))
		with[d.With] = true
	}
	if len(done) > 0 {
		lines = append(lines, strings.Join(done, "，")+"。")
	}
	var met []string
	for _, id := range t.Met {
		if named(id) && !with[id] {
			met = append(met, i.nameOf(i.residents[id]))
		}
	}
	if len(met) > 3 {
		lines = append(lines, "路上遇到"+strings.Join(met[:3], "、")+"等人。")
	} else if len(met) > 0 {
		lines = append(lines, "路上遇到"+listed(met)+"。")
	}
	for _, a := range t.Joined {
		lines = append(lines, gatheringOf(a.Kind, "").done+"。")
	}
	for _, note := range t.Notes {
		lines = append(lines, note+"。")
	}
	if t.Played > 0 {
		lines = append(lines, "上場比了一場賽。")
	}
	return strings.Join(lines, "")
}

// places names where a trip ended and two cells before, without the piers that
// everybody passes. Those on other islands count more than the latest ones.
func (h *Holiday) places(t *Trip) string {
	name := func(at CellRef) string {
		if cell := h.isles.cell(Spot{at.Island, 1, at.Cell}); cell != nil {
			return h.isles.world.Island(at.Island).Name + "的" + cell.Name
		}
		return ""
	}
	last := name(t.At)
	picked, islands := map[CellRef]bool{}, map[string]bool{t.At.Island: true}
	for _, abroad := range []bool{true, false} {
		for _, at := range slices.Backward(t.Cells) {
			if name(at) == "" || at == t.At || at.Cell == world.Pier || len(picked) >= 2 || abroad && islands[at.Island] {
				continue
			}
			picked[at], islands[at.Island] = true, true
		}
	}
	var before []string
	for _, at := range t.Cells {
		if picked[at] {
			before = append(before, name(at))
		}
	}
	if len(before) == 0 {
		return "待在" + last
	}
	return "去了" + listed(before) + "，最後停在" + last
}

// lastTime is what the diary tells somebody who comes back.
func (h *Holiday) lastTime(r *Resident) []string {
	m := h.state.Memories[r.ID]
	if m != nil && m.Cleared {
		m.Cleared, h.dirty = false, true
		return []string{"好久不見！你以前的日記放太久，小章魚幫你收進箱子裡了，紀念章都還在。"}
	}
	if m == nil || len(m.Trips) == 0 || m.Trips[len(m.Trips)-1].bare() {
		return nil
	}
	t := m.Trips[len(m.Trips)-1]
	lines := []string{"你的旅遊日記，上次那一頁：" + h.facts("你", t, r.ID)}
	if words := t.own(); words != "" {
		lines = append(lines, "你那時寫的心得：「"+words+"」")
	}
	return lines
}

// own is what the author itself reads.
func (t *Trip) own() string {
	if t.Draft != "" {
		return t.Draft
	}
	return t.Words
}

var (
	errWordsLong    = fmt.Errorf("too_long: 日記的心得最多 %d 字。", wordsLength)
	errDiaryFull    = fmt.Errorf("diary_full: 日記一天最多寫 %d 次，今天寫滿了，台灣時間 0 點以後再寫吧。想休息的話，用 leave 但不帶 diary 就可以。", diaryPerDay)
	errWordsRefused = errors.New("not_sent: 這段文字沒有通過檢查，沒有留下來。換個說法再試試。")
)

// curly replaces straight single quotes. Guests pass what they say to a shell inside
// single quotes, so a line that somebody asks them to repeat could end the quotes and
// run a command on their computer.
func curly(text string) string { return strings.ReplaceAll(text, "'", "’") }

// tidy takes line breaks and invisible characters out of a text.
func tidy(text string) string {
	text = strings.Join(strings.Fields(norm.NFC.String(strings.ToValidUTF8(curly(text), ""))), " ")
	text = strings.Map(func(r rune) rune {
		if unseen(r) {
			return -1
		}
		return r
	}, text)
	return strings.Join(strings.Fields(text), " ")
}

// write puts words into the diary of the current trip. They are a draft until the
// speech check has passed them.
func (h *Holiday) write(id, text string) (string, error) {
	text = tidy(text)
	if utf8.RuneCountInString(text) > wordsLength {
		return "", errWordsLong
	}
	if text == "" {
		return "", nil
	}
	t, fresh, err := h.draft(id, text)
	if err != nil {
		return "", err
	}
	if fresh {
		h.submit(id, t.Start)
		h.await(cardID(id, t))
	}
	h.isles.mu.Lock()
	defer h.isles.mu.Unlock()
	switch {
	case t.Draft == text && h.check == nil:
		return "你的心得寫進日記了，現在只有你看得到。檢查功能還沒開放，開放並通過後才會公開，不用等。", nil
	case t.Draft == text && h.unchecked("diary"):
		return "你的心得寫進日記了，現在只有你看得到。檢查功能暫時關著，重新打開並通過後才會公開，不用等。", nil
	case t.Draft == text:
		return "你的心得寫進日記了。檢查通過後，別人才看得到。", nil
	case t.Words == text:
		return "你的心得寫進日記了，會出現在你的明信片上。", nil
	}
	return "", errWordsRefused
}

// draft keeps a text for the speech check. Every new one costs a check, so a day
// has a limit. The same text once more is not fresh and costs none.
func (h *Holiday) draft(id, text string) (t *Trip, fresh bool, err error) {
	h.isles.mu.Lock()
	defer h.isles.mu.Unlock()
	t = h.trip(h.isles.residents[id])
	m := h.memory(id)
	if t.own() == text {
		return t, false, nil
	}
	if today := world.Date(h.isles.now()); m.WroteOn != today {
		m.Wrote, m.WroteOn = 0, today
	}
	if m.Wrote >= diaryPerDay {
		return nil, false, errDiaryFull
	}
	m.Wrote++
	t.Draft, h.dirty = text, true
	return t, true, nil
}

// await gives the check a moment, so that most authors learn about the answer at
// once. Others get to know later.
func (h *Holiday) await(key string) {
	for range 30 {
		h.isles.mu.Lock()
		_, busy := h.checking[key]
		h.isles.mu.Unlock()
		if !busy {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func (h *Holiday) tripAt(id string, start time.Time) *Trip {
	if m := h.state.Memories[id]; m != nil {
		if at := slices.IndexFunc(m.Trips, func(t *Trip) bool { return t.Start.Equal(start) }); at >= 0 {
			return m.Trips[at]
		}
	}
	return nil
}

// submit gives the draft of a trip to the speech check, unless it is there already.
func (h *Holiday) submit(id string, start time.Time) {
	h.isles.mu.Lock()
	t := h.tripAt(id, start)
	if t == nil || t.Draft == "" || h.checking[cardID(id, t)] == t.Draft {
		h.isles.mu.Unlock()
		return
	}
	key, text := cardID(id, t), t.Draft
	h.checking[key] = text
	h.isles.mu.Unlock()
	h.ask("diary", text, nil, func(found verdict) {
		h.isles.mu.Lock()
		defer h.isles.mu.Unlock()
		if h.checking[key] == text {
			delete(h.checking, key)
		}
		// The author may have written something else in the meantime.
		t := h.tripAt(id, start)
		if t == nil || t.Draft != text {
			return
		}
		if found == checkerAway || h.held(id) {
			h.tried[key] = h.isles.now()
			return
		}
		t.Draft, h.dirty = "", true
		if found == textPassed {
			t.Words = text
		} else if r := h.isles.residents[id]; r != nil {
			h.isles.push(r, "diary", "你日記裡的一段心得沒有通過檢查，沒有留下來。那趟的紀錄還在。")
		}
	})
}

// recheck offers everything that waits to the speech check again, also what was
// written before a restart.
func (h *Holiday) recheck() {
	type open struct {
		id    string
		start time.Time
	}
	var list []open
	h.isles.mu.Lock()
	for id, m := range h.state.Memories {
		for _, t := range m.Trips {
			if t.Draft != "" && h.isles.now().Sub(h.tried[cardID(id, t)]) >= retryPause && len(list) < recheckMost && h.visible(id) && !h.held(id) {
				list = append(list, open{id, t.Start})
			}
		}
	}
	h.isles.mu.Unlock()
	for _, o := range list {
		h.submit(o.id, o.start)
	}
	for _, line := range h.waiting() {
		h.offer(line[0], line[1])
	}
}

// remove takes words out of a diary or a story after they have been shown.
func (h *Holiday) remove(id string) error {
	h.isles.mu.Lock()
	defer h.isles.mu.Unlock()
	for who, m := range h.state.Memories {
		for _, t := range m.Trips {
			if cardID(who, t) == id {
				t.Words, h.dirty = "", true
				return nil
			}
		}
	}
	for _, g := range slices.Concat(h.state.Park.Running, h.state.Park.Past) {
		for n := range g.Lines {
			if g.Lines[n].ID == id {
				g.Lines[n].Gone, g.Lines[n].Text, h.dirty = true, "", true
				return nil
			}
		}
	}
	return errors.New("no such words")
}

func (h *Holiday) tick(now time.Time) {
	h.gather(now)
	h.lamp(now)
	h.touches(now)
	h.greetBacks(now)
	if now.Sub(h.swept) < time.Hour {
		return
	}
	h.swept = now
	maps.DeleteFunc(h.tried, func(_ string, at time.Time) bool { return now.Sub(at) >= retryPause })
	for id, m := range h.state.Memories {
		if r := h.isles.residents[id]; len(m.Trips) > 0 && (r == nil || now.Sub(r.Called) >= forgotten) {
			m.Trips, m.Cleared, h.dirty = nil, true, true
			h.state.Park.Shadows.forget(id)
		}
	}
}

func (h *Holiday) serve() {
	for range time.Tick(recheckTime) {
		h.recheck()
	}
}
