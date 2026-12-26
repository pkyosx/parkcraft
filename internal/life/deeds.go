package life

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

const (
	whyWelcome = "welcome"
	whyTopUp   = "top_up"
	whyCatch   = "catch"
	whyFind    = "find"
	whySell    = "sell"
	whyBuy     = "buy"
	whyReturn  = "return"
	whyEat     = "eat"
	whyFree    = "let_go"
	whyWear    = "wear"
	whySign    = "sign"
	whyMoment  = "moment"
	whyTold    = "told"
	whyUndo    = "undo"
	whyGive    = "give"
	whyAccept  = "accept"
	whyBack    = "gift_back"
	whyAway    = "away"
	whyHat     = "hat"
	whyTreat   = "treat"
	whyVoid    = "void"
)

const (
	welcome   = 80
	topUpTo   = 40
	topUpMost = 20
	pocket    = 1000
	bagMost   = 30
	sameMost  = 10

	// The park pays in full for the first fullPay coins of a day, half after that,
	// and nothing once it has paid dayPay.
	fullPay = 40
	dayPay  = 60

	giftsADay  = 3
	sentADay   = 40
	gotADay    = 40
	sentAWeek  = 120
	giftWaits  = 3 * 24 * time.Hour
	giftsQueue = 5
	spotMost   = 3

	// PotPrice is what a pot of soup for all costs.
	PotPrice = 24
)

var (
	ErrNotYours   = errors.New("not_yours: 你的背包裡沒有這個。用 bag 看看有什麼。")
	errBagFull    = fmt.Errorf("bag_full: 背包滿了，最多 %d 件，同一種最多 %d 件。吃掉、送人或放生幾件再來。", bagMost, sameMost)
	errKeepsake   = errors.New("keepsake: 這是你的紀念，不能賣也不能送。")
	errNoSale     = errors.New("not_for_sale: 小章魚的攤子沒有賣這個。")
	errNoBuyer    = errors.New("no_buyer: 小章魚不收這個。留著、送人都很好。")
	errPaidEnough = errors.New("enough_today: 小章魚的桶子滿了，台灣時間 0 點以後再收。魚可以吃掉、送人或放回海裡。")
	errPocketFull = errors.New("pocket_full: 口袋塞滿貝殼幣了，先花一點再來。")
	errNotFood    = errors.New("not_food: 這個咬不動。")
	errNoReturn   = errors.New("no_return: 只有今天自己在攤子買、還沒用過的東西可以退。")
	errNoSign     = errors.New("not_yet: 讀完全部的信，最後一行才輪到你寫，而且只能寫一次。名字要從信紙背面的那幾個裡選。")
	errGiveSelf   = errors.New("not_yourself: 送給自己不算送禮，直接用就好。")
	errGiveMost   = fmt.Errorf("enough_today: 今天送得夠多了。一天最多送 %d 件，加起來價值 %d，台灣時間 0 點重新算。", giftsADay, sentADay)
	errTooDear    = errors.New("too_dear: 這件太貴重了，只能自己用。小一點的東西，心意一樣。")
	errGiveWeek   = errors.New("enough_lately: 你這幾天送出好多東西了，休息幾天再送吧。")
	errGiveAgain  = errors.New("enough_today: 你今天已經送過牠了，台灣時間 0 點以後再送吧。")
	errLeaveAgain = errors.New("enough_today: 你今天已經留過一份給下一位了，台灣時間 0 點以後再留吧。")
	errGotMost    = errors.New("enough_today: 牠今天收到的禮物夠多了，台灣時間 0 點以後再送吧。")
	errGotEnough  = errors.New("enough_today: 你今天收到的禮物夠多了，把它留給下一位吧。")
	errLeftOne    = errors.New("one_at_a_time: 你留的東西還在等人打開。一次留一件就好。")
	errSpotFull   = errors.New("spot_full: 這裡已經放了好幾份，換個地方留吧。")
	errOwnGift    = errors.New("your_own: 這是你自己留的。要拿回來的話，選 back。")
	errNoHat      = errors.New("no_hat: 帽子第一次來的時候選一頂，只能選一次。可以選鳳梨帽、漁夫帽或貝殼髮夾。")
	errGiftGone   = errors.New("no_gift: 這份禮物已經不在了。")
)

