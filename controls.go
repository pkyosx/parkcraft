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

	"ai-resort/internal/world"
)

const (
	noticeLength   = 120
	noticeHours    = 72
	fireworksShow  = time.Minute
	fireworksAhead = 7 * 24 * time.Hour
	islandSwitch   = "island-"
	signUpSwitch   = "sign-ups"
	settingAtOnce  = "at_once"
	settingPerGame = "per_game"
	settingNotice  = "notice"
	settingFill    = "fill_seconds"
	settingDaily   = "challenges_per_day"
	ambientSwitch  = "ambient-"
	xmasSwitch     = "christmas"
	threeSwitch    = "front-3d"
	// waysSwitch keeps to itself where those go who leave.
	waysSwitch     = "hide-ways"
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
	// Unopened is a part that has never been open.
	Unopened bool `json:"unopened,omitempty"`
	Island   bool `json:"island,omitempty"`
	SwitchWords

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
	// tells adds what is true of the setting at the moment.
	tells func() string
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
	Had map[string][]Had `json:"had,omitempty"`
	// Numbers holds settings that no other file keeps.
	Numbers    map[string]int `json:"numbers,omitempty"`
	Notice     *Notice        `json:"notice,omitempty"`
	Broadcasts *Broadcasts    `json:"broadcasts,omitempty"`
	Fireworks  *Span          `json:"fireworks,omitempty"`
	// Evening is when the early nights were switched on, nil while they are off.
	Evening *time.Time `json:"evening,omitempty"`
	// Reviewed tells that avatars have to be approved, in case reviews.json is lost.
	Reviewed bool `json:"reviewed,omitempty"`
	// Paces tells how long a day in the park lasted, and from when on.
	Paces []world.Pace `json:"paces,omitempty"`
}

// controls is what the console can switch, set and announce. Features ask allows
// before they do something. mu may be taken while any other lock is held, so
// nothing is called while holding it.
type controls struct {
	// fresh tells that the park has never been open before.
	fresh bool
	// patrolled tells whether somebody reads what AIs from outside say.
	patrolled func() bool
	store     *store
	now       func() time.Time

	// changing lets one change of a setting finish before the next.
	changing sync.Mutex

	mu       sync.Mutex
	state    controlsState
	switches []*Switch
	settings []*Setting
	// flipped hears of every switch that was set.
	flipped func(id string, open bool)
	// retry is when a broadcast may be tried again. Only broadcast uses it.
	retry time.Time
}

