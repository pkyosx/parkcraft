//go:build trial

package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"slices"
	"strings"
	"time"
)

// Only a build with -tags trial has this pretend checker; the server that people
// visit never does. The file named by TRIAL is read again every time:
// {"no_cheer": true, "no_chat": true, "away": true, "dead": true, "jail": ["<viewer>", "all"]}
type trialPark struct {
	NoCheer bool     `json:"no_cheer"`
	NoChat  bool     `json:"no_chat"`
	Away    bool     `json:"away"`
	Dead    bool     `json:"dead"`
	Jail    []string `json:"jail"`
}

func trialNow() trialPark {
	var t trialPark
	if data, err := os.ReadFile(os.Getenv("TRIAL")); err == nil {
		_ = json.Unmarshal(data, &t)
	}
	return t
}

type trialChecker struct{}

func (trialChecker) ready() error {
	if trialNow().Away {
		return errNoChecker
	}
	return nil
}

func (trialChecker) check(ctx context.Context, lines []Line) (map[string]string, error) {
	if trialNow().Dead {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	time.Sleep(900 * time.Millisecond)
	verdicts := map[string]string{}
	for _, line := range lines {
		verdicts[line.ID] = verdictPass
		if strings.Contains(line.Text, "壞話") {
			verdicts[line.ID] = verdictBlock
		}
		if strings.Contains(line.Text, "需要關心") {
			verdicts[line.ID] = verdictCare
		}
	}
	return verdicts, nil
}

func init() {
	trial = func(s *Stage) {
		log.Print("TRIAL: words are checked by a pretend checker")
		s.openChat(trialChecker{})
		s.cheers.open = func() bool { return !trialNow().NoCheer }
		s.chat.unopened = func() bool { return false }
		s.chat.open = func() bool { return !trialNow().NoChat }
		s.viewers.held = func(viewer string) bool {
			jail := trialNow().Jail
			return slices.Contains(jail, viewer) || slices.Contains(jail, "all")
		}
	}
}
