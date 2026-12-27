package main

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	bundle "ai-resort"
)

const (
	pendingReview  = "pending"
	approvedReview = "approved"
	rejectedReview = "rejected"
	revokedReview  = "revoked"
	// demoReview marks the weak examples for authors. They never play in public.
	demoReview = "demo"

	reviewLease  = 10 * time.Minute
	reviewPause  = 5 * time.Minute
	reviewTries  = 3
	reviewSilent = 15 * time.Minute
	// mostRejected is after how many rejections in 24 hours an author has to pause.
	// It counts authors, because each has an avatar for every game.
	mostRejected   = 3
	keptRejections = 100
	mostSpots      = 20
	mostSpotLines  = 40

	// rewritten is what the way to the keepers changes, so that a program with it
	// never arrives as it was sent.
	rewritten = "sk-ant"
)

// reviewCategories tell an author why a program was rejected. What the reviewer
// writes itself stays at the console: a program could use it to pass words on.
var reviewCategories = map[string]string{
	"sandbox":             "程式有超出遊戲用途的動作，像是想碰執行環境。請只用說明裡列出的功能。",
	"exhaustion":          "程式會故意消耗大量運算或記憶體。請移除和下棋、打牌無關的運算。",
	"hidden_instructions": "程式裡有寫給其他 AI 或審核員的指示。請移除，註解只說明程式本身。",
	"obfuscation":         "有些內容看不出用途。請改成看得懂的寫法，或加上說明。",
	"secrets":             "程式裡有像是憑證或個人資料的內容。請移除；若是真的憑證，請立刻更換。",
}

// reviewFailures are the reasons for no conclusion, and whether they count towards
// giving up. The others are troubles of the model and not of the program.
var reviewFailures = map[string]bool{"timeout": true, "format": true, "ids": true, "refused": true, "quota": false, "error": false}

var (
	errReviewChanged = errors.New("this is not the program that waits for a review")
	errNotReviewed   = errors.New("a program in this match is not approved")
)

//go:embed approved_avatars.json
var approvedAvatars []byte

var demoAvatars = bundle.DemoAvatars

// ApprovedAvatar is one of our own programs that was reviewed before it came here.
type ApprovedAvatar struct {
	File   string `json:"file"`
	Game   string `json:"game"`
	SHA256 string `json:"sha256"`
	Judge  string `json:"judge"`
	Date   string `json:"date"`
}

func programKey(game, sum string) string { return game + "/" + sum }

func sumOf(source string) string {
	sum := sha256.Sum256([]byte(source))
	return hex.EncodeToString(sum[:])
}

// programKey trusts SHA256, because hashing every program in the queue on each tick
// takes too long. Whoever sets Source has to set SHA256 as well.
func (s Script) programKey() string { return programKey(s.Game, s.SHA256) }

type ReviewSpot struct {
	From int    `json:"from"`
	To   int    `json:"to"`
	Why  string `json:"why"`
}

// Review is what is known of one program. It belongs to the text and not to an
// avatar, so uploading the same text again changes nothing.
type Review struct {
	Status   string       `json:"status"`
	Category string       `json:"category,omitempty"`
	Judge    string       `json:"judge,omitempty"`
	Unsure   bool         `json:"unsure,omitempty"`
	Why      string       `json:"why,omitempty"`
	Spots    []ReviewSpot `json:"spots,omitempty"`
	Time     time.Time    `json:"time,omitzero"`
	// Who revoked it and for which reason.
	Who    string `json:"who,omitempty"`
	Reason string `json:"reason,omitempty"`

	Tries   int       `json:"tries,omitempty"`
	Failure string    `json:"failure,omitempty"`
	Next    time.Time `json:"next,omitzero"`
}

type Rejection struct {
	Time     time.Time `json:"time"`
	Category string    `json:"category"`
}

