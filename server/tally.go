package main

import (
	"maps"
	"math"
	"slices"

	"ai-resort/internal/avatar"
)

// Standing sums up one script version over a run.
type Standing struct {
	AvatarRef
	Matches int     `json:"matches"`
	Wins    int     `json:"wins"`
	Draws   int     `json:"draws"`
	Losses  int     `json:"losses"`
	WinRate float64 `json:"win_rate"`
	// WinMargin is the 95% margin of WinRate, from the same groups as Margin.
	WinMargin float64 `json:"win_margin"`
	// Average is the mean score: discs in reversi, penalty points or cards left in card games.
	Average float64 `json:"average_score"`
	// Margin is the 95% margin of Average over independent deals or openings.
	Margin      float64 `json:"average_margin"`
	Turns       int     `json:"turns"`
	OverSteps   int     `json:"over_steps"`
	OverMemory  int     `json:"over_memory"`
	Errors      int     `json:"errors"`
	Random      int     `json:"random_turns"`
	Refusals    int     `json:"refusals"`
	MeanSteps   int     `json:"mean_steps"`
	MostSteps   int     `json:"most_steps"`
	MostMemory  int     `json:"most_memory_bytes"`
	scores      byDeal
	won         byDeal
	stepsSpent  int
	scriptTurns int
}

type Pair struct {
	A      string `json:"a"`
	B      string `json:"b"`
	Wins   int    `json:"wins"`
	Draws  int    `json:"draws"`
	Losses int    `json:"losses"`
}

// Difference compares the candidate with the base over matching pairings.
type Difference struct {
	WinRate float64 `json:"win_rate"`
	Average float64 `json:"average_score"`
	Margin  float64 `json:"average_margin"`
	// Changed counts pairings whose scores differ between the versions.
	Changed int `json:"changed_matches"`
	Matches int `json:"matches"`
}

type Result struct {
	Standings  []Standing  `json:"standings"`
	Pairs      []Pair      `json:"pairs,omitempty"`
	Difference *Difference `json:"difference,omitempty"`
	Abandoned  int         `json:"abandoned"`
}

func (run *Run) tally(logs []Log) *Result {
	result := &Result{}
	standing := make([]*Standing, len(run.Avatars))
	var unique []*Standing
	for i, ref := range run.Avatars {
		at := slices.IndexFunc(unique, func(s *Standing) bool { return s.AvatarRef == ref })
		// A compared version that is also an opponent keeps the two roles apart.
		if run.Compare && i >= 2 && at >= 0 && at < 2 {
			at = slices.IndexFunc(unique[2:], func(s *Standing) bool { return s.AvatarRef == ref })
			if at >= 0 {
				at += 2
			}
		}
		if at < 0 || run.Compare && i < 2 {
			at = len(unique)
			unique = append(unique, &Standing{AvatarRef: ref, scores: byDeal{}, won: byDeal{}})
		}
		standing[i] = unique[at]
	}
	pairs := map[[2]int]*Pair{}
	var order [][2]int
	for _, entry := range logs {
		if entry.Error != "" {
			result.Abandoned++
			continue
		}
		for seat, index := range entry.Seats {
			// A team is one script here, and counts once.
			if seat%kindOf(run.Game.Kind).team != 0 {
				continue
			}
			s := standing[index]
			s.Matches++
			s.scores.add(entry.Seed, float64(entry.Scores[seat]))
			win := 0.0
			switch {
			case slices.Contains(entry.Winners, seat+1):
				win = 1
				s.Wins++
			case len(entry.Winners) == 0:
				s.Draws++
			default:
				s.Losses++
			}
			s.won.add(entry.Seed, win)
		}
		for _, step := range entry.Steps {
			standing[entry.Seats[step.Seat-1]].add(step)
		}
		if sidesOf(run.Game) == 2 {
			first, second := 0, len(entry.Seats)/2
			if entry.Seats[first] > entry.Seats[second] {
				first, second = second, first
			}
			key := [2]int{entry.Seats[first], entry.Seats[second]}
			if pairs[key] == nil {
				pairs[key] = &Pair{A: run.Avatars[key[0]].ID, B: run.Avatars[key[1]].ID}
				order = append(order, key)
			}
			switch {
			case len(entry.Winners) == 0:
				pairs[key].Draws++
			case entry.Winners[0] == first+1:
				pairs[key].Wins++
			default:
				pairs[key].Losses++
			}
		}
	}
	for _, s := range unique {
		s.close()
		result.Standings = append(result.Standings, *s)
	}
	if !run.Compare {
		for _, key := range order {
			result.Pairs = append(result.Pairs, *pairs[key])
		}
		slices.SortStableFunc(result.Standings, func(a, b Standing) int {
			if kindOf(run.Game.Kind).lowWins {
				return compareFloat(a.Average, b.Average)
			}
			return compareFloat(b.WinRate, a.WinRate)
		})
		return result
	}
	result.Difference = run.difference(logs)
	return result
}

