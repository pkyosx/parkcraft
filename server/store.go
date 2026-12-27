package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"ai-resort/internal/spec"
)

// store keeps one JSON file per item. A nil store keeps nothing.
type store struct {
	dir string
	// broken lists files that could not be loaded. They are never overwritten.
	broken map[string]bool
}

func (s *store) save(value any, path ...string) error {
	if s == nil {
		return nil
	}
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	target := filepath.Join(append([]string{s.dir}, path...)...) + ".json"
	if s.broken[target] {
		return fmt.Errorf("%s cannot be read; repair or remove it first", target)
	}
	return replaceFile(target, data)
}

// replaceFile puts data in the place of a file in one step.
func replaceFile(target string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return err
	}
	draft, err := os.CreateTemp(filepath.Dir(target), ".draft-*")
	if err != nil {
		return err
	}
	_, err = draft.Write(data)
	err = errors.Join(err, draft.Sync(), draft.Close())
	if err == nil {
		err = os.Rename(draft.Name(), target)
	}
	if err != nil {
		_ = os.Remove(draft.Name())
	}
	return err
}

func (s *store) read(value any, path ...string) error {
	if s == nil {
		return fs.ErrNotExist
	}
	data, err := os.ReadFile(filepath.Join(append([]string{s.dir}, path...)...) + ".json")
	if err != nil {
		return err
	}
	return json.Unmarshal(data, value)
}

// stamp changes whenever the file does.
func (s *store) stamp(path ...string) string {
	info, err := os.Stat(filepath.Join(append([]string{s.dir}, path...)...) + ".json")
	if err != nil {
		return ""
	}
	return fmt.Sprint(info.Size(), info.ModTime().UnixNano())
}

func (s *store) remove(path ...string) {
	if s != nil {
		if err := os.Remove(filepath.Join(append([]string{s.dir}, path...)...) + ".json"); err != nil {
			log.Printf("not removed: %v", err)
		}
	}
}

// each passes every stored file that fits the pattern to use, in name order. A
// file that cannot be used is reported in the log and left out.
func (s *store) each(pattern string, use func(name string, data []byte) error) {
	if s == nil {
		return
	}
	files, _ := filepath.Glob(filepath.Join(s.dir, pattern+".json"))
	slices.Sort(files)
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err == nil {
			err = use(strings.TrimSuffix(filepath.Base(file), ".json"), data)
		}
		if err != nil {
			log.Printf("skipped %s: %v", file, err)
			if s.broken == nil {
				s.broken = map[string]bool{}
			}
			s.broken[file] = true
		}
	}
}

type storedGame struct {
	Release
	Rules json.RawMessage `json:"rules"`
	Spec  *spec.Spec      `json:"spec"`
}

// load brings back published games and finished matches.
func (r *Resort) load(s *store) {
	r.store = s
	s.each("games/*", func(_ string, data []byte) error {
		var item storedGame
		if err := json.Unmarshal(data, &item); err != nil {
			return err
		}
		rules, err := kindOf(item.Kind).rules(item.Rules)
		if err != nil {
			return err
		}
		game := item.Release
		game.Rules, game.Spec = rules, item.Spec
		if _, taken := r.games[game.ID]; taken {
			return fmt.Errorf("game %s conflicts with a built-in game", game.ID)
		}
		if game.Spec != nil {
			if err := game.Spec.Prepare(); err != nil {
				return err
			}
		}
		r.games[game.ID] = game
		return nil
	})
	s.each("matches/*", func(_ string, data []byte) error {
		id, match, err := finishedMatch(data, r.games)
		if err != nil {
			return err
		}
		r.matches[id], r.saved[id] = match, true
		return nil
	})
}

// persist writes matches that finished since the last call.
func (r *Resort) persist() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.store == nil {
		return nil
	}
	var failures []error
	for id, match := range r.matches {
		if r.saved[id] || !match.done() {
			continue
		}
		if err := r.store.save(match.replay(), "matches", id); err != nil {
			failures = append(failures, err)
			continue
		}
		r.saved[id] = true
	}
	return errors.Join(failures...)
}
