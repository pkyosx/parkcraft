// Package looks holds what a resident can look like. The page draws the same
// parts from the same list, so words and picture always tell the same.
package looks

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"log"
	"math/rand/v2"
	"slices"
	"strings"
)

//go:embed looks.json
var list []byte

const none = "none"

type Part struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Say is how the part is told when that is not its name.
	Say   *string  `json:"say"`
	Words []string `json:"words"`
	// Fur holds the colour words that mean this part in front of an animal.
	Fur []string `json:"fur"`
	Hex string   `json:"hex"`
	// Given parts are worn through Wear only, never chosen.
	Given bool `json:"given"`
}

type Field struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Parts []Part `json:"parts"`
	Start string `json:"start"`
	// Many is how many parts can be had at once; 0 means exactly one.
	Many  int  `json:"many"`
	Given bool `json:"given"`
	// Weak words give way to any other word of the field.
	Weak []string `json:"weak"`
	// Anchors are nouns that a colour in front of or behind them belongs to.
	Anchors []string `json:"anchors"`
}

var (
	fields []Field
	byID   = map[string]*Field{}
)

func init() {
	var all struct {
		Fields []Field `json:"fields"`
	}
	if err := json.Unmarshal(list, &all); err != nil {
		log.Fatalf("looks: %v", err)
	}
	fields = all.Fields
	for i := range fields {
		byID[fields[i].ID] = &fields[i]
	}
	learn()
}

func (f *Field) part(id string) *Part {
	at := slices.IndexFunc(f.Parts, func(p Part) bool { return p.ID == id })
	if at < 0 {
		return nil
	}
	return &f.Parts[at]
}

func (p *Part) say() string {
	if p.Say != nil {
		return *p.Say
	}
	return p.Name
}

// Look has the parts of each field. A field without an entry has its start.
type Look map[string][]string

func (l Look) one(field string) string {
	if have := l[field]; len(have) > 0 {
		return have[0]
	}
	return byID[field].Start
}

func (l Look) Clone() Look {
	copied := Look{}
	for field, have := range l {
		copied[field] = slices.Clone(have)
	}
	return copied
}

func (l Look) MarshalJSON() ([]byte, error) {
	out := map[string]any{}
	for i := range fields {
		f := &fields[i]
		if f.Many > 0 {
			out[f.ID] = append([]string{}, l[f.ID]...)
		} else {
			out[f.ID] = l.one(f.ID)
		}
	}
	return json.Marshal(out)
}

// Differences are the parts that are not the start of their field, for the page.
func (l Look) Differences() map[string]any {
	out := map[string]any{}
	for i := range fields {
		f := &fields[i]
		switch {
		case f.ID == "sex":
		case f.Many > 0 && len(l[f.ID]) > 0:
			out[f.ID] = l[f.ID]
		case f.Many == 0 && l.one(f.ID) != f.Start:
			out[f.ID] = l.one(f.ID)
		}
	}
	return out
}

// UnmarshalJSON drops what the list no longer has.
func (l *Look) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*l = Look{}
	for field, value := range raw {
		f := byID[field]
		if f == nil {
			continue
		}
		var ids []string
		if json.Unmarshal(value, &ids) != nil {
			var id string
			if err := json.Unmarshal(value, &id); err != nil {
				return err
			}
			ids = []string{id}
		}
		ids = slices.DeleteFunc(ids, func(id string) bool { return f.part(id) == nil })
		if ids = ids[:min(len(ids), max(1, f.Many))]; len(ids) > 0 {
			(*l)[field] = ids
		}
	}
	return nil
}

// skinTones is how many of the first skins are human ones.
const skinTones = 6

