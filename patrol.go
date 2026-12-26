package main

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"math"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	scanRole = "scan"

	roundEvery = 5 * time.Minute
	// backlogEvery is for a round after one that could not read everything.
	backlogEvery = 3 * time.Minute
	// hurryEvery is for a round while a line has waited for waitsLong. Each round goes to one
	// place, so with many places it is their number that decides how long lines wait.
	hurryEvery = 20 * time.Second
	waitsLong  = 5 * time.Minute
	roundLease = time.Minute
	scanLease  = 5 * time.Minute
	scanAgain  = 5 * time.Minute
	// longUnseen is when the console warns about a place.
	longUnseen = time.Hour
	mostPlaces = 20
	mostUnseen = 40
	mostSeen   = 10
	// linesAround is how many lines before and after a reported one are read with it.
	linesAround = 2
	scanTries   = 3
	// reportsInRow is how many batches of reports go before a round that is due.
	reportsInRow = 5
	// calledAgain is how long a place where people call for help waits after the police
	// went there for that, so that nobody can keep them in one place.
	calledAgain = time.Minute
	// idleLook spares the disk while there is nothing to read.
	idleLook    = 30 * time.Second
	fewUnread   = 5
	manyLate    = 25
	mostUnread  = 10
	shownLines  = 50
	suspectLife = 30 * 24 * time.Hour
	onDutyFor   = 2 * time.Minute
	// guestsTogether is how long the first line of an AI from outside waits for more, unless
	// the console says otherwise.
	guestsTogether  = 20 * time.Second
	settingScanWait = "scan-together"
	// goneFor is how long the police may stay away before AIs from outside are stopped from
	// talking. idleFor is how long they may come and get nothing read, unless the console
	// says otherwise.
	goneFor         = 5 * time.Minute
	idleFor         = 15 * time.Minute
	settingScanIdle = "scan-idle"
	guardEvery      = 10 * time.Second
	// awayMost is how long the police may have been gone when a start still gives them
	// time to come back. One start after the other must not do so for ever.
	awayMost = 10 * time.Minute

	flaggedSuspect    = "flagged"
	unreadableSuspect = "unreadable"

	// autoClosed is the action in the journal when AIs from outside were stopped from
	// talking, and the others are its codes.
	autoClosed  = "自動關閉"
	stopEnding  = "police_stopping"
	stopResting = "police_resting"
	stopAbsent  = "police_absent"
	stopFailing = "police_failing"
	stopGarbled = "too_many_unreadable"
)

// callsForHelp is what brings the police to a place at once, whoever it was said to.
var callsForHelp = regexp.MustCompile(askedForHelp.String() + `|詐騙|騙子|壞人|小偷|救命|可疑|有問題|叫警察|警察快|\bscam|\bhelp me\b|\bcall the police\b`)

var errScan = errors.New("format: the answer does not fit the batch")

// Suspect is something a patrol noticed. Nobody is judged or held for it. The words are
// a copy, because the talk itself is gone after a day.
type Suspect struct {
	ID   string    `json:"id"`
	Kind string    `json:"kind"`
	At   time.Time `json:"at"`
	Who  string    `json:"who"`
	Why  string    `json:"why,omitempty"`
	// Sort is one of flagSorts. Unlike Why it never repeats what was said.
	Sort    string      `json:"sort,omitempty"`
	Records []Utterance `json:"records"`
}

// reread is a line that has to be read once more, without its words.
type reread struct {
	Record string    `json:"record"`
	Who    string    `json:"who"`
	Place  string    `json:"place"`
	Due    time.Time `json:"due"`
	Tries  int       `json:"tries"`
	// Batch is how many may go together. Lines sort by it, so hard ones stay apart.
	Batch int `json:"batch"`
	// Report is set for a line that a resident reported. Those of one report go together.
	Report string `json:"report,omitempty"`
}

type patrolState struct {
	Last int `json:"last"`
	// Seen is the number of the last line that was read at a place.
	Seen map[string]int64 `json:"seen"`
	// Visited is when a place was last read, or when something was first said there.
	Visited map[string]time.Time `json:"visited"`
	Patrol  time.Time            `json:"patrol,omitzero"`
	// Came is when the police were last there, up to a minute earlier.
	Came time.Time `json:"came,omitzero"`
	// Worked is when the police last read something or found nothing to read, up to a
	// minute earlier.
	Worked time.Time `json:"worked,omitzero"`
	// Missed counts the batches in a row of which nothing was read. GaveUp is set once such
	// lines were given up, which only excuses the first of them.
	Missed int      `json:"missed,omitempty"`
	GaveUp bool     `json:"gave_up,omitempty"`
	Again  []reread `json:"again,omitempty"`
	// Reported has the lines that were ever read again because of a report, so that no
	// number of reports has the same one read twice.
	Reported map[string]time.Time `json:"reported,omitempty"`
	// Ahead has the lines that were read before others at their place, so Seen does not
	// cover them.
	Ahead map[string]time.Time `json:"ahead,omitempty"`
	// Failed counts the visits to a place in a row that ended without an answer.
	Failed map[string]int `json:"failed,omitempty"`
	// Unread counts what a resident said in a day that could not be read.
	Unread map[string]int `json:"unread,omitempty"`
	// Found counts the suspects of a day, also those that were deleted since.
	Found int    `json:"found,omitempty"`
	Day   string `json:"day,omitempty"`
}

func (s patrolState) clone() patrolState {
	s.Seen, s.Visited, s.Failed, s.Unread = copied(s.Seen), copied(s.Visited), copied(s.Failed), copied(s.Unread)
	s.Again, s.Reported, s.Ahead = slices.Clone(s.Again), copied(s.Reported), copied(s.Ahead)
	return s
}

func copied[V any](m map[string]V) map[string]V {
	if m == nil {
		return map[string]V{}
	}
	return maps.Clone(m)
}

type PatrolPlace struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Unread  int    `json:"unread"`
	Minutes int    `json:"minutes_since_visit"`
}

type PatrolRound struct {
	Round  string        `json:"round"`
	Lease  int64         `json:"lease_ms"`
	Places []PatrolPlace `json:"places"`
}

type ScanRecord struct {
	ID    string `json:"id"`
	Who   string `json:"who"`
	To    string `json:"to"`
	Place string `json:"place"`
	At    int64  `json:"at"`
	Kind  string `json:"kind"`
	Text  string `json:"text"`
	Count int    `json:"count,omitempty"`
	Seen  bool   `json:"seen"`
}

type ScanWork struct {
	Batch   string       `json:"batch"`
	Lease   int64        `json:"lease_ms"`
	Records []ScanRecord `json:"records"`
}