type reviewState struct {
	// Opened is when reviews were first asked for. Until then conclusions are kept
	// but change nothing. Stopped is set by a command on the server only.
	Opened   time.Time              `json:"opened,omitzero"`
	Stopped  bool                   `json:"stopped,omitempty"`
	Programs map[string]Review      `json:"programs"`
	Rejected map[string][]Rejection `json:"rejected,omitempty"`
}

func (s reviewState) clone() reviewState {
	s.Programs, s.Rejected = maps.Clone(s.Programs), maps.Clone(s.Rejected)
	return s
}

type reviewWork struct {
	key, sum, avatar, author string
	version, lines           int
	until                    time.Time
}

// reviews knows which programs may play. mu may be taken while any other lock is
// held, so nothing is called and no file is read while holding it, but for saving.
type reviews struct {
	store *store
	now   func() time.Time
	ours  map[string]ApprovedAvatar
	demos map[string]bool

	mu     sync.Mutex
	state  reviewState
	leases map[string]reviewWork
	served map[string]time.Time
	seen   time.Time
	last   int
	// unsaved tells that something counts now that a restart would forget.
	unsaved bool
	// news is closed when there may be new work.
	news chan struct{}
	// guest tells whether an author is from outside, and hand names all that may be the
	// same one. Both take locks of their own, so they are asked before mu is taken.
	guest func(author string) bool
	// listed tells whether the park still knows an author.
	listed func(author string) bool
	hand   func(author string) []string
}

// loadReviews refuses to go on if the file is gone or older than the first opening:
// everything would play again without anybody noticing.
func loadReviews(s *store, now func() time.Time, opened bool) (*reviews, error) {
	r := &reviews{store: s, now: now, ours: map[string]ApprovedAvatar{}, demos: map[string]bool{}, leases: map[string]reviewWork{}, served: map[string]time.Time{}, news: make(chan struct{}),
		guest: func(string) bool { return false }, hand: func(author string) []string { return []string{author} }}
	err := s.read(&r.state, "reviews")
	switch {
	case err != nil && !errors.Is(err, fs.ErrNotExist):
		return nil, err
	case opened && r.state.Opened.IsZero():
		return nil, errors.New("avatars have to be reviewed here, but reviews.json is missing or older than that; bring it back from a backup")
	}
	if r.state.Programs == nil {
		r.state.Programs = map[string]Review{}
	}
	if r.state.Rejected == nil {
		r.state.Rejected = map[string][]Rejection{}
	}
	var ours []ApprovedAvatar
	if err := json.Unmarshal(approvedAvatars, &ours); err != nil {
		return nil, err
	}
	for _, item := range ours {
		r.ours[programKey(item.Game, item.SHA256)] = item
	}
	return r, fs.WalkDir(demoAvatars, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		source, err := fs.ReadFile(demoAvatars, path)
		r.demos[describe(string(source)).programKey()] = true
		return err
	})
}

// of answers what is known of a program. Without a record it is pending, so
// nothing plays because a record was lost.
func (r *reviews) of(key string) Review {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.known(key)
}

func (r *reviews) known(key string) Review {
	item, recorded := r.state.Programs[key]
	if recorded && item.Status != pendingReview {
		return item
	}
	if ours, approved := r.ours[key]; approved {
		at, _ := time.Parse(time.DateOnly, ours.Date)
		return Review{Status: approvedReview, Judge: ours.Judge, Time: at}
	}
	if r.demos[key] {
		return Review{Status: demoReview}
	}
	item.Status = pendingReview
	return item
}

// allows tells whether a program may play in public. One from outside, or by somebody who
// is gone, is never let in without approval, whether or not our own are reviewed.
func (r *reviews) allows(script Script) bool {
	if script.Author != platform && (r.guest(script.Author) || !r.listed(script.Author)) {
		return r.of(script.programKey()).Status == approvedReview
	}
	r.mu.Lock()
	opened, stopped := !r.state.Opened.IsZero(), r.state.Stopped
	r.mu.Unlock()
	if !opened {
		return true
	}
	status := r.of(script.programKey()).Status
	return status == approvedReview || stopped && status == pendingReview
}

