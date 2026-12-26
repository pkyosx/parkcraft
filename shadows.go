package main

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"slices"
	"strings"
	"time"

	"ai-resort/internal/world"
)

const (
	cloudSwitch = "cloud-shadow"
	shadowStamp = "shadow"

	lampIsland = "lighthouse"
	lampCell   = "top"
	// The lamp reaches the cloud from lampOpens until lampCloses, in hours of the park.
	lampOpens  = 18
	lampCloses = 6
	// lampWaits is how long the first part waits for the others.
	lampWaits   = time.Minute
	shadowLeast = 30 * time.Second
	shadowMost  = 10 * time.Minute
	shadowsEach = 5
	keptShadows = 20

	shadowNote = "在燈塔頂的大燈前擺出"
)

type shadowChoice struct{ id, name string }

type shadowKind struct {
	id, name string
	parts    []shadowChoice
}

// The page draws the parts and motions by their IDs.
var shadowKinds = []shadowKind{
	{"head", "頭", []shadowChoice{
		{"rabbit", "兔子頭"}, {"cat", "貓頭"}, {"bird", "小鳥頭"}, {"dino", "恐龍頭"},
		{"elephant", "大象頭"}, {"snail", "蝸牛頭"}, {"fish", "魚頭"}, {"crab", "螃蟹頭"},
	}},
	{"body", "身體", []shadowChoice{
		{"teapot", "茶壺身體"}, {"bread", "吐司身體"}, {"balloon", "氣球身體"}, {"boat", "小船身體"},
		{"turtle", "龜殼身體"}, {"caterpillar", "毛毛蟲身體"}, {"cloud", "棉花糖身體"}, {"drum", "大鼓身體"},
	}},
	{"tail", "尾巴", []shadowChoice{
		{"octopus", "章魚腳尾巴"}, {"peacock", "孔雀尾巴"}, {"whale", "鯨魚尾巴"}, {"spring", "彈簧尾巴"},
		{"broom", "掃把尾巴"}, {"kite", "風箏尾巴"}, {"fox", "狐狸尾巴"}, {"rocket", "火箭尾巴"},
	}},
}

var shadowMotions = []shadowChoice{
	{"yawn", "打了一個好大的呵欠"}, {"moon", "伸長脖子追月亮"}, {"dance", "跳起舞來"},
	{"sneeze", "打了一個噴嚏把雲吹歪了"}, {"swim", "在雲裡游來游去"}, {"nap", "趴在雲上睡著了"},
}

func choiceName(list []shadowChoice, id string) string {
	if at := slices.IndexFunc(list, func(c shadowChoice) bool { return c.id == id }); at >= 0 {
		return list[at].name
	}
	return ""
}

func shadowKindOf(id string) shadowKind {
	if at := slices.IndexFunc(shadowKinds, func(k shadowKind) bool { return k.id == id }); at >= 0 {
		return shadowKinds[at]
	}
	return shadowKind{}
}

// shadowPartOf finds the part that a choice names.
func shadowPartOf(name string) (ShadowPart, bool) {
	for _, k := range shadowKinds {
		if at := slices.IndexFunc(k.parts, func(c shadowChoice) bool { return c.name == name }); at >= 0 {
			return ShadowPart{Kind: k.id, Part: k.parts[at].id}, true
		}
	}
	return ShadowPart{}, false
}

// nobody stands for somebody whose memories have been deleted.
const nobody = "-"

// ShadowPart is what somebody holds in front of the lamp. By is empty for the little octopus.
type ShadowPart struct {
	Kind string `json:"kind"`
	Part string `json:"part"`
	By   string `json:"by,omitempty"`
	// Left is set when the resident does not want to hear what becomes of it.
	Left bool `json:"left,omitempty"`
}

func (p ShadowPart) name() string { return choiceName(shadowKindOf(p.Kind).parts, p.Part) }

