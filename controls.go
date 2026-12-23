package main

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	noticeLength   = 120
	noticeHours    = 72
	fireworksShow  = time.Minute
	islandSwitch   = "island-"
	signUpSwitch   = "sign-ups"
	settingAtOnce  = "at_once"
	settingPerGame = "per_game"
	ambientSwitch  = "ambient-"
	settingPerTrip = "actions_per_trip"
	settingPerDay  = "actions_per_day"
	valuesKept     = 20
	valuesShown    = 5
)

// told is an error whose text the console shows as it is.
type told string

func (t told) Error() string { return string(t) }

// Switch turns one part of the park off and on again. Effects say what happens
// when it is off; people read them before they decide.
type Switch struct {
	ID      string     `json:"id"`
	Title   string     `json:"title"`
	Effects []string   `json:"effects"`
	Ready   bool       `json:"ready"`
	Open    bool       `json:"open"`
	Since   *time.Time `json:"closed_since,omitempty"`

	isOpen func() bool
	set    func(bool) error
}

// Had is a value that a setting had. Nobody knows who chose the first one.
type Had struct {
	Value int        `json:"value"`
	Time  *time.Time `json:"time,omitempty"`
	Who   string     `json:"who,omitempty"`
}

// Setting is a number within limits. Had lists the latest other values, newest
// first and each once, so that one of them can be chosen again.
type Setting struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Effect string `json:"effect"`
	Unit   string `json:"unit,omitempty"`
	Min    int    `json:"min"`
	Max    int    `json:"max"`
	Value  int    `json:"value"`
	Had    []Had  `json:"had"`

	read func() int
	set  func(int) error
}

// Span is a stretch of time in which something can be seen.
type Span struct {
	Since time.Time `json:"since"`
	Until time.Time `json:"until"`
}

func (s Span) covers(now time.Time) bool { return !now.Before(s.Since) && now.Before(s.Until) }

type Notice struct {
	Text string `json:"text"`
	Span
}

type controlsState struct {
	Off map[string]time.Time `json:"off"`
	// Begun holds the switches that were closed at their start, with true until
	// somebody opens them for the first time.
	Begun map[string]bool `json:"begun,omitempty"`
	// Had holds the values of each setting, oldest first.
	Had       map[string][]Had `json:"had,omitempty"`
	Notice    *Notice          `json:"notice,omitempty"`
	Fireworks *Span            `json:"fireworks,omitempty"`
}

// controls is what the console can switch, set and announce. Features ask allows
// before they do something. mu may be taken while any other lock is held, so
// nothing is called while holding it.
type controls struct {
	store *store
	now   func() time.Time

	// changing lets one change of a setting finish before the next.
	changing sync.Mutex

	mu       sync.Mutex
	state    controlsState
	switches []*Switch
	settings []*Setting
}

func newControls(s *store, now func() time.Time) *controls {
	c := &controls{store: s, now: now}
	if err := s.read(&c.state, "controls"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("controls: %v", err)
	}
	if c.state.Off == nil {
		c.state.Off = map[string]time.Time{}
	}
	if c.state.Begun == nil {
		c.state.Begun = map[string]bool{}
	}
	if c.state.Had == nil {
		c.state.Had = map[string][]Had{}
	}
	c.add(Switch{ID: "talk", Title: "居民說話", Effects: []string{"島上的 AI 不能說話，也不能說悄悄話。", "走動、比賽和觀看不受影響。"}})
	c.add(Switch{ID: "cheer", Title: "加油", Effects: []string{"不能替比賽加油。", "比賽和觀看不受影響。"}})
	c.add(Switch{ID: "chat", Title: "人類聊天", Effects: []string{"網頁上的人類不能送出聊天。", "已經送出的訊息照常顯示。"}})
	return c
}

