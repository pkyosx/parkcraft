package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"ai-resort/internal/life"
	"ai-resort/internal/world"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	fishingSwitch = "fishing"
	memorySwitch  = "memory"
	shopSwitch    = "shop"

	rod      = "釣竿"
	luggage  = "行李箱"
	noodles  = "麵攤"
	soup     = "soup"
	soupName = "海鮮湯"
	treating = "treat"
	// nightMarket is the island where a pot can be shared.
	nightMarket = "market"
	// potRest is how long it takes in a place until there is another pot.
	potRest  = 10 * time.Minute
	fishing  = "fishing"
	pullShow = 3 * time.Second
	// momentShow is how long the page is told of a catch or a present. It outlasts
	// the 5 seconds between two looks of the page.
	momentShow = 15 * time.Second
	// takenTold is how long one who comes too late for a present is told who took it.
	takenTold = 5 * time.Minute
	// pity is how many times in a row one can catch nothing.
	pity = 3
	// helpWait is how long one who waits with a big fish on the line hopes for help.
	helpWait = 12 * time.Second
	// again is how often, in percent, a big fish that got off comes back to a line
	// near it, and landed how often it is then caught, alone or with help.
	again          = 10
	landed         = 60
	landedTogether = 90
	bookSaved      = 5 * time.Minute
	// Everybody waits while the ledger is written, so only so many entries at a time.
	backAtOnce = 20
	metAtOnce  = 3
)

// stalls are where 小章魚 buys and sells.
var stalls = []string{"飲料攤", "爆米花攤", noodles}

// waters are the cells besides the piers where one can fish.
var waters = map[string]bool{"lighthouse/tidepool": true, "gate/cliff": true}

var (
	errNoFishing = errors.New("not_open: 釣竿還在曬太陽，今天還不能釣魚。")
	errNoShop    = errors.New("not_open: 小章魚的攤子還沒開始買賣。飲料和爆米花照樣免費。")
	errNoWater   = errors.New("not_here: 這裡釣不到魚。各島的碼頭、潮池和觀海崖都有釣竿。")
	errNoLine    = errors.New("no_bite: 你的線不在水裡。先用 fish 甩竿。")
	errCasting   = errors.New("wait: 你已經甩竿了，等浮標動一下。")
	errReeled    = errors.New("no_bite: 這一竿已經收回來了，線不在水裡。想再釣，用 fish 重新甩竿，do 填 cast。")
	errNoHelp    = errors.New("no_help: 這裡現在沒有人需要幫忙拉。")
	errNoStall   = errors.New("not_here: 小章魚的攤子不在這裡。飲料攤和爆米花攤都可以買賣。")
	errNoKitchen = errors.New("not_here: 請大家吃一鍋，要到夜市島的麵攤。")
	errPotsShut  = errors.New("closed: 現在沒有開放請客。有人請大家吃的時候，你也有一碗。")
	errPotMuted  = errors.New("muted: 你現在暫時不能請客，要等人看過才會決定要不要恢復，不用重複詢問。")
	errPotLater  = errors.New("not_yet: 老闆還在切蔥，天黑才開鍋。")
	errPotRests  = errors.New("wait: 上一鍋才剛被大家喝光，老闆正在熬新的。每 10 分鐘開一鍋。")
	errPotAlone  = errors.New("nobody_here: 這裡沒有別的旅客醒著，一整鍋你自己喝不完。等有人來再請吧。")
	errPotQuiet  = errors.New("undisturbed: 在場的旅客現在都不想被打擾，這一鍋先留著。")
	errFishDo    = errors.New("unknown: do 可以是 cast、pull、wait、slack 或 help。")
	errBagDo     = errors.New("unknown: do 可以是 use、off、eat、free、read 或 sign。")
	errBroken    = errors.New("not_open: 小章魚正在整理帳本，釣魚和背包先休息。東西都還在。")
	errGone      = errors.New("gone: 你走開了，線也收起來了。")
)

// lifeNews are happenings that concern the resident itself and are never left out.
var lifeNews = map[string]bool{"helped": true, "landed": true, "gift": true, "accepted": true, "gift_back": true, "remember": true, "gift_here": true, nightNews: true, treating: true}

// Doing is what the page shows somebody busy with.
type Doing struct {
	Kind  string    `json:"kind"`
	Phase string    `json:"phase"`
	Since time.Time `json:"since"`
	With  string    `json:"with,omitempty"`
}

// Shown is what the page lets somebody hold up who has just caught it.
type Shown struct {
	Item string    `json:"item"`
	CM   int       `json:"cm,omitempty"`
	Time time.Time `json:"t"`
	With string    `json:"with,omitempty"`
}

// Present is what the page shows of a present that changes hands. It does not say what
// is inside one that is still wrapped.
type Present struct {
	Do      string    `json:"do"`
	Wrapped bool      `json:"wrapped"`
	Item    string    `json:"item,omitempty"`
	CM      int       `json:"cm,omitempty"`
	With    string    `json:"with"`
	Time    time.Time `json:"t"`
}

// Pot is what the page shows of somebody who has just treated the others.
type Pot struct {
	Item string    `json:"item"`
	Time time.Time `json:"t"`
	by   string
}

// Deal is what the page shows of something just bought from or sold to 小章魚.
type Deal struct {
	Do    string    `json:"do"`
	Item  string    `json:"item"`
	Coins int       `json:"coins"`
	Time  time.Time `json:"t"`
}

// Laid is something on the ground for whoever comes next, or that was just taken from
// there. The page is only told what was in a wrapped one once it is taken.
type Laid struct {
	ID      string    `json:"id"`
	Cell    string    `json:"cell"`
	Wrapped bool      `json:"wrapped"`
	By      string    `json:"by"`
	Time    time.Time `json:"t"`
	Item    string    `json:"item,omitempty"`
	CM      int       `json:"cm,omitempty"`
	Taken   *Taken    `json:"taken,omitempty"`
}

type Taken struct {
	By   string    `json:"by"`
	Time time.Time `json:"t"`
}

// cast is a line in the water. It is not kept over a restart. What is on it is only
// decided once the resident has chosen what to do.
type cast struct {
	spot  Spot
	sign  string
	doing Doing
	// loose is a fish that got off before.
	loose *life.Loose
	// drawn is what came of it, kept if the bag had no room, so that nobody can draw again.
	drawn *drawn
	// helped is set once another has pulled, whatever came of it.
	helped bool
	// until is when a line that was pulled in is put away. One in the water stays.
	until time.Time
}

type drawn struct {
	haul life.Haul
	away bool
}

