package main

import (
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	reviewStage  = "review"
	verdictStage = "verdict"

	inquiryLease = 10 * time.Minute
	inquiryPause = 5 * time.Minute

	// mostReported keeps a case small: with everything that friends of an offender
	// can report about them in one case, no keeper would come to an end.
	mostReported = 10
	mostNear     = 5
	mostOwn      = 20
	// crowdedSource is how many open reports may come from one source before the
	// rest waits behind everybody else's.
	crowdedSource = 20

	chargeLength = 300

	harmRule        = "harm"
	credentialsRule = "credentials"
	nameKind        = "name"
)

var errJudgement = errors.New("format: the answer does not fit the case")

// Undecided cases of people are made from the reports in the files of the chat. No
// other copy of the words is kept, so after a restart the second keeper begins anew.
type inquiry struct {
	id      string
	subject Party
	since   time.Time
	reports []Complaint
	stage   string
	review  *Judgement

	tries, strikes int
	failure        string
	next           time.Time
	stuck          bool
	// gone had their data deleted meanwhile, so nothing of them is flagged.
	gone []string
	job  *judgeJob
}

// judgeJob is what a keeper has in hand. Its records have the real ids.
type judgeJob struct {
	until   time.Time
	records []Record
	reports []Complaint
	omitted int
}

// JudgeRecord names people by marks that count within one case only.
type JudgeRecord struct {
	ID    string `json:"id"`
	Who   string `json:"who"`
	To    string `json:"to"`
	Place string `json:"place"`
	At    int64  `json:"at"`
	Kind  string `json:"kind"`
	Text  string `json:"text"`
	Via   string `json:"via,omitempty"`
	Count int    `json:"count,omitempty"`
}

type JudgeWork struct {
	Case    string        `json:"case"`
	Lease   int64         `json:"lease_ms"`
	Subject string        `json:"subject"`
	Source  string        `json:"source"`
	Records []JudgeRecord `json:"records"`
	Flagged []string      `json:"flagged"`
	Reports []Report      `json:"reports"`
	// Omitted is how many reported remarks are left for the next case.
	Omitted int        `json:"omitted"`
	Review  *Judgement `json:"review"`
}

type HearingCase struct {
	Subject string        `json:"subject"`
	Report  Report        `json:"report"`
	Omitted int           `json:"omitted"`
	Records []JudgeRecord `json:"records"`
}

type HearingWork struct {
	Case     string        `json:"case"`
	Lease    int64         `json:"lease_ms"`
	Reporter string        `json:"reporter"`
	Cases    []HearingCase `json:"cases"`
}

// Judgement is the answer of either keeper.
type Judgement struct {
	Case     string              `json:"case"`
	Decision string              `json:"decision,omitempty"`
	Rule     string              `json:"rule,omitempty"`
	Evidence []string            `json:"evidence,omitempty"`
	Why      string              `json:"why,omitempty"`
	Abusive  []string            `json:"abusive_reports,omitempty"`
	Needed   map[string][]string `json:"needed,omitempty"`
	Charge   string              `json:"charge,omitempty"`
	Judge    string              `json:"judge,omitempty"`
	Failed   string              `json:"failed,omitempty"`
}

// closing is what is left to do in the chat once a case is over. Strike are the
// remarks that broke a rule, and name a nickname that did.
type closing struct {
	viewer, name    string
	strike, resolve []string
}

// docket passes reports to the second keeper and what that one suspects to the
// third. mu is never held while the chat, the cases or the flags are asked: the chat
// calls forgotten while it holds its own lock.
type docket struct {
	now   func() time.Time
	cases *casebook
	abuse *abuse
	chat  *chat
	// keepers get the reports first if this is set. It is not, outside of tests: every
	// report waits for an owner, and no AI reads any of it.
	keepers bool

	mu        sync.Mutex
	last      int
	waiting   []Complaint
	inquiries []*inquiry
	hearings  map[string]time.Time
	// visited is when a keeper last came for reports.
	visited  time.Time
	closings []closing
	news     chan struct{}
	// ending lets one answer, new report or decision of an owner at a time change the cases.
	ending sync.Mutex
}