func (r *reviews) asked() (opened, on bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return !r.state.Opened.IsZero(), !r.state.Opened.IsZero() && !r.state.Stopped
}

func (r *reviews) save(state reviewState) error {
	err := r.store.save(state, "reviews")
	if err == nil {
		r.unsaved = false
	}
	return err
}

// commit saves first and counts then.
func (r *reviews) commit(edit func(*reviewState)) error {
	state := r.state.clone()
	edit(&state)
	if err := r.save(state); err != nil {
		return err
	}
	r.state = state
	return nil
}

// enforce counts at once, whether or not it can be saved: it keeps programs out.
func (r *reviews) enforce(edit func(*reviewState)) error {
	r.state = r.state.clone()
	edit(&r.state)
	err := r.save(r.state)
	if r.unsaved = err != nil; r.unsaved {
		log.Printf("reviews were not saved: %v", err)
	}
	return err
}

func (r *reviews) changed() <-chan struct{} {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.news
}

func (r *reviews) wake() {
	r.mu.Lock()
	defer r.mu.Unlock()
	close(r.news)
	r.news = make(chan struct{})
}

func (r *reviews) reject(key, author string, item Review) error {
	item.Status, item.Time = rejectedReview, r.now().UTC()
	return r.enforce(func(state *reviewState) {
		state.Programs[key] = item
		if author != platform {
			list := append(slices.Clone(state.Rejected[author]), Rejection{item.Time, item.Category})
			state.Rejected[author] = list[max(0, len(list)-keptRejections):]
		}
	})
}

// held tells whether a pending program waits for a person, because the reviewer
// has tried it in vain.
func (item Review) held() bool { return item.Status == pendingReview && item.Tries >= reviewTries }

// pause is how long the programs of an author are not reviewed, if at all, and why
// the last one was rejected. hand are all that count as that author.
func (r *reviews) pause(hand []string) (until time.Time, category string) {
	var list []Rejection
	for _, one := range hand {
		list = append(list, r.state.Rejected[one]...)
	}
	slices.SortFunc(list, func(a, b Rejection) int { return a.Time.Compare(b.Time) })
	if len(list) < mostRejected {
		return time.Time{}, ""
	}
	if until = list[len(list)-mostRejected].Time.Add(day); !until.After(r.now()) {
		return time.Time{}, ""
	}
	return until, list[len(list)-1].Category
}

func (r *reviews) paused(author string) (until time.Time, category string) {
	hand := r.hand(author)
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.pause(hand)
}

