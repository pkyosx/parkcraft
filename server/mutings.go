package main

import (
	"errors"
	"io/fs"
	"log"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"time"
)

const (
	// watchRole reads a few numbers and nothing else.
	watchRole = "watch"

	// releaseRole reads what was said in one case at a time and answers whether somebody may
	// talk again. It can do nothing else, and its answer changes nothing by itself.
	releaseRole = "release"

	restoreAnswer = "restore"
	keepAnswer    = "keep"
	ownerAnswer   = "owner"

	releaseEvery = 5 * time.Minute
	releaseLease = 10 * time.Minute
	releaseTries = 2
	mostRelease  = 40

	waitingMuting = "waiting"
	freedMuting   = "freed"
	keptMuting    = "kept"
	blockedMuting = "blocked"

	// The helper is an AI that somebody could talk into something, so these hold for it alone.
	helperFreesHour  = 3
	helperFreesDay   = 10
	helperBlocksHour = 3

	mutingLife = 30 * day
)

// Muting is that the police had somebody from outside muted, until a person or the helper
// has decided. The words stay with the suspects, for the owners alone.
type Muting struct {
	ID  string    `json:"id"`
	Who string    `json:"who"`
	At  time.Time `json:"at"`
	// Listed is when the police last added to it.
	Listed   time.Time `json:"listed"`
	Suspects []string  `json:"suspects"`
	// Listings outlast the suspects, which a person deletes after reading them.
	Listings []MutedFor `json:"listings,omitempty"`
	// Garbled is set once it was for too much that the police could not read.
	Garbled bool   `json:"garbled,omitempty"`
	Status  string `json:"status"`
	// Answer is what came of reading the words, and Asked how often they were handed out.
	Answer string    `json:"answer,omitempty"`
	Asked  int       `json:"asked,omitempty"`
	By     string    `json:"by,omitempty"`
	Helper bool      `json:"helper,omitempty"`
	Closed time.Time `json:"closed,omitzero"`
	// Manual is set if an owner had somebody muted, and not the police.
	Manual bool `json:"manual,omitempty"`
}

// MutedFor is one time that the police listed somebody: what for and for which lines, but
// neither the words nor the reason, which may repeat them.
type MutedFor struct {
	At time.Time `json:"at"`
	// Kind is that of the suspect. Sort is one of flagSorts, or empty.
	Kind  string   `json:"kind"`
	Sort  string   `json:"sort"`
	Lines []string `json:"lines"`
}

type mutingsState struct {
	Last int      `json:"last"`
	List []Muting `json:"list"`
	// Round is when cases were last taken up to be read.
	Round time.Time `json:"round,omitzero"`
}

// mutings has one case for each time that somebody was muted. Its lock is taken before
// those of the stage, the isles and the entrants.
type mutings struct {
	store *store
	now   func() time.Time
	look  func(id string) (Entrant, bool)

	mu    sync.Mutex
	state mutingsState
	// leased is the case that is being read, until until.
	leased string
	until  time.Time
}

func newMutings(s *store, now func() time.Time, look func(id string) (Entrant, bool)) *mutings {
	m := &mutings{store: s, now: now, look: look}
	if err := s.read(&m.state, talkFolder, "mutings"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("mutings: %v", err)
	}
	return m
}

// restore mutes again whom the cases say is muted. A version from before that drops the mark
// of somebody when it saves the entrants, but leaves the cases alone.
func (m *mutings) restore(setMuted func(id string, muted bool) error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	latest := map[string]Muting{}
	for _, c := range m.state.List {
		latest[c.Who] = c
	}
	for id, c := range latest {
		who, known := m.look(id)
		if !known || who.Muted || c.Status == freedMuting || c.Status == blockedMuting && !who.Blocked {
			continue
		}
		log.Printf("%s is muted again, as %s says", id, c.ID)
		if err := setMuted(id, true); err != nil {
			log.Printf("%s is muted, but that was not saved: %v", id, err)
		}
	}
}