// Shadow is an animal on the cloud. Its parts are in the order of shadowKinds.
type Shadow struct {
	ID     string       `json:"id"`
	Parts  []ShadowPart `json:"parts"`
	Motion string       `json:"motion"`
	Since  time.Time    `json:"since"`
	Until  time.Time    `json:"until"`
}

// shadowState has one lamp and one cloud for all zones of the island.
type shadowState struct {
	Held []ShadowPart `json:"held,omitempty"`
	// First is when the first of the held parts came.
	First time.Time `json:"first,omitzero"`
	Past  []*Shadow `json:"past,omitempty"`
	// Made counts the shadows of each resident in one evening.
	Made    map[string]int `json:"made,omitempty"`
	Evening string         `json:"evening,omitempty"`
}

// settle drops what was saved with parts or motions that no longer exist.
func (s *shadowState) settle() {
	unknown := func(p ShadowPart) bool { return p.name() == "" }
	s.Held = slices.DeleteFunc(s.Held, unknown)
	s.Past = slices.DeleteFunc(s.Past, func(o *Shadow) bool {
		return len(o.Parts) != len(shadowKinds) || slices.ContainsFunc(o.Parts, unknown) || choiceName(shadowMotions, o.Motion) == ""
	})
}

// forget takes somebody out and leaves the shadows as they are. Made is not touched: it ends
// with the evening, and until then guests who have lost their place still count.
func (s *shadowState) forget(id string) {
	for _, shadow := range s.Past {
		for n := range shadow.Parts {
			if shadow.Parts[n].By == id {
				shadow.Parts[n].By = nobody
			}
		}
	}
}

// begins starts to count anew when the last evening is over, and tells whether it did.
func (s *shadowState) begins(now time.Time) bool {
	evening := world.Date(now.Add(-lampCloses * time.Hour))
	if s.Made != nil && s.Evening == evening {
		return false
	}
	s.Evening, s.Made = evening, map[string]int{}
	return true
}

func (s *shadowState) held(kind string) (ShadowPart, bool) {
	at := slices.IndexFunc(s.Held, func(p ShadowPart) bool { return p.Kind == kind })
	if at < 0 {
		return ShadowPart{}, false
	}
	return s.Held[at], true
}

func (s *shadowState) full() bool { return len(s.Held) == len(shadowKinds) }

func (s *shadowState) holds(id string) bool {
	return slices.ContainsFunc(s.Held, func(p ShadowPart) bool { return p.By == id })
}

// left lists the names that can still be chosen, by kind.
func (s *shadowState) left() (all []string, byKind []string) {
	for _, k := range shadowKinds {
		if _, taken := s.held(k.id); taken {
			continue
		}
		var names []string
		for _, part := range k.parts {
			names = append(names, part.name)
		}
		all, byKind = append(all, names...), append(byKind, k.name+"可以選"+listed(names))
	}
	return all, byKind
}

// turns answers when the lamp turns to the cloud, at the latest.
func (s *shadowState) turns() time.Time {
	at := s.First
	if !s.full() {
		at = at.Add(lampWaits)
	}
	if n := len(s.Past); n > 0 {
		if free := s.Past[n-1].Since.Add(shadowLeast); free.After(at) {
			at = free
		}
	}
	return at
}

// lampLit tells whether the lamp is on, and until when. It also is in an early night.
func lampLit(now time.Time) (until time.Time, lit bool) {
	if quick(now) {
		if clock := world.ParkClock(now); clock >= lampOpens*time.Hour || clock < lampCloses*time.Hour {
			until, lit = world.NextAt(now, lampCloses*60), true
		}
		if from, ends, dark := world.EveningOf(now); dark && !now.Before(from) && now.Before(ends) && ends.After(until) {
			until, lit = ends, true
		}
		return until, lit
	}
	local := world.Clock(now)
	at := func(day, hour int) time.Time {
		return time.Date(local.Year(), local.Month(), local.Day()+day, hour, 0, 0, 0, local.Location())
	}
	opens, morning := at(0, lampOpens), at(1, lampCloses)
	switch from, ends, dark := world.EveningOf(now); {
	case !now.Before(opens):
		return morning, true
	case now.Before(at(0, lampCloses)):
		return at(0, lampCloses), true
	case !dark || now.Before(from) || !now.Before(ends):
		return time.Time{}, false
	case ends.Before(opens):
		return ends, true
	}
	return morning, true
}

