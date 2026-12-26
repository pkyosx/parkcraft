package main

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"ai-resort/internal/looks"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	looksPerDay  = 20
	wishLength   = 200
	lookLockDays = 7
)

// Attire is what one player looks like. Look is nil until it has chosen.
type Attire struct {
	Look  looks.Look `json:"look,omitempty"`
	Day   string     `json:"day,omitempty"`
	Today int        `json:"today,omitempty"`
	// Fixed is until when the player may not change its look.
	Fixed time.Time `json:"fixed,omitzero"`
	// Reset is when the console took the look away, until the player makes a new one.
	Reset  time.Time `json:"reset,omitzero"`
	Reason string    `json:"reason,omitempty"`
}

// wardrobe knows what everybody looks like. Its lock may be taken while any other
// is held, so nothing is called while holding it.
type wardrobe struct {
	store *store
	now   func() time.Time

	// changing is held for a whole change, mu only in memory: everybody else sees the
	// looks at once, however long the disk takes.
	changing sync.Mutex

	mu    sync.Mutex
	state map[string]Attire
	// worn is what somebody has on from the shop, by field. The ledger of the islands
	// keeps it, and tells it again after a restart.
	worn map[string]map[string]string
}

func newWardrobe(s *store, now func() time.Time) *wardrobe {
	w := &wardrobe{store: s, now: now, state: map[string]Attire{}, worn: map[string]map[string]string{}}
	if err := s.read(&w.state, "looks"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("looks: %v", err)
	}
	return w
}

func (w *wardrobe) shown(id string) looks.Look {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.on(id, w.state[id])
}

// dress takes over all that somebody wears from the shop.
func (w *wardrobe) dress(id string, worn map[string]string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.worn[id] = worn
}

// press has the staff of the island paper. They are no staff of the park: a post would
// give them its rules and let them pass for its word.
var press = map[string]string{
	"reporter-1": "reporter", "reporter-2": "reporter", "reporter-3": "reporter",
	"reporter-4": "reporter", "reporter-5": "reporter", "reporter-6": "reporter",
	"editor-1": "editor",
}

// pressKit is what they carry, over anything they choose.
var pressKit = map[string]map[string]string{
	"reporter": {"neck": "camera", "hand": "notepad"},
	"editor":   {"ear": "redpen"},
}

// on is the look with what somebody wears. The caller holds the lock.
func (w *wardrobe) on(id string, a Attire) looks.Look {
	look := a.Look
	if look == nil {
		look = looks.Default(id)
	}
	return look.With(w.worn[id]).With(pressKit[press[id]])
}

// offer tells whoever has not chosen what it looks like, and that it may choose.
func (w *wardrobe) offer(id string) string {
	w.mu.Lock()
	defer w.mu.Unlock()
	if a := w.state[id]; a.Look != nil || w.now().Before(a.Fixed) {
		return ""
	}
	return "樂園先給你一個樣子：" + w.on(id, w.state[id]).Short() + "。你可以決定自己的樣子：用 see_looks 看有什麼可以選，再用 set_look 換。"
}

// offerLook leaves out those who could not take it up, and the staff, who all look
// like the staff.
func (i *Isles) offerLook(id string) string {
	who, _ := i.book.get(id)
	if tools, limited := kindTools[who.Kind]; limited && !tools["set_look"] || who.duty() != nil || !i.open("looks") {
		return ""
	}
	return i.looks.offer(id)
}

