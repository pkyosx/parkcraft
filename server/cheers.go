package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"maps"
	"net/http"
	"slices"
	"sync"
	"time"
)

const (
	mostAtOnce = 50
	saveCheers = 5 * time.Second
)

// Cheer is how often one seat was cheered for, by kind.
type Cheer struct {
	Heart int `json:"heart"`
	Clap  int `json:"clap"`
	Stick int `json:"stick"`
}

func (c Cheer) sum() int { return c.Heart + c.Clap + c.Stick }

func (c Cheer) fits() bool {
	return min(c.Heart, c.Clap, c.Stick) >= 0 && max(c.Heart, c.Clap, c.Stick, c.sum()) <= mostAtOnce && c.sum() > 0
}

// Cheers goes out with the moves of a show. It holds numbers only, so AIs may
// read it too.
type Cheers struct {
	Open bool `json:"open"`
	// Hidden and SaidHidden leave out of the page what was never open.
	Hidden     bool `json:"hidden,omitempty"`
	SaidHidden bool `json:"said_hidden,omitempty"`
	// Note tells people why nobody can cheer.
	Note  string  `json:"note,omitempty"`
	Seats []Cheer `json:"seats"`
	// Said counts the phrases that viewers picked, by ID.
	Said     map[string]int `json:"said"`
	SaidOpen bool           `json:"said_open"`
	SaidNote string         `json:"said_note,omitempty"`
}

// cheered is what a show has got so far.
type cheered struct {
	Seats []Cheer        `json:"seats"`
	Said  map[string]int `json:"said"`
}

// cheers adds up what viewers send, so that the number of viewers makes no
// difference to what goes out. mu is taken after the lock of the stage.
type cheers struct {
	store   *store
	now     func() time.Time
	viewers *viewers
	// open and talk are the switches of cheers and phrases at the console.
	open, talk func() bool
	// hidden tells whether a switch was never on.
	hidden func(id string) bool
	// each is for one viewer, source for one address with all its viewers, and all
	// for the whole show.
	each, source, all func() Pace
	// The same for phrases.
	sayEach, saySource, sayAll func() Pace

	mu     sync.Mutex
	shows  map[string]*cheered
	people tanks
	// origins count by address, so that one of them cannot use up a whole show.
	origins                   tanks
	places                    tanks
	speakers, corners, stands tanks
	dirty                     bool
	saved                     time.Time
}

func loadCheers(s *store, viewers *viewers, now func() time.Time) *cheers {
	c := &cheers{
		store: s, now: now, viewers: viewers, open: func() bool { return true }, talk: func() bool { return true }, hidden: func(string) bool { return false },
		shows: map[string]*cheered{}, people: tanks{}, origins: tanks{}, places: tanks{}, speakers: tanks{}, corners: tanks{}, stands: tanks{},
		each: func() Pace { return Pace{Rate: 10, Burst: 60} }, source: func() Pace { return Pace{Rate: 50, Burst: 150} }, all: func() Pace { return Pace{Rate: 200, Burst: 600} },
		sayEach: func() Pace { return Pace{Rate: 0.5, Burst: 2} }, saySource: func() Pace { return Pace{Rate: 5, Burst: 10} }, sayAll: func() Pace { return Pace{Rate: 20, Burst: 40} },
	}
	if err := s.read(&c.shows, "live", "cheers"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Printf("cheers start anew: %v", err)
		c.shows = map[string]*cheered{}
	}
	return c
}

func (c *cheers) of(show string, seats int) Cheers {
	open, talk := c.open(), c.talk()
	c.mu.Lock()
	defer c.mu.Unlock()
	report := Cheers{Open: open, Seats: make([]Cheer, seats), Said: map[string]int{}, SaidOpen: talk, Hidden: c.hidden("cheer"), SaidHidden: c.hidden("phrases")}
	if got := c.shows[show]; got != nil {
		copy(report.Seats, got.Seats)
		maps.Copy(report.Said, got.Said)
	}
	if !open {
		report.Note = "加油" + textOf(errOff)
	}
	if !talk {
		report.SaidNote = "固定句子" + textOf(errOff)
	}
	return report
}

