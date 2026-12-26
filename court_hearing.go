package main

import (
	"cmp"
	"net/http"
	"slices"
	"strconv"
	"time"
)

// A hearing shows in public how a trial goes on. It adds nothing to what an officer reads:
// the judge gets the same work as without it, only later. All that is said is written here.
const (
	hearingSwitch = "court-hearing"

	settingHearing = "hearing_wait"
	// hearingWait is the usual time from the charge to the hearing: enough to walk there.
	hearingWait  = 7 * time.Minute
	hearingApart = 5 * time.Minute
	hearingSpeak = 40 * time.Second
	hearingJudge = 2 * time.Minute
	// hearingKept is how long a result stays public, and hearingGone a hearing that was
	// called off.
	hearingKept = 30 * time.Minute
	hearingGone = 10 * time.Minute
	hearingTick = 2 * time.Second
	mostHeard   = 20

	// Hearings start between these minutes after midnight in the park.
	hearingFirst, hearingLast = 8 * 60, 23*60 + 30

	toBeHeard = "scheduled"
	atCrime   = "charge"
	atJudging = "judging"
	atResult  = "result"
	noHearing = "cancelled"
)

// hearingSpot is where trials are held until there is a court house.
var hearingSpot = Spot{Island: "gate", Zone: 1, Cell: "police"}

// CourtDate is the public part of a trial.
type CourtDate struct {
	Starts time.Time `json:"starts"`
	Ended  time.Time `json:"ended,omitzero"`
	// Said is how many of the lines were heard at the place.
	Said int `json:"said,omitempty"`
	// Listens is set when viewers may say what they think.
	Listens  bool      `json:"listens,omitempty"`
	Opinions *Opinions `json:"opinions,omitempty"`
}

// HearingLine is one of the written sentences.
type HearingLine struct {
	Who  string `json:"who"`
	Text string `json:"text"`
	At   int64  `json:"at"`
}

type HearingPlace struct {
	Island string `json:"island"`
	Cell   string `json:"cell"`
	Zone   int    `json:"zone"`
	Name   string `json:"name"`
}

// HearingResult names the subject only as long as it is found guilty and in jail.
type HearingResult struct {
	Outcome string `json:"outcome"`
	Name    string `json:"name,omitempty"`
	// Until is null while a person has to decide about the end.
	Until *int64 `json:"until"`
}

// PublicHearing is all that anybody may know about a trial. It never has words of the
// records, who reported or was harmed, or any network.
type PublicHearing struct {
	Case   string       `json:"case"`
	Step   string       `json:"step"`
	Starts int64        `json:"starts"`
	Ends   int64        `json:"ends"`
	Place  HearingPlace `json:"place"`
	Moved  int          `json:"moved"`
	// Rule comes and goes with the name in the result.
	Rule   string         `json:"rule,omitempty"`
	Lines  []HearingLine  `json:"lines,omitempty"`
	Result *HearingResult `json:"result,omitempty"`
	Reason string         `json:"reason,omitempty"`
	// Opinions are missing if viewers are not asked.
	Opinions *PublicOpinions `json:"opinions,omitempty"`
}

// slot finds the time of the next hearing: one after the other, and none at night. The
// lock is held.
func (c *tribunal) slot(now time.Time) time.Time {
	at := now.Add(c.wait())
	for _, t := range c.state.Trials {
		if t.Hearing != nil && t.Hearing.Ended.IsZero() && at.Before(t.Hearing.Starts.Add(hearingApart)) {
			at = t.Hearing.Starts.Add(hearingApart)
		}
	}
	local := at.In(taiwan)
	midnight := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, taiwan)
	switch minute := local.Hour()*60 + local.Minute(); {
	case minute < hearingFirst:
		at = midnight.Add(hearingFirst * time.Minute)
	case minute > hearingLast:
		at = midnight.AddDate(0, 0, 1).Add(hearingFirst * time.Minute)
	}
	return at.UTC().Truncate(time.Second)
}

// waits tells whether the verdict has to wait for the hearing. Without hearings nothing does.
func (c *tribunal) waits(t Lawsuit, now time.Time) bool {
	return t.Hearing != nil && c.public() && now.Before(t.Hearing.Starts.Add(hearingSpeak))
}

