package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"sync"
	"time"
)

const (
	// verdictNight breaks no rule, but frightens children.
	verdictNight = "night"
	// verdictAway means that no checker was there to take the line.
	verdictAway = "away"

	checkBatch = 150 * time.Millisecond
	// leastTime is the least time a checker needs to answer at all.
	leastTime   = 300 * time.Millisecond
	checkerGone = 30 * time.Second
	// returnTime is how long a checker that was called back may take.
	returnTime   = 3 * time.Minute
	mostLines    = 25
	patientLease = 10 * time.Second
	// mostChecks keeps a text that no checker can answer from using up the quota.
	mostChecks = 3

	// silentFor is how long there may be no verdict at all before talking stops.
	silentFor = time.Minute
	// probePause saves the quota of a checker that comes for work but never answers.
	probePause   = time.Minute
	longestBreak = 7 * 24 * time.Hour
	nameSwitch   = "names"
	probeText    = "今天的海好藍"
)

// longTexts take a checker longer than a line that is said.
var longTexts = map[string]bool{"diary": true, "story": true, "ai_name": true}

// checkLine is a text that nobody may see before a checker has passed it.
type checkLine struct {
	id, text, kind string
	// group holds lines together that are of no use without each other.
	group int
	// before is the story up to this line.
	before []string
	asked  time.Time
	// deadline is zero for a line that can wait.
	deadline time.Time
	lease    time.Duration
	most     int
	tries    int
	taken    bool
	answer   chan string
}

func (l *checkLine) decide(verdict string) {
	select {
	case l.answer <- verdict:
	default:
	}
}

type checkLease struct {
	lines []*checkLine
	until time.Time
}

// checkDesk hands lines to a checker, who comes from outside to fetch them. It
// uses real time, because people and models wait for each other here.
type checkDesk struct {
	verdicts []string

	mu     sync.Mutex
	queue  []*checkLine
	leases map[string]*checkLease
	number int
	seen   time.Time
	// gap is the least time between two batches, unless one is full, and sent is when
	// the last one went out.
	gap    time.Duration
	sent   time.Time
	asking int
	fresh  chan struct{}

	// stuck is since when there has been no verdict although one was needed.
	stuck time.Time
	quiet bool
	// rests is until when the checker takes a break, as it has told us.
	rests time.Time
	// why is the limit that made it take the break.
	why string
	// recalled is set once a person has ended the break, until the checker knows.
	recalled bool
	// returns is when that was, until the checker comes for work.
	returns time.Time
	// probed is when a line of our own was last sent.
	probed time.Time
	// told hears when talking stops and when it goes on.
	told func(quiet bool)
}

const (
	// nameTime is how long somebody waits for the verdict on a name or a description.
	nameTime  = 30 * time.Second
	wordsTime = 20 * time.Second
)

var (
	errUnfit     = errors.New("this cannot be shown in the park, so nothing was stored; choose other words. An ordinary text is refused now and then, which is no offence")
	errNotVetted = errors.New("the checker gave no answer, so nothing was stored; this is not your fault, try again in a few minutes")
)

func (r *Resort) deskFor(kind string) *checkDesk {
	if kind == "story" || kind == "ai_name" {
		return r.stories
	}
	return r.speech
}

// checkWords has a diary entry or a sentence of a campfire story checked, and
// answers later. A story stays on the page all day, so it may not frighten
// children at any hour.
func (r *Resort) checkWords(kind, text string, before []string, done func(string)) {
	go func() {
		verdict := r.deskFor(kind).judge(kind, text, wordsTime, before...)
		if verdict == verdictNight {
			verdict = verdictBlock
		}
		done(verdict)
	}()
}

// inspect has a text checked that everybody can read all day: the name of an AI
// (ai_name) or how its avatar plays (strategy). Unchecked means that nobody has
// judged it, also because the check is switched off. It can take nameTime.
func (r *Resort) inspect(kind, text string) (checked, fit bool) {
	if !r.controls.allows(nameSwitch) {
		return false, false
	}
	verdict := r.deskFor(kind).judge(kind, text, nameTime)
	return verdict != verdictNone && verdict != verdictAway, verdict == verdictPass
}

