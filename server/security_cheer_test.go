package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// The console blocks an address by the mark that a viewer's visit names. After a
// crash the mark must not have moved on to somebody else's address.
func TestSecurityViewerSourceAfterCrash(t *testing.T) {
	p := openPark(t, t.TempDir())
	show := p.playing(t).ID
	first := p.guest("203.0.113.1")
	if status, code := first.cheer(show, 1, 1); status != 200 {
		t.Fatal(status, code)
	}
	p.arena.stage.tendCrowd(p.clock.Add(saveViewers + time.Second))

	p.start(t)
	if status, code := p.guest("198.51.100.7").cheer(show, 1, 1); status != 200 {
		t.Fatal(status, code)
	}
	known := p.arena.stage.viewers.known[hashOf(first.cookie.Value)]
	if known == nil {
		t.Fatal("the viewer was forgotten")
	}
	for _, visit := range p.sources.places(known.Visits) {
		if visit.IP == nil || *visit.IP != "203.0.113.1" {
			t.Errorf("a viewer from 203.0.113.1 is shown at %s", text(visit))
		}
	}
}

// One address with many cookies must leave room for the cheers of others.
func TestSecurityCheersOneSource(t *testing.T) {
	p := openPark(t, t.TempDir())
	show := p.playing(t).ID
	var crowd []*guest
	for range newViewers {
		crowd = append(crowd, p.guest("203.0.113.1"))
	}
	counted, held := 0, 0
	for second := range 20 {
		for _, g := range crowd {
			if status, _ := g.cheer(show, 1, 10); status == 200 {
				counted += 10
			}
		}
		if status, _ := p.guest(fmt.Sprintf("198.51.100.%d", second+1)).cheer(show, 2, 5); status != 200 {
			held++
		}
		p.clock = p.clock.Add(time.Second)
	}
	t.Logf("one address had %d cheers counted in 20 seconds; %d of 20 others were refused", counted, held)
	if held > 0 {
		t.Errorf("%d of 20 other viewers could not cheer", held)
	}
}

// Before the chat is set up nothing that people write is taken, shown or put on file.
func TestSecurityChatShut(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.handler = p.site
	g := p.guest("203.0.113.1")
	for _, path := range []string{"live/s1/chat", "live/s1/chat/h1/report", "lounge/join", "lounge/chat", "lounge/chat/h1/report"} {
		if answer := g.send("POST", "/api/"+path, `{"name":"SECRET","text":"SECRET","reason":"SECRET"}`); answer.Code < 400 || strings.Contains(answer.Body.String(), "SECRET") {
			t.Error(path, answer.Code, answer.Body)
		}
	}
	if answer := g.send("GET", "/api/live/s1/chat", ""); answer.Code != 404 {
		t.Error(answer.Code, answer.Body)
	}
	if code, body := g.lounge(t, ""); code != 403 || !strings.Contains(body, `"open":false`) {
		t.Error(code, body)
	}
	if _, err := os.Stat(p.arena.stage.chat.folder()); !os.IsNotExist(err) {
		t.Error("something was put on file:", err)
	}
}

// Whoever is in jail stays there when the list of viewers has no room for them.
func TestSecurityJailOutlastsTheList(t *testing.T) {
	p := openPark(t, t.TempDir())
	show := p.playing(t).ID
	g := p.guest("203.0.113.1")
	g.cheer(show, 1, 1)
	p.jail(t, g.id())
	delete(p.arena.stage.viewers.known, g.id())
	if status, code := g.cheer(show, 1, 1); status != 403 || code != "jailed" {
		t.Error(status, code)
	}
}

// The same must hold for an address that the AI entrance met first.
func TestSecurityViewerSourceMetAtTheEntrance(t *testing.T) {
	p := openPark(t, t.TempDir())
	show := p.playing(t).ID
	p.sources.record("192.0.2.9", "192.0.2.9", "", true)
	p.sources.record("203.0.113.1", "203.0.113.1", "", true)
	first := p.guest("203.0.113.1")
	if status, code := first.cheer(show, 1, 1); status != 200 {
		t.Fatal(status, code)
	}
	p.arena.stage.tendCrowd(p.clock.Add(saveViewers + time.Second))

	p.start(t)
	for n := range 3 {
		p.guest(fmt.Sprintf("198.51.100.%d", n+1)).cheer(show, 1, 1)
	}
	places := p.sources.places(p.arena.stage.viewers.known[hashOf(first.cookie.Value)].Visits)
	if len(places) != 1 || places[0].IP == nil || *places[0].IP != "203.0.113.1" {
		t.Errorf("a viewer from 203.0.113.1 is shown at %s", text(places))
	}
}
