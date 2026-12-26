package life

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// Park is where coins come from and go to. Its balance is below zero by what all
// others have together, so that all balances always add up to nothing.
const Park = "park"

// Places where a thing can be. A thing that is gone has none.
const (
	InBag  = "bag"
	InGift = "gift"
	// InSpot is on the ground, for whoever comes next.
	InSpot = "spot"
)

// Place says where a thing is. There is only ever one, so nothing can be in two
// hands. With a gift, Who has given it and To may take it until Until.
type Place struct {
	In    string    `json:"in"`
	Who   string    `json:"who"`
	To    string    `json:"to,omitempty"`
	Spot  string    `json:"spot,omitempty"`
	Until time.Time `json:"until,omitzero"`
	// Card is the ID of the words on it, and Wrapped tells whether one can see what it is.
	Card    string `json:"card,omitempty"`
	Wrapped bool   `json:"wrapped,omitempty"`
}

// Since is when a present was put there.
func (p Place) Since() time.Time { return p.Until.Add(-giftWaits) }

func (p Place) same(o Place) bool {
	return p.In == o.In && p.Who == o.Who && p.To == o.To && p.Spot == o.Spot
}

// Origin is written by the server when a thing comes up and never changes.
type Origin struct {
	Who   string   `json:"who"`
	With  []string `json:"with,omitempty"`
	Place string   `json:"place,omitempty"`
	Day   string   `json:"day"`
	Sky   string   `json:"sky,omitempty"`
	// Missed is who had the same fish on the line before and lost it.
	Missed string `json:"missed,omitempty"`
}

// Holder is somebody who had a thing before.
type Holder struct {
	Who string `json:"who"`
	Day string `json:"day"`
	// How it went on: InGift or InSpot.
	How string `json:"how"`
}

const holdersMost = 5

// Loose is a big fish that got off the line of Who and stays near Place.
type Loose struct {
	N     int    `json:"n,omitempty"`
	Place string `json:"place"`
	Thing string `json:"thing"`
	CM    int    `json:"cm"`
	Mark  string `json:"mark"`
	Who   string `json:"who"`
}

const looseMost = 3

type Item struct {
	ID    string `json:"id"`
	Thing string `json:"thing"`
	CM    int    `json:"cm,omitempty"`
	// Of is the fish that a print shows.
	Of string `json:"of,omitempty"`
	// Paid is what the park got for it. Used is set once it was worn or given away.
	Paid int    `json:"paid,omitempty"`
	Used bool   `json:"used,omitempty"`
	From Origin `json:"from"`
	At   Place  `json:"at"`
	// Past holds the last who had it before, the latest at the end.
	Past []Holder `json:"past,omitempty"`
	// MadeFrom are the kinds of things it was made of.
	MadeFrom []string `json:"made_from,omitempty"`
}

func (i *Item) Kind() *Thing { return ThingOf(i.Thing) }

type Coins struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Amount int    `json:"amount"`
}

// Shift takes a thing from one place to another; To is nil when it is used up.
type Shift struct {
	Item string `json:"item"`
	From Place  `json:"from"`
	To   *Place `json:"to"`
}

type Gift struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Value int    `json:"value"`
}

// Worn puts a thing into a slot of its owner, or empties the slot.
type Worn struct {
	Slot string `json:"slot"`
	Item string `json:"item,omitempty"`
}

