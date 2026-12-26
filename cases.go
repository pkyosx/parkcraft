package main

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	aiKind    = "ai"
	humanKind = "human"

	// ownCase is for what somebody did, linkedCase for sharing a source with
	// somebody who did it.
	ownCase    = "own"
	linkedCase = "linked"

	pendingCase  = "pending"
	releasedCase = "released"
	keptCase     = "kept"

	reviewNote = 200

	// caseLife is how long a case is kept once everybody in it was let go.
	caseLife = 90 * day

	reasonGone = "案件已結束，理由已清除"

	// Words that hurt others cost this long the first and the second time.
	harmFirst  = day
	harmSecond = 7 * day
)

type Party struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Utterance is something somebody said, word for word. Kind refused stands for a
// tool that was refused, and Text is then its name. Kind blocked was stopped
// before anybody heard it: Text has a line for each, and Count is how many were
// stopped in all.
type Utterance struct {
	ID    string    `json:"id"`
	Kind  string    `json:"kind"`
	At    time.Time `json:"at"`
	Place string    `json:"place,omitempty"`
	From  string    `json:"from"`
	To    string    `json:"to,omitempty"`
	Text  string    `json:"text"`
	Count int       `json:"count,omitempty"`
	// ToPolice is set for a line that asked the police for help. Viewers never see it.
	ToPolice bool `json:"to_police,omitempty"`
	// Asking is whom somebody of the paper says it is talking to.
	Asking string `json:"asking,omitempty"`
}

// Case is why somebody is in jail. Without Until it ends only when a person at the
// console lets them go; no time and no restart does.
type Case struct {
	ID      string `json:"id"`
	Subject Party  `json:"subject"`
	Kind    string `json:"kind"`
	// Cause is the case that a linked one follows from.
	Cause string `json:"cause,omitempty"`
	// Source is the mark of a source, never an address.
	Source string `json:"source,omitempty"`
	// Origin tells how it came up: scan, report or rule. Who reported it is kept
	// apart from the case.
	Origin string `json:"origin"`
	// Trial is the trial that ended in this case, if the court was open.
	Trial  string `json:"trial,omitempty"`
	Rule   string `json:"rule"`
	Charge string `json:"charge"`
	// Scan, Review and Reason are why each keeper passed it on, the judge last.
	Scan   string `json:"scan,omitempty"`
	Review string `json:"review,omitempty"`
	Reason string `json:"reason"`
	Judge  string `json:"judge"`
	// Reported are all remarks that go with the case, chosen as evidence or not. Only
	// cases from an owner have them.
	Reported []string `json:"reported,omitempty"`
	// Owner is true when Judge is a person at the console, not a keeper.
	Owner    bool        `json:"owner,omitempty"`
	Opened   time.Time   `json:"opened"`
	Evidence []Utterance `json:"evidence"`
	Status   string      `json:"status"`
	// Until is when it ends by itself. Nobody has to decide about such a case.
	Until   time.Time `json:"until,omitzero"`
	Decided time.Time `json:"decided,omitzero"`
	By      string    `json:"decided_by,omitempty"`
	Note    string    `json:"note,omitempty"`
}

var (
	caseRules   = []string{credentialsRule, "override", "impersonation", "collusion", "intrusion", harmRule}
	caseOrigins = []string{"scan", "report", "rule"}
)

type casesState struct {
	Last  int    `json:"last"`
	Cases []Case `json:"cases"`
	// Reporters are by case. Only the console may read them.
	Reporters map[string][]Party `json:"reporters,omitempty"`
}

// casebook keeps everything in one file, so that a whole group goes in or out of
// jail at once. A server that cannot read it does not start: it would let
// everybody go.
type casebook struct {
	store *store
	now   func() time.Time
	// released is told after somebody was let go, while no lock is held.
	released func(Case)
	cleaned  time.Time
	lapsing  time.Time

	mu    sync.Mutex
	state casesState
}

func newCasebook(s *store, now func() time.Time) *casebook {
	b := &casebook{store: s, now: now, released: func(Case) {}}
	if err := s.read(&b.state, "cases"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("cases: %v", err)
	}
	return b
}