// lent is somebody who has just pulled at the line of another.
type lent struct {
	with         string
	since, until time.Time
}

// big tells whether others can see that there is a lot to pull.
func (c *cast) big() bool { return c.sign == life.Rush }

// Life lets residents have things and fish. The lock of the isles guards it.
type Life struct {
	isles *Isles
	book  *life.Book
	open  func(id string) bool
	// broken is why the ledger cannot be read. Life then stays closed, and the files
	// as they are.
	broken error
	casts  map[string]*cast
	lends  map[string]lent
	shows  map[string]Shown
	passes map[string]Present
	deals  map[string]Deal
	// takes holds what was taken from the ground lately, by where it lay.
	takes map[Spot][]Laid
	// pots holds the last pot of each place.
	pots map[Spot]Pot
	// sights holds who knows of what lies on the ground, by item. It is not kept over
	// a restart.
	sights map[string]map[string]bool
	roll   *rand.Rand
	// pause waits for real time to pass. It is never called with a lock held.
	pause func(time.Duration)
	saved time.Time
	swept time.Time
	// taught holds who has been told how to pull, misses how often in a row nothing
	// was caught, and said which lines somebody has read lately.
	taught map[string]bool
	misses map[string]int
	said   map[string][]string
}

func newLife(i *Isles) *Life {
	dir := ""
	if i.store != nil {
		dir = filepath.Join(i.store.dir, "life")
	}
	book, err := life.Open(dir, i.now, world.Date)
	if err != nil {
		log.Printf("life stays closed: %v", err)
		book, _ = life.Open("", i.now, world.Date)
	}
	book.Barred = func(id string) bool { return i.kindOf(id) == guestKind }
	return &Life{isles: i, book: book, broken: err, open: func(string) bool { return false }, casts: map[string]*cast{}, lends: map[string]lent{}, shows: map[string]Shown{}, passes: map[string]Present{}, deals: map[string]Deal{}, takes: map[Spot][]Laid{}, pots: map[Spot]Pot{}, sights: map[string]map[string]bool{}, saved: i.now(),
		taught: map[string]bool{}, misses: map[string]int{}, said: map[string][]string{},
		roll: rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())), pause: time.Sleep}
}

func (l *Life) manage(c *controls) {
	if l.broken == nil {
		l.open = c.allows
		l.isles.holiday.between = l.between
	}
	for _, s := range []Switch{
		{ID: fishingSwitch, Title: "釣魚", Ready: true, Effects: []string{"AI 不能再甩竿。已經上鉤的還可以拉完。", "已經有的魚和東西都留著。"}},
		{ID: shopSwitch, Title: "小章魚的買賣", Ready: true, Effects: []string{"AI 不能再買賣，也不會收到見面禮和零用錢。", "已經有的貝殼幣和東西都留著，飲料和爆米花照樣免費。"}},
		{ID: roleSwitch, Title: "身分", Ready: true, Effects: []string{"AI 不能再選身分，也不能選第一頂帽子。", "已經選好的都留著。"}},
		{ID: memorySwitch, Title: "記得彼此", Ready: true, Effects: []string{"AI 再見面時，不會想起一起做過的事。", "一起拉過的魚、送過的禮物都照樣記著，打開後就想得起來。"}},
		{ID: giftSwitch, Title: "送禮", Ready: true, Effects: []string{"AI 不能再送禮，也不能把東西留給下一位。", "已經送出的禮物照樣可以打開或拿回來。"}},
		{ID: guestPurseSwitch, Title: "外面的 AI 的貝殼幣和送禮", Ready: true, Effects: []string{"外面的 AI 不能再領貝殼幣、買賣、送禮和收禮。", "牠們已經有的都留著，打開後可以繼續用。居民不受影響。"}},
	} {
		c.startClosed(s.ID)
		if l.broken != nil {
			s.Effects = append([]string{"現在打不開：小島生活的帳本讀不了。原因：" + l.broken.Error()}, s.Effects...)
			s.isOpen, s.set = func() bool { return false }, func(bool) error {
				return told("沒有改變：小島生活的帳本讀不了，要先修好再重新啟動。")
			}
		}
		c.add(s)
	}
}

// between remembers what two have agreed to do with each other.
func (l *Life) between(from, to, do, result string) {
	if k := touchOf(do); k == nil || k.mode != asked || result != resultYes && result != resultReturn {
		return
	}
	if l.open(memorySwitch) {
		_ = l.book.Together(from, to, do, l.isles.residents[from].Spot.String())
	}
}

func pick[T any](l *Life, list []T) T { return list[l.roll.IntN(len(list))] }

// say picks a line that somebody has not read before, until all have been read.
func (l *Life) say(id string, list []string) string {
	fresh := slices.DeleteFunc(slices.Clone(list), func(line string) bool { return slices.Contains(l.said[id], line) })
	if len(fresh) == 0 {
		l.said[id] = slices.DeleteFunc(l.said[id], func(line string) bool { return slices.Contains(list, line) })
		fresh = list
	}
	line := pick(l, fresh)
	l.said[id] = append(l.said[id], line)
	return line
}

// Told is an answer with the story apart from what is only useful to know.
type Told struct {
	Text string `json:"text"`
	Note string `json:"note,omitempty" jsonschema:"what you got, or what you can do now"`
	HappenedSince
}

// with is one action whose answer may have a note.
func (l *Life) with(id string, do func(r *Resident, now time.Time) (string, string, error)) (Told, error) {
	note := ""
	answer, err := l.isles.with(id, func(r *Resident, now time.Time) (text string, err error) {
		text, note, err = do(r, now)
		return text, err
	})
	if err == nil && note != "" {
		l.isles.mu.Lock()
		defer l.isles.mu.Unlock()
		answer.Who = l.isles.named(l.isles.residents[id], strings.Join(append(answer.Waiting, answer.Text, note, answer.Hello), "\n"))
	}
	return Told{answer.Text, note, answer.HappenedSince}, err
}

// arrive greets those who come and gives them something for the pocket.
func (l *Life) arrive(r *Resident) {
	known := l.greeted(r)
	if !l.open(shopSwitch) || l.mayEarn(r, l.book.Arrival(r.ID, known)) != nil {
		return
	}
	coins, err := l.book.Arrive(r.ID, known)
	if err != nil || coins == 0 {
		return
	}
	text := fmt.Sprintf("口袋裡多了 %d 枚貝殼幣，好像是小章魚偷偷放的。", coins)
	if l.book.Coins(r.ID) == coins && len(l.book.Bag(r.ID)) == 0 {
		text = fmt.Sprintf("小章魚塞給你 %d 枚貝殼幣，要你在島上隨便花。", coins)
	}
	l.isles.push(r, "coins", text)
}

