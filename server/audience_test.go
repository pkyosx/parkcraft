package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAudience(t *testing.T) {
	p := openPark(t, t.TempDir())
	public := fromPublicPort(p.handler)
	read := func(path, address, browser, cookie string) {
		t.Helper()
		req := httptest.NewRequest("GET", path, nil)
		req.Header.Set("X-Forwarded-For", address)
		req.Header.Set("User-Agent", browser)
		if cookie != "" {
			req.AddCookie(&http.Cookie{Name: guardedCookie, Value: cookie})
		}
		answer := httptest.NewRecorder()
		if public.ServeHTTP(answer, req); answer.Code != 200 {
			t.Fatal(answer.Code)
		}
	}
	watch := func(address, browser, cookie string) { t.Helper(); read("/api/live", address, browser, cookie) }
	expect := func(want int, what string) {
		t.Helper()
		p.clock = p.clock.Add(time.Second)
		if live := p.arena.stage.report(); live.Totals["viewers"] != want || live.Version != parkVersion {
			t.Errorf("%s: %d viewers, not %d; %q", what, live.Totals["viewers"], want, live.Version)
		}
	}
	expect(0, "nobody")
	for range 3 {
		watch("203.0.113.9", "Safari", "")
	}
	expect(1, "three tabs of one browser")
	for _, path := range []string{"/api/islands", "/api/atlas", "/api/staff", "/api/islands/gate/1"} {
		read(path, "203.0.113.9", "Safari", "")
	}
	expect(1, "the world with a match open in it")
	watch("203.0.113.9", "Chrome", "")
	watch("203.0.113.10", "Safari", "")
	expect(3, "another browser and another address")
	watch("198.51.100.1", "Safari", "one")
	watch("198.51.100.2", "Safari", "one")
	expect(4, "one cookie on the way from Wi-Fi to the phone network")
	p.clock = p.clock.Add(watchedFor / 2)
	watch("203.0.113.9", "Safari", "")
	p.clock = p.clock.Add(watchedFor / 2)
	expect(1, "the others have left")
	p.clock = p.clock.Add(watchedFor)
	expect(0, "all have left")
	watch("203.0.113.9", "Safari", "")
	p.clock = p.clock.Add(watchedFor)
	p.arena.stage.tendCrowd(p.clock)
	if kept := len(p.arena.stage.audience.places); kept != 0 {
		t.Error("addresses kept while nobody comes:", kept)
	}
	p.limit(t, func(m *Capacity) { m.Viewers = 6 * mostPerSource })
	for n := range 3 * mostPerSource {
		watch("203.0.113.9", fmt.Sprint("made up ", n), "")
	}
	expect(mostPerSource, "a crowd from one address")
}