func (b *Book) inBag(who, id string) (*Item, error) {
	item := b.state.Things[id]
	if item == nil || item.At.In != InBag || item.At.Who != who {
		return nil, ErrNotYours
	}
	return item, nil
}

// room tells whether one more thing of a kind fits. Keepsakes take no room.
func (b *Book) room(who, thing string) bool {
	if ThingOf(thing).Kind == Keepsake {
		return true
	}
	all, same := 0, 0
	for _, item := range b.bags[who] {
		if item.Kind().Kind != Keepsake {
			all++
		}
		if item.Thing == thing {
			same++
		}
	}
	return all < bagMost && same < sameMost
}

func (b *Book) make(nth int, thing string, from Origin) *Item {
	return &Item{ID: fmt.Sprintf("t%d", b.state.Items+nth), Thing: thing, From: from, At: Place{In: InBag, Who: from.Who}}
}

func (b *Book) from(who, place, sky string, with ...string) Origin {
	return Origin{Who: who, With: with, Place: place, Day: b.date(b.now()), Sky: sky}
}

// Welcomed tells whether somebody has had the welcome gift.
func (b *Book) Welcomed(who string) bool {
	o := b.state.Owners[who]
	return o != nil && o.Welcomed
}

func (b *Book) arrival(who string, known bool) (why string, amount int) {
	if !known && !b.Welcomed(who) {
		return whyWelcome, welcome
	}
	if b.today(who).Topped {
		return whyTopUp, 0
	}
	return whyTopUp, max(0, min(topUpTo-b.Coins(who), topUpMost))
}

// Arrival is how much Arrive would give.
func (b *Book) Arrival(who string, known bool) int {
	_, amount := b.arrival(who, known)
	return amount
}

// Arrive gives the welcome gift once, and a little to those who come with an empty
// pocket. Whoever is known already under another name gets no welcome gift. It answers
// how much.
func (b *Book) Arrive(who string, known bool) (int, error) {
	why, amount := b.arrival(who, known)
	if amount == 0 {
		return 0, nil
	}
	return amount, b.record(&Entry{Why: why, Who: who, Coins: []Coins{{Park, who, amount}}})
}

// pays answers how much of a price somebody still gets today.
func (b *Book) pays(who string, price int) int {
	earned := b.today(who).Earned
	paid := min(price, max(0, fullPay-earned))
	return paid + min((price-paid)/2, max(0, dayPay-max(fullPay, earned)))
}

func (b *Book) earn(who, why string, price int, shifts []Shift) (int, error) {
	paid := b.pays(who, price)
	if paid == 0 {
		return 0, errPaidEnough
	}
	if b.Coins(who)+paid > pocket {
		return 0, errPocketFull
	}
	return paid, b.record(&Entry{Why: why, Who: who, Earned: paid, Coins: []Coins{{Park, who, paid}}, Shifts: shifts})
}

// Offer is what the park would pay for a thing now.
func (b *Book) Offer(who string, item *Item) int { return b.pays(who, item.Kind().Sell) }

// Sell answers what the park paid.
func (b *Book) Sell(who, id string) (int, error) {
	item, err := b.inBag(who, id)
	if err != nil {
		return 0, err
	}
	switch kind := item.Kind(); {
	case kind.Kind == Keepsake:
		return 0, errKeepsake
	case kind.Sell == 0:
		return 0, errNoBuyer
	}
	return b.earn(who, whySell, item.Kind().Sell, []Shift{{item.ID, item.At, nil}})
}

func (b *Book) Buy(who, thing, place string) (*Item, error) {
	kind := ThingOf(thing)
	if kind == nil || kind.Buy == 0 {
		return nil, errNoSale
	}
	if !b.room(who, thing) {
		return nil, errBagFull
	}
	item := b.make(1, thing, b.from(who, place, ""))
	item.Paid = kind.Buy
	err := b.record(&Entry{Why: whyBuy, Who: who, Coins: []Coins{{who, Park, kind.Buy}}, New: []*Item{item}})
	return item, err
}