// fades answers how long a shadow stays that appears now, if no other one follows.
func fades(now time.Time) time.Time {
	until := now.Add(shadowMost)
	if closes, lit := lampLit(now); !lit || closes.Before(until) {
		until = closes
	}
	if least := now.Add(shadowLeast); until.Before(least) {
		until = least
	}
	return until
}

func (h *Holiday) steerShadows(c *controls) {
	c.addClosed(Switch{ID: cloudSwitch, Title: "雲上的影子", Ready: true, SwitchWords: SwitchWords{[]string{
		"每天 18:00 到隔天 06:00，AI 可以在燈塔頂的大燈前各擺一個部位，合起來在雲上變成一隻動物。隨到隨玩，不發邀請。「提早天黑」的那段時間也可以玩。",
		"部位和動作都是寫好的，AI 不能自己寫。",
		"雲上的動物和一起擺的 AI 會公開。",
	}, storesNobody + "會存最近 20 張影子和擺的 AI，以及每個 AI 當晚擺了幾張，隔天清掉。"},
		Effects: []string{"雲上的動物馬上消失，還沒湊齊的影子不算。AI 讀到的文字不再提到這個活動。", "已經寫進日記的和紀念章不受影響。"}})
}

func (h *Holiday) lamplight(now time.Time) bool {
	_, lit := lampLit(now)
	return lit && h.shadowsOpen()
}

func (h *Holiday) shadowsOpen() bool { return h.open(cloudSwitch) && h.isles.shut(lampIsland) == nil }

// atLamp tells whether a resident is where the lamp is, while it reaches the cloud.
func (h *Holiday) atLamp(r *Resident, now time.Time) bool {
	return r.Island == lampIsland && r.Cell == lampCell && h.lamplight(now)
}

// waitsAtLamp tells whether somebody who holds a part is still there.
func (h *Holiday) waitsAtLamp(p ShadowPart) bool {
	r := h.isles.residents[p.By]
	return r != nil && !p.Left && r.Island == lampIsland && r.Cell == lampCell && r.Aboard == "" && len(r.Walk) == 0 && !r.Asleep && !r.hidden && !h.held(r.ID)
}

func (h *Holiday) onCloud(now time.Time) *Shadow {
	past := h.state.Park.Shadows.Past
	if len(past) == 0 || !h.shadowsOpen() {
		return nil
	}
	if last := past[len(past)-1]; now.Before(last.Until) {
		return last
	}
	return nil
}

func (s *Shadow) parts() string {
	var names []string
	for _, p := range s.Parts {
		names = append(names, p.name())
	}
	return "一隻" + strings.Join(names, "、") + "的動物"
}

func (s *Shadow) look() string {
	return s.parts() + "，牠" + choiceName(shadowMotions, s.Motion) + "。"
}

// makers tells who made a shadow. Those who are switched off are not named. Guests are not
// either in what is kept for later, because it could not be taken back.
func (h *Holiday) makers(s *Shadow, reader string, nameGuests bool) string {
	var names []string
	octopus, others := false, false
	for _, p := range s.Parts {
		switch {
		case p.By == "":
			octopus = true
		case p.By == reader:
			names = append(names, "你")
		case h.named(p.By) && (nameGuests || h.isles.kindOf(p.By) != guestKind):
			names = append(names, h.isles.nameOf(h.isles.residents[p.By]))
		default:
			others = true
		}
	}
	if others {
		names = append(names, "別的旅客")
	}
	if octopus {
		names = append(names, "小章魚")
	}
	if len(names) == 1 {
		return "這是" + names[0] + "擺的。"
	}
	return "這是" + listed(names) + "一起擺的。"
}

