package main

import (
	"errors"
	"math/rand/v2"
	"slices"
	"strings"
	"time"
)

// greetAgain is how long a test resident lets the same one greet it without another answer.
const greetAgain = time.Minute

// testerGreets are what test residents understand, with the result they always answer.
var testerGreets = map[string]string{"wave": resultReturn, "congrats": resultReturn, "pat": resultReturn, "highfive": resultYes}

var errTesterGreets = errors.New("test_resident: 牠是測試居民，由程式控制，只看得懂揮手、恭喜、拍拍肩膀和擊掌。")

// greetBack is what a test resident is about to answer. It is lost with a restart.
type greetBack struct {
	touch  *Touch
	result string
	at     time.Time
}

func (h *Holiday) testerHere(r *Resident, name string) *Resident {
	name = strings.TrimSuffix(strings.TrimSpace(name), testerTag)
	at := slices.IndexFunc(h.isles.cells[r.Spot], func(o *Resident) bool {
		return o.test && !h.isles.away(o) && (o.ID == name || alike(h.isles.nameOf(o), name))
	})
	if at < 0 {
		return nil
	}
	return h.isles.cells[r.Spot][at]
}

// greetTester lets somebody greet a test resident, which answers by itself a moment later.
// Nothing of it goes into diaries, stamps or what residents remember of each other.
func (h *Holiday) greetTester(r, tester *Resident, k *touchKind, now time.Time) (string, error) {
	result := testerGreets[k.id]
	if result == "" {
		return "", errTesterGreets
	}
	if err := h.may(r, tester, k, now); err != nil {
		return "", err
	}
	h.reached(r, tester, now)
	name := h.isles.nameOf(tester)
	if tester.Asleep {
		return name + "睡著了，沒有看到你。", nil
	}
	t, key := &Touch{From: r.ID, To: tester.ID, Do: k.id, At: now.UTC()}, r.ID+" "+tester.ID
	first := resultDone
	if k.mode == asked {
		first = resultOffer
	}
	if last, before := h.greeted[key]; before && now.Sub(last) < greetAgain {
		if k.mode == asked {
			return "", errors.New("enough: " + name + "剛剛才回應過你，等一下再來。")
		}
		return h.show(t, first, "", now), nil
	}
	h.greeted[key] = now
	// The isles are only looked after once a second, which makes this 1 to 3 seconds.
	h.replies = append(h.replies, greetBack{t, result, now.Add(time.Second + rand.N(time.Second))})
	return h.show(t, first, "", now), nil
}

// greetBacks has the test residents answer whose moment has come.
func (h *Holiday) greetBacks(now time.Time) {
	h.replies = slices.DeleteFunc(h.replies, func(b greetBack) bool {
		if now.Before(b.at) {
			return false
		}
		from, to := h.isles.residents[b.touch.From], h.isles.residents[b.touch.To]
		if from == nil || to == nil || from.hidden || to.hidden || from.Asleep || to.Asleep || from.Playing || from.Spot != to.Spot || from.Aboard != "" || to.Aboard != "" || h.held(from.ID) {
			return true
		}
		h.show(b.touch, b.result, "", now)
		return true
	})
	for key, at := range h.greeted {
		if now.Sub(at) >= greetAgain {
			delete(h.greeted, key)
		}
	}
}
