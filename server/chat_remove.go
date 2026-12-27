package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"time"
)

// removed is a remark that a person at the console took away. Its words stay on file as
// long as those of any other, and an owner can put it back.
const removed = "removed"

var remarkPattern = regexp.MustCompile(`^h[0-9]{1,15}$`)

// PublicRemark is what the console shows of a remark that is on the page now. Whoever
// reported it, why, and where the author comes from are not part of it.
type PublicRemark struct {
	ID   string    `json:"id"`
	Show string    `json:"show"`
	At   time.Time `json:"at"`
	Name string    `json:"name"`
	Text string    `json:"text"`
	// Reports is 0 again once somebody decided about them.
	Reports int `json:"reports"`
}

type RemovedRemark struct {
	PublicRemark
	// Named is set when the nickname was taken away as well.
	Named bool `json:"named,omitempty"`
}

// onPage lists the remarks that everybody can read, reported ones first, then the newest.
func (c *chat) onPage() []PublicRemark {
	c.mu.Lock()
	defer c.mu.Unlock()
	list := []PublicRemark{}
	for _, remarks := range c.shows {
		for _, r := range remarks {
			reports := 0
			if c.waits(r.ID) {
				reports = len(c.reported[r.ID])
			}
			list = append(list, PublicRemark{r.ID, r.Show, r.At, r.Name, r.Text, reports})
		}
	}
	slices.SortFunc(list, func(a, b PublicRemark) int {
		return cmp.Or(cmp.Compare(min(b.Reports, 1), min(a.Reports, 1)), b.At.Compare(a.At), cmp.Compare(a.ID, b.ID))
	})
	return list
}

func (c *chat) removedOnes() []RemovedRemark {
	list := []RemovedRemark{}
	c.lines("said", func(data []byte) {
		var r Remark
		if json.Unmarshal(data, &r) == nil && r.State == removed {
			list = append(list, RemovedRemark{PublicRemark{r.ID, r.Show, r.At, r.Name, r.Text, 0}, r.About == nameKind})
		}
	})
	slices.Reverse(list)
	return list
}

// public lists all remarks that everybody can read, also those that newer ones pushed off the page:
// after a restart they could come back. The lock is held.
func (c *chat) public() map[string]Remark {
	found := map[string]Remark{}
	c.lines("said", func(data []byte) {
		var r Remark
		if json.Unmarshal(data, &r) == nil && r.public() {
			found[r.ID] = r
		}
	})
	for _, list := range c.shows {
		for _, r := range list {
			found[r.ID] = r
		}
	}
	return found
}

// remove takes a remark off the page, or everything its author said under that nickname,
// which nobody can use then for a while. It answers what is gone.
func (c *chat) remove(id string, named bool) ([]string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	r, found := c.public()[id]
	if !found {
		return nil, told("沒有改變：這則留言已經拿掉或刪除了，請重新整理。")
	}
	if !named {
		return c.take(r.Viewer, "", func(o Remark) bool { return o.ID == id })
	}
	if c.names[r.Viewer] == r.Name {
		delete(c.names, r.Viewer)
	}
	gone, err := c.take(r.Viewer, nameKind, func(o Remark) bool { return o.Viewer == r.Viewer && o.Name == r.Name })
	if failed := c.viewers.dropName(r.Viewer, r.Name); failed != nil && err == nil {
		log.Printf("a removed name was not saved: %v", failed)
		err = told("留言已經拿掉，但暱稱沒有存檔，還可以再用。請先關閉聊天，再通知負責伺服器的成員。")
	}
	return gone, err
}

// waits tells whether nobody has decided yet about the reports of a remark. The lock is held.
func (c *chat) waits(id string) bool {
	_, open := c.undecided[id]
	_, closed := c.closed[id]
	return open && !closed
}

// keep closes the reports of a remark that an owner lets stay, also those still to come.
// It answers who wrote it. After an error it is to be called again.
func (c *chat) keep(id string) (viewer string, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	r, found := c.public()[id]
	if !found {
		return "", errTakenAway
	}
	if !c.waits(id) {
		return "", errDecided
	}
	// The reports come first: a remark marked as kept with open reports would be judged
	// after a restart.
	if err := c.rewriteReported(id, func(found *Complaint) bool {
		if found.Remark.ID == id {
			found.Remark.Kept, found.Closed, found.Reason = true, true, ""
		}
		return true
	}); err != nil {
		return "", err
	}
	if err := c.rewriteSaid(id, func(r *Remark) bool {
		r.Kept = r.Kept || r.ID == id
		return true
	}); err != nil {
		return "", err
	}
	list := slices.Clone(c.shows[r.Show])
	for i := range list {
		list[i].Kept = list[i].Kept || list[i].ID == id
	}
	if len(list) > 0 {
		c.shows[r.Show] = list
	}
	delete(c.undecided, id)
	c.closed[id] = c.now()
	return r.Viewer, nil
}

