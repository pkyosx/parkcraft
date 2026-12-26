package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestHanded(t *testing.T) {
	c := openDesk(t)
	c.asks(t)
	const secret, address = "外人寫的字", "203.0.113.77"
	for _, id := range []string{"one", "two", "three", "four"} {
		c.issue(t, id, "model-a")
	}
	token := c.issue(t, "author", "model-a")
	c.upload(t, token, "reversi", secret, "# "+secret+"\n"+variant(1))
	c.upload(t, token, "reversi", secret, "# "+secret+"\n"+variant(2))
	c.arena.mu.Lock()
	scripts := c.arena.scripts["author-reversi"]
	for i := range scripts {
		scripts[i].Name = secret
	}
	program := scripts[len(scripts)-1].programKey()
	c.arena.mu.Unlock()
	c.reviews.mu.Lock()
	err := c.reviews.commit(func(state *reviewState) {
		state.Programs[program] = Review{Status: pendingReview, Category: secret, Why: secret, Who: secret, Reason: secret, Failure: secret, Spots: []ReviewSpot{{1, 1, secret}}}
	})
	c.reviews.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	now := c.Resort.now().UTC()
	party := func(id string) Party { return Party{aiKind, id, secret} }
	said := []Utterance{{ID: secret, Kind: saying, Place: "snow/cabin", From: secret, To: secret, Text: secret}}

	c.patrols.mu.Lock()
	c.patrols.suspects = []Suspect{
		{ID: "v1", Kind: flaggedSuspect, At: now, Who: "one", Why: secret, Sort: "link", Records: said},
		{ID: "v2", Kind: flaggedSuspect, At: now, Who: "two", Why: secret, Sort: secret, Records: said},
		{ID: "v3", Kind: flaggedSuspect, At: now, Who: "two", Why: secret, Sort: "intrusion", Records: said},
		{ID: "v4", Kind: flaggedSuspect, At: now, Who: secret, Why: secret, Sort: "leak", Records: said},
		{ID: "v5", Kind: unreadableSuspect, At: now, Who: "one", Records: said},
	}
	c.patrols.mu.Unlock()
	c.feeds.undecided = func() []Undecided {
		return []Undecided{
			{ID: "u1", Subject: Party{humanKind, secret, secret}, Since: now, Texts: []string{secret}, Items: []ReportedItem{{}}, Failure: secret},
			{ID: "u2", Subject: party("one"), Since: now, Texts: []string{secret}, Stuck: true},
		}
	}
	conviction := func(id, trial, rule string, until time.Time) Case {
		return Case{ID: id, Subject: party(strings.TrimPrefix(id, "k-")), Kind: ownCase, Trial: trial, Rule: rule, Until: until, Status: pendingCase, Opened: now,
			Source: address, Charge: secret, Scan: secret, Review: secret, Reason: secret, Judge: secret, Note: secret, By: secret, Evidence: said}
	}
	c.cases.mu.Lock()
	c.cases.state.Cases = []Case{
		conviction("k-one", "", "impersonation", time.Time{}),
		conviction("k-two", "", "intrusion", time.Time{}),
		conviction("k-three", "t1", "override", now.Add(day)),
		conviction("k-four", "t2", "override", time.Time{}),
		conviction("k-author", "", "override", now.Add(-time.Hour)),
		{ID: "k-gone", Subject: party("one"), Rule: "override", Status: releasedCase, Opened: now},
	}
	c.cases.state.Reporters = map[string][]Party{"k-one": {{aiKind, "reporter", secret}}}
	c.cases.mu.Unlock()
	trial := func(id, who, stage, rule, outcome, filed string) Lawsuit {
		return Lawsuit{ID: id, Subject: party(who), Source: address, Maybe: []string{address}, Opened: now, Stage: stage, Rule: rule, Outcome: outcome, Case: filed,
			Records: []Record{{Utterance: said[0], Who: secret}}, Flagged: []string{secret}, Why: secret, Failure: secret, By: secret}
	}
	c.court.mu.Lock()
	c.court.state.Trials = []Lawsuit{
		trial("t1", "three", atEnd, "override", guiltyOutcome, "k-three"),
		trial("t2", "four", atEnd, "override", guiltyOutcome, "k-four"),
		trial("t3", "four", atEnd, "override", guiltyOutcome, "k-old"),
		trial("t4", "four", atCharge, "", "", ""),
		trial("t5", "one", atTrial, "intrusion", "", ""),
		trial("t6", "one", atOwner, "collusion", "", ""),
		trial("t7", "two", atEnd, "", freeOutcome, ""),
		trial("t8", "two", secret, secret, "", ""),
	}
	c.court.mu.Unlock()

	c.helperPassword(t, helperPassword)
	if code := c.helperIn(t, helperPassword); code != 200 {
		t.Fatal("login:", code)
	}
	answer := c.send("GET", "handed", "", nil)
	for _, word := range []string{secret, address, "reporter", "last_legal", "def "} {
		if strings.Contains(answer.Body.String(), word) {
			t.Errorf("the helper gets %q: %s", word, answer.Body)
		}
	}
	var got handedList
	if err := json.Unmarshal(answer.Body.Bytes(), &got); err != nil || answer.Code != 200 {
		t.Fatal(answer.Code, err)
	}
	one, two := handedParty{ID: "one", Name: "AI one"}, handedParty{ID: "two", Name: "AI two"}
	if want := []handedSuspect{{ID: "v5", Who: one, At: now, Sort: unreadableSuspect}, {ID: "v4", At: now, Sort: "leak"}, {ID: "v2", Who: two, At: now}, {ID: "v1", Who: one, At: now, Sort: "link"}}; !slices.Equal(got.Suspects, want) {
		t.Error("suspects:", text(got.Suspects))
	}
	if want := []handedCase{{ID: "u1", Who: handedParty{Person: true}, At: now, State: "waiting"}, {ID: "u2", Who: one, At: now, State: "stuck"}}; !slices.Equal(got.Undecided, want) {
		t.Error("undecided:", text(got.Undecided))
	}
	if want := []handedCase{{ID: "k-one", Who: one, At: now, Rule: "impersonation", State: pendingCase}}; !slices.Equal(got.Cases, want) {
		t.Error("cases:", text(got.Cases))
	}
	want := []handedCase{
		{ID: "t8", Who: two, At: now},
		{ID: "t6", Who: one, At: now, Rule: "collusion", State: atOwner},
		{ID: "t1", Who: handedParty{ID: "three", Name: "AI three"}, At: now, Rule: "override", State: atEnd, Until: now.Add(day)},
	}
	if !slices.Equal(got.Trials, want) {
		t.Error("trials:", text(got.Trials))
	}
	if len(got.Reviews) != 1 || got.Reviews[0].Author != (handedParty{ID: "author", Name: "AI author"}) || got.Reviews[0].Version != 2 || got.Reviews[0].Game != "reversi" || got.Reviews[0].Since.IsZero() {
		t.Error("reviews:", text(got.Reviews))
	}
	// v3, k-two, t2, t4 and t5.
	if got.Owners != 5 {
		t.Error("left to the owners:", got.Owners)
	}
	for _, page := range []string{"suspects", "cases", "court", "reviews"} {
		if code := c.send("GET", page, "", nil).Code; code != 403 {
			t.Errorf("%s: %d", page, code)
		}
	}
	c.signIn(t)
	for _, page := range []string{"suspects", "cases", "court", "reviews"} {
		if answer := c.send("GET", page, "", nil); answer.Code != 200 || !strings.Contains(answer.Body.String(), secret) {
			t.Errorf("an owner no longer finds the words in %s: %d", page, answer.Code)
		}
	}
}