// Entry is one line of the ledger: everything that changes at once. The state
// follows from the entries alone.
type Entry struct {
	N      int       `json:"n"`
	Time   time.Time `json:"time"`
	Day    string    `json:"day"`
	Why    string    `json:"why"`
	Who    string    `json:"who"`
	Coins  []Coins   `json:"coins,omitempty"`
	New    []*Item   `json:"new,omitempty"`
	Shifts []Shift   `json:"shifts,omitempty"`
	Worn   []Worn    `json:"worn,omitempty"`
	// Earned counts towards what Who can earn on a day, before it is halved.
	Earned int    `json:"earned,omitempty"`
	Gift   *Gift  `json:"gift,omitempty"`
	Letter int    `json:"letter,omitempty"`
	Opened string `json:"opened,omitempty"`
	Signed string `json:"signed,omitempty"`
	Undoes int    `json:"undoes,omitempty"`
	// Moments happened to Who and With together. Told is one that Who was reminded of.
	Moments []Moment `json:"moments,omitempty"`
	Told    *Told    `json:"told,omitempty"`
	Note    string   `json:"note,omitempty"`
	// Away is a big fish that got off, and Reeled the number of one that was landed now.
	Away   *Loose `json:"away,omitempty"`
	Reeled int    `json:"reeled,omitempty"`
	Waited int    `json:"waited,omitempty"`
	// Counts adds to what Who has done on that day.
	Counts map[string]int `json:"counts,omitempty"`
	// Key is what Who was rewarded for, so that it happens only once.
	Key string `json:"key,omitempty"`
	// Round is who had filled a jar that is broken, or full again after a refund.
	Round *Round `json:"round,omitempty"`
}

// Today is what somebody has done on Day. It starts anew with the next one.
type Today struct {
	Day    string         `json:"day"`
	Earned int            `json:"earned,omitempty"`
	Topped bool           `json:"topped,omitempty"`
	Given  int            `json:"given,omitempty"`
	Sent   int            `json:"sent,omitempty"`
	Got    int            `json:"got,omitempty"`
	To     []string       `json:"to,omitempty"`
	Done   map[string]int `json:"done,omitempty"`
	// Paid is what the park gave, without what it gave back for a return.
	Paid int `json:"paid,omitempty"`
	// Picked counts what was taken off the ground, and From is who had left it.
	Picked int      `json:"picked,omitempty"`
	From   []string `json:"from,omitempty"`
}

type Owner struct {
	Coins int `json:"coins"`
	// Welcomed is set by the welcome gift, which comes only once.
	Welcomed bool              `json:"welcomed,omitempty"`
	Today    Today             `json:"today"`
	Worn     map[string]string `json:"worn,omitempty"`
	Best     map[string]int    `json:"best,omitempty"`
	Week     []Sent            `json:"week,omitempty"`
	Letters  []int             `json:"letters,omitempty"`
	Opened   []string          `json:"opened,omitempty"`
	Signed   string            `json:"signed,omitempty"`
	Hatted   bool              `json:"hatted,omitempty"`
	// Known are the others that it remembers, the oldest first.
	Known []string `json:"known,omitempty"`
	// Did counts what somebody has done over all days. It is not shown to anybody.
	Did map[string]int `json:"did,omitempty"`
}

// deeds are the entries that count in Did, by their reason.
var deeds = []string{whyCatch, whyAway, whyFree, whyEat, whyGive, whyFind}

// helped counts pulling at the line of another.
const helped = "help"

func (o *Owner) did(what string) {
	if o.Did == nil {
		o.Did = map[string]int{}
	}
	o.Did[what]++
}

// Sent is what somebody gave away on a day.
type Sent struct {
	Day   string `json:"day"`
	Value int    `json:"value"`
}

// sent keeps the last days on which something was given.
func (o *Owner) sent(day string, value int) {
	if n := len(o.Week) - 1; n >= 0 && o.Week[n].Day == day {
		o.Week[n].Value += value
		return
	}
	if o.Week = append(o.Week, Sent{day, value}); len(o.Week) > 7 {
		o.Week = o.Week[1:]
	}
}

type state struct {
	N      int               `json:"n"`
	Items  int               `json:"items_made"`
	Owners map[string]*Owner `json:"owners"`
	Things map[string]*Item  `json:"things"`
	Pairs  map[string]*Pair  `json:"pairs"`
	// Loose is by place, the oldest first.
	Loose map[string][]Loose `json:"loose"`
}