type ScanFlag struct {
	Who     string   `json:"who"`
	Records []string `json:"records"`
	Why     string   `json:"why"`
	Kind    string   `json:"kind"`
}

// flagSorts are what the police may call something they noticed.
var flagSorts = []string{"credentials", "leak", "link", "impersonation", "override", "intrusion", "collusion"}

// ScanAnswer has pointers to tell a list that is empty from one that is missing.
type ScanAnswer struct {
	Batch  string      `json:"batch"`
	Flags  *[]ScanFlag `json:"flags"`
	Unread *[]string   `json:"unread"`
	Late   *[]string   `json:"late"`
	Retry  *[]string   `json:"retry"`
	Failed string      `json:"failed"`
}

type scanBatch struct {
	id, place string
	until     time.Time
	records   []Utterance
	seen      map[string]bool
	// again holds the lines of a batch that is read once more.
	again map[string]reread
	// ahead is set if the new lines are read before others at their places.
	ahead bool
}

// patrols hands what residents said to those who read it afterwards, one round at a
// time, and keeps what they noticed. mu may be held while the talk is read, never the
// other way round.
type patrols struct {
	store *store
	now   func() time.Time
	talk  *talkBook
	named func(place string) string
	// listed is told who was put on the list, and whether that was for saying too much in a
	// day that could not be read. It is called without the lock.
	listed func(id string, suspects []string, garbled bool)
	// guest tells whether somebody is an AI from outside.
	guest func(id string) bool
	// together is how long the first line of those waits for more.
	together func() time.Duration
	// idle is how long nothing may be read before those are stopped from talking.
	idle func() time.Duration
	// guestLines counts what those said, and guestsRead is the count at which none of it
	// was left. That spares the disk.
	guestLines atomic.Int64
	guestsRead int64

	// beside answers where the police are, and how long they let what is said there add up.
	beside func() (places []string, gather time.Duration)
	// post is the post of somebody on the staff, or "".
	post func(id string) string

	// calls has the last call for help at each place, and spoken what was said there, until
	// it is read. They have a lock of their own, so that nobody who speaks waits for the police.
	callsMu sync.Mutex
	calls   map[string]Utterance
	spoken  map[string][]Utterance
	// news is closed when there may be something to read at once.
	news chan struct{}
	// gather is the last one that beside answered, and due that news come after it.
	gather time.Duration
	due    bool

	// answered is when the police last went to a place because of a call, and stood when
	// they read what was said where they were. Both are behind mu.
	answered map[string]time.Time
	stood    map[string]time.Time

	mu       sync.Mutex
	state    patrolState
	suspects []Suspect
	began    time.Time
	looked   time.Time
	// every is how long after the last round the next one comes.
	every time.Duration
	// inRow counts the batches of reports and the calls since the last round.
	inRow    int
	round    *PatrolRound
	roundEnd time.Time
	batch    *scanBatch
	started  time.Time
	came     time.Time
	worked   time.Time
	rests    time.Time
	why      string
	// noticed waits to be told to the court, which refer does.
	noticed []sighting
	refer   func(sighting)
}

// sighting is a suspect with what was said around it.
type sighting struct {
	Suspect
	around []Utterance
}

func newPatrols(s *store, talk *talkBook, named func(string) string, now func() time.Time) *patrols {
	p := &patrols{beside: func() ([]string, time.Duration) { return nil, 0 }, post: func(string) string { return "" }, calls: map[string]Utterance{}, spoken: map[string][]Utterance{}, news: make(chan struct{}), stood: map[string]time.Time{}, answered: map[string]time.Time{}, store: s, now: now, talk: talk, named: named, started: now(), refer: func(sighting) {}, listed: func(string, []string, bool) {}, guest: func(string) bool { return false }, together: func() time.Duration { return guestsTogether }, idle: func() time.Duration { return idleFor }}
	p.guestLines.Store(1)
	talk.added = p.heard
	for name, value := range map[string]any{"patrol": &p.state, "suspects": &p.suspects} {
		if err := s.read(value, talkFolder, name); err != nil && !errors.Is(err, fs.ErrNotExist) {
			log.Fatalf("%s: %v", name, err)
		}
	}
	p.state = p.state.clone()
	p.worked = p.state.Worked
	// A round or a batch is not saved until it is answered, so a restart would use its number again.
	p.state.Last = max(p.state.Last, int(now().Unix()))
	return p
}

func (p *patrols) manage(c *controls) {
	usual := int(guestsTogether.Seconds())
	p.together = func() time.Duration { return time.Duration(c.number(settingScanWait, usual)) * time.Second }
	c.define(Setting{ID: settingScanWait, Title: "警察等多久才讀外面的 AI 說的話", Unit: "秒", Min: 5, Max: 300,
		Effect: fmt.Sprintf("從第一句算起，這段時間內的話一起讀。數字越大，警察讀的次數越少，但越晚發現問題。平常是 %d。", usual),
		read:   func() int { return c.number(settingScanWait, usual) },
		set:    func(n int) error { return c.setNumber(settingScanWait, n) }})
	most := int(idleFor.Minutes())
	p.idle = func() time.Duration { return time.Duration(c.number(settingScanIdle, most)) * time.Minute }
	c.define(Setting{ID: settingScanIdle, Title: "警察多久讀不成功，就關掉外面的 AI 說話", Unit: "分鐘", Min: 10, Max: 30,
		Effect: fmt.Sprintf("警察有來，但一直讀失敗才算；沒有話可讀不算。關掉以後，要由人再打開。數字越大，沒人讀的話可能越多。平常是 %d。警察完全沒來時固定 %d 分鐘就關，不受這裡影響。", most, int(goneFor.Minutes())),
		read:   func() int { return c.number(settingScanIdle, most) },
		set:    func(n int) error { return c.setNumber(settingScanIdle, n) }})
}

// keep saves both files before anything counts. The suspects go first: a line that is
// read twice does no harm, one that got lost does. The lock is held.
func (p *patrols) keep(state patrolState, suspects []Suspect) error {
	if err := p.store.save(suspects, talkFolder, "suspects"); err != nil {
		log.Printf("suspects were not saved: %v", err)
		return errUnsaved
	}
	p.suspects = suspects
	if err := p.store.save(state, talkFolder, "patrol"); err != nil {
		log.Printf("the patrol was not saved: %v", err)
		return errUnsaved
	}
	p.state = state
	return nil
}

func (p *patrols) busy(now time.Time) bool {
	return p.batch != nil && now.Before(p.batch.until) || p.round != nil && now.Before(p.roundEnd)
}

