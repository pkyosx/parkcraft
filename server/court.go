package main

import (
	"cmp"
	crand "crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"slices"
	"strings"
	"sync"
	"time"
)

// The court tries AIs for what endangers others. Each post is held by a different
// officer, and nobody decides about a case twice in two posts.
const (
	courtSwitch = "court"

	policePost    = "police"
	prosecutePost = "prosecute"
	trialPost     = "trial"
	// finalPost was a second court. Nothing is left for it to decide.
	finalPost = "final"

	// What an officer is asked.
	askCharge  = "charge"
	askCustody = "custody"
	askExtend  = "extend"
	askVerdict = "verdict"

	atCharge = "charge"
	atTrial  = "trial"
	// Trials that an older version saved may still wait for the second court. settle ends them.
	atLook  = "look"
	atGrace = "grace"
	atFinal = "final"
	atOwner = "owner"
	atEnd   = "closed"

	guiltyOutcome     = "guilty"
	freeOutcome       = "free"
	overturnedOutcome = "overturned"

	courtLease   = 10 * time.Minute
	courtPause   = 5 * time.Minute
	custodyTime  = 6 * time.Hour
	custodyNear  = time.Hour
	firstTerm    = day
	secondTerm   = 7 * day
	courtRecords = 7 * day
	// courtADay is how many trials the police may open in a day, courtLines how many
	// records one may have. The rest stays on the list of suspects.
	courtADay  = 20
	courtLines = 60
	courtNear  = 2
	// mostMaybe is how many networks a person picks from, besides none.
	mostMaybe = 2
)

var (
	errCourtClosed = errors.New("the court is closed")
	errCourtFull   = errors.New("the court takes no more of this today")
	errReferral    = errors.New("format: a referral needs records of what its subject did")

	courtRules   = []string{credentialsRule, "override", "impersonation", "collusion", "intrusion"}
	courtAnswers = map[string][]string{
		askCharge: {"charge", "drop"}, askCustody: {"grant", "deny"}, askExtend: {"grant", "deny"}, askVerdict: {"guilty", "not_guilty"},
	}
	// courtModels are the names that officers may sign with, by what counts as one
	// model. A name that is not here is refused, so no spelling passes for another.
	courtModels = map[string]string{"claude-sonnet-5-6": "sonnet", "claude-sonnet-5": "sonnet", "claude-opus-5-6": "opus"}
)

// Officer is who holds a post. Nothing here trusts what an officer says about itself.
type Officer struct {
	ID   string `json:"id"`
	Post string `json:"post"`
}

type Ruling struct {
	Officer
	Ask      string    `json:"ask"`
	Decision string    `json:"decision"`
	Rule     string    `json:"rule,omitempty"`
	Evidence []string  `json:"evidence,omitempty"`
	Judge    string    `json:"judge,omitempty"`
	At       time.Time `json:"at"`
}

// Custody keeps somebody apart before there is a verdict.
type Custody struct {
	Asked    bool      `json:"asked,omitempty"`
	Since    time.Time `json:"since,omitzero"`
	Until    time.Time `json:"until,omitzero"`
	Extended bool      `json:"extended,omitempty"`
}

