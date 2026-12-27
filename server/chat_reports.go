package main

import (
	"cmp"
	"encoding/json"
	"slices"
	"time"
)

// What the keepers need of the chat, see judging.go.

// nameOf is the record of the nickname above a remark.
func nameOf(remark string) string { return remark + "n" }

// nameless is what the console calls a viewer without a nickname.
func nameless(viewer string) string { return "觀眾 " + viewer[:min(6, len(viewer))] }

func (c *chat) complaints(fits func(Complaint) bool) []Complaint {
	var list []Complaint
	c.lines("reported", func(data []byte) {
		var found Complaint
		if json.Unmarshal(data, &found) == nil && fits(found) {
			list = append(list, found)
		}
	})
	return list
}

func (c *chat) openReports() []Complaint {
	return c.complaints(func(found Complaint) bool { return !found.Closed })
}

func (c *chat) judged(remark string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, closed := c.closed[remark]
	return closed
}

// reporter answers who reported something, unless they had their data deleted.
func (c *chat) reporter(found Complaint) (Party, bool) {
	if found.Viewer == "" {
		return Party{}, false
	}
	return Party{Kind: humanKind, ID: found.Viewer, Name: cmp.Or(c.nicknames()[found.Viewer], nameless(found.Viewer))}, true
}

// around collects what the keepers read about somebody: the reported remarks with
// the names above them, what was said next to them, and what else the same person
// wrote lately. What others had deleted is left out, and what an owner let stay cannot
// be held against its author.
func (c *chat) around(viewer string, reports []Complaint) []Record {
	var said []Remark
	c.lines("said", func(data []byte) {
		var r Remark
		if json.Unmarshal(data, &r) == nil {
			said = append(said, r)
		}
	})
	slices.SortStableFunc(said, func(a, b Remark) int { return a.At.Compare(b.At) })
	picked, names := map[string]Remark{}, map[string]bool{}
	list := []Record{}
	for _, found := range reports {
		r := found.Remark
		if _, known := picked[r.ID]; known {
			continue
		}
		picked[r.ID] = r
		if !names[r.Name] {
			names[r.Name] = true
			list = append(list, Record{Utterance: Utterance{ID: nameOf(r.ID), Kind: nameKind, At: r.At, Place: r.Show, From: r.Name, Text: r.Name}, Who: viewer})
		}
		var room []Remark
		for _, o := range said {
			if o.Show == r.Show && (o.public() || o.ID == r.ID) && !(o.Kept && o.Viewer == viewer) {
				room = append(room, o)
			}
		}
		if at := slices.IndexFunc(room, func(o Remark) bool { return o.ID == r.ID }); at >= 0 {
			for _, o := range room[max(0, at-mostNear):min(len(room), at+mostNear+1)] {
				picked[o.ID] = o
			}
		}
	}
	own := 0
	for _, r := range slices.Backward(said) {
		if _, known := picked[r.ID]; !known && own < mostOwn && r.Viewer == viewer && !r.Kept && (r.public() || r.State == refused || r.State == withdrawn || r.State == removed) {
			picked[r.ID] = r
			own++
		}
	}
	for _, r := range picked {
		item := Record{Utterance: Utterance{ID: r.ID, Kind: humanKind, At: r.At, Place: r.Show, From: r.Name, Text: r.Text}, Who: r.Viewer}
		if r.State == refused {
			item.Kind, item.Via, item.Count = "blocked", humanKind, 1
			if r.About == nameKind {
				item.Text = r.Name
			}
		}
		list = append(list, item)
	}
	slices.SortFunc(list, func(a, b Record) int { return cmp.Or(a.At.Compare(b.At), cmp.Compare(a.ID, b.ID)) })
	return list
}

// conclude takes away what broke a rule and closes the reports. A name that did
// goes with everything that was said under it. After an error it is to be called
// again.
func (c *chat) conclude(done closing) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	broke := func(r *Remark) bool {
		return r.Viewer == done.viewer && !r.Kept && (slices.Contains(done.strike, r.ID) || done.name != "" && r.Name == done.name)
	}
	if len(done.strike) > 0 || done.name != "" {
		if err := c.rewriteSaid(done.viewer, func(r *Remark) bool {
			if !broke(r) {
				return true
			}
			// Somebody else's report about it may still wait.
			_, open := c.undecided[r.ID]
			r.State = withdrawn
			return open
		}); err != nil {
			return err
		}
		if err := c.rewriteReported(done.viewer, func(found *Complaint) bool {
			if broke(&found.Remark) {
				found.Remark.State = withdrawn
				return !found.Closed
			}
			return true
		}); err != nil {
			return err
		}
		for show, list := range c.shows {
			c.shows[show] = slices.DeleteFunc(slices.Clone(list), func(r Remark) bool { return broke(&r) })
		}
		if done.name != "" && c.names[done.viewer] == done.name {
			delete(c.names, done.viewer)
		}
		c.viewers.unname(done.viewer, done.name)
	}
	for _, id := range done.resolve {
		if err := c.resolved(id); err != nil {
			return err
		}
	}
	return nil
}

// Cleared is a reported remark that the keepers let pass.
type Cleared struct {
	Remark  string    `json:"remark"`
	Subject Party     `json:"subject"`
	Text    string    `json:"text"`
	At      time.Time `json:"at"`
	Reports int       `json:"reports"`
}

// cleared lists them, newest first, for as long as the words are kept.
func (c *chat) cleared() []Cleared {
	list := []Cleared{}
	for _, found := range c.complaints(func(found Complaint) bool { return found.Closed && found.Remark.State != removed && !found.Remark.Kept }) {
		r := found.Remark
		at := slices.IndexFunc(list, func(o Cleared) bool { return o.Remark == r.ID })
		if at < 0 {
			at, list = len(list), append(list, Cleared{Remark: r.ID, Subject: Party{Kind: humanKind, ID: r.Viewer, Name: r.Name}, Text: r.Text, At: r.At})
		}
		list[at].Reports++
	}
	slices.SortStableFunc(list, func(a, b Cleared) int { return b.At.Compare(a.At) })
	return list
}

// reopen makes the reports of a remark count as new.
func (c *chat) reopen(remark string) ([]Complaint, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, closed := c.closed[remark]; !closed {
		return nil, told("沒有改變：這則留言不用再審，請重新整理。")
	}
	var again []Complaint
	if err := c.rewriteReported(remark, func(found *Complaint) bool {
		if found.Remark.ID == remark {
			found.Closed = false
			again = append(again, *found)
		}
		return true
	}); err != nil {
		return nil, err
	}
	if len(again) == 0 {
		return nil, told("沒有改變：這則留言已經刪除了，請重新整理。")
	}
	delete(c.closed, remark)
	c.undecided[remark] = c.now()
	return again, nil
}
