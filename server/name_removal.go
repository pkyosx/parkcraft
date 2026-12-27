package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"log"
	"maps"
	"net/http"
	"slices"
	"time"
)

// removedLife is how long nobody can take a name that the console took away: else
// somebody could ask for that in order to get it. The page about privacy says so.
const removedLife = 7 * day

func hashOfName(name string) string { return hashOf("name " + keyOfName(name)) }

// NameUse is one viewer who goes by a name, or said something under it.
type NameUse struct {
	Viewer  string    `json:"viewer"`
	Label   string    `json:"label"`
	Current bool      `json:"current"`
	Remarks int       `json:"remarks"`
	Last    time.Time `json:"last"`
}

// usesOfName finds exactly this name: one that only looks alike may be another person.
func (c *chat) usesOfName(name string) []NameUse {
	found := map[string]*NameUse{}
	use := func(viewer string, at time.Time) *NameUse {
		u := found[viewer]
		if u == nil {
			u = &NameUse{Viewer: viewer, Label: nameless(viewer)}
			found[viewer] = u
		}
		if at.After(u.Last) {
			u.Last = at
		}
		return u
	}
	c.lines("said", func(data []byte) {
		var r Remark
		if json.Unmarshal(data, &r) == nil && r.Name == name && r.State != withdrawn {
			use(r.Viewer, r.At).Remarks++
		}
	})
	v := c.viewers
	v.mu.Lock()
	for id, viewer := range v.known {
		if viewer.Name == name {
			use(id, viewer.Last).Current = true
		}
	}
	v.mu.Unlock()
	list := []NameUse{}
	for _, u := range found {
		list = append(list, *u)
	}
	slices.SortFunc(list, func(a, b NameUse) int { return cmp.Or(b.Last.Compare(a.Last), cmp.Compare(a.Viewer, b.Viewer)) })
	return list
}

// removeName takes a name from one viewer, with what was said under it. Nothing else
// about the viewer changes. After an error it can be done again.
func (c *chat) removeName(viewer, name string) error {
	if err := c.viewers.dropName(viewer, name); err != nil {
		return err
	}
	return c.conclude(closing{viewer: viewer, name: name})
}

func (v *viewers) dropName(viewer, name string) error {
	v.mu.Lock()
	now := v.now()
	v.clearRemoved(now)
	removed := maps.Clone(v.removed)
	removed[hashOfName(name)] = now.Add(removedLife).UTC()
	if err := v.store.save(removed, "live", "removed-names"); err != nil {
		v.mu.Unlock()
		return err
	}
	v.removed = removed
	if known := v.known[viewer]; known != nil && known.Name == name {
		known.Name, known.key, known.Removed, v.dirty = "", "", true, true
	}
	v.mu.Unlock()
	return v.flush(now, true)
}

// allowName lets people take a name again that was taken away by mistake.
func (v *viewers) allowName(name string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	removed := maps.Clone(v.removed)
	delete(removed, hashOfName(name))
	if err := v.store.save(removed, "live", "removed-names"); err != nil {
		return err
	}
	v.removed = removed
	return nil
}

// clearRemoved is called with the lock held.
func (v *viewers) clearRemoved(now time.Time) {
	kept := maps.Clone(v.removed)
	maps.DeleteFunc(kept, func(_ string, until time.Time) bool { return !until.After(now) })
	if len(kept) == len(v.removed) {
		return
	}
	if err := v.store.save(kept, "live", "removed-names"); err != nil {
		log.Printf("removed names were not cleared: %v", err)
		return
	}
	v.removed = kept
}

// wasRemoved is asked with the lock held.
func (v *viewers) wasRemoved(name string) bool {
	return v.removed[hashOfName(name)].After(v.now())
}

// nameRoutes are for the owners alone. No name goes to the record or the log.
func (c *admin) nameRoutes(read func(string, func(*http.Request) (any, error)), change func(string, string, func(*http.Request, *Action) error)) {
	chat := c.resort.arena.stage.chat
	read("names", func(req *http.Request) (any, error) {
		return map[string]any{"uses": chat.usesOfName(tidyLine(req.URL.Query().Get("name")))}, nil
	})
	change("names/remove", "沒有刪完：無法存檔，請再按一次。", func(req *http.Request, action *Action) error {
		action.Action = "依名字刪除"
		var input struct{ Viewer, Name string }
		if err := json.NewDecoder(req.Body).Decode(&input); err != nil || input.Name == "" {
			return told("格式錯誤。")
		}
		input.Name = tidyLine(input.Name)
		if !slices.ContainsFunc(chat.usesOfName(input.Name), func(u NameUse) bool { return u.Viewer == input.Viewer }) {
			return told("沒有刪除：找不到用這個名字的這位觀眾，請重新找一次。")
		}
		action.Target = nameless(input.Viewer)
		if err := chat.removeName(input.Viewer, input.Name); err != nil {
			log.Printf("a name was not removed: %v", err)
			return errors.New("not saved")
		}
		return nil
	})
}
