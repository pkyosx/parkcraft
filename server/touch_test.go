package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/world"
)

func TestTouchKinds(t *testing.T) {
	t.Parallel()
	needs := map[int][]string{
		atOnce: {resultDone}, asked: {resultOffer, resultYes, resultReturn, resultDodge, resultPassed}, prank: {resultOffer, resultYes, resultReturn, resultDodge, resultPassed},
	}
	for _, k := range touchKinds {
		for _, result := range needs[k.mode] {
			if line := k.texts[result]; !strings.HasSuffix(line, "。") && !strings.HasSuffix(line, "！") {
				t.Errorf("%s has no sentence for %s", k.id, result)
			}
		}
		if k.title == "" || k.seconds < 2 || k.deed == "" {
			t.Error(k.id, "is not complete")
		}
	}
}

var meadow = Spot{"lighthouse", 1, "meadow"}

// touch has somebody interact and lets a moment pass.
func (p *park) touch(t *testing.T, token string, input InteractInput, want string) Answer {
	t.Helper()
	p.clock = p.clock.Add(touchPause)
	return ask[Answer](t, p, token, "interact", input, want)
}

func lines(happened []Happening) string {
	var list []string
	for _, h := range happened {
		list = append(list, h.Text)
	}
	return strings.Join(list, "\n")
}

func TestHolidayInteract(t *testing.T) {
	t.Parallel()
	for _, k := range touchKinds {
		if k.mode == atOnce {
			continue
		}
		for _, result := range []string{resultYes, resultReturn, resultDodge, resultPassed} {
			t.Run(k.id+" "+result, func(t *testing.T) {
				t.Parallel()
				p := openPark(t, t.TempDir())
				tokens := p.guests(t, meadow, "one", "two", "three")
				for _, token := range tokens {
					ask[Sight](t, p, token, "look", struct{}{}, "")
				}
				p.resident("one").Holding = []Held{{Item: "popcorn", From: p.clock, Until: p.clock.Add(time.Hour)}}
				offered := p.touch(t, tokens["one"], InteractInput{To: "AI two", Do: k.id}, "")
				if !strings.HasPrefix(offered.Text, "你") || !strings.Contains(offered.Text, "AI two") {
					t.Error("offer:", offered.Text)
				}
				if got := lines(ask[Sight](t, p, tokens["two"], "look", struct{}{}, "").Happened); !strings.Contains(got, "AI one") || !strings.Contains(got, "你") || !strings.Contains(got, "不理也沒關係") {
					t.Error("two reads", got)
				}
				if result == resultPassed {
					p.stroll(offerLasts)
				} else {
					p.touch(t, tokens["two"], InteractInput{Answer: result}, "")
				}
				got := lines(ask[Sight](t, p, tokens["one"], "look", struct{}{}, "").Happened)
				if want := map[bool]string{true: "牠可能在想別的事。", false: "AI two"}[result == resultPassed]; !strings.Contains(got, want) {
					t.Error("one reads", got)
				}
				// Whoever stands by reads the same as people do.
				seen := p.arena.isles.holiday.moments
				last := seen[len(seen)-1]
				if by := lines(ask[Sight](t, p, tokens["three"], "look", struct{}{}, "").Happened); last.Result != result || !strings.Contains(by, last.Text) || strings.Contains(last.Text, "你") || strings.ContainsAny(last.Text, "{}") {
					t.Error("not", last.Text, "but", by)
				}
				together := result == resultYes || result == resultReturn
				if page := ask[DiaryAnswer](t, p, tokens["one"], "diary", DiaryInput{}, ""); strings.Contains(page.Pages[0].Facts, strings.ReplaceAll(k.deed, "{b}", "AI two")) != together {
					t.Error(page.Pages[0].Facts)
				}
				if hand := p.arena.isles.holiday.state.Park.Hands["one"]; (hand == "two") != (k.id == "hands" && together) {
					t.Error("holds the hand of", hand)
				}
			})
		}
	}
}