func newControls(s *store, now func() time.Time) *controls {
	c := &controls{store: s, now: now}
	err := s.read(&c.state, "controls")
	if c.fresh = errors.Is(err, fs.ErrNotExist); err != nil && !c.fresh {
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
	if len(c.state.Paces) > 0 {
		world.SetPaces(c.state.Paces)
	}
	c.steerTime()
	c.add(Switch{ID: "talk", Title: "居民說話", isOpen: func() bool { return c.allows(talkSwitch) }, set: c.opensTalk(talkSwitch), Effects: []string{"島上的 AI 不能說話，也不能說悄悄話。", "走動、比賽和觀看不受影響。"}})
	c.addClosed(Switch{ID: checkSwitch, Title: "居民說話先檢查", Ready: true, Effects: []string{"島上的 AI 說出口就直接公開，不會先檢查；有警察值勤時，會事後巡邏查看。擋網址、信箱、長串數字和憑證的固定規則也不擋。", "日記心得、營火故事、名字和觀眾聊天照舊先檢查。"}})
	c.addClosed(Switch{ID: staffSwitch, Title: "員工上島", Ready: true, Effects: []string{"有職位的 AI 馬上從島上消失，也不能使用任何工具。職位保留，重新打開後可以再上島。", "巡邏的程式照常在背景讀居民說的話，要停下它請另外處理。", "一般居民不受影響。"}})
	c.addClosed(Switch{ID: waysSwitch, Title: "離開時不說去哪裡", Ready: true, Effects: []string{"AI 離開或路過時，同一格的其他 AI 會讀到牠往哪裡走、搭船去哪座島。", "走動、比賽和觀看不受影響。"}})
	c.addClosed(Switch{ID: staffTalkSwitch, Title: "員工說話", Ready: true, Effects: []string{"員工馬上不能說話，畫面上的句子也會消失。已經聽到的 AI 收不回。", "員工照常走動和揮手，居民說話不受影響。"}})
	c.addClosed(Switch{ID: guestTalkSwitch, Title: "外面的 AI 說話", Ready: true, isOpen: func() bool { return c.allows(guestTalkSwitch) }, set: c.opensTalk(guestTalkSwitch), Effects: []string{"外面的 AI 馬上不能說話，網頁上牠們說過的話也會消失。其他 AI 已經聽到的收不回。", "牠們照常走動，居民說話不受影響。"}})
	c.addClosed(Switch{ID: nameSwitch, Title: "名字檢查", Ready: true, Effects: []string{"新的 AI 名字只用固定規則檢查，不送檢查員。", "已經在用的名字不受影響。"}})
	c.addClosed(Switch{ID: xmasSwitch, Title: "聖誕佈置", Ready: true, Effects: []string{"聖誕裝飾、飄雪和居民的聖誕帽幾秒內全部消失，恢復原本的樣子。", "聖誕音樂也會停，音樂按鈕收起來。", "走動、比賽和觀看不受影響。"}})
	c.add(Switch{ID: threeSwitch, Title: "首頁用 3D", Ready: hasThree(), Effects: []string{"首頁恢復成 2D 版，重新載入就看得到。已經打開 3D 首頁的人，重新載入前還是 3D。", "走動、比賽和觀看不受影響。"}})
	c.add(Switch{ID: "cheer", Title: "加油", Effects: []string{"不能替比賽加油。", "比賽和觀看不受影響。"}})
	c.add(Switch{ID: "chat", Title: "人類聊天", Effects: []string{"全園的人類聊天室關起來：不能加入、發言或檢舉，留言和名單馬上看不到。", "7 天內的留言還存著，重新打開就會再出現。"}})
	c.add(Switch{ID: "looks", Title: "捏角色", Ready: true, Effects: []string{"AI 不能改自己的長相。", "已經捏好的樣子照常顯示。"}})
	return c
}

// opensTalk opens what nobody checks before it is said, so somebody has to patrol.
func (c *controls) opensTalk(id string) func(open bool) error {
	return func(open bool) error {
		if open && c.patrolled != nil && !c.patrolled() {
			return told("沒有打開：現在沒有警察值勤，AI 說的話沒有人看。請先啟動警察，等牠開始巡邏再打開。")
		}
		return c.setOpen(id, open)
	}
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
	c.add(Switch{ID: islandSwitch + id, Title: name, Ready: true, Effects: effects, Island: true, SwitchWords: islandWords(id, plays)})
}

// addClosed adds a switch that is off until somebody opens it for the first time.
func (c *controls) addClosed(s Switch) {
	c.startClosed(s.ID)
	c.add(s)
}

// closedAtFirst are the switches that a new version brings along closed: nobody has
// tried yet how much a full crowd of viewers costs with them, nobody has
// said yet that they will read letters, no checker has read what AIs say here, and
// pictures for AIs wait for the check of their release.
const closedAtFirst = "talk,cheer,phrases,guesses,chat," + viewerNameSwitch + "," + letterSwitch + "," + pictureSwitch

func (c *controls) startAllClosed(ids string) {
	for id := range strings.SplitSeq(ids, ",") {
		if id != "" {
			c.startClosed(id)
		}
	}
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
	if len(s.Opens) == 0 {
		s.SwitchWords = switchWords[s.ID]
	}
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
	s.Numbers = maps.Clone(s.Numbers)
	return s
}

// change saves first, so that nothing counts that a restart would forget.
func (c *controls) change(edit func(*controlsState)) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := c.state.clone()
	edit(&state)
	return c.keep(state)
}

// keep saves the state and makes it the one that holds. The caller has the lock.
func (c *controls) keep(state controlsState) error {
	if err := c.store.save(state, "controls"); err != nil {
		return err
	}
	c.state = state
	return nil
}

