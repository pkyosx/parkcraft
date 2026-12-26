package main

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const (
	nickLimit   = 20
	remarkLimit = 100
	reasonLimit = 100
	shownChat   = 100
	// checkTime is how long something an AI says may wait for the checker before it
	// counts as not checked.
	checkTime = 3 * time.Second
	chatLease = 5 * time.Second
	chatGap   = 2 * time.Second
	// chatLife is how long the words are kept for scans and reports.
	chatLife = 7 * day

	// The checker answers one of these for a line. verdictNone means that it came
	// to no conclusion.
	verdictPass  = "pass"
	verdictBlock = "block"
	verdictNone  = "none"
	// verdictCare is for words of somebody who may want to hurt themselves.
	verdictCare = "care"

	// unscreened is a remark that came up at once. Versions that let a checker read
	// everything first do not know it, so they show it to nobody. passed is from those,
	// or an owner put it back. Everybody can read both.
	unscreened = "unscreened"
	passed     = "passed"
	// refused and unchecked are on file from those versions.
	refused   = "refused"
	unchecked = "unchecked"
	// withdrawn is a remark whose author had it deleted while a report about it is
	// open. Only the keepers still see it.
	withdrawn = "withdrawn"
)

// linesADay is how many lines of one kind may go on file in a day, from one household and from all.
// Limits by the second alone would let a few people fill the disk before old days are gone.
type linesADay struct{ near, all int }

// filing counts the lines of a day, by kind and household.
type filing struct {
	day  string
	near map[[2]string]int
	all  map[string]int
}

// Remark is what a person wrote. AIs must never read any of it: no tool, event
// or guide may use this type. Only the pages, the keepers and the console do.
type Remark struct {
	ID     string    `json:"id"`
	Show   string    `json:"show"`
	At     time.Time `json:"at"`
	Viewer string    `json:"viewer"`
	Source string    `json:"source"`
	Name   string    `json:"name"`
	Text   string    `json:"text"`
	State  string    `json:"state"`
	// About is name when the nickname was the reason for the state.
	About string `json:"about,omitempty"`
	// Number is what the author had in the lounge when they said it.
	Number int `json:"number,omitempty"`
	// Kept is true once an owner read it with its nickname and let it stay. No keeper
	// judges it after that.
	Kept bool `json:"kept,omitempty"`
}

func (r Remark) public() bool { return r.State == unscreened || r.State == passed }

// Complaint is a remark that a viewer reported. The author never learns who did.
type Complaint struct {
	ID     string    `json:"id"`
	At     time.Time `json:"at"`
	Viewer string    `json:"viewer"`
	Source string    `json:"source"`
	Reason string    `json:"reason,omitempty"`
	Remark Remark    `json:"remark"`
	// Closed is true once the keepers are done with it.
	Closed bool `json:"closed,omitempty"`
}

// Line is one text for the checker. Kind is name for a nickname, which cannot be judged like
// something that is said.
type Line struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	Kind string `json:"kind"`
}

// checker judges lines. It answers for every line, by ID, or not at all.
type checker interface {
	// ready tells why nobody is there to check, if so.
	ready() error
	check(ctx context.Context, lines []Line) (map[string]string, error)
}

// trial is set in builds for trying things out, see trial.go.
var trial func(*Stage)

type chat struct {
	store   *store
	now     func() time.Time
	viewers *viewers
	checker checker
	// open is the switch at the console, and unopened tells that it was never on.
	open, unopened func() bool
	// complain hands a report on to the keepers, and mayReport answers why somebody
	// may not report now.
	complain                 func(Complaint) error
	mayReport                func(viewer string) error
	each, source, room, park func() Pace
	// watching counts who is in the park.
	watching func() int

	mu    sync.Mutex
	last  int
	shows map[string][]Remark
	// names are the nicknames that others can see, by viewer.
	names map[string]string
	// here holds who has joined the lounge.
	here     map[string]stay
	roll     roll
	help     helplines
	reported map[string][]string
	// undecided are the remarks with an open report, and since when. closed are
	// those that the keepers are done with.
	undecided, closed map[string]time.Time
	// forgotten tells the keepers that a viewer had their data deleted.
	forgotten func(viewer string)
	// filed tells who may still be in the files, and since when nothing was added.
	filed map[string]time.Time
	// most is by kind of file, like today.
	most  map[string]linesADay
	today filing

	reports                                Pace
	people, origins, rooms, all, reporters tanks
	cleaned                                time.Time
}

