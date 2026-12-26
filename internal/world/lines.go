package world

import (
	_ "embed"
	"encoding/json"
	"slices"
	"strings"
)

//go:embed lines.json
var lineData []byte

const (
	Rest   = "rest"
	Stroll = "stroll"
)

// Drawn names the passages of which the page has the pictures. Without them, a
// passage that needs art is not told, so that people and AIs see the same. The name
// is the sequence, or cell and action for single lines: "lighthouse/base stroll".
var Drawn = map[string]bool{}

type line struct {
	Cell       string `json:"cell"`
	Action     string `json:"action"`
	Conditions struct {
		Periods []string `json:"periods"`
		After   string   `json:"after_ambient"`
	} `json:"conditions"`
	Sequence string `json:"sequence"`
	Order    int    `json:"order"`
	Text     string `json:"text"`
	NeedsArt bool   `json:"needs_art"`
	ArtNote  string `json:"art_note"`
}

func (l line) passage() string {
	if l.Sequence != "" {
		return l.Sequence
	}
	return l.Cell + " " + l.Action
}

// Passage is a single line, or a sequence that is told in order.
type Passage struct {
	Periods []string
	// After is the ambient event that must just have happened.
	After string
	Texts []string

	name     string
	needsArt bool
}

func (w *World) readLines(data []byte) error {
	var file struct {
		Lines []line `json:"lines"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return err
	}
	w.lines, w.passages = file.Lines, map[string][]*Passage{}
	sequences := map[string]*Passage{}
	for _, l := range w.lines {
		if p := sequences[l.Sequence]; p != nil {
			p.Texts = append(p.Texts, l.Text)
			continue
		}
		p := &Passage{l.Conditions.Periods, l.Conditions.After, []string{l.Text}, l.passage(), l.NeedsArt}
		where := l.Cell + " " + l.Action
		w.passages[where] = append(w.passages[where], p)
		if l.Sequence != "" {
			sequences[l.Sequence] = p
		}
	}
	return nil
}

// Passages lists what can be told of a cell in a part of the day.
func (w *World) Passages(island, cell, action, period string) []*Passage {
	var list []*Passage
	for _, p := range w.passages[island+"/"+cell+" "+action] {
		if slices.Contains(p.Periods, period) && (!p.needsArt || Drawn[p.name]) {
			list = append(list, p)
		}
	}
	return list
}

func (w *World) checkLines(report func(string, ...any), text func(string, string, int)) {
	if len(w.lines) == 0 {
		report("there are no lines for resting and strolling")
	}
	names, last := map[string]bool{}, map[string]line{}
	for _, l := range w.lines {
		where := "line of " + l.passage()
		text(where, l.Text, mostText)
		id, cell, _ := strings.Cut(l.Cell, "/")
		if island := w.Island(id); island == nil || island.Cell(cell) == nil || !island.Cell(cell).Visitors {
			report("%s: nobody can be in %q", where, l.Cell)
		}
		if l.Action != Rest && l.Action != Stroll {
			report("%s: the action is %s or %s", where, Rest, Stroll)
		}
		if periods := l.Conditions.Periods; len(periods) == 0 || slices.ContainsFunc(periods, func(p string) bool { return p != Day && p != Dusk && p != Night }) {
			report("%s: periods are %s, %s or %s", where, Day, Dusk, Night)
		}
		if after := l.Conditions.After; after != "" && !slices.ContainsFunc(w.Ambient, func(a Ambient) bool { return a.ID == after }) {
			report("%s: there is no ambient %q", where, after)
		}
		if l.NeedsArt != (l.ArtNote != "") {
			report("%s: a line that needs art has a note about it, any other none", where)
		}
		names[l.passage()] = true
		if l.Sequence == "" {
			if l.Order != 0 {
				report("%s: only a sequence has an order", where)
			}
			continue
		}
		before, begun := last[l.Sequence]
		if l.Order != before.Order+1 {
			report("%s: after %d comes %d, not %d", where, before.Order, before.Order+1, l.Order)
		}
		if l.Action == Stroll || begun && (l.Cell != before.Cell || l.Action != before.Action || l.NeedsArt != before.NeedsArt ||
			l.Conditions.After != before.Conditions.After || !slices.Equal(l.Conditions.Periods, before.Conditions.Periods)) {
			report("%s: a sequence is for resting and has the same cell, conditions and art in every line", where)
		}
		last[l.Sequence] = l
	}
	for name := range Drawn {
		if !names[name] {
			report("drawn: there is no passage %q", name)
		}
	}
}