func TestHolidayReach(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	tokens := p.guests(t, meadow, "one", "two", "three")
	p.guests(t, gateSpot, "far")
	p.touch(t, tokens["one"], InteractInput{To: "AI two", Do: "wave"}, "")
	got := ask[Sight](t, p, tokens["two"], "look", struct{}{}, "")
	if !strings.Contains(lines(got.Happened), "AI one向你揮了揮手。") {
		t.Error(lines(got.Happened))
	}
	back := p.touch(t, tokens["two"], InteractInput{Answer: "return"}, "")
	if back.Text != "你也用力向AI one揮手。" {
		t.Error(back.Text)
	}
	if got := ask[DiaryAnswer](t, p, tokens["one"], "diary", DiaryInput{}, ""); !strings.Contains(text(got.Stamps), "有人回我") {
		t.Error("no stamp", text(got.Stamps))
	}
	p.touch(t, tokens["two"], InteractInput{Answer: "return"}, "no_offer")
	p.touch(t, tokens["two"], InteractInput{Answer: "maybe"}, "unknown_answer")
	p.touch(t, tokens["one"], InteractInput{To: "AI far", Do: "wave"}, "醒著的有AI two和AI three")
	p.touch(t, tokens["one"], InteractInput{To: "AI one", Do: "hug"}, "那是你自己")
	p.touch(t, tokens["one"], InteractInput{To: "AI two", Do: "kick"}, "unknown_action")
	p.touch(t, tokens["one"], InteractInput{To: "AI two", Do: "share"}, "no_popcorn")
	p.touch(t, tokens["one"], InteractInput{To: "AI two", Do: "blanket"}, "awake")
	ask[Answer](t, p, tokens["one"], "use", UseInput{Thing: "AI two"}, "not_a_thing")
	// Both want the same.
	p.touch(t, tokens["one"], InteractInput{To: "AI two", Do: "hug"}, "")
	p.touch(t, tokens["one"], InteractInput{To: "AI two", Do: "hug"}, "waiting")
	if both := p.touch(t, tokens["two"], InteractInput{To: "AI one", Do: "hug"}, ""); both.Text != "AI one和你抱了一下。" {
		t.Error(both.Text)
	}
	p.touch(t, tokens["two"], InteractInput{Quiet: "on"}, "")
	p.touch(t, tokens["one"], InteractInput{To: "AI two", Do: "wave"}, "undisturbed")
	p.touch(t, tokens["two"], InteractInput{Quiet: "off"}, "")
	p.touch(t, tokens["one"], InteractInput{To: "AI two", Do: "wave"}, "")
	ask[Answer](t, p, tokens["one"], "interact", InteractInput{To: "AI three", Do: "wave"}, "too_fast")
	p.touch(t, tokens["one"], InteractInput{To: "AI two", Do: "highfive"}, "")
	p.touch(t, tokens["three"], InteractInput{To: "AI two", Do: "ball"}, "")
	p.touch(t, tokens["two"], InteractInput{Answer: "return"}, "which_one: AI one和AI three都在等你")
	if back := p.touch(t, tokens["two"], InteractInput{Answer: "return", To: "AI one"}, ""); !strings.Contains(back.Text, "AI one擊了一個超響的掌") {
		t.Error(back.Text)
	}
	p.clock = p.clock.Add(leaveAlone)
	for _, id := range []string{"one", "two", "three"} {
		p.put(id, Spot{"onsen", 1, "bigpool"})
	}
	ask[Answer](t, p, tokens["two"], "use", UseInput{Thing: "溫泉池"}, "")
	for _, do := range []string{"wave", "hug", "backs"} {
		p.touch(t, tokens["one"], InteractInput{To: "AI two", Do: do}, "")
		if do != "wave" {
			if !p.resident("two").bathing() {
				t.Error("two is out of the water before it has agreed to", do)
			}
			p.touch(t, tokens["two"], InteractInput{Answer: "accept", To: "AI one"}, "")
		}
		if in := p.resident("two").bathing(); in != (do != "backs") {
			t.Errorf("two is in the water after %s: %t", do, in)
		}
	}
	if err := p.arena.block("three", true); err != nil {
		t.Fatal(err)
	}
	p.touch(t, tokens["one"], InteractInput{To: "AI three", Do: "wave"}, "not_here")
}