func (c *cheers) add(show string, seats, seat int, viewer, origin string, more Cheer) error {
	if !c.open() {
		return errOff
	}
	if seat < 1 || seat > seats || !more.fits() {
		return errors.New("send a seat and 1 to 50 cheers")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	now, each, source, all := c.now(), c.each(), c.source(), c.all()
	if wait := max(c.people.wait(viewer, more.sum(), each, now), c.origins.wait(origin, more.sum(), source, now), c.places.wait(show, more.sum(), all, now)); wait > 0 {
		return slowDown{wait}
	}
	c.people.take(viewer, more.sum(), each, now)
	c.origins.take(origin, more.sum(), source, now)
	c.places.take(show, more.sum(), all, now)
	at := &c.tally(show, seats).Seats[seat-1]
	at.Heart, at.Clap, at.Stick = at.Heart+more.Heart, at.Clap+more.Clap, at.Stick+more.Stick
	return nil
}

// tally answers what is counted for a show, to be changed by the caller, who
// holds the lock.
func (c *cheers) tally(show string, seats int) *cheered {
	got := c.shows[show]
	if got == nil || len(got.Seats) != seats || got.Said == nil {
		got = &cheered{make([]Cheer, seats), map[string]int{}}
		c.shows[show] = got
	}
	c.dirty = true
	return got
}

// tidy saves, and forgets shows that can no longer be watched.
func (c *cheers) tidy(now time.Time, watched []string, force bool) {
	c.mu.Lock()
	if !force && now.Sub(c.saved) < saveCheers {
		c.mu.Unlock()
		return
	}
	c.saved = now
	before := len(c.shows)
	maps.DeleteFunc(c.shows, func(show string, _ *cheered) bool { return !slices.Contains(watched, show) })
	c.people.clear(c.each(), now)
	c.origins.clear(c.source(), now)
	c.places.clear(c.all(), now)
	c.speakers.clear(c.sayEach(), now)
	c.corners.clear(c.saySource(), now)
	c.stands.clear(c.sayAll(), now)
	changed := c.dirty || len(c.shows) != before
	c.dirty = false
	shows := map[string]cheered{}
	for show, got := range c.shows {
		shows[show] = cheered{slices.Clone(got.Seats), maps.Clone(got.Said)}
	}
	c.mu.Unlock()
	if !changed {
		return
	}
	// The stage asks for the numbers while it holds its lock, so nothing is
	// written while holding this one.
	if err := c.store.save(shows, "live", "cheers"); err != nil {
		log.Printf("cheers were not saved: %v", err)
		c.mu.Lock()
		c.dirty = true
		c.mu.Unlock()
	}
}

// seated answers how many seats a show has, and its game, if it is one that viewers can take part in. That
// ends a minute after they have seen the last move, never by the clock of the
// server: it is ahead of the screens and would tell that the match is over.
func (s *Stage) seated(id string) (int, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if at := slices.IndexFunc(s.active, func(show *Show) bool { return show.ID == id && show.Status == playing }); at >= 0 {
		return len(s.active[at].Avatars), s.active[at].Game.ID, nil
	}
	at := slices.IndexFunc(s.over, func(show *Show) bool { return show.ID == id && show.events != nil })
	if at < 0 {
		return 0, "", errNotOnShow
	}
	if s.now().Sub(s.over[at].Ended) >= liveDelay+clearTable {
		return 0, "", errMatchOver
	}
	return len(s.over[at].Avatars), s.over[at].Game.ID, nil
}

// watched lists the shows that can be opened. The caller holds the lock.
func (s *Stage) watched() []string {
	var list []string
	for _, show := range s.active {
		if show.Status == playing {
			list = append(list, show.ID)
		}
	}
	for _, show := range slices.Backward(s.over) {
		if s.now().Sub(show.Ended) >= keptShows {
			break
		}
		list = append(list, show.ID)
	}
	return list
}

func (c *cheers) routes(mux *http.ServeMux, stage *Stage) {
	c.viewers.routes(mux)
	c.phraseRoutes(mux, stage)
	mux.Handle("POST /api/live/{show}/cheers", fromViewer(256, func(w http.ResponseWriter, req *http.Request, body []byte) {
		var input struct {
			Seat int `json:"seat"`
			Cheer
		}
		if err := json.Unmarshal(body, &input); err != nil {
			refuseViewer(w, errors.New("send a seat and numbers"))
			return
		}
		show := req.PathValue("show")
		seats, _, err := stage.seated(show)
		if err != nil {
			refuseViewer(w, err)
			return
		}
		if !c.open() {
			refuseViewer(w, errOff)
			return
		}
		viewer, err := c.viewers.enter(w, req)
		if err == nil {
			origin, _, _ := originOf(req)
			err = c.add(show, seats, input.Seat, viewer, origin, input.Cheer)
		}
		if err != nil {
			refuseViewer(w, err)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, c.of(show, seats))
	}))
}