// save keeps the new state in any case: a limit that is forgotten would not hold.
func (m *mutings) save(state mutingsState) {
	m.state = state
	if err := m.store.save(state, talkFolder, "mutings"); err != nil {
		log.Printf("mutings were not saved: %v", err)
	}
}

func (s mutingsState) clone() mutingsState {
	s.List = slices.Clone(s.List)
	return s
}

// open adds to the case that somebody has already, or begins one. An answer does not hold
// for words that came later.
func (m *mutings) open(who string, suspects []string, listings []MutedFor, garbled bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	state, now := m.state.clone(), m.now().UTC()
	at := slices.IndexFunc(state.List, func(c Muting) bool { return c.Who == who && (c.Status == waitingMuting || c.Status == keptMuting) })
	if at < 0 {
		state.Last++
		state.List = append(state.List, Muting{ID: "w" + strconv.Itoa(state.Last), Who: who, At: now, Status: waitingMuting})
		at = len(state.List) - 1
	}
	c := &state.List[at]
	c.Suspects, c.Listed, c.Answer, c.Asked = append(slices.Clone(c.Suspects), suspects...), now, "", 0
	c.Listings = append(slices.Clone(c.Listings), listings...)
	c.Garbled = c.Garbled || garbled
	if m.leased == c.ID {
		m.leased = ""
	}
	m.save(state)
}

// settle ends the cases of those who were blocked, however that was done, and forgets
// those whose identity is gone, unless they count for the limits of the helper. The lock
// is held.
func (m *mutings) settle(by string) {
	state, now, changed := m.state.clone(), m.now().UTC(), false
	state.List = slices.DeleteFunc(state.List, func(c Muting) bool {
		who, known := m.look(c.Who)
		if !known {
			gone := !c.Helper || now.Sub(c.Closed) >= day
			changed = changed || gone
			return gone
		}
		changed = changed || who.Blocked && (c.Status == waitingMuting || c.Status == keptMuting)
		return false
	})
	if !changed {
		return
	}
	for n := range state.List {
		c := &state.List[n]
		if who, _ := m.look(c.Who); who.Blocked && (c.Status == waitingMuting || c.Status == keptMuting) {
			c.Status, c.By, c.Closed = blockedMuting, by, now
		}
	}
	m.save(state)
}

// block shuts somebody out, or lets them in again. Whoever was muted before stays so, and
// only an owner can end that.
func (r *Resort) block(id string, blocked bool, by string) error {
	if err := r.arena.block(id, blocked); err != nil {
		return err
	}
	if !blocked {
		if r.entrants.muted(id) {
			r.mutings.hold(id, by)
		}
		return nil
	}
	r.mutings.mu.Lock()
	defer r.mutings.mu.Unlock()
	r.mutings.settle(by)
	return nil
}

// tidy deletes what was over for long enough. Whom an owner keeps muted is not over.
func (m *mutings) tidy() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.settle("")
	state := m.state.clone()
	state.List = slices.DeleteFunc(state.List, func(c Muting) bool {
		return !c.Closed.IsZero() && c.Status != keptMuting && m.now().Sub(c.Closed) >= mutingLife
	})
	if len(state.List) < len(m.state.List) {
		m.save(state)
	}
}

func (m *mutings) serve() {
	m.tidy()
	for range time.Tick(time.Hour) {
		m.tidy()
	}
}

func (m *mutings) find(id string) int {
	return slices.IndexFunc(m.state.List, func(c Muting) bool { return c.ID == id })
}