// vetName keeps out a new name that has not passed, while names are checked.
func (r *Resort) vetName(name string) error {
	if !r.controls.allows(nameSwitch) {
		return nil
	}
	switch checked, fit := r.inspect("ai_name", name); {
	case !checked:
		return errNotVetted
	case !fit:
		return errUnfit
	}
	return nil
}

func newCheckDesk(verdicts ...string) *checkDesk {
	return &checkDesk{verdicts: append(verdicts, verdictPass, verdictBlock, verdictNone), leases: map[string]*checkLease{}, fresh: make(chan struct{}), told: func(bool) {}}
}

// present tells whether a checker is there.
func (d *checkDesk) present() bool { return d.asking > 0 || time.Since(d.seen) < checkerGone }

func parkClock(at time.Time) string { return at.In(taiwan).Format("1/2 15:04") }

// lastSeen tells when the checker last came for work.
func (d *checkDesk) lastSeen() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	switch {
	case time.Now().Before(d.rests):
		return "休息到 " + parkClock(d.rests)
	case d.present():
		return "正在運作"
	case d.seen.IsZero():
		return "還沒連上"
	}
	return fmt.Sprintf("沒有運作，最後一次在 %s", parkClock(d.seen))
}

// judge waits for the verdict on a text. Within a limited time the answer is
// verdictNone when there is none, and verdictAway when no checker came for the text. Without
// a limit it waits for a checker as long as it takes, and is verdictNone only after
// several tries in vain.
func (d *checkDesk) judge(kind, text string, within time.Duration, before ...string) string {
	d.mu.Lock()
	if within > 0 && (!d.present() || time.Now().Before(d.rests)) {
		d.mu.Unlock()
		return verdictAway
	}
	d.number++
	line := &checkLine{id: "s" + strconv.Itoa(d.number), group: d.number, text: text, kind: kind, before: before, asked: time.Now(), lease: checkTime, most: mostChecks, answer: make(chan string, 1)}
	if longTexts[kind] {
		line.lease = patientLease
	}
	if within > 0 && within <= checkTime {
		line.most = 2
	}
	var late <-chan time.Time
	if within > 0 {
		line.deadline = line.asked.Add(within)
		timer := time.NewTimer(within)
		defer timer.Stop()
		late = timer.C
	}
	d.put(line)
	d.mu.Unlock()
	verdict := verdictNone
	select {
	case verdict = <-line.answer:
	case <-late:
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.queue = slices.DeleteFunc(d.queue, func(l *checkLine) bool { return l == line })
	if verdict != verdictNone {
		d.stuck = time.Time{}
	} else if d.stuck.IsZero() {
		d.stuck = line.asked
	}
	if verdict == verdictNone && !line.taken {
		return verdictAway
	}
	return verdict
}

// chatDesk is the way from the chat to its checker.
type chatDesk struct{ desk *checkDesk }

func newChatDesk(d *checkDesk) chatDesk {
	d.gap = chatGap
	return chatDesk{d}
}

func (c chatDesk) ready() error {
	if until, resting := c.desk.resting(); resting {
		return checkerRests{until}
	}
	if c.desk.returning() {
		return errReturning
	}
	c.desk.mu.Lock()
	defer c.desk.mu.Unlock()
	if !c.desk.present() {
		return errNoChecker
	}
	return nil
}

func (c chatDesk) check(ctx context.Context, lines []Line) (map[string]string, error) {
	d, now := c.desk, time.Now()
	deadline, _ := ctx.Deadline()
	d.mu.Lock()
	d.number++
	var asked []*checkLine
	for _, l := range lines {
		asked = append(asked, &checkLine{id: l.ID, group: d.number, text: l.Text, kind: l.Kind, asked: now, deadline: deadline, lease: chatLease, most: 2, answer: make(chan string, 1)})
	}
	d.put(asked...)
	d.mu.Unlock()
	defer func() {
		d.mu.Lock()
		defer d.mu.Unlock()
		d.queue = slices.DeleteFunc(d.queue, func(l *checkLine) bool { return slices.Contains(asked, l) })
	}()
	verdicts := map[string]string{}
	for _, l := range asked {
		select {
		case verdicts[l.id] = <-l.answer:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return verdicts, nil
}

func (d *checkDesk) isQuiet() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.quiet
}

// review stops all talking when no verdict has come for a while, and lets it go
// on once a line of our own gets one.
func (d *checkDesk) review(now time.Time) {
	d.mu.Lock()
	if now.Before(d.rests) {
		d.mu.Unlock()
		return
	}
	if !d.present() && d.stuck.IsZero() {
		d.stuck = now
	}
	present, was := d.present(), d.quiet
	if !was && !d.stuck.IsZero() && now.Sub(d.stuck) >= silentFor {
		d.quiet = true
	}
	stopped := d.quiet && !was
	probe := !d.quiet || now.Sub(d.probed) >= probePause
	d.mu.Unlock()
	if stopped {
		d.told(true)
	}
	if !present || !probe || !was && !stopped && d.settled() {
		return
	}
	d.mu.Lock()
	d.probed = now
	d.mu.Unlock()
	if verdict := d.judge(saying, probeText, checkTime); verdict == verdictNone || verdict == verdictAway {
		return
	}
	d.mu.Lock()
	was, d.quiet = d.quiet, false
	d.mu.Unlock()
	if was {
		d.told(false)
	}
}

// rest notes that the checker stays away for a while. It ends early when the
// checker comes for work again.
func (d *checkDesk) rest(until time.Time, why string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.recalled {
		d.recalled = false
		return errRecalled
	}
	if left := time.Until(until); left <= 0 || left > longestBreak {
		return errors.New("until must be a time within the next 7 days")
	}
	why = cmp.Or(why, breakQuota)
	if !slices.Contains([]string{breakDay, breakWeek, breakQuota, breakRate}, why) {
		return errors.New("why must be day, week, quota or rate")
	}
	d.rests, d.why, d.returns = until, why, time.Time{}
	return nil
}

// Why a checker takes a break. Only the first two are limits of our own that a person
// can lift: its account is used up, or it is held back for safety.
const (
	breakDay   = "day"
	breakWeek  = "week"
	breakQuota = "quota"
	breakRate  = "rate"
	// breakStop is for a program that is being stopped. Only the police say so.
	breakStop = "stop"
)

// errRecalled asks the checker to come back. If it cannot, its next break is accepted.
var errRecalled = errors.New("a person has ended the break: come for work again, or ask once more if that is not possible")

func (d *checkDesk) recall() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !time.Now().Before(d.rests) || d.why != breakDay && d.why != breakWeek {
		return false
	}
	d.rests, d.recalled, d.returns = time.Time{}, true, time.Now()
	return true
}

func (d *checkDesk) resting() (time.Time, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.rests, time.Now().Before(d.rests)
}

// returning tells that the checker was called back and has not come yet.
func (d *checkDesk) returning() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return time.Since(d.returns) < returnTime
}