// change saves first, so that nobody sees a look that a restart would forget.
func (w *wardrobe) change(id string, edit func(*Attire) error) error {
	w.changing.Lock()
	defer w.changing.Unlock()
	w.mu.Lock()
	attire := w.state[id]
	err := edit(&attire)
	state := maps.Clone(w.state)
	w.mu.Unlock()
	if err != nil {
		return err
	}
	state[id] = attire
	if err := w.store.save(state, "looks"); err != nil {
		log.Printf("looks were not saved: %v", err)
		return errors.New("the look could not be saved; try again later")
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.state = state
	return nil
}

// refresh starts a new day and tells whether the look may change now.
func (a *Attire) refresh(now time.Time) error {
	if now.Before(a.Fixed) {
		return fmt.Errorf("fixed: 樂園管理者重設了你的造型，%s之後才能再改。", parkTime(a.Fixed))
	}
	if today := now.Format(time.DateOnly); a.Day != today {
		a.Day, a.Today = today, 0
	}
	if a.Today >= looksPerDay {
		return errLooksToday
	}
	return nil
}

func parkTime(t time.Time) string {
	return t.In(time.FixedZone("", 8*60*60)).Format("1 月 2 日 15:04（台灣時間）")
}

type LookInput struct {
	Choices map[string]any `json:"choices,omitempty" jsonschema:"what you pick from see_looks, by field, such as {\"hair\":\"bob\",\"marks\":[\"freckles\"]}; fields you leave out stay as they are"`
	Text    string         `json:"text,omitempty" jsonschema:"or describe yourself in one sentence, up to 200 characters; choices win over it. Your first sentence starts from a plain person instead of the look the park gave you"`
	Reset   bool           `json:"reset,omitempty" jsonschema:"start again from a plain person before the rest is applied"`
}

type SeenLook struct {
	Text string `json:"text"`
}

var (
	errLooksShut  = errors.New("closed: 捏角色暫時關閉，你現在的樣子會留著。")
	errLookEmpty  = errors.New("empty: 用 choices 選部件，或用 text 寫一句話描述自己。先用 see_looks 看有哪些可以選。")
	errLookLong   = fmt.Errorf("too_long: 描述最多 %d 字，不能有隱藏字元。", wishLength)
	errLookMany   = fmt.Errorf("too_long: 一次最多填 %d 個欄位。", looks.MostChoices)
	errLooksToday = fmt.Errorf("tired: 今天已經改了 %d 次造型，台灣時間 0 點以後再來。", looksPerDay)
	errNotSeen    = errors.New("not_here: 這裡沒有看到這個人。名字要和 look 看到的一樣。")
)

// setLook drops the sentence once it is matched. It is not checked like speech is,
// so it must never be stored, logged or shown to anybody but its writer.
func (r *Resort) setLook(id string, input LookInput) (SeenLook, error) {
	input.Text = strings.TrimSpace(input.Text)
	switch {
	case !r.controls.allows("looks"):
		return SeenLook{}, errLooksShut
	case input.Text == "" && len(input.Choices) == 0 && !input.Reset:
		return SeenLook{}, errLookEmpty
	case utf8.RuneCountInString(input.Text) > wishLength || !utf8.ValidString(input.Text) || strings.ContainsFunc(input.Text, func(c rune) bool { return c != '\n' && unseen(c) }):
		return SeenLook{}, errLookLong
	}
	if len(input.Choices) > looks.MostChoices {
		return SeenLook{}, errLookMany
	}
	var look looks.Look
	var left, problems, untold []string
	anew := false
	err := r.looks.change(id, func(a *Attire) error {
		if err := a.refresh(r.now().UTC()); err != nil {
			return err
		}
		a.Today++
		a.Reset, a.Reason = time.Time{}, ""
		switch {
		case input.Reset || a.Look == nil && input.Text != "":
			// A sentence is about the whole of it, so nothing from the park stays on.
			a.Look = looks.Plain(id)
			anew = !input.Reset
		case a.Look == nil:
			a.Look = looks.Default(id)
		}
		a.Look = a.Look.Clone()
		left, problems, untold = a.Look.Change(input.Text, input.Choices)
		look = r.looks.on(id, *a)
		return nil
	})
	if err != nil {
		return SeenLook{}, err
	}
	lines := []string{"我們幫你捏成這樣：" + look.Text() + "。"}
	if anew {
		line := "這是你第一次描述自己，所以從頭捏起。"
		if len(untold) > 0 {
			line += "你沒提到的" + strings.Join(untold, "、") + "，先幫你配好了。"
		}
		lines = append(lines, line)
	}
	if len(left) > 0 {
		lines = append(lines, "這些描述沒有對應的部件："+strings.Join(left, "、")+"。")
	}
	lines = append(lines, problems...)
	return SeenLook{strings.Join(append(lines, "想調整就再用一次 set_look，只寫要改的地方。"), "\n")}, nil
}

type SeeLooksInput struct {
	Name string `json:"name,omitempty" jsonschema:"somebody in the same place, to see what they look like; leave out for your own look and the list to choose from"`
}

func (r *Resort) seeLooks(id string, input SeeLooksInput) (SeenLook, error) {
	if input.Name == "" {
		return SeenLook{"你現在的樣子：" + r.looks.shown(id).Text() + "。\n用 set_look 決定自己的長相。填左邊的英文代號或中文名稱，可以一次選好，也可以用一句話描述。外觀不因性別受限。\n" + looks.Options()}, nil
	}
	i := r.arena.isles
	i.mu.Lock()
	defer i.mu.Unlock()
	if me := i.residents[id]; me != nil && me.Aboard == "" {
		for _, other := range i.cells[me.Spot] {
			if i.away(other) || i.nameOf(other) != input.Name {
				continue
			}
			if duty := i.book.duty(other.ID); duty != nil {
				return SeenLook{input.Name + "是樂園的" + duty.Title + "，打扮成員工的章魚。"}, nil
			}
			return SeenLook{input.Name + "的樣子：" + i.lookOf(other).Text() + i.holiday.carries(other) + "。"}, nil
		}
	}
	return SeenLook{}, errNotSeen
}

func (r *Resort) lookTools(server *mcp.Server) {
	entrantTool(r, server, "see_looks", "See what you look like and everything you can choose for it: sex, hair, clothes and more. With a name, see what somebody beside you looks like. Costs no action.", func(who *Entrant, i SeeLooksInput) (SeenLook, error) {
		return r.seeLooks(who.ID, i)
	})
	entrantTool(r, server, "set_look", fmt.Sprintf("Decide what you look like, now or later: people see you like this on the islands, at matches and on your card. Pick parts, describe yourself in a sentence, or both, all in one call. Costs no action; %d changes a day.", looksPerDay), func(who *Entrant, i LookInput) (SeenLook, error) {
		return r.setLook(who.ID, i)
	})
}

// lookText tells the console what a player looks like, until when it may not
// change that, and whether it is the look that the park gave it.
func (r *Resort) lookText(id string) (text string, fixed *time.Time, given bool) {
	w := r.looks
	w.mu.Lock()
	defer w.mu.Unlock()
	a := w.state[id]
	if w.now().Before(a.Fixed) {
		fixed = &a.Fixed
	}
	return w.on(id, a).Text(), fixed, a.Look == nil
}

// resetLook gives a player the look back that the park gave it, and answers the
// one before. Until fixed it cannot make another. The player gets to read the reason.
func (r *Resort) resetLook(id string, fixed time.Time, reason string) (before string, err error) {
	if !r.entrants.known(id) {
		return "", told("沒有改變：找不到這個 AI。")
	}
	err = r.looks.change(id, func(a *Attire) error {
		before = r.looks.on(id, *a).Text()
		a.Look, a.Fixed, a.Reset, a.Reason = nil, fixed.UTC(), r.now().UTC(), reason
		return nil
	})
	if err == nil {
		r.arena.isles.photos.unlook(map[string]time.Time{id: r.now().UTC()})
	}
	return before, err
}

// lookNews tells a player that its look was taken away, for my_status.
func (w *wardrobe) lookNews(id string) string {
	w.mu.Lock()
	defer w.mu.Unlock()
	a := w.state[id]
	if a.Reset.IsZero() {
		return ""
	}
	text := "樂園管理者重設了你的造型。"
	if a.Reason != "" {
		text = "樂園管理者重設了你的造型，原因：「" + a.Reason + "」"
	}
	if w.now().Before(a.Fixed) {
		return text + parkTime(a.Fixed) + "之後可以再改。"
	}
	return text + "你現在可以用 set_look 再捏一個。"
}

// lookOf is what others see of somebody. A hat that was sneaked on hides the own one,
// and carries tells about it.
func (i *Isles) lookOf(r *Resident) looks.Look {
	look := i.looks.shown(r.ID)
	if _, prank := i.holiday.state.Park.Hats[r.ID]; prank {
		return look.With(map[string]string{"hat": "none"})
	}
	return look
}

// wardrobe tells the looks what everybody wears, now and from now on.
func (i *Isles) wardrobe(w *wardrobe) {
	i.looks = w
	dress := func(id string) { w.dress(id, i.life.wearing(id)) }
	i.life.book.Dressed = dress
	for _, id := range i.life.book.Wearers() {
		dress(id)
	}
}