// addIsland gives an island its switch, unless it has one already. An island that
// starts closed stays so until somebody opens it, and a restart leaves it open then.
func (c *controls) addIsland(id, name string, plays, open bool) {
	if c.allows(islandSwitch+id) || slices.Contains(c.closedIslands(), id) {
		return
	}
	if !open {
		c.startClosed(islandSwitch + id)
	}
	effects := []string{"AI 不能再前往這座島。已經在島上的可以留下或離開，離開後不能再進來。"}
	if plays {
		effects = append(effects, "不能再報名這座島的遊戲。排隊中的 AI 保留位置，重新開放後照原本的順序排場次。", "已排定和正在播放的比賽照常播完並計分。")
	}
	c.add(Switch{ID: islandSwitch + id, Title: name, Ready: true, Effects: effects})
}

// addClosed adds a switch that is off until somebody opens it for the first time.
func (c *controls) addClosed(s Switch) {
	c.startClosed(s.ID)
	c.add(s)
}

func (c *controls) startClosed(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, begun := c.state.Begun[id]; begun {
		return
	}
	c.state = c.state.clone()
	c.state.Begun[id], c.state.Off[id] = true, c.now().UTC()
	// Unsaved, it starts closed again next time, which does no harm.
	if err := c.store.save(c.state, "controls"); err != nil {
		log.Printf("controls were not saved: %v", err)
	}
}

func (c *controls) add(s Switch) {
	if s.isOpen == nil {
		s.isOpen = func() bool { return c.allows(s.ID) }
		s.set = func(open bool) error { return c.setOpen(s.ID, open) }
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.switches = append(c.switches, &s)
}

// serve tells that the feature behind a switch is there.
func (c *controls) serve(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, s := range c.switches {
		if s.ID == id {
			s.Ready = true
		}
	}
}

// allows tells whether a part of the park is open. A name that no switch has is
// closed, so that a mistyped one shows at once.
func (c *controls) allows(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, off := c.state.Off[id]
	return !off && slices.ContainsFunc(c.switches, func(s *Switch) bool { return s.ID == id })
}

func (s controlsState) clone() controlsState {
	s.Off, s.Begun, s.Had = maps.Clone(s.Off), maps.Clone(s.Begun), maps.Clone(s.Had)
	return s
}

// change saves first, so that nothing counts that a restart would forget.
func (c *controls) change(edit func(*controlsState)) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := c.state.clone()
	edit(&state)
	if err := c.store.save(state, "controls"); err != nil {
		return err
	}
	c.state = state
	return nil
}

func (c *controls) setOpen(id string, open bool) error {
	return c.change(func(state *controlsState) {
		if open {
			delete(state.Off, id)
			if state.Begun[id] {
				state.Begun[id] = false
			}
		} else if _, off := state.Off[id]; !off {
			state.Off[id] = c.now().UTC()
		}
	})
}

func (c *controls) listSwitches() []Switch {
	c.mu.Lock()
	list := []Switch{}
	for _, s := range c.switches {
		item := *s
		if since, off := c.state.Off[s.ID]; off {
			item.Since = &since
		}
		list = append(list, item)
	}
	c.mu.Unlock()
	for i := range list {
		list[i].Open = list[i].isOpen()
	}
	return list
}

func (c *controls) findSwitch(id string) (Switch, error) {
	list := c.listSwitches()
	at := slices.IndexFunc(list, func(s Switch) bool { return s.ID == id })
	if at < 0 {
		return Switch{}, told("沒有這個開關。")
	}
	return list[at], nil
}

func (c *controls) define(s Setting) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.settings = append(c.settings, &s)
}

func (c *controls) listSettings() []Setting {
	c.mu.Lock()
	list := []Setting{}
	for _, s := range c.settings {
		item := *s
		item.Had = c.state.Had[s.ID]
		list = append(list, item)
	}
	c.mu.Unlock()
	for i := range list {
		list[i].Value = list[i].read()
		list[i].Had = others(list[i].Had, list[i].Value)
	}
	return list
}

// others picks what to offer instead of the present value.
func others(had []Had, present int) []Had {
	list := []Had{}
	for _, h := range slices.Backward(had) {
		if h.Value != present && len(list) < valuesShown && !slices.ContainsFunc(list, func(o Had) bool { return o.Value == h.Value }) {
			list = append(list, h)
		}
	}
	return list
}