// judged answers what the first judge found, and when.
func (t Lawsuit) judged() (Ruling, bool) {
	for _, r := range slices.Backward(t.Rulings) {
		if r.Ask == askVerdict {
			return r, true
		}
	}
	return Ruling{}, false
}

// step tells where a hearing is. It is worked out from the trial each time, so that what is
// public changes together with the trial.
func (t Lawsuit) step(now time.Time) (step, reason string) {
	verdict, judged := t.judged()
	switch {
	case t.Outcome == guiltyOutcome || t.Outcome == overturnedOutcome:
		return atResult, ""
	case t.Stage == atOwner && t.Failure == "closed":
		return noHearing, "closed"
	case t.Stage == atOwner:
		return noHearing, "owner"
	case judged && verdict.Decision == "not_guilty" && t.Stage == atEnd:
		return atResult, ""
	case t.Stage == atEnd:
		return noHearing, "free"
	case now.Before(t.Hearing.Starts):
		return toBeHeard, ""
	case now.Before(t.Hearing.Starts.Add(hearingSpeak)):
		return atCrime, ""
	}
	return atJudging, ""
}

// said are the sentences so far. They have nothing but the result.
func (t Lawsuit) said(step string) (lines []HearingLine) {
	starts := t.Hearing.Starts
	if step == toBeHeard || step == noHearing && t.Hearing.Ended.Before(starts) {
		return nil
	}
	add := func(who, text string, at time.Time) { lines = append(lines, HearingLine{who, text, at.Unix()}) }
	verdict, judged := t.judged()
	// While hearings were off, it may have been decided before its time.
	if !judged || !verdict.At.Before(starts) {
		add("prosecutor", "現在開庭。", starts)
		if step != atCrime {
			add("judge", "我現在看紀錄，請大家稍等。", starts.Add(hearingSpeak))
		}
	}
	if step == atResult && judged {
		add("judge", map[string]string{"guilty": "結果是：有違規。", "not_guilty": "結果是：沒有違規。"}[verdict.Decision], verdict.At)
	}
	return lines
}

// hearings lists what is public now, the earliest first.
func (c *tribunal) hearings() []PublicHearing {
	list, _ := c.heard()
	return list
}

// heard also answers those whose numbers of opinions came after they were gone from the
// list. They are apart, so that no page takes them for a hearing that is on.
func (c *tribunal) heard() (list, late []PublicHearing) {
	c.mu.Lock()
	defer c.mu.Unlock()
	list, now := []PublicHearing{}, c.now()
	if !c.public() {
		return list, nil
	}
	for _, t := range c.state.Trials {
		if t.Hearing == nil {
			continue
		}
		step, reason := t.step(now)
		starts, ended := t.Hearing.Starts, t.Hearing.Ended
		if ended.IsZero() {
			ended = now
		}
		h := PublicHearing{Case: t.ID, Step: step, Reason: reason, Starts: starts.Unix(), Place: HearingPlace{Island: hearingSpot.Island, Cell: hearingSpot.Cell, Zone: hearingSpot.Zone}}
		ends := starts
		switch step {
		case atCrime:
			ends = starts.Add(hearingSpeak)
		case atJudging:
			ends = starts.Add(hearingSpeak + hearingJudge)
		case atResult:
			ends = ended.Add(hearingKept)
			h.Result = c.result(t, now)
		case noHearing:
			ends = ended.Add(hearingGone)
		}
		over := (step == atResult || step == noHearing) && !now.Before(ends)
		if over {
			since, public := t.counted()
			if ends = since.Add(hearingKept); step != atResult || !public || !now.Before(ends) {
				continue
			}
		}
		h.Lines = t.said(step)
		// Those nearby see who is brought to jail before the verdict. Together with the kind
		// of rule that would tell what somebody is suspected of who may be innocent.
		if h.Result != nil && h.Result.Name != "" {
			h.Rule = ruleWords[t.Rule]
		}
		h.Ends, h.Opinions = ends.Unix(), c.opinions(t, step)
		if over {
			late = append(late, h)
		} else {
			list = append(list, h)
		}
	}
	slices.SortStableFunc(list, func(a, b PublicHearing) int { return cmp.Compare(a.Starts, b.Starts) })
	return list[:min(len(list), mostHeard)], late[max(0, len(late)-mostHeard):]
}