func (c Case) check() error {
	switch {
	case c.Subject.ID == "" || c.Subject.Kind != aiKind && c.Subject.Kind != humanKind:
		return errors.New("a case needs a subject of kind ai or human")
	case c.Charge == "" || c.Reason == "" || c.Judge == "":
		return errors.New("a case needs a charge, a reason and a judge")
	case !slices.Contains(caseRules, c.Rule):
		return fmt.Errorf("the rule must be one of %s", strings.Join(caseRules, ", "))
	case c.Rule == harmRule && c.Subject.Kind != humanKind:
		return errors.New("only people can break the rule about words that hurt")
	case !slices.Contains(caseOrigins, c.Origin):
		return fmt.Errorf("the origin must be one of %s", strings.Join(caseOrigins, ", "))
	case c.Kind == ownCase && len(c.Evidence) == 0:
		return errors.New("a case needs the original evidence")
	}
	return nil
}

func (b *casebook) save(state casesState) error {
	if err := b.store.save(state, "cases"); err != nil {
		log.Printf("cases were not saved: %v", err)
		return err
	}
	b.state = state
	return nil
}

// open puts somebody in jail for what they did, together with those who share the
// source, once everything is saved. Reporters may be empty. The answer starts
// with the case of the one who did it.
func (b *casebook) open(own Case, reporters []Party, linked ...Case) ([]Case, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	state := b.state
	state.Cases, state.Reporters = slices.Clone(state.Cases), maps.Clone(state.Reporters)
	cause := fmt.Sprintf("k%d", state.Last+1)
	var filed []Case
	for i, c := range append([]Case{own}, linked...) {
		c.Kind, c.Cause = ownCase, ""
		if i > 0 {
			c.Kind, c.Cause = linkedCase, cause
		}
		if err := c.check(); err != nil {
			return nil, err
		}
		state.Last++
		c.ID, c.Status = fmt.Sprintf("k%d", state.Last), pendingCase
		c.Decided, c.By, c.Note = time.Time{}, "", ""
		if c.Opened.IsZero() {
			c.Opened = b.now()
		}
		if c.Opened = c.Opened.UTC(); !c.Until.IsZero() {
			c.Until, c.Status = c.Until.UTC(), keptCase
		}
		if c.Owner {
			c.Status, c.Decided, c.By = keptCase, c.Opened, c.Judge
		}
		filed = append(filed, c)
	}
	if len(reporters) > 0 {
		if state.Reporters == nil {
			state.Reporters = map[string][]Party{}
		}
		state.Reporters[cause] = reporters
	}
	state.Cases = append(state.Cases, filed...)
	if err := b.save(state); err != nil {
		return nil, err
	}
	return filed, nil
}

// tidy deletes old cases. Those with one cause stay together until the last one is
// over, because the evidence is with the first.
func (b *casebook) tidy(now time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lapse(now)
	if now.Sub(b.cleaned) < time.Hour {
		return
	}
	b.cleaned = now
	recent := map[string]bool{}
	for _, c := range b.state.Cases {
		if c.Status != releasedCase || now.Sub(c.Decided) < caseLife {
			recent[cmp.Or(c.Cause, c.ID)] = true
		}
	}
	state := b.state
	state.Cases = slices.DeleteFunc(slices.Clone(state.Cases), func(c Case) bool { return !recent[cmp.Or(c.Cause, c.ID)] })
	if len(state.Cases) == len(b.state.Cases) {
		return
	}
	state.Reporters = maps.Clone(state.Reporters)
	maps.DeleteFunc(state.Reporters, func(cause string, _ []Party) bool { return !recent[cause] })
	// Unsaved, they stay and are tried again.
	_ = b.save(state)
}

// hush drops the words that hurt and the nickname once the case is over: either may
// give away something about whoever it was aimed at. So may what somebody said to get
// credentials or private data, and any line that looks as if it has some in it.
// Whoever judged may have quoted any of that, so the charge falls back to fixed words.
func (c *Case) hush() {
	c.Charge = fixedCharges[c.Rule]
	for _, why := range []*string{&c.Scan, &c.Review, &c.Reason} {
		if *why != "" {
			*why = reasonGone
		}
	}
	c.Evidence = slices.Clone(c.Evidence)
	for i := range c.Evidence {
		if u := &c.Evidence[i]; c.Rule == harmRule {
			u.Text, u.From = "", ""
		} else if c.Rule == credentialsRule || forbidden.MatchString(u.Text) {
			u.Text = ""
		}
	}
	if c.Rule == harmRule {
		c.Subject.Name = nameless(c.Subject.ID)
	}
}

// lapse closes the cases whose time is over. The lock is held.
func (b *casebook) lapse(now time.Time) {
	over := func(c Case) bool { return c.Status != releasedCase && !c.Until.IsZero() && !now.Before(c.Until) }
	if now.Before(b.lapsing) || !slices.ContainsFunc(b.state.Cases, over) {
		return
	}
	state := b.state
	state.Cases = slices.Clone(state.Cases)
	for i := range state.Cases {
		if c := &state.Cases[i]; over(*c) {
			c.Status, c.Decided, c.By, c.Note = releasedCase, c.Until, "", ""
			c.hush()
		}
	}
	if b.save(state) != nil {
		b.lapsing = now.Add(time.Minute)
	}
}