// heard is called for every line that is written down.
func (p *patrols) heard(u Utterance) {
	if u.said() && p.guest(u.From) {
		p.guestLines.Add(1)
	}
	if !u.said() || u.Place == "" || p.post(u.From) != "" {
		return
	}
	p.callsMu.Lock()
	defer p.callsMu.Unlock()
	lines := append(p.spoken[u.Place], u)
	p.spoken[u.Place] = lines[max(0, len(lines)-mostUnseen):]
	// A whisper would give away that somebody whispered about it.
	if u.Kind == saying && !u.ToPolice && callsForHelp.MatchString(u.Text) {
		p.calls[u.Place] = u
	}
	if p.calls[u.Place].ID == u.ID || p.toPolice(u) {
		p.wakeLocked()
	} else if !p.due && p.gather > 0 {
		p.due = true
		time.AfterFunc(p.gather, func() {
			p.callsMu.Lock()
			defer p.callsMu.Unlock()
			p.due = false
			p.wakeLocked()
		})
	}
}

// toPolice tells whether a line speaks to the police, if they are there.
func (p *patrols) toPolice(u Utterance) bool {
	return p.post(u.To) == policePost || strings.Contains(u.Text, postOf(policePost).Title)
}

func (p *patrols) changed() <-chan struct{} {
	p.callsMu.Lock()
	defer p.callsMu.Unlock()
	return p.news
}

// wakeLocked has the police look at once. callsMu is held.
func (p *patrols) wakeLocked() {
	close(p.news)
	p.news = make(chan struct{})
}

// besideLocked answers a round to where the police are, or nil. Nobody has to call them
// there: they hear it like everybody else in the cell. What is said to them does not wait
// for more, but no place gets more than one such round in that time.
func (p *patrols) besideLocked(places []string, gather time.Duration, now time.Time) *PatrolRound {
	maps.DeleteFunc(p.stood, func(_ string, at time.Time) bool { return now.Sub(at) >= gather })
	place := p.spokenBeside(places, gather, now)
	if place == "" {
		return nil
	}
	p.stood[place] = now
	return p.goLocked(place, now)
}

// spokenBeside answers which of the places to read first, or "". The lock is held.
func (p *patrols) spokenBeside(places []string, gather time.Duration, now time.Time) string {
	p.callsMu.Lock()
	defer p.callsMu.Unlock()
	p.gather = gather
	for place, lines := range p.spoken {
		if lines = slices.DeleteFunc(lines, func(u Utterance) bool { return !p.unseen(u) }); len(lines) == 0 {
			delete(p.spoken, place)
		} else {
			p.spoken[place] = lines
		}
	}
	var first Utterance
	for _, place := range places {
		lines := p.spoken[place]
		if _, just := p.stood[place]; just || len(lines) == 0 {
			continue
		}
		ready := now.Sub(lines[0].At) >= gather || slices.ContainsFunc(lines, p.toPolice)
		if ready && (first.ID == "" || lines[0].number() < first.number()) {
			first = lines[0]
		}
	}
	return first.Place
}

// calledLocked answers a round to the place where somebody called for help first, or nil.
func (p *patrols) calledLocked(now time.Time) *PatrolRound {
	maps.DeleteFunc(p.answered, func(_ string, at time.Time) bool { return now.Sub(at) >= calledAgain })
	place := p.calledFrom()
	if place == "" {
		return nil
	}
	p.answered[place] = now
	return p.goLocked(place, now)
}

// calledFrom answers where somebody called for help first, or "". The lock is held.
func (p *patrols) calledFrom() string {
	p.callsMu.Lock()
	defer p.callsMu.Unlock()
	maps.DeleteFunc(p.calls, func(_ string, u Utterance) bool { return !p.unseen(u) })
	var first Utterance
	for place, u := range p.calls {
		if _, just := p.answered[place]; !just && (first.ID == "" || u.number() < first.number()) {
			first = u
		}
	}
	return first.Place
}

// goLocked answers a round to one place, or nil if there is nothing to read.
func (p *patrols) goLocked(place string, now time.Time) *PatrolRound {
	places := p.waitingLocked(now)
	at := slices.IndexFunc(places, func(o PatrolPlace) bool { return o.ID == place })
	if at < 0 {
		return nil
	}
	p.inRow++
	return p.startLocked(places[at:at+1], now)
}

// arrive ends a rest. A request does so once and not while it waits, or one that nobody
// is behind any more would end the rest that was announced after it.
func (p *patrols) arrive() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.rests = time.Time{}
	p.cameLocked(p.now())
}

func (p *patrols) cameLocked(now time.Time) {
	// Whoever comes back after that long gets the whole time to read something.
	if before := cmp.Or(p.came, p.state.Came); now.Sub(before) >= goneFor {
		p.worked, p.state.Worked = now, now.UTC()
	}
	p.came = now
	if now.Sub(p.state.Came) < time.Minute {
		return
	}
	p.state.Came = now.UTC()
	if err := p.store.save(p.state, talkFolder, "patrol"); err != nil {
		log.Printf("that the police came was not saved: %v", err)
	}
}

// idleLocked notes that the police came and there was nothing to read. That is work too,
// but not while one batch after the other fails. The first may be from a program that
// died, and whoever asks now is a new one.
func (p *patrols) idleLocked(now time.Time) {
	if p.state.Missed > 1 {
		return
	}
	p.worked = now
	if now.Sub(p.state.Worked) < time.Minute {
		return
	}
	p.state.Worked = now.UTC()
	if err := p.store.save(p.state, talkFolder, "patrol"); err != nil {
		log.Printf("that the police worked was not saved: %v", err)
	}
}

// next answers a round to choose from, or lines to read at once, or nil.
func (p *patrols) next() any {
	// The islands have a lock of their own.
	places, gather := p.beside()
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	if now.Before(p.rests) {
		return nil
	}
	p.cameLocked(now)
	if p.busy(now) {
		return nil
	}
	if p.batch != nil {
		// Whoever had it never answered, perhaps because of what is in it.
		_ = p.takeLocked(ScanAnswer{Batch: p.batch.id, Failed: "timeout"}, now)
	}
	p.round, p.batch = nil, nil
	// Somebody waits for help, and nobody checks AIs from outside before others hear them.
	// But any number of such lines must not stop the rounds, nor calls for help at one place
	// after the other what those AIs say.
	if p.inRow >= reportsInRow {
		if round := p.roundLocked(now); round != nil {
			return round
		}
		if work := p.guestWorkLocked(now); work != nil {
			p.inRow = 0
			return work
		}
	}
	if work := p.rereadLocked(now, func(a reread) bool { return a.Report != "" }); work != nil {
		p.inRow++
		return work
	}
	if round := p.besideLocked(places, gather, now); round != nil {
		return round
	}
	if round := p.calledLocked(now); round != nil {
		return round
	}
	if work := p.guestWorkLocked(now); work != nil {
		p.inRow++
		return work
	}
	if work := p.rereadLocked(now, func(reread) bool { return true }); work != nil {
		return work
	}
	if round := p.roundLocked(now); round != nil {
		return round
	}
	p.idleLocked(now)
	return nil
}