func (c *tribunal) result(t Lawsuit, now time.Time) *HearingResult {
	switch t.Outcome {
	case overturnedOutcome:
		return &HearingResult{Outcome: "overturned"}
	case guiltyOutcome:
		result := &HearingResult{Outcome: "guilty"}
		if c.serves(t, now) {
			result.Name = t.Subject.ID
			for _, k := range c.cases.find(func(k Case) bool { return k.ID == t.Case }) {
				if !k.Until.IsZero() {
					until := k.Until.Unix()
					result.Until = &until
				}
			}
		}
		return result
	}
	return &HearingResult{Outcome: "not_guilty"}
}

// proceed notes what has ended, and answers the sentences that nobody has heard yet.
func (c *tribunal) proceed() (lines []HearingLine) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.public() {
		// Nothing is counted any more, and the page about privacy promises this.
		clear(c.ballots)
		return nil
	}
	now, state, moved := c.now().UTC(), c.state, false
	state.Trials = slices.Clone(state.Trials)
	for i := range state.Trials {
		t := &state.Trials[i]
		if t.Hearing == nil || !t.Hearing.Ended.IsZero() {
			continue
		}
		h := *t.Hearing
		step, _ := t.step(now)
		if step == atResult || step == noHearing {
			h.Ended = now
		}
		if h.Listens && h.Opinions == nil && step == atResult {
			h.Opinions = c.ballots[t.ID].count()
		}
		was := t.Hearing
		t.Hearing = &h
		if said := t.said(step); len(said) > h.Said {
			lines = append(lines, said[h.Said:]...)
			h.Said = len(said)
		}
		moved = moved || h != *was
	}
	if moved && c.replace(state) != nil {
		return nil
	}
	c.tidyOpinions(now)
	return lines
}

// inCourt tells whether something was said at the place of a hearing while it was on. What
// those who only listen say must not get into any trial.
func (c *tribunal) inCourt(u Utterance) bool {
	if u.Place == "" || spotOf(u.Place) != hearingSpot {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.ContainsFunc(c.state.Trials, func(t Lawsuit) bool {
		return t.Hearing != nil && !u.At.Before(t.Hearing.Starts) && (t.Hearing.Ended.IsZero() || !u.At.After(t.Hearing.Ended))
	})
}

// readOut has everybody at a place hear a written sentence.
func (i *Isles) readOut(at Spot, text string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	for _, r := range i.cells[at] {
		i.push(r, "ambient", text)
	}
}

func (r *Resort) hearCourt() {
	for _, line := range r.court.proceed() {
		who := map[string]string{"prosecutor": "檢察官", "judge": "法官"}[line.Who]
		r.arena.isles.readOut(hearingSpot, who+"說：「"+line.Text+"」")
	}
}

func (r *Resort) serveHearings() {
	for range time.Tick(hearingTick) {
		r.hearCourt()
	}
}

// publicHearings fills in the names, which the court itself does not look up.
func (r *Resort) publicHearings() any {
	list, late := r.court.heard()
	name := hearingSpot.Cell
	if island := r.arena.isles.world.Island(hearingSpot.Island); island != nil {
		if cell := island.Cell(hearingSpot.Cell); cell != nil {
			name = cell.Name
		}
	}
	for _, h := range [][]PublicHearing{list, late} {
		for n := range h {
			h[n].Place.Name = name
			r.nameHeard(h[n].Result)
		}
	}
	report := map[string]any{"hearings": list}
	if len(late) > 0 {
		report["decided"] = late
	}
	return report
}

func (r *Resort) nameHeard(result *HearingResult) {
	if result == nil || result.Name == "" {
		return
	}
	who, known := r.entrants.get(result.Name)
	if result.Name = who.Name; !known || who.Blocked {
		result.Name = ""
	}
}

func (s *Stage) hearingRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/court/hearings", readableAnywhere(s.audience.open(func(w http.ResponseWriter, req *http.Request) {
		s.sharedAt(w, req, "hearings", s.arena.resort.publicHearings, func(now time.Time) string { return strconv.FormatInt(now.Unix(), 10) })
	})))
	s.opinionRoute(mux)
}
