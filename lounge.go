package main

import (
	"cmp"
	"crypto/rand"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"slices"
	"strings"
	"time"
)

const (
	// lounge is the room of the chat that belongs to no match. A show has another kind
	// of ID.
	lounge = "lounge"
	// hereFor is how long somebody is listed after the page last asked. It asks every
	// few seconds, but not while nobody can see it.
	hereFor = time.Minute
	// Somebody joins again after awayFor without a page, and after longestStay at the
	// latest: nobody is to be known by the same number the next day.
	awayFor     = time.Hour
	longestStay = 12 * time.Hour
	// mostListed is how many people the list names; the others are only counted. It is
	// made anew at most once every rollFor.
	mostListed = 200
	rollFor    = 2 * time.Second
)

var (
	errNotJoined  = errors.New("choose a name and join first")
	errPeopleOnly = errors.New("this is for people: a request with the credential of an AI is refused")
)

// Person is somebody in the lounge as the others there see them.
type Person struct {
	Name   string `json:"name"`
	Number int    `json:"number"`
	Mine   bool   `json:"mine,omitempty"`
}

type LoungeReport struct {
	ChatReport
	People []Person `json:"people"`
	// Others counts who watches the park and is not listed.
	Others int `json:"others"`
}

// LoungeDoor is all that somebody gets who has not joined.
type LoungeDoor struct {
	Error     string `json:"error"`
	Code      string `json:"code"`
	Text      string `json:"text"`
	Open      bool   `json:"open"`
	Note      string `json:"note,omitempty"`
	NameLimit int    `json:"name_limit"`
	KeptDays  int    `json:"kept_days"`
	Here      int    `json:"here"`
	Others    int    `json:"others"`
}

// amongPeople keeps out whoever shows the credential of an AI. An AI that opens the
// page like a person cannot be told apart.
func amongPeople(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if len(req.Header.Values("Authorization")) > 0 {
			refuseViewer(w, errPeopleOnly)
			return
		}
		next.ServeHTTP(w, req)
	})
}

// stay is one visit to the lounge, from joining until long after leaving.
type stay struct {
	since, seen time.Time
	// number tells people apart. It is drawn by lot each time somebody joins, so that
	// nobody can follow a person from one name to the next.
	number int
}

// roll is who was here at one time. Many pages ask for it every few seconds.
type roll struct {
	at    time.Time
	ids   []string
	count int
}

// draw answers a number that nobody has and that stands beside no remark, or 0. The
// lock is held.
func (c *chat) draw() int {
	const least, count = 1000, 9000
	used := map[int]bool{}
	for _, other := range c.here {
		used[other.number] = true
	}
	for _, r := range c.shows[lounge] {
		used[r.Number] = true
	}
	drawn, err := rand.Int(rand.Reader, big.NewInt(count))
	if err != nil {
		return 0
	}
	for n := range count {
		if number := least + (int(drawn.Int64())+n)%count; !used[number] {
			return number
		}
	}
	return 0
}

// joins lets somebody into the lounge.
func (c *chat) joins(viewer, origin, name string) error {
	origin = householdOf(origin)
	c.mu.Lock()
	if err := c.nameProblem(lounge, viewer, name); err != nil {
		c.mu.Unlock()
		c.viewers.unname(viewer, name)
		return err
	}
	if c.names[viewer] != name {
		now, each, near, park := c.now(), c.each(), c.source(), c.park()
		if wait := max(c.people.wait(viewer, 1, each, now), c.origins.wait(origin, 1, near, now), c.all.wait("", 1, park, now)); wait > 0 {
			c.mu.Unlock()
			return slowDown{wait}
		}
		c.people.take(viewer, 1, each, now)
		c.origins.take(origin, 1, near, now)
		c.all.take("", 1, park, now)
	}
	c.mu.Unlock()
	// The switch, the name and the data of the viewer may have gone meanwhile.
	if err := c.ready(); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.viewers.nameOf(viewer) != name {
		return errNameRefused
	}
	number := c.draw()
	if number == 0 {
		return errTooMany
	}
	c.names[viewer], c.here[viewer] = name, stay{c.now(), c.now(), number}
	return nil
}

// joined tells whether a viewer is in the lounge. With another name they have to join
// again. The lock is held.
func (c *chat) joined(viewer string) bool {
	_, joined := c.here[viewer]
	return joined && c.names[viewer] != "" && c.names[viewer] == c.viewers.nameOf(viewer)
}