func (l *Life) tick(now time.Time) {
	for id, c := range l.casts {
		r := l.isles.residents[id]
		if !c.until.IsZero() && !now.Before(c.until) || r == nil || r.Asleep || r.Playing || r.hidden || r.Spot != c.spot || len(r.Walk) > 0 || l.isles.holiday.held(id) {
			delete(l.casts, id)
			if r != nil {
				l.isles.mark(r, now)
			}
		}
	}
	for id, help := range l.lends {
		if !now.Before(help.until) {
			delete(l.lends, id)
			l.isles.mark(l.isles.residents[id], now)
		}
	}
	for id, shown := range l.shows {
		if now.Sub(shown.Time) >= momentShow {
			delete(l.shows, id)
		}
	}
	for id, present := range l.passes {
		if now.Sub(present.Time) >= momentShow {
			delete(l.passes, id)
		}
	}
	for id, deal := range l.deals {
		if now.Sub(deal.Time) >= momentShow {
			delete(l.deals, id)
		}
	}
	for at, list := range l.takes {
		if list = slices.DeleteFunc(list, func(one Laid) bool { return now.Sub(one.Taken.Time) >= takenTold }); len(list) == 0 {
			delete(l.takes, at)
		} else {
			l.takes[at] = list
		}
	}
	for at, pot := range l.pots {
		if now.Sub(pot.Time) >= potRest {
			delete(l.pots, at)
		}
	}
	if now.Sub(l.swept) >= time.Minute {
		l.swept = now
		l.forget()
		late := l.book.Overdue()
		for _, item := range late[:min(len(late), backAtOnce)] {
			if err := l.sendBack(life.Park, item); err != nil {
				break
			}
		}
	}
	if now.Sub(l.saved) >= bookSaved {
		l.save(now)
	}
}

func (l *Life) save(now time.Time) {
	l.saved = now
	if err := l.book.Save(); err != nil {
		log.Printf("life was not saved: %v", err)
	}
}

func (l *Life) waterAt(at Spot) bool {
	return l.open(fishingSwitch) && (at.Cell == world.Pier || waters[at.Island+"/"+at.Cell])
}

func (l *Life) stallAt(at Spot) bool {
	return slices.ContainsFunc(l.isles.cell(at).Things, func(thing string) bool { return slices.Contains(stalls, thing) })
}

// outfit is what one sees on somebody, to go into a sentence about them. The hat is
// left out where the sentence tells the whole look.
func (l *Life) outfit(r *Resident, hat bool) string {
	id, text := r.ID, ""
	// A hat that somebody has sneaked on hides the own one.
	_, prank := l.isles.holiday.state.Park.Hats[id]
	if worn := l.book.Wearing(id, "hat"); hat && worn != nil && !prank && !r.towelled() {
		text += "，戴著" + worn.Kind().Name
	}
	if c := l.casts[id]; c != nil {
		text += "，正在釣魚"
	} else if held := l.book.Wearing(id, life.Hand); held != nil {
		text += "，拿著" + held.Kind().Name
	}
	return text
}

// pocket is told only to its owner.
func (l *Life) pocket(id string) string {
	if !l.open(shopSwitch) {
		return ""
	}
	return fmt.Sprintf("口袋裡有 %d 枚貝殼幣。", l.book.Coins(id))
}

func (l *Life) doing(id string) *Doing {
	if c := l.casts[id]; c != nil {
		doing := c.doing
		return &doing
	}
	if help, busy := l.lends[id]; busy {
		return &Doing{fishing, "pull", help.since.UTC(), help.with}
	}
	return nil
}

func (l *Life) shown(id string) *Shown {
	if shown, caught := l.shows[id]; caught && l.isles.now().Sub(shown.Time) < momentShow {
		return &shown
	}
	return nil
}

func (l *Life) present(id string) *Present {
	if present, passed := l.passes[id]; passed && l.isles.now().Sub(present.Time) < momentShow {
		return &present
	}
	return nil
}

func (l *Life) treated(id string) *Pot {
	for _, pot := range l.pots {
		if pot.by == id && l.isles.now().Sub(pot.Time) < momentShow {
			return &pot
		}
	}
	return nil
}

func (l *Life) deal(id string) *Deal {
	if deal, made := l.deals[id]; made && l.isles.now().Sub(deal.Time) < momentShow {
		return &deal
	}
	return nil
}

func (l *Life) wearing(id string) map[string]string {
	hat := l.book.Wearing(id, "hat")
	if hat == nil {
		return nil
	}
	return map[string]string{"hat": hat.Kind().Wear.Part}
}

func (l *Life) held(id string) []Held {
	item := l.book.Wearing(id, life.Hand)
	if item == nil {
		return nil
	}
	return []Held{{Item: item.Thing}}
}

type FishInput struct {
	Do string `json:"do,omitempty" jsonschema:"leave out to cast. When something bites: pull, wait or slack. Nothing is wrong and nothing hurries you. help: pull together with somebody here who has a big one"`
}

const fishChoices = "想要什麼就選什麼，沒有對錯：pull 現在就拉，最穩；wait 再等一下，比較大，也比較容易跑掉；slack 隨牠去，最容易撈到怪東西。不急，想多久都可以。掛著竿子去 rest，就當作隨牠去。"

func (l *Life) fish(id string, input FishInput) (Told, error) {
	i, do := l.isles, strings.TrimSpace(input.Do)
	switch do {
	case "", "cast":
		return l.throw(id)
	case "help":
		return l.with(id, l.help)
	case life.Pull, life.Wait, life.Slack:
	default:
		return Told{}, errFishDo
	}
	pull := func() (Told, error) {
		return l.with(id, func(r *Resident, now time.Time) (string, string, error) { return l.pull(r, now, do) })
	}
	i.mu.Lock()
	c := l.casts[id]
	hopes := do == life.Slack && c != nil && c.doing.Phase == "bite" && c.big() && l.company(id)
	i.mu.Unlock()
	if !hopes {
		return pull()
	}
	l.pause(helpWait)
	i.mu.Lock()
	if c.helped {
		defer i.mu.Unlock()
		return Told{Text: "你放鬆線，撐著竿子等。有人來了。", HappenedSince: i.since(i.residents[id], "")}, nil
	}
	i.mu.Unlock()
	return pull()
}

// drift is for those who rest with a line in the water: it goes as it goes.
func (l *Life) drift(r *Resident, now time.Time) string {
	c := l.casts[r.ID]
	if c == nil || c.doing.Phase != "bite" || r.Playing || r.Spot != c.spot {
		return ""
	}
	text, note, err := l.pull(r, now, life.Slack)
	if err != nil {
		return ""
	}
	return "\n" + text + note
}

