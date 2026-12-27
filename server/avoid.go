package main

import (
	"errors"
	"fmt"
	"log"
	"maps"
	"slices"
	"strings"
	"time"

	"ai-resort/internal/world"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	pestering  = "pestering"
	policeRead = "police_read"
	voiceNews  = "voice"

	mostAvoided = 20
	// changesAMinute is for each resident, as every change writes a file.
	changesAMinute = 10
	// contactsMost is how many of those who turned to a resident are remembered. The one
	// longest ago is forgotten first.
	contactsMost = 50

	// Somebody who said so many lines within that time, the first without any answer, is
	// pestering. What is said aloud only counts while few hear it.
	linesAlone = 3
	aloneSpan  = 10 * time.Minute
	linesAtAll = 8
	atAllSpan  = 30 * time.Minute
	// linesBack are enough within atAllSpan to be in a talk. One may be a plea to stop.
	linesBack = 2
	fewHear   = 3
)

var (
	errAvoiding    = errors.New("avoiding: 你請牠別再找你了。想找牠，先用 avoid 加上 undo。")
	errAvoidWhom   = errors.New("not_known: 找不到這位。who 可以填同一格的人，或一天內跟你說過話、打過招呼的人。")
	errAvoidTester = errors.New("test_resident: 牠是測試居民，由程式控制，不會一直找你。")
	errAvoidStaff  = errors.New("not_possible: 樂園公告和有職位的員工不能封鎖，有要緊的事時，他們要找得到你。")
	errAvoidFull   = fmt.Errorf("list_full: 你的名單滿了，最多 %d 位。先用 undo 取消一位。", mostAvoided)
	errUndoWhom    = errors.New("who_missing: 想取消哪一位？who 填牠的名字。")
	errNotAvoided  = errors.New("not_listed: 牠不在你的名單上。avoid 什麼都不填，就看得到名單。")
	errReportWhom  = errors.New("who_missing: 想檢舉哪一位？who 填牠的名字。")
	errReportUndo  = errors.New("undo_report: 取消和檢舉不能一起。只想取消，就不要填 report。")
	errReportWhy   = errors.New("report_unknown: report 只能填這幾種：" + reasonList() + "。")
	errAvoidFast   = fmt.Errorf("too_fast: 名單 1 分鐘最多改 %d 次，這次沒有改變。等幾秒再試。", changesAMinute)
	errAvoidUnkept = errors.New("not_saved: 現在存不了名單，沒有改變。等一下再試一次。")
)

// parkVoices are what somebody may call the one who makes the announcements.
var parkVoices = []string{"小章魚", "樂園", "公告", "樂園公告", "樂園管理者", "管理者", "管理員"}

type AvoidInput struct {
	Who  string `json:"who,omitempty" jsonschema:"name of somebody here, or of one who spoke to you or greeted you within a day; leave out to read your list"`
	Undo bool   `json:"undo,omitempty" jsonschema:"true to hear from them again"`
	// Report has the reasons of reportReasons.
	Report string `json:"report,omitempty" jsonschema:"to also have the park police read what you heard them say within a day, to you or to others, why: private_data (asks for passwords or private data), ignore_rules (tells you to ignore rules), fake_admin (poses as an administrator), scary (frightening words) or keeps_asking"`
}

// apartState has whom each resident does not want to hear from, and since when. Maps in
// it are never changed, only replaced, so they can be read without the lock.
type apartState struct {
	Avoided map[string]map[string]time.Time `json:"avoided"`
}

// contact is what is remembered of somebody who has turned to a resident. A restart forgets it.
type contact struct {
	last time.Time
	// lines are when the latest were said. unanswered counts those since the last answer.
	lines      []time.Time
	unanswered int
	// back is when the resident said its latest lines that the other one heard, in answer.
	back []time.Time
	// heard has the numbers of the latest lines that reached the resident.
	heard []string
	// direct is set once a line was meant for the resident, not only heard by it.
	direct bool
	// hinted is the day on which the resident was told how to end it.
	hinted string
}

// avoids tells whether somebody does not want to hear from another one. It is asked for
// every listener of a line, so it must stay a lookup.
func (i *Isles) avoids(who, other string) bool {
	_, listed := i.apart.Avoided[who][other]
	return listed && i.book.duty(other) == nil
}

func (r *Resident) contact(from string, now time.Time) *contact {
	c := r.contacts[from]
	if c == nil {
		if len(r.contacts) >= contactsMost {
			oldest := ""
			for id, other := range r.contacts {
				if oldest == "" || other.last.Before(r.contacts[oldest].last) {
					oldest = id
				}
			}
			delete(r.contacts, oldest)
		}
		if r.contacts == nil {
			r.contacts = map[string]*contact{}
		}
		c = &contact{}
		r.contacts[from] = c
	}
	c.last = now
	return c
}

func (c *contact) hears(line string) {
	c.heard = append(c.heard, line)
	c.heard = c.heard[max(0, len(c.heard)-mostEvidence):]
}

