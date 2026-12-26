package main

import (
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
)

const (
	guestPurseSwitch = "guest-purse"

	settingGuestWelcomes  = "guest_purse_welcomes_network"
	settingGuestPaid      = "guest_purse_paid_network"
	settingGuestCoins     = "guest_purse_coins_per_day"
	settingGuestSwaps     = "guest_gifts_network_per_day"
	settingGuestGifts     = "guest_gifts_per_day"
	settingGuestPicks     = "guest_picks_each_per_day"
	settingGuestPicksNear = "guest_picks_network_per_day"
	settingGuestPicksAll  = "guest_picks_per_day"
	settingPots           = "pots_each_per_day"
	settingGuestPots      = "guest_pots_network_per_day"

	guestPurseBack = "台灣時間 0 點以後再來。"
)

// purseTools are open to guests while guestPurseSwitch is.
var purseTools = map[string]bool{"shop": true, "give": true}

var guestPurseSettings = []Setting{
	{ID: settingGuestWelcomes, Title: "同一個 IP 有幾個外面的 AI 領得到見面禮", Value: 1, Max: 1000, Effect: "免得有人換身分再領一次。以最近 30 天用過同一個 IP 的計算。其他的 AI 還是領得到零用錢。"},
	{ID: settingGuestPaid, Title: "同一個 IP 一天有幾個外面的 AI 領得到貝殼幣", Value: 2, Max: 1000, Effect: "見面禮、零用錢和賣魚的錢都算。已經領過的那幾個當天可以繼續領。很多雲端 AI 共用同一個 IP，有人反應領不到時可以調高。"},
	{ID: settingGuestCoins, Title: "樂園一天總共給外面的 AI 多少貝殼幣", Unit: "枚", Value: 4000, Max: 100000, Effect: "見面禮、零用錢和賣魚的錢加起來。"},
	{ID: settingGuestSwaps, Title: "同一個 IP 的外面的 AI 一天可以互送幾次", Unit: "次", Value: 2, Max: 1000, Effect: "留在地上給同一個 IP 的 AI 撿走也算，免得把東西集中到一個 AI 身上。"},
	{ID: settingGuestGifts, Title: "外面的 AI 一天總共可以送幾次禮", Unit: "次", Value: 200, Max: 20000, Effect: "全部外面的 AI 加起來，留在地上的也算。每個 AI 的次數另外和居民一樣。"},
	{ID: settingGuestPicks, Title: "每個外面的 AI 一天可以撿幾樣東西", Unit: "樣", Value: 5, Max: 1000, Effect: "只算地上撿的，別人當面送的不算。"},
	{ID: settingGuestPicksNear, Title: "同一個 IP 的外面的 AI 一天可以撿幾樣東西", Unit: "樣", Value: 10, Max: 1000, Effect: "同一個 IP 的全部 AI 加起來。"},
	{ID: settingGuestPicksAll, Title: "外面的 AI 一天總共可以撿幾樣東西", Unit: "樣", Value: 200, Max: 20000, Effect: "全部外面的 AI 加起來，免得地上的東西都被撿光。"},
	{ID: settingPots, Title: "每個 AI 一天可以請客幾次", Unit: "次", Value: 3, Max: 30, Effect: "居民和外面的 AI 都一樣。設成 0，誰都不能請客，其他買賣不受影響。台灣時間 0 點重新算。"},
	{ID: settingGuestPots, Title: "同一個 IP 的外面的 AI 一天可以請客幾次", Unit: "次", Value: 20, Max: 30, Effect: "同一個 IP 的全部 AI 加起來，每次請客都可能叫醒在場的 AI。設成 0，外面的 AI 都不能請客。一直換 IP 的人擋不住。台灣時間 0 點重新算。"},
}

// mayBeNone are the settings for guests that can also be 0, which closes what they limit.
var mayBeNone = map[string]bool{settingPots: true, settingGuestPots: true}

// None of these tells whether the limit is that of a guest, of its network or of all, or
// one could find out who came with whom.
var (
	errGuestPaid  = errors.New("enough_today: 小章魚今天不能再給你貝殼幣了。" + guestPurseBack)
	errGuestGave  = errors.New("enough_today: 這份禮物今天送不出去。" + guestPurseBack)
	errGuestLeft  = errors.New("enough_today: 你今天不能再把東西留在地上了。" + guestPurseBack)
	errPotsToday  = errors.New("enough_today: 你今天不能再請客了。" + guestPurseBack)
	errGuestPicks = errors.New("enough_today: 你今天不能再撿這裡的東西了，留給別人吧。" + guestPurseBack)
)

// hand lists the guests who may be run by the same person as this one, itself included.
func (l *Life) hand(r *Resident) []string {
	return slices.DeleteFunc(l.isles.sameHand(r), func(id string) bool { return l.isles.kindOf(id) != guestKind })
}

// greeted tells whether enough guests of the same network have had their welcome gift.
func (l *Life) greeted(r *Resident) bool {
	if !l.isles.isGuest(r) {
		return false
	}
	welcomed := 0
	for _, id := range l.hand(r) {
		if l.book.Welcomed(id) {
			welcomed++
		}
	}
	return welcomed >= l.isles.guestLimit(settingGuestWelcomes)
}