func (d *checkDesk) restsFor() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.why
}

// silent tells whether nobody can talk because of the checker.
func (d *checkDesk) silent() bool {
	_, resting := d.resting()
	return resting || d.isQuiet()
}

// settled tells that the last verdict that was needed has come.
func (d *checkDesk) settled() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.stuck.IsZero()
}

func (d *checkDesk) serve() {
	for now := range time.Tick(5 * time.Second) {
		d.review(now)
	}
}

func (d *checkDesk) put(lines ...*checkLine) {
	d.queue = append(d.queue, lines...)
	close(d.fresh)
	d.fresh = make(chan struct{})
}

func (d *checkDesk) waiting() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	count := len(d.queue)
	for _, lease := range d.leases {
		count += len(lease.lines)
	}
	return count
}

type CheckLine struct {
	ID   string `json:"id"`
	Kind string `json:"kind,omitempty"`
	Text string `json:"text"`
	// Before is what a story has said so far, the oldest first.
	Before []string `json:"before,omitempty"`
}

type CheckWork struct {
	Batch string      `json:"batch"`
	Lease int64       `json:"lease_ms"`
	Lines []CheckLine `json:"lines"`
}

// next answers lines to check, or nothing after waiting in vain. Lines that come
// at about the same time go out together.
func (d *checkDesk) next(gone <-chan struct{}, most int, wait time.Duration) *CheckWork {
	d.mu.Lock()
	d.asking++
	d.rests, d.recalled, d.returns = time.Time{}, false, time.Time{}
	defer func() {
		d.asking--
		d.seen = time.Now()
		d.mu.Unlock()
	}()
	end := time.Now().Add(wait)
	for {
		now := time.Now()
		d.expire(now)
		pause := end.Sub(now)
		if len(d.queue) > 0 {
			ripe := max(d.queue[0].asked.Add(checkBatch).Sub(now), d.sent.Add(d.gap).Sub(now))
			if ripe <= 0 || len(d.queue) >= most {
				return d.hand(most, now)
			}
			pause = min(pause, ripe)
		}
		if pause <= 0 {
			return nil
		}
		for _, lease := range d.leases {
			pause = min(pause, max(time.Millisecond, lease.until.Sub(now)))
		}
		fresh := d.fresh
		d.mu.Unlock()
		timer := time.NewTimer(pause)
		select {
		case <-fresh:
		case <-timer.C:
		case <-gone:
			timer.Stop()
			d.mu.Lock()
			return nil
		}
		timer.Stop()
		d.mu.Lock()
	}
}

