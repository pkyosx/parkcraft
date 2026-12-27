package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"
)

const (
	mostBroadcasts    = 10
	leastBroadcastGap = 10
	mostBroadcastGap  = 24 * 60
	// broadcastShown is how long one of them stays on the pages.
	broadcastShown = 10 * time.Minute
	// broadcastRetry keeps a disk that is full from being tried all the time.
	broadcastRetry = time.Minute
)

// Broadcasts are notices that take turns, one after every so many minutes. A notice
// that somebody publishes goes first, and they wait until it is over.
type Broadcasts struct {
	Texts   []string `json:"texts"`
	Minutes int      `json:"minutes"`
	// Next is the place in Texts of the one that comes at Due.
	Next int       `json:"next"`
	Due  time.Time `json:"due"`
	// On is the last one, for as long as its span says.
	On *Notice `json:"on,omitempty"`
}

// plan sets all of them. The turn that is due stays, unless there was none or the pause
// is another one now.
func (c *controls) plan(texts []string, minutes int) error {
	if len(texts) > mostBroadcasts {
		return told(fmt.Sprintf("沒有儲存：最多 %d 則。", mostBroadcasts))
	}
	for _, text := range texts {
		if displayable("broadcast", text, 1, noticeLength) != nil {
			return told(fmt.Sprintf("沒有儲存：每則要有 1 到 %d 個字，而且只能一行。", noticeLength))
		}
	}
	if minutes < leastBroadcastGap || minutes > mostBroadcastGap {
		return told(fmt.Sprintf("沒有儲存：間隔要在 %d 到 %d 分鐘之間。", leastBroadcastGap, mostBroadcastGap))
	}
	now := c.now().UTC()
	return c.change(func(state *controlsState) {
		old := state.Broadcasts
		if len(texts) == 0 {
			state.Broadcasts = nil
			return
		}
		b := &Broadcasts{Texts: texts, Minutes: minutes, Due: now.Add(time.Duration(minutes) * time.Minute)}
		if old != nil {
			b.Next = old.Next % len(texts)
			if old.Minutes == minutes {
				b.Due = old.Due
			}
			if old.On != nil && slices.Contains(texts, old.On.Text) {
				b.On = old.On
			}
		}
		state.Broadcasts = b
	})
}

func (c *controls) broadcasts() *Broadcasts {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state.Broadcasts
}

// broadcast says the one whose turn it is, if it is time.
func (r *Resort) broadcast(now time.Time) {
	c := r.controls
	b := c.broadcasts()
	if b == nil || now.Before(b.Due) || now.Before(c.retry) || c.notice() != nil || !r.arena.isles.mayProclaim() {
		return
	}
	next := *b
	text := b.Texts[b.Next]
	next.Next = (b.Next + 1) % len(b.Texts)
	next.Due = now.Add(time.Duration(b.Minutes) * time.Minute).UTC()
	next.On = &Notice{Text: text, Span: Span{now.UTC(), now.Add(broadcastShown).UTC()}}
	said := false
	err := c.change(func(state *controlsState) {
		// Somebody may have changed or stopped them meanwhile.
		if said = state.Broadcasts == b; said {
			state.Broadcasts = &next
		}
	})
	if err != nil {
		c.retry = now.Add(broadcastRetry)
		log.Printf("a broadcast has to wait, its turn was not saved: %v", err)
		return
	}
	if said {
		// Being called back costs the owner of a guest something every time.
		r.arena.isles.proclaimTo(text, func(to *Resident) bool { return !r.arena.isles.isGuest(to) })
	}
}

// skipBroadcast puts the next one off by a whole turn, because something else has just woken everybody.
func (c *controls) skipBroadcast(now time.Time) error {
	b := c.broadcasts()
	if b == nil {
		return nil
	}
	next, due := *b, now.Add(time.Duration(b.Minutes)*time.Minute).UTC()
	if !next.Due.Before(due) {
		return nil
	}
	next.Due = due
	return c.change(func(state *controlsState) {
		if state.Broadcasts == b {
			state.Broadcasts = &next
		}
	})
}

func (c *admin) broadcastRoutes(change func(string, string, func(*http.Request, *Action) error)) {
	change("broadcasts", "沒有改變：無法存檔。", func(req *http.Request, action *Action) error {
		var input struct {
			Texts   []string `json:"texts"`
			Minutes int      `json:"minutes"`
		}
		action.Action, action.Target = "設定輪播公告", "輪播公告"
		if err := json.NewDecoder(req.Body).Decode(&input); err != nil {
			return told("格式錯誤。")
		}
		shown := func(b *Broadcasts) string {
			if b == nil {
				return "沒有輪播"
			}
			return fmt.Sprintf("每 %d 分鐘一則：%s", b.Minutes, strings.Join(b.Texts, "／"))
		}
		action.Before = shown(c.resort.controls.broadcasts())
		if err := c.resort.controls.plan(input.Texts, input.Minutes); err != nil {
			return err
		}
		action.After = shown(c.resort.controls.broadcasts())
		return nil
	})
}