// inside answers who asks, if they have joined.
func (c *chat) inside(req *http.Request) (string, error) {
	viewer := viewerOf(req)
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.joined(viewer) {
		return "", errNotJoined
	}
	return viewer, nil
}

func byName(a, b Person) int {
	return cmp.Or(strings.Compare(a.Name, b.Name), cmp.Compare(a.Number, b.Number))
}

// listed answers who is in the lounge now, as viewer sees it, and how many there are.
// Whoever may not be listed any more is left out at once. The lock is held.
func (c *chat) listed(viewer string) ([]Person, int) {
	now := c.now()
	person := func(id string) Person { return Person{c.names[id], c.here[id].number, id == viewer} }
	if age := now.Sub(c.roll.at); age < 0 || age >= rollFor {
		c.roll = roll{at: now}
		for id, visit := range c.here {
			if now.Sub(visit.seen) < hereFor && c.joined(id) && !c.viewers.held(id) {
				c.roll.ids = append(c.roll.ids, id)
			}
		}
		slices.SortFunc(c.roll.ids, func(a, b string) int { return byName(person(a), person(b)) })
		c.roll.count = len(c.roll.ids)
		c.roll.ids = slices.Clone(c.roll.ids[:min(mostListed, c.roll.count)])
	}
	list, count, found := []Person{}, c.roll.count, false
	for _, id := range c.roll.ids {
		if !c.joined(id) || c.viewers.held(id) {
			count--
			continue
		}
		found = found || id == viewer
		list = append(list, person(id))
	}
	if !found && c.joined(viewer) && !c.viewers.held(viewer) {
		// Too new for the list, or not among the first.
		if len(list) == mostListed {
			list = list[:mostListed-1]
		}
		list, count = append(list, person(viewer)), max(count, len(list)+1)
	}
	slices.SortFunc(list, byName)
	return list, count
}

func (c *chat) loungeRoutes(mux *http.ServeMux) {
	room := func(req *http.Request) (string, error) {
		_, err := c.inside(req)
		return lounge, err
	}
	mux.Handle("GET /api/lounge/chat", amongPeople(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !c.running() {
			writeJSON(w, http.StatusForbidden, LoungeDoor{Error: errOff.Error(), Code: "closed", Text: closedWords, Note: closedWords, NameLimit: nickLimit, KeptDays: int(chatLife / day)})
			return
		}
		viewer, err := c.inside(req)
		watching := c.watching()
		if err != nil {
			state := c.read("", viewerOf(req))
			c.mu.Lock()
			_, here := c.listed("")
			c.mu.Unlock()
			writeJSON(w, http.StatusForbidden, LoungeDoor{err.Error(), "join", textOf(err), state.Open, state.Note, nickLimit, state.KeptDays, here, max(0, watching-here)})
			return
		}
		c.mu.Lock()
		if visit, still := c.here[viewer]; still {
			visit.seen = c.now()
			c.here[viewer] = visit
		}
		people, _ := c.listed(viewer)
		c.mu.Unlock()
		writeJSON(w, http.StatusOK, LoungeReport{c.read(lounge, viewer), people, max(0, watching-len(people))})
	})))
	mux.Handle("POST /api/lounge/join", amongPeople(fromViewer(512, func(w http.ResponseWriter, req *http.Request, body []byte) {
		w.Header().Set("Cache-Control", "no-store")
		var input struct{ Name string }
		err := errNameUnfit
		if json.Unmarshal(body, &input) == nil {
			// Before enter, which keeps the address.
			err = c.ready()
		}
		viewer, origin := "", ""
		if err == nil {
			viewer, err = c.viewers.enter(w, req)
		}
		if err == nil {
			origin, _, _ = originOf(req)
			input.Name, err = c.viewers.rename(viewer, origin, cmp.Or(input.Name, c.viewers.nameOf(viewer)))
		}
		if err == nil {
			err = c.joins(viewer, origin, input.Name)
		}
		if err != nil {
			refuseViewer(w, err)
			return
		}
		c.mu.Lock()
		number := c.here[viewer].number
		c.mu.Unlock()
		writeJSON(w, http.StatusOK, Person{input.Name, number, true})
	})))
	mux.Handle("POST /api/lounge/chat", c.sayIn(room))
	mux.Handle("POST /api/lounge/chat/{id}/report", c.reportIn(room))
}
