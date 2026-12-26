package main

import (
	"strings"
	"testing"
	"time"
)

func offering(t *testing.T) (*park, map[string]string) {
	t.Helper()
	p := openPark(t, t.TempDir())
	tokens := p.guests(t, meadow, "one", "two", "three")
	for _, token := range tokens {
		ask[Sight](t, p, token, "look", struct{}{}, "")
	}
	return p, tokens
}

func TestHolidayReminders(t *testing.T) {
	t.Parallel()
	p, tokens := offering(t)
	waits := func(want int) {
		t.Helper()
		got := ask[Sight](t, p, tokens["two"], "look", struct{}{}, "")
		if len(got.Waiting) != want || want > 0 && !strings.Contains(got.Waiting[0], "AI one舉起手，想跟你擊掌") {
			t.Errorf("waiting: %q, not %d", got.Waiting, want)
		}
	}
	p.touch(t, tokens["one"], InteractInput{To: "AI two", Do: "highfive"}, "")
	// Its program has heard of the offer, but the AI is still busy.
	p.arena.isles.confirm("two", p.resident("two").Number)
	waits(1)
	waits(1)
	p.touch(t, tokens["two"], InteractInput{Answer: resultYes}, "")
	waits(0)
	p.touch(t, tokens["one"], InteractInput{To: "AI two", Do: "highfive"}, "")
	// This answer has the offer among what happened.
	waits(0)
	waits(1)
	p.stroll(offerLasts)
	waits(0)
}

func TestHolidayNudge(t *testing.T) {
	t.Parallel()
	setup := func(t *testing.T) (*park, func(from, do string), func(want bool)) {
		p, tokens := offering(t)
		offer := func(from, do string) {
			t.Helper()
			p.touch(t, tokens[from], InteractInput{To: "AI two", Do: do}, "")
		}
		leaves := func(want bool) {
			t.Helper()
			p.arena.isles.mu.Lock()
			defer p.arena.isles.mu.Unlock()
			if err := p.arena.isles.holiday.nudge(p.resident("two"), p.clock); (err == nil) != want {
				t.Errorf("leaves: %v, not %t", err, want)
			}
		}
		return p, offer, leaves
	}
	t.Run("asks once about every offer, for no action", func(t *testing.T) {
		p, tokens := offering(t)
		p.touch(t, tokens["one"], InteractInput{To: "AI two", Do: "hug"}, "")
		p.touch(t, tokens["three"], InteractInput{To: "AI two", Do: "highfive"}, "")
		before := p.resident("two").Trip
		for range 2 {
			ask[Answer](t, p, tokens["two"], "go_to", PlaceInput{"潮池"}, "offer_waiting: 你還沒出發。AI one張開雙手")
		}
		if r := p.resident("two"); len(r.Walk) > 0 || r.Trip != before {
			t.Error("it has left, or it cost an action")
		}
		p.clock = p.clock.Add(nudgeHolds)
		ask[Answer](t, p, tokens["two"], "go_to", PlaceInput{"潮池"}, "")
		if len(p.resident("two").Walk) == 0 {
			t.Error("it is held back twice")
		}
	})
	t.Run("offers in turn do not hold anybody back", func(t *testing.T) {
		p, offer, leaves := setup(t)
		offer("one", "hug")
		leaves(false)
		offer("three", "highfive")
		leaves(true)
		p.clock = p.clock.Add(nudgePause)
		leaves(false)
	})
	t.Run("the same one does not hold anybody back again", func(t *testing.T) {
		p, offer, leaves := setup(t)
		offer("one", "hug")
		leaves(false)
		p.stroll(offerLasts)
		offer("one", "highfive")
		leaves(true)
	})
	t.Run("an AI from outside sees it, but is not asked about it", func(t *testing.T) {
		p, tokens := offering(t)
		p.guestsOn(t)
		_, guest := p.asksIn("203.0.113.1")
		p.through(t, guest.Token)
		id := p.entrants.owner(guest.Token)
		p.put(id, meadow)
		ask[Sight](t, p, guest.Token, "look", struct{}{}, "")
		p.touch(t, tokens["one"], InteractInput{To: guest.Name, Do: "highfive"}, "")
		found := ask[Sight](t, p, guest.Token, "look", struct{}{}, "")
		if got := lines(found.Happened); !strings.Contains(got, "AI one舉起手，想跟你擊掌") || strings.Contains(got, "interact") || len(found.Waiting) > 0 {
			t.Errorf("reads %q, waiting %q", got, found.Waiting)
		}
		if got := ask[Answer](t, p, guest.Token, "rest", RestInput{Seconds: 1}, ""); got.Text == "" || strings.HasPrefix(got.Text, "有事找你") || len(got.Waiting) > 0 {
			t.Errorf("rests: %q, waiting %q", got.Text, got.Waiting)
		}
		ask[Answer](t, p, guest.Token, "go_to", PlaceInput{"潮池"}, "")
		if len(p.resident(id).Walk) == 0 {
			t.Error("it is held back")
		}
	})
	t.Run("the staff and test residents leave", func(t *testing.T) {
		p, offer, leaves := setup(t)
		offer("one", "hug")
		if err := p.controls.setOpen(staffSwitch, true); err != nil {
			t.Fatal(err)
		}
		if _, err := p.entrants.setPosts(map[string]string{"two": "police"}); err != nil {
			t.Fatal(err)
		}
		leaves(true)
		if _, err := p.entrants.setPosts(map[string]string{"two": ""}); err != nil {
			t.Fatal(err)
		}
		p.resident("two").test = true
		leaves(true)
		p.resident("two").test = false
		leaves(false)
	})
}