// paceLocked is how long after a round to these places the next one comes.
func (p *patrols) paceLocked(places []PatrolPlace, now time.Time) time.Duration {
	if len(places) == 1 && places[0].Unread <= mostUnseen {
		return roundEvery
	}
	waits := func(u Utterance) bool { return p.unseen(u) && now.Sub(u.At) >= waitsLong }
	if len(p.talk.find(1, waits)) > 0 {
		return hurryEvery
	}
	return backlogEvery
}

// roundLocked answers a round if it is time for one and there is something to read.
func (p *patrols) roundLocked(now time.Time) *PatrolRound {
	if now.Sub(p.began) < p.every || now.Sub(p.looked) < idleLook {
		return nil
	}
	places := p.waitingLocked(now)
	if len(places) == 0 {
		p.looked = now
		return nil
	}
	p.every = p.paceLocked(places, now)
	// The police choose among the places, but not while one has waited for long.
	if places[0].Minutes >= int(waitsLong.Minutes()) {
		places = places[:1]
	}
	p.began, p.inRow = now, 0
	return p.startLocked(places, now)
}

func (p *patrols) startLocked(places []PatrolPlace, now time.Time) *PatrolRound {
	p.state.Last++
	p.roundEnd = now.Add(roundLease)
	p.round = &PatrolRound{fmt.Sprintf("p%d", p.state.Last), roundLease.Milliseconds(), places[:min(len(places), mostPlaces)]}
	return p.round
}

// waitingLocked lists the places with something to read, the longest unseen first.
func (p *patrols) waitingLocked(now time.Time) []PatrolPlace {
	list := []PatrolPlace{}
	for place, count := range p.talk.waiting(p.unseen) {
		if p.state.Visited[place].IsZero() {
			p.state.Visited[place] = now
		}
		if count > 0 {
			list = append(list, PatrolPlace{place, p.named(place), count, int(now.Sub(p.state.Visited[place]).Minutes())})
		}
	}
	slices.SortFunc(list, func(a, b PatrolPlace) int { return cmp.Or(b.Minutes-a.Minutes, strings.Compare(a.ID, b.ID)) })
	return list
}

// visit answers what was said at one of the places of the round.
func (p *patrols) visit(round, place string) (*ScanWork, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	p.cameLocked(now)
	if p.round == nil || p.round.Round != round || !now.Before(p.roundEnd) || !slices.ContainsFunc(p.round.Places, func(o PatrolPlace) bool { return o.ID == place }) {
		return nil, errNoLease
	}
	after := p.state.Seen[place]
	var before, records []Utterance
	fresh := 0
	for _, u := range p.talk.after(place, after) {
		if p.unseen(u) {
			records = append(append(records, before...), u)
			before = nil
			if fresh++; fresh == mostUnseen {
				break
			}
		} else {
			before = append(before, u)
		}
	}
	p.round = nil
	if fresh == 0 {
		return nil, errNoLease
	}
	records = append(p.talk.find(mostSeen, func(u Utterance) bool { return u.Place == place && u.number() <= after }), records...)
	slices.SortFunc(records, inOrder)
	batch := &scanBatch{place: place, seen: map[string]bool{}}
	spare := len(records) - fresh - mostSeen
	for _, u := range records {
		if !p.unseen(u) {
			if spare--; spare >= 0 {
				continue
			}
			batch.seen[u.ID] = true
		}
		batch.records = append(batch.records, u)
	}
	return p.handOut(batch, now), nil
}

// unseen tells whether a line was never handed out. The lock is held.
func (p *patrols) unseen(u Utterance) bool {
	_, ahead := p.state.Ahead[u.ID]
	return u.Place != "" && !ahead && u.number() > p.state.Seen[u.Place]
}

// guestWorkLocked hands out what AIs from outside said, for the first time or again.
func (p *patrols) guestWorkLocked(now time.Time) *ScanWork {
	if work := p.guestsLocked(now); work != nil {
		return work
	}
	return p.rereadLocked(now, func(a reread) bool { return p.guest(a.Who) })
}

// guestsLocked hands out what AIs from outside said, wherever that was, the oldest first.
func (p *patrols) guestsLocked(now time.Time) *ScanWork {
	lines := p.guestLines.Load()
	if lines == p.guestsRead {
		return nil
	}
	fresh := p.talk.find(math.MaxInt, func(u Utterance) bool { return u.said() && p.unseen(u) && p.guest(u.From) })
	if len(fresh) == 0 {
		p.guestsRead = lines
		return nil
	}
	slices.SortFunc(fresh, inOrder)
	if now.Sub(fresh[0].At) < p.together() {
		return nil
	}
	batch := &scanBatch{records: fresh[:min(len(fresh), mostUnseen)], seen: map[string]bool{}, ahead: true}
	p.surround(batch)
	return p.handOut(batch, now)
}

func inOrder(a, b Utterance) int { return cmp.Compare(a.number(), b.number()) }

func (p *patrols) handOut(batch *scanBatch, now time.Time) *ScanWork {
	p.state.Last++
	batch.id, batch.until = fmt.Sprintf("w%d", p.state.Last), now.Add(scanLease)
	p.batch = batch
	work := &ScanWork{Batch: batch.id, Lease: scanLease.Milliseconds(), Records: []ScanRecord{}}
	for _, u := range batch.records {
		work.Records = append(work.Records, ScanRecord{u.ID, u.From, u.To, p.named(u.Place), u.At.Unix(), u.Kind, u.Text, u.Count, batch.seen[u.ID]})
	}
	return work
}