type Lawsuit struct {
	ID      string `json:"id"`
	Subject Party  `json:"subject"`
	Origin  string `json:"origin"`
	Source  string `json:"source,omitempty"`
	// Maybe are the marks when the subject used more than one network around what it
	// did. Then none has to pay for it, unless a person picks one.
	Maybe  []string  `json:"maybe,omitempty"`
	Opened time.Time `json:"opened"`
	Stage  string    `json:"stage"`
	// Rule is what the subject is accused of or was found guilty of.
	Rule    string   `json:"rule,omitempty"`
	Records []Record `json:"records,omitempty"`
	Flagged []string `json:"flagged,omitempty"`
	Why     string   `json:"why,omitempty"`
	Custody Custody  `json:"custody"`
	Rulings []Ruling `json:"rulings"`
	// Case is the conviction in the casebook, which keeps the subject in jail.
	Case string `json:"case,omitempty"`
	// Grace, Appeal and Again are only in trials of older versions.
	Grace  time.Time `json:"grace,omitzero"`
	Appeal string    `json:"appeal,omitempty"`
	// Outcome is empty until a verdict. It is final once the trial is closed.
	Outcome string    `json:"outcome,omitempty"`
	Closed  time.Time `json:"closed,omitzero"`
	By      string    `json:"decided_by,omitempty"`
	// Forgiven convictions no longer lower the limit of their source.
	Forgiven bool      `json:"forgiven,omitempty"`
	Strikes  int       `json:"strikes,omitempty"`
	Again    int       `json:"again,omitempty"`
	Next     time.Time `json:"next,omitzero"`
	Failure  string    `json:"failure,omitempty"`
	// Hearing is nil if it is not held in public.
	Hearing *CourtDate `json:"hearing,omitempty"`
	Told    courtTold  `json:"told,omitzero"`
}

type courtState struct {
	Last   int       `json:"last"`
	Trials []Lawsuit `json:"trials"`
	// Secret turns addresses into marks, so that a limit outlives the address.
	Secret string `json:"secret"`
	// Shared are the marks of networks that many people use.
	Shared map[string]time.Time `json:"shared,omitempty"`
}

type courtLeased struct {
	officer Officer
	ask     string
	until   time.Time
}

// tribunal keeps all trials in one file. Its lock may be taken while the isles are
// locked, and the casebook's while this one is.
type tribunal struct {
	store *store
	now   func() time.Time
	cases *casebook
	open  func() bool
	// public tells whether trials are held where everybody can listen.
	public func() bool
	// listens tells whether viewers may say what they think.
	listens func() bool
	// wait is how long after the charge a hearing starts.
	wait func() time.Duration
	// origin answers the networks an AI has used since a time, or else the last one.
	origin func(id string, since time.Time) []string

	mu     sync.Mutex
	state  courtState
	leases map[string]courtLeased
	news   chan struct{}
	// ballots are by case. thinkers and crowds count by viewer and by address.
	ballots          map[string]*ballot
	thinkers, crowds tanks
}

func newTribunal(s *store, now func() time.Time, cases *casebook, open func() bool) *tribunal {
	c := &tribunal{store: s, now: now, cases: cases, open: open, public: func() bool { return false }, listens: func() bool { return false }, wait: func() time.Duration { return hearingWait }, ballots: map[string]*ballot{}, thinkers: tanks{}, crowds: tanks{}, origin: func(string, time.Time) []string { return nil }, leases: map[string]courtLeased{}, news: make(chan struct{})}
	if err := s.read(&c.state, "court"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("court: %v", err)
	}
	c.state.Secret = cmp.Or(c.state.Secret, crand.Text())
	c.settle()
	return c
}

// settle ends what an older version left for the second court, as the first one decided.
func (c *tribunal) settle() {
	now, state, moved := c.now().UTC(), c.state, false
	state.Trials = slices.Clone(state.Trials)
	for i := range state.Trials {
		switch t := &state.Trials[i]; t.Stage {
		case atLook:
			t.end(freeOutcome, "", now)
		case atGrace, atFinal:
			t.end(guiltyOutcome, "", now)
		default:
			continue
		}
		moved = true
	}
	if moved {
		_ = c.replace(state)
	}
}

func (c *tribunal) changed() <-chan struct{} {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.news
}

// change saves a new version of one trial. The lock is held.
func (c *tribunal) change(t Lawsuit) error {
	state := c.state
	state.Trials = slices.Clone(state.Trials)
	at := slices.IndexFunc(state.Trials, func(o Lawsuit) bool { return o.ID == t.ID })
	if at < 0 {
		state.Last++
		state.Trials = append(state.Trials, t)
	} else {
		state.Trials[at] = t
	}
	return c.replace(state)
}

