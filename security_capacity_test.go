package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func (p *park) watches(address, browser, cookie string) int {
	req := httptest.NewRequest("GET", "/api/live", nil)
	req.Header.Set("X-Forwarded-For", address)
	req.Header.Set("User-Agent", browser)
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: guardedCookie, Value: cookie})
	}
	answer := httptest.NewRecorder()
	fromPublicPort(p.handler).ServeHTTP(answer, req)
	return answer.Code
}

// Whoever is watching keeps the place in a full park, also after the first cheer,
// which brings a cookie, and on the way from Wi-Fi to the phone network.
func TestSecurityViewerKeepsPlace(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.limit(t, func(m *Capacity) { m.Viewers = 2 })
	for _, address := range []string{"203.0.113.1", "203.0.113.2"} {
		if code := p.watches(address, "Safari", ""); code != 200 {
			t.Fatal(address, code)
		}
	}
	if code := p.watches("203.0.113.1", "Safari", "one"); code != 200 {
		t.Error("sent away after the first cheer:", code)
	}

	p = openPark(t, t.TempDir())
	p.limit(t, func(m *Capacity) { m.Viewers = 2 })
	p.watches("203.0.113.1", "Safari", "one")
	p.watches("203.0.113.2", "Safari", "two")
	if code := p.watches("198.51.100.1", "Safari", "one"); code != 200 {
		t.Error("sent away on another network:", code)
	}
}

// One customer of an IPv6 provider often has 256 networks of the size that
// counts as one source.
func TestSecurityOneCustomerDoesNotFillThePark(t *testing.T) {
	p := openPark(t, t.TempDir())
	for network := range 10 {
		for browser := range mostPerSource {
			p.watches(fmt.Sprintf("2001:db8:0:%x::1", network), fmt.Sprint("made up ", browser), "")
		}
	}
	if code := p.watches("203.0.113.1", "Safari", ""); code != 200 {
		t.Error("one customer keeps everybody else out:", code)
	}
}

// The mark from an earlier crowd must not end a later show for somebody: the place
// is given up between two shows, not in the middle of one.
func TestSecurityEarlierCrowdDoesNotEndThisShow(t *testing.T) {
	p := openPark(t, t.TempDir())
	const half = 2 * fairShare
	p.limit(t, func(m *Capacity) { m.Viewers = 2 * half })
	ends := p.clock.Add(time.Minute)
	p.arena.stage.audience.showEnds = func() time.Time { return ends }
	line := func() (in int) {
		for n := range half {
			if p.watches("198.51.100.9", fmt.Sprint("browser ", n), "") == 200 {
				in++
			}
		}
		return in
	}
	others := func() (last int) {
		for n := range half + 1 {
			last = p.watches(fmt.Sprintf("203.0.113.%d", n), "Safari", "")
		}
		return last
	}
	if in, code := line(), others(); in != half || code != 503 {
		t.Fatal("the park is not full", in, code)
	}
	// The others give up. The line is at another show when a new crowd comes.
	for p.clock.Before(ends.Add(wantedFor)) {
		p.clock = p.clock.Add(20 * time.Second)
		if p.clock.Before(ends) || p.clock.Sub(ends) >= wantedFor {
			line()
			continue
		}
		p.arena.stage.audience.mu.Lock()
		for _, place := range p.arena.stage.audience.places {
			place.last = p.clock
		}
		p.arena.stage.audience.mu.Unlock()
	}
	ends = p.clock.Add(time.Minute)
	if code := others(); code != 503 {
		t.Fatal("the park is not full again", code)
	}
	if in := line(); in != half {
		t.Error("only", in, "of", half, "could watch this show to its end")
	}
	for p.clock.Before(ends) {
		p.clock = p.clock.Add(20 * time.Second)
		others()
		line()
	}
	if held := p.arena.stage.audience.of("198.51.100.9"); held > fairShare {
		t.Error("the line kept", held, "places after the show")
	}
}

// One address must leave half of the places to others from the start, not only after a show.
func TestSecurityOneAddressLeavesHalf(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.limit(t, func(m *Capacity) { m.Viewers = 200 })
	for n := range 300 {
		p.watches("198.51.100.9", "Safari", fmt.Sprint("made up ", n))
	}
	in := 0
	for n := range 100 {
		if p.watches(fmt.Sprintf("203.0.113.%d", n), "Safari", "") == 200 {
			in++
		}
	}
	if in < 100 {
		t.Error("one address leaves room for", in, "others in a park for 200")
	}
}