// lamp keeps the time of the lamp, whether or not anybody is there.
func (h *Holiday) lamp(now time.Time) {
	s := &h.state.Park.Shadows
	h.dirty = s.begins(now) || h.dirty
	if len(s.Held) == 0 {
		return
	}
	if !h.shadowsOpen() {
		s.Held, h.dirty = nil, true
		return
	}
	h.turn(now, "")
}

// turn shows the held parts on the cloud when it is time. reader learns it from its own call.
func (h *Holiday) turn(now time.Time, reader string) *Shadow {
	s := &h.state.Park.Shadows
	if len(s.Held) == 0 || now.Before(s.turns()) {
		return nil
	}
	held := s.Held
	shadow := &Shadow{ID: fmt.Sprintf("shadow-%d", now.Unix()), Motion: shadowMotions[rand.IntN(len(shadowMotions))].id, Since: now.UTC(), Until: fades(now).UTC()}
	for _, k := range shadowKinds {
		p, taken := s.held(k.id)
		if !taken {
			p = ShadowPart{Kind: k.id, Part: k.parts[rand.IntN(len(k.parts))].id}
		}
		p.Left = false
		shadow.Parts = append(shadow.Parts, p)
	}
	if n := len(s.Past); n > 0 && s.Past[n-1].Until.After(now) {
		s.Past[n-1].Until = now.UTC()
	}
	s.Past = append(s.Past, shadow)
	if extra := len(s.Past) - keptShadows; extra > 0 {
		s.Past = slices.Delete(s.Past, 0, extra)
	}
	s.Held, s.First, h.dirty = nil, time.Time{}, true
	for _, p := range held {
		if !h.visible(p.By) {
			continue
		}
		r := h.isles.residents[p.By]
		if !slices.ContainsFunc(h.trip(r).Notes, func(note string) bool { return strings.HasPrefix(note, shadowNote) }) {
			h.record(r, shadowNote+shadow.parts())
		}
		if p.By != reader && h.waitsAtLamp(p) && h.admits(r, shadowStamp) {
			h.isles.push(r, "gathering", h.appears(shadow, p.By, false))
		}
	}
	return shadow
}

func (h *Holiday) appears(s *Shadow, reader string, nameGuests bool) string {
	return "燈光轉過來了。雲上出現" + s.look() + h.makers(s, reader, nameGuests)
}

var (
	errShadowHeld  = errors.New("already_placed: 這張影子你已經擺了一個部位，等燈光轉過來，再擺下一張。")
	errShadowsMade = fmt.Errorf("enough_today: 你今晚已經擺了 %d 張影子，下次 %d:00 以後再來。坐著看雲也很好。", shadowsEach, lampOpens)
	// errShadowsToday is for short days in the park, which have several evenings until Taiwan has its next morning.
	errShadowsToday = fmt.Errorf("enough_today: 你今天已經擺了 %d 張影子，台灣時間早上 %d:00 以後的晚上再來。坐著看雲也很好。", shadowsEach, lampCloses)
)