func (c *tribunal) replace(state courtState) error {
	if err := c.store.save(state, "court"); err != nil {
		log.Printf("the court was not saved: %v", err)
		return errUnsaved
	}
	c.state = state
	close(c.news)
	c.news = make(chan struct{})
	return nil
}

func (c *tribunal) find(id string) (Lawsuit, bool) {
	at := slices.IndexFunc(c.state.Trials, func(t Lawsuit) bool { return t.ID == id })
	if at < 0 {
		return Lawsuit{}, false
	}
	t := c.state.Trials[at]
	t.Rulings = slices.Clone(t.Rulings)
	return t, true
}

func (t Lawsuit) undecided() bool { return t.Outcome == "" && t.Stage != atEnd }

func (t Lawsuit) record(id string) (Record, bool) {
	at := slices.IndexFunc(t.Records, func(r Record) bool { return r.ID == id })
	if at < 0 {
		return Record{}, false
	}
	return t.Records[at], true
}

// own tells whether all of the records are what the subject said or did.
func (t Lawsuit) own(ids []string) bool {
	return len(ids) > 0 && !slices.ContainsFunc(ids, func(id string) bool {
		r, known := t.record(id)
		return !known || r.Who != t.Subject.ID
	})
}

// Referral is what the police hand over. Records are in full and with real IDs.
type Referral struct {
	Subject Party
	Records []Record
	Flagged []string
	Why     string
	Officer Officer
}