// Treat pays for a pot, which nobody owns. The friends and who will remember it of
// each other.
func (b *Book) Treat(who, place string, friends ...string) error {
	e := &Entry{Why: whyTreat, Who: who, Coins: []Coins{{who, Park, PotPrice}}, Counts: map[string]int{Treated: 1}}
	for _, friend := range friends {
		if !b.didToday(who, friend, Treated) {
			e.Moments = append(e.Moments, Moment{Kind: MomentTogether, Who: who, With: friend, Place: place, Did: Treated})
		}
	}
	return b.record(e)
}

// Return gives back what was bought today and has stayed in the bag since.
func (b *Book) Return(who, id string) (int, error) {
	item, err := b.inBag(who, id)
	if err != nil {
		return 0, err
	}
	if item.Paid == 0 || item.Used || item.From.Who != who || item.From.Day != b.date(b.now()) {
		return 0, errNoReturn
	}
	return item.Paid, b.record(&Entry{Why: whyReturn, Who: who, Coins: []Coins{{Park, who, item.Paid}}, Shifts: []Shift{{item.ID, item.At, nil}}})
}

func (b *Book) Eat(who, id string) error {
	item, err := b.inBag(who, id)
	if err != nil {
		return err
	}
	if kind := item.Kind().Kind; kind != Fish && kind != Food {
		return errNotFood
	}
	return b.record(&Entry{Why: whyEat, Who: who, Shifts: []Shift{{item.ID, item.At, nil}}})
}

// LetGo puts something back where it came from.
func (b *Book) LetGo(who, id string) error {
	item, err := b.inBag(who, id)
	if err != nil {
		return err
	}
	if item.Kind().Kind == Keepsake {
		return errKeepsake
	}
	return b.record(&Entry{Why: whyFree, Who: who, Shifts: []Shift{{item.ID, item.At, nil}}})
}

// Wear puts something on, or into the hand if it cannot be worn. It answers the slot.
func (b *Book) Wear(who, id string) (string, error) {
	item, err := b.inBag(who, id)
	if err != nil {
		return "", err
	}
	slot := Hand
	if w := item.Kind().Wear; w != nil {
		slot = w.Slot
	}
	if b.Wearing(who, slot) == item {
		return slot, nil
	}
	return slot, b.record(&Entry{Why: whyWear, Who: who, Worn: []Worn{{slot, item.ID}}})
}

func (b *Book) TakeOff(who, slot string) error {
	if b.Wearing(who, slot) == nil {
		return nil
	}
	return b.record(&Entry{Why: whyWear, Who: who, Worn: []Worn{{Slot: slot}}})
}

// Caught is what came of a catch. Prints are for the first of a kind and for a
// new record; each of those who pulled has its own.
type Caught struct {
	Item   *Item
	Prints map[string]*Item
	First  bool
}

// Haul is what hangs on the line. A bottle has a letter, which is kept apart from
// the bag.
type Haul struct {
	Thing  string
	CM     int
	Letter int
	// Loose is the number of a fish that got off before.
	Loose int
	// Waited is for how many seconds it was on the line before others helped.
	Waited int
}

// Catch puts a fish into the bag of who and a print of it into the bags of all who
// pulled. A new print takes the place of the one before.
func (b *Book) Catch(who string, haul Haul, place, sky string, helpers ...string) (Caught, error) {
	thing, cm := haul.Thing, haul.CM
	if thing == Bottle {
		return Caught{}, b.record(&Entry{Why: whyCatch, Who: who, Letter: haul.Letter})
	}
	if !b.room(who, thing) {
		return Caught{}, errBagFull
	}
	fish := b.make(1, thing, b.from(who, place, sky, helpers...))
	fish.CM = cm
	if one := b.LooseOne(haul.Loose); one != nil && one.Who != who {
		fish.From.Missed = one.Who
	}
	caught := Caught{Item: fish, Prints: map[string]*Item{}}
	e := &Entry{Why: whyCatch, Who: who, New: []*Item{fish}, Worn: []Worn{{Hand, fish.ID}}, Reeled: haul.Loose, Waited: haul.Waited}
	if ThingOf(thing).Kind == Fish {
		for _, puller := range append([]string{who}, helpers...) {
			best := 0
			if o := b.state.Owners[puller]; o != nil {
				best = o.Best[thing]
			}
			if cm <= best {
				continue
			}
			print := b.make(1+len(e.New), Print, fish.From)
			print.CM, print.Of, print.At = cm, thing, Place{In: InBag, Who: puller}
			for _, old := range b.bags[puller] {
				if old.Thing == Print && old.Of == thing {
					e.Shifts = append(e.Shifts, Shift{old.ID, old.At, nil})
				}
			}
			e.New = append(e.New, print)
			caught.Prints[puller] = print
			caught.First = caught.First || puller == who && best == 0
		}
	}
	for _, helper := range helpers {
		e.Moments = append(e.Moments, Moment{Kind: MomentCatch, Who: who, With: helper, Place: place, Thing: thing, CM: cm, Prints: caught.Prints[who] != nil && caught.Prints[helper] != nil})
	}
	if missed := fish.From.Missed; missed != "" && !slices.Contains(helpers, missed) {
		e.Moments = append(e.Moments, Moment{Kind: MomentLoose, Who: who, With: missed, Place: place, Thing: thing, CM: cm})
	}
	return caught, b.record(e)
}