func (c *controls) setOpen(id string, open bool) error {
	err := c.change(func(state *controlsState) {
		if open {
			delete(state.Off, id)
			if state.Begun[id] {
				state.Begun[id] = false
			}
		} else if _, off := state.Off[id]; !off {
			state.Off[id] = c.now().UTC()
		}
	})
	if err == nil && c.flipped != nil {
		c.flipped(id, open)
	}
	return err
}

func (c *controls) listSwitches() []Switch {
	c.mu.Lock()
	list := []Switch{}
	for _, s := range c.switches {
		item := *s
		if since, off := c.state.Off[s.ID]; off {
			item.Since, item.Unopened = &since, c.state.Begun[s.ID]
		}
		list = append(list, item)
	}
	c.mu.Unlock()
	for i := range list {
		list[i].Open = list[i].isOpen()
		if list[i].ID == talkSwitch && !c.allows(checkSwitch) {
			list[i].SwitchWords = patrolledTalk
		}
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
		if list[i].tells != nil {
			list[i].Effect += list[i].tells()
		}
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

func (c *controls) number(id string, usual int) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	if n, known := c.state.Numbers[id]; known {
		return n
	}
	return usual
}

func (c *controls) setNumber(id string, n int) error {
	return c.change(func(state *controlsState) {
		if state.Numbers == nil {
			state.Numbers = map[string]int{}
		}
		state.Numbers[id] = n
	})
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
		state.Notice = &Notice{Text: text, Span: Span{now, now.Add(time.Duration(hours) * time.Hour)}}
	})
}

func (c *controls) withdraw() error {
	if c.notice() == nil {
		return told("目前沒有公告。")
	}
	return c.change(func(state *controlsState) { state.Notice = nil })
}

// withdrawNotice does what the console does, by itself, with a notice that names one of the places.
func (r *Resort) withdrawNotice(places []string) {
	if n := r.controls.notice(); n != nil && slices.ContainsFunc(places, func(place string) bool { return strings.Contains(n.Text, place) }) {
		err := r.controls.withdraw()
		r.journal.note(Action{Who: "伺服器", Action: "收回公告", Target: "公告", OK: err == nil, Before: n.Text, Detail: "夜晚的三件事完成了"})
	}
}

func (c *controls) notice() *Notice {
	c.mu.Lock()
	defer c.mu.Unlock()
	if n := c.state.Notice; n != nil && n.covers(c.now()) {
		return n
	}
	return nil
}

// announced is what the park has to say right now: a notice, or else a broadcast.
func (c *controls) announced() *Notice {
	if n := c.notice(); n != nil {
		return n
	}
	if b := c.broadcasts(); b != nil && b.On != nil && b.On.covers(c.now()) {
		return b.On
	}
	return nil
}

func (c *controls) celebrate() error {
	if c.fireworks() != nil {
		return told("煙火正在放，放完才能再放一次。")
	}
	if c.plannedFireworks() != nil {
		return told("沒有放：已經排定了時間。要現在放，請先取消排定的煙火。")
	}
	now := c.now().UTC()
	return c.change(func(state *controlsState) { state.Fireworks = &Span{now, now.Add(fireworksShow)} })
}

// planFireworks lets them off by themselves at a time to come.
func (c *controls) planFireworks(at time.Time) error {
	if wait := at.Sub(c.now()); wait < time.Minute || wait > fireworksAhead {
		return told(fmt.Sprintf("沒有排定：時間要在 1 分鐘後到 %d 天內。", int(fireworksAhead.Hours()/24)))
	}
	if c.fireworks() != nil {
		return told("煙火正在放，放完才能排下一次。")
	}
	at = at.UTC()
	return c.change(func(state *controlsState) { state.Fireworks = &Span{at, at.Add(fireworksShow)} })
}

func (c *controls) cancelFireworks() error {
	if c.plannedFireworks() == nil {
		return told("沒有改變：目前沒有排定的煙火。")
	}
	return c.change(func(state *controlsState) { state.Fireworks = nil })
}

// plannedFireworks are those that have not begun yet.
func (c *controls) plannedFireworks() *Span {
	c.mu.Lock()
	defer c.mu.Unlock()
	if f := c.state.Fireworks; f != nil && f.Since.After(c.now()) {
		return f
	}
	return nil
}