// Default is what somebody looks like who has not chosen yet, always the same
// for the same ID.
func Default(id string) Look {
	sum := fnv.New64a()
	_, _ = sum.Write([]byte(id))
	dice := rand.New(rand.NewPCG(sum.Sum64(), 1))
	look := Look{}
	// Whoever has not chosen gets two extras at most.
	extras := []string{"marks", "hat", "glasses", "neck", "back", "hand"}
	dice.Shuffle(len(extras), func(a, b int) { extras[a], extras[b] = extras[b], extras[a] })
	left := extras[dice.IntN(3):]
	for i := range fields {
		f := &fields[i]
		choices := slices.DeleteFunc(slices.Clone(f.Parts), func(p Part) bool { return p.Given || p.ID == none })
		switch {
		case f.Given, f.ID == "sex", len(choices) == 0:
			continue
		case slices.Contains(left, f.ID):
			continue
		case f.ID == "kind" && dice.IntN(5) < 2:
			// People are more than one kind among six.
			choices = choices[:1]
		case f.ID == "marks":
			// A beard is something to choose, not to be given.
			choices = slices.DeleteFunc(choices, func(p Part) bool { return p.ID == "beard" || p.ID == "moustache" })
		case f.ID == "skin" && look.one("kind") == "person":
			choices = choices[:skinTones]
		case f.ID == "skin":
			choices = choices[skinTones:]
		case f.ID == "bottom_color":
			// Clothes in one colour look like a mistake.
			choices = slices.DeleteFunc(choices, func(p Part) bool { return p.ID == look.one("top_color") })
		}
		look[f.ID] = []string{choices[dice.IntN(len(choices))].ID}
	}
	return look
}

// kept is what a plain person takes over from its default.
var kept = []string{"skin", "hair", "hair_color", "eyes", "top", "top_color", "bottom", "bottom_color", "shoes"}

// Plain is where somebody starts who makes a look: a person with the colours of
// its default, but with nothing on that nobody asked for.
func Plain(id string) Look {
	look, start := Default(id), Look{}
	for _, field := range kept {
		start[field] = look[field]
	}
	if start.furry() {
		delete(start, "skin")
	}
	return start
}

func (l Look) furry() bool {
	return slices.IndexFunc(byID["skin"].Parts, func(p Part) bool { return p.ID == l.one("skin") }) >= skinTones
}

func (l Look) set(f *Field, ids ...string) { l[f.ID] = ids }

const (
	// MostChoices and mostValues are far more than there are fields and parts to have.
	MostChoices  = 40
	mostValues   = 10
	mostProblems = 5
)

// Choose puts chosen parts into a look, each by its ID or name, and answers what
// was not possible.
func (l Look) Choose(choices map[string]any) (problems []string) {
	defer func() { problems = problems[:min(len(problems), mostProblems)] }()
	for id := range choices {
		if f := byID[id]; f == nil || f.Given {
			problems = append(problems, fmt.Sprintf("沒有「%s」這個欄位。", clip(id, 12)))
		}
	}
	slices.Sort(problems)
	for i := range fields {
		f := &fields[i]
		value, sent := choices[f.ID]
		if !sent || f.Given {
			continue
		}
		var asked []string
		switch v := value.(type) {
		case string:
			asked = []string{v}
			if f.Many > 0 {
				asked = strings.FieldsFunc(v, func(r rune) bool { return strings.ContainsRune(",、， ", r) })
			}
		case []any:
			for _, one := range v[:min(len(v), mostValues)] {
				text, _ := one.(string)
				asked = append(asked, text)
			}
		default:
			problems = append(problems, f.Name+"要填文字。")
			continue
		}
		var found []string
		asked = asked[:min(len(asked), mostValues)]
		for _, one := range asked {
			at := slices.IndexFunc(f.Parts, func(p Part) bool {
				return !p.Given && (p.ID == strings.TrimSpace(one) || p.Name == strings.TrimSpace(one))
			})
			switch {
			case f.Many > 0 && (one == none || one == "沒有"):
			case at < 0:
				problems = append(problems, fmt.Sprintf("%s沒有「%s」。", f.Name, clip(one, 12)))
			case !slices.Contains(found, f.Parts[at].ID):
				found = append(found, f.Parts[at].ID)
			}
		}
		if most := max(1, f.Many); len(found) > most {
			problems = append(problems, fmt.Sprintf("%s最多選 %d 樣，多的沒有放上。", f.Name, most))
			found = found[:most]
		}
		if len(found) > 0 || f.Many > 0 && len(asked) == len(found) {
			l.set(f, found...)
		}
	}
	return problems
}