func compareFloat(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func (s *Standing) add(step Step) {
	s.Turns++
	s.Refusals += step.Refusals
	switch step.Fault {
	case avatar.OverSteps:
		s.OverSteps++
	case avatar.OverMemory:
		s.OverMemory++
	case avatar.Failed:
		s.Errors++
	}
	if step.Auto {
		s.Random++
	}
	if step.Usage != nil {
		s.scriptTurns++
		s.stepsSpent += step.Usage.Steps
		s.MostSteps = max(s.MostSteps, step.Usage.Steps)
		s.MostMemory = max(s.MostMemory, step.Usage.Memory)
	}
}

func (s *Standing) close() {
	if s.Matches > 0 {
		s.WinRate, s.WinMargin = s.won.spread()
		s.Average, s.Margin = s.scores.spread()
	}
	if s.scriptTurns > 0 {
		s.MeanSteps = s.stepsSpent / s.scriptTurns
	}
}

// byDeal groups values by the seed of their deal or opening. Matches on the same
// deal are not independent, so the margin comes from the groups' means.
type byDeal map[string][]float64

func (d byDeal) add(seed string, value float64) { d[seed] = append(d[seed], value) }

const z95 = 1.96

func (d byDeal) spread() (mean, margin float64) {
	if len(d) == 0 {
		return 0, 0
	}
	var values []float64
	count := 0
	for _, seed := range slices.Sorted(maps.Keys(d)) {
		sum := 0.0
		for _, v := range d[seed] {
			sum += v
		}
		mean += sum
		count += len(d[seed])
		values = append(values, sum/float64(len(d[seed])))
	}
	mean /= float64(count)
	if len(values) < 2 {
		return mean, 0
	}
	sum := 0.0
	for _, v := range values {
		sum += (v - mean) * (v - mean)
	}
	return mean, z95 * math.Sqrt(sum/float64(len(values)-1)/float64(len(values)))
}

// difference relies on pairings listing the base half first, in the same order.
func (run *Run) difference(logs []Log) *Difference {
	d := &Difference{}
	half := len(logs) / 2
	deltas := byDeal{}
	wins := 0
	for i := range half {
		base, candidate := logs[i], logs[half+i]
		if base.Error != "" || candidate.Error != "" {
			continue
		}
		at, to := slices.Index(base.Seats, 0), slices.Index(candidate.Seats, 1)
		d.Matches++
		deltas.add(base.Seed, float64(candidate.Scores[to]-base.Scores[at]))
		if slices.Contains(candidate.Winners, to+1) {
			wins++
		}
		if slices.Contains(base.Winners, at+1) {
			wins--
		}
		if !slices.Equal(base.Scores, candidate.Scores) {
			d.Changed++
		}
	}
	if d.Matches > 0 {
		d.WinRate = float64(wins) / float64(d.Matches)
		d.Average, d.Margin = deltas.spread()
	}
	return d
}