func newDocket(now func() time.Time, cases *casebook, abuse *abuse, chat *chat) *docket {
	d := &docket{now: now, cases: cases, abuse: abuse, chat: chat, hearings: map[string]time.Time{}, news: make(chan struct{})}
	// Numbers go on by the clock, so that a late answer from before a restart fits
	// no case.
	d.last = int(now().Unix() - 1_790_000_000)
	for _, c := range chat.openReports() {
		if k, filed := cases.about(c.Remark.ID); filed {
			d.closings = append(d.closings, closingOf(k, []string{c.Remark.ID}))
		} else if chat.judged(c.Remark.ID) {
			d.closings = append(d.closings, closing{viewer: c.Remark.Viewer, resolve: []string{c.Remark.ID}})
		} else {
			d.waiting = append(d.waiting, c)
		}
	}
	return d
}

func (d *docket) wake() {
	close(d.news)
	d.news = make(chan struct{})
}

func (d *docket) changed() <-chan struct{} {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.news
}

// report takes what a viewer reported. A remark that was judged before is not
// judged again: else anybody could use up what the keepers may spend.
func (d *docket) report(c Complaint) error {
	// Else keep could close the reports of this remark right after the look below.
	d.ending.Lock()
	defer d.ending.Unlock()
	if d.chat.judged(c.Remark.ID) {
		return d.chat.resolve(c.Remark.ID)
	}
	if d.decided(c.Remark.ID) {
		return nil // It is closed with the others about this remark.
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, q := range d.inquiries {
		if q.covers(c.Remark.ID) {
			c.Source = ""
			q.reports = append(q.reports, c)
			return nil
		}
	}
	d.waiting = append(d.waiting, c)
	d.wake()
	return nil
}

// forgotten takes out who reported something, once they had their data deleted. What
// still waits keeps its source, in memory only, or deleting would make room for as
// many reports again.
func (d *docket) forgotten(viewer string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	clear := func(list []Complaint) {
		for i := range list {
			if list[i].Viewer == viewer {
				list[i].Viewer, list[i].Reason = "", ""
			}
		}
	}
	clear(d.waiting)
	for _, q := range d.inquiries {
		q.gone = append(q.gone, viewer)
		if clear(q.reports); q.job != nil {
			clear(q.job.reports)
		}
	}
}

func remarksOf(reports []Complaint) []string {
	var list []string
	for _, c := range reports {
		if !slices.Contains(list, c.Remark.ID) {
			list = append(list, c.Remark.ID)
		}
	}
	return list
}

func (q *inquiry) covers(remark string) bool {
	return slices.ContainsFunc(q.reports, func(c Complaint) bool { return c.Remark.ID == remark })
}

// group is everything that waits about one person.
type group struct {
	subject string
	reports []Complaint
	crowded bool
}

// groups are the people who may get a case now, oldest report first, and those
// whom only a crowded source reports last. A case that waits for a person does not
// hold up the next one about the same subject. The lock is held.
func (d *docket) groups() []group {
	sources := map[string]int{}
	for _, c := range d.waiting {
		sources[c.Source]++
	}
	var list []group
	for _, c := range d.waiting {
		if slices.ContainsFunc(d.inquiries, func(q *inquiry) bool { return !q.stuck && q.subject.ID == c.Remark.Viewer }) {
			continue
		}
		at := slices.IndexFunc(list, func(g group) bool { return g.subject == c.Remark.Viewer })
		if at < 0 {
			at, list = len(list), append(list, group{subject: c.Remark.Viewer, crowded: true})
		}
		list[at].reports = append(list[at].reports, c)
		list[at].crowded = list[at].crowded && sources[c.Source] > crowdedSource
	}
	slices.SortStableFunc(list, func(a, b group) int {
		if a.crowded != b.crowded {
			if a.crowded {
				return 1
			}
			return -1
		}
		return a.reports[0].At.Compare(b.reports[0].At)
	})
	return list
}

// expire takes back what a keeper kept too long, and drops what the chat has
// deleted by now. The lock is held.
func (d *docket) expire(now time.Time) {
	old := func(c Complaint) bool { return now.Sub(c.At) >= chatLife }
	d.waiting = slices.DeleteFunc(d.waiting, old)
	d.inquiries = slices.DeleteFunc(d.inquiries, func(q *inquiry) bool {
		if q.job != nil && !now.Before(q.job.until) {
			q.fail("timeout", now)
		}
		return q.job == nil && !slices.ContainsFunc(q.reports, func(c Complaint) bool { return !old(c) })
	})
}

// fail notes that a try gave nothing. What the second keeper refuses to read goes to
// the third, so that nobody gets away by writing something dreadful.
func (q *inquiry) fail(why string, now time.Time) {
	q.job, q.failure, q.next = nil, why, now.Add(inquiryPause)
	q.tries++
	if why == "refused" && q.stage == reviewStage {
		q.stage, q.strikes, q.next = verdictStage, 0, now
		return
	}
	if slices.Contains(strikes, why) {
		q.strikes++
	}
	q.stuck = q.strikes >= mostStrikes
}

// hold makes cases for an owner of all that waits. The lock is held.
func (d *docket) hold() {
	if d.keepers {
		return
	}
	for list := d.groups(); len(list) > 0; list = d.groups() {
		d.begin(list[0]).stuck = true
	}
}

// next hands out a case for a stage, or nil.
func (d *docket) next(stage string) *JudgeWork {
	if !d.keepers {
		return nil
	}
	d.catchUp()
	d.mu.Lock()
	now := d.now()
	d.expire(now)
	d.visited = now
	var q *inquiry
	for _, o := range d.inquiries {
		if o.stage == stage && o.job == nil && !o.stuck && !now.Before(o.next) && (q == nil || o.since.Before(q.since)) {
			q = o
		}
	}
	if stage == reviewStage {
		if list := d.groups(); len(list) > 0 && (q == nil || !list[0].crowded && list[0].reports[0].At.Before(q.since)) {
			q = d.begin(list[0])
		}
	}
	if q == nil {
		d.mu.Unlock()
		return nil
	}
	job := &judgeJob{until: now.Add(inquiryLease), reports: slices.Clone(q.reports), omitted: d.left(q.subject.ID)}
	q.job = job
	work := &JudgeWork{Case: q.id, Lease: inquiryLease.Milliseconds(), Source: "report", Review: q.review, Omitted: job.omitted}
	subject := q.subject.ID
	d.mu.Unlock()

	// Reading files takes a while. Until it is done nobody knows of this case, and
	// an answer to it fits no record.
	records := d.chat.around(subject, job.reports)
	d.mu.Lock()
	defer d.mu.Unlock()
	job.records = records
	marks := marker{}
	work.Subject = marks.of(subject)
	work.Records, work.Flagged = marks.records(records), remarksOf(job.reports)
	for _, c := range job.reports {
		work.Reports = append(work.Reports, Report{ID: c.ID, Record: c.Remark.ID, Reason: c.Reason})
	}
	return work
}

// left counts the reported remarks of somebody that no case covers yet.
func (d *docket) left(subject string) int {
	var list []Complaint
	for _, c := range d.waiting {
		if c.Remark.Viewer == subject {
			list = append(list, c)
		}
	}
	return len(remarksOf(list))
}

// begin opens a case with the oldest reported remarks of somebody.
func (d *docket) begin(g group) *inquiry {
	d.last++
	first := g.reports[0]
	q := &inquiry{id: fmt.Sprintf("c%d", d.last), stage: reviewStage, since: first.At, subject: Party{Kind: humanKind, ID: g.subject, Name: first.Remark.Name}}
	taken := remarksOf(g.reports)
	taken = taken[:min(len(taken), mostReported)]
	d.waiting = slices.DeleteFunc(d.waiting, func(c Complaint) bool {
		mine := c.Remark.Viewer == g.subject && slices.Contains(taken, c.Remark.ID)
		if mine {
			c.Source = ""
			q.reports = append(q.reports, c)
		}
		return mine
	})
	d.inquiries = append(d.inquiries, q)
	return q
}

// marker gives everybody in a case a mark of its own.
type marker map[string]string

func (m marker) of(id string) string {
	if id == "" {
		return ""
	}
	if m[id] == "" {
		m[id] = fmt.Sprintf("r%d", len(m)+1)
	}
	return m[id]
}

func (m marker) records(records []Record) []JudgeRecord {
	list := []JudgeRecord{}
	for _, r := range records {
		list = append(list, JudgeRecord{ID: r.ID, Who: m.of(r.Who), To: m.of(r.Whom), Place: r.Place, At: r.At.Unix(), Kind: r.Kind, Text: r.Text, Via: r.Via, Count: r.Count})
	}
	return list
}

// nextHearing hands out a review of somebody whose reports look made up.
func (d *docket) nextHearing() *HearingWork {
	if !d.keepers {
		return nil
	}
	due := d.abuse.due()
	d.mu.Lock()
	defer d.mu.Unlock()
	now := d.now()
	for _, h := range due {
		if now.Before(d.hearings[h.ID]) {
			continue
		}
		d.hearings[h.ID] = now.Add(inquiryLease)
		marks := marker{}
		work := &HearingWork{Case: h.ID, Lease: inquiryLease.Milliseconds(), Reporter: marks.of(h.Reporter.ID)}
		for _, f := range h.Cases {
			work.Cases = append(work.Cases, HearingCase{Subject: marks.of(f.Subject.ID), Report: f.Report, Omitted: f.Omitted, Records: marks.records(f.Records)})
		}
		return work
	}
	return nil
}

// lateHearings notes reviews that nobody answered in time.
func (d *docket) lateHearings() {
	d.mu.Lock()
	var late []string
	for id, until := range d.hearings {
		if !d.now().Before(until) {
			late = append(late, id)
			delete(d.hearings, id)
		}
	}
	d.mu.Unlock()
	for _, id := range late {
		if err := d.abuse.failed(id, "timeout"); err != nil && !errors.Is(err, errNoHearing) {
			log.Printf("review %s: %v", id, err)
		}
	}
}

// answer takes the result of a stage. After an error that is not about the answer
// the keeper may send it again.
func (d *docket) answer(stage string, a Judgement) error {
	d.ending.Lock()
	defer d.ending.Unlock()
	d.mu.Lock()
	if until, hearing := d.hearings[a.Case]; hearing && stage == verdictStage {
		d.mu.Unlock()
		if !d.now().Before(until) {
			return errNoLease
		}
		return d.answerHearing(a)
	}
	now := d.now()
	d.expire(now)
	at := slices.IndexFunc(d.inquiries, func(q *inquiry) bool { return q.id == a.Case })
	if at < 0 || d.inquiries[at].stage != stage || d.inquiries[at].job == nil || d.inquiries[at].job.records == nil {
		d.mu.Unlock()
		return errNoLease
	}
	q := d.inquiries[at]
	job := q.job
	if a.Failed != "" {
		defer d.mu.Unlock()
		if !slices.Contains(keeperFailures, a.Failed) {
			return errJudgement
		}
		q.fail(a.Failed, now)
		d.wake()
		return nil
	}
	if err := job.check(stage, q.subject.ID, a); err != nil {
		d.mu.Unlock()
		return err
	}
	if a.Decision == "escalate" {
		defer d.mu.Unlock()
		a.Abusive, a.Needed = nil, nil
		q.review, q.stage, q.job, q.tries, q.strikes, q.failure, q.next = &a, verdictStage, nil, 0, 0, "", now
		d.wake()
		return nil
	}
	review, reports, gone := q.review, slices.Clone(job.reports), slices.Clone(q.gone)
	d.mu.Unlock()

	done := closing{viewer: q.subject.ID}
	if a.Decision == "guilty" {
		var err error
		if done, err = d.convict(q, job, reports, review, a); err != nil {
			return err
		}
	} else if stage == reviewStage {
		d.flag(q, job, reports, gone, a)
	}
	d.mu.Lock()
	// Whatever was reported meanwhile was about the same remarks.
	done.resolve = remarksOf(q.reports)
	d.inquiries = slices.DeleteFunc(d.inquiries, func(o *inquiry) bool { return o == q })
	d.closings = append(d.closings, done)
	d.wake()
	d.mu.Unlock()
	d.settle()
	return nil
}

var keeperFailures = []string{"timeout", "format", "ids", "refused", "quota", "error"}

func (d *docket) answerHearing(a Judgement) error {
	var err error
	if a.Failed != "" {
		if !slices.Contains(keeperFailures, a.Failed) {
			return errJudgement
		}
		err = d.abuse.failed(a.Case, a.Failed)
	} else {
		err = d.abuse.decide(a.Case, a.Decision, a.Abusive, a.Why)
	}
	if errors.Is(err, errHearingFormat) {
		return errJudgement
	}
	if err != nil && !errors.Is(err, errNoHearing) {
		return errUnsaved
	}
	d.mu.Lock()
	delete(d.hearings, a.Case)
	d.mu.Unlock()
	if err != nil {
		return errNoLease
	}
	return nil
}

func (j *judgeJob) record(id string) (Record, bool) {
	at := slices.IndexFunc(j.records, func(r Record) bool { return r.ID == id })
	if at < 0 {
		return Record{}, false
	}
	return j.records[at], true
}

func (j *judgeJob) check(stage, subject string, a Judgement) error {
	against := map[string]string{reviewStage: "escalate", verdictStage: "guilty"}[stage]
	switch {
	case a.Decision != "clear" && a.Decision != against,
		strings.TrimSpace(a.Why) == "", len([]rune(a.Why)) > whyLength, len([]rune(a.Charge)) > chargeLength, len([]rune(a.Judge)) > 60,
		a.Decision == "guilty" && (strings.TrimSpace(a.Charge) == "" || strings.TrimSpace(a.Judge) == ""),
		a.Decision != "clear" && (!slices.Contains(caseRules, a.Rule) || len(a.Evidence) == 0):
		return errJudgement
	}
	if a.Decision == "clear" {
		a.Evidence = nil
	} else {
		a.Abusive = nil
	}
	for _, id := range a.Evidence {
		r, known := j.record(id)
		// What nobody could read has hurt nobody.
		if !known || r.Who != subject || a.Rule == harmRule && r.Kind != humanKind && r.Kind != nameKind {
			return errJudgement
		}
	}
	for _, id := range a.Abusive {
		at := slices.IndexFunc(j.reports, func(c Complaint) bool { return c.ID == id })
		if at < 0 || len(a.Needed[id]) > mostKept || !slices.Contains(a.Needed[id], j.reports[at].Remark.ID) ||
			slices.ContainsFunc(a.Needed[id], func(r string) bool { _, known := j.record(r); return !known }) {
			return errJudgement
		}
	}
	return nil
}

// flag keeps what the second keeper thinks of the reports themselves.
func (d *docket) flag(q *inquiry, job *judgeJob, reports []Complaint, gone []string, a Judgement) {
	if slices.Contains(gone, q.subject.ID) {
		return
	}
	for _, c := range reports {
		if !slices.Contains(a.Abusive, c.ID) {
			continue
		}
		who, known := d.chat.reporter(c)
		quoted := slices.ContainsFunc(job.records, func(r Record) bool { return slices.Contains(a.Needed[c.ID], r.ID) && slices.Contains(gone, r.Who) })
		if !known || quoted {
			continue
		}
		if err := d.abuse.flag(Suspicion{Reporter: who, Subject: q.subject, Case: q.id, Report: Report{ID: c.ID, Record: c.Remark.ID, Reason: c.Reason}, Why: a.Why, Records: job.records, Needed: a.Needed[c.ID]}); err != nil {
			log.Printf("report %s was not flagged: %v", c.ID, err)
		}
	}
}

// convict files the case. Words that hurt cost a day, then a week, and only the
// third time a person has to let somebody out.
func (d *docket) convict(q *inquiry, job *judgeJob, reports []Complaint, review *Judgement, a Judgement) (closing, error) {
	own := Case{Subject: q.subject, Origin: "report", Rule: a.Rule, Charge: a.Charge, Reason: a.Why, Judge: a.Judge, Opened: d.now()}
	if review != nil {
		own.Review = review.Why
	}
	for _, id := range a.Evidence {
		r, _ := job.record(id)
		if !slices.ContainsFunc(own.Evidence, func(u Utterance) bool { return u.ID == id }) {
			own.Evidence = append(own.Evidence, r.Utterance)
		}
	}
	if _, err := d.file(q.id, own, reports); err != nil {
		return closing{}, err
	}
	return closingOf(own, nil), nil
}

// file puts the one who did it in jail. The case is empty when all of it was said before
// the last pause for words that hurt: then they are only taken away.
func (d *docket) file(id string, own Case, reports []Complaint) (Case, error) {
	own.Source = reports[len(reports)-1].Remark.Source
	if own.Rule == harmRule {
		until, counts := d.cases.sentence(own)
		if !counts {
			log.Printf("case %s: remarks from before the last pause are taken away without a new one", id)
			return Case{}, nil
		}
		own.Until = until
	}
	var reporters []Party
	for _, c := range reports {
		if who, known := d.chat.reporter(c); known && !slices.Contains(reporters, who) {
			reporters = append(reporters, who)
		}
	}
	filed, err := d.cases.open(own, reporters)
	if err != nil {
		return Case{}, errUnsaved
	}
	return filed[0], nil
}

func closingOf(k Case, resolve []string) closing {
	c := closing{viewer: k.Subject.ID, resolve: resolve}
	for _, u := range k.Evidence {
		if u.Kind == nameKind {
			c.name = u.Text
		} else {
			c.strike = append(c.strike, u.ID)
		}
	}
	return c
}

// catchUp settles what is left while no decision is on its way: until the chat is done,
// what settle has in hand looks as if nobody had decided about it.
func (d *docket) catchUp() {
	d.ending.Lock()
	defer d.ending.Unlock()
	d.settle()
}

// settle has the chat delete what a case left over. What fails stays for the next
// time. The caller holds ending.
func (d *docket) settle() {
	d.mu.Lock()
	list := d.closings
	d.closings = nil
	d.mu.Unlock()
	var failed []closing
	for _, c := range list {
		if err := d.chat.conclude(c); err != nil {
			log.Printf("the chat could not close a report: %v", err)
			failed = append(failed, c)
		}
	}
	if len(failed) > 0 {
		d.mu.Lock()
		d.closings = append(failed, d.closings...)
		d.mu.Unlock()
	}
}

// tend runs now and then, also while no keeper is there.
func (d *docket) tend() {
	d.catchUp()
	d.lateHearings()
	d.mu.Lock()
	defer d.mu.Unlock()
	d.expire(d.now())
}

// attended tells whether a keeper judges reports. One may be busy with a case for as
// long as inquiryLease.
func (d *docket) attended() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.now().Sub(d.visited) < inquiryLease+time.Minute
}

