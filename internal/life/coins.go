package life

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Bonus is what the park gives coins for, apart from what it buys.
type Bonus string

const (
	Wheel     Bonus = "wheel"
	Gathering Bonus = "gathering"
	Tidy      Bonus = "tidy"
)

// Fare is what the park takes coins for without giving a thing.
type Fare string

const Flight Fare = "flight"

// JarID names a jar that all put coins into together. Its coins belong to an owner of
// its own, whose ID no entrant can have.
type JarID string

const Fireworks JarID = "fireworks"

const jarred = "jar/"

func (id JarID) owner() string { return jarred + string(id) }

const (
	whyPrize    = "prize"
	whyRefund   = "refund"
	whyChip     = "chip"
	whyBreak    = "break"
	whyPourBack = "pour_back"
)

const (
	bonusMost = 30
	wheelMost = 15
	// bonusCoins is where Today.Done counts the coins of all bonuses.
	bonusCoins = "bonus"

	chipsADay   = 20
	chipsARound = 40
	jarWaits    = 7 * 24 * time.Hour
)

var (
	bonusADay = map[Bonus]int{Wheel: 1, Gathering: 3, Tidy: 5}
	fares     = []Fare{Flight}
	jarGoals  = map[JarID]int{Fireworks: 120}

	noteForm = regexp.MustCompile(`^[a-z0-9/, -]{0,100}$`)
)

var (
	errBarred     = errors.New("guest_no_coins: 自己報名進來的旅客還不能拿或花貝殼幣。")
	errAmount     = errors.New("bad_amount: 至少要 1 枚貝殼幣。")
	errBonusMost  = errors.New("enough_today: 今天的獎勵拿完了，台灣時間 0 點以後再來。")
	errGivenOnce  = errors.New("already_given: 這場聚會的獎勵已經給過了。")
	errNoKey      = errors.New("no_key: 聚會的獎勵要有那場聚會的編號。")
	errHasClover  = errors.New("already_have: 你已經有四葉草帽了，一位只有一頂。")
	errNoFare     = errors.New("no_fare: 沒有這種要付錢的事。")
	errNote       = errors.New("bad_note: 附註最多 100 個字元，只能用小寫英文、數字、-、/、逗號和空格。")
	errJarFull    = errors.New("jar_full: 存錢筒已經滿了，貝殼幣先留著。")
	errJarToday   = fmt.Errorf("enough_today: 你今天放得夠多了，一天最多 %d 枚，台灣時間 0 點以後再放。", chipsADay)
	errJarRound   = fmt.Errorf("enough_this_round: 這一輪你已經放了 %d 枚，剩下的留給別人。", chipsARound)
	errJarNotFull = errors.New("not_full: 存錢筒還沒滿。")
	errJarNotDue  = errors.New("not_due: 存錢筒裡沒有到期要退的貝殼幣。")
)

type Share struct {
	Who   string `json:"who"`
	Coins int    `json:"coins"`
}

// Round is who has put how much into a jar since it was last empty, in the order in
// which they came. Since is when the first coin went in.
type Round struct {
	Since  time.Time `json:"since"`
	Shares []Share   `json:"shares"`
}

func (r *Round) add(who string, coins int, at time.Time) {
	if len(r.Shares) == 0 || at.Before(r.Since) {
		r.Since = at
	}
	n := slices.IndexFunc(r.Shares, func(s Share) bool { return s.Who == who })
	if n < 0 {
		n, r.Shares = len(r.Shares), append(r.Shares, Share{Who: who})
	}
	if r.Shares[n].Coins += coins; r.Shares[n].Coins == 0 {
		r.Shares = slices.Delete(r.Shares, n, n+1)
	}
}

type given struct{ who, why, key string }

