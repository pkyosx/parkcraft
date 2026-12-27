package main

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/world"
)

// The page shows people what an AI reads about a place. Both are held to one file; WORDS=write makes it again from what the server says.
func TestDescribeWords(t *testing.T) {
	const file = "../show/src/world/tests/words.json"
	p := shore(t)
	p.visit(t, "one")("look", nil, "")
	i := p.arena.isles
	noon := time.Date(2026, 6, 1, 4, 0, 0, 0, time.UTC)
	if sky := world.Sky(noon); sky != "day" {
		t.Fatal(sky)
	}
	// What changes meanwhile: free seats, and a board that is not open yet.
	states := regexp.MustCompile(`（[^）]*位子）|（還沒開放，[^）]*）`)
	// People read only of the islands that a boat goes to now.
	shut := regexp.MustCompile(`、[^、（]+（(還沒開放|暫時休息，不能去)）`)
	said := map[string][]string{}
	for _, island := range i.world.Islands {
		if i.closed(island.ID) != "" {
			continue
		}
		for _, cell := range island.Cells {
			if !cell.Visitors {
				continue
			}
			p.put("one", Spot{island.ID, 1, cell.ID})
			i.mu.Lock()
			lines := strings.Split(i.describe(p.resident("one"), nil, noon), "\n")
			i.mu.Unlock()
			_, scenery, _ := strings.Cut(lines[0], "。")
			words := []string{scenery}
			for _, line := range lines[1:] {
				if strings.HasPrefix(line, "你") {
					break
				}
				line = shut.ReplaceAllString(line, "")
				words = append(words, states.ReplaceAllString(line, ""))
			}
			said[island.ID+"/"+cell.ID] = words
		}
	}
	if os.Getenv("WORDS") == "write" {
		data, _ := json.MarshalIndent(said, "", " ")
		if err := os.WriteFile(file, append(data, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var want map[string][]string
	if err := json.Unmarshal(data, &want); err != nil {
		t.Fatal(err)
	}
	if len(want) != len(said) {
		t.Error(len(said), "places, not", len(want))
	}
	for at, words := range said {
		if strings.Join(words, "\n") != strings.Join(want[at], "\n") {
			t.Errorf("%s: %q, not %q; run with WORDS=write and look at what the page says", at, words, want[at])
		}
	}
}
