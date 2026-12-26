// Package life keeps what residents own: their things and shell coins, and where
// all of it came from. It knows nothing about places, tools or pages.
package life

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
)

//go:embed things.json
var thingsData []byte

const (
	Fish     = "fish"
	Food     = "food"
	Odd      = "odd"
	Wearable = "wear"
	// Keepsake things stay with whoever got them: they are neither sold nor given.
	Keepsake = "keepsake"

	Print  = "print"
	Bottle = "bottle"
	Key    = "key"
	Clover = "clover"
	Hand   = "hand"
)

type Wear struct {
	Slot string `json:"slot"`
	Part string `json:"part"`
}

// Thing is a kind of thing. Sell is what the park pays for one, Buy what it asks;
// zero means that it does not.
type Thing struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
	Sell int    `json:"sell"`
	Buy  int    `json:"buy"`
	// Bite tells how often it comes with each sign, compared to others of its size.
	Bite  map[string]int `json:"bite"`
	Size  string         `json:"size"`
	CM    [2]int         `json:"cm"`
	Skies []string       `json:"skies"`
	Wear  *Wear          `json:"wear"`
	// Isle is the only island that sells it, and then only under its Skies.
	Isle string `json:"isle"`
}

// oddValue is what a thing counts for that the park does not sell.
const oddValue = 4

// Value is what a thing counts for in the limits on presents: what the park asks for it.
func (t *Thing) Value() int {
	if t.Buy > 0 {
		return t.Buy
	}
	return oddValue
}

var things = func() []*Thing {
	var list []*Thing
	if err := json.Unmarshal(thingsData, &list); err != nil {
		panic(fmt.Errorf("things.json: %w", err))
	}
	return list
}()

func Things() []*Thing { return things }

func ThingOf(id string) *Thing {
	if at := slices.IndexFunc(things, func(t *Thing) bool { return t.ID == id }); at >= 0 {
		return things[at]
	}
	return nil
}