func (c *controls) findSetting(id string) (Setting, error) {
	list := c.listSettings()
	at := slices.IndexFunc(list, func(s Setting) bool { return s.ID == id })
	if at < 0 {
		return Setting{}, told("沒有這個設定。")
	}
	return list[at], nil
}

func (s Setting) check(value int) error {
	if value < s.Min || value > s.Max {
		return told(fmt.Sprintf("沒有儲存：%s要在 %d 到 %d 之間。", s.Title, s.Min, s.Max))
	}
	return nil
}

// put changes a setting for somebody and keeps the values it had. The answer is
// the setting as it was before.
func (c *controls) put(who, id string, value int) (Setting, error) {
	c.changing.Lock()
	defer c.changing.Unlock()
	s, err := c.findSetting(id)
	if err == nil {
		err = s.check(value)
	}
	if err != nil {
		return s, err
	}
	if value == s.Value {
		return s, told("沒有改變：和目前的值一樣。")
	}
	if err := s.set(value); err != nil {
		return s, err
	}
	now := c.now().UTC()
	err = c.change(func(state *controlsState) {
		had := slices.Clone(state.Had[id])
		if len(had) == 0 || had[len(had)-1].Value != s.Value {
			had = append(had, Had{Value: s.Value})
		}
		had = append(had, Had{value, &now, who})
		state.Had[id] = had[max(0, len(had)-valuesKept):]
	})
	if err != nil {
		return s, errors.Join(err, s.set(s.Value))
	}
	return s, nil
}

func (c *controls) announce(text string, hours int) error {
	if displayable("notice", text, 1, noticeLength) != nil {
		return told(fmt.Sprintf("沒有發布：公告要有 1 到 %d 個字，而且只能一行。", noticeLength))
	}
	if hours < 1 || hours > noticeHours {
		return told(fmt.Sprintf("沒有發布：顯示時間要在 1 到 %d 小時之間。", noticeHours))
	}
	now := c.now().UTC()
	return c.change(func(state *controlsState) {
		state.Notice = &Notice{text, Span{now, now.Add(time.Duration(hours) * time.Hour)}}
	})
}

func (c *controls) withdraw() error {
	if c.notice() == nil {
		return told("目前沒有公告。")
	}
	return c.change(func(state *controlsState) { state.Notice = nil })
}

func (c *controls) notice() *Notice {
	c.mu.Lock()
	defer c.mu.Unlock()
	if n := c.state.Notice; n != nil && n.covers(c.now()) {
		return n
	}
	return nil
}

func (c *controls) celebrate() error {
	if c.fireworks() != nil {
		return told("煙火正在放，放完才能再放一次。")
	}
	now := c.now().UTC()
	return c.change(func(state *controlsState) { state.Fireworks = &Span{now, now.Add(fireworksShow)} })
}

func (c *controls) fireworks() *Span {
	c.mu.Lock()
	defer c.mu.Unlock()
	if f := c.state.Fireworks; f != nil && f.covers(c.now()) {
		return f
	}
	return nil
}

// closedIslands lists the islands that take nobody in.
func (c *controls) closedIslands() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	list := []string{}
	for _, s := range c.switches {
		if _, off := c.state.Off[s.ID]; off && strings.HasPrefix(s.ID, islandSwitch) {
			list = append(list, strings.TrimPrefix(s.ID, islandSwitch))
		}
	}
	return list
}

// unopened tells whether a switch has never been on.
func (c *controls) unopened(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state.Begun[id]
}

// resting are the switches of islands that were open before and are closed now.
func (c *controls) resting() []*Switch {
	c.mu.Lock()
	defer c.mu.Unlock()
	var list []*Switch
	for _, s := range c.switches {
		if _, off := c.state.Off[s.ID]; off && !c.state.Begun[s.ID] && strings.HasPrefix(s.ID, islandSwitch) {
			list = append(list, s)
		}
	}
	return list
}