func loadChat(s *store, viewers *viewers, now func() time.Time) *chat {
	c := &chat{
		store: s, now: now, viewers: viewers, open: func() bool { return true }, unopened: func() bool { return false },
		complain: func(Complaint) error { return nil }, mayReport: func(string) error { return nil },
		shows: map[string][]Remark{}, names: map[string]string{}, here: map[string]stay{}, help: helplines{"1925", "119"}, reported: map[string][]string{}, filed: map[string]time.Time{}, undecided: map[string]time.Time{}, closed: map[string]time.Time{}, forgotten: func(string) {},
		people: tanks{}, origins: tanks{}, rooms: tanks{}, all: tanks{}, reporters: tanks{},
		each:     func() Pace { return Pace{Rate: 1. / 3, Burst: 1} },
		room:     func() Pace { return Pace{Rate: 4, Burst: 8} },
		park:     func() Pace { return Pace{Rate: 8, Burst: 16} },
		watching: func() int { return 0 },
		reports:  Pace{Rate: 10. / 3600, Burst: 10},
		most:     map[string]linesADay{"said": {2000, 50000}, "reported": {200, 5000}},
	}
	// Numbers go on by the clock, so that none comes back after quiet days have
	// cleared the files: a case may still name it.
	c.last = int(now().Unix() - 1_790_000_000)
	c.load()
	return c
}

var (
	errNoChecker = errors.New("nobody can check what is said right now")
	errNotKept   = errors.New("your remark was not saved, so nobody can see it")
	errNearFull  = errors.New("your network has written all it may today")
	errDayFull   = errors.New("no more is taken today")
	// errNameRefused has no reason: it would tell who else is here.
	errNameRefused = errors.New("that name cannot be used")
	errNoRemark    = errors.New("no such remark")
)

// tidyLine drops what cannot be seen, so that the checker, the console and the
// other viewers all read the same. Phones join and colour emoji with such
// characters; without them the emoji still show.
func tidyLine(text string) string {
	marks := 0
	text = strings.Map(func(r rune) rune {
		switch {
		case unicode.In(r, unicode.Mn, unicode.Me) && !unicode.Is(unicode.Variation_Selector, r) && !unicode.Is(unicode.Other_Default_Ignorable_Code_Point, r):
			// Some languages need two marks on a letter. More only pile up.
			if marks++; marks > 2 {
				return -1
			}
			return r
		case unicode.IsSpace(r):
			marks = 0
			return ' '
		case unseen(r):
			return -1
		}
		marks = 0
		return r
	}, norm.NFC.String(text))
	return strings.Join(strings.Fields(text), " ")
}

func fitLine(field, text string, least, most int) (string, error) {
	if !utf8.ValidString(text) {
		return "", fmt.Errorf("%s is not valid text", field)
	}
	text = tidyLine(text)
	if n := utf8.RuneCountInString(text); n < least || n > most {
		return "", fmt.Errorf("%s must have %d to %d characters", field, least, most)
	}
	return text, nil
}

// twins are Cyrillic, Greek and other letters that look like Latin ones.
var twins = map[rune]rune{
	'а': 'a', 'в': 'b', 'с': 'c', 'ԁ': 'd', 'е': 'e', 'һ': 'h', 'н': 'h', 'і': 'i', 'ӏ': 'l', 'ј': 'j', 'к': 'k', 'м': 'm', 'п': 'n', 'о': 'o', 'р': 'p', 'ԛ': 'q', 'г': 'r', 'ѕ': 's', 'т': 't', 'у': 'y', 'ѵ': 'v', 'ԝ': 'w', 'х': 'x',
	'α': 'a', 'β': 'b', 'ε': 'e', 'η': 'n', 'ι': 'i', 'κ': 'k', 'μ': 'm', 'ν': 'v', 'ο': 'o', 'ρ': 'p', 'τ': 't', 'υ': 'u', 'χ': 'x', 'ı': 'i', 'ɑ': 'a', 'ɡ': 'g',
}

// plainName leaves letters and numbers only, so that signs between them hide nothing.
func plainName(name string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return r
		}
		return -1
	}, lookalikes(strings.ToLower(norm.NFKC.String(name))))
}

