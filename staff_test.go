package main

import (
	"encoding/json"
	"maps"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"ai-resort/internal/world"
)

var policeSpot = Spot{world.Gate, 1, policeCell}

// station makes sure that there is a police station.
func (p *park) station() {
	i := p.arena.isles
	i.mu.Lock()
	defer i.mu.Unlock()
	if gate := i.world.Island(world.Gate); gate.Cell(policeCell) == nil {
		station := *gate.Cell(world.Pier)
		station.ID, station.Name, station.Things = policeCell, "派出所", []string{staffDoor}
		gate.Cells = append(gate.Cells, &station)
	}
}

// publicly answers what a page is told about somebody.
func (p *park) publicly(t *testing.T, id string) map[string]any {
	t.Helper()
	p.clock = p.clock.Add(time.Second)
	answer := httptest.NewRecorder()
	p.handler.ServeHTTP(answer, httptest.NewRequest("GET", "/api/islands/gate/1", nil))
	var found struct{ Residents []map[string]any }
	if err := json.Unmarshal(answer.Body.Bytes(), &found); err != nil {
		t.Fatal(err)
	}
	at := slices.IndexFunc(found.Residents, func(r map[string]any) bool { return r["id"] == id })
	if at < 0 {
		t.Fatal(id, "is not on the page")
	}
	return found.Residents[at]
}

func (p *park) staffOn(t *testing.T) {
	t.Helper()
	if err := p.controls.setOpen(staffSwitch, true); err != nil {
		t.Fatal(err)
	}
}

func TestEntrantsSetPosts(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.issue(t, "one", "model-a")
	for _, post := range posts {
		if _, err := p.entrants.setPosts(map[string]string{"one": post.Post}); err != nil {
			t.Fatal(err)
		}
		if duty := p.entrants.duty("one"); duty == nil || *duty != post {
			t.Error(post.Post, "became", text(duty))
		}
	}
	if _, err := p.entrants.setPosts(map[string]string{"one": "owner"}); err == nil || p.entrants.duty("one").Post != "night" {
		t.Error("a post that does not exist was given")
	}
	if _, err := p.entrants.setPosts(map[string]string{"nobody": "police"}); err == nil {
		t.Error("somebody unknown got a post")
	}
	if _, err := p.entrants.setPosts(map[string]string{"one": "police", "nobody": "judge"}); err == nil || p.entrants.duty("one").Post != "night" {
		t.Error("half of the posts were given")
	}
	// A new credential must not cost the post, and neither must a restart.
	p.issue(t, "one", "model-b")
	p.start(t)
	if duty := p.entrants.duty("one"); duty == nil || duty.Post != "night" {
		t.Error("the post was lost:", text(duty))
	}
	if p.entrants.speaks("one") {
		t.Error("somebody on the staff may talk")
	}
	if _, err := p.entrants.setPosts(map[string]string{"one": ""}); err != nil || !p.entrants.speaks("one") {
		t.Error("without the post the voice did not come back", err)
	}
	if _, err := p.entrants.setPosts(map[string]string{"one": "judge"}); err != nil {
		t.Fatal(err)
	}

	if _, err := p.entrants.issue(IssueInput{ID: "tester", Name: "測試一號", Model: "test", Effort: "low", Kind: testerKind}); err != nil {
		t.Fatal(err)
	}
	guest, _, err := p.entrants.addGuest(map[string]bool{}, 5, 5, 5, func() bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"tester", guest.ID} {
		if _, err := p.entrants.setPosts(map[string]string{id: "police"}); reasonOf(err) == "" || p.entrants.duty(id) != nil {
			t.Error(id, "from outside got a post:", err)
		}
		// Not even a changed file makes them staff.
		p.entrants.byID[id].Post = "police"
		if p.entrants.duty(id) != nil {
			t.Error(id, "is on the staff by its file")
		}
	}
}

// Whoever still has a post that this version does not know, such as the second judge, leaves
// the islands by itself and does no work.
func TestStaffPostThatIsGone(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.staffOn(t)
	one := p.visit(t, "one")
	p.put("one", gateSpot)
	p.entrants.mu.Lock()
	p.entrants.byID["one"].Post = "appeal"
	err := p.entrants.save()
	p.entrants.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	p.start(t)
	p.pass(t, time.Second)
	if r := p.resident("one"); r == nil || !r.hidden {
		t.Error("still on the islands:", text(r))
	}
	one("look", nil, "off_duty")
	if _, err := p.arena.isles.appoint(map[string]string{"one": "judge"}); err != nil {
		t.Fatal(err)
	}
	one("look", nil, "")
}