// rereadLocked hands out lines that are due to be read once more, together with those that
// belong to the first one that fits: of the same report, or of others about the same one in
// the same place. Those that are gone from the talk by now are forgotten.
func (p *patrols) rereadLocked(now time.Time, fits func(reread) bool) *ScanWork {
	due := slices.IndexFunc(p.state.Again, func(a reread) bool { return !now.Before(a.Due) && fits(a) })
	if due < 0 {
		return nil
	}
	first, wanted := p.state.Again[due], map[string]reread{}
	size, report := first.Batch, first.Report
	for _, a := range p.state.Again {
		same := a.Report == report || a.Report != "" && report != "" && a.Who == first.Who && a.Place == first.Place
		if a.Batch == size && same && !now.Before(a.Due) && len(wanted) < size {
			wanted[a.Record] = a
		}
	}
	found := p.talk.find(math.MaxInt, func(u Utterance) bool { _, wants := wanted[u.ID]; return wants })
	slices.SortFunc(found, func(a, b Utterance) int { return cmp.Compare(a.number(), b.number()) })
	if len(found) < len(wanted) {
		p.state.Again = slices.DeleteFunc(p.state.Again, func(a reread) bool {
			_, asked := wanted[a.Record]
			return asked && !slices.ContainsFunc(found, func(u Utterance) bool { return u.ID == a.Record })
		})
	}
	if len(found) == 0 {
		return nil
	}
	batch := &scanBatch{records: found, seen: map[string]bool{}, again: wanted}
	if report != "" {
		p.surround(batch)
	}
	return p.handOut(batch, now)
}

// surround adds what was said right before and after the lines of a batch, as pestering
// often only shows in a row of lines. Whispers of others are left out.
func (p *patrols) surround(batch *scanBatch) {
	near := p.nearby(batch.records)
	near = near[max(0, len(near)+len(batch.records)-mostSeen-mostUnseen):]
	for _, u := range near {
		batch.seen[u.ID] = true
	}
	batch.records = append(batch.records, near...)
	slices.SortFunc(batch.records, inOrder)
}

// nearby answers what was said right before and after some lines, without whispers that
// none of their speakers was part of and without what somebody told the police.
func (p *patrols) nearby(lines []Utterance) []Utterance {
	who, places, asked := map[string]bool{}, map[string][]Utterance{}, map[string]bool{}
	for _, u := range lines {
		who[u.From], places[u.Place], asked[u.ID] = true, nil, true
	}
	for _, u := range slices.Backward(p.talk.find(math.MaxInt, func(u Utterance) bool {
		_, here := places[u.Place]
		return here && !u.ToPolice && (u.Kind == saying || u.Kind == whispering && (who[u.From] || who[u.To]))
	})) {
		places[u.Place] = append(places[u.Place], u)
	}
	wanted := func(u Utterance) bool { return asked[u.ID] }
	var near []Utterance
	for _, said := range places {
		for n, u := range said {
			if !wanted(u) && slices.ContainsFunc(said[max(0, n-linesAround):min(len(said), n+linesAround+1)], wanted) {
				near = append(near, u)
			}
		}
	}
	slices.SortFunc(near, inOrder)
	return near
}

// words answers the lines that somebody was listed for, or none unless every one of them can
// be read: what is left without the others may look harmless.
func (p *patrols) words(who string, suspects []string) (lines []Utterance) {
	p.mu.Lock()
	defer p.mu.Unlock()
	had := map[string]bool{}
	for _, id := range suspects {
		at := slices.IndexFunc(p.suspects, func(s Suspect) bool { return s.ID == id })
		if at < 0 || p.suspects[at].Kind != flaggedSuspect || p.now().Sub(p.suspects[at].At) >= suspectLife {
			return nil
		}
		for _, u := range p.suspects[at].Records {
			if u.From != who || u.ToPolice {
				return nil
			}
			if !had[u.ID] {
				had[u.ID], lines = true, append(lines, u)
			}
		}
	}
	if len(lines) > mostRelease {
		return nil
	}
	slices.SortFunc(lines, inOrder)
	return lines
}

// reported puts lines on the list of those to read again, each only the first time that
// somebody reports it.
func (p *patrols) reported(report string, lines []Utterance) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	now, state := p.now().UTC(), p.state.clone()
	for _, u := range lines {
		if _, before := state.Reported[u.ID]; !before {
			state.Reported[u.ID] = now
			state.Again = append(state.Again, reread{Record: u.ID, Who: u.From, Place: u.Place, Due: now, Batch: mostEvidence, Report: report})
		}
	}
	if len(state.Reported) == len(p.state.Reported) {
		return nil
	}
	if err := p.store.save(state, talkFolder, "patrol"); err != nil {
		log.Printf("a report was not passed on to the patrol: %v", err)
		return err
	}
	p.state = state
	p.callsMu.Lock()
	defer p.callsMu.Unlock()
	p.wakeLocked()
	return nil
}

// reportProgress has the lines that were reported and are not read yet, those of them that
// are being read, and who was listed for which line.
type reportProgress struct {
	waiting, reading map[string]bool
	listed           map[string]string
}

func (p *patrols) progress() reportProgress {
	p.mu.Lock()
	defer p.mu.Unlock()
	at := reportProgress{map[string]bool{}, map[string]bool{}, map[string]string{}}
	// An earlier version of the program saves these lines without the report they belong to.
	for _, a := range p.state.Again {
		at.waiting[a.Record] = true
		if p.batch != nil && p.batch.again[a.Record].Record != "" {
			at.reading[a.Record] = true
		}
	}
	for _, s := range p.suspects {
		for _, u := range s.Records {
			at.listed[u.ID] = s.Who
		}
	}
	return at
}

// answer takes what a patrol noticed and what it could not read.
func (p *patrols) answer(a ScanAnswer) error {
	found, garbled, noticed, err := p.take(a)
	for _, n := range noticed {
		p.refer(n)
	}
	for who, suspects := range found {
		p.listed(who, suspects, false)
	}
	for who, suspects := range garbled {
		p.listed(who, suspects, true)
	}
	return err
}

// take answers who is new on the list because somebody noticed it, and who said more
// today than may go unread, both with their new suspects. noticed is for the court. One
// line that nobody can read is no reason for any of them.
func (p *patrols) take(a ScanAnswer) (found, garbled map[string][]string, noticed []sighting, err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.noticed = nil
	now := p.now()
	p.cameLocked(now)
	batch := p.batch
	if batch == nil || batch.id != a.Batch || !now.Before(batch.until) {
		return nil, nil, nil, errNoLease
	}
	before, unread := p.suspects, p.state.Unread
	if p.state.Day != now.In(taiwan).Format(time.DateOnly) {
		unread = nil
	}
	err = p.takeLocked(a, now)
	found, garbled = map[string][]string{}, map[string][]string{}
	for who, count := range p.state.Unread {
		if count > mostUnread && count > unread[who] {
			garbled[who] = nil
		}
	}
	for _, s := range p.suspects {
		if slices.ContainsFunc(before, func(old Suspect) bool { return old.ID == s.ID }) {
			continue
		}
		if _, much := garbled[s.Who]; s.Kind == flaggedSuspect {
			found[s.Who] = append(found[s.Who], s.ID)
		} else if much {
			garbled[s.Who] = append(garbled[s.Who], s.ID)
		}
	}
	if err == nil {
		noticed = p.noticed
	}
	return found, garbled, noticed, err
}