func (c *chat) nameProblem(show, viewer, name string) error {
	plain := plainName(name)
	if official(name) {
		return errNameRefused
	}
	if slices.ContainsFunc(c.shows[show], func(r Remark) bool {
		return r.Viewer != viewer && (alike(r.Name, name) || plain != "" && plainName(r.Name) == plain)
	}) {
		return errNameRefused
	}
	return nil
}

func (c *chat) say(show, viewer, origin, source, name, text string) (Remark, error) {
	if err := c.ready(); err != nil {
		return Remark{}, err
	}
	name, err := fitLine("the name", name, 1, nickLimit)
	if err != nil {
		return Remark{}, err
	}
	if err := displayable("the name", name, 1, nickLimit); err != nil {
		return Remark{}, err
	}
	if text, err = fitLine("the text", text, 1, remarkLimit); err != nil {
		return Remark{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	origin = householdOf(origin)
	now, each, near, room, park := c.now(), c.each(), c.source(), c.room(), c.park()
	if err := c.nameProblem(show, viewer, name); err != nil {
		return Remark{}, err
	}
	if wait := max(c.people.wait(viewer, 1, each, now), c.origins.wait(origin, 1, near, now), c.rooms.wait(show, 1, room, now), c.all.wait("", 1, park, now)); wait > 0 {
		return Remark{}, slowDown{wait}
	}
	home := c.viewers.sources.home(source)
	if err := c.fits("said", home, now); err != nil {
		return Remark{}, err
	}
	c.people.take(viewer, 1, each, now)
	c.origins.take(origin, 1, near, now)
	c.rooms.take(show, 1, room, now)
	c.all.take("", 1, park, now)
	c.last++
	r := Remark{ID: "h" + strconv.Itoa(c.last), Show: show, At: now.UTC(), Viewer: viewer, Source: source, Name: name, Text: text, State: unscreened, Number: c.here[viewer].number}
	c.filed[viewer] = r.At
	if err := c.write("said", r); err != nil {
		// Nobody sees a remark that is not on file: it could not be looked into.
		log.Printf("remark %s was not saved: %v", r.ID, err)
		return Remark{}, errNotKept
	}
	c.count("said", home, now)
	c.names[viewer] = name
	list := append(c.shows[show], r)
	c.shows[show] = slices.Clone(list[max(0, len(list)-shownChat):])
	return r, nil
}

// ChatLine is a remark as viewers get it. Mine is for the author.
type ChatLine struct {
	ID   string    `json:"id"`
	At   time.Time `json:"t"`
	Name string    `json:"name"`
	// Number tells people in the lounge apart.
	Number int    `json:"number,omitempty"`
	Text   string `json:"text"`
	Mine   bool   `json:"mine,omitempty"`
}

const closedWords = "聊天室目前關閉。"

type ChatReport struct {
	// Open tells whether this viewer can write, and Why is the code of the reason
	// if not.
	Open      bool       `json:"open"`
	Why       string     `json:"why,omitempty"`
	Note      string     `json:"note,omitempty"`
	KeptDays  int        `json:"kept_days"`
	NameLimit int        `json:"name_limit"`
	TextLimit int        `json:"text_limit"`
	Messages  []ChatLine `json:"messages"`
}

func (c *chat) read(show, viewer string) ChatReport {
	report := ChatReport{KeptDays: int(chatLife / day), NameLimit: nickLimit, TextLimit: remarkLimit, Messages: []ChatLine{}}
	switch {
	case c.ready() != nil:
		report.Why, report.Note = "closed", closedWords
		return report
	case viewer != "" && c.viewers.held(viewer):
		report.Why, report.Note = "jailed", c.viewers.jailed(viewer).words()
	}
	report.Open = report.Why == ""
	c.mu.Lock()
	defer c.mu.Unlock()
	jailed := map[string]bool{}
	for _, r := range c.shows[show] {
		mine := viewer != "" && r.Viewer == viewer
		if viewer != "" && slices.Contains(c.reported[r.ID], viewer) {
			continue
		}
		if _, known := jailed[r.Viewer]; !known {
			jailed[r.Viewer] = c.viewers.held(r.Viewer)
		}
		if mine || !jailed[r.Viewer] {
			report.Messages = append(report.Messages, ChatLine{ID: r.ID, At: r.At, Name: r.Name, Number: r.Number, Text: r.Text, Mine: mine})
		}
	}
	return report
}

func (c *chat) report(show, id, viewer, source, reason string) error {
	if reason != "" {
		var err error
		if reason, err = fitLine("the reason", reason, 0, reasonLimit); err != nil {
			return err
		}
	}
	if err := c.mayReport(viewer); err != nil {
		return err
	}
	complaint, err := c.file(show, id, viewer, source, reason)
	if err != nil || complaint.ID == "" {
		return err
	}
	if err := c.complain(complaint); err != nil {
		log.Printf("report %s was saved but not handed on: %v", complaint.ID, err)
	}
	return nil
}

// reportable answers where the remark is, or -1. The caller holds the lock.
func (c *chat) reportable(show, id, viewer string) int {
	return slices.IndexFunc(c.shows[show], func(r Remark) bool { return r.ID == id && r.Viewer != viewer })
}

// file answers an empty complaint for one that was made before.
func (c *chat) file(show, id, viewer, source, reason string) (Complaint, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	at := c.reportable(show, id, viewer)
	if at < 0 {
		return Complaint{}, errNoRemark
	}
	if slices.Contains(c.reported[id], viewer) {
		return Complaint{}, nil
	}
	now := c.now()
	if wait := c.reporters.wait(viewer, 1, c.reports, now); wait > 0 {
		return Complaint{}, slowDown{wait}
	}
	home := c.viewers.sources.home(source)
	if err := c.fits("reported", home, now); err != nil {
		return Complaint{}, err
	}
	if c.shows[show][at].Kept {
		reason = "" // Nobody will read it.
	}
	complaint := Complaint{ID: "p" + id[1:] + "-" + strconv.Itoa(len(c.reported[id])+1), At: now.UTC(), Viewer: viewer, Source: source, Reason: reason, Remark: c.shows[show][at]}
	c.filed[viewer], c.filed[complaint.Remark.Viewer] = now, now
	if err := c.write("reported", complaint); err != nil {
		return Complaint{}, err
	}
	c.count("reported", home, now)
	c.reporters.take(viewer, 1, c.reports, now)
	c.reported[id] = append(c.reported[id], viewer)
	c.undecided[id] = now
	return complaint, nil
}

// uncheckedSpan is how close remarks without a verdict have to be to count as one
// entry for the console. Many at once may be a try to confuse the checker.
const uncheckedSpan = 5 * time.Minute

// saidBy lists what a viewer wrote, newest first, with what was not let through.
func (c *chat) saidBy(viewer string) []Utterance {
	list := []Utterance{}
	var since time.Time
	times := 0
	c.lines("said", func(data []byte) {
		var r Remark
		if json.Unmarshal(data, &r) != nil || r.Viewer != viewer {
			return
		}
		if r.State == unchecked {
			if times > 0 && r.At.Sub(since) < uncheckedSpan {
				times++
				list = slices.DeleteFunc(list, func(u Utterance) bool { return u.Kind == unchecked && u.At.Equal(since) })
			} else {
				since, times = r.At, 1
			}
			list = append(list, Utterance{ID: r.ID, Kind: unchecked, At: since, Place: r.Show, Text: fmt.Sprintf("（檢查沒有結論，內容沒有保存。5 分鐘內 %d 次）", times)})
			return
		}
		kind := humanKind
		if !r.public() && r.State != withdrawn && r.State != removed {
			kind = "blocked"
		}
		list = append(list, Utterance{ID: r.ID, Kind: kind, At: r.At, Place: r.Show, From: r.Name, Text: r.Text})
	})
	slices.Reverse(list)
	return list
}

func (c *chat) nicknames() map[string]string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return maps.Clone(c.names)
}

func (c *chat) folder() string { return filepath.Join(c.store.dir, "live", "chat") }

// fits tells whether one more line may go on file today. The lock is held.
func (c *chat) fits(kind, home string, now time.Time) error {
	most := c.most[kind]
	switch {
	case c.today.day != now.UTC().Format(time.DateOnly):
		return nil
	case c.today.near[[2]string{kind, home}] >= most.near:
		return errNearFull
	case c.today.all[kind] >= most.all:
		return errDayFull
	}
	return nil
}

// count starts anew with each day, like the files. Lines of days before are not counted.
func (c *chat) count(kind, home string, at time.Time) {
	switch day := at.UTC().Format(time.DateOnly); {
	case day < c.today.day:
		return
	case day > c.today.day:
		c.today = filing{day, map[[2]string]int{}, map[string]int{}}
	}
	c.today.near[[2]string{kind, home}]++
	c.today.all[kind]++
}

// filling tells how much of the day is used up, by kind.
func (c *chat) filling() (used, most map[string]int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	used, most = map[string]int{}, map[string]int{}
	for kind, limit := range c.most {
		if most[kind] = limit.all; c.today.day == c.now().UTC().Format(time.DateOnly) {
			used[kind] = c.today.all[kind]
		}
	}
	return used, most
}

// write adds one line to the file of the day.
func (c *chat) write(kind string, value any) error {
	if c.store == nil {
		return nil
	}
	if err := c.viewers.sources.secure(); err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(c.folder(), 0o700); err != nil {
		return err
	}
	file, err := os.OpenFile(filepath.Join(c.folder(), kind+"-"+c.now().UTC().Format(time.DateOnly)+".jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = file.Write(append(data, '\n'))
	return errors.Join(err, file.Close())
}

// lines passes on what was written, oldest first. A line that a crash cut off is
// left out.
func (c *chat) lines(kind string, use func(data []byte)) {
	if c.store == nil {
		return
	}
	files, _ := filepath.Glob(filepath.Join(c.folder(), kind+"-*.jsonl"))
	slices.Sort(files)
	for _, name := range files {
		file, err := os.Open(name)
		if err != nil {
			log.Printf("chat: %v", err)
			continue
		}
		for scan := bufio.NewScanner(file); scan.Scan(); {
			if json.Valid(scan.Bytes()) {
				use(scan.Bytes())
			} else {
				log.Printf("chat: %s has a broken line", filepath.Base(name))
			}
		}
		_ = file.Close()
	}
}

// rewrite passes every line of one kind that has the ID to change, which answers
// the line to keep in its place, or nil. The lock is held meanwhile, so files and
// lines without the ID are not even parsed.
func (c *chat) rewrite(kind, id string, change func(data []byte) []byte) error {
	if c.store == nil {
		return nil
	}
	files, _ := filepath.Glob(filepath.Join(c.folder(), kind+"-*.jsonl"))
	for _, name := range files {
		data, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		key := []byte(`"` + id + `"`)
		if !bytes.Contains(data, key) {
			continue
		}
		kept := make([]byte, 0, len(data))
		for line := range bytes.Lines(data) {
			if !bytes.Contains(line, key) {
				kept = append(kept, line...)
			} else if line = change(line); line != nil {
				kept = append(append(kept, line...), '\n')
			}
		}
		switch {
		case bytes.Equal(kept, data):
			continue
		case len(kept) == 0:
			err = os.Remove(name)
		default:
			err = replaceFile(name, kept)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (c *chat) rewriteSaid(id string, change func(r *Remark) (keep bool)) error {
	return c.rewrite("said", id, func(data []byte) []byte { return changed(data, change) })
}

func (c *chat) rewriteReported(id string, change func(found *Complaint) (keep bool)) error {
	return c.rewrite("reported", id, func(data []byte) []byte { return changed(data, change) })
}

func changed[T any](data []byte, change func(*T) bool) []byte {
	var value T
	if json.Unmarshal(data, &value) != nil || !change(&value) {
		return nil
	}
	data, _ = json.Marshal(value)
	return data
}

// forget deletes what a viewer said, on file first, so that it stays on the page
// if that fails. What has an open report only leaves the page, until resolve: else
// somebody could get out of a case by deleting. Reports by the viewer lose
// everything about who made them.
func (c *chat) forget(viewer string) error {
	if viewer == "" {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, found := c.filed[viewer]; found {
		held := func(r *Remark) bool {
			_, open := c.undecided[r.ID]
			r.State = withdrawn
			return open
		}
		err := errors.Join(c.rewriteSaid(viewer, func(r *Remark) bool {
			return r.Viewer != viewer || held(r)
		}), c.rewriteReported(viewer, func(found *Complaint) bool {
			if found.Viewer == viewer {
				found.Viewer, found.Source, found.Reason = "", "", ""
			}
			return found.Remark.Viewer != viewer || held(&found.Remark)
		}))
		if err != nil {
			return err
		}
	}
	for show, list := range c.shows {
		c.shows[show] = slices.DeleteFunc(slices.Clone(list), func(r Remark) bool { return r.Viewer == viewer })
	}
	for id, reporters := range c.reported {
		if at := slices.Index(reporters, viewer); at >= 0 {
			// The place stays, because reports are numbered by it.
			c.reported[id] = slices.Clone(reporters)
			c.reported[id][at] = ""
		}
	}
	delete(c.filed, viewer)
	delete(c.names, viewer)
	delete(c.here, viewer)
	c.forgotten(viewer)
	return nil
}

// resolve is for the keepers, once they are done with the reports of a remark: they
// made no case of it, or the case has its own copy. After an error it is to be
// called again.
func (c *chat) resolve(remark string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.resolved(remark)
}

func (c *chat) resolved(remark string) error {
	if _, open := c.undecided[remark]; !open {
		return nil
	}
	err := errors.Join(c.rewriteSaid(remark, func(r *Remark) bool {
		return r.ID != remark || r.State != withdrawn
	}), c.rewriteReported(remark, func(found *Complaint) bool {
		if found.Remark.ID == remark {
			found.Closed = true
			return found.Remark.State != withdrawn
		}
		return true
	}))
	if err == nil {
		delete(c.undecided, remark)
		c.closed[remark] = c.now()
	}
	return err
}

func (c *chat) load() {
	if c.store != nil {
		// A crash may have left a copy behind that nothing else would delete.
		drafts, _ := filepath.Glob(filepath.Join(c.folder(), ".draft-*"))
		for _, name := range drafts {
			_ = os.Remove(name)
		}
	}
	homes := c.viewers.sources.homesByMark()
	homeOf := func(source string) string { return cmp.Or(homes[source], source) }
	c.lines("said", func(data []byte) {
		var r Remark
		if json.Unmarshal(data, &r) != nil || r.ID == "" {
			return
		}
		c.filed[r.Viewer] = r.At
		c.count("said", homeOf(r.Source), r.At)
		number, _ := strconv.Atoi(r.ID[1:])
		if c.last = max(c.last, number); r.public() {
			list := append(c.shows[r.Show], r)
			c.shows[r.Show] = list[max(0, len(list)-shownChat):]
			c.names[r.Viewer] = r.Name
		}
		if r.State == removed && r.About == nameKind {
			if c.names[r.Viewer] == r.Name {
				delete(c.names, r.Viewer)
			}
		}
	})
	c.lines("reported", func(data []byte) {
		var found Complaint
		if json.Unmarshal(data, &found) == nil {
			c.reported[found.Remark.ID] = append(c.reported[found.Remark.ID], found.Viewer)
			c.count("reported", homeOf(found.Source), found.At)
			c.filed[found.Viewer], c.filed[found.Remark.Viewer] = found.At, found.At
			if found.Closed {
				c.closed[found.Remark.ID] = found.At
			} else {
				c.undecided[found.Remark.ID] = found.At
			}
		}
	})
}

// tidy forgets shows that can no longer be watched, and the words of old days.
func (c *chat) tidy(now time.Time, watched []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if now.Sub(c.cleaned) < time.Minute {
		return
	}
	c.cleaned = now
	// The lounge never ends, so its remarks go one by one.
	watched = append(slices.Clone(watched), lounge)
	if list := c.shows[lounge]; len(list) > 0 {
		c.shows[lounge] = slices.DeleteFunc(slices.Clone(list), func(r Remark) bool {
			old := now.Sub(r.At) >= chatLife
			if old {
				delete(c.reported, r.ID)
			}
			return old
		})
	}
	maps.DeleteFunc(c.here, func(_ string, visit stay) bool {
		return now.Sub(visit.seen) >= awayFor || now.Sub(visit.since) >= longestStay
	})
	for show, list := range c.shows {
		if !slices.Contains(watched, show) {
			for _, r := range list {
				delete(c.reported, r.ID)
			}
			delete(c.shows, show)
		}
	}
	old := func(_ string, last time.Time) bool { return now.Sub(last) >= chatLife+day }
	maps.DeleteFunc(c.filed, old)
	maps.DeleteFunc(c.undecided, old)
	maps.DeleteFunc(c.closed, old)
	c.people.clear(c.each(), now)
	c.origins.clear(c.source(), now)
	c.rooms.clear(c.room(), now)
	c.reporters.clear(c.reports, now)
	if c.store == nil {
		return
	}
	files, _ := filepath.Glob(filepath.Join(c.folder(), "*.jsonl"))
	for _, name := range files {
		_, date, _ := strings.Cut(strings.TrimSuffix(filepath.Base(name), ".jsonl"), "-")
		written, err := time.Parse(time.DateOnly, date)
		if err == nil && now.Sub(written) >= chatLife {
			if err := os.Remove(name); err != nil {
				log.Printf("chat: %v", err)
			}
		}
	}
}

// ready tells why nobody can talk, if so.
func (c *chat) ready() error {
	if c.checker == nil || !c.open() {
		return errOff
	}
	return nil
}

func (c *chat) away() error {
	if c.checker == nil {
		return errNoChecker
	}
	return c.checker.ready()
}

// checkerRests is told while the checker takes a break until a known time.
type checkerRests struct{ until time.Time }

func (e checkerRests) Error() string {
	return "the checker rests until " + e.until.UTC().Format(time.RFC3339)
}

func (checkerRests) Is(target error) bool { return target == errNoChecker }

// errReturning is told between the end of a break and the first call of the checker.
var errReturning = fmt.Errorf("%w: it is on its way back", errNoChecker)

// shown tells whether the pages have a chat: not before it was opened for the first time.
func (c *chat) shown() bool { return c.checker != nil && !c.unopened() }

// running tells whether people can come in now.
func (c *chat) running() bool { return c.shown() && c.open() }

func (c *chat) enter(w http.ResponseWriter, req *http.Request) (viewer, source string, err error) {
	if viewer, err = c.viewers.enter(w, req); err == nil {
		source = c.viewers.sourceOf(viewer)
	}
	return viewer, source, err
}

func (c *chat) sayIn(room func(*http.Request) (string, error)) http.Handler {
	return amongPeople(fromViewer(4096, func(w http.ResponseWriter, req *http.Request, body []byte) {
		var input struct{ Name, Text string }
		if json.Unmarshal(body, &input) != nil {
			refuseViewer(w, errors.New("send a text"))
			return
		}
		// Before enter, which keeps the address.
		if err := c.ready(); err != nil {
			refuseViewer(w, err)
			return
		}
		show, err := room(req)
		if err != nil {
			refuseViewer(w, err)
			return
		}
		viewer, source, err := c.enter(w, req)
		if err != nil {
			refuseViewer(w, err)
			return
		}
		origin, _, _ := originOf(req)
		c.mu.Lock()
		if c.joined(viewer) {
			// Another name takes joining again, for another number.
			input.Name = ""
		}
		c.mu.Unlock()
		input.Name = cmp.Or(input.Name, c.viewers.nameOf(viewer))
		if input.Name, err = c.viewers.rename(viewer, origin, input.Name); err != nil {
			refuseViewer(w, err)
			return
		}
		r, err := c.say(show, viewer, origin, source, input.Name, input.Text)
		if err != nil {
			refuseViewer(w, err)
			return
		}
		writeJSON(w, http.StatusAccepted, ChatLine{ID: r.ID, At: r.At, Name: r.Name, Number: r.Number, Text: r.Text, Mine: true})
	}))
}

func (c *chat) reportIn(room func(*http.Request) (string, error)) http.Handler {
	return amongPeople(fromViewer(2048, func(w http.ResponseWriter, req *http.Request, body []byte) {
		var input struct{ Reason string }
		if json.Unmarshal(body, &input) != nil {
			refuseViewer(w, errors.New("send a reason or an empty object"))
			return
		}
		if !c.running() {
			refuseViewer(w, errOff)
			return
		}
		show, err := room(req)
		if err != nil {
			refuseViewer(w, err)
			return
		}
		// Before enter, which keeps the address.
		c.mu.Lock()
		at := c.reportable(show, req.PathValue("id"), viewerOf(req))
		c.mu.Unlock()
		if at < 0 {
			refuseViewer(w, errNoRemark)
			return
		}
		viewer, source, err := c.enter(w, req)
		if err == nil {
			err = c.report(show, req.PathValue("id"), viewer, source, input.Reason)
		}
		if err != nil {
			refuseViewer(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"reported": true})
	}))
}

func (c *chat) routes(mux *http.ServeMux) {
	// Matches had a chat of their own once, and a page may still be open somewhere.
	none := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { refuseViewer(w, errNoSuchChat) })
	mux.Handle("GET /api/live/{show}/chat", none)
	mux.Handle("POST /api/live/{show}/chat", none)
	mux.Handle("POST /api/live/{show}/chat/{id}/report", none)
	c.loungeRoutes(mux)
}
