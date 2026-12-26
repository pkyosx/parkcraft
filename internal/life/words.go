package life

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

//go:embed words.json
var wordsData []byte

type Bite struct {
	ID    string   `json:"id"`
	Signs []string `json:"signs"`
}

type Letter struct {
	N    int    `json:"n"`
	Text string `json:"text"`
}

// Card has words to go with a present.
type Card struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

// Suitcase is one of those on the beach. After is the ID of the one that has to be
// opened before.
type Suitcase struct {
	ID     string
	Text   string
	Locked string
	After  string
	Skies  []string
}

// Said is one of a list. What is kept of it is only the ID, so that the words can change.
type Said struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type lines struct {
	Fish  string   `json:"fish"`
	Lines []string `json:"lines"`
}

// Words are all texts that people have written for this. The program only fills in
// names and numbers.
type Words struct {
	Bites   []Bite  `json:"bites"`
	Catches []lines `json:"catches"`
	// Grand is for one that is nearly as large as they get.
	Grand      []lines  `json:"grand"`
	NearMisses []string `json:"near_misses"`
	// Marks tell a big fish that got off from others. Aways say that it did, Meets
	// that it is back on a line, and Slips that it got off once more.
	Marks     []Said   `json:"marks"`
	Aways     []string `json:"aways"`
	Meets     []string `json:"meets"`
	Slips     []string `json:"slips"`
	HelpAways []string `json:"help_aways"`
	// Gulls say who leaves a fish for the unlucky, and Backs that a present came back.
	Gulls   []string `json:"gulls"`
	Backs   []string `json:"backs"`
	Unwraps []string `json:"unwraps"`
	// Reunions remind somebody of another, by what happened between them.
	Reunions []struct {
		ID    string   `json:"id"`
		Lines []string `json:"lines"`
	} `json:"reunions"`
	Helps    []string `json:"helps"`
	Releases []string `json:"releases"`
	Letters  []Letter `json:"letters"`
	Cards    []Card   `json:"cards"`
	Luggage  []struct {
		Text string `json:"text"`
		Key  bool   `json:"key"`
	} `json:"luggage"`
	Rules []struct {
		Luggage int      `json:"luggage"`
		ID      string   `json:"id"`
		After   *int     `json:"after"`
		Skies   []string `json:"sky"`
		Locked  string   `json:"locked_text"`
	} `json:"luggage_rules"`
	// Roles are put together from two lists; every pair makes sense.
	Roles struct {
		Traits []Said `json:"traits"`
		Jobs   []Said `json:"jobs"`
	} `json:"roles"`
	Suitcases []Suitcase `json:"-"`
	// Names are for the island in the story, and Replies what it says to them.
	Names   []string `json:"island_names"`
	Replies []string `json:"island_replies"`
}

var words = func() *Words {
	w, err := parseWords(wordsData)
	if err != nil {
		panic(fmt.Errorf("words.json: %w", err))
	}
	return w
}()

func WordsOf() *Words { return words }

func parseWords(data []byte) (*Words, error) {
	w := &Words{}
	if err := json.Unmarshal(data, w); err != nil {
		return nil, err
	}
	return w, w.check()
}

// anyFish has the lines for a fish that has none of its own.
const anyFish = "*"