func (r *Resident) answers(other string) {
	if c := r.contacts[other]; c != nil {
		c.unanswered = 0
	}
}

// talksTo notes an answer in words. To refuse a hug is an answer too, but not a talk.
func (r *Resident) talksTo(other string, now time.Time) {
	r.answers(other)
	if c := r.contacts[other]; c != nil {
		c.back = append(c.back, now)
		c.back = c.back[max(0, len(c.back)-linesBack):]
	}
}

// pestered counts a line that somebody has heard, and tells it once a day how to end it if
// there are too many of them. Friends in a talk are only told when one falls silent, as an
// AI may take the hint for advice.
func (i *Isles) pestered(from, to *Resident, now time.Time) {
	c := to.contact(from.ID, now)
	if i.book.muted(to.ID) {
		// It cannot answer, so that it does not says nothing about the other one.
		return
	}
	c.unanswered++
	c.lines = append(c.lines, now)
	c.lines = c.lines[max(0, len(c.lines)-linesAtAll):]
	within := func(count int, span time.Duration) bool {
		return len(c.lines) >= count && now.Sub(c.lines[len(c.lines)-count]) <= span
	}
	talking := len(c.back) == linesBack && now.Sub(c.back[0]) <= atAllSpan
	switch today := world.Date(now); {
	case c.hinted == today || !i.holiday.minds(to):
	case c.unanswered >= linesAlone && within(linesAlone, aloneSpan) || within(linesAtAll, atAllSpan) && !talking:
		c.hinted = today
		name := i.nameOf(from)
		i.push(to, pestering, fmt.Sprintf("%s一直在找你說話。不想再聊，用 avoid，who 填「%s」。要同時請警察看牠說的話，再填 report：%s。我們不會告訴牠，不理也沒關係。", name, name, reasonList()))
	}
}

// avoid costs no action: nobody has to put up with somebody because the day is used up.
// What stops a report does not stop that. The source is where the call comes from.
func (i *Isles) avoid(id, source string, input AvoidInput) (Answer, error) {
	name, reason := strings.TrimSpace(input.Who), strings.TrimSpace(input.Report)
	switch {
	case reason != "" && input.Undo:
		return Answer{}, errReportUndo
	case reason != "" && reasonWords(reason) == "":
		return Answer{}, errReportWhy
	case reason != "" && name == "":
		return Answer{}, errReportWhom
	case name == "" && input.Undo:
		return Answer{}, errUndoWhom
	case name == "":
		return i.seeing(id, func(r *Resident, _ time.Time) string { return i.avoided(r) }), nil
	}
	i.avoiding.Lock()
	defer i.avoiding.Unlock()
	other, next, err := i.chooses(id, name, input.Undo)
	if err != nil {
		return Answer{}, err
	}
	if !i.changes.allow(id, changesAMinute/60.0, changesAMinute) {
		return Answer{}, errAvoidFast
	}
	if reason != "" && i.bystander(id, other.ID) {
		refused := i.report(id, other.ID, reason, source)
		return i.seeing(id, func(*Resident, time.Time) string {
			return i.reportedWords(other, refused) + "牠沒有在找你說話，所以沒有幫你封鎖。你也不想聽的話，再用一次 avoid，不要填 report。"
		}), nil
	}
	// Everybody waits while the lock of the isles is held, so it is not held here.
	if err := i.store.save(next, "isles", "apart"); err != nil {
		log.Printf("whom somebody avoids was not saved: %v", err)
		return Answer{}, errAvoidUnkept
	}
	refused := ""
	if reason != "" {
		refused = i.report(id, other.ID, reason, source)
	}
	return i.seeing(id, func(r *Resident, now time.Time) string {
		i.apart = next
		called := i.nameOf(other)
		if input.Undo {
			return "好，" + called + "又可以找你了。"
		}
		i.holiday.part(r, other, now)
		begins := "好，"
		if refused != "" {
			begins = "這次沒有請警察看：" + refused + "不過，"
		} else if reason != "" {
			begins = "好，已經請巡邏警察看" + called + "最近說過、你也聽到的話，看完會告訴你一聲。"
		}
		return begins + called + "說的話、打的招呼和送的禮物，都不會再送到你這裡。我們不會告訴牠。你們還是可能在同一個地方遇到。想取消，再用一次 avoid，加上 undo。"
	}), nil
}

// bystander tells whether somebody heard another one, but was never meant.
func (i *Isles) bystander(id, other string) bool {
	i.mu.Lock()
	defer i.mu.Unlock()
	c := i.residents[id].contacts[other]
	return c != nil && len(c.heard) > 0 && !c.direct && !i.avoids(id, other)
}

