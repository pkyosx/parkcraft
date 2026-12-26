package looks

import (
	"maps"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// meaning is what a word stands for: a part, or a noun that takes a colour.
type meaning struct {
	field *Field
	part  string
	weak  bool
}

var (
	nouns   = map[string]meaning{}
	colours = map[string]map[string]string{}
	longest int
)

func plain(text string) string {
	return strings.ToLower(norm.NFKC.String(text))
}

// learn turns the list into a dictionary. Words of colour fields only count next
// to a noun: "藍色" alone could be hair or clothes.
func learn() {
	teach := func(word string) string {
		word = plain(word)
		longest = max(longest, len([]rune(word)))
		return word
	}
	colour := func(word, field, part string) {
		word = teach(word)
		if colours[word] == nil {
			colours[word] = map[string]string{}
		}
		if colours[word][field] == "" {
			colours[word][field] = part
		}
	}
	for i := range fields {
		f := &fields[i]
		if f.Given {
			continue
		}
		for _, anchor := range f.Anchors {
			if word := teach(anchor); nouns[word].field == nil {
				nouns[word] = meaning{field: f}
			}
		}
		for _, p := range f.Parts {
			for _, word := range append([]string{p.Name}, p.Words...) {
				if p.Given || p.ID == none && word == p.Name && f.ID != "hair" {
					continue
				}
				if strings.HasSuffix(f.ID, "_color") {
					colour(word, f.ID, p.ID)
				} else {
					nouns[teach(word)] = meaning{f, p.ID, slices.Contains(f.Weak, word)}
				}
			}
			for _, word := range p.Fur {
				colour(word, f.ID, p.ID)
			}
		}
	}
}

// takes tells which field a colour next to a noun is about.
func (m meaning) takes() string {
	switch m.field.ID {
	case "hair", "hair_color":
		return "hair_color"
	case "top", "top_color":
		return "top_color"
	case "bottom", "bottom_color":
		return "bottom_color"
	case "kind", "skin":
		return "skin"
	}
	return ""
}

type token struct {
	from, to int
	noun     *meaning
	colour   map[string]string
	used     bool
	// spent is set once the colour belongs to a noun.
	spent bool
}

var (
	refusals = []string{"沒有", "没有", "不戴", "不要", "不穿", "不想", "不是", "不", "沒", "no-", "without-", "not-"}
	// fillers carry no wish of their own.
	fillers = []string{"我", "是", "想要", "想", "要", "一位", "一個", "一隻", "一頂", "一件", "一副", "一條", "一雙", "一頭", "一點", "有點", "有", "的", "戴著", "戴", "穿著", "穿", "帶著", "帶", "留著", "留", "拿著", "拿", "背著", "背", "圍著", "掛著", "綁著", "綁", "別著", "著", "和", "跟", "與", "還有", "還", "以及", "曬成", "曬得", "像", "一樣", "脖子", "耳邊", "別", "一朵", "又", "很", "非常", "個", "了", "色", "請", "幫我", "做成", "捏成", "看起來", "眼睛", "臉上", "臉", "頭上", "樣子", "a", "an", "the", "with", "and", "i", "am", "is", "wearing", "wears", "has", "who", "in", "of", "eyes", "my"}
)

func boundary(runes []rune, from, to int) bool {
	latin := func(at int) bool { return at >= 0 && at < len(runes) && runes[at] < 128 && unicode.IsLetter(runes[at]) }
	return !(latin(from) && latin(from-1)) && !(latin(to-1) && latin(to))
}

func split(runes []rune) []token {
	var tokens []token
	for at := 0; at < len(runes); {
		found := false
		for size := min(longest, len(runes)-at); size > 0 && !found; size-- {
			word := string(runes[at : at+size])
			noun, isNoun := nouns[word]
			colour := colours[word]
			if !isNoun && colour == nil || !boundary(runes, at, at+size) {
				continue
			}
			t := token{from: at, to: at + size, colour: colour}
			if isNoun {
				t.noun = &noun
			}
			tokens, found = append(tokens, t), true
			at += size
		}
		if !found {
			at++
		}
	}
	return tokens
}

// Read finds parts in a description and puts them into the look. It answers which
// pieces of the text it could not use. Those are for whoever wrote them only.
func (l Look) Read(text string) []string {
	left, _ := l.read(text)
	return left
}

// read also tells which fields the text was about.
func (l Look) read(text string) ([]string, map[string]bool) {
	runes := []rune(strings.ReplaceAll(plain(text), " ", "-"))
	tokens := split(runes)
	coloured := map[string]bool{}
	between := func(a, b token, allowed string) bool {
		for _, r := range runes[a.to:b.from] {
			if !strings.ContainsRune(allowed, r) {
				return false
			}
		}
		return true
	}
	bind := func(c, n *token) bool {
		if n.noun == nil || c.spent {
			return false
		}
		part := c.colour[n.noun.takes()]
		if part == "" {
			return false
		}
		l.set(byID[n.noun.takes()], part)
		coloured[n.noun.takes()] = true
		c.used, c.spent = true, true
		return true
	}
	refused := func(t token) bool {
		return slices.ContainsFunc(refusals, func(word string) bool { return strings.HasSuffix(string(runes[:t.from]), word) })
	}
	for i := range tokens {
		c := &tokens[i]
		if c.colour == nil || c.spent {
			continue
		}
		if i+1 < len(tokens) && between(*c, tokens[i+1], "的色-") && bind(c, &tokens[i+1]) {
			continue
		}
		if i > 0 && between(tokens[i-1], *c, "是為呈的:-") {
			bind(c, &tokens[i-1])
		}
	}
	strong := map[string]bool{}
	seen := map[string]bool{}
	marks := []string{}
	for i := range tokens {
		t := &tokens[i]
		if t.noun == nil || t.noun.part == "" || t.spent {
			continue
		}
		f, part := t.noun.field, t.noun.part
		if refused(*t) {
			if f.Many > 0 {
				l[f.ID] = slices.DeleteFunc(slices.Clone(l[f.ID]), func(id string) bool { return id == part })
				t.used = true
			} else if f.part(none) != nil {
				l.set(f, none)
				t.used, seen[f.ID], strong[f.ID] = true, true, true
			}
			continue
		}
		switch {
		case f.Many > 0:
			if slices.Contains(marks, part) || len(marks) < f.Many {
				if !slices.Contains(marks, part) {
					marks = append(marks, part)
				}
				l.set(f, marks...)
				t.used = true
			}
		case l.one(f.ID) == part && seen[f.ID]:
			t.used = true
		case !seen[f.ID] || !strong[f.ID] && !t.noun.weak:
			l.set(f, part)
			t.used, seen[f.ID], strong[f.ID] = true, true, !t.noun.weak
		case t.noun.weak:
			t.used = true
		}
	}
	maps.Copy(seen, coloured)
	return unused(runes, tokens), seen
}

// unused lists what is left of a text, without what carries no wish.
func unused(runes []rune, tokens []token) []string {
	left := slices.Clone(runes)
	for _, t := range tokens {
		if t.used || t.noun != nil && t.noun.part == "" {
			for at := t.from; at < t.to; at++ {
				left[at] = '|'
			}
		}
	}
	var pieces []string
	for _, piece := range strings.FieldsFunc(string(left), func(r rune) bool {
		return r == '|' || r != '-' && (unicode.IsPunct(r) || unicode.IsSpace(r) || unicode.IsSymbol(r))
	}) {
		piece = strings.Trim(piece, "-")
		for trimmed := true; trimmed; {
			trimmed = false
			for _, filler := range append(fillers, refusals...) {
				filler = strings.Trim(filler, "-")
				start, end := strings.TrimPrefix(piece, filler), strings.TrimSuffix(piece, filler)
				latin := filler[0] < 128
				if start != piece && (!latin || start == "" || start[0] == '-') {
					piece, trimmed = strings.Trim(start, "-"), true
				} else if end != piece && (!latin || end == "" || end[len(end)-1] == '-') {
					piece, trimmed = strings.Trim(end, "-"), true
				}
			}
		}
		// A long piece is a sentence and not a word: its start is enough to find it.
		if piece = clip(strings.ReplaceAll(piece, "-", " "), 8); piece != "" && !slices.Contains(pieces, piece) {
			pieces = append(pieces, piece)
		}
	}
	return pieces[:min(len(pieces), 5)]
}