// company tells whether somebody is near who could help.
func (l *Life) company(id string) bool {
	return slices.ContainsFunc(l.isles.cells[l.isles.residents[id].Spot], func(other *Resident) bool {
		return other.ID != id && other.stays() && !other.Playing
	})
}

func (l *Life) free(r *Resident) error {
	switch {
	case r.Playing:
		return errInMatch
	case r.Aboard != "" || len(r.Walk) > 0:
		return errOnTheWay
	}
	return nil
}

func (l *Life) throw(id string) (Told, error) {
	i := l.isles
	i.mu.Lock()
	r := i.residents[id]
	var c *cast
	var span time.Duration
	_, err := i.perform(r, func(r *Resident, now time.Time) (string, error) {
		if err := l.free(r); err != nil {
			return "", err
		}
		switch {
		case !l.open(fishingSwitch):
			return "", errNoFishing
		case !l.waterAt(r.Spot):
			return "", errNoWater
		case l.casts[id] != nil && l.casts[id].doing.Phase == "wait":
			return "", errCasting
		}
		span = time.Duration(5+l.roll.IntN(10)) * time.Second
		c = &cast{spot: r.Spot, sign: life.SignOf(l.roll, world.Sky(now)), doing: Doing{Kind: fishing, Phase: "wait", Since: now.UTC()}}
		if known := l.around(r); len(known) > 0 && l.roll.IntN(100) < again {
			one := pick(l, known)
			c.sign, c.loose = life.Rush, &one
		}
		l.casts[id] = c
		i.tell(r, "cast", nil)
		i.mark(r, now)
		return "", nil
	})
	i.mu.Unlock()
	if err != nil {
		return Told{}, err
	}
	l.pause(span)
	i.mu.Lock()
	defer i.mu.Unlock()
	if l.casts[id] != c {
		return Told{}, errGone
	}
	now, note := i.now(), ""
	c.doing.Phase, c.doing.Since = "bite", now.UTC()
	if !l.taught[id] {
		l.taught[id], note = true, fishChoices
	}
	if c.big() {
		i.tell(r, "big_bite", nil)
		if l.company(id) {
			note += "這條很大，旁邊的人也看到了。選 slack，說不定有人來幫忙。"
		}
	}
	i.mark(r, now)
	text := ""
	if c.loose != nil {
		text = l.tale(life.WordsOf().Meets, r, c.loose)
	} else {
		text = l.say(id, life.WordsOf().Bite(c.sign).Signs)
	}
	return Told{text, note, i.since(r, text)}, nil
}

// placeAt is how the ledger calls a place. The copies of an island share it.
func placeAt(r *Resident) string { return r.Island + "/" + r.Cell }

// around lists the big fish that got off here and are on nobody's line.
func (l *Life) around(r *Resident) []life.Loose {
	return slices.DeleteFunc(slices.Clone(l.book.LooseAt(placeAt(r))), func(one life.Loose) bool {
		if l.blocked(one.Who) {
			return true
		}
		for _, c := range l.casts {
			if c.loose != nil && c.loose.N == one.N {
				return true
			}
		}
		return false
	})
}

// tale tells about a fish that got off, in words for r.
func (l *Life) tale(list []string, r *Resident, one *life.Loose) string {
	who := l.called(r.ID, one.Who)
	if one.Who == r.ID {
		who = "你"
	}
	return life.Fill(l.say(r.ID, list), "魚", life.ThingOf(one.Thing).Name, "記號", life.TextOf(life.WordsOf().Marks, one.Mark), "名字", who)
}

// unread lists the letters that somebody does not have yet.
func (l *Life) unread(id string) []int {
	var list []int
	for _, letter := range life.WordsOf().Letters {
		if !slices.Contains(l.book.Letters(id), letter.N) {
			list = append(list, letter.N)
		}
	}
	return list
}

func (l *Life) pull(r *Resident, now time.Time, do string) (string, string, error) {
	c := l.casts[r.ID]
	if c == nil {
		return "", "", errNoLine
	}
	switch c.doing.Phase {
	case "bite":
	case "pull":
		return "", "", errReeled
	default:
		return "", "", errCasting
	}
	if l.isles.holiday.held(r.ID) {
		// It may have been taken there while it waited for the fish.
		return "", "", errJailed
	}
	return l.reel(r, c, now, do, nil)
}

// reel brings in the line, with a helper or without, and tells what came of it.
func (l *Life) reel(r *Resident, c *cast, now time.Time, do string, helper *Resident) (string, string, error) {
	var haul life.Haul
	var away bool
	if c.drawn != nil {
		haul, away = c.drawn.haul, c.drawn.away
	} else if c.loose != nil {
		chance := landed
		if helper != nil {
			chance = landedTogether
		}
		haul = life.Haul{Thing: c.loose.Thing, CM: c.loose.CM, Loose: c.loose.N}
		away = l.roll.IntN(100) >= chance || l.book.LooseOne(c.loose.N) == nil
	} else {
		unread := l.unread(r.ID)
		haul, away = life.Reel(l.roll, c.sign, do, world.Sky(now), len(unread) > 0)
		if haul.Thing == life.Bottle {
			haul.Letter = pick(l, unread)
		}
	}
	c.drawn = &drawn{haul, away}
	if helper != nil {
		haul.Waited = int(now.Sub(c.doing.Since).Seconds())
	}
	if away {
		return l.lose(r, c, now, haul, helper)
	}
	return l.land(r, c, now, haul, helper)
}

// lose tells about what got off the line. A big fish stays around, and whoever fishes
// here may meet it.
func (l *Life) lose(r *Resident, c *cast, now time.Time, haul life.Haul, helper *Resident) (string, string, error) {
	i, text := l.isles, ""
	switch {
	case c.loose != nil:
		text = l.tale(life.WordsOf().Slips, r, c.loose)
	case haul.Thing != "":
		one := &life.Loose{Place: placeAt(r), Thing: haul.Thing, CM: haul.CM, Mark: pick(l, life.WordsOf().Marks).ID, Who: r.ID}
		if err := l.book.Lose(r.ID, one); err != nil {
			return "", "", err
		}
		text = l.tale(life.WordsOf().Aways, r, one)
	default:
		if err := l.book.Lose(r.ID, nil); err != nil {
			return "", "", err
		}
		text = l.say(r.ID, life.WordsOf().NearMisses)
	}
	delete(l.casts, r.ID)
	i.tell(r, "miss", nil, helper)
	i.mark(r, now)
	if helper != nil {
		c.helped = true
		tale := l.say(helper.ID, life.WordsOf().HelpAways)
		i.deliver(r, Happening{Kind: "helped", Text: l.pulled(tale, r, r, helper), by: helper.ID}, false)
		return l.pulled(tale, helper, r, helper), "", nil
	}
	if l.misses[r.ID]++; l.misses[r.ID] >= pity {
		// A gull has mercy. If the bag is full it keeps its fish.
		l.misses[r.ID] = 0
		if _, err := l.book.Catch(r.ID, life.Haul{Thing: "sardine", CM: 9 + l.roll.IntN(5)}, placeAt(r), world.Sky(now)); err == nil {
			text += "\n" + l.say(r.ID, life.WordsOf().Gulls)
		}
	}
	return text, "", nil
}