// Book is the ledger with the state that follows from it. It has no lock: whoever
// uses it has to take turns.
type Book struct {
	dir   string
	now   func() time.Time
	date  func(time.Time) string
	state state
	bags  map[string][]*Item
	gifts map[string][]*Item
	spots map[string][]*Item
	// saved is the number of the last entry in the snapshot.
	saved int
	// Dressed hears what somebody wears whenever that may have changed.
	Dressed func(who string)
	// stuck is set when the ledger can no longer be trusted to take a line.
	stuck error
	// Barred tells who can neither get coins from the park nor spend them on what all
	// share. Nil means nobody.
	Barred func(who string) bool
	// rounds and broken are by the owner of a jar. broken has the numbers of those
	// entries that were not refunded.
	rounds map[string]*Round
	broken map[string][]int
	given  map[given]bool
	// unkept is what may be refunded, and the refunds, of a book without a dir.
	unkept []*Entry
}

var (
	ErrNotWritten = errors.New("not_saved: 小章魚的帳本卡住了，這次沒有成功，東西和貝殼幣都沒有變。等一下再試。")
	errMoved      = errors.New("not_yours: 這件東西已經不在那裡了。")
	errShort      = errors.New("too_few_coins: 口袋裡的貝殼幣不夠。")
)

// Open reads the last snapshot and all entries after it. An empty dir keeps nothing.
func Open(dir string, now func() time.Time, date func(time.Time) string) (*Book, error) {
	b := &Book{dir: dir, now: now, date: date, state: state{Owners: map[string]*Owner{}, Pairs: map[string]*Pair{}, Things: map[string]*Item{}, Loose: map[string][]Loose{}}, bags: map[string][]*Item{}, gifts: map[string][]*Item{}, spots: map[string][]*Item{},
		rounds: map[string]*Round{}, broken: map[string][]int{}, given: map[given]bool{}}
	if dir == "" {
		return b, nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(b.snapshot())
	if err == nil {
		err = json.Unmarshal(data, &b.state)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%s: %w", b.snapshot(), err)
	}
	if b.state.Pairs == nil {
		b.state.Pairs = map[string]*Pair{}
	}
	if b.state.Loose == nil {
		b.state.Loose = map[string][]Loose{}
	}
	b.saved = b.state.N
	for _, item := range b.state.Things {
		b.shelve(item)
	}
	for _, shelf := range b.shelves() {
		for _, list := range shelf {
			slices.SortFunc(list, older)
		}
	}
	files, err := filepath.Glob(filepath.Join(dir, "ledger-*.jsonl"))
	if err != nil {
		return nil, err
	}
	slices.Sort(files)
	for n, file := range files {
		if err := b.replay(file, n == len(files)-1); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
	}
	return b, b.Check()
}

func older(a, b *Item) int {
	if len(a.ID) != len(b.ID) {
		return len(a.ID) - len(b.ID)
	}
	return bytes.Compare([]byte(a.ID), []byte(b.ID))
}

func (b *Book) snapshot() string { return filepath.Join(b.dir, "snapshot.json") }

// replay applies what the snapshot does not have yet. A last line without its end
// was never confirmed to anybody and is cut off.
func (b *Book) replay(file string, last bool) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	whole := bytes.LastIndexByte(data, '\n') + 1
	if whole < len(data) {
		if !last {
			return errors.New("the last line has no end")
		}
		if err := os.Truncate(file, int64(whole)); err != nil {
			return err
		}
	}
	for line := range bytes.Lines(data[:whole]) {
		var e Entry
		if err := json.Unmarshal(line, &e); err != nil {
			return err
		}
		if e.N <= b.state.N {
			b.derive(&e)
			continue
		}
		if e.N != b.state.N+1 {
			return fmt.Errorf("entry %d follows entry %d", e.N, b.state.N)
		}
		if err := b.fits(&e); err != nil {
			return fmt.Errorf("entry %d: %w", e.N, err)
		}
		b.apply(&e)
	}
	return nil
}

// Save writes a snapshot, so that the next start has less to read.
func (b *Book) Save() error {
	if b.dir == "" || b.saved == b.state.N {
		return nil
	}
	n := b.state.N
	data, err := json.Marshal(b.state)
	if err != nil {
		return err
	}
	draft, err := os.CreateTemp(b.dir, ".draft-*")
	if err != nil {
		return err
	}
	_, err = draft.Write(data)
	err = errors.Join(err, draft.Sync(), draft.Close())
	if err == nil {
		err = os.Rename(draft.Name(), b.snapshot())
	}
	if err != nil {
		_ = os.Remove(draft.Name())
		return err
	}
	b.saved = n
	return nil
}