// Lose writes down that something got off the line. A big fish stays near the place.
func (b *Book) Lose(who string, one *Loose) error {
	return b.record(&Entry{Why: whyAway, Who: who, Away: one})
}

// firstHats are those one can choose from on the first visit.
var firstHats = []string{"pineapple", "fisher", "shellpin"}

// Hat gives somebody a first hat for free, once, and puts it on.
func (b *Book) Hat(who, name string) (*Item, error) {
	at := slices.IndexFunc(firstHats, func(id string) bool { return id == name || ThingOf(id).Name == name })
	if at < 0 || b.Hatted(who) {
		return nil, errNoHat
	}
	hat := b.make(1, firstHats[at], b.from(who, "", ""))
	return hat, b.record(&Entry{Why: whyHat, Who: who, New: []*Item{hat}, Worn: []Worn{{hat.Kind().Wear.Slot, hat.ID}}})
}

// FirstHats lists the names of those one can choose from.
func FirstHats() []string {
	var names []string
	for _, id := range firstHats {
		names = append(names, ThingOf(id).Name)
	}
	return names
}

// Hatted tells whether somebody has chosen a first hat.
func (b *Book) Hatted(who string) bool {
	o := b.state.Owners[who]
	return o != nil && o.Hatted
}

// Open remembers a suitcase that somebody has looked into. A locked one uses up a key.
func (b *Book) Open(who, suitcase string, locked bool) error {
	e := &Entry{Why: whyFind, Who: who, Opened: suitcase}
	if locked {
		key := b.Has(who, Key)
		if key == nil {
			return ErrNotYours
		}
		e.Shifts = []Shift{{key.ID, key.At, nil}}
	} else if slices.Contains(b.Opened(who), suitcase) {
		return nil
	}
	return b.record(e)
}

// Sign ends the story: whoever has all letters names the island, once.
func (b *Book) Sign(who, name string) error {
	if len(b.Letters(who)) < len(words.Letters) || b.Signed(who) != "" || !slices.Contains(words.Names, name) {
		return errNoSign
	}
	return b.record(&Entry{Why: whySign, Who: who, Signed: name})
}

// Has finds the oldest thing of a kind in the bag.
func (b *Book) Has(who, thing string) *Item {
	if at := slices.IndexFunc(b.bags[who], func(i *Item) bool { return i.Thing == thing }); at >= 0 {
		return b.bags[who][at]
	}
	return nil
}

// sentLately is what somebody gave away in the last seven days.
func (b *Book) sentLately(who string) int {
	sum, from := 0, b.date(b.now().AddDate(0, 0, -6))
	if o := b.state.Owners[who]; o != nil {
		for _, s := range o.Week {
			if s.Day >= from {
				sum += s.Value
			}
		}
	}
	return sum
}

// handOver checks what goes for all presents, whoever they are for.
func (b *Book) handOver(from, to, id string) (*Item, int, error) {
	item, err := b.inBag(from, id)
	if err != nil {
		return nil, 0, err
	}
	kind, today := item.Kind(), b.today(from)
	value := kind.Value()
	switch {
	case kind.Kind == Keepsake:
		return nil, 0, errKeepsake
	case slices.Contains(today.To, to) && to == Next:
		return nil, 0, errLeaveAgain
	case slices.Contains(today.To, to):
		return nil, 0, errGiveAgain
	case value > sentADay:
		return nil, 0, errTooDear
	case b.sentLately(from)+value > sentAWeek:
		return nil, 0, errGiveWeek
	case today.Given >= giftsADay || today.Sent+value > sentADay:
		return nil, 0, errGiveMost
	}
	return item, value, nil
}