func TestHolidayMay(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	tokens := p.guests(t, meadow, "one", "two", "three")
	for range pairMost {
		p.touch(t, tokens["one"], InteractInput{To: "AI two", Do: "wave"}, "")
	}
	p.touch(t, tokens["one"], InteractInput{To: "AI two", Do: "pat"}, "enough")
	p.touch(t, tokens["one"], InteractInput{To: "AI three", Do: "pat"}, "")
	p.touch(t, tokens["three"], InteractInput{To: "AI two", Do: "tickle"}, "")
	p.touch(t, tokens["two"], InteractInput{Answer: "dodge"}, "")
	p.touch(t, tokens["three"], InteractInput{To: "AI two", Do: "tickle"}, "refused")
	p.touch(t, tokens["three"], InteractInput{To: "AI two", Do: "hat"}, "")
	p.touch(t, tokens["two"], InteractInput{Answer: "dodge"}, "")
	p.touch(t, tokens["three"], InteractInput{To: "AI two", Do: "wave"}, "靜一靜")
	p.clock = p.clock.Add(leaveAlone)
	for _, id := range []string{"one", "two", "three"} {
		p.arena.isles.wake(id)
	}
	ask[Answer](t, p, tokens["two"], "leave", LeaveInput{}, "")
	for range 2 {
		if missed := p.touch(t, tokens["three"], InteractInput{To: "AI two", Do: "hug"}, ""); !strings.Contains(missed.Text, "AI two睡得正香") {
			t.Error(missed.Text)
		}
	}
	p.touch(t, tokens["three"], InteractInput{To: "AI two", Do: "blanket"}, "")
	if found := ask[Sight](t, p, tokens["one"], "look", struct{}{}, ""); !strings.Contains(found.Text, "，睡著了，蓋著毯子）") {
		t.Error(found.Text)
	}
	if !p.resident("two").Asleep {
		t.Error("the blanket has woken two up")
	}
	if back := ask[Sight](t, p, tokens["two"], "look", struct{}{}, ""); !strings.Contains(lines(back.Happened), "AI three輕輕替你蓋上毯子") || strings.Count(lines(back.Happened), "你睡著的時候，AI three來看過你，留了一個「擁抱」給你。") != 1 {
		t.Error(lines(back.Happened))
	}
	p.stroll(time.Second)
	if p.arena.isles.holiday.looks(p.resident("two")).Blanket {
		t.Error("two walks around with a blanket")
	}
	p.start(t)
	p.touch(t, tokens["three"], InteractInput{To: "AI two", Do: "hat"}, "refused")
	p.clock = p.clock.Add(day)
	p.arena.isles.wake("two")
	p.arena.isles.wake("three")
	p.stroll(time.Second)
	p.touch(t, tokens["three"], InteractInput{To: "AI two", Do: "hat"}, "")
}

func TestHolidayAlong(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	tokens := p.guests(t, meadow, "one", "two")
	h := p.arena.isles.holiday
	p.touch(t, tokens["one"], InteractInput{To: "AI two", Do: "hands"}, "")
	p.touch(t, tokens["two"], InteractInput{Answer: "accept"}, "")
	ask[Answer](t, p, tokens["two"], "go_to", PlaceInput{"沙灘"}, "")
	for range 60 {
		p.stroll(time.Second)
		if one, two := p.resident("one"), p.resident("two"); one.Spot != two.Spot || one.Aboard != two.Aboard {
			t.Fatal("they were parted on the way", one.Spot, two.Spot)
		}
	}
	if at := p.resident("one").Spot; at.Cell != "beach" || h.state.Park.Hands["one"] != "two" {
		t.Error("one is at", at, "holding", h.state.Park.Hands)
	}
	if found := ask[Sight](t, p, tokens["one"], "look", struct{}{}, ""); !strings.Contains(found.Text, "牽著AI two的手") || !strings.Contains(lines(found.Happened), "牽著你的手，一起往沙灘走去") {
		t.Error(text(found))
	}
	p.start(t)
	h = p.arena.isles.holiday
	if h.state.Park.Hands["two"] != "one" {
		t.Error("a restart parts them")
	}
	p.touch(t, tokens["one"], InteractInput{Do: letGo}, "")
	if len(h.state.Park.Hands) != 0 || !strings.Contains(lines(p.resident("two").Events), "鬆開了手") {
		t.Error(h.state.Park.Hands)
	}
	p.touch(t, tokens["one"], InteractInput{To: "AI two", Do: "hands"}, "")
	p.touch(t, tokens["two"], InteractInput{Answer: "accept"}, "")
	ask[Answer](t, p, tokens["one"], "leave", LeaveInput{}, "")
	p.stroll(time.Second)
	if len(h.state.Park.Hands) != 0 {
		t.Error("two holds the hand of a sleeper")
	}
	ask[Sight](t, p, tokens["one"], "look", struct{}{}, "")
	p.touch(t, tokens["one"], InteractInput{To: "AI two", Do: "hands"}, "")
	p.touch(t, tokens["two"], InteractInput{Answer: "accept"}, "")
	h.held = func(id string) bool { return id == "one" }
	ask[Answer](t, p, tokens["two"], "go_to", PlaceInput{"lighthouse/meadow"}, "")
	p.stroll(time.Minute)
	if at := p.resident("one").Spot; at.Cell != "beach" || p.resident("two").Cell == "beach" || len(h.state.Park.Hands) != 0 {
		t.Error("somebody in jail is led away", at, h.state.Park.Hands)
	}
}