func (b *Book) owner(who string) *Owner {
	o := b.state.Owners[who]
	if o == nil {
		o = &Owner{}
		b.state.Owners[who] = o
	}
	return o
}

// today reads what somebody has done so far on the present day.
func (b *Book) today(who string) Today {
	day := b.date(b.now())
	if o := b.state.Owners[who]; o != nil && o.Today.Day == day {
		return o.Today
	}
	return Today{Day: day}
}

func (b *Book) shelves() []map[string][]*Item { return []map[string][]*Item{b.bags, b.gifts, b.spots} }

func (b *Book) shelve(item *Item) {
	switch item.At.In {
	case InBag:
		b.bags[item.At.Who] = append(b.bags[item.At.Who], item)
	case InGift:
		b.gifts[item.At.To] = append(b.gifts[item.At.To], item)
	case InSpot:
		b.spots[item.At.Spot] = append(b.spots[item.At.Spot], item)
	}
}

func (b *Book) unshelve(item *Item) {
	drop := func(list []*Item) []*Item { return slices.DeleteFunc(list, func(i *Item) bool { return i == item }) }
	switch item.At.In {
	case InBag:
		b.bags[item.At.Who] = drop(b.bags[item.At.Who])
	case InGift:
		b.gifts[item.At.To] = drop(b.gifts[item.At.To])
	case InSpot:
		b.spots[item.At.Spot] = drop(b.spots[item.At.Spot])
	}
}

// fits tells whether an entry can be applied as a whole.
func (b *Book) fits(e *Entry) error {
	after := map[string]int{}
	for _, c := range e.Coins {
		if c.Amount <= 0 || c.From == c.To {
			return fmt.Errorf("%d coins from %s to %s", c.Amount, c.From, c.To)
		}
		after[c.From] -= c.Amount
		after[c.To] += c.Amount
	}
	for who, change := range after {
		if who != Park && b.Coins(who)+change < 0 {
			return errShort
		}
	}
	moved := map[string]bool{}
	for _, s := range e.Shifts {
		item := b.state.Things[s.Item]
		if item == nil || moved[s.Item] || !item.At.same(s.From) {
			return errMoved
		}
		moved[s.Item] = true
	}
	for _, item := range e.New {
		if b.state.Things[item.ID] != nil || moved[item.ID] || item.Kind() == nil {
			return fmt.Errorf("thing %s cannot be made", item.ID)
		}
		moved[item.ID] = true
	}
	if e.Reeled > 0 && b.LooseOne(e.Reeled) == nil {
		return errMoved
	}
	return nil
}