// removeAll takes away all that is public.
func (c *chat) removeAll() ([]string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	all := c.public()
	// Every line has the word state.
	return c.take("state", "", func(r Remark) bool { _, public := all[r.ID]; return public })
}

// take clears the page first: words that must go should not wait for a disk. Every line
// to change on file has the key. The lock is held.
func (c *chat) take(key, about string, hit func(Remark) bool) ([]string, error) {
	taken := map[string]bool{}
	for show, list := range c.shows {
		c.shows[show] = slices.DeleteFunc(slices.Clone(list), func(r Remark) bool {
			if hit(r) {
				taken[r.ID] = true
			}
			return hit(r)
		})
	}
	err := errors.Join(c.rewriteSaid(key, func(r *Remark) bool {
		if r.public() && hit(*r) {
			r.State, r.About, taken[r.ID] = removed, about, true
		}
		return true
	}), c.rewriteReported(key, func(found *Complaint) bool {
		if r := &found.Remark; hit(*r) {
			if r.public() {
				r.State, r.About = removed, about
			}
			found.Closed = true
		}
		return true
	}))
	gone := slices.Sorted(maps.Keys(taken))
	if err != nil {
		log.Printf("removed remarks were not saved: %v", err)
		return gone, told("已經從畫面上拿掉，但沒有存檔，重新啟動後會回來，請先關閉聊天，再通知負責伺服器的成員。")
	}
	for _, id := range gone {
		if _, open := c.undecided[id]; open {
			delete(c.undecided, id)
			c.closed[id] = c.now()
		}
	}
	return gone, nil
}

// restore puts back what remove took away, with everything that went for the same name.
func (c *chat) restore(id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	var r Remark
	c.lines("said", func(data []byte) {
		var found Remark
		if json.Unmarshal(data, &found) == nil && found.ID == id && found.State == removed {
			r = found
		}
	})
	if r.ID == "" {
		return told("沒有改變：這則留言沒有被拿掉，或已經刪除了，請重新整理。")
	}
	hit := func(o Remark) bool {
		return o.State == removed && (o.ID == id || r.About == nameKind && o.About == nameKind && o.Viewer == r.Viewer && o.Name == r.Name)
	}
	back := map[string]Remark{}
	if err := errors.Join(c.rewriteSaid(r.Viewer, func(o *Remark) bool {
		if hit(*o) {
			o.State, o.About = passed, ""
			back[o.ID] = *o
		}
		return true
	}), c.rewriteReported(r.Viewer, func(found *Complaint) bool {
		if hit(found.Remark) {
			found.Remark.State, found.Remark.About = passed, ""
		}
		return true
	})); err != nil {
		return err
	}
	if r.About == nameKind {
		if err := c.viewers.allowName(r.Name); err != nil {
			return err
		}
	}
	for _, o := range back {
		if list, here := c.shows[o.Show]; here {
			list = append(slices.Clone(list), o)
			slices.SortFunc(list, func(a, b Remark) int { return cmp.Or(a.At.Compare(b.At), cmp.Compare(a.ID, b.ID)) })
			c.shows[o.Show] = list[max(0, len(list)-shownChat):]
		}
	}
	return nil
}

// drop forgets reports that a person has dealt with.
func (d *docket) drop(remarks []string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	done := func(c Complaint) bool { return slices.Contains(remarks, c.Remark.ID) }
	d.waiting = slices.DeleteFunc(d.waiting, done)
	d.inquiries = slices.DeleteFunc(d.inquiries, func(q *inquiry) bool {
		if q.job != nil {
			return false
		}
		q.reports = slices.DeleteFunc(q.reports, done)
		return len(q.reports) == 0
	})
}

var (
	errDecided   = told("沒有改變：這則留言的檢舉已經有結論了，請重新整理。")
	errTakenAway = told("沒有改變：這則留言已經拿掉或刪除了，請重新整理。")
)

// decided tells whether a remark was part of a case that is over, though the chat has not
// put that on file yet.
func (d *docket) decided(remark string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.ContainsFunc(d.closings, func(c closing) bool {
		return slices.Contains(c.strike, remark) || slices.Contains(c.resolve, remark)
	})
}

