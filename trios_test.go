package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTriosDid(t *testing.T) {
	night := time.Date(2026, 12, 24, 11, 0, 0, 0, time.UTC)
	// X and Y have one network in common, and so have Y and Z.
	networks := func([]string) map[string][]string {
		return map[string][]string{"X": {"1"}, "Y": {"1", "2"}, "Z": {"2"}, "A": {"3"}, "B": {"4"}, "C": {"5"}}
	}
	for name, c := range map[string]struct {
		does string
		want string
	}{
		"three in any order":                {"2c 0a 1b", "a b c"},
		"one does everything":               {"0a 1a 2a", ""},
		"two do everything":                 {"0a 1a 2b 0b 1b 2a", ""},
		"whoever did two is used for one":   {"0a 1a 2a 1b 2c", "a b c"},
		"the same part twice":               {"0a 0a 1b", ""},
		"others wait for the next":          {"0a 0d 1b 2c 1e 2f", "a b c, d e f"},
		"nobody is in two":                  {"0a 1b 2c 0a 1d 2e", "a b c"},
		"the next night begins anew":        {"0a 1b | 2c 0d 1e", "d e c"},
		"three from outside":                {"0A 1B 2C", "A B C"},
		"two of the same people":            {"0X 1Y 2a", ""},
		"called from another network since": {"0X 1Z 2Y 2b", "X Z b"},
		"one of the same people":            {"0X 1Y 2a 1b", "X b a"},
		"two are enough":                    {"n2 0a 1a 2b", "a a b"},
		"one is not enough for two":         {"n2 0a 1a 2a", ""},
		"the same people are one":           {"n2 0X 1Y 2X", ""},
		"two of three are the same people":  {"n2 0X 1Y 2a", "X Y a"},
		"one is enough":                     {"n1 0a 1a 2a", "a a a"},
		"all parts are needed":              {"n1 0a 1a 0b", ""},
		"fewer are needed later":            {"0a 1a 2b n2", "a a b"},
		"still too few":                     {"0a 1a 2a n2", ""},
		"even fewer":                        {"0a 1a 2a n2 n1", "a a a"},
		"not of the night before":           {"0a 1a 2a | n1", ""},
	} {
		t.Run(name, func(t *testing.T) {
			files := &store{dir: t.TempDir()}
			book := newTrios(files)
			book.networks = networks
			at, answered, needed := night, 0, 3
			for _, one := range strings.Fields(c.does) {
				if one == "|" {
					at = at.Add(24 * time.Hour)
					continue
				}
				if one[0] == 'n' {
					needed = int(one[1] - '0')
					done, err := book.recount(needed, at, at.Add(time.Hour))
					if err != nil {
						t.Fatal(err)
					}
					if done {
						answered++
					}
					continue
				}
				news, err := book.did(int(one[0]-'0'), one[1:], one[1:] == strings.ToUpper(one[1:]), needed, at, at.Add(time.Hour))
				if err != nil {
					t.Fatal(err)
				}
				if news.Trio != nil {
					answered++
				}
				book = newTrios(files)
				book.networks = networks
			}
			var list []string
			for _, trio := range book.finished() {
				list = append(list, strings.Join(trio.IDs[:], " "))
				if trio.At.IsZero() {
					t.Error("a trio has no time")
				}
			}
			if got := strings.Join(list, ", "); got != c.want || answered != len(list) {
				t.Errorf("%q, answered %d times, not %q", got, answered, c.want)
			}
		})
	}
}

func TestTriosLit(t *testing.T) {
	night := time.Date(2026, 12, 24, 11, 0, 0, 0, time.UTC)
	files := &store{dir: t.TempDir()}
	book := newTrios(files)
	lit := func(when string, night time.Time, want [3]bool) {
		t.Helper()
		for _, b := range []*trios{book, newTrios(files)} {
			if got := [3]bool{b.lit(0, night), b.lit(1, night), b.lit(2, night)}; got != want {
				t.Error(when, got)
			}
		}
	}
	did := func(part int, id string, outside bool, night time.Time) {
		t.Helper()
		if _, err := book.did(part, id, outside, 3, night, night); err != nil {
			t.Fatal(err)
		}
	}
	did(0, "a", false, night)
	did(1, "b", false, night)
	lit("two parts", night, [3]bool{true, true, false})
	did(2, "c", false, night)
	lit("a trio", night, [3]bool{true, true, true})
	next := night.Add(24 * time.Hour)
	lit("the next night", next, [3]bool{})
	did(1, "a", false, next)
	lit("one of the trio again", next, [3]bool{false, true, false})
	if n := len(book.finished()); n != 1 {
		t.Error(n, "trios")
	}
}

func TestTriosDidNews(t *testing.T) {
	night := time.Date(2026, 12, 24, 11, 0, 0, 0, time.UTC)
	book := newTrios(&store{dir: t.TempDir()})
	jailed := ""
	book.barred = func(id string) bool { return id == jailed }
	for _, c := range []struct {
		part         int
		id, jailed   string
		first, again bool
		missing      int
		trio         bool
	}{
		{1, "a", "", true, false, 0, false},
		{1, "b", "", false, false, 0, false},
		{0, "a", "", true, true, 2, false},
		{0, "a", "", false, true, 2, false},
		{2, "c", "b", true, false, -1, false},
		{2, "d", "", false, false, -1, true},
		{0, "d", "", false, true, -1, false},
	} {
		jailed = c.jailed
		news, err := book.did(c.part, c.id, false, 3, night, night)
		if err != nil {
			t.Fatal(err)
		}
		if news.First != c.first || news.Again != c.again || news.Missing != c.missing || (news.Trio != nil) != c.trio {
			t.Errorf("%s does part %d: %+v", c.id, c.part, news)
		}
	}
}

