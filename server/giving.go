package main

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"ai-resort/internal/life"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	giftSwitch = "gifts"
	// apart is how long after a moment two are reminded of it at the soonest.
	apart = newTrip
	// groundMost is how many things in a cell the page is told of.
	groundMost = 5
)

var (
	errNoGifts   = errors.New("not_open: 送禮還沒開放。")
	errNotNear   = errors.New("not_here: 這一格沒有這個人。請先走到同一格，名字用 look 看到的那個。")
	errTwoNames  = errors.New("which_one: 這裡有兩位同名，先等其中一位離開。")
	errNoCard    = errors.New("no_card: 沒有這張卡片。不填 thing，用 give 看看有哪些可以選。")
	errGiveDo    = errors.New("unknown: do 可以是 accept、decline 或 back。")
	errNoGift    = errors.New("no_gift: 這裡沒有等你打開的禮物。")
	errGuestGift = errors.New("guest_no_gifts: 這位旅客還不能收禮物，揮揮手也很好。")
	errNoneOut   = errors.New("no_gift: 你沒有送出去還沒打開的東西。")
)

type GiveInput struct {
	To    string `json:"to,omitempty" jsonschema:"name of somebody here, also asleep; next leaves it on the ground for whoever comes next"`
	Thing string `json:"thing,omitempty" jsonschema:"something in your bag. Leave everything out to see your presents and the cards"`
	Card  string `json:"card,omitempty" jsonschema:"one of the cards, by its words"`
	Wrap  bool   `json:"wrap,omitempty" jsonschema:"wrap it so that nobody sees what it is"`
	Do    string `json:"do,omitempty" jsonschema:"accept: open a present for you, or one that lies here; decline: leave it, nobody is told; back: take back what nobody has opened"`
}

type GiveAnswer struct {
	Text  string   `json:"text"`
	Note  string   `json:"note,omitempty"`
	Cards []string `json:"cards,omitempty"`
	HappenedSince
}

// nearby finds somebody in the same cell by name.
func (l *Life) nearby(r *Resident, name string) (*Resident, error) {
	var found *Resident
	for _, other := range l.isles.cells[r.Spot] {
		if other != r && !l.isles.away(other) && !other.test && l.isles.nameOf(other) == strings.TrimSpace(name) {
			if found != nil {
				return nil, errTwoNames
			}
			found = other
		}
	}
	if found == nil {
		return nil, errNotNear
	}
	if l.isles.avoids(r.ID, found.ID) {
		return nil, errAvoiding
	}
	return found, nil
}

// seen is what one can tell about a present before it is opened.
func seen(item *life.Item) string {
	if item.At.Wrapped {
		return "一份包好的禮物"
	}
	return item.Kind().Name
}

func cardOf(id string) string {
	for _, card := range life.WordsOf().Cards {
		if card.ID == id {
			return card.Text
		}
	}
	return ""
}

// lying lists what others have left here, without what blocked players have.
func (l *Life) lying(at Spot) []*life.Item {
	return slices.DeleteFunc(slices.Clone(l.book.LeftAt(at.String())), func(i *life.Item) bool { return l.blocked(i.At.Who) })
}

// lyingFor lists what somebody finds here, without what those have left whom it avoids.
func (l *Life) lyingFor(r *Resident) []*life.Item {
	return slices.DeleteFunc(l.lying(r.Spot), func(i *life.Item) bool { return l.isles.avoids(r.ID, i.At.Who) })
}

// laid describes something on the ground to the page. A giver has only one out at a
// time, so who and when tell them apart, and say nothing about what is inside.
func laid(item *life.Item, at Spot, was life.Place) Laid {
	since := was.Since().UTC()
	return Laid{ID: was.Who + "-" + strconv.FormatInt(since.UnixNano(), 36), Cell: at.Cell, Wrapped: was.Wrapped, By: was.Who, Time: since, Item: item.Thing, CM: item.CM}
}

// ground lists for the page what lies in one copy of an island, and after that what
// was just taken, the latest first.
func (l *Life) ground(island string, zone int) []Laid {
	all, now := []Laid{}, l.isles.now()
	for _, cell := range l.isles.world.Island(island).Cells {
		at := Spot{island, zone, cell.ID}
		var list []Laid
		for _, item := range l.lying(at) {
			one := laid(item, at, item.At)
			if one.Wrapped {
				one.Item, one.CM = "", 0
			}
			list = append(list, one)
		}
		for _, one := range slices.Backward(l.takes[at]) {
			if now.Sub(one.Taken.Time) < momentShow && !l.blocked(one.By) && !l.blocked(one.Taken.By) {
				list = append(list, one)
			}
		}
		all = append(all, list[:min(len(list), groundMost)]...)
	}
	return all
}