// check also puts the suitcases together with their rules.
func (w *Words) check() error {
	var problems []error
	bad := func(format string, with ...any) { problems = append(problems, fmt.Errorf(format, with...)) }
	if len(w.Rules) != len(w.Luggage) {
		return fmt.Errorf("%d suitcases have %d rules", len(w.Luggage), len(w.Rules))
	}
	for n, rule := range w.Rules {
		one := Suitcase{ID: rule.ID, Text: w.Luggage[n].Text, Locked: rule.Locked, Skies: rule.Skies}
		if rule.Luggage != n || one.ID == "" || one.Text == "" || w.Luggage[n].Key != (one.Locked != "") {
			bad("suitcase %d does not fit its rule", n)
		}
		if rule.After != nil {
			if *rule.After >= n {
				bad("suitcase %d comes after %d", n, *rule.After)
				continue
			}
			one.After = w.Rules[*rule.After].ID
		}
		w.Suitcases = append(w.Suitcases, one)
	}
	for _, t := range things {
		for sign := range t.Bite {
			if w.Bite(sign) == nil || len(w.Bite(sign).Signs) == 0 {
				bad("%s bites like %q, which nobody has described", t.ID, sign)
			}
		}
	}
	problems = append(problems, checkFishing()...)
	for _, c := range slices.Concat(w.Catches, w.Grand) {
		if c.Fish != anyFish && ThingOf(c.Fish) == nil || len(c.Lines) == 0 {
			bad("catches: %q", c.Fish)
		}
	}
	if len(w.Catch(anyFish)) == 0 || len(w.Helps) == 0 || len(w.NearMisses) == 0 || len(w.Marks) == 0 || len(w.Aways) == 0 || len(w.Meets) == 0 || len(w.Slips) == 0 || len(w.HelpAways) == 0 || len(w.Gulls) == 0 || len(w.Backs) == 0 || len(w.Unwraps) == 0 || len(w.Releases) == 0 || len(w.Cards) == 0 || len(w.Roles.Traits) == 0 || len(w.Roles.Jobs) == 0 || len(w.Names) == 0 || len(w.Names) != len(w.Replies) || len(w.Letters) == 0 {
		bad("a list is empty")
	}
	for _, id := range []string{Prints, Gave, Got, Left, Landed, Lost, MomentCatch, MomentFound, MomentMet} {
		if len(w.Reunion(id)) == 0 {
			bad("nothing is said when two meet again after %q", id)
		}
	}
	for n, l := range w.Letters {
		if l.N != n+1 || l.Text == "" {
			bad("letter %d comes as number %d", l.N, n+1)
		}
	}
	if !slices.ContainsFunc(w.Suitcases, func(s Suitcase) bool { return s.Locked == "" && s.After == "" && len(s.Skies) == 0 }) {
		bad("there may be no suitcase to open")
	}
	return errors.Join(problems...)
}

func (w *Words) Bite(id string) *Bite {
	if at := slices.IndexFunc(w.Bites, func(b Bite) bool { return b.ID == id }); at >= 0 {
		return &w.Bites[at]
	}
	return nil
}

func (w *Words) Reunion(id string) []string {
	for _, r := range w.Reunions {
		if r.ID == id {
			return r.Lines
		}
	}
	return nil
}

// TextOf finds the words for an ID.
func TextOf(list []Said, id string) string {
	if at := slices.IndexFunc(list, func(s Said) bool { return s.ID == id }); at >= 0 {
		return list[at].Text
	}
	return ""
}

// grandFrom is from which part of its span on a fish is a large one, in percent.
const grandFrom = 88

// CatchOf lists what may be said about a catch, which has words of its own if it is
// a very large one.
func (w *Words) CatchOf(haul Haul) []string {
	t := ThingOf(haul.Thing)
	if span := t.CM[1] - t.CM[0]; span > 0 && (haul.CM-t.CM[0])*100 >= span*grandFrom {
		for _, g := range w.Grand {
			if g.Fish == t.ID {
				return g.Lines
			}
		}
	}
	return w.Catch(t.ID)
}

// Catch lists what may be said about a catch, in common words if it has none.
func (w *Words) Catch(thing string) []string {
	var common []string
	for _, c := range w.Catches {
		switch c.Fish {
		case thing:
			return c.Lines
		case anyFish:
			common = c.Lines
		}
	}
	return common
}

// Fill puts names and numbers into a text, given in pairs.
func Fill(text string, with ...any) string {
	pairs := make([]string, len(with))
	for n, value := range with {
		if pairs[n] = fmt.Sprint(value); n%2 == 0 {
			pairs[n] = "{" + pairs[n] + "}"
		}
	}
	return strings.NewReplacer(pairs...).Replace(text)
}
