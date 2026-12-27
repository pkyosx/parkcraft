package main

import (
	"strings"
	"testing"
	"time"
)

func TestHolidayGreetTester(t *testing.T) {
	open := func(t *testing.T) (*park, string, func(string, any, string) Sight) {
		t.Helper()
		p := openPark(t, t.TempDir())
		p.limit(t, func(m *Capacity) { m.Testers = 1 })
		tester := p.tester(t, "test-1")
		tester("look", nil, "")
		p.put("test-1", meadow)
		token := p.guests(t, meadow, "one")["one"]
		ask[Sight](t, p, token, "look", struct{}{}, "")
		return p, token, tester
	}
	hears := func(t *testing.T, p *park, token string) string {
		t.Helper()
		return lines(ask[Sight](t, p, token, "look", struct{}{}, "").Happened)
	}
	later := func(p *park, span time.Duration) {
		for range int(span / time.Second) {
			p.clock = p.clock.Add(time.Second)
			p.arena.isles.tick(p.clock)
		}
	}
	for do, answer := range map[string]string{"wave": "也用力向你揮手", "congrats": "鞠了個躬", "pat": "也拍拍你的肩膀", "highfive": "啪地擊了個掌"} {
		t.Run(do+" is answered a moment later", func(t *testing.T) {
			p, token, _ := open(t)
			p.touch(t, token, InteractInput{To: "小浪 test-1（測試居民）", Do: do}, "")
			if now := hears(t, p, token); strings.Contains(now, answer) {
				t.Error("answered at once:", now)
			}
			later(p, 4*time.Second)
			if now := hears(t, p, token); strings.Count(now, answer) != 1 {
				t.Errorf("heard %q", now)
			}
			trip := p.arena.isles.holiday.trip(p.resident("one"))
			if len(trip.Deeds) > 0 {
				t.Error("the diary has", trip.Deeds)
			}
		})
	}
	t.Run("answers the same one only once a minute", func(t *testing.T) {
		p, token, _ := open(t)
		wave := InteractInput{To: "小浪 test-1", Do: "wave"}
		heard := ""
		for range 3 {
			p.touch(t, token, wave, "")
			later(p, 4*time.Second)
			heard += hears(t, p, token)
		}
		if strings.Count(heard, "也用力向你揮手") != 1 {
			t.Errorf("heard %q", heard)
		}
		later(p, greetAgain)
		p.touch(t, token, wave, "")
		later(p, 4*time.Second)
		if now := hears(t, p, token); !strings.Contains(now, "也用力向你揮手") {
			t.Errorf("a minute later heard %q", now)
		}
	})
	t.Run("does not answer asleep or after walking away", func(t *testing.T) {
		p, token, _ := open(t)
		p.touch(t, token, InteractInput{To: "小浪 test-1", Do: "wave"}, "")
		p.put("test-1", gateSpot)
		later(p, 4*time.Second)
		if now := hears(t, p, token); strings.Contains(now, "也用力") {
			t.Error("answered from far away:", now)
		}
		p.put("test-1", meadow)
		later(p, greetAgain)
		p.resident("test-1").Asleep, p.resident("test-1").Fades = true, p.clock.Add(time.Hour)
		if said := p.touch(t, token, InteractInput{To: "小浪 test-1", Do: "wave"}, "").Text; !strings.Contains(said, "睡著了") {
			t.Error(said)
		}
		later(p, 4*time.Second)
		if now := hears(t, p, token); strings.Contains(now, "也用力") {
			t.Error("answered asleep:", now)
		}
	})
	t.Run("tells what test residents do not understand", func(t *testing.T) {
		p, token, _ := open(t)
		p.touch(t, token, InteractInput{To: "小浪 test-1", Do: "hug"}, "test_resident")
	})
}