// keep lets a reported remark stay. A keeper may have a case about its author in hand:
// that one begins anew without the remark, under a new number, so that an answer to the
// old one fits nothing.
func (d *docket) keep(remark string) error {
	d.ending.Lock()
	defer d.ending.Unlock()
	if d.settle(); d.decided(remark) {
		return errDecided
	}
	author, err := d.chat.keep(remark)
	if err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.clean(author, []string{remark})
	return nil
}

// clean takes remarks that an owner let stay out of everything that is open about their
// author. The lock is held.
func (d *docket) clean(author string, kept []string) {
	done := func(c Complaint) bool { return slices.Contains(kept, c.Remark.ID) }
	d.waiting = slices.DeleteFunc(d.waiting, done)
	d.inquiries = slices.DeleteFunc(d.inquiries, func(q *inquiry) bool {
		if q.subject.ID != author || !slices.ContainsFunc(q.reports, done) && q.job == nil && q.review == nil {
			return false
		}
		if q.reports = slices.DeleteFunc(q.reports, done); len(q.reports) == 0 {
			return true
		}
		if !d.keepers {
			return false
		}
		d.last++
		q.id, q.stage, q.review, q.job = fmt.Sprintf("c%d", d.last), reviewStage, nil, nil
		q.tries, q.strikes, q.failure, q.next, q.stuck = 0, 0, "", time.Time{}, false
		return false
	})
	d.wake()
}

// remarkRoutes let a person moderate the chat. The helper gets only what everybody can
// read on the page and somebody has reported.
func (c *admin) remarkRoutes(serve func(pattern string, handler http.HandlerFunc), change func(path, problem string, run func(*http.Request, *Action) error)) {
	r := c.resort
	chat := r.arena.stage.chat
	serve("GET /admin/api/remarks", c.signedIn(func(w http.ResponseWriter, _ *http.Request, s session) {
		answer := map[string]any{"on": chat.shown(), "remarks": chat.onPage()}
		if c.limited(s.account) {
			answer["remarks"] = slices.DeleteFunc(chat.onPage(), func(r PublicRemark) bool { return r.Reports == 0 })
		} else {
			answer["removed"] = chat.removedOnes()
			if until, resting := r.chat.resting(); resting {
				answer["rests_until"], answer["rests_for"] = until, r.chat.restsFor()
			} else if r.chat.returning() {
				answer["returning"] = true
			}
		}
		writeJSON(w, http.StatusOK, answer)
	}))
	const unsaved = "沒有改變：無法存檔。"
	target := func(req *http.Request, action *Action) (string, error) {
		id := req.PathValue("remark")
		if action.Target = id; !remarkPattern.MatchString(id) {
			action.Target = "不明的編號"
			return "", told("沒有改變：沒有這則留言。")
		}
		return id, nil
	}
	change("remarks/{remark}/remove", unsaved, func(req *http.Request, action *Action) error {
		var input struct {
			Name bool `json:"name"`
		}
		action.Action = "拿掉留言"
		id, err := target(req, action)
		if err != nil {
			return err
		}
		if err := json.NewDecoder(req.Body).Decode(&input); err != nil {
			return told("格式錯誤。")
		}
		if input.Name {
			action.Action = "拿掉留言和暱稱"
		}
		gone, err := chat.remove(id, input.Name)
		if r.docket.drop(gone); err == nil && len(gone) > 1 {
			action.Detail = fmt.Sprintf("同一個暱稱共 %d 則", len(gone))
		}
		return err
	})
	change("remarks/{remark}/keep", unsaved, func(req *http.Request, action *Action) error {
		action.Action = "留下被檢舉的留言"
		id, err := target(req, action)
		if err != nil {
			return err
		}
		return r.docket.keep(id)
	})
	change("remarks/all/remove", unsaved, func(_ *http.Request, action *Action) error {
		action.Action, action.Target = "隱藏全部留言", "觀眾留言"
		gone, err := chat.removeAll()
		if r.docket.drop(gone); err == nil {
			action.Detail = fmt.Sprintf("共 %d 則", len(gone))
		}
		return err
	})
	change("remarks/{remark}/restore", unsaved, func(req *http.Request, action *Action) error {
		action.Action = "放回留言"
		id, err := target(req, action)
		if err != nil {
			return err
		}
		return chat.restore(id)
	})
	change("remarks/checker/wake", unsaved, func(_ *http.Request, action *Action) error {
		action.Action, action.Target = "提前結束休息", "聊天檢查員"
		if !r.chat.recall() {
			return told("沒有改變：聊天檢查員沒有在休息，或這次休息不能提前結束。")
		}
		return nil
	})
}