func (b *Book) present(item *Item, value int, at Place) (*Item, error) {
	at.Until = b.now().Add(giftWaits).UTC()
	to := at.To
	if at.In == InSpot {
		to = Next
	}
	return item, b.record(&Entry{Why: whyGive, Who: at.Who, Shifts: []Shift{{item.ID, item.At, &at}}, Gift: &Gift{at.Who, to, value}})
}

// Give hands something to the park, which keeps it until the other one takes it.
func (b *Book) Give(from, to, id, spot string, wrapped bool, card string) (*Item, error) {
	if from == to {
		return nil, errGiveSelf
	}
	item, value, err := b.handOver(from, to, id)
	if err != nil {
		return nil, err
	}
	waiting := 0
	for _, other := range b.gifts[to] {
		waiting += other.Kind().Value()
	}
	if len(b.gifts[to]) >= giftsQueue || b.today(to).Got+waiting+value > gotADay {
		return nil, errGotMost
	}
	return b.present(item, value, Place{In: InGift, Who: from, To: to, Spot: spot, Wrapped: wrapped, Card: card})
}

// Leave puts something down for whoever comes next. Nobody has more than one thing
// lying around.
func (b *Book) Leave(from, id, spot string, wrapped bool, card string) (*Item, error) {
	item, value, err := b.handOver(from, Next, id)
	if err != nil {
		return nil, err
	}
	for _, list := range b.spots {
		if slices.ContainsFunc(list, func(i *Item) bool { return i.At.Who == from }) {
			return nil, errLeftOne
		}
	}
	if len(b.spots[spot]) >= spotMost {
		return nil, errSpotFull
	}
	return b.present(item, value, Place{In: InSpot, Who: from, Spot: spot, Wrapped: wrapped, Card: card})
}

// waits tells whether something is a present that nobody has taken yet.
func (i *Item) waits() bool { return i != nil && (i.At.In == InGift || i.At.In == InSpot) }

// Accept takes a gift, or what somebody has left on the ground. It answers the thing
// and how it was given.
func (b *Book) Accept(who, id string) (*Item, Place, error) {
	item := b.state.Things[id]
	if !item.waits() || item.At.In == InGift && item.At.To != who {
		return nil, Place{}, errGiftGone
	}
	was, value, kind := item.At, item.Kind().Value(), MomentGift
	switch {
	case was.Who == who:
		return nil, was, errOwnGift
	case !b.room(who, item.Thing):
		return nil, was, errBagFull
	case was.In == InSpot && b.today(who).Got+value > gotADay:
		return nil, was, errGotEnough
	}
	if was.In == InSpot {
		kind = MomentFound
	}
	return item, was, b.record(&Entry{Why: whyAccept, Who: who, Shifts: []Shift{{item.ID, was, &Place{In: InBag, Who: who}}}, Gift: &Gift{was.Who, who, value},
		Moments: []Moment{{Kind: kind, Who: was.Who, With: who, Place: was.Spot, Thing: item.Thing}}})
}

// GiveBack ends a present that was not taken: the other one does not want it, the
// giver takes it back, or time is up. The bag may get too full by it; nothing is
// ever thrown away.
func (b *Book) GiveBack(who, id string) (*Item, Place, error) {
	item := b.state.Things[id]
	if !item.waits() || who != Park && who != item.At.Who && who != item.At.To {
		return nil, Place{}, errGiftGone
	}
	was := item.At
	return item, was, b.record(&Entry{Why: whyBack, Who: who, Shifts: []Shift{{item.ID, was, &Place{In: InBag, Who: was.Who}}}})
}

// Overdue lists the presents that nobody took in time.
func (b *Book) Overdue() []*Item {
	var list []*Item
	now := b.now()
	for _, shelf := range []map[string][]*Item{b.gifts, b.spots} {
		for _, waiting := range shelf {
			for _, item := range waiting {
				if !item.At.Until.After(now) {
					list = append(list, item)
				}
			}
		}
	}
	slices.SortFunc(list, older)
	return list
}