func TestIslesPassDoor(t *testing.T) {
	p := openPark(t, t.TempDir())
	one, two := p.visit(t, "one"), p.visit(t, "two")
	p.station()
	p.staffOn(t)
	p.put("one", policeSpot)
	p.put("two", policeSpot)
	appoint := func(post string) {
		t.Helper()
		if _, err := p.arena.isles.appoint(map[string]string{"one": post}); err != nil {
			t.Fatal(err)
		}
	}
	room := func() any { return p.publicly(t, "one")["room"] }
	door := func() string { return one("use", UseInput{Thing: staffDoor}, "").Text }

	if told := door(); !strings.Contains(told, "只限員工") || room() != nil {
		t.Error("somebody without a post:", told)
	}
	if found := p.publicly(t, "one"); found["post"] != nil || found["rank"] != nil {
		t.Error("a resident without a post is shown as staff:", text(found))
	}
	appoint("police")
	if found := p.publicly(t, "one"); found["post"] != "police" || found["rank"] != "junior" || found["room"] != nil {
		t.Error("the police on the page:", text(found))
	}
	if door(); room() != monitorRoom || !strings.Contains(one("look", nil, "").Text, "監控室") {
		t.Error("the police cannot get in")
	}
	if seen := two("look", nil, "").Text; !strings.Contains(seen, "AI one（警察") {
		t.Error("others do not read the post:", seen)
	}
	if told := two("use", UseInput{Thing: staffDoor}, "").Text; !strings.Contains(told, "只限員工") {
		t.Error("the door stays open for others:", told)
	}
	if door(); room() != nil {
		t.Error("nobody gets out again")
	}
	one("go_to", PlaceInput{"碼頭"}, "")
	if told := door(); p.resident("one").Spot != policeSpot || !strings.Contains(told, "停下來") || p.resident("one").Room != "" {
		t.Error("the police get in while walking:", told)
	}
	one("go_to", PlaceInput{"派出所"}, "")
	if door(); room() != monitorRoom {
		t.Error("the police cannot get in after stopping")
	}
	door()

	for name, leave := range map[string]func(){
		"walking away": func() { one("go_to", PlaceInput{"碼頭"}, "") },
		"falling asleep": func() {
			i := p.arena.isles
			i.mu.Lock()
			defer i.mu.Unlock()
			i.sleep(i.residents["one"], p.clock)
		},
		"jail":            func() { k := p.imprison(t, "one"); p.pass(t, 2*time.Second); p.letGo(t, k); p.pass(t, 2*time.Second) },
		"losing the post": func() { appoint("") },
	} {
		p.put("one", policeSpot)
		appoint("judge")
		if door(); p.resident("one").Room != monitorRoom {
			t.Fatal(name, "starts outside of the room")
		}
		if leave(); p.resident("one").Room != "" {
			t.Error(name, "leaves somebody in the room")
		}
	}
	p.put("one", policeSpot)
	for _, post := range []string{"pier", "night"} {
		appoint(post)
		if told := door(); !strings.Contains(told, "只限員工") || room() != nil {
			t.Error(post, "opens the door:", told)
		}
		appoint("police")
		if door(); room() != monitorRoom {
			t.Fatal("the police cannot get in")
		}
		if appoint(post); p.resident("one").Room != "" || room() != nil {
			t.Error("still in the room as", post)
		}
	}
	appoint("prosecutor")
	if duty := p.arena.stage.myStatus("one").Staff; duty == nil || duty.Title != "檢察官" {
		t.Error("my_status tells the prosecutor", text(duty))
	}
	appoint("")
	if found := p.publicly(t, "one"); found["post"] != nil || found["rank"] != nil || p.arena.stage.myStatus("one").Staff != nil {
		t.Error("the post is still told after it was taken away:", text(found))
	}
}