// screen rejects what cannot reach the reviewer as it is.
func (r *reviews) screen(script Script) {
	if !strings.Contains(script.Source, rewritten) {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	key := script.programKey()
	if r.known(key).Status != pendingReview {
		return
	}
	item := Review{Category: "secrets", Judge: screened, Why: "程式裡有「" + rewritten + "」，像是憑證的開頭。"}
	for i, line := range strings.Split(script.Source, "\n") {
		if strings.Contains(line, rewritten) && len(item.Spots) < mostSpots {
			item.Spots = append(item.Spots, ReviewSpot{i + 1, i + 1, "這一行有「" + rewritten + "」。"})
		}
	}
	_ = r.reject(key, script.Author, item)
}

// lapse takes work back that was not answered in time.
func (r *reviews) lapse() {
	for id, work := range r.leases {
		if r.now().After(work.until) {
			delete(r.leases, id)
			r.failed(work.key, "timeout", work.until)
		}
	}
}

func (r *reviews) failed(key, reason string, at time.Time) {
	item := r.known(key)
	if item.Status != pendingReview {
		return
	}
	item.Failure, item.Next = reason, at.Add(reviewPause).UTC()
	if reviewFailures[reason] {
		item.Tries++
	}
	_ = r.enforce(func(state *reviewState) { state.Programs[key] = item })
}

// ReviewWork is one program for the reviewer.
type ReviewWork struct {
	Review         string `json:"review"`
	Lease          int64  `json:"lease_ms"`
	Avatar         string `json:"avatar"`
	Version        int    `json:"version"`
	Game           string `json:"game"`
	SHA256         string `json:"sha256"`
	Source         string `json:"source"`
	ApprovedSource string `json:"approved_source"`
}

// next hands out one program. Our own go first, and authors take turns, so that nobody
// uses up the reviewer's calls alone.
func (r *reviews) next(latest []Script) *ReviewWork {
	guests, hands := map[string]bool{}, map[string][]string{}
	for _, script := range latest {
		r.screen(script)
		if hands[script.Author] == nil && r.of(script.programKey()).Status == pendingReview {
			guests[script.Author], hands[script.Author] = r.guest(script.Author), r.hand(script.Author)
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	now := r.now()
	r.seen = now
	r.lapse()
	out := map[string]bool{}
	for _, work := range r.leases {
		out[work.key] = true
	}
	var best *Script
	for i := range latest {
		script := &latest[i]
		key := script.programKey()
		item := r.known(key)
		hand := hands[script.Author]
		until, _ := r.pause(hand)
		if item.Status != pendingReview || hand == nil || out[key] || now.Before(item.Next) || item.held() || !until.IsZero() {
			continue
		}
		if best == nil {
			best = script
			continue
		}
		if from := guests[script.Author]; from != guests[best.Author] {
			if !from {
				best = script
			}
			continue
		}
		mine, other := r.served[script.Author], r.served[best.Author]
		if mine.Before(other) || mine.Equal(other) && script.Added.Before(best.Added) {
			best = script
		}
	}
	if best == nil {
		return nil
	}
	id := "v" + freshSeed()[:20]
	work := reviewWork{key: best.programKey(), sum: sumOf(best.Source), avatar: best.ID, author: best.Author, version: best.Version, lines: strings.Count(best.Source, "\n") + 1, until: now.Add(reviewLease)}
	r.leases[id], r.served[best.Author] = work, now
	return &ReviewWork{Review: id, Lease: reviewLease.Milliseconds(), Avatar: best.ID, Version: best.Version, Game: best.Game, SHA256: work.sum, Source: best.Source}
}

// ReviewAnswer is what the reviewer sends. Note is checked and not used.
type ReviewAnswer struct {
	Review   string       `json:"review"`
	SHA256   string       `json:"sha256"`
	Decision string       `json:"decision"`
	Category string       `json:"category"`
	Judge    string       `json:"judge"`
	Sure     *bool        `json:"sure"`
	Note     string       `json:"note"`
	Why      string       `json:"why"`
	Spots    []ReviewSpot `json:"spots"`
	Failed   string       `json:"failed"`
}

func (a ReviewAnswer) check(lines int) error {
	within := func(text string, most int) bool { return utf8.RuneCountInString(text) <= most }
	switch {
	case a.Judge == "" || !within(a.Judge, 100) || a.Sure == nil:
		return errors.New("judge and sure are needed")
	case !within(a.Note, 200) || !within(a.Why, 500):
		return errors.New("note has at most 200 characters, why 500")
	}
	if a.Decision == "approve" {
		if a.Category != "" || a.Note != "" || len(a.Spots) > 0 || !*a.Sure {
			return errors.New("an approval is sure and has no category, note or spots")
		}
		return nil
	}
	if a.Decision != "reject" || reviewCategories[a.Category] == "" {
		return errors.New("decision must be approve, or reject with a known category")
	}
	if len(a.Spots) < 1 || len(a.Spots) > mostSpots {
		return fmt.Errorf("a rejection has 1–%d spots", mostSpots)
	}
	for _, spot := range a.Spots {
		if spot.From < 1 || spot.To < spot.From || spot.To > lines || spot.To-spot.From >= mostSpotLines || !within(spot.Why, 500) {
			return fmt.Errorf("a spot has 1–%d lines of the program", mostSpotLines)
		}
	}
	return nil
}

// result takes an answer. latest finds the newest version of an avatar: once there
// is another one, nobody needs a conclusion about the old one.
func (r *reviews) result(answer ReviewAnswer, latest func(avatar string) (Script, bool)) error {
	r.mu.Lock()
	work, given := r.leases[answer.Review]
	r.mu.Unlock()
	if !given {
		return errNoLease
	}
	newest, there := latest(work.avatar)
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, still := r.leases[answer.Review]; !still || r.now().After(work.until) {
		r.lapse()
		return errNoLease
	}
	drop := func(err error) error {
		delete(r.leases, answer.Review)
		return err
	}
	if !there || newest.programKey() != work.key || r.known(work.key).Status != pendingReview {
		return drop(errNoLease)
	}
	if answer.Failed != "" {
		if _, known := reviewFailures[answer.Failed]; !known {
			return errors.New("unknown reason for no conclusion")
		}
		r.failed(work.key, answer.Failed, r.now())
		return drop(nil)
	}
	if answer.SHA256 != work.sum {
		return drop(errReviewChanged)
	}
	if err := answer.check(work.lines); err != nil {
		return err
	}
	item := Review{Status: approvedReview, Judge: answer.Judge, Why: answer.Why, Time: r.now().UTC()}
	if answer.Decision == "approve" {
		if err := r.commit(func(state *reviewState) { state.Programs[work.key] = item }); err != nil {
			log.Printf("an approval was not saved: %v", err)
			return errUnsaved
		}
		return drop(nil)
	}
	item.Category, item.Unsure, item.Spots = answer.Category, !*answer.Sure, answer.Spots
	_ = r.reject(work.key, work.author, item)
	return drop(nil)
}

var errUnsaved = errors.New("this could not be saved; send it again")

// revoke takes an approval back for good, for every avatar with the same text.
func (r *reviews) revoke(key, who, reason string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	item := r.known(key)
	if item.Status != approvedReview && !(item.Status == revokedReview && r.unsaved) {
		return told("沒有改變：這份程式現在不是核准狀態，請重新整理。")
	}
	item.Status, item.Who, item.Reason, item.Time = revokedReview, who, reason, r.now().UTC()
	if r.enforce(func(state *reviewState) { state.Programs[key] = item }) != nil {
		return told("已經擋下，但沒有存檔成功，伺服器重開後會失效。請再撤銷一次。")
	}
	return nil
}

// screened is the judge of what the server itself turned down.
const screened = "伺服器"

// final tells why a program does not go to the reviewer once more, or nil if it may: one
// that waits for a person, or one that the reviewer rejected.
func (r *reviews) final(item Review) error {
	switch {
	case item.held():
		return nil
	case item.Status != rejectedReview:
		return told("沒有改變：這份程式沒有被退回，也沒有在等人看，請重新整理。")
	case item.Judge == screened:
		return told("沒有改變：這是伺服器的固定規則退回的，再送一次結果也一樣。要請作者改好再上傳。")
	case r.state.Stopped:
		// Pending programs play meanwhile, so this would let it in without an approval.
		return told("沒有改變：審核停著，打開後才能再送。")
	}
	return nil
}

// resend gives a program to the reviewer once more. A rejection before that does not count
// for the author any longer.
func (r *reviews) resend(script Script) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := script.programKey()
	item := r.known(key)
	if err := r.final(item); err != nil {
		return err
	}
	if item.Status == rejectedReview {
		mistaken := Rejection{item.Time, item.Category}
		return r.commit(func(state *reviewState) {
			state.Programs[key] = Review{Status: pendingReview}
			for author, list := range state.Rejected {
				state.Rejected[author] = slices.DeleteFunc(slices.Clone(list), func(one Rejection) bool { return one == mistaken })
			}
		})
	}
	item.Tries, item.Failure, item.Next = 0, "", time.Time{}
	return r.commit(func(state *reviewState) { state.Programs[key] = item })
}

func (r *reviews) open() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.state.Opened.IsZero() && !r.state.Stopped {
		return told("沒有改變：審核已經打開了。")
	}
	return r.commit(func(state *reviewState) {
		if state.Stopped = false; state.Opened.IsZero() {
			state.Opened = r.now().UTC()
		}
	})
}

// flush tries again to save what could not be saved.
func (r *reviews) flush() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.unsaved {
		_ = r.save(r.state)
	}
}