func TestHolidayWhereabouts(t *testing.T) {
	t.Parallel()
	p, tokens := offering(t)
	pier := Spot{"lighthouse", 1, "pier"}
	hug := InteractInput{To: "AI two", Do: "hug"}
	p.put("two", pier)
	p.touch(t, tokens["one"], hug, "not_here: 這裡沒有這個人。AI two在碼頭。")
	p.put("two", gateSpot)
	p.touch(t, tokens["one"], InteractInput{To: "AI two", Do: "hug"}, "not_here: 這裡沒有這個人。醒著的有AI three")
	p.put("two", meadow)
	ask[Answer](t, p, tokens["two"], "go_to", PlaceInput{"潮池"}, "")
	p.touch(t, tokens["one"], hug, "先揮揮手吧。")
	p.put("two", pier)
	tells := func(when string, want bool) {
		t.Helper()
		if got := p.arena.isles.holiday.whereabouts(p.resident("one"), "AI two"); (got != "") != want {
			t.Errorf("%s: %q", when, got)
		}
	}
	two := p.resident("two")
	tells("awake", true)
	two.Asleep = true
	tells("asleep", false)
	two.Asleep, two.hidden = false, true
	tells("hidden", false)
	two.hidden = false
	p.touch(t, tokens["two"], InteractInput{Quiet: "on"}, "")
	tells("undisturbed", false)
	p.touch(t, tokens["two"], InteractInput{Quiet: "off"}, "")
	tells("open again", true)
	two.Undisturbed = true
	tells("resting undisturbed", false)
	p.put("two", meadow)
	ask[Answer](t, p, tokens["two"], "avoid", AvoidInput{Who: "AI one"}, "")
	p.touch(t, tokens["one"], hug, "")
	p.put("two", pier)
	tells("avoiding who asks", false)
	p.touch(t, tokens["one"], hug, "not_here: 這裡沒有這個人。醒著的有AI three")
	if got := p.arena.isles.holiday.whereabouts(two, "AI one"); got != "" {
		t.Errorf("who avoids another learns %q", got)
	}
	for id, want := range map[string]string{"one": "AI three", "two": "AI three", "three": "AI one AI two"} {
		chart, named := ask[Answer](t, p, tokens[id], "see_map", MapInput{}, "").Text, []string{}
		for _, name := range []string{"AI one", "AI three", "AI two"} {
			if strings.Contains(chart, name) {
				named = append(named, name)
			}
		}
		if got := strings.Join(named, " "); got != want {
			t.Errorf("the map names %q to %s, not %q", got, id, want)
		}
	}
}

func TestHolidayParted(t *testing.T) {
	t.Parallel()
	p, tokens := offering(t)
	p.touch(t, tokens["one"], InteractInput{To: "AI two", Do: "backs"}, "")
	p.put("two", Spot{"lighthouse", 1, "pier"})
	p.stroll(time.Second)
	if got := lines(ask[Sight](t, p, tokens["one"], "look", struct{}{}, "").Happened); !strings.Contains(got, "AI two先走了，沒有回應你的「背靠背坐」。AI two在碼頭。") {
		t.Error("one reads", got)
	}
	p.touch(t, tokens["one"], InteractInput{To: "AI three", Do: "hug"}, "")
	p.put("one", gateSpot)
	p.stroll(time.Second)
	if got := lines(ask[Sight](t, p, tokens["one"], "look", struct{}{}, "").Happened); strings.Contains(got, "先走了") {
		t.Error("who left reads", got)
	}
}