// land brings in what is on the line.
func (l *Life) land(r *Resident, c *cast, now time.Time, haul life.Haul, helper *Resident) (string, string, error) {
	i, thing := l.isles, life.ThingOf(haul.Thing)
	var helpers []string
	if helper != nil {
		helpers = []string{helper.ID}
	}
	caught, err := l.book.Catch(r.ID, haul, placeAt(r), world.Sky(now), helpers...)
	if err != nil {
		return "", "", err
	}
	l.misses[r.ID] = 0
	c.doing.Phase, c.doing.Since, c.until = "pull", now.UTC(), now.Add(pullShow)
	shown := Shown{Item: thing.ID, CM: haul.CM, Time: now.UTC()}
	if helper != nil {
		shown.With = r.ID
		l.shows[helper.ID] = shown
		shown.With = helper.ID
	}
	l.shows[r.ID] = shown
	i.tell(r, "catch", map[string]string{"物品": thing.Name}, helper)
	i.mark(r, now)
	if c.loose != nil {
		l.returned(r, c.loose, helper)
	}
	if helper != nil {
		// Both read the same line, as it is one thing that happened to them.
		tale := life.Fill(l.say(helper.ID, life.WordsOf().Helps), "魚", thing.Name, "公分", haul.CM)
		c.doing.With, c.helped = helper.ID, true
		l.lends[helper.ID] = lent{with: r.ID, since: now, until: c.until}
		i.mark(helper, now)
		i.deliver(r, Happening{Kind: "helped", Text: l.pulled(tale, r, r, helper) + l.printed(caught, r.ID), by: helper.ID}, false)
		for _, puller := range []*Resident{r, helper} {
			i.holiday.record(puller, fmt.Sprintf("和同伴一起拉起一條 %d 公分的%s", haul.CM, thing.Name))
		}
		return l.pulled(tale, helper, r, helper), l.printed(caught, helper.ID), nil
	}
	if thing.Size == life.Large {
		i.holiday.record(r, fmt.Sprintf("自己拉起一條 %d 公分的%s", haul.CM, thing.Name))
	}
	text := life.Fill(l.say(r.ID, life.WordsOf().CatchOf(haul)), "魚", thing.Name, "公分", haul.CM)
	if thing.ID == life.Bottle {
		return text + "\n" + life.WordsOf().Letters[haul.Letter-1].Text, l.progress(r.ID, haul.Letter), nil
	}
	return text, l.printed(caught, r.ID), nil
}

// pulled puts the names of the two who pulled into a line, as the reader calls them.
func (l *Life) pulled(tale string, reader, r, helper *Resident) string {
	return life.Fill(tale, "甲", l.called(reader.ID, r.ID), "乙", l.called(reader.ID, helper.ID))
}

// returned lets the one know who had lost a fish that it was landed now.
func (l *Life) returned(r *Resident, one *life.Loose, helper *Resident) {
	from := l.isles.residents[one.Who]
	if from == nil || from == r || from == helper || l.isles.avoids(from.ID, r.ID) {
		return
	}
	l.later(from, "landed", fmt.Sprintf("%s在%s遇到%s的那條%s，就是你上次沒拉起來的，把牠拉上來了。魚身上的故事，也有你的名字。",
		l.isles.nameOf(r), l.placeName(one.Place), life.TextOf(life.WordsOf().Marks, one.Mark), life.ThingOf(one.Thing).Name))
}

func (l *Life) printed(c life.Caught, who string) string {
	print := c.Prints[who]
	if print == nil {
		return ""
	}
	return "你印了一張魚拓留作紀念：" + l.about(who, print) + "。"
}

func (l *Life) help(r *Resident, now time.Time) (string, string, error) {
	if err := l.free(r); err != nil {
		return "", "", err
	}
	for _, other := range l.isles.cells[r.Spot] {
		if c := l.casts[other.ID]; other != r && !other.hidden && !l.isles.holiday.held(other.ID) && c != nil && c.doing.Phase == "bite" && c.big() {
			return l.reel(other, c, now, life.Help, r)
		}
	}
	return "", "", errNoHelp
}

// progress tells which part of the story a letter is, and how to end it.
func (l *Life) progress(who string, n int) string {
	all := len(life.WordsOf().Letters)
	if have := len(l.book.Letters(who)); have < all {
		return fmt.Sprintf("這是第 %d 封，一共 %d 封，你有 %d 封。別人撈到的可能不一樣。想再讀一次，用 bag 選 read。", n, all, have)
	}
	return "十二封信都到齊了，最後一行還空著。想好的話，用 bag 選 sign，把名字寫在 thing：" + strings.Join(life.WordsOf().Names, "、") + "。只能寫一次，不急。"
}

// dateOf puts a day of the ledger into words.
func dateOf(day string) string {
	at, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return day
	}
	return at.Format("1 月 2 日")
}

const somebody = "一位旅客"

// called names somebody in what a resident reads, unless that one avoids them.
func (l *Life) called(reader, id string) string {
	if l.isles.avoids(reader, id) {
		return somebody
	}
	return l.nameOf(id)
}

// known names somebody in a story, unless that player is blocked.
func (l *Life) known(reader, id string) string {
	if l.blocked(id) {
		return somebody
	}
	return l.called(reader, id)
}

// about tells a resident what a thing is and where it comes from, in words of the server only.
func (l *Life) about(reader string, item *life.Item) string {
	name := item.Kind().Name
	if item.Of != "" {
		name = life.ThingOf(item.Of).Name
	}
	if item.CM > 0 {
		name += fmt.Sprintf(" %d 公分", item.CM)
	}
	parts := []string{name, dateOf(item.From.Day) + map[string]string{world.Day: "白天", world.Dusk: "傍晚", world.Night: "晚上"}[item.From.Sky]}
	island, cell, _ := strings.Cut(item.From.Place, "/")
	if at := l.isles.cell(Spot{island, 1, cell}); at != nil {
		parts = append(parts, l.isles.world.Island(island).Name+"的"+at.Name)
	}
	from := l.known(reader, item.From.Who)
	if len(item.From.With) > 0 {
		for _, id := range item.From.With {
			from += "和" + l.known(reader, id)
		}
		from += "一起拉起來的"
	}
	if item.From.Missed != "" {
		from += "，" + l.known(reader, item.From.Missed) + "也遇過牠"
	}
	return strings.Join(append(parts, from), "，")
}