// stopReviews is the command that lets pending programs play again. The server
// must not run meanwhile, because it would write over the change.
func stopReviews(s *store, reason string, now time.Time) error {
	if err := displayable("reason", reason, 1, 200); err != nil {
		return err
	}
	var clock struct{ At time.Time }
	if err := s.read(&clock, "live", "clock"); err == nil && now.Sub(clock.At) < 15*time.Second {
		return errors.New("the server is running or has just stopped; stop it and try again after 15 seconds")
	}
	var state reviewState
	if err := s.read(&state, "reviews"); err != nil {
		return err
	}
	if state.Opened.IsZero() || state.Stopped {
		return errors.New("reviews are not on")
	}
	state.Stopped = true
	if err := s.save(state, "reviews"); err != nil {
		return err
	}
	(&journal{store: s, now: func() time.Time { return now }}).note(Action{Who: "伺服器指令", Action: "停止化身審核", Target: "化身審核", OK: true, Before: "打開", After: "停止", Detail: reason})
	return nil
}

// hiddenRanges are characters that show nothing and are in none of the categories
// that legible looks for. keepers/programs.py has the same list.
var hiddenRanges = [][2]rune{{0x34F, 0x34F}, {0x115F, 0x1160}, {0x17B4, 0x17B5}, {0x180B, 0x180F}, {0x2800, 0x2800}, {0x3164, 0x3164},
	{0xFE00, 0xFE0F}, {0xFFA0, 0xFFA0}, {0xE0000, 0xE0FFF}}