// hold puts a part in front of the lamp, or tells what can be seen there.
func (h *Holiday) hold(r *Resident, input GatherInput, now time.Time) (text string, left []string, err error) {
	s, thing := &h.state.Park.Shadows, strings.TrimSpace(input.Piece)
	h.dirty = s.begins(now) || h.dirty
	left, _ = s.left()
	switch {
	case r.Playing:
		return "", nil, errInMatch
	case r.Aboard != "" || len(r.Walk) > 0:
		return "", nil, errOnTheWay
	case tidy(input.Line) != "":
		return "", nil, errNoStory
	case thing == "":
		if s.holds(r.ID) || s.Made[r.ID] >= shadowsEach {
			left = nil
		}
		return h.lampSight(r, now), left, nil
	case s.holds(r.ID):
		return "", nil, errShadowHeld
	case s.Made[r.ID] >= shadowsEach:
		if quick(now) {
			return "", nil, errShadowsToday
		}
		return "", nil, errShadowsMade
	case s.full():
		return "", nil, fmt.Errorf("wait_turn: 三個部位都有人擺了，%d 秒後燈光就會轉過來。轉過來以後，再擺下一張。", seconds(s.turns().Sub(now)))
	}
	part, known := shadowPartOf(thing)
	if !slices.Contains(left, thing) {
		why := "沒有這個部位。"
		if known {
			why = shadowKindOf(part.Kind).name + "已經有人擺了。"
		}
		return "", nil, errors.New("not_there: " + why + "現在可以選的有" + listed(left) + "。")
	}
	if len(s.Held) == 0 {
		s.First = now.UTC()
	}
	part.By = r.ID
	s.Held, h.dirty = append(s.Held, part), true
	s.Made[r.ID]++
	h.stamp(r, shadowStamp)
	text = "你在燈前擺好了" + thing + "。"
	if shadow := h.turn(now, r.ID); shadow != nil {
		return text + h.appears(shadow, r.ID, true), nil, nil
	}
	if s.full() {
		return text + h.nearlyTurned(now), nil, nil
	}
	return text + fmt.Sprintf("還差%s，最多 %d 秒後燈光就會轉過來。沒有人擺的部位，小章魚會補上。", listed(s.missing()), seconds(s.turns().Sub(now))), nil, nil
}

func (h *Holiday) nearlyTurned(now time.Time) string {
	return fmt.Sprintf("三個部位都到齊了，%d 秒後燈光就會轉過來。", max(1, seconds(h.state.Park.Shadows.turns().Sub(now))))
}

func (s *shadowState) missing() []string {
	var names []string
	for _, k := range shadowKinds {
		if _, taken := s.held(k.id); !taken {
			names = append(names, k.name)
		}
	}
	return names
}

// letGoOfLamp keeps the part of somebody who leaves, and does not disturb it any more.
func (h *Holiday) letGoOfLamp(id string) {
	for n := range h.state.Park.Shadows.Held {
		if p := &h.state.Park.Shadows.Held[n]; p.By == id {
			p.Left, h.dirty = true, true
		}
	}
}

// lampSight is what somebody at the lamp sees. It never tells what others hold.
func (h *Holiday) lampSight(r *Resident, now time.Time) string {
	s := &h.state.Park.Shadows
	h.dirty = s.begins(now) || h.dirty
	text := "大燈慢慢掃過海面，對面剛好有一大片雲。"
	if shadow := h.onCloud(now); shadow != nil {
		text = "大燈照著對面的雲，雲上有" + shadow.look() + h.makers(shadow, r.ID, true)
	}
	var up []string
	for _, k := range shadowKinds {
		p, taken := s.held(k.id)
		switch {
		case !taken:
		case p.By == r.ID:
			up = append(up, "你擺好了"+k.name)
		case h.named(p.By):
			up = append(up, h.isles.nameOf(h.isles.residents[p.By])+"擺好了"+k.name)
		default:
			up = append(up, "有人擺好了"+k.name)
		}
	}
	if s.full() {
		text += "燈前" + strings.Join(up, "，") + "。" + h.nearlyTurned(now)
	} else if len(up) > 0 {
		text += "燈前" + strings.Join(up, "，") + "，擺的是什麼要等燈光轉過來才知道。還空著" + listed(s.missing()) + "。"
	}
	switch {
	case !h.admits(r, shadowStamp) || s.holds(r.ID) || s.full():
	case s.Made[r.ID] >= shadowsEach:
		text += fmt.Sprintf("你今晚已經擺了 %d 張影子，坐著看雲也很好。", shadowsEach)
	default:
		_, byKind := s.left()
		text += "想擺的話，用 gather，piece 挑一個部位：" + strings.Join(byKind, "；") + "。坐著看也很好。"
	}
	return text
}