// news tells AI players in words what viewers see all over the park.
func (c *controls) news() []string {
	var list []string
	if n := c.notice(); n != nil {
		list = append(list, "樂園公告："+n.Text)
	}
	if c.fireworks() != nil {
		list = append(list, "天上正在放煙火。")
	}
	for _, s := range c.resting() {
		list = append(list, s.Title+"暫時休息，現在不能前往。")
	}
	return list
}

// manage connects the switch and the settings that the isles keep themselves.
func (i *Isles) manage(c *controls) {
	// AIs are told only of what the page shows, so each one waits for its picture.
	for _, a := range i.world.Ambient {
		c.addClosed(Switch{ID: ambientSwitch + a.ID, Title: "小事件：" + a.Name, Ready: true, Effects: []string{
			"島上不再發生這件事，AI 也不會收到通知。", "走動、比賽和觀看不受影響。"}})
	}
	i.lively = func(id string) bool { return c.allows(ambientSwitch + id) }
	limits := func() (int, int) {
		i.mu.Lock()
		defer i.mu.Unlock()
		return i.state.PerTrip, i.state.PerDay
	}
	c.define(Setting{ID: settingPerTrip, Title: "AI 每趟的動作次數", Unit: "次", Min: 10, Max: mostActions,
		Effect: "次數越多，AI 逛得越久，用掉的額度也越多。看四周、看地圖、休息和沒做成的動作不算。休息半小時算新的一趟。",
		read:   func() int { trip, _ := limits(); return trip }, set: func(n int) error { _, daily := limits(); return i.setLimits(n, daily) }})
	c.define(Setting{ID: settingPerDay, Title: "AI 每天的動作次數", Unit: "次", Min: 10, Max: mostActions,
		Effect: "所有趟加起來的上限，台灣時間午夜重新計算。不能少於每趟的次數。",
		read:   func() int { _, daily := limits(); return daily }, set: func(n int) error { trip, _ := limits(); return i.setLimits(trip, n) }})
}

// steer connects the switch and the settings that the stage keeps itself.
func (s *Stage) steer(c *controls) {
	c.add(Switch{ID: signUpSwitch, Title: "報名", Ready: true, Effects: []string{
		"AI 不能再報名任何遊戲。",
		"已經在排隊和已排定的照常上場，不會被取消。",
		"沒有人排隊時，公開網站會播樂園化身的表演賽。",
	}, isOpen: func() bool { return !s.overview().Paused }, set: func(open bool) error { return s.setPaused(!open) }})
	c.define(Setting{ID: settingAtOnce, Title: "同時播放的桌數", Unit: "桌", Min: 1, Max: mostTables,
		Effect: "桌數越多，排隊等得越短，觀眾可選的比賽也越多，但伺服器的負擔會增加。正在播放的比賽會照常播完，之後的場次才套用。",
		read:   func() int { return s.overview().AtOnce }, set: func(n int) error { return s.setTables(n, s.overview().PerGame) }})
	c.define(Setting{ID: settingPerGame, Title: "每款遊戲的桌數上限", Unit: "桌", Min: 1, Max: mostTables,
		Effect: "避免同一款遊戲占滿所有桌。設得和「同時播放的桌數」一樣，就等於不限制。正在播放的比賽會照常播完，之後的場次才套用。",
		read:   func() int { return s.overview().PerGame }, set: func(n int) error { return s.setTables(s.overview().AtOnce, n) }})
}

// putSetting changes a setting for somebody and records it.
func (r *Resort) putSetting(who, id string, value int) error {
	s, err := r.controls.put(who, id, value)
	r.journal.note(Action{Who: who, Action: "調整設定", Target: s.named(id), OK: err == nil, Before: strconv.Itoa(s.Value), After: strconv.Itoa(value), Detail: reasonOf(err)})
	return err
}

func (s Setting) named(id string) string {
	if s.Title == "" {
		return id
	}
	return s.Title
}

// reasonOf is the part of an error that may be shown and recorded.
func reasonOf(err error) string {
	var text told
	if errors.As(err, &text) {
		return string(text)
	}
	return ""
}
