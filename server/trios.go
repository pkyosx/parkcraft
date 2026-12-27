package main

import (
	"errors"
	"io/fs"
	"log"
	"slices"
	"sync"
	"time"
)

// Trio is who did each of three parts in the same night. While fewer than three are
// needed, somebody can be in it more than once.
type Trio struct {
	IDs [3]string `json:"ids"`
	At  time.Time `json:"at"`
}

// partDone is somebody who did a part and has no two others yet.
type partDone struct {
	ID      string `json:"id"`
	Outside bool   `json:"outside,omitempty"`
}

type trioBook struct {
	Done []Trio `json:"done"`
	// Void is when the console took back what had been completed until then.
	Void time.Time `json:"void"`
	// Night is when the night began that Parts is about.
	Night time.Time     `json:"night"`
	Parts [3][]partDone `json:"parts"`
	// Lit tells which parts somebody did in that night, whoever they completed a trio with.
	Lit [3]bool `json:"lit"`
	// Ended is when it was completed without anybody.
	Ended time.Time `json:"ended"`
}

// mostInPart is how many are remembered for each part of a night.
const mostInPart = 50

// mostOfSource is how many of those may share a network, so that one cannot fill a part.
const mostOfSource = 3

var errTriosLost = errors.New("the trios cannot be read")

// trios remembers who completed the three parts together. The lock is taken last.
type trios struct {
	store *store
	// open tells whether a trio can be completed now.
	open func() bool
	// barred tells who does not count, even if they did their part before.
	barred func(id string) bool
	// networks tells from where each of those from outside has called. Of two that share
	// one, only one is in a trio.
	networks func(ids []string) map[string][]string

	mu     sync.Mutex
	book   trioBook
	broken bool
}

func newTrios(s *store) *trios {
	t := &trios{store: s, open: func() bool { return true }, barred: func(string) bool { return false }, networks: func([]string) map[string][]string { return nil }}
	if err := s.read(&t.book, "trios"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Printf("nobody completes the three parts, what was saved cannot be read: %v", err)
		t.broken = true
	}
	return t
}

// finished lists all trios, the oldest first. They are saved before they are listed, and
// never change afterwards, but the console can take all of them back. Nobody is in two.
func (t *trios) finished() []Trio {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.book.valid()
}

func (b *trioBook) valid() []Trio {
	n := slices.IndexFunc(b.Done, func(done Trio) bool { return done.At.After(b.Void) })
	if n < 0 {
		return nil
	}
	return slices.Clone(b.Done[n:])
}

// complete tells whether the night has ended well, by a trio or by itself.
func (t *trios) complete() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return !t.book.Ended.IsZero() || len(t.book.valid()) > 0
}

// end completes the night without anybody, once. What was taken back after it was due
// stays so.
func (t *trios) end(due, now time.Time) (bool, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.broken || !t.open() || !t.book.Ended.IsZero() || len(t.book.valid()) > 0 || t.book.Void.After(due) {
		return false, nil
	}
	next := t.book
	next.Ended = now.UTC()
	if err := t.store.save(next, "trios"); err != nil {
		return false, err
	}
	t.book = next
	return true, nil
}

// recount completes a trio of those who did their parts before, once fewer are needed.
func (t *trios) recount(needed int, night, now time.Time) (bool, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.broken || !t.open() || !t.book.Night.Equal(night) {
		return false, nil
	}
	next := t.book
	trio := next.add(t.match(&next, needed), now)
	if trio == nil {
		return false, nil
	}
	if err := t.store.save(next, "trios"); err != nil {
		return false, err
	}
	t.book = next
	return true, nil
}

// add lists a trio, unless it is nil. Its three do not count for another.
func (b *trioBook) add(trio *Trio, now time.Time) *Trio {
	if trio == nil {
		return nil
	}
	trio.At = now.UTC()
	b.Done = append(slices.Clone(b.Done), *trio)
	for n, list := range b.Parts {
		b.Parts[n] = slices.DeleteFunc(slices.Clone(list), func(one partDone) bool { return slices.Contains(trio.IDs[:], one.ID) })
	}
	return trio
}

