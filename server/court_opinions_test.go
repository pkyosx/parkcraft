package main

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
)

func openOpinions(t *testing.T) (*bench, string) {
	t.Helper()
	b := openHearing(t)
	b.listens = func() bool { return true }
	id := b.caught("one", "a")
	b.rules(officerGreen, askCharge, "charge")
	return b, id
}

func (b *bench) thinks(id string, viewer int, origin, opinion string) {
	b.Helper()
	if err := b.think(id, fmt.Sprint("viewer", viewer), origin, opinion); err != nil {
		b.Fatal(err)
	}
}

func TestOpinions(t *testing.T) {
	b, id := openOpinions(t)
	refused := func(when string) {
		t.Helper()
		if err := b.think(id, "late", "203.0.113.99", "guilty"); err != errNoOpinions {
			t.Error(when, err)
		}
	}
	refused("before it starts")
	if h := b.shows(toBeHeard); h.Opinions != nil {
		t.Error("before it starts:", text(h))
	}
	b.later(hearingWait)
	if h := b.shows(atCrime); !h.Opinions.Open {
		t.Error("at the start:", text(h))
	}
	for n := range 4 {
		b.thinks(id, n, fmt.Sprint("203.0.113.", n), "guilty")
	}
	b.later(hearingSpeak)
	if h := b.shows(atJudging); !h.Opinions.Open || h.Opinions.Opinions != nil || h.Opinions.Few {
		t.Error("while the judge reads:", text(h))
	}
	b.thinks(id, 5, "203.0.113.5", "guilty")
	b.thinks(id, 5, "203.0.113.5", "not_guilty")
	if err := b.think(id, "x", "203.0.113.6", "maybe"); err == nil {
		t.Error("any word is taken")
	}
	// The judge does not wait for anybody.
	b.rules(officerLime, askVerdict, "guilty")
	refused("after the verdict")
	if h := b.shows(atResult); h.Opinions.Open || h.Opinions.Opinions == nil || *h.Opinions.Opinions != (Opinions{4, 1}) {
		t.Error("with the verdict:", text(h))
	}
	if len(b.ballots) != 0 {
		t.Error("who said what is still there")
	}
	b.restart()
	b.public, b.listens = func() bool { return true }, func() bool { return true }
	if _, err := b.decide(id, "free", "", "Alice"); err != nil {
		t.Fatal(err)
	}
	if h := b.shows(atResult); h.Opinions.Opinions == nil || *h.Opinions.Opinions != (Opinions{4, 1}) || h.Result.Outcome != "overturned" || h.Result.Name != "" {
		t.Error("after the owner took it back:", text(h))
	}
}

// The numbers go from the page together with the verdict.
func TestOpinionsGo(t *testing.T) {
	b, id := openOpinions(t)
	b.later(hearingWait + hearingSpeak)
	for n := range fewOpinions {
		b.thinks(id, n, fmt.Sprint("203.0.113.", n), "guilty")
	}
	b.rules(officerLime, askVerdict, "guilty")
	b.shows(atResult)
	b.later(hearingKept)
	if list, late := b.heard(); len(list)+len(late) != 0 {
		t.Error("still there:", text(list), text(late))
	}
}

// Whoever is let out early is no longer named beside the numbers.
func TestOpinionsLetOut(t *testing.T) {
	b, id := openOpinions(t)
	b.later(hearingWait + hearingSpeak)
	for n := range fewOpinions {
		b.thinks(id, n, fmt.Sprint("203.0.113.", n), "guilty")
	}
	b.rules(officerLime, askVerdict, "guilty")
	if h := b.shows(atResult); h.Result.Name != "one" || h.Rule == "" {
		t.Fatal(text(h))
	}
	k, _ := b.cases.holding(aiKind, "one")
	if _, err := b.cases.decide([]string{k.ID}, releasedCase, "Alice", ""); err != nil {
		t.Fatal(err)
	}
	if h := b.shows(atResult); h.Result.Name != "" || h.Rule != "" || h.Opinions.Opinions == nil {
		t.Error(text(h))
	}
}

func TestOpinionsFew(t *testing.T) {
	b, id := openOpinions(t)
	b.later(hearingWait)
	// Only three count for one network, whatever address in it they have.
	for n := range 10 {
		b.thinks(id, n, fmt.Sprintf("2001:db8:1:%d::/64", n), "guilty")
	}
	// Those three may change their minds, and nobody takes their place.
	b.thinks(id, 0, "2001:db8:1:0::/64", "not_guilty")
	b.thinks(id, 9, "2001:db8:1:9::/64", "not_guilty")
	b.thinks(id, 11, "2001:db8:2::/64", "guilty")
	b.later(hearingSpeak)
	b.rules(officerLime, askVerdict, "not_guilty")
	b.shows(atResult)
	if got := b.list()[0].Hearing.Opinions; *got != (Opinions{3, 1}) {
		t.Error(text(got))
	}
	if h := b.shows(atResult); !h.Opinions.Few || h.Opinions.Opinions != nil {
		t.Error(text(h))
	}
}

func TestOpinionsPace(t *testing.T) {
	b, id := openOpinions(t)
	b.later(hearingWait)
	for range opinionEach.Burst {
		b.thinks(id, 1, "203.0.113.1", "guilty")
	}
	if _, slow := b.think(id, "viewer1", "203.0.113.1", "guilty").(slowDown); !slow {
		t.Error("one viewer can go on without a pause")
	}
}