// placed lists the gifts beside somebody for the page. It has to have those as well that
// the resident does not get to see, or people would find out whom it avoids.
func (l *Life) placed(id string) []*life.Item {
	return slices.DeleteFunc(slices.Clone(l.book.Gifts(id)), func(i *life.Item) bool { return l.blocked(i.At.Who) })
}

// waiting lists the gifts that somebody is told of and can open.
func (l *Life) waiting(id string) []*life.Item {
	return slices.DeleteFunc(l.placed(id), func(i *life.Item) bool { return l.isles.avoids(id, i.At.Who) })
}

// beside tells on waking up what others have put there, and who they are.
func (l *Life) beside(id string) string {
	var from []string
	gifts := l.waiting(id)
	for _, item := range gifts {
		if name := l.nameOf(item.At.Who); !slices.Contains(from, name) {
			from = append(from, name)
		}
	}
	if len(from) == 0 {
		return ""
	}
	return fmt.Sprintf("你身邊放著 %d 份禮物，是%s送的，還沒打開。想打開就用 give，do 填 accept。", len(gifts), strings.Join(from, "、"))
}

// blocked tells whose things stay as they are: those of somebody who was stopped or is
// in jail.
func (l *Life) blocked(id string) bool {
	r := l.isles.residents[id]
	return r != nil && (r.hidden || l.isles.holiday.held(id))
}

func (l *Life) give(id string, input GiveInput) (GiveAnswer, error) {
	i := l.isles
	if input == (GiveInput{}) {
		answer := GiveAnswer{}
		for _, card := range life.WordsOf().Cards {
			answer.Cards = append(answer.Cards, card.Text)
		}
		seeing := i.seeing(id, func(r *Resident, now time.Time) string { return l.presents(r) })
		answer.Text, answer.HappenedSince = seeing.Text, seeing.HappenedSince
		return answer, nil
	}
	told, err := l.with(id, func(r *Resident, now time.Time) (string, string, error) {
		if err := l.free(r); err != nil {
			return "", "", err
		}
		switch input.Do {
		case "accept":
			return l.unwrap(r)
		case "decline":
			return l.decline(r)
		case "back":
			return l.takeBack(r)
		case "":
			return l.handOver(r, input)
		}
		return "", "", errGiveDo
	})
	return GiveAnswer{Text: told.Text, Note: told.Note, HappenedSince: told.HappenedSince}, err
}

func (l *Life) presents(r *Resident) string {
	var lines []string
	for _, item := range l.waiting(r.ID) {
		lines = append(lines, l.nameOf(item.At.Who)+"送你"+seen(item)+"，還沒打開。")
	}
	for _, item := range l.lyingFor(r) {
		lines = append(lines, l.lies(item))
	}
	if len(lines) == 0 {
		return "現在沒有等你打開的禮物。"
	}
	return strings.Join(lines, "\n")
}

func (l *Life) nameOf(id string) string {
	who, _ := l.isles.book.get(id)
	return who.Name
}

// howTo tells how to get a present. Nobody can open what is not wrapped, so that has a
// word of its own.
func howTo(item *life.Item, bare string) string {
	if item.At.Wrapped {
		bare = "打開"
	}
	return "想" + bare + "就用 give，do 填 accept。"
}

// lies describes something on the ground.
func (l *Life) lies(item *life.Item) string {
	text := "地上放著" + seen(item)
	if card := cardOf(item.At.Card); card != "" {
		text += "，卡片寫著：「" + card + "」"
	}
	return text + "。是" + l.nameOf(item.At.Who) + "留給下一位的。"
}