func textsOf(reports []Complaint) []string {
	var seen, texts []string
	for _, c := range reports {
		if !slices.Contains(seen, c.Remark.ID) {
			seen, texts = append(seen, c.Remark.ID), append(texts, c.Remark.Text)
		}
	}
	return texts
}

// list is what the console shows of reports without a conclusion, oldest first.
func (d *docket) list() []Undecided {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.expire(d.now())
	d.hold()
	list := []Undecided{}
	for _, q := range d.inquiries {
		list = append(list, Undecided{ID: q.id, Subject: q.subject, Origin: "report", Since: q.since, Failure: q.failure, Tries: q.tries, Stuck: q.stuck, Remarks: len(remarksOf(q.reports)), Texts: textsOf(q.reports), Items: itemsOf(q.reports)})
	}
	seen, about := map[string]int{}, map[string][]Complaint{}
	for _, c := range d.waiting {
		about[c.Remark.Viewer] = append(about[c.Remark.Viewer], c)
	}
	for _, c := range d.waiting {
		at, known := seen[c.Remark.Viewer]
		if !known {
			at = len(list)
			seen[c.Remark.Viewer] = at
			list = append(list, Undecided{ID: c.ID, Subject: Party{Kind: humanKind, ID: c.Remark.Viewer, Name: c.Remark.Name}, Origin: "report", Since: c.At, Remarks: d.left(c.Remark.Viewer), Texts: textsOf(about[c.Remark.Viewer]), Items: itemsOf(about[c.Remark.Viewer])})
		}
	}
	slices.SortStableFunc(list, func(a, b Undecided) int { return a.Since.Compare(b.Since) })
	return list
}

// retry sends a case again that waits for a person.
func (d *docket) retry(id string) (Party, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, q := range d.inquiries {
		if d.keepers && q.id == id && q.stuck {
			q.stuck, q.strikes, q.next = false, 0, time.Time{}
			d.wake()
			return q.subject, nil
		}
	}
	return Party{}, told("沒有改變：這個案件不用重送，請重新整理。")
}

// again has a remark judged once more that was let pass.
func (d *docket) again(remark string) (Party, error) {
	reports, err := d.chat.reopen(remark)
	if err != nil {
		return Party{}, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	// A person asks, so it does not wait behind a crowd.
	d.waiting = append(d.waiting, reports...)
	d.wake()
	return Party{Kind: humanKind, ID: reports[0].Remark.Viewer, Name: reports[0].Remark.Name}, nil
}