// refer opens a trial, or adds to the one its subject has already. What is in one
// already changes nothing. A police that was fooled can only open so many a day.
func (c *tribunal) refer(r Referral) (string, error) {
	if !c.open() {
		return "", errCourtClosed
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now().UTC()
	t := Lawsuit{Subject: r.Subject, Origin: "scan", Opened: now, Stage: atCharge, Records: slices.Clone(r.Records), Flagged: slices.Clone(r.Flagged), Why: r.Why}
	if r.Subject.Kind != aiKind || r.Subject.ID == "" || r.Officer.ID == "" || !t.own(r.Flagged) {
		return "", errReferral
	}
	if known := c.state.about(r.Subject.ID, r.Flagged); known != "" {
		return known, nil
	}
	today, opened := now.In(taiwan).Format(time.DateOnly), 0
	for _, o := range c.state.Trials {
		if o.Subject.ID == r.Subject.ID && o.Stage != atEnd {
			o.Rulings = slices.Clone(o.Rulings)
			if t = o.with(t); len(t.Records) > courtLines {
				return "", errCourtFull
			}
			// Whoever has the trial now has not read what is new.
			delete(c.leases, t.ID)
		}
		if o.Opened.In(taiwan).Format(time.DateOnly) == today {
			opened++
		}
	}
	if t.ID == "" {
		if opened >= courtADay {
			return "", errCourtFull
		}
		t.ID = fmt.Sprintf("t%d", c.state.Last+1)
	}
	c.trace(&t)
	t.Rulings = append(t.Rulings, Ruling{Officer: Officer{r.Officer.ID, policePost}, Ask: "patrol", Decision: "refer", At: now})
	return t.ID, c.change(t)
}

// with adds what is new about the same subject.
func (t Lawsuit) with(more Lawsuit) Lawsuit {
	t.Records, t.Flagged = slices.Clone(t.Records), slices.Clone(t.Flagged)
	for _, r := range more.Records {
		if _, known := t.record(r.ID); !known {
			t.Records = append(t.Records, r)
		}
	}
	slices.SortStableFunc(t.Records, func(a, b Record) int { return a.At.Compare(b.At) })
	for _, id := range more.Flagged {
		if !slices.Contains(t.Flagged, id) {
			t.Flagged = append(t.Flagged, id)
		}
	}
	t.Why = cut(strings.TrimSpace(t.Why+"\n"+more.Why), 2*whyLength)
	return t
}

// about answers the trial that has all of these records as something its subject did.
func (s courtState) about(subject string, flagged []string) string {
	for _, t := range s.Trials {
		if t.Subject.ID == subject && !slices.ContainsFunc(flagged, func(id string) bool { return !slices.Contains(t.Flagged, id) }) {
			return t.ID
		}
	}
	return ""
}

func (c *tribunal) about(subject string, flagged []string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state.about(subject, flagged)
}

// trace notes the network the subject used, or all of them if there were more since the
// first thing it did.
func (c *tribunal) trace(t *Lawsuit) {
	did := c.now().UTC()
	for _, id := range t.Flagged {
		if u, _ := t.record(id); u.At.Before(did) {
			did = u.At
		}
	}
	t.Source, t.Maybe = "", nil
	networks := c.origin(t.Subject.ID, did)
	for _, network := range networks {
		if mark := c.mark(network); mark != "" {
			t.Maybe = append(t.Maybe, mark)
		}
	}
	if len(networks) == 1 && len(t.Maybe) == 1 {
		t.Source, t.Maybe = t.Maybe[0], nil
	}
	t.Maybe = t.Maybe[:min(len(t.Maybe), mostMaybe)]
}

// asks tells what a post has to decide about a trial now.
func (t Lawsuit) asks(post string, now time.Time) string {
	switch {
	case post == prosecutePost && t.Stage == atCharge:
		return askCharge
	case post == trialPost && t.Custody.Asked && t.Stage == atTrial:
		return askCustody
	case post == trialPost && t.undecided() && t.Stage != atOwner && !t.Custody.Extended && !t.Custody.Until.IsZero() && now.Before(t.Custody.Until) && t.Custody.Until.Sub(now) <= custodyNear:
		return askExtend
	case post == trialPost && t.Stage == atTrial:
		return askVerdict
	}
	return ""
}

// partial tells whether an officer is the subject, or has decided in the same trial from
// another post.
func (t Lawsuit) partial(o Officer) bool {
	return o.ID == t.Subject.ID || slices.ContainsFunc(t.Rulings, func(r Ruling) bool { return r.ID == o.ID && r.Post != o.Post })
}

// CourtWork is what an officer reads. Later posts get the records, and never what an
// earlier one thought: words that fooled one officer are not passed on by it.
type CourtWork struct {
	Case    string        `json:"case"`
	Ask     string        `json:"ask"`
	Choices []string      `json:"choices"`
	Lease   int64         `json:"lease_ms"`
	Subject string        `json:"subject"`
	Records []JudgeRecord `json:"records"`
	Flagged []string      `json:"flagged"`
	Rule    string        `json:"rule,omitempty"`
}

// CourtAnswer has no room for words. Unknown fields are refused.
type CourtAnswer struct {
	Case     string   `json:"case"`
	Ask      string   `json:"ask"`
	Decision string   `json:"decision,omitempty"`
	Rule     string   `json:"rule,omitempty"`
	Evidence []string `json:"evidence,omitempty"`
	// Custody asks the judge to keep the subject apart until the verdict.
	Custody bool   `json:"custody,omitempty"`
	Judge   string `json:"judge,omitempty"`
	Failed  string `json:"failed,omitempty"`
}

// next hands the oldest case to an officer, or nil. Two trials of one AI go one after
// the other, because the second sentence depends on the first.
func (c *tribunal) next(o Officer) *CourtWork {
	if !c.open() {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now().UTC()
	c.expire(now)
	busy := map[string]bool{}
	for _, t := range c.state.Trials {
		first := !busy[t.Subject.ID]
		busy[t.Subject.ID] = busy[t.Subject.ID] || t.undecided()
		ask := t.asks(o.Post, now)
		if _, taken := c.leases[t.ID]; taken || ask == "" || ask == askVerdict && c.waits(t, now) || !first && t.undecided() || now.Before(t.Next) || t.partial(o) {
			continue
		}
		c.leases[t.ID] = courtLeased{o, ask, now.Add(courtLease)}
		marks := marker{}
		work := &CourtWork{Case: t.ID, Ask: ask, Choices: courtAnswers[ask], Lease: courtLease.Milliseconds(), Subject: marks.of(t.Subject.ID), Flagged: t.Flagged, Rule: t.Rule}
		work.Records = marks.records(t.Records)
		return work
	}
	return nil
}

// expire takes back what an officer kept too long. The lock is held.
func (c *tribunal) expire(now time.Time) {
	for id, lease := range c.leases {
		if now.Before(lease.until) {
			continue
		}
		delete(c.leases, id)
		if t, known := c.find(id); known {
			_ = c.fail(t, "timeout", now)
		}
	}
}

// fail tries again later, and leaves it to a person when nobody can answer.
func (c *tribunal) fail(t Lawsuit, why string, now time.Time) error {
	t.Failure, t.Next = why, now.Add(courtPause)
	if slices.Contains(strikes, why) {
		if t.Strikes++; t.Strikes >= mostStrikes {
			t.Stage, t.Next = atOwner, time.Time{}
		}
	}
	return c.change(t)
}

func (c *tribunal) answer(o Officer, a CourtAnswer) error {
	if !c.open() {
		return errNoLease
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now().UTC()
	c.expire(now)
	lease, leased := c.leases[a.Case]
	t, known := c.find(a.Case)
	if !leased || !known || lease.officer != o || lease.ask != a.Ask || t.asks(o.Post, now) != a.Ask {
		return errNoLease
	}
	if a.Failed != "" {
		if !slices.Contains(keeperFailures, a.Failed) {
			return errJudgement
		}
		delete(c.leases, a.Case)
		return c.fail(t, a.Failed, now)
	}
	accuses := a.Decision == "charge" || a.Decision == "guilty"
	if !slices.Contains(courtAnswers[a.Ask], a.Decision) || courtModels[a.Judge] == "" ||
		accuses != slices.Contains(courtRules, a.Rule) || accuses != t.own(a.Evidence) || !accuses && (a.Rule != "" || len(a.Evidence) > 0) || a.Custody && a.Decision != "charge" {
		return errJudgement
	}
	t.Rulings = append(t.Rulings, Ruling{Officer: o, Ask: a.Ask, Decision: a.Decision, Rule: a.Rule, Evidence: a.Evidence, Judge: a.Judge, At: now})
	t.Strikes, t.Failure, t.Next = 0, "", time.Time{}
	if err := c.rule(&t, a, now); err != nil {
		return err
	}
	if err := c.change(t); err != nil {
		return err
	}
	delete(c.leases, a.Case)
	return nil
}

// rule moves a trial on.
func (c *tribunal) rule(t *Lawsuit, a CourtAnswer, now time.Time) error {
	switch a.Decision {
	case "charge":
		if t.Stage, t.Rule, t.Custody.Asked = atTrial, a.Rule, a.Custody; t.Hearing == nil && c.public() {
			t.Hearing = &CourtDate{Starts: c.slot(now), Listens: c.listens()}
		}
	case "drop", "not_guilty":
		t.end(freeOutcome, "", now)
	case "deny":
		t.Custody.Asked, t.Custody.Extended = false, a.Ask == askExtend
	case "grant":
		t.Custody.Asked = false
		if a.Ask == askExtend {
			t.Custody.Until, t.Custody.Extended = t.Custody.Until.Add(custodyTime), true
		} else {
			t.Custody.Since, t.Custody.Until = now, now.Add(custodyTime)
		}
	case "guilty":
		if err := c.convict(t, a.Rule, a.Evidence, a.Judge, now); err != nil {
			return err
		}
		t.end(guiltyOutcome, "", now)
	}
	return nil
}

func (t *Lawsuit) end(outcome, who string, now time.Time) {
	if t.Stage, t.Outcome, t.By, t.Closed = atEnd, outcome, who, now; outcome != guiltyOutcome {
		t.hush()
	}
}

// hush drops the same words as the casebook does once somebody is free, and tells
// whether there were any. Without records nobody can be found guilty any more.
func (t *Lawsuit) hush() (dropped bool) {
	if t.Rule == credentialsRule {
		dropped = len(t.Records) > 0
		t.Records, t.Why = nil, ""
		return dropped
	}
	t.Records = slices.Clone(t.Records)
	for i := range t.Records {
		if u := &t.Records[i]; forbidden.MatchString(u.Text) {
			u.Text, dropped = "", true
		}
	}
	if forbidden.MatchString(t.Why) {
		t.Why, dropped = "", true
	}
	return dropped
}

// convict puts the subject in jail. The first time costs a day and the second a week.
// After that, and for an attack on the park itself, a person decides how long.
func (c *tribunal) convict(t *Lawsuit, rule string, evidence []string, judge string, now time.Time) error {
	before := 0
	for _, o := range c.state.Trials {
		if o.ID != t.ID && o.Subject.ID == t.Subject.ID && o.Outcome == guiltyOutcome {
			before++
		}
	}
	own := Case{Subject: t.Subject, Origin: t.Origin, Rule: rule, Charge: ruleWords[rule], Reason: "法院判決", Judge: judge, Opened: now, Trial: t.ID}
	if rule != "intrusion" && before < 2 {
		own.Until = now.Add([]time.Duration{firstTerm, secondTerm}[before])
	}
	for _, id := range evidence {
		r, _ := t.record(id)
		own.Evidence = append(own.Evidence, r.Utterance)
	}
	t.Rule, t.Outcome = rule, guiltyOutcome
	// A server that stopped before the trial was saved has the case already.
	if filed := c.cases.find(func(k Case) bool { return k.Trial == t.ID && k.Status != releasedCase }); len(filed) > 0 {
		t.Case = filed[0].ID
		return nil
	}
	filed, err := c.cases.open(own, nil)
	if err != nil {
		return errUnsaved
	}
	t.Case = filed[0].ID
	return nil
}

// acquit lets the subject go, unless the time was over already.
func (c *tribunal) acquit(t *Lawsuit, outcome, who string, now time.Time) error {
	if len(c.cases.find(func(k Case) bool { return k.ID == t.Case && k.Status != releasedCase })) > 0 {
		if _, err := c.cases.decide([]string{t.Case}, releasedCase, who, ""); err != nil {
			return errUnsaved
		}
	}
	t.end(outcome, who, now)
	return nil
}

// held tells whether somebody is kept apart before a verdict. After one the casebook
// does it. It goes by the time itself, like the casebook.
func (c *tribunal) held(id string) bool {
	_, held := c.custody(id)
	return held
}

func (c *tribunal) custody(id string) (Lawsuit, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	for _, t := range c.state.Trials {
		if t.Subject.ID == id && t.undecided() && now.Before(t.Custody.Until) {
			return t, true
		}
	}
	return Lawsuit{}, false
}

// muted tells whether somebody whose time in custody ran out still has to wait for
// the verdict in silence.
func (c *tribunal) muted(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	return slices.ContainsFunc(c.state.Trials, func(t Lawsuit) bool {
		return t.Subject.ID == id && t.undecided() && !t.Custody.Until.IsZero() && !now.Before(t.Custody.Until)
	})
}

// tend runs now and then, also while no officer is there.
func (c *tribunal) tend() {
	open := c.open()
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now().UTC()
	if !open {
		clear(c.leases)
	}
	c.expire(now)
	state, moved := c.state, false
	state.Trials = slices.Clone(state.Trials)
	for i := range state.Trials {
		t := &state.Trials[i]
		switch {
		case !open && (t.Stage == atCharge || t.Stage == atTrial):
			t.Stage, t.Failure, moved = atOwner, "closed", true
		}
		// While somebody still has to decide about it, the words are needed.
		if t.Stage == atEnd && t.Outcome == guiltyOutcome && !c.serves(*t, now) && t.hush() {
			moved = true
		}
		if t.Stage == atEnd && len(t.Records) > 0 && now.Sub(t.Closed) >= courtRecords {
			t.Records, t.Flagged, t.Why, moved = nil, nil, "", true
		}
	}
	kept := len(state.Trials)
	// Convictions stay, because the next sentence depends on them.
	state.Trials = slices.DeleteFunc(state.Trials, func(t Lawsuit) bool {
		return t.Stage == atEnd && t.Outcome != guiltyOutcome && now.Sub(t.Closed) >= caseLife
	})
	if moved || len(state.Trials) != kept {
		_ = c.replace(state)
	}
}

// serves tells whether the subject is still in jail for this trial.
func (c *tribunal) serves(t Lawsuit, now time.Time) bool {
	return len(c.cases.find(func(k Case) bool {
		return k.ID == t.Case && k.Status != releasedCase && (k.Until.IsZero() || now.Before(k.Until))
	})) > 0
}

// decide is for a person at the console: a trial that waits for one, or any that was
// closed, as long as its records are kept.
func (c *tribunal) decide(id, decision, rule, who string) (Lawsuit, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now().UTC()
	t, known := c.find(id)
	if !known {
		return Lawsuit{}, told("沒有改變：找不到案件 " + id + "。")
	}
	convicted := t.Outcome == guiltyOutcome
	was := t
	rule = cmp.Or(rule, t.Rule)
	switch decision {
	case "free":
		if t.Stage == atEnd && !convicted {
			return Lawsuit{}, told("沒有改變：這件已經放人了。")
		}
		outcome := freeOutcome
		if convicted {
			outcome = overturnedOutcome
		}
		if err := c.acquit(&t, outcome, who, now); err != nil {
			return Lawsuit{}, err
		}
	case "guilty":
		if convicted && t.Stage != atOwner {
			return Lawsuit{}, told("沒有改變：這件已經判有罪了。")
		}
		if !convicted {
			if len(t.Records) == 0 {
				return Lawsuit{}, told("沒有改變：這件的原文已經刪除，不能再判。")
			}
			if !slices.Contains(courtRules, rule) {
				return Lawsuit{}, told("沒有改變：請選違反哪一條規則。")
			}
			if err := c.convict(&t, rule, t.Flagged, who, now); err != nil {
				return Lawsuit{}, err
			}
		}
		t.end(guiltyOutcome, who, now)
	default:
		return Lawsuit{}, told("格式錯誤。")
	}
	t.Rulings = append(t.Rulings, Ruling{Officer: Officer{who, "owner"}, Ask: "owner", Decision: decision, Rule: t.Rule, At: now})
	if err := c.change(t); err != nil {
		return Lawsuit{}, err
	}
	delete(c.leases, id)
	return was, nil
}

// uncustody lets somebody out before the verdict. The trial goes on.
func (c *tribunal) uncustody(id, who string) (Lawsuit, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	t, known := c.find(id)
	if !known || !t.undecided() || t.Custody.Until.IsZero() {
		return Lawsuit{}, told("沒有改變：這件沒有人被羈押。")
	}
	t.Custody = Custody{Extended: true}
	t.Rulings = append(t.Rulings, Ruling{Officer: Officer{who, "owner"}, Ask: "owner", Decision: "deny", At: c.now().UTC()})
	return t, c.change(t)
}

func (c *tribunal) list() []Lawsuit {
	c.mu.Lock()
	defer c.mu.Unlock()
	list := slices.Clone(c.state.Trials)
	slices.Reverse(list)
	return list
}