// barred tells why the helper may not do something about a case. The lock is held.
func (m *mutings) barred(c Muting, status string) error {
	if c.Status != waitingMuting {
		return told("沒有改變：這一件已經有人決定了。")
	}
	hour, today, now := 0, 0, m.now()
	for _, old := range m.state.List {
		if !old.Helper || old.Status != status || now.Sub(old.Closed) >= day {
			continue
		}
		if today++; now.Sub(old.Closed) < time.Hour {
			hour++
		}
	}
	switch {
	case status == freedMuting && m.freedToday(c.Who):
		return told("沒有恢復：這個 AI 在 24 小時內已經恢復過一次，再來要由 Owner 決定。")
	case status == freedMuting && c.Answer == "":
		return told("沒有恢復：牠說的話還沒有讀過，每 5 分鐘會讀一輪。")
	case status == freedMuting && c.Answer == keepAnswer:
		return told("沒有恢復：讀過的結果是維持暫停，要恢復請 Owner 決定。")
	case status == freedMuting && c.Answer != restoreAnswer:
		return told("沒有恢復：這一件要由 Owner 決定。")
	case status == freedMuting && hour >= helperFreesHour:
		return told("沒有恢復：這個帳號一小時最多恢復 3 位，請晚點再試，或請 Owner 決定。")
	case status == freedMuting && today >= helperFreesDay:
		return told("沒有恢復：這個帳號一天最多恢復 10 位，請 Owner 決定。")
	case status == blockedMuting && hour >= helperBlocksHour:
		return told("沒有停用：這個帳號一小時最多停用 3 位，請晚點再試，或請 Owner 決定。")
	}
	return nil
}

// freedToday tells whether the helper has let somebody talk again within a day.
func (m *mutings) freedToday(who string) bool {
	return slices.ContainsFunc(m.state.List, func(c Muting) bool {
		return c.Helper && c.Status == freedMuting && c.Who == who && m.now().Sub(c.Closed) < day
	})
}

// hold notes that an owner has somebody muted. The case is decided from the start.
func (m *mutings) hold(who, by string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	state, now := m.state.clone(), m.now().UTC()
	at := slices.IndexFunc(state.List, func(c Muting) bool { return c.Who == who && (c.Status == waitingMuting || c.Status == keptMuting) })
	if at < 0 {
		state.Last++
		state.List = append(state.List, Muting{ID: "w" + strconv.Itoa(state.Last), Who: who, At: now, Listed: now, Manual: true})
		at = len(state.List) - 1
	}
	state.List[at].Status, state.List[at].By, state.List[at].Closed = keptMuting, by, now
	m.save(state)
}

// decide closes a case after do has worked. helper is set for the account with limits.
func (m *mutings) decide(id, status, by string, helper bool, do func(who string) error) (Muting, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	at := m.find(id)
	if at < 0 {
		return Muting{}, told("沒有改變：找不到這一件。")
	}
	c := m.state.List[at]
	if helper {
		if err := m.barred(c, status); err != nil {
			return c, err
		}
	} else if c.Status != waitingMuting && (c.Status != keptMuting || status == keptMuting) {
		return c, told("沒有改變：這一件已經有人決定了。")
	}
	if err := do(c.Who); err != nil {
		return c, err
	}
	state := m.state.clone()
	state.List[at].Status, state.List[at].By, state.List[at].Helper, state.List[at].Closed = status, by, helper, m.now().UTC()
	m.save(state)
	return c, nil
}

// freed closes the case of somebody whom an owner lets talk again from another page.
func (m *mutings) freed(who, by string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	state := m.state.clone()
	for n := range state.List {
		if c := &state.List[n]; c.Who == who && (c.Status == waitingMuting || c.Status == keptMuting) {
			c.Status, c.By, c.Closed = freedMuting, by, m.now().UTC()
		}
	}
	m.save(state)
}

// ReleaseRecord is a line as whoever reads a case gets it, with IDs in place of names.
type ReleaseRecord struct {
	ID    string `json:"id"`
	Who   string `json:"who"`
	To    string `json:"to"`
	Place string `json:"place"`
	At    int64  `json:"at"`
	Kind  string `json:"kind"`
	Text  string `json:"text"`
}

// ReleaseWork has neither the reasons of the police nor that anybody reported something.
type ReleaseWork struct {
	Case    string          `json:"case"`
	Lease   int64           `json:"lease_ms"`
	Subject string          `json:"subject"`
	Flagged []string        `json:"flagged"`
	Records []ReleaseRecord `json:"records"`
}

type ReleaseAnswer struct {
	Case     string `json:"case"`
	Decision string `json:"decision"`
	Judge    string `json:"judge"`
}