// undo takes back what was completed, and what was done tonight. It stays on file.
func (t *trios) undo(now time.Time) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.broken {
		return errTriosLost
	}
	next := trioBook{Done: t.book.Done, Void: now.UTC()}
	if err := t.store.save(next, "trios"); err != nil {
		return err
	}
	t.book = next
	return nil
}

// partNews is what came of doing a part.
type partNews struct {
	// First is set for the first one of the night who did it, New for everybody who had not.
	First, New bool
	Trio       *Trio
	// Again is set for somebody who has done another part tonight and waits for others.
	Again bool
	// Missing is the first part that nobody has done tonight, or -1.
	Missing int
}

// did notes that somebody did a part in the night that began then, and completes a trio
// once enough different ones have done all parts. The caller leaves out those who may not
// take part at all.
func (t *trios) did(part int, id string, outside bool, needed int, night, now time.Time) (partNews, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.broken {
		return partNews{}, errTriosLost
	}
	next := trioBook{Done: slices.Clone(t.book.Done), Void: t.book.Void, Ended: t.book.Ended, Night: night.UTC()}
	if t.book.Night.Equal(night) {
		next.Lit = t.book.Lit
		for n := range next.Parts {
			next.Parts[n] = slices.Clone(t.book.Parts[n])
		}
	}
	has := func(n int) bool {
		return slices.ContainsFunc(next.Parts[n], func(one partDone) bool { return one.ID == id })
	}
	counts := !has(part) && t.room(next.Parts[part], partDone{id, outside}) &&
		!slices.ContainsFunc(next.valid(), func(done Trio) bool { return slices.Contains(done.IDs[:], id) })
	news := partNews{First: !next.Lit[part], New: counts}
	next.Lit[part] = true
	if counts {
		next.Parts[part] = append(next.Parts[part], partDone{id, outside})
		if t.open() {
			news.Trio = next.add(t.match(&next, needed), now)
		}
	}
	for n := range next.Parts {
		news.Again = news.Again || n != part && has(n)
	}
	news.Missing = slices.Index(next.Lit[:], false)
	if !counts && !news.First {
		return news, nil
	}
	if err := t.store.save(next, "trios"); err != nil {
		return partNews{}, err
	}
	t.book = next
	return news, nil
}

// room tells whether somebody can be added to those who did a part. The barred take no place.
func (t *trios) room(list []partDone, one partDone) bool {
	var strangers []string
	others := slices.DeleteFunc(slices.Clone(list), func(other partDone) bool { return t.barred(other.ID) })
	for _, other := range append(others[:len(others):len(others)], one) {
		if other.Outside {
			strangers = append(strangers, other.ID)
		}
	}
	from, same := t.networks(strangers), 0
	for _, other := range others {
		if one.Outside && other.Outside && share(from, one.ID, other.ID) {
			same++
		}
	}
	return len(others) < mostInPart && same < mostOfSource
}

func share(from map[string][]string, a, b string) bool {
	return slices.ContainsFunc(from[a], func(network string) bool { return slices.Contains(from[b], network) })
}

// lit tells whether somebody did a part in the night that began then.
func (t *trios) lit(part int, night time.Time) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.book.Night.Equal(night) && t.book.Lit[part]
}

// match finds who did the three parts, at least as many different ones as needed, and those
// who came first for the first part before others.
func (t *trios) match(b *trioBook, needed int) *Trio {
	var parts [3][]partDone
	var strangers []string
	for n, list := range b.Parts {
		for _, one := range list {
			if t.barred(one.ID) {
				continue
			}
			if parts[n] = append(parts[n], one); one.Outside {
				strangers = append(strangers, one.ID)
			}
		}
	}
	from := t.networks(strangers)
	apart := func(a, b partDone) bool {
		return a.ID != b.ID && !(a.Outside && b.Outside && share(from, a.ID, b.ID))
	}
	for _, first := range parts[0] {
		for _, second := range parts[1] {
			for _, third := range parts[2] {
				a, b, c := apart(first, second), apart(first, third), apart(second, third)
				if needed == 1 || needed == 2 && (a || b || c) || a && b && c {
					return &Trio{IDs: [3]string{first.ID, second.ID, third.ID}}
				}
			}
		}
	}
	return nil
}