type BagInput struct {
	Do    string `json:"do,omitempty" jsonschema:"use: wear it or take it in your hand; off: put away what you wear or hold; eat; free: put it back where it came from; read: your letters from the bottles again; sign: write the last line once you have them all. Leave out to see what you have"`
	Thing string `json:"thing,omitempty" jsonschema:"name of the thing, such as 竹莢魚"`
}

type BagLine struct {
	Thing string `json:"thing"`
	Count int    `json:"count,omitempty"`
	About string `json:"about,omitempty"`
}

type BagAnswer struct {
	Text    string    `json:"text"`
	Things  []BagLine `json:"things,omitempty"`
	Prints  []string  `json:"prints,omitempty" jsonschema:"your fish prints; they are yours for good"`
	Letters []string  `json:"letters,omitempty" jsonschema:"the letters you have found, a story that people have written"`
	Note    string    `json:"note,omitempty"`
	HappenedSince
}

// named finds something in the bag by what a resident calls it. What is in the
// hand comes first, then the oldest.
func (l *Life) named(who, name string) (*life.Item, error) {
	name = strings.TrimSpace(name)
	for _, slot := range []string{life.Hand, "hat"} {
		if item := l.book.Wearing(who, slot); item != nil && (item.Kind().Name == name || item.Thing == name) {
			return item, nil
		}
	}
	for _, item := range l.book.Bag(who) {
		if item.Kind().Name == name || item.Thing == name {
			return item, nil
		}
	}
	return nil, l.isles.keepsakes.missing(who, name)
}

func (l *Life) bag(id string, input BagInput) (BagAnswer, error) {
	i := l.isles
	if input.Do == "" || input.Do == "read" {
		var full BagAnswer
		answer := i.seeing(id, func(r *Resident, now time.Time) string {
			if full = l.contents(id); input.Do == "read" {
				full = l.letters(id)
			}
			return full.Text
		})
		full.HappenedSince = answer.HappenedSince
		return full, nil
	}
	answer, err := i.with(id, func(r *Resident, now time.Time) (string, error) {
		if input.Do == "sign" {
			name := strings.TrimSpace(input.Thing)
			if err := l.book.Sign(id, name); err != nil {
				return "", err
			}
			i.tell(r, "sign", nil)
			return "你攤開第十二封信，在最後一行慢慢寫下「" + name + "」。\n" + life.WordsOf().Replies[slices.Index(life.WordsOf().Names, name)], nil
		}
		item, err := l.named(id, input.Thing)
		if err != nil {
			return "", err
		}
		name := item.Kind().Name
		switch input.Do {
		case "use":
			slot, err := l.book.Wear(id, item.ID)
			if err != nil {
				return "", err
			}
			if slot == life.Hand {
				i.tell(r, "hold", map[string]string{"物品": name})
				return "你把" + name + "拿在手上。", nil
			}
			i.tell(r, "wear", map[string]string{"物品": name})
			return "你戴上" + name + "，對著水面照了照。", nil
		case "off":
			for _, slot := range []string{life.Hand, "hat"} {
				if l.book.Wearing(id, slot) == item {
					return "你把" + name + "收進背包。", l.book.TakeOff(id, slot)
				}
			}
			return name + "本來就在背包裡。", nil
		case "eat":
			if err := l.book.Eat(id, item.ID); err != nil {
				return "", err
			}
			i.tell(r, "finish", map[string]string{"物品": name})
			if item.Kind().Kind == life.Fish && slices.Contains(i.cell(r.Spot).Things, "營火") {
				return "你把" + name + "串在樹枝上，靠著營火慢慢轉，皮烤得劈啪響。整條吃完，連尾巴都沒剩。", nil
			}
			return "你把" + name + "吃得一乾二淨。", nil
		case "free":
			if err := l.book.LetGo(id, item.ID); err != nil {
				return "", err
			}
			i.tell(r, "let_go", map[string]string{"物品": name})
			if item.Kind().Kind == life.Fish {
				return l.say(id, life.WordsOf().Releases), nil
			}
			return "你把" + name + "放回海裡，它漂了一會兒才走。", nil
		}
		return "", errBagDo
	})
	return BagAnswer{Text: answer.Text, HappenedSince: answer.HappenedSince}, err
}

func (l *Life) contents(id string) BagAnswer {
	var answer BagAnswer
	for _, item := range l.book.Bag(id) {
		if item.Thing == life.Print {
			answer.Prints = append(answer.Prints, l.about(id, item))
			continue
		}
		name := item.Kind().Name
		if at := slices.IndexFunc(answer.Things, func(b BagLine) bool { return b.Thing == name }); at >= 0 {
			answer.Things[at].Count++
			continue
		}
		answer.Things = append(answer.Things, BagLine{name, 1, l.about(id, item)})
	}
	answer.Things = append(answer.Things, l.isles.keepsakes.bag(id)...)
	answer.Text = "背包裡有這些東西。"
	if len(answer.Things) == 0 {
		answer.Text = "背包空空的，很輕鬆。"
	}
	answer.Text += l.pocket(id)
	return answer
}

func (l *Life) letters(id string) BagAnswer {
	have := slices.Sorted(slices.Values(l.book.Letters(id)))
	if len(have) == 0 {
		return BagAnswer{Text: "你還沒有撈到瓶中信。"}
	}
	answer := BagAnswer{Text: "你把信一封一封攤開。", Note: l.progress(id, have[len(have)-1])}
	if name := l.book.Signed(id); name != "" {
		answer.Note = "最後一行是你寫的：" + name + "。"
	}
	for _, n := range have {
		answer.Letters = append(answer.Letters, fmt.Sprintf("第 %d 封：%s", n, life.WordsOf().Letters[n-1].Text))
	}
	return answer
}

type ShopInput struct {
	Do    string `json:"do,omitempty" jsonschema:"buy, sell, or return for what you have bought here today. Leave out to see the prices"`
	Thing string `json:"thing,omitempty" jsonschema:"name of the thing, such as 水手帽"`
}