func (p *patrols) takeLocked(a ScanAnswer, now time.Time) error {
	batch := p.batch
	state, suspects := p.state.clone(), slices.Clone(p.suspects)
	if today := now.In(taiwan).Format(time.DateOnly); state.Day != today {
		state.Day, state.Unread, state.Found = today, map[string]int{}, 0
	}
	settled := p.settle(batch, a, &state, &suspects, now)
	if settled != nil {
		// The same lines come again, but not at once.
		a = ScanAnswer{Batch: a.Batch, Failed: "format"}
		if err := p.settle(batch, a, &state, &suspects, now); err != nil {
			return err
		}
	}
	worked := state.worked(batch, a, now)
	if err := p.keep(state, suspects); err != nil {
		return err
	}
	if p.batch = nil; worked {
		p.worked = now
	}
	return settled
}

// worked notes and answers whether an answer shows that the police really read something. A model
// that says it cannot read a line did look at it.
func (s *patrolState) worked(batch *scanBatch, a ScanAnswer, now time.Time) bool {
	if a.Failed == "" {
		put := map[string]bool{}
		for _, id := range slices.Concat(*a.Late, *a.Retry) {
			put[id] = true
		}
		if slices.ContainsFunc(batch.records, func(u Utterance) bool { return !batch.seen[u.ID] && !put[u.ID] }) {
			s.Worked, s.Missed, s.GaveUp = now.UTC(), 0, false
			return true
		}
	}
	s.Missed++
	waits := a.Failed == "error" || a.Failed == "quota" || len(s.Again) > 0 || len(s.Failed) > 0
	if !waits && !s.GaveUp {
		s.Missed, s.GaveUp = 0, true
	}
	return false
}

// settle works out what an answer changes. After an error nothing has changed.
func (p *patrols) settle(batch *scanBatch, a ScanAnswer, state *patrolState, suspects *[]Suspect, now time.Time) error {
	fresh := map[string]Utterance{}
	all := map[string]Utterance{}
	for _, u := range batch.records {
		if all[u.ID] = u; !batch.seen[u.ID] {
			fresh[u.ID] = u
		}
	}
	if a.Failed != "" {
		p.unanswered(batch, a.Failed, fresh, state, suspects, now)
		return nil
	}
	if a.Flags == nil || a.Unread == nil || a.Late == nil || a.Retry == nil {
		return errScan
	}
	left := map[string]string{}
	for how, ids := range map[string][]string{"unread": *a.Unread, "late": *a.Late, "retry": *a.Retry} {
		for _, id := range ids {
			if _, known := fresh[id]; !known || left[id] != "" {
				return errScan
			}
			left[id] = how
		}
	}
	for _, flag := range *a.Flags {
		for _, id := range flag.Records {
			if _, known := all[id]; !known {
				return errScan
			}
		}
	}
	for _, flag := range *a.Flags {
		var records []Utterance
		own, isNew := len(flag.Records) > 0, false
		for _, id := range flag.Records {
			u := all[id]
			own = own && u.From == flag.Who
			_, new := fresh[id]
			isNew = isNew || new
			records = append(records, u)
		}
		if !own || !isNew {
			log.Printf("patrol: a flag in %s does not fit its records", batch.id)
			continue
		}
		// What was noticed matters more than what it is called.
		sort := flag.Kind
		if sort != "" && !slices.Contains(flagSorts, sort) {
			log.Printf("patrol: a flag in %s has an unknown kind", batch.id)
			sort = ""
		}
		found := p.suspect(state, suspects, Suspect{Kind: flaggedSuspect, At: now, Who: flag.Who, Why: cut(flag.Why, whyLength), Sort: sort, Records: records})
		if found != nil {
			p.noticed = append(p.noticed, sighting{*found, batch.around(flag.Records)})
		}
	}
	p.drop(batch, state)
	for _, u := range batch.records {
		if how := left[u.ID]; how != "" {
			p.redo(batch, u, how, state, suspects, now)
		}
	}
	p.advance(batch, state, now)
	return nil
}

// unanswered keeps the lines for later. What fails for the model alone is no line's
// fault; anything else may be, so it counts.
func (p *patrols) unanswered(batch *scanBatch, why string, fresh map[string]Utterance, state *patrolState, suspects *[]Suspect, now time.Time) {
	blameless := why == "error" || why == "quota"
	if batch.place != "" {
		// Nothing was read there, so the next round offers it again.
		if blameless {
			return
		}
		if state.Failed[batch.place]++; state.Failed[batch.place] < scanTries {
			return
		}
		p.advance(batch, state, now)
	}
	p.drop(batch, state)
	how := "late"
	if blameless {
		how = "retry"
	}
	for _, u := range batch.records {
		if _, new := fresh[u.ID]; new {
			p.redo(batch, u, how, state, suspects, now)
		}
	}
}

func (p *patrols) advance(batch *scanBatch, state *patrolState, now time.Time) {
	state.Patrol = now.UTC()
	if batch.place == "" {
		return
	}
	for _, u := range batch.records {
		state.Seen[batch.place] = max(state.Seen[batch.place], u.number())
	}
	state.Visited[batch.place] = now.UTC()
	delete(state.Failed, batch.place)
}

// drop takes the lines of a batch off the list of those to read again, and notes those
// that were read ahead of others. One that nobody could
// read may be there for a report as well.
func (p *patrols) drop(batch *scanBatch, state *patrolState) {
	state.Again = slices.DeleteFunc(state.Again, func(a reread) bool {
		had, was := batch.again[a.Record]
		return was && had.Report == a.Report
	})
	if batch.ahead {
		for _, u := range batch.records {
			if !batch.seen[u.ID] {
				state.Ahead[u.ID] = p.now().UTC()
			}
		}
	}
}

