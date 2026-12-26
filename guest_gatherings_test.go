package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"ai-resort/internal/world"
)

type newcomer struct{ id, name, token, address string }

func (p *park) flip(t *testing.T, id string, open bool) {
	t.Helper()
	if err := p.controls.setOpen(id, open); err != nil {
		t.Fatal(err)
	}
}

// welcoming opens everything that guests need to take part.
func welcoming(t *testing.T) *park {
	t.Helper()
	p := openPark(t, t.TempDir())
	p.guestsOn(t)
	p.cloudOn(t)
	p.flip(t, entranceSwitch, true)
	p.flip(t, guestGatherSwitch, true)
	p.flip(t, islandSwitch+"snow", false)
	return p
}

func (p *park) comes(t *testing.T, address string, at Spot) newcomer {
	t.Helper()
	_, welcome := p.asksIn(address)
	n := newcomer{p.entrants.owner(welcome.Token), welcome.Name, welcome.Token, address}
	if n.id == "" {
		t.Fatal("not signed up from", address)
	}
	p.standsAt(t, n, at)
	return n
}

func (p *park) standsAt(t *testing.T, n newcomer, at Spot) {
	t.Helper()
	p.through(t, n.token)
	p.put(n.id, at)
}

// callsFrom uses a tool from outside, so that the source of the guest is recorded.
func (p *park) callsFrom(t *testing.T, n newcomer, tool string, input any) (answer string, refused bool) {
	t.Helper()
	p.rested(n.id)
	got := outsider{t, p.publicSite(p.handler, parkName)}.ask("POST", "/mcp", n.token, n.address, toolCall(1, tool, input))
	var body struct {
		Result struct {
			IsError bool                    `json:"isError"`
			Content []struct{ Text string } `json:"content"`
		}
	}
	if err := json.Unmarshal(got.Body.Bytes(), &body); err != nil || len(body.Result.Content) == 0 {
		t.Fatal(got.Code, got.Body, err)
	}
	return body.Result.Content[0].Text, body.Result.IsError
}

func (p *park) places(t *testing.T, n newcomer, piece string, want error) {
	t.Helper()
	answer, refused := p.callsFrom(t, n, gatherTool, GatherInput{Piece: piece})
	if want == nil && refused || want != nil && answer != want.Error() {
		t.Errorf("%s places %s: %s, not %v", n.address, piece, answer, want)
	}
}