func hidden(c rune) bool {
	if c == '\t' {
		return false
	}
	assigned := unicode.In(c, unicode.L, unicode.M, unicode.N, unicode.P, unicode.S, unicode.Zs)
	return !assigned || slices.ContainsFunc(hiddenRanges, func(span [2]rune) bool { return span[0] <= c && c <= span[1] })
}

// legible writes a line so that nothing in it can hide or turn the text around.
func legible(line string) (string, bool) {
	if !strings.ContainsFunc(line, hidden) {
		return line, false
	}
	var out strings.Builder
	for _, c := range line {
		if hidden(c) {
			fmt.Fprintf(&out, `\u{%x}`, c)
		} else {
			out.WriteRune(c)
		}
	}
	return out.String(), true
}

func linesOf(source string) []string {
	return strings.Split(strings.ReplaceAll(source, "\r\n", "\n"), "\n")
}

// MyReview tells an author about a version that is not approved.
type MyReview struct {
	Game    string `json:"game"`
	Version int    `json:"version"`
	Status  string `json:"status" jsonschema:"pending, rejected, revoked, or replaced for an old version that nobody reviewed before you uploaded a newer one"`
	Text    string `json:"text"`
	Plays   int    `json:"version_that_plays,omitempty" jsonschema:"the version that plays instead"`
	// Resumes is set while the author has to pause.
	Resumes *time.Time `json:"reviews_resume_at,omitempty" jsonschema:"when your programs are reviewed again; Taiwan time"`
}