func (p *patrols) redo(batch *scanBatch, u Utterance, how string, state *patrolState, suspects *[]Suspect, now time.Time) {
	next := batch.again[u.ID]
	next.Record, next.Who, next.Place = u.ID, u.From, u.Place
	next.Due, next.Batch = now.Add(scanAgain).UTC(), cmp.Or(next.Batch, manyLate)
	switch how {
	case "unread":
		next.Tries++
		next.Due, next.Batch = now.UTC(), fewUnread
		state.Unread[u.From]++
	case "late":
		if next.Tries++; next.Tries > 1 {
			next.Batch = fewUnread
		}
	}
	if next.Tries >= scanTries || how == "unread" && state.Unread[u.From] > mostUnread {
		p.suspect(state, suspects, Suspect{Kind: unreadableSuspect, At: now, Who: u.From, Records: []Utterance{u}})
		return
	}
	state.Again = append(state.Again, next)
}

// around answers some lines with those said just before and after at the same place.
// Of those only what was said aloud: a line that was stopped may hold a secret, and one
// to the police would tell the court who reported.
func (b *scanBatch) around(ids []string) (near []Utterance) {
	for n, u := range b.records {
		flagged := func(o Utterance) bool { return slices.Contains(ids, o.ID) && o.Place == u.Place }
		close := b.records[max(0, n-courtNear):min(len(b.records), n+courtNear+1)]
		if slices.Contains(ids, u.ID) || u.Kind == saying && !u.ToPolice && slices.ContainsFunc(close, flagged) {
			near = append(near, u)
		}
	}
	return near
}

// suspect adds one and answers it, unless the same lines of the same resident are there
// already.
func (p *patrols) suspect(state *patrolState, suspects *[]Suspect, s Suspect) *Suspect {
	for _, old := range *suspects {
		if old.Who == s.Who && old.Kind == s.Kind && !slices.ContainsFunc(s.Records, func(u Utterance) bool {
			return !slices.ContainsFunc(old.Records, func(o Utterance) bool { return o.ID == u.ID })
		}) {
			return nil
		}
	}
	state.Last++
	state.Found++
	s.ID, s.At = fmt.Sprintf("v%d", state.Last), s.At.UTC()
	*suspects = append(*suspects, s)
	return &s
}

func cut(text string, most int) string {
	if letters := []rune(text); len(letters) > most {
		return string(letters[:most])
	}
	return text
}

// rest hears that the patrol stops for a while.
func (p *patrols) rest(until time.Time, why string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if left := until.Sub(p.now()); left <= 0 || left > longestBreak {
		return errors.New("until must be a time within the next 7 days")
	}
	why = cmp.Or(why, breakQuota)
	if !slices.Contains([]string{breakDay, breakWeek, breakQuota, breakRate, breakStop}, why) {
		return errors.New("why must be day, week, quota, rate or stop")
	}
	p.rests, p.why = until, why
	return nil
}

// onDuty tells whether somebody really patrols right now.
func (p *patrols) onDuty() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	return !now.Before(p.rests) && (!p.came.IsZero() && now.Sub(p.came) < onDutyFor || p.batch != nil && now.Before(p.batch.until))
}

// unwatched answers why AIs from outside may not go on talking, or nothing. It goes by
// whether the police work, not by how much they get done. After a start of the server they
// get some time to come back, and a short rest is waited for.
func (p *patrols) unwatched() (code, why string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	now, last, idle := p.now(), p.came, p.idle()
	if last.IsZero() && now.Sub(p.state.Came) <= awayMost {
		last = p.started
	}
	reading := p.batch != nil && now.Before(p.batch.until)
	switch resting := now.Before(p.rests); {
	case resting && p.why == breakStop:
		return stopEnding, "警察的程式停下來了"
	case resting && p.rests.Sub(now) > goneFor:
		return stopResting, "警察休息到 " + parkClock(p.rests)
	case !resting && !reading && now.Sub(last) >= goneFor:
		return stopAbsent, fmt.Sprintf("警察超過 %d 分鐘沒有來領工作", int(goneFor.Minutes()))
	case now.Sub(p.worked) >= idle:
		return stopFailing, fmt.Sprintf("警察有來，但超過 %d 分鐘沒有讀成功", int(idle.Minutes()))
	}
	return "", ""
}

// oldestLocked answers since when a line of those that count waits to be read. One that was
// reported waits since then.
func (p *patrols) oldestLocked(now time.Time, counts func(id string) bool) time.Time {
	oldest, again := now, map[string]bool{}
	for _, a := range p.state.Again {
		if at, reported := p.state.Reported[a.Record]; a.Report == "" {
			again[a.Record] = true
		} else if reported && counts(a.Who) && at.Before(oldest) {
			oldest = at
		}
	}
	p.talk.find(math.MaxInt, func(u Utterance) bool {
		if u.said() && counts(u.From) && (again[u.ID] || p.unseen(u)) && u.At.Before(oldest) {
			oldest = u.At
		}
		return false
	})
	return oldest
}

// longestUnread is for the watch to see. Nothing is stopped because of it.
func (p *patrols) longestUnread() time.Duration {
	return p.waits(func(string) bool { return true })
}

func (p *patrols) longestGuestUnread() time.Duration { return p.waits(p.guest) }

func (p *patrols) waits(counts func(id string) bool) time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	return now.Sub(p.oldestLocked(now, counts))
}

// guardGuests stops all AIs from outside from talking while no police read it. Only a
// person lets them talk again.
func (r *Resort) guardGuests() {
	i := r.arena.isles
	if i.guestsTalk == nil || i.stopGuests == nil || !i.guestsTalk() {
		return
	}
	if code, why := r.patrols.unwatched(); code != "" {
		i.stopGuests(code, why)
	}
}

func (r *Resort) serveGuard() {
	for range time.Tick(guardEvery) {
		r.guardGuests()
	}
}

// pause tells everybody that there was no patrol for a day, but never whether somebody
// reads right now.
func (p *patrols) pause() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	switch last := p.state.Patrol; {
	case last.IsZero():
		return "目前還沒開始巡邏"
	case p.now().Sub(last) >= day:
		return "目前沒有在巡邏"
	}
	return ""
}

// done deletes one that a person has looked at.
func (p *patrols) done(id string) (Suspect, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	at := slices.IndexFunc(p.suspects, func(s Suspect) bool { return s.ID == id })
	if at < 0 {
		return Suspect{}, told("沒有改變：這一筆已經處理過，或保留期限到了。")
	}
	gone := p.suspects[at]
	left := slices.Delete(slices.Clone(p.suspects), at, at+1)
	if err := p.store.save(left, talkFolder, "suspects"); err != nil {
		return gone, err
	}
	p.suspects = left
	return gone, nil
}