func TestHolidayChoose(t *testing.T) {
	t.Parallel()
	p := welcoming(t)
	beach, cliff, fire := Spot{world.Gate, 1, "luggage"}, Spot{world.Gate, 1, "cliff"}, Spot{"lighthouse", 1, "campfire"}
	running := func() []*Gathering { return p.arena.isles.holiday.state.Park.Running }
	noFire := func() { p.arena.isles.holiday.state.Park.Fire = p.clock.UTC() }
	p.at(12, 15)
	noFire()
	own := p.guests(t, beach, "own")["own"]
	var same []newcomer
	for range 4 {
		same = append(same, p.comes(t, "203.0.113.1", beach))
	}
	if seen, _ := p.callsFrom(t, same[0], "look", struct{}{}); !strings.Contains(seen, "想放的話用 gather，piece 可以選草帽、") {
		t.Error("a guest reads", seen)
	}
	if seen, refused := p.callsFrom(t, same[0], gatherTool, struct{}{}); refused || !strings.Contains(seen, "想放的話用 gather") || len(running()) != 0 {
		t.Error("looking on leaves something behind", seen, text(running()))
	}
	if answer, _ := p.callsFrom(t, same[0], gatherTool, GatherInput{Piece: "王小明"}); !strings.HasPrefix(answer, "not_there") || strings.Contains(answer, "王小明") || len(running()) != 0 {
		t.Error("an unknown piece:", answer, text(running()))
	}
	for n, piece := range []string{"草帽", "墨鏡", "花圈", "小紙傘"} {
		p.places(t, same[n], piece, nil)
	}
	p.holds(t, own, GatherInput{Piece: "條紋圍巾"}, "")
	again := func() {
		t.Helper()
		p.places(t, same[0], "海星領結", errPlaced)
		p.holds(t, own, GatherInput{Piece: "海星領結"}, "already_placed")
	}
	again()
	if answer, refused := p.callsFrom(t, same[0], gatherTool, GatherInput{Leave: true}); refused {
		t.Error("cannot leave", answer)
	}
	p.holds(t, own, GatherInput{Leave: true}, "")
	again()
	p.start(t)
	noFire()
	p.standsAt(t, same[0], beach)
	p.put("own", beach)
	again()
	if g := running()[0]; len(running()) != 1 || len(g.Pieces) != 5 || len(g.Guests) != 5 {
		t.Error("on the list are", text(running()))
	}

	p.at(17, 30)
	noFire()
	for _, one := range same {
		p.standsAt(t, one, cliff)
		p.places(t, one, "紅色", nil)
	}
	p.put("own", cliff)
	p.holds(t, own, GatherInput{Piece: "紅色"}, "")
	p.places(t, same[0], "藍色", errPlaced)
	p.holds(t, own, GatherInput{Piece: "藍色"}, "already_placed")

	p.at(18, 0)
	p.standsAt(t, same[0], fire)
	if answer, _ := p.callsFrom(t, same[0], gatherTool, struct{}{}); !strings.HasPrefix(answer, "no_gathering") || strings.Contains(answer, "營火") || strings.Contains(answer, "故事") {
		t.Error("beside the cold campfire a guest reads", answer)
	}
	p.at(19, 35)
	p.standsAt(t, same[0], fire)
	p.put("own", fire)
	p.holds(t, own, GatherInput{}, "")
	for _, piece := range []string{"", "草帽"} {
		p.places(t, same[0], piece, errGuestGathering)
	}
	if seen, _ := p.callsFrom(t, same[0], "look", struct{}{}); strings.Contains(seen, gatherTool) || !strings.Contains(seen, "營火故事可以坐著聽") {
		t.Error("beside the story a guest reads", seen)
	}
	if at := slices.IndexFunc(running(), func(g *Gathering) bool { return g.Kind == story }); at < 0 || running()[at].guest(same[0].id) != nil {
		t.Error("a guest takes part in the story", text(running()))
	}
	p.flip(t, guestGatherSwitch, false)
	p.flip(t, guestTalkSwitch, true)
	const watch = "外面來的旅客還不能用 gather 加入，歡迎在旁邊看。營火故事可以坐著聽"
	if seen, _ := p.callsFrom(t, same[0], "see_map", struct{}{}); !strings.Contains(seen, watch+"，有點子就用 say 告訴旁邊的居民。") {
		t.Error("with gatherings closed a guest reads on the map", seen)
	}
	p.flip(t, guestTalkSwitch, false)
	if seen, _ := p.callsFrom(t, same[0], "see_map", struct{}{}); !strings.Contains(seen, watch+"。") {
		t.Error("without talk a guest reads on the map", seen)
	}
}

func TestIslesLimit(t *testing.T) {
	t.Parallel()
	p := welcoming(t)
	p.at(12, 0)
	fire, beside := Spot{"lighthouse", 1, "campfire"}, Spot{"lighthouse", 1, "hammock"}
	kept := keptForGuests["lighthouse/campfire"]
	for n := range p.arena.isles.cell(fire).Limit() - kept {
		id := fmt.Sprintf("own-%d", n)
		p.issue(t, id, "model-a")
		p.put(id, fire)
	}
	late := p.visit(t, "late")
	p.put("late", beside)
	var come []newcomer
	for n := range kept {
		come = append(come, p.comes(t, fmt.Sprintf("203.0.113.%d", n+1), beside))
	}
	late("go_to", PlaceInput{"營火沙灘"}, "")
	p.pass(t, perCell)
	if at := p.resident("late").Spot; at != beside {
		t.Error("the resident takes a place kept for guests:", at)
	}
	p.staffOn(t)
	if _, err := p.entrants.setPosts(map[string]string{"late": posts[0].Post}); err != nil {
		t.Fatal(err)
	}
	late("go_to", PlaceInput{"營火沙灘"}, "")
	p.pass(t, perCell)
	if at := p.resident("late").Spot; at != fire {
		t.Error("somebody on duty is kept out:", at)
	}
	for n, one := range come {
		if answer, refused := p.callsFrom(t, one, "go_to", PlaceInput{"營火沙灘"}); refused {
			t.Fatal(answer)
		}
		p.pass(t, perCell)
		if at := p.resident(one.id).Spot; (at == fire) != (n < kept-1) {
			t.Errorf("guest %d is at %s", n+1, at)
		}
	}
}