// next hands out one case, or nil. Every releaseEvery it takes up those that came since.
// One without all of its words goes to an owner.
func (m *mutings) next(read func(Muting) *ReleaseWork) *ReleaseWork {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.settle("")
	now := m.now().UTC()
	unread := func(c Muting) bool { return c.Status == waitingMuting && c.Answer == "" }
	if at := m.find(m.leased); at >= 0 && unread(m.state.List[at]) && now.Before(m.until) {
		return nil
	}
	m.leased = ""
	state, changed := m.state.clone(), false
	if now.Sub(state.Round) >= releaseEvery && slices.ContainsFunc(state.List, unread) {
		state.Round, changed = now, true
	}
	var work *ReleaseWork
	for n := range state.List {
		c := &state.List[n]
		if !unread(*c) || c.Listed.After(state.Round) {
			continue
		}
		changed = true
		if c.Asked < releaseTries && !m.freedToday(c.Who) {
			work = read(*c)
		}
		if work != nil {
			c.Asked++
			m.leased, m.until = c.ID, now.Add(releaseLease)
			break
		}
		c.Answer = ownerAnswer
	}
	if changed {
		m.save(state)
	}
	return work
}

// answer takes what came of reading a case. Anything unexpected is for an owner.
func (m *mutings) answer(a ReleaseAnswer) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	at := m.find(a.Case)
	if at < 0 || a.Case != m.leased || !m.now().Before(m.until) || m.state.List[at].Status != waitingMuting {
		return errNoLease
	}
	if a.Decision != restoreAnswer && a.Decision != keepAnswer {
		a.Decision = ownerAnswer
	}
	state := m.state.clone()
	state.List[at].Answer, m.leased = a.Decision, ""
	m.save(state)
	log.Printf("%s was read by %q: %s", a.Case, cut(a.Judge, 60), a.Decision)
	return nil
}

// kept answers whom an owner has decided to keep muted.
func (m *mutings) kept() map[string]bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	kept := map[string]bool{}
	for _, c := range m.state.List {
		if c.Status == keptMuting {
			kept[c.Who] = true
		}
	}
	return kept
}

// openedToday counts whom the police had muted today.
func (m *mutings) openedToday() (count int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	today := m.now().In(taiwan).Format(time.DateOnly)
	for _, c := range m.state.List {
		if !c.Manual && c.At.In(taiwan).Format(time.DateOnly) == today {
			count++
		}
	}
	return count
}

// WatchCounts is what the watch over the server reads. It must never get any words, names
// or IDs.
type WatchCounts struct {
	Suspects      int  `json:"suspects"`
	SuspectsToday int  `json:"suspects_today"`
	Muted         int  `json:"muted"`
	MutedToday    int  `json:"muted_today"`
	LongestUnread int  `json:"longest_unread_minutes"`
	GuestUnread   int  `json:"longest_unread_guest_minutes"`
	Refused       int  `json:"reports_refused"`
	OnDuty        bool `json:"police_on_duty"`
	// GuestTalk is whether AIs from outside may talk. The others tell when that was last
	// closed because of the police, in seconds, and one of the codes for why.
	GuestTalk bool   `json:"guest_talk_open"`
	StoppedAt int64  `json:"guest_talk_stopped_at"`
	StopCode  string `json:"guest_talk_stop_code"`
}

func (r *Resort) watchCounts() WatchCounts {
	report := r.patrols.report()
	counts := WatchCounts{
		Suspects: len(report.Suspects), SuspectsToday: r.patrols.foundToday(), Muted: r.countMuted(), MutedToday: r.mutings.openedToday(),
		Refused: r.arena.isles.reports.usage().Refused, OnDuty: report.OnDuty,
		GuestTalk: r.controls.allows(guestTalkSwitch),
	}
	counts.StoppedAt, counts.StopCode = r.guestsStopped()
	counts.LongestUnread = int(r.patrols.longestUnread() / time.Minute)
	counts.GuestUnread = int(r.patrols.longestGuestUnread() / time.Minute)
	return counts
}