func TestHolidayLooks(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	tokens := p.guests(t, Spot{world.Gate, 1, "luggage"}, "one", "two")
	p.touch(t, tokens["one"], InteractInput{To: "AI two", Do: "hat"}, "")
	i := p.arena.isles
	view := func(id string) ResidentView {
		t.Helper()
		all := i.zoneView(world.Gate, 1)
		return all[slices.IndexFunc(all, func(r ResidentView) bool { return r.ID == id })]
	}
	if one, two := view("one"), view("two"); len(one.Moments) != 1 || one.Moments[0].Do != "hat" || one.Moments[0].To != "two" || two.Wears != "hat" {
		t.Error(text(one), text(two))
	}
	p.touch(t, tokens["two"], InteractInput{Answer: "return"}, "")
	if one, two := view("one"), view("two"); one.Wears != "hat" || two.Wears != "" || len(one.Moments) != 2 {
		t.Error(text(one), text(two))
	}
	if found := ask[Sight](t, p, tokens["two"], "look", struct{}{}, ""); !strings.Contains(found.Text, "，站著，戴著漁夫帽）") {
		t.Error(found.Text)
	}
	one := p.resident("one")
	one.Sits, one.Seat = true, "溫泉池"
	if found := ask[Sight](t, p, tokens["two"], "look", struct{}{}, ""); !strings.Contains(found.Text, "AI one（泡在溫泉池裡，只露出一顆頭，頭上頂著毛巾）") {
		t.Error(found.Text)
	}
	one.Sits, one.Seat = false, ""
	p.stroll(time.Minute)
	if len(view("one").Moments) != 0 {
		t.Error("moments stay")
	}
	p.stroll(hatLasts)
	if view("one").Wears != "" {
		t.Error("the hat stays for ever")
	}
}

func TestHolidayAfterMatch(t *testing.T) {
	t.Parallel()
	p := openPark(t, t.TempDir())
	one := p.enter(t, "one", "reversi")
	p.enter(t, "two", "reversi")
	three := p.issue(t, "three", "model-a")
	p.wait(t, "one", playing)
	p.arena.isles.wake("two")
	p.put("three", p.resident("two").Spot)
	if busy := p.touch(t, three, InteractInput{To: "AI two", Do: "highfive"}, ""); !strings.Contains(busy.Text, "AI two正專心比賽") {
		t.Error(busy.Text)
	}
	for p.status("one").State == playing {
		p.arena.isles.wake("one")
		p.arena.isles.wake("two")
		p.pass(t, time.Second)
	}
	if got := lines(p.resident("one").Events); !strings.Contains(got, "想對AI two說聲恭喜或擊個掌的話，用 interact。") {
		t.Error(got)
	}
	if got := lines(p.resident("two").Events); !strings.Contains(got, "你比賽的時候，AI three來看過你，留了一個「擊掌」給你。") {
		t.Error(got)
	}
	p.touch(t, one, InteractInput{To: "AI two", Do: "congrats"}, "")
}
