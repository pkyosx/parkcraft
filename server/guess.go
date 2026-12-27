package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"maps"
	"net/http"
	"slices"
	"time"
)

const (
	guessSwitch  = "guesses"
	mostGuessers = 5000
	saveGuesses  = 5 * time.Second
)

// Guesser is known only by the hash of a random number in a cookie: no name, no
// address, nothing a visitor has written.
type Guesser struct {
	Points  int       `json:"points"`
	Guesses int       `json:"guesses"`
	Last    time.Time `json:"last"`
}

// guessBook holds points that are worth nothing but fun. The lock of the stage
// guards it, so a guess and the start of its show cannot cross.
type guessBook struct {
	Viewers map[string]*Guesser `json:"viewers"`
	// Shows has the guessed seat of every viewer until viewers have seen the end.
	Shows map[string]map[string]int `json:"shows"`

	dirty   bool
	saved   time.Time
	cleaned time.Time
}

func loadGuesses(s *store) *guessBook {
	b := &guessBook{}
	if err := s.read(b, "live", "guesses"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Printf("guesses start anew: %v", err)
		*b = guessBook{}
	}
	if b.Viewers == nil {
		b.Viewers = map[string]*Guesser{}
	}
	if b.Shows == nil {
		b.Shows = map[string]map[string]int{}
	}
	return b
}

func (b *guessBook) flush(s *store, now time.Time) {
	// The page about privacy tells when points are gone.
	if now.Sub(b.cleaned) >= day {
		b.cleaned = now
		before := len(b.Viewers)
		maps.DeleteFunc(b.Viewers, func(_ string, g *Guesser) bool { return now.Sub(g.Last) >= viewerLife })
		b.dirty = b.dirty || len(b.Viewers) != before
	}
	if !b.dirty || now.Sub(b.saved) < saveGuesses {
		return
	}
	b.saved = now
	if err := s.save(b, "live", "guesses"); err != nil {
		log.Printf("guesses were not saved: %v", err)
		return
	}
	b.dirty = false
}

var errGuessClosed = errors.New("the match has started, so guesses are closed")

// admit finds a viewer's points or makes room for a new one.
func (b *guessBook) admit(viewer string, now time.Time) (*Guesser, error) {
	if known := b.Viewers[viewer]; known != nil {
		return known, nil
	}
	for id, old := range b.Viewers {
		if now.Sub(old.Last) >= viewerLife {
			delete(b.Viewers, id)
		}
	}
	if len(b.Viewers) >= mostGuessers {
		return nil, errTooMany
	}
	b.Viewers[viewer] = &Guesser{Last: now.UTC()}
	return b.Viewers[viewer], nil
}

// settle hands out the points once viewers have seen the end. A draw counts for nobody.
func (b *guessBook) settle(show *Show) {
	for viewer, seat := range b.Shows[show.ID] {
		if g := b.Viewers[viewer]; g != nil && len(show.Winners) > 0 {
			g.Guesses++
			if slices.Contains(show.Winners, seat) {
				g.Points++
			}
		}
	}
	b.drop(show.ID)
}

func (b *guessBook) drop(show string) {
	if b.Shows[show] != nil {
		delete(b.Shows, show)
		b.dirty = true
	}
}

// forgetGuesses deletes points and open guesses at once. If the file cannot be
// written they stay, so that the viewer can try again.
func (s *Stage) forgetGuesses(viewer string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	b := s.guesses
	points, open := b.Viewers[viewer], map[string]int{}
	for show, seats := range b.Shows {
		if seat, guessed := seats[viewer]; guessed {
			open[show] = seat
			delete(seats, viewer)
		}
	}
	if points == nil && len(open) == 0 {
		return nil
	}
	delete(b.Viewers, viewer)
	err := s.store.save(b, "live", "guesses")
	if err != nil {
		if points != nil {
			b.Viewers[viewer] = points
		}
		for show, seat := range open {
			b.Shows[show][viewer] = seat
		}
	}
	return err
}

type Guess struct {
	Show string `json:"show"`
	// Open is true until the match starts.
	Open bool `json:"open"`
	Mine int  `json:"mine,omitempty"`
	// Seats counts the guesses for every seat, but only when nobody can follow
	// the others any more.
	Seats   []int `json:"seats,omitempty"`
	Points  int   `json:"points"`
	Guesses int   `json:"guesses"`
}

func (s *Stage) guess(id, viewer string) (Guess, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.guessed(id, viewer)
}

func (s *Stage) guessed(id, viewer string) (Guess, error) {
	report := Guess{Show: id}
	if !s.canGuess() {
		return report, nil
	}
	if g := s.guesses.Viewers[viewer]; g != nil {
		report.Points, report.Guesses = g.Points, g.Guesses
	}
	at := slices.IndexFunc(s.active, func(show *Show) bool { return show.ID == id })
	if at < 0 {
		if slices.ContainsFunc(s.over, func(show *Show) bool { return show.ID == id }) {
			return report, nil
		}
		return Guess{}, errors.New("nothing by that name is on")
	}
	show := s.active[at]
	report.Open, report.Mine = show.Status == scheduled, s.guesses.Shows[id][viewer]
	if !report.Open {
		report.Seats = make([]int, len(show.Avatars))
		for _, seat := range s.guesses.Shows[id] {
			report.Seats[seat-1]++
		}
	}
	return report, nil
}

func (s *Stage) canGuess() bool { return s.arena.resort.controls.allows(guessSwitch) }

func (s *Stage) placeGuess(id, viewer string, seat int) (Guess, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	at := slices.IndexFunc(s.active, func(show *Show) bool { return show.ID == id })
	if at < 0 || s.active[at].Status != scheduled {
		return Guess{}, errGuessClosed
	}
	if seat < 1 || seat > len(s.active[at].Avatars) {
		return Guess{}, errors.New("no such seat")
	}
	g, err := s.guesses.admit(viewer, s.now())
	if err != nil {
		return Guess{}, err
	}
	g.Last = s.now().UTC()
	if s.guesses.Shows[id] == nil {
		s.guesses.Shows[id] = map[string]int{}
	}
	s.guesses.Shows[id][viewer], s.guesses.dirty = seat, true
	return s.guessed(id, viewer)
}

func (s *Stage) guessRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/guess/{show}", s.audience.open(func(w http.ResponseWriter, req *http.Request) {
		found, err := s.guess(req.PathValue("show"), viewerOf(req))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, found)
	}))
	mux.Handle("POST /api/guess/{show}", fromViewer(256, func(w http.ResponseWriter, req *http.Request, body []byte) {
		var input struct{ Seat int }
		if err := json.Unmarshal(body, &input); err != nil {
			refuseViewer(w, err)
			return
		}
		// Before enter, which keeps the address.
		if !s.canGuess() {
			refuseViewer(w, errOff)
			return
		}
		viewer, err := s.viewers.play(w, req)
		if err != nil {
			refuseViewer(w, err)
			return
		}
		found, err := s.placeGuess(req.PathValue("show"), viewer, input.Seat)
		if err != nil {
			refuseViewer(w, err)
			return
		}
		writeJSON(w, http.StatusOK, found)
	}))
}