func TestTriosRoom(t *testing.T) {
	for name, c := range map[string]struct {
		outside bool
		barred  bool
		network func(id string) string
		want    int
	}{
		"of one network":    {true, false, func(string) string { return "1" }, mostOfSource},
		"of many networks":  {true, false, func(id string) string { return id }, mostInPart},
		"of the park":       {false, false, func(string) string { return "1" }, mostInPart},
		"nobody who counts": {true, true, func(id string) string { return id }, mostInPart + 10},
	} {
		book, night := newTrios(&store{dir: t.TempDir()}), time.Date(2026, 12, 25, 6, 0, 0, 0, time.UTC)
		book.barred = func(id string) bool { return c.barred && strings.HasPrefix(id, "x") }
		book.networks = func(ids []string) map[string][]string {
			from := map[string][]string{}
			for _, id := range ids {
				from[id] = []string{c.network(id)}
			}
			return from
		}
		counted := 0
		for n := range mostInPart + 10 {
			news, err := book.did(0, fmt.Sprint("x", n), c.outside, 3, night, night)
			if err != nil {
				t.Fatal(err)
			}
			if news.New {
				counted++
			}
		}
		if counted != c.want {
			t.Errorf("%s: %d were counted", name, counted)
		}
		if news, err := book.did(0, "late", false, 3, night, night); err != nil || news.New != (c.want != mostInPart) {
			t.Errorf("%s: somebody else is counted: %v, %v", name, news.New, err)
		}
	}
}

func TestTriosUndo(t *testing.T) {
	night := time.Date(2026, 12, 24, 11, 0, 0, 0, time.UTC)
	files := &store{dir: t.TempDir()}
	book := newTrios(files)
	all := func(at time.Time) {
		t.Helper()
		for part, id := range []string{"a", "b", "c"} {
			if _, err := book.did(part, id, false, 3, night, at); err != nil {
				t.Fatal(err)
			}
		}
	}
	all(night)
	if err := book.undo(night.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	book = newTrios(files)
	if len(book.finished()) != 0 || book.lit(0, night) || len(book.book.Done) != 1 {
		t.Error("after taking it back:", text(book.book))
	}
	book.open = func() bool { return false }
	all(night.Add(2 * time.Minute))
	if len(book.finished()) != 0 {
		t.Error("completed while it is closed")
	}
	book.open = func() bool { return true }
	if err := book.undo(night.Add(3 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	all(night.Add(4 * time.Minute))
	if len(book.finished()) != 1 {
		t.Error("the same three cannot do it again")
	}
}

func TestTriosDidUnsaved(t *testing.T) {
	dir, night := t.TempDir(), time.Date(2026, 12, 24, 11, 0, 0, 0, time.UTC)
	book := newTrios(&store{dir: dir})
	for part, id := range []string{"a", "b"} {
		if _, err := book.did(part, id, false, 3, night, night); err != nil {
			t.Fatal(err)
		}
	}
	kept := book.store.dir
	book.store.dir = filepath.Join(dir, "trios.json")
	if trio, err := book.did(2, "c", false, 3, night, night); err == nil || trio.Trio != nil || len(book.finished()) != 0 {
		t.Error("listed without being saved:", trio, err)
	}
	book.store.dir = kept
	if trio, err := book.did(2, "c", false, 3, night, night); err != nil || trio.Trio == nil {
		t.Error("it does not work afterwards:", trio, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "trios.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := newTrios(&store{dir: dir}).did(0, "d", false, 3, night, night); err == nil {
		t.Error("a broken file is written over")
	}
	if n := len(book.finished()); n != 1 {
		t.Error(fmt.Sprint(n, " trios"))
	}
}

func TestTriosEnd(t *testing.T) {
	files, due := &store{dir: t.TempDir()}, time.Date(2026, 12, 25, 7, 20, 0, 0, time.UTC)
	book := newTrios(files)
	end := func(when string, want, complete bool) {
		t.Helper()
		if done, err := book.end(due, due.Add(time.Minute)); err != nil || done != want {
			t.Error(when, "ends:", done, err)
		}
		if book.complete() != complete || len(book.finished()) != 0 {
			t.Error(when, "complete:", !complete, text(book.finished()))
		}
	}
	undo := func(at time.Time) {
		t.Helper()
		if err := book.undo(at); err != nil {
			t.Fatal(err)
		}
	}
	undo(due.Add(-time.Hour))
	book.open = func() bool { return false }
	end("closed", false, false)
	book.open = func() bool { return true }
	end("due", true, true)
	end("once more", false, true)
	book = newTrios(files)
	end("after a restart", false, true)
	undo(due.Add(time.Hour))
	end("taken back", false, false)
	book = newTrios(&store{dir: t.TempDir()})
	for part, id := range []string{"a", "b", "c"} {
		if _, err := book.did(part, id, false, 3, due, due); err != nil {
			t.Fatal(err)
		}
	}
	if done, err := book.end(due, due); done || err != nil || !book.complete() {
		t.Error("ends after three have done it:", done, err)
	}
}
