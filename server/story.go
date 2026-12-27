package main

import (
	"errors"
	"net/http"
	"slices"
	"time"
)

// Teller is what the players of a show have done before, with every version of
// their avatars together.
type Teller struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
	Matches int    `json:"matches"`
	Wins    int    `json:"wins"`
	Draws   int    `json:"draws"`
	Losses  int    `json:"losses"`
	// Streak is above zero for wins in a row and below for losses.
	Streak int `json:"streak"`
	// Versions are the ones that played these matches, oldest first.
	Versions []int `json:"versions"`
}

type Meeting struct {
	Match    string    `json:"match"`
	Ended    time.Time `json:"ended_at"`
	Winners  []int     `json:"winners"`
	Versions []int     `json:"versions"`
}

// Meetings are earlier matches with exactly these players. Wins, Winners and
// Versions follow the seats of the show that is asked about.
type Meetings struct {
	Matches int      `json:"matches"`
	Wins    []int    `json:"wins"`
	Draws   int      `json:"draws"`
	Last    *Meeting `json:"last,omitempty"`
}

type Story struct {
	Show string `json:"show"`
	// Enough matches are needed before anybody may be called better.
	Enough   int      `json:"enough"`
	Players  []Teller `json:"players"`
	Together Meetings `json:"together"`
}

// alreadyTold is the story of a show as it was worked out last.
type alreadyTold struct {
	story *Story
	// played is how many matches of the game there were.
	played int
	// final is set once the show has started: from then on the story stays.
	final bool
}

// story counts only what viewers had seen to the end when the show started.
// Matches join s.played at that moment, so nothing here can tell how a show goes
// that is still on. Going through all matches takes the lock of the live shows,
// so it happens once for a show, and again before its start only if another match
// has been finished.
func (s *Stage) story(id string) (Story, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	same := func(show *Show) bool { return show.ID == id }
	var show *Show
	for _, list := range [][]*Show{s.active, s.over} {
		if at := slices.IndexFunc(list, same); at >= 0 {
			show = list[at]
		}
	}
	if show == nil {
		return Story{}, errors.New("nothing by that name is on")
	}
	if show.told.story != nil && (show.told.final || show.told.played == len(s.played[show.Game.ID])) {
		return *show.told.story, nil
	}
	story := Story{Show: id, Enough: s.boards[show.Game.ID].island.enough, Together: Meetings{Wins: make([]int, len(show.Avatars))}}
	for _, ref := range show.Avatars {
		story.Players = append(story.Players, Teller{ID: ref.ID, Version: ref.Version, Versions: []int{}})
	}
	for _, past := range s.played[show.Game.ID] {
		// A show does not count for its own story, not even after it is over.
		if past == show || !show.Start.IsZero() && past.Ended.Add(liveDelay).After(show.Start) {
			continue
		}
		seats := make([]int, len(show.Avatars))
		together := true
		for i := range story.Players {
			seats[i] = slices.IndexFunc(past.Avatars, func(ref AvatarRef) bool { return ref.ID == story.Players[i].ID })
			if seats[i] < 0 {
				together = false
				continue
			}
			if !past.dividedBy(story.Players[i].ID) {
				story.Players[i].add(past, seats[i])
			}
		}
		if together {
			story.Together.add(past, seats)
		}
	}
	show.told = alreadyTold{&story, len(s.played[show.Game.ID]), !show.Start.IsZero()}
	return story, nil
}

// dividedBy tells whether an avatar sat on both sides, so that it neither won nor lost.
func (s *Show) dividedBy(id string) bool {
	results := map[string]bool{}
	for seat, ref := range s.Avatars {
		if ref.ID == id {
			results[s.result(seat)] = true
		}
	}
	return len(results) > 1
}

func (t *Teller) add(past *Show, seat int) {
	t.Matches++
	if version := past.Avatars[seat].Version; !slices.Contains(t.Versions, version) {
		t.Versions = append(t.Versions, version)
		slices.Sort(t.Versions)
	}
	switch past.result(seat) {
	case "won":
		t.Wins++
		t.Streak = max(t.Streak, 0) + 1
	case "lost":
		t.Losses++
		t.Streak = min(t.Streak, 0) - 1
	default:
		t.Draws++
		t.Streak = 0
	}
}

func (m *Meetings) add(past *Show, seats []int) {
	m.Matches++
	last := &Meeting{Match: past.ID, Ended: past.Ended, Winners: []int{}}
	for i, seat := range seats {
		last.Versions = append(last.Versions, past.Avatars[seat].Version)
		if past.result(seat) == "won" {
			m.Wins[i]++
			last.Winners = append(last.Winners, i+1)
		}
	}
	if len(last.Winners) == 0 {
		m.Draws++
	}
	m.Last = last
}

func (s *Stage) storyRoute(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/story/{show}", s.audience.open(func(w http.ResponseWriter, req *http.Request) {
		found, err := s.story(req.PathValue("show"))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, found)
	}))
}