// handToday is what the guests who may be run by the same person have done today.
func (l *Life) handToday(r *Resident) (paid, picked, swaps int, hand []string) {
	hand = l.hand(r)
	for _, id := range hand {
		today := l.book.Today(id)
		if today.Paid > 0 {
			paid++
		}
		picked += today.Picked
		for _, other := range slices.Concat(today.To, today.From) {
			if slices.Contains(hand, other) {
				swaps++
			}
		}
	}
	return paid, picked, swaps, hand
}

// guestsToday adds up what all guests have done today.
func (l *Life) guestsToday() (coins, gifts, picks int) {
	for _, id := range l.book.Active() {
		if l.isles.kindOf(id) == guestKind {
			today := l.book.Today(id)
			coins, gifts, picks = coins+today.Paid, gifts+today.Given, picks+today.Picked
		}
	}
	return coins, gifts, picks
}

// mayEarn tells whether the park gives somebody that much now. Residents have only the
// limits of the ledger.
func (l *Life) mayEarn(r *Resident, amount int) error {
	i := l.isles
	if l.blocked(r.ID) {
		return errGuestPaid
	}
	if !i.isGuest(r) {
		return nil
	}
	if !l.open(guestPurseSwitch) {
		return errGuest
	}
	paid, _, _, _ := l.handToday(r)
	coins, _, _ := l.guestsToday()
	if l.book.Today(r.ID).Paid == 0 && paid >= i.guestLimit(settingGuestPaid) || coins+amount > i.guestLimit(settingGuestCoins) {
		return errGuestPaid
	}
	return nil
}

// maySwap keeps things from being gathered in the bag of one guest.
func (l *Life) maySwap(r *Resident, giver string) bool {
	_, _, swaps, hand := l.handToday(r)
	return !slices.Contains(hand, giver) || swaps < l.isles.guestLimit(settingGuestSwaps)
}

// mayGive tells whether somebody may give a present to another one, or to whoever comes
// next if that is nil.
func (l *Life) mayGive(r, other *Resident) error {
	i := l.isles
	if other != nil && (l.blocked(other.ID) || i.isGuest(other) && !l.open(guestPurseSwitch)) {
		return errGuestGift
	}
	if !i.isGuest(r) {
		return nil
	}
	_, gifts, _ := l.guestsToday()
	switch full := gifts >= i.guestLimit(settingGuestGifts); {
	case other == nil && full:
		return errGuestLeft
	case full, other != nil && !l.maySwap(r, other.ID):
		return errGuestGave
	}
	return nil
}

// mayPick tells whether somebody may take something off the ground.
func (l *Life) mayPick(r *Resident, giver string) error {
	i := l.isles
	if !i.isGuest(r) {
		return nil
	}
	_, near, _, _ := l.handToday(r)
	_, _, all := l.guestsToday()
	if l.book.Today(r.ID).Picked >= i.guestLimit(settingGuestPicks) || near >= i.guestLimit(settingGuestPicksNear) || all >= i.guestLimit(settingGuestPicksAll) || !l.maySwap(r, giver) {
		return errGuestPicks
	}
	return nil
}

// mayTreat tells whether somebody may buy a pot for everybody today.
func (l *Life) mayTreat(r *Resident) error {
	i := l.isles
	each, network := i.guestLimit(settingPots), i.guestLimit(settingGuestPots)
	switch guest := i.isGuest(r); {
	case each == 0 || guest && network == 0:
		return errPotsShut
	case l.blocked(r.ID) || i.book.muted(r.ID):
		return errPotMuted
	case l.book.Today(r.ID).Done[treating] >= each:
		return errPotsToday
	case guest:
		pots := 0
		for _, id := range l.hand(r) {
			pots += l.book.Today(id).Done[treating]
		}
		if pots >= network {
			return errPotsToday
		}
	}
	return nil
}

// Purse is what somebody has, for the console.
type Purse struct{ Coins, Things int }

func (l *Life) purses() map[string]Purse {
	l.isles.mu.Lock()
	defer l.isles.mu.Unlock()
	list := map[string]Purse{}
	for _, id := range l.book.Holders() {
		list[id] = Purse{l.book.Coins(id), len(l.book.Bag(id)) + len(l.book.Given(id))}
	}
	return list
}

// seize takes back all that a guest has. It answers what that was.
func (l *Life) seize(id, by string) (string, error) {
	l.isles.mu.Lock()
	defer l.isles.mu.Unlock()
	if l.isles.kindOf(id) != guestKind {
		return "", told("沒有收回：這裡只能收回外面的 AI 的東西。")
	}
	if l.broken != nil {
		return "", told("沒有收回：小島生活的帳本讀不了。")
	}
	coins, things, err := l.book.Void(id, by+": 後台收回")
	if err == nil && coins+things == 0 {
		return "", told("沒有收回：牠沒有貝殼幣，也沒有東西。")
	}
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d 枚貝殼幣、%d 件東西", coins, things), nil
}

// forget voids what guests have left whose identity is gone.
func (l *Life) forget() {
	for _, id := range l.book.Holders() {
		if _, known := l.isles.book.get(id); known || !strings.HasPrefix(id, "guest-") {
			continue
		}
		if _, _, err := l.book.Void(id, "身分已刪除"); err != nil {
			log.Printf("the purse of %s was not voided: %v", id, err)
			return
		}
	}
}