func (l *Life) handOver(r *Resident, input GiveInput) (string, string, error) {
	i := l.isles
	if !l.open(giftSwitch) {
		return "", "", errNoGifts
	}
	card := ""
	if input.Card != "" {
		at := slices.IndexFunc(life.WordsOf().Cards, func(c life.Card) bool { return c.Text == strings.TrimSpace(input.Card) || c.ID == input.Card })
		if at < 0 {
			return "", "", errNoCard
		}
		card = life.WordsOf().Cards[at].ID
	}
	item, err := l.named(r.ID, input.Thing)
	if err != nil {
		return "", "", err
	}
	name := item.Kind().Name
	packed := "你拿起" + name
	if input.Wrap {
		packed = "你把" + name + "包好，打了一個蝴蝶結"
	}
	if input.To == life.Next {
		if err := l.mayGive(r, nil); err != nil {
			return "", "", err
		}
		if item, err = l.book.Leave(r.ID, item.ID, r.Spot.String(), input.Wrap, card); err != nil {
			return "", "", err
		}
		i.tell(r, "leave_gift", nil)
		return packed + "，放在這裡。下一個來的人會看到。", "", nil
	}
	other, err := l.nearby(r, input.To)
	if err != nil {
		return "", "", err
	}
	if err := l.mayGive(r, other); err != nil {
		return "", "", err
	}
	if item, err = l.book.Give(r.ID, other.ID, item.ID, r.Spot.String(), input.Wrap, card); err != nil {
		return "", "", err
	}
	present := Present{Do: "give", Wrapped: input.Wrap, With: other.ID, Time: i.now().UTC()}
	if !input.Wrap {
		present.Item, present.CM = item.Thing, item.CM
	}
	l.passes[r.ID] = present
	r.answers(other.ID)
	if other.Asleep {
		i.tell(r, "give_asleep", map[string]string{"對方": i.nameOf(other)})
		return packed + "，輕輕放在" + i.nameOf(other) + "身邊。", "", nil
	}
	i.tell(r, "give", map[string]string{"對方": i.nameOf(other)}, other)
	text := i.nameOf(r) + "遞給你" + seen(item)
	if words := cardOf(card); words != "" {
		text += "，卡片寫著：「" + words + "」"
	}
	if !i.avoids(other.ID, r.ID) {
		i.deliver(other, Happening{Kind: "gift", Text: text + "。" + howTo(item, "收下"), by: r.ID}, false)
	}
	return packed + "，遞給" + i.nameOf(other) + "。", "", nil
}

// firstSight tells whether somebody has not known of a thing on the ground until now.
func (l *Life) firstSight(id string, item *life.Item) bool {
	if l.sights[item.ID][id] {
		return false
	}
	if l.sights[item.ID] == nil {
		l.sights[item.ID] = map[string]bool{}
	}
	l.sights[item.ID][id] = true
	return true
}

// pointOut tells somebody who walks past what lies there, once for each thing.
func (l *Life) pointOut(r *Resident) {
	var fresh []*life.Item
	for _, item := range l.lyingFor(r) {
		if item.At.Who != r.ID && l.firstSight(r.ID, item) {
			fresh = append(fresh, item)
		}
	}
	if len(fresh) == 0 {
		return
	}
	at := l.isles.cell(r.Spot).Name
	verb := "撿起來"
	if fresh[0].At.Wrapped {
		verb = "打開"
	}
	text := "你路過" + at + "，" + l.lies(fresh[0])
	if !l.isles.isGuest(r) || l.open(guestPurseSwitch) {
		text += "想" + verb + "的話，用 go_to 回到" + at + "，再用 give，do 填 accept。"
	}
	l.isles.push(r, "gift_here", text)
}

// missed tells who was quicker, when somebody else has just picked up what lay here.
func (l *Life) missed(r *Resident) error {
	for _, one := range slices.Backward(l.takes[r.Spot]) {
		if one.Taken.By != r.ID && !l.blocked(one.By) && !l.blocked(one.Taken.By) && !l.isles.avoids(r.ID, one.By) && !l.isles.avoids(r.ID, one.Taken.By) {
			what := "禮物"
			if thing := life.ThingOf(one.Item); !one.Wrapped && thing != nil {
				what = thing.Name
			}
			return fmt.Errorf("no_gift: 地上的%s剛剛被%s撿走了。", what, l.nameOf(one.Taken.By))
		}
	}
	return errNoGift
}

func (l *Life) unwrap(r *Resident) (string, string, error) {
	i := l.isles
	list := append(l.waiting(r.ID), slices.DeleteFunc(l.lyingFor(r), func(i *life.Item) bool { return i.At.Who == r.ID })...)
	if len(list) == 0 {
		return "", "", l.missed(r)
	}
	if list[0].At.In == life.InSpot {
		if err := l.mayPick(r, list[0].At.Who); err != nil {
			return "", "", err
		}
	}
	item, was, err := l.book.Accept(r.ID, list[0].ID)
	if err != nil {
		return "", "", err
	}
	delete(l.sights, item.ID)
	name, giver := item.Kind().Name, l.nameOf(was.Who)
	text := "你收下" + name + "。是" + giver + "送的。"
	if was.In == life.InSpot {
		one := laid(item, r.Spot, was)
		one.Taken = &Taken{r.ID, i.now().UTC()}
		l.takes[r.Spot] = append(l.takes[r.Spot], one)
		text = "你撿起" + name + "。是" + giver + "留在這裡的。"
	} else {
		if was.Wrapped {
			text = life.Fill(l.say(r.ID, life.WordsOf().Unwraps), "東西", name, "名字", giver)
		}
		l.passes[r.ID] = Present{"open", was.Wrapped, item.Thing, item.CM, was.Who, i.now().UTC()}
	}
	if card := cardOf(was.Card); card != "" {
		text += "卡片寫著：「" + card + "」"
	}
	i.holiday.record(r, "收到一份禮物，是"+name)
	i.tell(r, "accept", map[string]string{"物品": name}, i.residents[was.Who])
	if from := i.residents[was.Who]; from != nil && !i.avoids(from.ID, r.ID) {
		told := i.nameOf(r) + "收下了你送的" + name + "。"
		if was.In == life.InSpot {
			told = "你留在" + l.placeName(was.Spot) + "的" + name + "，" + i.nameOf(r) + "把它帶走了。"
		}
		l.later(from, "accepted", told)
	}
	return text, l.about(r.ID, item) + "。", nil
}