// derive keeps what follows from the entries but is not in the snapshot, so it sees
// every entry of the ledger once, in order.
func (b *Book) derive(e *Entry) {
	if e.Key != "" {
		b.given[given{e.Who, e.Why, e.Key}] = true
	}
	for _, c := range e.Coins {
		switch from, to := strings.HasPrefix(c.From, jarred), strings.HasPrefix(c.To, jarred); {
		case from && c.To == Park:
			delete(b.rounds, c.From)
			b.broken[c.From] = append(b.broken[c.From], e.N)
		case from:
			b.round(c.From).add(c.To, -c.Amount, e.Time)
		case to && c.From == Park:
			b.broken[c.To] = slices.DeleteFunc(b.broken[c.To], func(n int) bool { return n == e.Undoes })
			if e.Round != nil {
				for _, s := range e.Round.Shares {
					b.round(c.To).add(s.Who, s.Coins, e.Round.Since)
				}
			}
		case to:
			b.round(c.To).add(c.From, c.Amount, e.Time)
		}
	}
}

func (b *Book) round(owner string) *Round {
	r := b.rounds[owner]
	if r == nil {
		r = &Round{}
		b.rounds[owner] = r
	}
	return r
}

func (b *Book) bars(who string) bool { return b.Barred != nil && b.Barred(who) }

// CanSpin is asked before the wheel is drawn. The most it can pay has to fit into the
// pocket, or somebody whose pocket is full could draw until the hat comes.
func (b *Book) CanSpin(who string) error {
	switch {
	case b.bars(who):
		return errBarred
	case b.today(who).Done[string(Wheel)] >= bonusADay[Wheel]:
		return errBonusMost
	case b.Coins(who)+wheelMost > pocket:
		return errPocketFull
	}
	return nil
}

// Reward answers how much was paid, which is less than the amount, or nothing, once
// the bonuses of the day are used up. The key is the number of the gathering, for
// which nobody is paid twice; the others need none.
func (b *Book) Reward(who string, why Bonus, key string, amount int) (int, error) {
	done := b.today(who).Done
	paid := min(amount, max(0, bonusMost-done[bonusCoins]))
	switch {
	case b.bars(who):
		return 0, errBarred
	case amount <= 0:
		return 0, errAmount
	case why == Gathering && key == "":
		return 0, errNoKey
	case key != "" && b.given[given{who, string(why), key}]:
		return 0, errGivenOnce
	case done[string(why)] >= bonusADay[why]:
		return 0, errBonusMost
	case b.Coins(who)+paid > pocket:
		return 0, errPocketFull
	}
	if why == Wheel {
		if err := b.CanSpin(who); err != nil {
			return 0, err
		}
	}
	e := &Entry{Why: string(why), Who: who, Key: key, Counts: map[string]int{string(why): 1, bonusCoins: paid}}
	if paid > 0 {
		e.Coins = []Coins{{Park, who, paid}}
	}
	if err := b.record(e); err != nil {
		return 0, err
	}
	return paid, nil
}

// Prize gives the hat of the wheel, once for ever, in place of a Reward for it.
func (b *Book) Prize(who string) (*Item, error) {
	if err := b.CanSpin(who); err != nil {
		return nil, err
	}
	if b.Has(who, Clover) != nil {
		return nil, errHasClover
	}
	hat := b.make(1, Clover, b.from(who, "", ""))
	if err := b.record(&Entry{Why: whyPrize, Who: who, New: []*Item{hat}, Counts: map[string]int{string(Wheel): 1}}); err != nil {
		return nil, err
	}
	return hat, nil
}

// Pay answers the number of the entry, which Refund takes. The note holds IDs and
// places, never words of an entrant.
func (b *Book) Pay(who string, why Fare, amount int, note string) (int, error) {
	switch {
	case b.bars(who):
		return 0, errBarred
	case !slices.Contains(fares, why):
		return 0, errNoFare
	case amount <= 0:
		return 0, errAmount
	case !noteForm.MatchString(note):
		return 0, errNote
	}
	return b.numbered(&Entry{Why: string(why), Who: who, Coins: []Coins{{who, Park, amount}}, Note: note})
}

func (b *Book) numbered(e *Entry) (int, error) {
	if err := b.record(e); err != nil {
		return 0, err
	}
	return e.N, nil
}

func (e *Entry) refundable() bool { return e.Why == whyBreak || slices.Contains(fares, Fare(e.Why)) }