// Change puts a description and then chosen parts into a look. Whoever turns into
// an animal keeps no human hair, and whoever turns into a person no fur, unless it
// asks for some. It also names what a plain person got without being told.
func (l Look) Change(text string, choices map[string]any) (left, problems, untold []string) {
	before := l.one("kind")
	left, seen := l.read(text)
	problems = l.Choose(choices)
	if _, chosen := choices["hair"]; l.one("kind") != before && l.one("kind") != "person" && !seen["hair"] && !chosen {
		l["hair"] = []string{none}
	}
	if _, chosen := choices["skin"]; l.one("kind") != before && l.one("kind") == "person" && !seen["skin"] && !chosen && l.furry() {
		delete(l, "skin")
	}
	for _, field := range kept {
		if _, chosen := choices[field]; !chosen && !seen[field] && !strings.HasSuffix(field, "_color") && l.one(field) != none {
			untold = append(untold, byID[field].Name)
		}
	}
	return left, problems, untold
}

func clip(text string, most int) string {
	if runes := []rune(text); len(runes) > most {
		return string(runes[:most]) + "…"
	}
	return text
}

// With is the look with everything worn over it.
func (l Look) With(worn map[string]string) Look {
	shown := l.Clone()
	for field, part := range worn {
		if f := byID[field]; f != nil && f.part(part) != nil {
			shown[field] = []string{part}
		}
	}
	return shown
}

func (l Look) said(field string) string {
	f := byID[field]
	if p := f.part(l.one(field)); p != nil {
		return p.say()
	}
	return ""
}

func (l Look) clothes() string {
	if l.one("outfit") != none {
		return l.said("outfit")
	}
	top := l.said("top_color") + "的" + l.said("top")
	switch l.one("top") {
	case "dress":
		return top
	case "overalls":
		return l.said("bottom_color") + "的吊帶褲裝，裡面是" + l.said("top_color") + "上衣"
	}
	return top + "和" + l.said("bottom_color") + "的" + l.said("bottom")
}

// noun is what somebody is: 女生, 兔子女生 or 兔子.
func (l Look) noun() string {
	sex := l.said("sex")
	if l.one("kind") == "person" {
		if sex == "" {
			return "人"
		}
		return sex
	}
	return l.said("kind") + sex
}

// skin tells the colour in the way that suits what is covered with it.
func (l Look) skin() string {
	colour := l.said("skin")
	switch l.one("kind") {
	case "person":
		return colour + "的皮膚"
	case "robot":
		return colour + "的外殼"
	}
	return colour + "的毛"
}

func (l Look) hair() string {
	if l.one("hair") == none {
		return l.said("hair")
	}
	return l.said("hair_color") + "的" + l.said("hair")
}

// Text describes everything that the picture shows.
func (l Look) Text() string {
	who := l.noun()
	if build := l.said("build"); build != "" {
		who = build + "的" + who
	}
	parts := []string{who, l.skin(), l.hair(), l.said("eyes"), l.said("mouth")}
	for _, mark := range l["marks"] {
		parts = append(parts, byID["marks"].part(mark).say())
	}
	parts = append(parts, "穿著"+l.clothes()+"，腳上是"+l.said("shoes"))
	for _, field := range []string{"hat", "ear", "glasses", "neck", "back", "hand"} {
		if text := l.said(field); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, "，")
}

// Short is what one notices first, for telling many people apart.
func (l Look) Short() string {
	clothes := l.said("top_color") + l.said("top")
	if l.one("outfit") != none {
		clothes = l.said("outfit")
	}
	parts := []string{l.hair(), "穿" + clothes}
	for _, field := range []string{"hat", "glasses", "back"} {
		if text := l.said(field); text != "" {
			parts = append(parts, text)
			break
		}
	}
	return strings.Join(parts, "、") + "的" + l.noun()
}

// Options is the list to choose from, one line per field.
func Options() string {
	var lines []string
	for i := range fields {
		f := &fields[i]
		if f.Given {
			continue
		}
		var parts []string
		for _, p := range f.Parts {
			if !p.Given {
				parts = append(parts, p.ID+" "+p.Name)
			}
		}
		line := f.ID + " " + f.Name
		if f.Many > 0 {
			line += fmt.Sprintf("（可選 0～%d 樣）", f.Many)
		}
		lines = append(lines, line+"："+strings.Join(parts, "、"))
	}
	return strings.Join(lines, "\n")
}