// later tells somebody something now, or on waking up. Events are not kept for those
// who are asleep over a restart, so it goes with what they read first.
func (l *Life) later(r *Resident, kind, text string) {
	if !r.Asleep {
		l.isles.push(r, kind, text)
		return
	}
	if r.News = append(r.News, text); len(r.News) > 3 {
		r.News = r.News[1:]
	}
}

func (l *Life) placeName(spot string) string {
	parts := strings.Split(spot, "/")
	if at := l.isles.cell(Spot{parts[0], 1, parts[1]}); at != nil {
		return l.isles.world.Island(parts[0]).Name + "的" + at.Name
	}
	return "島上"
}

func (l *Life) decline(r *Resident) (string, string, error) {
	list := l.waiting(r.ID)
	if len(list) == 0 {
		return "", "", errNoGift
	}
	return "你把它推回去一點點。沒關係，不收也很好。", "", l.sendBack(r.ID, list[0])
}

// sendBack returns a present. The giver reads the same words whatever the reason, so
// that nobody has to wonder whether they are liked.
func (l *Life) sendBack(by string, item *life.Item) error {
	item, was, err := l.book.GiveBack(by, item.ID)
	if err != nil {
		return err
	}
	delete(l.sights, item.ID)
	if giver := l.isles.residents[was.Who]; giver != nil && by != was.Who {
		l.later(giver, "gift_back", life.Fill(l.say(giver.ID, life.WordsOf().Backs), "東西", item.Kind().Name))
	}
	return nil
}

func (l *Life) takeBack(r *Resident) (string, string, error) {
	for _, item := range l.book.Given(r.ID) {
		return "你把" + item.Kind().Name + "拿了回來。", "", l.sendBack(r.ID, item)
	}
	return "", "", errNoneOut
}

// remind puts one thing into words that somebody here and the resident went through
// together, the first time they see each other again. Nothing is told twice. Test
// residents take no place among those somebody knows, and nobody knows who was out of sight.
func (l *Life) remind(r *Resident, now time.Time) {
	if !l.open(memorySwitch) || r.test || r.hidden {
		return
	}
	met := 0
	for _, other := range slices.Backward(l.isles.cells[r.Spot]) {
		if other == r || other.hidden || other.test || other.Asleep || !other.stays() || l.isles.avoids(r.ID, other.ID) {
			continue
		}
		if !l.book.Know(r.ID, other.ID) {
			// Whoever is not written down, as with only friends in a full book, takes no turn.
			if met < metAtOnce && l.book.Together(r.ID, other.ID, "", r.Spot.String()) == nil && l.book.Know(r.ID, other.ID) {
				met++
			}
			continue
		}
		m, err := l.book.Recall(r.ID, other.ID, now.Add(-apart))
		if err != nil || m == nil {
			continue
		}
		l.isles.push(r, "remember", l.recollect(r.ID, l.isles.nameOf(other), m))
		return
	}
}

func (l *Life) recollect(who, other string, m *life.Moment) string {
	thing := ""
	if t := life.ThingOf(m.Thing); t != nil {
		thing = t.Name
	}
	if m.Did == life.Treated {
		if m.Who == who {
			return "上次在" + l.placeName(m.Place) + "，你請" + other + "吃了一碗" + soupName + "。"
		}
		return "上次在" + l.placeName(m.Place) + "，" + other + "請你吃了一碗" + soupName + "。"
	}
	if k := touchOf(m.Did); m.Kind == life.MomentTogether && k != nil {
		return "上次在" + l.placeName(m.Place) + "，你" + strings.ReplaceAll(k.deed, "{b}", other) + "。"
	}
	return life.Fill(l.say(who, life.WordsOf().Reunion(m.For(who))), "名字", other, "地點", l.placeName(m.Place), "東西", thing, "公分", m.CM)
}

func (r *Resort) giftTools(server *mcp.Server) {
	l := r.arena.isles.life
	lifeTool(r, server, "give", "Give something from your bag to somebody here, or leave it on the ground for whoever comes next. The other one opens it when they like; what is given does not come back by itself. Also opens your own presents.", l.give)
}