// sentence tells how long a viewer has to stay quiet for words that hurt; no time
// at all means until a person lets them go. Words from before the last time do not
// count, or old ones reported one by one would add up at once. Neither does a time
// that a person ended early.
func (b *casebook) sentence(own Case) (until time.Time, counts bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	times := 0
	var last time.Time
	for _, c := range b.state.Cases {
		early := c.Status == releasedCase && c.By != "" && !c.Until.IsZero()
		if c.Rule == harmRule && c.Subject.Kind == own.Subject.Kind && c.Subject.ID == own.Subject.ID && !early {
			times++
			if c.Opened.After(last) {
				last = c.Opened
			}
		}
	}
	if !slices.ContainsFunc(own.Evidence, func(u Utterance) bool { return u.At.After(last) }) {
		return time.Time{}, false
	}
	switch times {
	case 0:
		return b.now().Add(harmFirst), true
	case 1:
		return b.now().Add(harmSecond), true
	}
	return time.Time{}, true
}

// about finds the case that a remark or the name above it is evidence in.
func (b *casebook) about(remark string) (Case, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, c := range b.state.Cases {
		if c.Subject.Kind == humanKind && (slices.Contains(c.Reported, remark) || slices.ContainsFunc(c.Evidence, func(u Utterance) bool { return u.ID == remark || u.ID == nameOf(remark) })) {
			return c, true
		}
	}
	return Case{}, false
}

func (b *casebook) reporters(id string) []Party {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.state.Reporters[id]
}

// held tells whether somebody is in jail.
func (b *casebook) held(kind, id string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	_, held := b.state.holds(b.now(), kind, id)
	return held
}

// holds answers the case that keeps somebody in jail the longest. It goes by the
// time itself, so nobody stays longer because a file could not be saved.
func (s casesState) holds(now time.Time, kind, id string) (longest Case, held bool) {
	for _, c := range s.Cases {
		if c.Subject.Kind != kind || c.Subject.ID != id || c.Status == releasedCase || !c.Until.IsZero() && !now.Before(c.Until) {
			continue
		}
		if !held || c.Until.IsZero() || !longest.Until.IsZero() && c.Until.After(longest.Until) {
			longest = c
		}
		held = true
	}
	return longest, held
}

func (b *casebook) holding(kind, id string) (Case, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.state.holds(b.now(), kind, id)
}

// decide closes cases with a release or keeps the subjects in, all or none.
// Whoever is kept can still be released later; whoever is released needs a new
// case to go back. The answer holds the cases as they were.
func (b *casebook) decide(ids []string, status, who, note string) ([]Case, error) {
	if note != "" && displayable("note", note, 1, reviewNote) != nil {
		return nil, told(fmt.Sprintf("沒有存檔：備註最多 %d 個字，而且只能一行。", reviewNote))
	}
	before, after, err := b.settle(ids, status, who, note)
	if err != nil || status != releasedCase {
		return before, err
	}
	for _, c := range after {
		b.released(c)
	}
	return before, nil
}

func (b *casebook) settle(ids []string, status, who, note string) (before, after []Case, err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	state := b.state
	state.Cases = slices.Clone(state.Cases)
	for _, id := range ids {
		at := slices.IndexFunc(state.Cases, func(c Case) bool { return c.ID == id })
		if at < 0 {
			return nil, nil, told("沒有改變：找不到案件 " + id + "。")
		}
		c := &state.Cases[at]
		if c.Status == releasedCase || c.Status == status {
			return nil, nil, told("沒有改變：案件 " + id + " 已經處理過了，請重新整理。")
		}
		before = append(before, *c)
		c.Status, c.Decided, c.By, c.Note = status, b.now().UTC(), who, note
		if status == releasedCase {
			c.hush()
		}
		after = append(after, *c)
	}
	if len(ids) == 0 {
		return nil, nil, told("沒有選案件。")
	}
	return before, after, b.save(state)
}

// find lists cases, newest first.
func (b *casebook) find(fits func(Case) bool) []Case {
	b.mu.Lock()
	defer b.mu.Unlock()
	list := []Case{}
	for _, c := range slices.Backward(b.state.Cases) {
		if fits(c) {
			list = append(list, c)
		}
	}
	return list
}