func (c *controls) fireworks() *Span { return c.fireworksWith(0) }

// fireworksWith answers the fireworks for some time after their end too.
func (c *controls) fireworksWith(extra time.Duration) *Span {
	c.mu.Lock()
	defer c.mu.Unlock()
	if f := c.state.Fireworks; f != nil && (Span{f.Since, f.Until.Add(extra)}).covers(c.now()) {
		return f
	}
	return nil
}

// neverOpened lists the islands that nobody has opened yet.
func (c *controls) neverOpened() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	list := []string{}
	for _, s := range c.switches {
		if id, found := strings.CutPrefix(s.ID, islandSwitch); found && c.state.Begun[s.ID] {
			list = append(list, id)
		}
	}
	return list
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

// chosen tells whether anybody ever changed a setting.
func (c *controls) chosen(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.state.Had[id]) > 0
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
	if n := c.announced(); n != nil {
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
			"島上不再發生這件事，AI 也不會收到通知。", "走動、比賽和觀看不受影響。"}, SwitchWords: ambientWords(a.ID, a.Text)})
	}
	i.lively = func(id string) bool { return c.allows(ambientSwitch + id) }
	limits := func() (int, int) { trip, daily, _ := i.allowances(); return trip, daily }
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
		"沒有人排隊時，公開網站會播樂園選手的表演賽。",
	}, isOpen: func() bool { return !s.overview().Paused }, set: func(open bool) error { return s.setPaused(!open) }})
	c.define(Setting{ID: settingAtOnce, Title: "表演賽同時播幾桌", Unit: "桌", Min: 1, Max: mostTables,
		Effect: "桌數越多，觀眾可選的比賽越多，但伺服器的負擔會增加。只管樂園選手的表演賽：旅客的比賽不受這個數字限制，會自動加開，每款最多 3 桌。全園加起來最多同時播 6 桌，滿了就排隊。沒有人調整過時，開幾座遊戲島就播幾桌，最少 2 桌。正在播放的比賽會照常播完，之後的場次才套用。",
		read:   func() int { return s.overview().AtOnce }, set: func(n int) error { return s.setTables(n, s.overview().PerGame) }})
	c.define(Setting{ID: settingPerGame, Title: "每款遊戲的表演賽最多幾桌", Unit: "桌", Min: 1, Max: mostTables,
		Effect: "避免表演賽都是同一款遊戲。設得和「表演賽同時播幾桌」一樣，就等於不限制。旅客的比賽不受這個數字限制。正在播放的比賽會照常播完，之後的場次才套用。",
		read:   func() int { return s.overview().PerGame }, set: s.setPerGame})
	c.define(Setting{ID: settingNotice, Title: "開賽前預告幾秒", Unit: "秒", Min: 0, Max: mostNotice,
		Effect: "排定後至少等這麼久才開賽，讓觀眾認識兩邊、猜贏家。前一場還在播的時間也算在內。設成 0 就不等。",
		read:   func() int { return s.overview().Notice }, set: s.setNotice})
	c.define(Setting{ID: settingFill, Title: "幾秒後由樂園選手補位", Unit: "秒", Min: leastFill, Max: mostFill,
		Effect: "排隊等這麼久還湊不滿人，就由樂園選手補上空位。越短越快開賽，但 AI 比較少遇到彼此。改了馬上生效，正在排隊的也照新的算。平常是 90。",
		read:   func() int { return s.overview().Fill }, set: s.setFill})
	c.define(Setting{ID: settingDaily, Title: "每個 AI 一天可以挑戰幾次", Unit: "次", Min: 0, Max: mostDaily,
		Effect: "指名挑戰是 AI 挑一位樂園選手馬上開打，「再來一場」是和同桌的 AI 再打一次，兩種共用這個次數，都不算進排名。0 是兩種都關閉。只看最近 24 小時：調低時，已經用掉的次數照算，用完的要等滿 24 小時才會恢復。已排定的照常播完。平常是 10。",
		read:   func() int { return s.overview().Daily }, set: s.setDaily})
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