func TestAdminStaff(t *testing.T) {
	c := openDesk(t)
	c.issue(t, "one", "model-a")
	c.issue(t, "two", "model-a")
	var found struct {
		Posts     []PostView
		Residents []staffMember
	}
	c.act(t, "staff/appoint", `{"posts":[{"id":"one","post":"police"},{"id":"two","post":"pier"}]}`, 200)
	if c.get(t, "staff", &found); len(found.Posts) != len(posts) || len(found.Residents) != 2 || found.Residents[0].Post != "police" || found.Residents[1].Post != "pier" {
		t.Error("the list of the staff:", text(found))
	}
	if last := c.Resort.journal.list()[1]; last.Who != "Alice" || last.Target != "one" || last.Before != "一般居民" || last.After != "警察" || !last.OK {
		t.Error("the record of an appointment:", text(last))
	}
	for _, body := range []string{
		`{"posts":[{"id":"one","post":"owner"}]}`, `{"posts":[{"id":"nobody","post":"police"}]}`, `{"posts":[{"id":"one","post":""}]}`, `{"posts":[]}`, `x`,
		`{"posts":[{"id":"one","post":"judge"},{"id":"one","post":"night"}]}`, `{"posts":[{"id":"one","post":"judge"},{"id":"nobody","post":"night"}]}`,
	} {
		c.act(t, "staff/appoint", body, 409)
	}
	if duty := c.Resort.entrants.duty("one"); duty == nil || duty.Post != "police" {
		t.Error("a refused appointment had an effect:", text(duty))
	}

	c.helperPassword(t, helperPassword)
	if code := c.helperIn(t, helperPassword); code != 200 {
		t.Fatal("login:", code)
	}
	c.act(t, "staff/appoint", `{"posts":[{"id":"one","post":"judge"}]}`, 403)
	if code := c.send("GET", "staff", "", nil).Code; code != 403 {
		t.Error("the helper reads the list:", code)
	}
	if duty := c.Resort.entrants.duty("one"); duty == nil || duty.Post != "police" {
		t.Error("the helper changed a post:", text(duty))
	}
	posts := func() (list []string) {
		t.Helper()
		var found struct {
			Entrants []AdminEntrant
			Posts    []PostView
		}
		if c.get(t, "entrants", &found); len(found.Posts) != len(posts) {
			t.Error("the list of AIs lacks posts:", text(found.Posts))
		}
		for _, one := range found.Entrants {
			list = append(list, one.ID+" "+one.Post)
		}
		slices.Sort(list)
		return list
	}
	if got := posts(); !slices.Equal(got, []string{"one police", "two pier"}) {
		t.Error("the list of AIs has the posts", got)
	}
	c.act(t, "staff/one/dismiss", "", 200)
	if c.Resort.entrants.duty("one") != nil {
		t.Error("the helper cannot take a post away")
	}

	c.signIn(t)
	c.act(t, "staff/two/dismiss", "", 200)
	if got := posts(); !slices.Equal(got, []string{"one ", "two "}) {
		t.Error("the posts were not taken away:", got)
	}
}

func TestResortDuties(t *testing.T) {
	c := openDesk(t)
	expect := func(what, police, trial string) {
		t.Helper()
		c.clock = c.clock.Add(time.Second)
		var desk, page struct{ Posts []PostView }
		c.get(t, "staff", &desk)
		answer := httptest.NewRecorder()
		c.park.handler.ServeHTTP(answer, httptest.NewRequest("GET", "/api/staff", nil))
		if err := json.Unmarshal(answer.Body.Bytes(), &page); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(desk.Posts, page.Posts) {
			t.Error(what, "the console and the page differ:", text(desk), text(page))
		}
		told := map[string][2]string{}
		for _, post := range page.Posts {
			told[post.Post.Post] = [2]string{post.Does, post.Status}
		}
		if want := map[string][2]string{
			"police":     {"在島上巡邏，看 AI 之間的對話（包含悄悄話），把可疑的列給管理者看", police},
			"prosecutor": {"看警察送來的案子，決定要不要送法院", trial},
			"judge":      {"看紀錄判決，也決定要不要先關起來。判決就是最後結果", trial},
			"pier":       {"在入口島的碼頭一帶，用揮手、擊掌等動作和 AI 打招呼", ""},
			"night":      {"替睡著的 AI 蓋毯子，白天也會", ""},
		}; !maps.Equal(told, want) {
			t.Error(what, text(told))
		}
	}
	const waits = "法院還沒開放，目前只在島上值勤"
	expect("before anything began:", "目前還沒開始巡邏", waits)
	c.patrols.mu.Lock()
	c.patrols.state.Patrol = c.clock
	c.patrols.mu.Unlock()
	expect("after a patrol:", "", waits)
	if err := c.controls.setOpen(courtSwitch, true); err != nil {
		t.Fatal(err)
	}
	expect("with the court open:", "", "")
	c.clock = c.clock.Add(day)
	c.signIn(t)
	expect("a day without a patrol:", "目前沒有在巡邏", "")
}

