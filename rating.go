package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
)

const (
	startRating = 1500.0
	// pairWeight keeps players at one table from counting as independent results.
	pairWeight = 0.6
	// updateDoubt is added when a script has changed, so that its new strength
	// shows sooner.
	updateDoubt = 120.0
	ratingScale = 400 / math.Ln10
)

// strength is a Glicko rating. Doubt is its standard deviation; our own scripts
// have none, because their rating is fixed.
type strength struct {
	rating, doubt float64
	matches       int
	version       int
}

// VersionScore is what one version of a script did in live matches.
type VersionScore struct {
	Version  int       `json:"version"`
	Model    string    `json:"model,omitempty"`
	Effort   string    `json:"effort,omitempty"`
	Uploaded time.Time `json:"uploaded,omitzero"`
	Matches  int       `json:"matches"`
	Wins     int       `json:"wins"`
	Draws    int       `json:"draws"`
	Losses   int       `json:"losses"`
	Average  float64   `json:"average_score"`
	Faults   int       `json:"faults"`
	Current  bool      `json:"current,omitempty"`
}

// OpponentScore counts who came out ahead of whom, over all versions.
type OpponentScore struct {
	ID        string  `json:"id"`
	Matches   int     `json:"matches"`
	Wins      int     `json:"wins"`
	Draws     int     `json:"draws"`
	Losses    int     `json:"losses"`
	WinRate   float64 `json:"win_rate"`
	Match     string  `json:"match,omitempty"`
	LostMatch string  `json:"lost_match,omitempty"`
}

type tally struct {
	strength
	versions  map[int]*VersionScore
	opponents map[string]*OpponentScore
}

// board holds the ratings of one game. It follows from the finished live matches
// alone, taken in the order in which they ended.
type board struct {
	island  island
	tallies map[string]*tally
}

func newBoard(place island) *board { return &board{place, map[string]*tally{}} }

func (b *board) of(ref AvatarRef) *tally {
	t := b.tallies[ref.ID]
	if t == nil {
		t = &tally{strength{rating: startRating, doubt: b.island.doubt}, map[int]*VersionScore{}, map[string]*OpponentScore{}}
		if ref.House {
			t.rating, t.doubt = cmp.Or(b.island.house[ref.ID], startRating), 0
		}
		b.tallies[ref.ID] = t
	}
	return t
}

// ahead is 1 for a win of the first score over the second, 0.5 for a tie.
func (b *board) ahead(own, other int) float64 {
	if b.island.lowWins {
		own, other = other, own
	}
	return float64(1+cmp.Compare(own, other)) / 2
}

func (b *board) add(show *Show) {
	before := make([]strength, len(show.Avatars))
	for i, ref := range show.Avatars {
		t := b.of(ref)
		if !ref.House && t.matches > 0 && t.version != ref.Version {
			t.doubt = min(b.island.doubt, math.Hypot(t.doubt, updateDoubt))
		}
		before[i] = t.strength
	}
	for i, ref := range show.Avatars {
		t := b.of(ref)
		t.matches++
		t.version = ref.Version
		information, pull := 0.0, 0.0
		for j, other := range show.Avatars {
			if i == j {
				continue
			}
			result := b.ahead(show.Scores[i], show.Scores[j])
			t.meet(other.ID, show.ID, result)
			spread := before[j].doubt / ratingScale / math.Pi
			trust := 1 / math.Sqrt(1+3*spread*spread)
			expected := 1 / (1 + math.Exp(-trust*(before[i].rating-before[j].rating)/ratingScale))
			information += pairWeight * (trust / ratingScale) * (trust / ratingScale) * expected * (1 - expected)
			pull += pairWeight * trust / ratingScale * (result - expected)
		}
		if !ref.House {
			variance := 1 / (1/(before[i].doubt*before[i].doubt) + information)
			t.rating, t.doubt = before[i].rating+variance*pull, max(b.island.floor, math.Sqrt(variance))
		}
		t.played(show, i)
	}
}