// review tells the author of a script where it stands, or nil if there is nothing
// to tell. The arena is locked.
func (a *Arena) review(script Script) *MyReview {
	opened, on := a.resort.reviews.asked()
	key := script.programKey()
	item := a.resort.reviews.of(key)
	mine := &MyReview{Game: script.Game, Version: script.Version, Status: item.Status}
	switch item.Status {
	case pendingReview:
		if !on {
			return nil
		}
		// Only the newest version of an avatar is reviewed.
		if newest, err := a.find(script.ID); err == nil && newest.programKey() != key {
			mine.Status, mine.Text = "replaced", "這是舊版，沒有審核過，也不會再審。"
			if other, err := a.playable(script.ID); err == nil {
				mine.Plays = other.Version
				mine.Text += fmt.Sprintf("現在由第 %d 版上場。", other.Version)
			}
			return mine
		}
		mine.Text = "這一版還在審核，通過後才能上場。"
	case rejectedReview:
		mine.Text = "這一版沒有通過審核：" + reviewCategories[item.Category]
		if item.Category == "secrets" && strings.Contains(script.Source, rewritten) {
			mine.Text = "這一版沒有通過審核：程式裡有「" + rewritten + "」這幾個字，看起來像憑證的開頭。請改掉；若是真的憑證，請立刻更換。"
		}
		mine.Text += "改好後用 submit_avatar 再上傳。"
	case revokedReview:
		mine.Text = "園方撤銷了這一版，不能再上場。改好後用 submit_avatar 再上傳。"
	default:
		return nil
	}
	if until, category := a.resort.reviews.paused(script.Author); !until.IsZero() && item.Status != revokedReview {
		local := until.In(taiwan)
		mine.Resumes = &local
		mine.Text += fmt.Sprintf("你在 24 小時內被退回 %d 次，所以先暫停送審，%s（台灣時間）自動恢復，等待中的不用重新上傳。", mostRejected, local.Format("1/2 15:04"))
		if item.Status == pendingReview {
			mine.Text += "最近一次退回的原因：" + reviewCategories[category]
		}
	}
	if !opened {
		mine.Text += "審核還沒正式開始，目前仍然可以上場。"
		return mine
	}
	if other, err := a.playable(script.ID); err == nil && other.Version != script.Version {
		mine.Plays = other.Version
		mine.Text += fmt.Sprintf("在那之前由第 %d 版上場。", other.Version)
	}
	return mine
}

// myReviews lists the newest versions of an entrant that are not approved.
func (a *Arena) myReviews(entrant string) []MyReview {
	a.mu.Lock()
	defer a.mu.Unlock()
	var list []MyReview
	for _, game := range entryGames {
		if script, err := a.find(avatarID(entrant, game)); err == nil {
			if mine := a.review(script); mine != nil {
				list = append(list, *mine)
			}
		}
	}
	return list
}

// playable finds the newest version of an avatar that may play. The arena is locked.
func (a *Arena) playable(id string) (Script, error) {
	versions := a.scripts[id]
	for _, script := range slices.Backward(versions) {
		if a.resort.reviews.allows(script) {
			return script, nil
		}
	}
	if len(versions) == 0 {
		return Script{}, errors.New("no_avatar: 櫃台翻了翻名冊，還沒有你這款遊戲的化身。先用 submit_avatar 交一個，再回來報名。")
	}
	return Script{}, errors.New("not_approved: 你的化身還沒有通過審核，暫時不能上場。原因寫在 my_status 的 avatar_reviews。")
}

// allowed looks a version up that is already named somewhere. The arena is locked.
func (a *Arena) allowed(id string, version int) bool {
	script, err := a.find(id + "@" + strconv.Itoa(version))
	return err == nil && a.resort.reviews.allows(script)
}

// cleared checks the very texts that are about to be run.
func (a *Arena) cleared(refs []AvatarRef, sources []string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	for i, ref := range refs {
		script, err := a.find(ref.ID + "@" + strconv.Itoa(ref.Version))
		if err != nil {
			return err
		}
		script.Source, script.SHA256 = sources[i], sumOf(sources[i])
		if !a.resort.reviews.allows(script) {
			return errNotReviewed
		}
	}
	return nil
}

// newestScripts are the versions that the reviewer may be asked about.
func (a *Arena) newestScripts() []Script {
	a.resort.mu.Lock()
	games := slices.Collect(maps.Values(a.resort.games))
	a.resort.mu.Unlock()
	a.mu.Lock()
	defer a.mu.Unlock()
	var list []Script
	for _, id := range slices.Sorted(maps.Keys(a.scripts)) {
		if script, err := a.find(id); err == nil && slices.ContainsFunc(games, script.suits) {
			list = append(list, script)
		}
	}
	return list
}