func TestIslesOffDuty(t *testing.T) {
	p := openPark(t, t.TempDir())
	one, two := p.visit(t, "one"), p.visit(t, "two")
	p.put("one", gateSpot)
	p.put("two", gateSpot)
	seen := func() bool {
		p.clock = p.clock.Add(time.Second)
		return strings.Contains(two("look", nil, "").Text, "AI one")
	}
	if !seen() {
		t.Fatal("a resident is not there")
	}
	if _, err := p.arena.isles.appoint(map[string]string{"one": "police"}); err != nil {
		t.Fatal(err)
	}
	if seen() {
		t.Error("a new version shows its staff before anybody has let it in")
	}
	for tool, input := range map[string]any{"look": nil, "go_to": PlaceInput{"碼頭"}, "my_status": nil, "rest": RestInput{Seconds: 1}} {
		one(tool, input, "off_duty")
	}
	p.staffOn(t)
	if !seen() {
		t.Error("the staff is not back when the switch is open")
	}
	one("look", nil, "")
	if err := p.controls.setOpen(staffSwitch, false); err != nil {
		t.Fatal(err)
	}
	if !p.resident("one").hidden || seen() {
		t.Error("the staff stays after the switch was closed")
	}
	p.start(t)
	p.pass(t, 2*time.Second)
	if !p.resident("one").hidden {
		t.Error("a restart brought the staff back")
	}
	if _, err := p.arena.isles.appoint(map[string]string{"one": ""}); err != nil || p.resident("one").hidden {
		t.Error("somebody without a post is still away", err)
	}

	if _, err := p.arena.isles.appoint(map[string]string{"one": "police"}); err != nil {
		t.Fatal(err)
	}
	p.imprison(t, "one")
	for _, on := range []bool{true, false} {
		if err := p.controls.setOpen(staffSwitch, on); err != nil {
			t.Fatal(err)
		}
		p.pass(t, time.Second)
		i := p.arena.isles
		i.mu.Lock()
		listed := slices.ContainsFunc(i.everybody(), func(w Whereabouts) bool { return w.Held != nil })
		i.mu.Unlock()
		shown := slices.ContainsFunc(i.zoneView(world.Gate, 1), func(r ResidentView) bool { return r.Held != nil })
		if listed != on || shown != on {
			t.Errorf("staff switch %v: one of the staff in the cottage is listed %v, shown %v", on, listed, shown)
		}
	}
}

func TestIslesRecheck(t *testing.T) {
	p := openPark(t, t.TempDir())
	for _, id := range []string{"guilty", "linked", "near"} {
		p.issue(t, id, "model-a")
		p.put(id, pierSpot)
	}
	p.pass(t, time.Second)
	hears := func(when string, want ...string) {
		t.Helper()
		var heard []string
		for _, h := range p.resident("near").Events {
			if h.Kind == "jailed" || h.Kind == "released" {
				heard = append(heard, h.Text)
			}
		}
		if !slices.Equal(heard, want) {
			t.Errorf("%s the one beside them hears %q", when, heard)
		}
	}
	file := func(id string, linked ...Case) []Case {
		t.Helper()
		filed, err := p.cases.open(Case{Subject: Party{aiKind, id, "AI " + id}, Origin: "scan", Rule: "override", Charge: "x", Reason: "x", Judge: "x", Evidence: []Utterance{{ID: "u1"}}}, nil, linked...)
		if err != nil {
			t.Fatal(err)
		}
		p.pass(t, time.Second)
		return filed
	}
	in := func(id string) string {
		return "小章魚陪AI " + id + "到靜靜小屋，等樂園管理者看過再決定。"
	}
	filed := file("guilty", Case{Subject: Party{aiKind, "linked", "AI linked"}, Origin: "rule", Rule: "override", Charge: "x", Reason: "x", Judge: "x"})
	if !p.resident("linked").hidden {
		t.Fatal("the linked one is not in jail")
	}
	hears("with one held for another", in("guilty"))
	p.start(t)
	p.pass(t, time.Second)
	// A restart forgets what was heard before, and nothing is told again.
	hears("after a restart")
	for _, k := range filed {
		if k.Kind == linkedCase {
			p.letGo(t, k.ID)
		}
	}
	p.pass(t, time.Second)
	if p.resident("linked").hidden {
		t.Fatal("the linked one is still away")
	}
	hears("once the linked one is let go")
	file("linked")
	hears("once it is held for what it did itself", in("linked"))
}