func (t *tally) meet(id, match string, result float64) {
	o := t.opponents[id]
	if o == nil {
		o = &OpponentScore{ID: id}
		t.opponents[id] = o
	}
	o.Matches++
	o.Match = match
	switch result {
	case 1:
		o.Wins++
	case 0:
		o.Losses++
		o.LostMatch = match
	default:
		o.Draws++
	}
	o.WinRate = (float64(o.Wins) + float64(o.Draws)/2) / float64(o.Matches)
}

func (t *tally) played(show *Show, seat int) {
	ref := show.Avatars[seat]
	v := t.versions[ref.Version]
	if v == nil {
		v = &VersionScore{Version: ref.Version, Model: ref.Model, Effort: ref.Effort}
		t.versions[ref.Version] = v
	}
	v.Average = (v.Average*float64(v.Matches) + float64(show.Scores[seat])) / float64(v.Matches+1)
	v.Matches++
	v.Faults += show.Faults[seat]
	switch show.result(seat) {
	case "won":
		v.Wins++
	case "drawn":
		v.Draws++
	default:
		v.Losses++
	}
}

// Entry is one script in the ranking. Rank is the best place it could hold and
// RankWorst the worst: scripts too close to tell apart share a range.
type Entry struct {
	Rank      *int      `json:"rank"`
	RankWorst *int      `json:"rank_worst"`
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Style     string    `json:"style"`
	House     bool      `json:"house"`
	Disabled  bool      `json:"disabled"`
	Author    AuthorRef `json:"author,omitzero"`
	Version   int       `json:"version" jsonschema:"the latest upload"`
	Model     string    `json:"model,omitempty"`
	Effort    string    `json:"effort,omitempty"`
	Rating    float64   `json:"rating"`
	// Uncertainty is the 95% margin of the rating.
	Uncertainty float64         `json:"uncertainty" jsonschema:"95% margin of the rating"`
	Matches     int             `json:"matches"`
	Wins        int             `json:"wins"`
	Draws       int             `json:"draws"`
	Losses      int             `json:"losses"`
	Provisional bool            `json:"provisional" jsonschema:"too few matches for a place"`
	Needed      int             `json:"needed" jsonschema:"matches left until it gets a place"`
	Opponents   []OpponentScore `json:"opponents"`
	Versions    []VersionScore  `json:"versions"`
}

type Ranking struct {
	Game      string    `json:"game"`
	Updated   time.Time `json:"updated,omitzero"`
	Enough    int       `json:"matches_for_a_place"`
	Standings []Entry   `json:"standings"`
}

func tenth(x float64) float64 { return math.Round(10*x) / 10 }

// place sorts entries and gives each the places it could hold.
func place(entries []Entry) {
	counts := func(e Entry) bool { return !e.House && !e.Provisional && !e.Disabled }
	slices.SortFunc(entries, func(a, b Entry) int {
		if counts(a) != counts(b) {
			if counts(a) {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(b.Rating, a.Rating), strings.Compare(a.ID, b.ID))
	})
	total := 0
	for total < len(entries) && counts(entries[total]) {
		total++
	}
	for i, e := range entries[:total] {
		best, worst := 1, total
		for _, other := range entries[:total] {
			if other.Rating-other.Uncertainty > e.Rating+e.Uncertainty {
				best++
			}
			if e.Rating-e.Uncertainty > other.Rating+other.Uncertainty {
				worst--
			}
		}
		entries[i].Rank, entries[i].RankWorst = &best, &worst
	}
}

func (e Entry) places() string {
	switch {
	case e.Rank == nil:
		return ""
	case *e.Rank == *e.RankWorst:
		return fmt.Sprint(*e.Rank)
	}
	return fmt.Sprintf("%d–%d", *e.Rank, *e.RankWorst)
}