// Refund gives back what one Pay or Break took, once. No limit stands in its way.
func (b *Book) Refund(n int) error {
	found, err := b.find(n)
	if err != nil {
		return err
	}
	if !found.refundable() {
		return ErrCannot
	}
	return b.record(&Entry{Why: whyRefund, Who: Park, Undoes: n, Coins: found.coinsBack(), Round: found.Round})
}

type Payment struct {
	N        int
	Time     time.Time
	Who      string
	Amount   int
	Note     string
	Refunded bool
}

// Payments lists what was paid for something since then, newest first.
func (b *Book) Payments(why Fare, since time.Time) ([]Payment, error) {
	var list []Payment
	undone := map[int]bool{}
	err := b.look(func(e *Entry) bool {
		if e.Time.Before(since) {
			return false
		}
		if undone[e.Undoes] = true; e.Why == string(why) {
			list = append(list, Payment{e.N, e.Time, e.Who, e.Coins[0].Amount, e.Note, undone[e.N]})
		}
		return true
	})
	return list, err
}

// Jar is what is in a jar now. How much each has put in is not for the public, and
// neither are the names of those who are in jail or blocked: whoever shows it has to
// leave them out.
type Jar struct {
	Coins, Goal int
	Shares      []Share
	// Due is when the coins go back unless the jar is full by then. It is zero for an
	// empty jar.
	Due time.Time
}

func (j Jar) Full() bool { return j.Goal > 0 && j.Coins >= j.Goal }

func (j Jar) of(who string) int {
	for _, s := range j.Shares {
		if s.Who == who {
			return s.Coins
		}
	}
	return 0
}

func (b *Book) Jar(id JarID) Jar {
	jar := Jar{Coins: b.Coins(id.owner()), Goal: jarGoals[id]}
	if r := b.rounds[id.owner()]; r != nil && len(r.Shares) > 0 {
		jar.Shares, jar.Due = slices.Clone(r.Shares), r.Since.Add(jarWaits)
	}
	return jar
}

// Chip puts coins into a jar, but no more than still fit, for the jar, the day and the
// round. It answers how many.
func (b *Book) Chip(who string, id JarID, amount int) (int, error) {
	jar, owner := b.Jar(id), id.owner()
	room, round, today := jar.Goal-jar.Coins, chipsARound-jar.of(who), chipsADay-b.today(who).Done[owner]
	switch {
	case b.bars(who):
		return 0, errBarred
	case amount <= 0:
		return 0, errAmount
	case room <= 0:
		return 0, errJarFull
	case round <= 0:
		return 0, errJarRound
	case today <= 0:
		return 0, errJarToday
	}
	put := min(amount, room, round, today)
	if err := b.record(&Entry{Why: whyChip, Who: who, Coins: []Coins{{who, owner, put}}, Counts: map[string]int{owner: put}}); err != nil {
		return 0, err
	}
	return put, nil
}

// Break spends all that is in a full jar and answers the number of the entry.
func (b *Book) Break(id JarID) (int, error) {
	jar, owner := b.Jar(id), id.owner()
	if !jar.Full() {
		return 0, errJarNotFull
	}
	return b.numbered(&Entry{Why: whyBreak, Who: Park, Coins: []Coins{{owner, Park, jar.Coins}}, Round: b.rounds[owner]})
}

// Broken answers the number of the last Break that was not refunded, or 0.
func (b *Book) Broken(id JarID) int {
	if list := b.broken[id.owner()]; len(list) > 0 {
		return list[len(list)-1]
	}
	return 0
}

// PourBack returns the coins of a jar that is Due and not full to those who put them
// in, and answers who got how much.
func (b *Book) PourBack(id JarID) ([]Share, error) {
	jar := b.Jar(id)
	if len(jar.Shares) == 0 || jar.Full() || b.now().Before(jar.Due) {
		return nil, errJarNotDue
	}
	e := &Entry{Why: whyPourBack, Who: Park}
	for _, s := range jar.Shares {
		e.Coins = append(e.Coins, Coins{id.owner(), s.Who, s.Coins})
	}
	if err := b.record(e); err != nil {
		return nil, err
	}
	return jar.Shares, nil
}