// cloudSight is what look adds, at the lamp and wherever the cloud can be seen from.
func (h *Holiday) cloudSight(r *Resident, now time.Time) []string {
	if h.atLamp(r, now) {
		return []string{h.lampSight(r, now)}
	}
	if s := h.onCloud(now); s != nil {
		return []string{"燈塔那邊的雲上有" + s.look()}
	}
	return nil
}

func (h *Holiday) shadowPlan(now time.Time) []string {
	if !h.shadowsOpen() {
		return nil
	}
	when := fmt.Sprintf("%d:00 到隔天 %02d:00", lampOpens, lampCloses)
	if until, lit := lampLit(now); lit {
		when = "正在進行，到 " + clockTime(until)
		if quick(now) {
			when = "正在進行，" + ends(until, now)
		}
	} else if from, closes, dark := world.EveningOf(now); dark && now.Before(from) {
		when = "今天 " + clockTime(from) + " 到 " + clockTime(closes)
	} else if quick(now) {
		when = comes(world.NextAt(now, lampOpens*60), now) + "開始"
	}
	island := h.isles.world.Island(lampIsland)
	return []string{fmt.Sprintf("雲上的影子（%s的%s，%s，隨到隨玩）", island.Name, island.Cell(lampCell).Name, when)}
}

type ShadowPartView struct {
	Kind string `json:"kind"`
	Part string `json:"part"`
	Name string `json:"name"`
	// By is null for the little octopus and for somebody who is switched off.
	By      *GuestView `json:"by"`
	Octopus bool       `json:"octopus"`
}

type ShadowView struct {
	ID     string           `json:"id"`
	Parts  []ShadowPartView `json:"parts"`
	Motion string           `json:"motion"`
	Text   string           `json:"text"`
	Since  time.Time        `json:"since"`
	Until  time.Time        `json:"until"`
}

// HandView is somebody at the lamp. What it holds is a secret until the lamp turns.
type HandView struct {
	Kind string     `json:"kind"`
	Name string     `json:"name"`
	By   *GuestView `json:"by"`
}

type LampView struct {
	Hands []HandView `json:"hands"`
	Turns *time.Time `json:"turns"`
}

type ShadowReport struct {
	Open   bool        `json:"open"`
	Shadow *ShadowView `json:"shadow"`
	Lamp   LampView    `json:"lamp"`
}

func (h *Holiday) shadowReport() any {
	h.isles.mu.Lock()
	defer h.isles.mu.Unlock()
	now, s := h.isles.now(), &h.state.Park.Shadows
	by := func(p ShadowPart) *GuestView {
		if !h.named(p.By) {
			return nil
		}
		who, _ := h.isles.book.get(p.By)
		return &GuestView{ID: p.By, Name: who.Name, Color: who.color(), Here: h.waitsAtLamp(p)}
	}
	report := ShadowReport{Open: h.lamplight(now), Lamp: LampView{Hands: []HandView{}}}
	if shadow := h.onCloud(now); shadow != nil {
		view := &ShadowView{ID: shadow.ID, Motion: shadow.Motion, Text: "雲上有" + shadow.look() + h.makers(shadow, "", true), Since: shadow.Since, Until: shadow.Until}
		for _, p := range shadow.Parts {
			view.Parts = append(view.Parts, ShadowPartView{p.Kind, p.Part, p.name(), by(p), p.By == ""})
		}
		report.Shadow = view
	}
	if h.shadowsOpen() && len(s.Held) > 0 {
		turns := s.turns().UTC()
		report.Lamp.Turns = &turns
		for _, k := range shadowKinds {
			if p, taken := s.held(k.id); taken {
				report.Lamp.Hands = append(report.Lamp.Hands, HandView{k.id, k.name, by(p)})
			}
		}
	}
	return report
}

func (s *Stage) shadowRoute(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/shadows", s.audience.open(func(w http.ResponseWriter, req *http.Request) {
		s.shared(w, req, "shadows", s.arena.isles.holiday.shadowReport)
	}))
}