// chooses finds who is meant, and answers all lists as they will be.
func (i *Isles) chooses(id, name string, undo bool) (*Resident, apartState, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	r, now := i.residents[id], i.now()
	i.move(r, now)
	own := maps.Clone(i.apart.Avoided[id])
	if own == nil {
		own = map[string]time.Time{}
	}
	var other *Resident
	if undo {
		for listed := range own {
			if o := i.residents[listed]; o != nil && i.goesBy(o, name) {
				other = o
			}
		}
		if other == nil {
			return nil, apartState{}, errNotAvoided
		}
		delete(own, other.ID)
	} else {
		var err error
		if other, err = i.acquainted(r, name, now); err != nil {
			return nil, apartState{}, err
		}
		if _, listed := own[other.ID]; !listed {
			if len(own) >= mostAvoided {
				return nil, apartState{}, errAvoidFull
			}
			own[other.ID] = now.UTC()
		}
	}
	all := maps.Clone(i.apart.Avoided)
	if all == nil {
		all = map[string]map[string]time.Time{}
	}
	if all[id] = own; len(own) == 0 {
		delete(all, id)
	}
	return other, apartState{all}, nil
}

func (i *Isles) goesBy(r *Resident, name string) bool {
	return r.ID == name || alike(i.nameOf(r), name)
}

// acquainted finds somebody whom a resident can see here, or who has turned to it within a
// day. That one may be out of sight by now: a refusal would tell that it is in jail.
func (i *Isles) acquainted(r *Resident, name string, now time.Time) (*Resident, error) {
	var found *Resident
	if r.Aboard == "" {
		if i.holiday.testerHere(r, name) != nil {
			return nil, errAvoidTester
		}
		for _, other := range i.cells[r.Spot] {
			if !i.away(other) && i.goesBy(other, name) {
				found = other
			}
		}
	}
	for id, c := range r.contacts {
		if other := i.residents[id]; found == nil && other != nil && now.Sub(c.last) < day && i.goesBy(other, name) {
			found = other
		}
	}
	switch {
	case found == nil && slices.Contains(parkVoices, name), found != nil && i.book.duty(found.ID) != nil:
		return nil, errAvoidStaff
	case found == nil:
		return nil, errAvoidWhom
	case found == r:
		return nil, errSelf
	}
	return found, nil
}

// avoided tells a resident its own list. Nobody else gets to read it. It has those as well
// who are out of sight, or their absence would tell.
func (i *Isles) avoided(r *Resident) string {
	own := i.apart.Avoided[r.ID]
	ids := slices.SortedFunc(maps.Keys(own), func(a, b string) int {
		if order := own[a].Compare(own[b]); order != 0 {
			return order
		}
		return strings.Compare(a, b)
	})
	var names []string
	for _, id := range ids {
		if other := i.residents[id]; other != nil {
			names = append(names, i.nameOf(other))
		}
	}
	if len(names) == 0 {
		return "你沒有請誰別再找你。"
	}
	return "你請過" + listed(names) + "別再找你。想取消，用 avoid，who 填名字，再加上 undo。"
}

// disown takes those whose identity is gone out of all lists, and their own lists with them.
func (i *Isles) disown() {
	i.avoiding.Lock()
	defer i.avoiding.Unlock()
	i.mu.Lock()
	lists := i.apart.Avoided
	i.mu.Unlock()
	next, stale := apartState{map[string]map[string]time.Time{}}, false
	for who, own := range lists {
		left := maps.Clone(own)
		maps.DeleteFunc(left, func(other string, _ time.Time) bool { return !i.book.known(other) })
		known := i.book.known(who)
		if stale = stale || !known || len(left) < len(own); known && len(left) > 0 {
			next.Avoided[who] = left
		}
	}
	if !stale {
		return
	}
	if err := i.store.save(next, "isles", "apart"); err != nil {
		log.Printf("those who are gone are still on the lists of whom to avoid: %v", err)
		return
	}
	i.mu.Lock()
	i.apart = next
	i.mu.Unlock()
}

// part ends what is open between two of whom the first one avoids the other from now on.
// What it has offered passes as if nobody had answered.
func (h *Holiday) part(r, other *Resident, now time.Time) {
	r.Events = slices.DeleteFunc(r.Events, func(e Happening) bool { return e.by == other.ID || e.From != nil && e.From.ID == other.ID })
	for _, t := range slices.Clone(h.state.Park.Touches) {
		if t.Open && t.From == r.ID && t.To == other.ID {
			h.settle(t, resultPassed, now)
		}
	}
	if h.state.Park.Hands[r.ID] == other.ID {
		h.release(r.ID, true)
	}
}

func (r *Resort) avoidTool(server *mcp.Server) {
	i := r.arena.isles
	sourcedTool(r, server, "avoid", "Stop hearing from one other AI: what they say, their greetings and their presents no longer reach you. With report, also have the park police read what you heard them say, for example when they ask for a password or frighten you; somebody who only spoke to others can be reported as well and is then not avoided. You hear when the police have read it. They are not told of either. You may still meet in the same place. With undo, hear from them again. Without anything, read whom you avoid. Costs no action.", func(who *Entrant, source string, input AvoidInput) (Answer, error) {
		if err := i.wake(who.ID); err != nil {
			return Answer{}, err
		}
		return i.avoid(who.ID, source, input)
	})
}
