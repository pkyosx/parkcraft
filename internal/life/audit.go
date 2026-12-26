package life

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

var (
	ErrNoEntry = errors.New("no such entry")
	ErrUndone  = errors.New("undone before")
	ErrCannot  = errors.New("cannot be undone")
)

// Sum is what happened to the coins on a day.
type Sum struct {
	Day    string `json:"day"`
	Issued int    `json:"issued"`
	Spent  int    `json:"spent"`
	// Held is what everybody has together now.
	Held int `json:"held"`
}

// scan reads the ledger from the newest day to the oldest, each day from its last
// line to its first, until use answers false. It reads files only, so it may run
// while the book is in use: lines are only ever added.
func scan(dir string, use func(*Entry) bool) error {
	files, err := filepath.Glob(filepath.Join(dir, "ledger-*.jsonl"))
	if err != nil {
		return err
	}
	slices.Sort(files)
	for _, file := range slices.Backward(files) {
		data, err := os.ReadFile(file)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		lines := bytes.Split(data[:bytes.LastIndexByte(data, '\n')+1], []byte("\n"))
		for _, line := range slices.Backward(lines) {
			if len(line) == 0 {
				continue
			}
			var e Entry
			if err := json.Unmarshal(line, &e); err != nil {
				return err
			}
			if !use(&e) {
				return nil
			}
		}
	}
	return nil
}

// touches tells whether an entry is about a resident or a thing.
func (e *Entry) touches(id string) bool {
	return e.Who == id ||
		slices.ContainsFunc(e.Coins, func(c Coins) bool { return c.From == id || c.To == id }) ||
		slices.ContainsFunc(e.New, func(i *Item) bool { return i.ID == id || i.At.Who == id }) ||
		slices.ContainsFunc(e.Shifts, func(s Shift) bool {
			return s.Item == id || s.From.Who == id || s.From.To == id || s.To != nil && (s.To.Who == id || s.To.To == id)
		})
}

// Entries lists entries about a resident or a thing, newest first, older than the
// given number; 0 begins with the newest. An empty ID means all.
func (b *Book) Entries(id string, before, most int) ([]Entry, error) {
	list := []Entry{}
	err := scan(b.dir, func(e *Entry) bool {
		if (before == 0 || e.N < before) && (id == "" || e.touches(id)) {
			list = append(list, *e)
		}
		return len(list) < most
	})
	return list, err
}

// Undone tells which of the entries were undone, by number.
func (b *Book) Undone() (map[int]bool, error) {
	undone := map[int]bool{}
	err := scan(b.dir, func(e *Entry) bool {
		if e.Undoes > 0 {
			undone[e.Undoes] = true
		}
		return true
	})
	return undone, err
}

// Day adds up the coins that came from the park and went back to it.
func (b *Book) Day(day string) (Sum, error) {
	sum := Sum{Day: day, Held: -b.Coins(Park)}
	err := scan(b.dir, func(e *Entry) bool {
		if e.Day == day {
			for _, c := range e.Coins {
				switch Park {
				case c.From:
					sum.Issued += c.Amount
				case c.To:
					sum.Spent += c.Amount
				}
			}
		}
		return e.Day >= day
	})
	return sum, err
}

// look is scan, but it also finds what a book without a dir remembers.
func (b *Book) look(use func(*Entry) bool) error {
	if b.dir != "" {
		return scan(b.dir, use)
	}
	for _, e := range slices.Backward(b.unkept) {
		if !use(e) {
			break
		}
	}
	return nil
}

// find answers an entry that was not undone yet.
func (b *Book) find(n int) (*Entry, error) {
	if n <= 0 {
		return nil, ErrNoEntry
	}
	var found *Entry
	undone := false
	err := b.look(func(e *Entry) bool {
		if e.Undoes == n {
			undone = true
			return false
		}
		if e.N == n {
			found = e
		}
		return e.N > n
	})
	switch {
	case err != nil:
		return nil, err
	case undone:
		return nil, ErrUndone
	case found == nil:
		return nil, ErrNoEntry
	}
	return found, nil
}

func (e *Entry) coinsBack() []Coins {
	var back []Coins
	for _, c := range e.Coins {
		back = append(back, Coins{c.To, c.From, c.Amount})
	}
	return back
}

// Undo writes the opposite of an entry, once. If a thing or the coins are not where
// they went any more, nothing changes: nobody ends below zero, and what has gone on
// to a third one stays there. It answers the number of the new entry.
func (b *Book) Undo(n int, who, why string) (int, error) {
	found, err := b.find(n)
	if err != nil {
		return 0, err
	}
	if found.Undoes > 0 || len(found.Coins)+len(found.Shifts)+len(found.New) == 0 {
		return 0, ErrCannot
	}
	back := &Entry{Why: whyUndo, Who: Park, Undoes: n, Note: who + ": " + why, Coins: found.coinsBack(), Round: found.Round}
	for _, s := range found.Shifts {
		if s.To == nil {
			// It was eaten or sold; there is nothing left to give back.
			return 0, ErrCannot
		}
		back.Shifts = append(back.Shifts, Shift{s.Item, *s.To, &s.From})
	}
	for _, item := range found.New {
		back.Shifts = append(back.Shifts, Shift{item.ID, item.At, nil})
	}
	if err := b.record(back); err != nil {
		return 0, err
	}
	return back.N, nil
}