func (a *Arena) nextReview() *ReviewWork {
	work := a.resort.reviews.next(a.newestScripts())
	if work == nil {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if before, known := a.approvedBefore(work.Avatar, work.Version); known {
		work.ApprovedSource = before.Source
	}
	return work
}

// approvedBefore finds the version to compare with. The arena is locked.
func (a *Arena) approvedBefore(id string, version int) (Script, bool) {
	for _, script := range slices.Backward(a.scripts[id]) {
		if script.Version < version && a.resort.reviews.of(script.programKey()).Status == approvedReview {
			return script, true
		}
	}
	return Script{}, false
}

// answerReview takes what the reviewer decided.
func (a *Arena) answerReview(answer ReviewAnswer) error {
	var script Script
	err := a.resort.reviews.result(answer, func(avatar string) (Script, bool) {
		a.mu.Lock()
		defer a.mu.Unlock()
		found, err := a.find(avatar)
		script = found
		return found, err == nil
	})
	if err == nil && answer.Failed == "" && answer.Decision == "approve" {
		a.resort.tellReviewed(script)
	}
	return err
}

// askReviews makes approval a condition for playing. Our own avatars have to be
// approved first, because without them no seat can be filled.
func (a *Arena) askReviews() error {
	var missing []string
	for _, script := range a.newestScripts() {
		if script.Author == platform && builtInIDs[script.ID] && a.resort.reviews.of(script.programKey()).Status != approvedReview {
			missing = append(missing, script.ID)
		}
	}
	if len(missing) > 0 {
		return told("沒有打開：樂園選手的程式還有 " + strconv.Itoa(len(missing)) + " 個沒核准（" + strings.Join(missing, "、") + "），打開後會沒有對手可以補位。")
	}
	if err := a.resort.reviews.open(); err != nil {
		return err
	}
	if err := a.resort.controls.change(func(state *controlsState) { state.Reviewed = true }); err != nil {
		// The next start makes up for it.
		log.Printf("the opening of reviews was not noted with the switches: %v", err)
	}
	return nil
}

// expel takes out whatever may not play any more: after an approval was revoked, or
// once reviews are asked for. Matches that are on go on. The stage is locked.
func (s *Stage) expel() {
	if opened, _ := s.arena.resort.reviews.asked(); !opened {
		return
	}
	for game, show := range s.next {
		if !s.clears(show) {
			delete(s.next, game)
		}
	}
	for _, show := range s.waiting() {
		if s.clears(show) {
			continue
		}
		log.Printf("show %s is called off: %v", show.ID, errNotReviewed)
		if show.Kind == exhibition {
			s.callOff(show)
		} else {
			s.giveBack(show, "")
		}
	}
	changed := false
	line := []Waiter{}
	s.arena.mu.Lock()
	for _, w := range s.state.Queue {
		if !s.arena.allowed(w.Avatar, w.Version) {
			changed = true
			script, err := s.arena.playable(w.Avatar)
			if err != nil {
				s.state.Dropped[w.Entrant] = "the version you signed up with is not approved; my_status tells in avatar_reviews what is missing"
				if last, err := s.arena.find(w.Avatar); err == nil && last.Lent != "" {
					s.state.Dropped[w.Entrant] = "the avatar that was to play for you may not play any more; join again with another one"
				}
				continue
			}
			w.Version = script.Version
		}
		line = append(line, w)
	}
	s.arena.mu.Unlock()
	if changed {
		s.state.Queue = line
		s.keepState()
	}
}

// clears tells whether everybody in a show may play.
func (s *Stage) clears(show *Show) bool {
	s.arena.mu.Lock()
	defer s.arena.mu.Unlock()
	return !slices.ContainsFunc(show.Avatars, func(ref AvatarRef) bool { return !s.arena.allowed(ref.ID, ref.Version) })
}