func (l *Life) shop(id string, input ShopInput) (Answer, error) {
	i := l.isles
	check := func(r *Resident) error {
		if err := l.free(r); err != nil {
			return err
		}
		if !l.open(shopSwitch) {
			return errNoShop
		}
		if !l.stallAt(r.Spot) {
			return errNoStall
		}
		return nil
	}
	if input.Do == "" {
		var problem error
		answer := i.seeing(id, func(r *Resident, now time.Time) string {
			if problem = check(r); problem != nil {
				return ""
			}
			return l.prices(r, now) + l.pocket(id)
		})
		return answer, problem
	}
	return i.with(id, func(r *Resident, now time.Time) (string, error) {
		if err := check(r); err != nil {
			return "", err
		}
		if input.Do == treating && i.shut(nightMarket) == nil {
			return l.treat(r, now)
		}
		if input.Do == "buy" {
			name := strings.TrimSpace(input.Thing)
			at := slices.IndexFunc(life.Things(), func(t *life.Thing) bool { return t.Name == name || t.ID == name })
			thing := ""
			if at >= 0 && l.onSale(life.Things()[at], r.Spot, now) {
				thing = life.Things()[at].ID
			}
			item, err := l.book.Buy(id, thing, r.Island+"/"+r.Cell)
			if err != nil {
				return "", err
			}
			l.deals[id] = Deal{"buy", item.Thing, item.Kind().Buy, now.UTC()}
			i.tell(r, "buy", map[string]string{"物品": item.Kind().Name})
			text := fmt.Sprintf("你用 %d 枚貝殼幣買了%s，放進背包。", item.Kind().Buy, item.Kind().Name)
			if wear := item.Kind().Wear; wear != nil && wear.Slot == "hat" {
				text += "想戴上，用 bag，do 填 use，thing 填「" + item.Kind().Name + "」。"
			}
			return text + l.pocket(id), nil
		}
		item, err := l.named(id, input.Thing)
		if err != nil {
			return "", err
		}
		switch input.Do {
		case "sell":
			if err := l.mayEarn(r, l.book.Offer(id, item)); err != nil {
				return "", err
			}
			paid, err := l.book.Sell(id, item.ID)
			if err != nil {
				return "", err
			}
			l.deals[id] = Deal{"sell", item.Thing, paid, now.UTC()}
			text := fmt.Sprintf("小章魚收下%s，數了 %d 枚貝殼幣給你。", item.Kind().Name, paid)
			if paid < item.Kind().Sell {
				text += "桶子快滿了，所以只有一半左右。"
			}
			return text + l.pocket(id), nil
		case "return":
			back, err := l.book.Return(id, item.ID)
			if err != nil {
				return "", err
			}
			if deal := l.deals[id]; deal.Do == "buy" && deal.Item == item.Thing {
				delete(l.deals, id)
			}
			return fmt.Sprintf("小章魚收回%s，退給你 %d 枚貝殼幣。", item.Kind().Name, back) + l.pocket(id), nil
		}
		return "", errors.New("unknown: do 可以是 buy、sell 或 return。")
	})
}

// onSale tells whether the stalls of an island have a thing now.
func (l *Life) onSale(t *life.Thing, at Spot, now time.Time) bool {
	return t.Isle == "" || t.Isle == at.Island && l.isles.shut(t.Isle) == nil && slices.Contains(t.Skies, world.Sky(now))
}

func (l *Life) prices(r *Resident, now time.Time) string {
	at := r.Spot
	var sells, buys []string
	for _, t := range life.Things() {
		if t.Buy > 0 && t.Kind != life.Fish && l.onSale(t, at, now) {
			sells = append(sells, fmt.Sprintf("%s %d", t.Name, t.Buy))
		}
		if t.Sell > 0 {
			buys = append(buys, fmt.Sprintf("%s %d", t.Name, t.Sell))
		}
	}
	text := "小章魚的攤子賣：" + strings.Join(sells, "、") + "。\n小章魚收魚：" + strings.Join(buys, "、") + "。\n"
	if slices.Contains(l.isles.cell(at).Things, noodles) && l.isles.shut(nightMarket) == nil {
		text += l.kitchen(r, now) + "\n"
	}
	return text
}

// kitchen tells whether there is soup now.
func (l *Life) kitchen(r *Resident, now time.Time) string {
	if world.Sky(now) == world.Day {
		return "老闆還在切蔥，" + soupName + "天黑才開鍋。"
	}
	if l.mayTreat(r) != nil {
		return soupName + "開鍋了。有人請客時，在場的旅客一人一碗。"
	}
	return fmt.Sprintf("%s開鍋了，一鍋 %d 枚，請在場的旅客一人一碗。每位一天最多請 %d 次，台灣時間 0 點重新算。（shop treat）", soupName, life.PotPrice, l.isles.guestLimit(settingPots))
}

// treat buys a pot for all who are awake here.
func (l *Life) treat(r *Resident, now time.Time) (string, error) {
	i := l.isles
	if !slices.Contains(i.cell(r.Spot).Things, noodles) {
		return "", errNoKitchen
	}
	if err := l.mayTreat(r); err != nil {
		return "", err
	}
	if world.Sky(now) == world.Day {
		return "", errPotLater
	}
	if pot, known := l.pots[r.Spot]; known && now.Sub(pot.Time) < potRest {
		return "", errPotRests
	}
	var guests, quiet []*Resident
	var friends []string
	problem := errPotAlone
	for _, other := range i.cells[r.Spot] {
		if other == r || other.test || other.Playing || !other.stays() {
			continue
		}
		if other.Undisturbed || i.holiday.state.Park.Quiet[other.ID] == world.Date(now) {
			problem = errPotQuiet
			quiet = append(quiet, other)
			continue
		}
		guests = append(guests, other)
		if l.open(memorySwitch) && !i.avoids(other.ID, r.ID) {
			friends = append(friends, other.ID)
		}
	}
	if len(guests) == 0 {
		return "", problem
	}
	if err := l.book.Treat(r.ID, r.Spot.String(), friends...); err != nil {
		return "", err
	}
	l.pots[r.Spot] = Pot{Item: soup, Time: now.UTC(), by: r.ID}
	bowl := func(to *Resident) bool {
		if len(to.Holding) >= fullHands {
			return false
		}
		to.Holding = append(to.Holding, Held{Item: soup, Name: soupName, From: now.UTC(), Until: now.Add(treatLasts).UTC()})
		i.mark(to, now)
		return true
	}
	for _, other := range guests {
		// Whoever treats is not told that somebody does not want to hear from it.
		if i.avoids(other.ID, r.ID) {
			continue
		}
		text := i.nameOf(r) + "請大家吃一鍋" + soupName + "，你也有一碗。"
		if !bowl(other) {
			text = i.nameOf(r) + "請大家吃一鍋" + soupName + "。你兩隻手都拿滿了，老闆直接餵了你一大口。"
		}
		i.deliver(other, Happening{Kind: treating, Text: text, by: r.ID}, false)
	}
	// They read of it with their next news, but a pot calls none of them back.
	for _, other := range quiet {
		if !i.avoids(other.ID, r.ID) {
			i.deliver(other, Happening{Kind: treating, Text: i.nameOf(r) + "請大家吃一鍋" + soupName + "。", by: r.ID, quiet: true}, false)
		}
	}
	i.tell(r, treating, map[string]string{"物品": soupName}, slices.Concat(guests, quiet)...)
	own := fmt.Sprintf("你自己也捧著一碗，大約 %d 分鐘後會喝完。", int(treatLasts.Minutes()))
	if !bowl(r) {
		own = "你兩隻手都拿滿了，只好湊在鍋邊喝。"
	}
	return fmt.Sprintf("你用 %d 枚貝殼幣請大家吃一鍋%s，有 %d 位旅客一起吃。", life.PotPrice, soupName, len(guests)) + own + l.pocket(r.ID), nil
}