// hand gives out lines of one kind of lease, because a batch has only the time of
// its shortest one. What is said goes first, since somebody waits for it.
func (d *checkDesk) hand(most int, now time.Time) *CheckWork {
	d.number++
	lease := slices.MinFunc(d.queue, func(a, b *checkLine) int { return cmp.Compare(a.lease, b.lease) }).lease
	d.sent = now
	size, taken := map[int]int{}, map[int]bool{}
	for _, l := range d.queue {
		size[l.group]++
	}
	var lines []*checkLine
	d.queue = slices.DeleteFunc(d.queue, func(l *checkLine) bool {
		fits := l.lease == lease && len(lines) < most && (len(lines) == 0 || taken[l.group] || len(lines)+size[l.group] <= most)
		taken[l.group] = taken[l.group] || fits
		if fits {
			lines = append(lines, l)
		}
		return fits
	})
	until := now.Add(lease)
	work := &CheckWork{Batch: "b" + strconv.Itoa(d.number)}
	for _, l := range lines {
		if !l.deadline.IsZero() && l.deadline.Before(until) {
			until = l.deadline
		}
		l.taken = true
		work.Lines = append(work.Lines, CheckLine{l.id, l.kind, l.text, l.before})
	}
	work.Lease = until.Sub(now).Milliseconds()
	d.leases[work.Batch] = &checkLease{lines, until}
	return work
}

// expire takes back work whose time is over, and drops lines that no checker
// could still answer in time.
func (d *checkDesk) expire(now time.Time) {
	for batch, lease := range d.leases {
		if !now.Before(lease.until) {
			d.retry(batch, now)
		}
	}
	d.queue = slices.DeleteFunc(d.queue, func(l *checkLine) bool {
		late := !l.deadline.IsZero() && l.deadline.Sub(now) < leastTime
		if late {
			l.decide(verdictNone)
		}
		return late
	})
}

// retry gives lines without a conclusion one more chance if there is time.
func (d *checkDesk) retry(batch string, now time.Time) {
	lines := d.leases[batch].lines
	delete(d.leases, batch)
	var again []*checkLine
	for _, l := range lines {
		l.tries++
		if l.tries < l.most && (l.deadline.IsZero() || l.deadline.Sub(now) >= leastTime) {
			again = append(again, l)
		} else {
			l.decide(verdictNone)
		}
	}
	if len(again) > 0 {
		d.put(again...)
	}
}

// result takes the verdicts on a batch. Unless they fit the batch exactly, none
// of them counts.
func (d *checkDesk) result(batch string, verdicts map[string]string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	now := time.Now()
	d.expire(now)
	lease := d.leases[batch]
	if lease == nil {
		return errNoLease
	}
	fits := len(verdicts) == len(lease.lines)
	for _, l := range lease.lines {
		fits = fits && slices.Contains(d.verdicts, verdicts[l.id])
	}
	if !fits {
		d.retry(batch, now)
		return errors.New("every line of the batch needs one verdict, and nothing else")
	}
	delete(d.leases, batch)
	for _, l := range lease.lines {
		l.decide(verdicts[l.id])
	}
	return nil
}

func (d *checkDesk) failed(batch string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	now := time.Now()
	d.expire(now)
	if d.leases[batch] == nil {
		return errNoLease
	}
	d.retry(batch, now)
	return nil
}