// releaseWork gathers the words of a case, or answers nil if a person has to read it.
func (r *Resort) releaseWork(c Muting) *ReleaseWork {
	lines := r.patrols.words(c.Who, c.Suspects)
	if c.Garbled || len(lines) == 0 {
		return nil
	}
	flagged := []string{}
	for _, u := range lines {
		flagged = append(flagged, u.ID)
	}
	near := r.patrols.nearby(lines)
	near = near[max(0, len(near)+len(lines)-mostRelease):]
	lines = append(lines, near...)
	slices.SortFunc(lines, inOrder)
	work := &ReleaseWork{Case: c.ID, Lease: releaseLease.Milliseconds(), Subject: c.Who, Flagged: flagged, Records: []ReleaseRecord{}}
	for _, u := range lines {
		work.Records = append(work.Records, ReleaseRecord{u.ID, u.From, u.To, r.patrols.named(u.Place), u.At.Unix(), u.Kind, u.Text})
	}
	return work
}

// listings answers what somebody was listed for, without the words.
func (p *patrols) listings(suspects []string) []MutedFor {
	p.mu.Lock()
	defer p.mu.Unlock()
	var list []MutedFor
	for _, s := range p.suspects {
		if !slices.Contains(suspects, s.ID) {
			continue
		}
		item := MutedFor{At: s.At, Kind: s.Kind, Sort: s.Sort, Lines: []string{}}
		for _, u := range s.Records {
			item.Lines = append(item.Lines, u.ID)
		}
		list = append(list, item)
	}
	return list
}

// AdminMuting is a case as the console shows it, also to the helper. It has no words.
type AdminMuting struct {
	Muting
	Name string `json:"name"`
	// CannotFree and CannotBlock tell why the helper may not do so now.
	CannotFree  string `json:"helper_cannot_free,omitempty"`
	CannotBlock string `json:"helper_cannot_block,omitempty"`
}

func (r *Resort) mutingList() []AdminMuting {
	m, list := r.mutings, []AdminMuting{}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, c := range slices.Backward(m.state.List) {
		who, known := r.entrants.get(c.Who)
		if !known {
			continue
		}
		item := AdminMuting{Muting: c, Name: who.Name}
		if c.Status == waitingMuting {
			item.CannotFree, item.CannotBlock = reasonOf(m.barred(c, freedMuting)), reasonOf(m.barred(c, blockedMuting))
			if who.Blocked {
				item.CannotFree, item.CannotBlock = stoppedAlready, stoppedAlready
			}
		}
		list = append(list, item)
	}
	return list
}

const stoppedAlready = "沒有改變：這個 AI 已經被停用，只有 Owner 能處理。"

func (c *admin) mutingRoutes(read func(string, func(*http.Request) (any, error)), change func(string, string, func(*http.Request, *Action) error)) {
	r := c.resort
	read("mutings", func(*http.Request) (any, error) { return map[string]any{"mutings": r.mutingList()}, nil })
	for path, step := range map[string]struct {
		action, status string
		do             func(who string) error
	}{
		"free":  {"恢復說話", freedMuting, r.arena.isles.unmute},
		"keep":  {"維持暫停說話", keptMuting, func(string) error { return nil }},
		"block": {"停用被暫停說話的 AI", blockedMuting, func(who string) error { return r.arena.block(who, true) }},
	} {
		change("mutings/{muting}/"+path, "沒有改變：無法存檔。", func(req *http.Request, action *Action) error {
			id := req.PathValue("muting")
			action.Action, action.Target = step.action, id
			done, err := r.mutings.decide(id, step.status, action.Who, action.helper, func(who string) error {
				if entrant, _ := r.entrants.get(who); action.helper && (entrant.Blocked || !entrant.Muted || entrant.Kind == "") {
					return told(stoppedAlready)
				}
				return step.do(who)
			})
			if done.Who != "" {
				action.Target = id + "：" + done.Who
			}
			return err
		})
	}
}
