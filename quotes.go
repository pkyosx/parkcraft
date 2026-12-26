package main

import (
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// quoteSpan is how far the time that a reporter gives may be off.
const quoteSpan = 15 * time.Minute

// Quote is what the server knows about words that somebody is said to have said. It
// stays inside the server: a reporter only gets to know whether they may be printed.
type Quote struct {
	// Lines are kept with what is printed, for stands. There are none unless it fits.
	Lines         []string
	Fits          bool
	Read, Suspect bool
}

func (q Quote) printable() bool { return q.Fits && q.Read && !q.Suspect }

// quoted looks up what a resident said aloud around a time: a whole line, or whole sentences
// of it in a row. Whether it was read or is a suspect is always about the whole line.
// Whoever said the same more than once must have been in the clear each time.
func (r *Resort) quoted(who, text string, around time.Time) Quote {
	words := quotedWords(text)
	if words == "" {
		return Quote{}
	}
	said := r.arena.isles.talk.find(math.MaxInt, func(u Utterance) bool {
		return u.Kind == saying && u.From == who && hasSentences(quotedWords(u.Text), words)
	})
	var ids []string
	near := false
	for _, u := range said {
		if u.ToPolice {
			// Printing it would tell who has reported somebody.
			return Quote{}
		}
		ids = append(ids, u.ID)
		near = near || u.At.Sub(around).Abs() <= quoteSpan
	}
	if !near {
		return Quote{}
	}
	q := Quote{Read: r.patrols.hasRead(said), Suspect: r.patrols.suspected(ids)}
	if r.citable(who) && !r.arena.isles.talk.removed(ids) {
		q.Fits, q.Lines = true, ids
	}
	return q
}

// stands tells whether something with a quote may still be shown. Ask whenever it is:
// a line can be removed later, and whoever said it can be jailed or blocked.
func (r *Resort) stands(who string, lines []string) bool {
	return len(lines) > 0 && r.citable(who) && !r.arena.isles.talk.removed(lines) && !r.patrols.suspected(lines)
}

func (r *Resort) citable(who string) bool {
	return r.entrants.known(who) && !r.entrants.blocked(who) && !r.cases.held(aiKind, who)
}

// aroundWords is what may stand around a sentence without being part of it.
const aroundWords = " \t\r\n　「」『』“”\""

func quotedWords(text string) string { return strings.Trim(text, aroundWords) }

// hasSentences tells whether words are whole sentences of a line, in a row.
func hasSentences(line, words string) bool {
	const ends = "。！？!?"
	for from := 0; from < len(line); {
		rest := line[from:]
		if strings.HasPrefix(rest, words) {
			after := rest[len(words):]
			last, _ := utf8.DecodeLastRuneInString(words)
			next, _ := utf8.DecodeRuneInString(after)
			if after == "" || strings.ContainsRune(ends, last) && !strings.ContainsRune(ends, next) {
				return true
			}
		}
		stop := strings.IndexAny(rest, ends)
		if stop < 0 {
			return false
		}
		from = len(line) - len(strings.TrimLeft(rest[stop:], ends+aroundWords))
	}
	return false
}

// hasRead tells whether a patrol has read all of the lines.
func (p *patrols) hasRead(lines []Utterance) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return !slices.ContainsFunc(lines, func(u Utterance) bool {
		return u.number() > p.state.Seen[u.Place] || slices.ContainsFunc(p.state.Again, func(a reread) bool { return a.Record == u.ID })
	})
}

// suspected tells whether one of the lines is on the list of what patrols noticed.
func (p *patrols) suspected(lines []string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.ContainsFunc(p.suspects, func(s Suspect) bool {
		return slices.ContainsFunc(s.Records, func(u Utterance) bool { return slices.Contains(lines, u.ID) })
	})
}

// remove remembers for good that a person has taken a line back, by its number alone.
func (b *talkBook) remove(id string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if (Utterance{ID: id}).number() == 0 || slices.Contains(b.gone, id) {
		return nil
	}
	b.gone = append(b.gone, id)
	return b.store.save(b.gone, removedLines)
}

func (b *talkBook) removed(lines []string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return slices.ContainsFunc(lines, func(id string) bool { return slices.Contains(b.gone, id) })
}