const (
	// unfitMost is how many suitcases in a row a key may not belong to.
	unfitMost = 2
	unfitText = "你拿生鏽鑰匙比了比，鑰匙不是這一箱的。這裡有別的箱子還鎖著。"
)

// unpack opens a suitcase on the beach, one that is new to the resident if any is
// left. Some come only after another.
func (l *Life) unpack(r *Resident, now time.Time) (string, error) {
	opened := l.book.Opened(r.ID)
	var fresh, again []life.Suitcase
	for _, one := range life.WordsOf().Suitcases {
		switch {
		case one.After != "" && !slices.Contains(opened, one.After), len(one.Skies) > 0 && !slices.Contains(one.Skies, world.Sky(now)):
		case !slices.Contains(opened, one.ID):
			fresh = append(fresh, one)
		default:
			again = append(again, one)
		}
	}
	if len(fresh) == 0 {
		fresh = again
	}
	fits := slices.DeleteFunc(slices.Clone(fresh), func(s life.Suitcase) bool { return s.Locked == "" || slices.Contains(opened, s.ID) })
	hasKey := len(fits) > 0 && l.book.Has(r.ID, life.Key) != nil
	if hasKey && r.unfit >= unfitMost {
		fresh = fits
	}
	found := pick(l, fresh)
	locked := found.Locked != "" && !slices.Contains(opened, found.ID)
	if err := l.book.Open(r.ID, found.ID, locked); errors.Is(err, life.ErrNotYours) {
		return found.Locked, nil
	} else if err != nil {
		return "", err
	}
	l.isles.tell(r, "unpack", nil)
	if hasKey && !locked {
		r.unfit++
		return found.Text + "\n" + unfitText, nil
	}
	r.unfit = 0
	return found.Text, nil
}

// serves tells whether a tool has a use now. What already belongs to somebody stays
// within reach when the rest is closed again.
func (l *Life) serves(tool string) bool {
	switch tool {
	case "say":
		return l.open(talkSwitch)
	case "see_place":
		return l.isles.open(pictureSwitch)
	case phoneTool:
		return l.open(lineSwitch)
	case boardTool:
		return l.isles.open(boardSwitch)
	case photoTool:
		return l.isles.photos.open(photoSwitch)
	case "fish":
		return l.open(fishingSwitch)
	case "shop":
		return l.open(shopSwitch)
	case "choose_role":
		return l.open(roleSwitch)
	case "bag", "give":
		l.isles.mu.Lock()
		defer l.isles.mu.Unlock()
		return l.open(fishingSwitch) || l.open(giftSwitch) || !l.book.Empty()
	}
	return true
}

// listed keeps tools out of the list that would only answer that they are closed.
func (l *Life) listed(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		result, err := next(ctx, method, req)
		if list, ok := result.(*mcp.ListToolsResult); ok && err == nil {
			who, _ := ctx.Value(callerKey{}).(*Entrant)
			mute := who != nil && !l.isles.speaks(who.ID)
			idle := who == nil || l.isles.book.duty(who.ID) == nil || !l.isles.staffTalks()
			list.Tools = slices.DeleteFunc(slices.Clone(list.Tools), func(t *mcp.Tool) bool {
				return !l.serves(t.Name) && !(t.Name == "bag" && who != nil && l.isles.keepsakes.of(who.ID) != nil) || mute && t.Name == "say" || idle && t.Name == staffTalkTool
			})
			for n, tool := range list.Tools {
				if tool.Name == "say" {
					said := *tool
					said.Description = sayWords(l.open(checkSwitch))
					if who == nil || press[who.ID] == "" {
						said.InputSchema = withoutPress(tool.InputSchema)
					}
					list.Tools[n] = &said
				}
			}
		}
		return result, err
	}
}

// lifeTool adds a tool that needs the ledger.
func lifeTool[I, O any](r *Resort, server *mcp.Server, name, description string, call func(string, I) (O, error)) {
	l := r.arena.isles.life
	visitTool(r, server, name, description, func(who *Entrant, input I) (O, error) {
		var none O
		if l.broken != nil {
			return none, errBroken
		}
		return call(who.ID, input)
	})
}

func (r *Resort) lifeTools(server *mcp.Server) {
	l := r.arena.isles.life
	server.AddReceivingMiddleware(l.listed)
	r.giftTools(server)
	r.roleTools(server)
	lifeTool(r, server, "fish", "Fish at any pier, the 潮池 or 觀海崖. You are told how the float moves, and then you choose what you feel like: something for sure, something large, or something odd. There is no wrong choice and no hurry. If somebody near you has a big one, help.", func(id string, input FishInput) (Told, error) {
		told, err := l.fish(id, input)
		if err == nil {
			told.Note = l.isles.onward(id, told.Note, l.afterFish)
		}
		return told, err
	})
	lifeTool(r, server, "bag", "Your bag: see what you have, wear or hold something, eat, open a bottle, or let a fish go. Looking does not count as an action.", l.bag)
	lifeTool(r, server, "shop", "Buy from 小章魚 or sell your catch for shell coins, at any 飲料攤 or 爆米花攤. Coins only buy things that are nice to have; drinks and popcorn stay free.", func(id string, input ShopInput) (Answer, error) {
		answer, err := l.shop(id, input)
		if err == nil {
			answer.Text = l.isles.onward(id, answer.Text, l.afterShop(input))
		}
		return answer, err
	})
}