func TestOpinionsSwitch(t *testing.T) {
	b, id := openOpinions(t)
	b.later(hearingWait)
	b.thinks(id, 1, "203.0.113.1", "guilty")
	b.listens = func() bool { return false }
	if h := b.shows(atCrime); h.Opinions.Open || b.think(id, "a", "203.0.113.1", "guilty") != errNoOpinions {
		t.Error("still asked:", text(h))
	}
	if _, err := b.decide(id, "free", "", "Alice"); err != nil {
		t.Fatal(err)
	}
	if h := b.shows(noHearing); h.Opinions != nil || len(b.ballots) != 0 {
		t.Error("called off:", text(h), len(b.ballots))
	}
}

// Who said what goes at once when hearings are switched off.
func TestOpinionsHearingsOff(t *testing.T) {
	b, id := openOpinions(t)
	b.later(hearingWait)
	b.thinks(id, 1, "203.0.113.1", "guilty")
	b.public = func() bool { return false }
	if b.proceed(); len(b.ballots) != 0 {
		t.Error("who said what is still there")
	}
}

// No officer may read a word or a number of what viewers think, at any post.
func TestOpinionsNotForOfficers(t *testing.T) {
	read := func(crowd string) string {
		b, id := openOpinions(t)
		b.later(hearingWait)
		if crowd != "" {
			for n := range 30 {
				b.thinks(id, n, fmt.Sprint("203.0.113.", n), crowd)
			}
		}
		b.later(hearingSpeak)
		all := ""
		note := func(work *CourtWork) {
			for n := range work.Records {
				work.Records[n].At = 0
			}
			all += text(work)
		}
		note(b.rules(officerLime, askVerdict, "guilty"))
		return all
	}
	none := read("")
	for _, crowd := range []string{"guilty", "not_guilty"} {
		if got := read(crowd); got != none {
			t.Errorf("%s:\n%s\nis not\n%s", crowd, got, none)
		}
	}
}

func TestOpinionsInPark(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.at(12, 0)
	tokens := p.judges(t)
	p.issue(t, "one", "model-a")
	for _, id := range []string{hearingSwitch, opinionSwitch} {
		if err := p.controls.setOpen(id, true); err != nil {
			t.Fatal(err)
		}
	}
	listener := p.issue(t, "listener", "model-a")
	p.put("listener", hearingSpot)
	id := p.accuse(t, "one", "a")
	p.hears(t, tokens, prosecutePost, "charge", false)
	path := "/api/court/hearings/" + id + "/opinion"
	g := p.guest("203.0.113.1")
	if got := g.send("POST", path, `{"opinion":"guilty"}`); got.Code != 409 {
		t.Error("before it starts:", got.Code, got.Body)
	}
	p.clock = p.clock.Add(hearingWait)
	// Everybody gets the same answer, whether it counts or not.
	for range perHousehold + 2 {
		if got := p.guest("203.0.113.1").send("POST", path, `{"opinion":"guilty"}`); got.Code != 200 || strings.TrimSpace(got.Body.String()) != `{"mine":"guilty"}` {
			t.Error(got.Code, got.Body)
		}
	}
	for body, want := range map[string]int{`{"opinion":"x"}`: 400, `{}`: 400, `two`: 400} {
		if got := g.send("POST", path, body); got.Code != want {
			t.Error(body, got.Code, got.Body)
		}
	}
	if got := g.send("POST", "/api/court/hearings/t99/opinion", `{"opinion":"guilty"}`); got.Code != 409 {
		t.Error("another case:", got.Code)
	}
	for n := range fewOpinions {
		if got := p.guest(fmt.Sprintf("198.51.100.%d", n)).send("POST", path, `{"opinion":"not_guilty"}`); got.Code != 200 {
			t.Error(got.Code, got.Body)
		}
	}
	p.clock = p.clock.Add(hearingSpeak)
	p.hears(t, tokens, trialPost, "guilty", false)
	p.hearCourt()
	if got := p.guest("").send("GET", "/api/court/hearings", "").Body.String(); !strings.Contains(got, `"guilty":3,"not_guilty":5`) {
		t.Error("the page:", got)
	}

	// Officers are in the park too, so nothing that an AI or another page reads has it.
	for _, tool := range []string{"look", "my_status"} {
		var answer json.RawMessage
		if problem := p.use(t, listener, tool, struct{}{}, &answer); problem != "" || strings.Contains(string(answer), "opinion") || strings.Contains(string(answer), "觀眾猜") {
			t.Error(tool, problem, string(answer))
		}
	}
	for _, path := range []string{"/api/islands", "/api/live", "/api/islands/gate/1"} {
		if got := p.guest("").send("GET", path, ""); got.Code != 200 || strings.Contains(got.Body.String(), "not_guilty") || strings.Contains(got.Body.String(), "opinion") {
			t.Error(path, got.Code, got.Body)
		}
	}
	for _, h := range p.resident("listener").Events {
		if strings.Contains(h.Text, "觀眾猜") || strings.Contains(h.Text, "人數") {
			t.Error("an event tells", h.Text)
		}
	}
}

// A page of somebody else cannot make a viewer say anything.
func TestSecurityOpinionsFromOthers(t *testing.T) {
	p := openPark(t, t.TempDir())
	for _, id := range []string{courtSwitch, hearingSwitch, opinionSwitch} {
		if err := p.controls.setOpen(id, true); err != nil {
			t.Fatal(err)
		}
	}
	for header, value := range map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "https://elsewhere.example"} {
		if code := p.crossed(header, value, "/api/court/hearings/t1/opinion", `{"opinion":"guilty"}`); code != 403 {
			t.Error(header, code)
		}
	}
}

func (p *park) crossed(header, value, path, body string) int {
	req := httptest.NewRequest("POST", path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(header, value)
	answer := httptest.NewRecorder()
	p.handler.ServeHTTP(answer, req)
	return answer.Code
}