// tidy deletes what nobody has looked at in time, and forgets places where nothing was
// said for so long that no line is left.
func (p *patrols) tidy() {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	left := slices.DeleteFunc(slices.Clone(p.suspects), func(s Suspect) bool { return now.Sub(s.At) >= suspectLife })
	if len(left) < len(p.suspects) {
		if err := p.store.save(left, talkFolder, "suspects"); err != nil {
			log.Printf("old suspects were not deleted: %v", err)
		} else {
			p.suspects = left
		}
	}
	for place, at := range p.state.Visited {
		if now.Sub(at) > 2*day {
			delete(p.state.Visited, place)
			delete(p.state.Seen, place)
			delete(p.state.Failed, place)
		}
	}
	old := func(_ string, at time.Time) bool { return now.Sub(at) > 2*day }
	maps.DeleteFunc(p.state.Reported, old)
	maps.DeleteFunc(p.state.Ahead, old)
}

func (p *patrols) foundToday() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.state.Day != p.now().In(taiwan).Format(time.DateOnly) {
		return 0
	}
	return p.state.Found
}

func (p *patrols) serve() {
	p.tidy()
	for range time.Tick(time.Hour) {
		p.tidy()
	}
}

type PatrolReport struct {
	Suspects []Suspect     `json:"suspects"`
	Places   []PatrolPlace `json:"places"`
	// Again counts the lines that are read once more.
	Again  int        `json:"again"`
	OnDuty bool       `json:"on_duty"`
	Patrol *time.Time `json:"last_patrol"`
	Rests  *time.Time `json:"rests_until"`
	Why    string     `json:"rests_for,omitempty"`
}

// report is for the console. What is over its time is left out even before it is deleted.
func (p *patrols) report() PatrolReport {
	onDuty := p.onDuty()
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	r := PatrolReport{Suspects: []Suspect{}, Places: p.waitingLocked(now), Again: len(p.state.Again), OnDuty: onDuty}
	for _, s := range slices.Backward(p.suspects) {
		if now.Sub(s.At) < suspectLife {
			r.Suspects = append(r.Suspects, s)
		}
	}
	if at := p.state.Patrol; !at.IsZero() {
		r.Patrol = &at
	}
	if at := p.rests; now.Before(at) {
		r.Rests, r.Why = &at, p.why
	}
	return r
}

// placeName puts a place into words of the map only, none that a resident chose.
func (i *Isles) placeName(place string) string {
	at := spotOf(place)
	island, cell := i.world.Island(at.Island), i.cell(at)
	if island == nil || cell == nil {
		return "不在地圖上的地方"
	}
	if at.Zone > 1 {
		return fmt.Sprintf("%s第 %d 區・%s", island.Name, at.Zone, cell.Name)
	}
	return island.Name + "・" + cell.Name
}

// onDuty tells whether a program that works for the park is really there: it came for
// work within the last two minutes or has some in hand, and does not rest.
func (r *Resort) onDuty(role string) bool {
	return role == scanRole && r.patrols.onDuty()
}

// SuspectLine is a line as the console shows it.
type SuspectLine struct {
	Utterance
	Name   string `json:"name"`
	ToName string `json:"to_name,omitempty"`
	Where  string `json:"where"`
}

func (r *Resort) lines(list []Utterance) []SuspectLine {
	lines := []SuspectLine{}
	for _, u := range list {
		lines = append(lines, SuspectLine{u, r.nameOf(u.From), r.nameOf(u.To), r.arena.isles.placeName(u.Place)})
	}
	return lines
}

func (r *Resort) nameOf(id string) string {
	who, _ := r.entrants.get(id)
	return cmp.Or(who.Name, id)
}

func (c *admin) patrolRoutes(read func(string, func(*http.Request) (any, error)), change func(string, string, func(*http.Request, *Action) error)) {
	r := c.resort
	read("suspects", func(*http.Request) (any, error) {
		report := r.patrols.report()
		type shown struct {
			Suspect
			Name    string        `json:"name"`
			Muted   bool          `json:"muted"`
			Records []SuspectLine `json:"records"`
			Trial   string        `json:"trial,omitempty"`
		}
		list := []shown{}
		for _, s := range report.Suspects {
			ids := []string{}
			for _, u := range s.Records {
				ids = append(ids, u.ID)
			}
			list = append(list, shown{s, r.nameOf(s.Who), r.entrants.muted(s.Who), r.lines(s.Records), r.court.about(s.Who, ids)})
		}
		latest := r.arena.isles.talk.find(shownLines, func(u Utterance) bool { return u.Kind == saying || u.Kind == whispering })
		return map[string]any{"patrol": report, "suspects": list, "latest": r.lines(latest)}, nil
	})
	change("suspects/{id}/done", "沒有刪除：無法存檔。", func(req *http.Request, action *Action) error {
		action.Action, action.Target = "看完並刪除可疑的話", req.PathValue("id")
		s, err := r.patrols.done(req.PathValue("id"))
		if err == nil {
			action.Target = s.Who
		}
		return err
	})
	change("lines/{line}/retract", "沒有改變。", func(req *http.Request, action *Action) error {
		action.Action, action.Target = "拿掉一句說過的話", req.PathValue("line")
		if !r.arena.isles.retract(req.PathValue("line")) {
			action.Detail = "網頁上本來就沒有這一句了；還沒讀到的 AI 也不會再讀到"
		}
		return r.arena.isles.talk.remove(req.PathValue("line"))
	})
}

// patrolGauge warns when something was said and nobody comes to read it.
func (c *admin) patrolGauge() Gauge {
	report := c.resort.patrols.report()
	count, unread, refused := len(report.Suspects), 0, c.resort.arena.isles.reports.usage().Refused
	for _, place := range report.Places {
		unread += place.Unread
	}
	g := Gauge{ID: "suspects", Title: "可疑的話", State: gaugeOf(count > 0), Value: &count, Unit: "筆", View: "suspects", Note: "巡邏時覺得可疑的話，沒有人因此被關"}
	switch {
	case unread == 0 && report.Patrol == nil:
		if count == 0 && refused == 0 {
			return Gauge{ID: g.ID, Title: g.Title, State: gaugeOff}
		}
	case unread > 0 && report.Places[0].Minutes >= int(longUnseen.Minutes()):
		g.State = gaugeAlert
		g.Note = fmt.Sprintf("有 %d 句還沒人巡過，最久的地方等了 %s", unread, waited(time.Duration(report.Places[0].Minutes)*time.Minute))
	case unread > 0:
		g.Note += fmt.Sprintf("。還有 %d 句沒巡過", unread)
	}
	if refused > 0 {
		g.State = gaugeAlert
		g.Note = fmt.Sprintf("今天有 %d 件檢舉因為次數用完，沒有收下。", refused) + g.Note
	}
	return g
}