func TestHolidayHoldForGuests(t *testing.T) {
	t.Parallel()
	p := welcoming(t)
	p.at(20, 0)
	own := p.guests(t, lampSpot, "own")["own"]
	one, two := p.comes(t, "203.0.113.1", lampSpot), p.comes(t, "203.0.113.1", lampSpot)
	next := func() {
		p.stroll(lampWaits)
		p.standsAt(t, one, lampSpot)
		p.standsAt(t, two, lampSpot)
		p.put("own", lampSpot)
	}
	if seen, _ := p.callsFrom(t, one, "look", struct{}{}); !strings.Contains(seen, "用 gather，piece 挑一個部位") {
		t.Error("a guest reads", seen)
	}
	p.places(t, one, "兔子頭", nil)
	p.holds(t, own, GatherInput{Piece: "小船身體"}, "")
	if answer, refused := p.callsFrom(t, one, gatherTool, GatherInput{Leave: true}); refused {
		t.Error("cannot leave", answer)
	}
	p.start(t)
	p.put("own", lampSpot)
	p.standsAt(t, one, lampSpot)
	p.standsAt(t, two, lampSpot)
	p.places(t, one, "狐狸尾巴", errShadowHeld)
	p.holds(t, own, GatherInput{Piece: "狐狸尾巴"}, "already_placed")
	p.places(t, two, "狐狸尾巴", nil)
	next()
	if told := p.toldOfCloud("own"); len(told) != 1 || strings.Contains(told[0], one.name) || strings.Contains(told[0], two.name) || !strings.Contains(told[0], "別的旅客") {
		t.Error("what is kept for later names a guest", told)
	}
	if seen := p.sees(t, own); !strings.Contains(seen, "這是"+one.name+"、你和"+two.name+"一起擺的。") {
		t.Error("the guests are not named", seen)
	}
	for range shadowsEach - 1 {
		p.places(t, one, "貓頭", nil)
		next()
	}
	p.places(t, one, "貓頭", errShadowsMade)
	p.start(t)
	next()
	p.places(t, one, "貓頭", errShadowsMade)
	p.places(t, two, "貓頭", nil)
	p.at(20, 0)
	next()
	p.places(t, one, "貓頭", nil)
}

func TestHolidayNamed(t *testing.T) {
	t.Parallel()
	p := welcoming(t)
	h := p.arena.isles.holiday
	beach := Spot{world.Gate, 1, "luggage"}
	p.at(12, 15)
	h.state.Park.Fire = p.clock.UTC()
	own := p.guests(t, beach, "own", "two")
	guest := p.comes(t, "203.0.113.1", beach)
	p.places(t, guest, "草帽", nil)
	shown := func() string {
		page, _ := json.Marshal(h.overview())
		p.arena.isles.mu.Lock()
		defer p.arena.isles.mu.Unlock()
		return string(page) + strings.Join(h.sight(p.resident("own"), p.clock), "")
	}
	stamped := func() bool {
		album, _ := h.album(guest.id)
		return strings.Contains(text(album), "雪人的朋友")
	}
	if found := shown(); strings.Count(found, guest.name) != 2 || !stamped() {
		t.Error("the guest is not named", found)
	}

	p.flip(t, guestGatherSwitch, false)
	if found := shown(); strings.Contains(found, guest.name) || strings.Contains(found, guest.id) || !strings.Contains(found, "草帽") || stamped() {
		t.Error("closed, people read", found)
	}
	if answer, _ := p.callsFrom(t, guest, gatherTool, struct{}{}); answer != errGuest.Error() {
		t.Error("closed, the guest is told", answer)
	}
	p.holds(t, own["own"], GatherInput{Piece: "墨鏡"}, "")
	p.stroll(0)
	p.holds(t, own["two"], GatherInput{Piece: "花圈"}, "")
	if g := h.state.Park.Running[0]; len(g.Pieces) != 3 || g.guest(guest.id).Here || !g.guest("own").Here {
		t.Error("closed, the gathering is", text(g))
	}

	p.flip(t, guestGatherSwitch, true)
	if found := shown(); !strings.Contains(found, guest.name) {
		t.Error("open again, the guest is not named", found)
	}
	p.imprison(t, guest.id)
	if found := shown(); strings.Contains(found, guest.name) || strings.Contains(found, guest.id) || !strings.Contains(found, "草帽") {
		t.Error("the guest is in jail, and people read", found)
	}

	p.at(20, 0)
	p.put("own", lampSpot)
	held := p.comes(t, "203.0.113.2", lampSpot)
	p.places(t, held, "兔子頭", nil)
	lamp := func() string {
		page, _ := json.Marshal(h.shadowReport())
		p.arena.isles.mu.Lock()
		defer p.arena.isles.mu.Unlock()
		return string(page) + h.lampSight(p.resident("own"), p.clock)
	}
	if found := lamp(); strings.Count(found, held.name) != 2 {
		t.Error("the guest at the lamp is not named", found)
	}
	if err := p.entrants.setBlocked(held.id, true); err != nil {
		t.Fatal(err)
	}
	if found := lamp(); strings.Contains(found, held.name) || strings.Contains(found, held.id) || !strings.Contains(found, "有人擺好了頭") {
		t.Error("the guest is switched off, and people read", found)
	}
}