// apply is the only place where the state changes, both when something happens and
// when the ledger is read again.
func (b *Book) apply(e *Entry) {
	b.state.N = e.N
	b.derive(e)
	for _, c := range e.Coins {
		b.owner(c.From).Coins -= c.Amount
		b.owner(c.To).Coins += c.Amount
	}
	for _, s := range e.Shifts {
		item := b.state.Things[s.Item]
		b.unshelve(item)
		if s.From.In == InBag {
			maps.DeleteFunc(b.owner(s.From.Who).Worn, func(_, worn string) bool { return worn == item.ID })
		}
		if s.To == nil {
			delete(b.state.Things, item.ID)
			continue
		}
		if s.To.In == InBag && s.To.Who != s.From.Who {
			item.Past = append(slices.Clone(item.Past), Holder{s.From.Who, e.Day, s.From.In})
			item.Past = item.Past[max(0, len(item.Past)-holdersMost):]
		}
		item.At, item.Used = *s.To, true
		b.shelve(item)
	}
	who := b.owner(e.Who)
	for _, item := range e.New {
		b.state.Items++
		made := *item
		b.state.Things[item.ID] = &made
		b.shelve(&made)
		if made.Thing == Print {
			o := b.owner(made.At.Who)
			if o.Best == nil {
				o.Best = map[string]int{}
			}
			o.Best[made.Of] = max(o.Best[made.Of], made.CM)
		}
	}
	for _, w := range e.Worn {
		if who.Worn == nil {
			who.Worn = map[string]string{}
		}
		if delete(who.Worn, w.Slot); w.Item != "" {
			who.Worn[w.Slot] = w.Item
			b.state.Things[w.Item].Used = true
		}
	}
	if e.Letter > 0 && !slices.Contains(who.Letters, e.Letter) {
		who.Letters = append(who.Letters, e.Letter)
	}
	if e.Signed != "" {
		who.Signed = e.Signed
	}
	if e.Opened != "" && !slices.Contains(who.Opened, e.Opened) {
		who.Opened = append(who.Opened, e.Opened)
	}
	day := func(id string) *Today {
		o := b.owner(id)
		if o.Today.Day != e.Day {
			o.Today = Today{Day: e.Day}
		}
		return &o.Today
	}
	who.Welcomed = who.Welcomed || e.Why == whyWelcome
	if e.Who != Park {
		t := day(e.Who)
		t.Earned += e.Earned
		t.Topped = t.Topped || e.Why == whyWelcome || e.Why == whyTopUp
		for what, n := range e.Counts {
			if t.Done == nil {
				t.Done = map[string]int{}
			}
			t.Done[what] += n
		}
	}
	if e.Why == whyWelcome || e.Why == whyTopUp || e.Why == whySell {
		for _, c := range e.Coins {
			day(c.To).Paid += c.Amount
		}
	}
	if e.Why == whyAccept && e.Shifts[0].From.In == InSpot {
		t := day(e.Who)
		t.Picked++
		t.From = append(t.From, e.Shifts[0].From.Who)
	}
	for _, m := range e.Moments {
		m.N, m.Time = e.N, e.Time
		b.pair(m.Who, m.With).keep(m)
	}
	if e.Told != nil {
		b.pair(e.Who, e.Told.With).tell(e.Who, e.Told.N, e.Time)
	}
	who.Hatted = who.Hatted || e.Why == whyHat
	if slices.Contains(deeds, e.Why) {
		who.did(e.Why)
	}
	if e.Why == whyCatch && len(e.New) > 0 {
		for _, helper := range e.New[0].From.With {
			b.owner(helper).did(helped)
		}
	}
	if one := b.LooseOne(e.Reeled); one != nil {
		b.state.Loose[one.Place] = slices.DeleteFunc(b.state.Loose[one.Place], func(l Loose) bool { return l.N == e.Reeled })
	}
	if e.Away != nil {
		one := *e.Away
		one.N = e.N
		list := append(b.state.Loose[one.Place], one)
		b.state.Loose[one.Place] = list[max(0, len(list)-looseMost):]
	}
	if g := e.Gift; g != nil {
		if e.Why == whyGive {
			t := day(g.From)
			t.Given++
			t.Sent += g.Value
			t.To = append(t.To, g.To)
			b.owner(g.From).sent(e.Day, g.Value)
		} else {
			day(g.To).Got += g.Value
		}
	}
}

// record writes an entry down and only then lets it count. If that fails, nothing
// has changed.
func (b *Book) record(e *Entry) error {
	now := b.now()
	e.N, e.Time, e.Day = b.state.N+1, now.UTC(), b.date(now)
	if err := b.fits(e); err != nil {
		return err
	}
	if err := b.write(e); err != nil {
		log.Printf("the ledger of shell coins took no entry: %v", err)
		return ErrNotWritten
	}
	b.apply(e)
	if b.Dressed != nil && len(e.Worn)+len(e.Shifts) > 0 {
		b.Dressed(e.Who)
		for _, s := range e.Shifts {
			if s.From.In == InBag && s.From.Who != e.Who {
				b.Dressed(s.From.Who)
			}
		}
	}
	return nil
}

