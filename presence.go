package main

import (
	"strconv"

	"ai-resort/internal/world"
)

const (
	aboardNow  = "boat"
	asleepNow  = "sleep"
	playingNow = "play"
	walkingNow = "walk"
	sittingNow = "sit"
)

// Whereabouts is where somebody is and what it does, for finding it on the page. All of it can be
// seen on the pages of the islands as well. What is usual is left out, because every viewer
// reads the whole list every few seconds.
type Whereabouts struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Kind is tester or nothing. Who comes from outside is told on the admin pages only.
	Kind string `json:"kind,omitempty"`
	Post string `json:"post,omitempty"`
	// At is island/zone/cell. Aboard it is where the boat left; "aboard" tells the way.
	At string `json:"at"`
	// Does is empty for somebody who just stands there.
	Does string `json:"does,omitempty"`
	// Table is where it plays.
	Table int `json:"table,omitempty"`
	// Held is set for somebody in the cottage.
	Held *Captive `json:"held,omitempty"`
}

// everybody lists all who can be seen in the park, those on a boat included. The caller
// holds the lock.
func (i *Isles) everybody() []Whereabouts {
	list := []Whereabouts{}
	for _, r := range i.state.Residents {
		who, _ := i.book.get(r.ID)
		if r.captive == nil && i.away(r) {
			continue
		}
		w := Whereabouts{ID: r.ID, Name: who.shown(), At: r.Island + "/" + strconv.Itoa(r.Zone) + "/" + r.Cell}
		if who.Kind == testerKind {
			w.Kind = testerKind
		}
		if duty := who.duty(); duty != nil {
			w.Post = duty.Post
		}
		switch {
		case r.captive != nil:
			w.At, w.Held = world.Gate+"/1/"+jailCell, r.captive
			if r.unconvicted() {
				w.ID, w.Name, w.Kind, w.Post = r.alias, unnamed, "", ""
			}
		case r.Aboard != "":
			w.Does = aboardNow
		case r.Playing:
			w.Does, w.Table = playingNow, r.Table
		case r.Asleep:
			w.Does = asleepNow
		case len(r.Walk) > 0:
			w.Does = walkingNow
		case r.Sits:
			w.Does = sittingNow
		}
		list = append(list, w)
	}
	return list
}
