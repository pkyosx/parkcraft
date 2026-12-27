package main

import (
	"crypto/sha256"
	"math"
	"net/http"
	"net/netip"
	"slices"
	"sync"
	"time"
)

const (
	// watchedFor is how long somebody counts as watching after a request. The pages
	// ask every few seconds.
	watchedFor = 30 * time.Second
	// mostPerSource is how many of one address the public number counts, and how many
	// places it gets once half of them are taken. A whole office can have one address.
	mostPerSource = 100
	// fairShare is how many places one source gets, and in the end keeps, once more
	// than almostFull percent are taken.
	fairShare  = 80
	almostFull = 75
	// testedViewers is the largest crowd the server has been tried with.
	testedViewers = 400
	// wantedFor is how long a refusal counts. A match lasts a few minutes.
	wantedFor = 10 * time.Minute
)

type viewerKey [32]byte

// viewerSeat belongs to a browser. Until is set when its source has more than its fair
// share while others wait: then it ends with the show that is on.
type viewerSeat struct {
	source string
	since  time.Time
	last   time.Time
	until  time.Time
}

// audience knows who watches. It is kept in memory only, and addresses of viewers
// go into it as hashes.
type audience struct {
	now func() time.Time
	// most answers how many can watch at a time, showEnds when what is on now will
	// be over. showEnds is called while no lock is held.
	most     func() int
	showEnds func() time.Time

	mu     sync.Mutex
	places map[viewerKey]*viewerSeat
	swept  time.Time
	// refused is when somebody with a fair claim last found no place.
	refused time.Time
}

func newAudience(now func() time.Time) *audience {
	return &audience{now: now, most: func() int { return math.MaxInt }, showEnds: now, places: map[viewerKey]*viewerSeat{}}
}

// lineOf is the network that one customer usually has: an IPv4 address or an IPv6
// /48. It is wider than what the sources of AIs go by, because places are few.
func lineOf(origin, address string) string {
	if ip, err := netip.ParseAddr(address); err == nil && !ip.Is4() {
		return netip.PrefixFrom(ip, 48).Masked().String()
	}
	return origin
}

// watch notes who asks. All tabs of a browser count once: they share the cookie,
// or without one the address and the kind of browser. The answer is false for
// somebody new when the park is full; those who are watching go on.
func (a *audience) watch(req *http.Request) bool {
	origin, address, err := originOf(req)
	if err != nil {
		return true
	}
	source := lineOf(origin, address)
	nameless := viewerKey(sha256.Sum256([]byte(origin + "\n" + req.UserAgent())))
	who := nameless
	if cookie, err := cookieOf(req); err == nil {
		who = sha256.Sum256([]byte(cookie.Value))
	}
	if a.seat(who, nameless, source) {
		return true
	}
	a.share(source, a.showEnds())
	return false
}

func (a *audience) seat(who, nameless viewerKey, source string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.forget()
	now := a.now()
	mine := a.places[who]
	if mine == nil && who != nameless {
		// The cookie has just come: the place stays the same.
		if mine = a.places[nameless]; mine != nil {
			delete(a.places, nameless)
			a.places[who] = mine
		}
	}
	if mine != nil {
		if !mine.until.IsZero() && !now.Before(mine.until) && a.of(mine.source) > fairShare && now.Sub(a.refused) < wantedFor {
			delete(a.places, who)
			return false
		}
		mine.source, mine.last = source, now
		return true
	}
	most := a.most()
	if source != internalSource && (len(a.places) >= most || len(a.places) >= most*almostFull/100 && a.of(source) >= fairShare || len(a.places) >= most/2 && a.of(source) >= mostPerSource) {
		return false
	}
	a.places[who] = &viewerSeat{source: source, since: now, last: now}
	return true
}

// share makes room for somebody from a source with few places: the latest ones of
// every source that has too many can stay until the show is over.
func (a *audience) share(source string, ends time.Time) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.places) < a.most() || a.of(source) >= fairShare {
		return
	}
	// Marks from an earlier crowd are over.
	again := a.now().Sub(a.refused) >= wantedFor
	a.refused = a.now()
	bySource := map[string][]*viewerSeat{}
	for _, p := range a.places {
		if again {
			p.until = time.Time{}
		}
		if p.source != internalSource {
			bySource[p.source] = append(bySource[p.source], p)
		}
	}
	for _, places := range bySource {
		slices.SortFunc(places, func(x, y *viewerSeat) int { return x.since.Compare(y.since) })
		for _, p := range places[min(fairShare, len(places)):] {
			if p.until.IsZero() {
				p.until = ends
			}
		}
	}
}

func (a *audience) of(source string) int {
	count := 0
	for _, p := range a.places {
		if p.source == source {
			count++
		}
	}
	return count
}

// open wraps what only viewers with a place get.
func (a *audience) open(serve http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		if !a.watch(req) {
			w.Header().Set("Retry-After", "30")
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "park_full"})
			return
		}
		serve(w, req)
	}
}

// count is the number for everybody to see.
func (a *audience) count() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.forget()
	total, bySource := 0, map[string]int{}
	for _, p := range a.places {
		if bySource[p.source]++; bySource[p.source] <= mostPerSource {
			total++
		}
	}
	return total
}

// taken is how many places are in use, which count can be far below.
func (a *audience) taken() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.forget()
	return len(a.places)
}

func (a *audience) forget() {
	now := a.now()
	if now.Sub(a.swept).Abs() < time.Second {
		return
	}
	a.swept = now
	for who, p := range a.places {
		if now.Sub(p.last) >= watchedFor {
			delete(a.places, who)
		}
	}
}