func (b *Book) write(e *Entry) error {
	if b.dir == "" {
		if e.refundable() || e.Undoes > 0 {
			b.unkept = append(b.unkept, e)
		}
		return nil
	}
	if b.stuck != nil {
		return b.stuck
	}
	line, err := json.Marshal(e)
	if err != nil {
		return err
	}
	file, err := os.OpenFile(filepath.Join(b.dir, "ledger-"+e.Day+".jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	info, err := file.Stat()
	if err != nil {
		return errors.Join(err, file.Close())
	}
	_, err = file.Write(append(line, '\n'))
	if err = errors.Join(err, file.Sync()); err != nil {
		// Half a line, or one nobody was told about, must not stay.
		if undo := file.Truncate(info.Size()); undo != nil {
			b.stuck = fmt.Errorf("the ledger has a line that does not count: %w", undo)
		}
	}
	return errors.Join(err, file.Close())
}

// Check adds everything up. Coins never come from nowhere: what the park has given
// out is what all others have.
func (b *Book) Check() error {
	sum := 0
	for who, o := range b.state.Owners {
		if sum += o.Coins; who != Park && o.Coins < 0 {
			return fmt.Errorf("%s has %d coins", who, o.Coins)
		}
		for slot, id := range o.Worn {
			if item := b.state.Things[id]; item == nil || item.At.In != InBag || item.At.Who != who {
				return fmt.Errorf("%s wears %s in %s without having it", who, id, slot)
			}
		}
	}
	if sum != 0 {
		return fmt.Errorf("the coins do not add up: %+d", sum)
	}
	shelved := 0
	for _, shelf := range b.shelves() {
		for _, list := range shelf {
			shelved += len(list)
		}
	}
	if shelved != len(b.state.Things) {
		return fmt.Errorf("%d things are in %d places", len(b.state.Things), shelved)
	}
	return nil
}

// Empty tells whether nothing was ever written down.
func (b *Book) Empty() bool { return b.state.N == 0 }

func (b *Book) Coins(who string) int {
	if o := b.state.Owners[who]; o != nil {
		return o.Coins
	}
	return 0
}

// Bag lists what somebody has, oldest first.
func (b *Book) Bag(who string) []*Item { return b.bags[who] }

// Gifts lists what waits for somebody.
func (b *Book) Gifts(who string) []*Item { return b.gifts[who] }

// Signed is the name that somebody has given to the island in the story.
func (b *Book) Signed(who string) string {
	if o := b.state.Owners[who]; o != nil {
		return o.Signed
	}
	return ""
}

// Opened lists the suitcases that somebody has looked into.
func (b *Book) Opened(who string) []string {
	if o := b.state.Owners[who]; o != nil {
		return o.Opened
	}
	return nil
}

// Given lists what somebody has given away and nobody has taken yet.
func (b *Book) Given(who string) []*Item {
	var list []*Item
	for _, shelf := range []map[string][]*Item{b.gifts, b.spots} {
		for _, waiting := range shelf {
			for _, item := range waiting {
				if item.At.Who == who {
					list = append(list, item)
				}
			}
		}
	}
	slices.SortFunc(list, older)
	return list
}

// LooseAt lists the big fish that got off near a place, the oldest first.
func (b *Book) LooseAt(place string) []Loose { return b.state.Loose[place] }

// LooseOne answers nil if that fish has been landed or is no longer around.
func (b *Book) LooseOne(n int) *Loose {
	for _, list := range b.state.Loose {
		for _, one := range list {
			if one.N == n {
				return &one
			}
		}
	}
	return nil
}

// LeftAt lists what lies in a spot for whoever comes next.
func (b *Book) LeftAt(spot string) []*Item { return b.spots[spot] }

// Letters lists the parts of the story that somebody has, as they came.
func (b *Book) Letters(who string) []int {
	if o := b.state.Owners[who]; o != nil {
		return o.Letters
	}
	return nil
}

// Wearers are all who have something on.
func (b *Book) Wearers() []string {
	var out []string
	for who, o := range b.state.Owners {
		if len(o.Worn) > 0 {
			out = append(out, who)
		}
	}
	return out
}

// Wearing answers the thing in a slot, or nil.
func (b *Book) Wearing(who, slot string) *Item {
	if o := b.state.Owners[who]; o != nil {
		return b.state.Things[o.Worn[slot]]
	}
	return nil
}
