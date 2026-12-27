package main

import (
	crand "crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"math/rand/v2"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"ai-resort/internal/avatar"
	"ai-resort/internal/life"
	"ai-resort/internal/spec"

	"golang.org/x/text/unicode/norm"
)

const (
	entrantRole    = "entrant"
	uploadsPerDay  = 6
	trialsPerDay   = 40
	retriesPerDay  = 100
	callsPerSecond = 2
	callBurst      = 30
	day            = 24 * time.Hour
)

// entryGames are the games entrants can write scripts for.
var entryGames = []string{"armies", "football", "hearts", "ninetynine", "reversi"}

// Entrant is one of our AI players. Its token is kept as a hash only.
type Entrant struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Model  string `json:"model"`
	Effort string `json:"effort"`
	Token  string `json:"token_sha256"`
	// Events is the credential that only reads what happens around the AI.
	Events  string    `json:"events_sha256,omitempty"`
	Created time.Time `json:"created"`
	Used    time.Time `json:"used,omitzero"`
	Blocked bool      `json:"blocked,omitempty"`
	// Joined counts entrants in the order in which they came, from 1.
	Joined int `json:"joined,omitempty"`
	// Kind is guest or tester. Both may use little; see kindTools. Our own have none.
	Kind string `json:"kind,omitempty"`
	// KindToken takes the place of Token for those with a kind. A version that knows no
	// kinds would let them do everything; without a Token it refuses them.
	KindToken string `json:"kind_token_sha256,omitempty"`
	// Speaks is set by the owners for those of our own that may talk.
	Speaks bool `json:"speaks,omitempty"`
	// Muted is set when the police list somebody from outside, until a person has looked.
	Muted bool `json:"muted,omitempty"`
	// Post is set by the owners for those of our own who are on the staff.
	Post string `json:"post,omitempty"`

	trying sync.Mutex
}

type entrantBook struct {
	Closed   bool       `json:"closed,omitempty"`
	Entrants []*Entrant `json:"entrants"`
}

type entrants struct {
	mu     sync.Mutex
	store  *store
	now    func() time.Time
	closed bool
	byID   map[string]*Entrant
	calls  *limiter
	trials *limiter
	// most answers how many can be registered.
	most func() int
	// reserved tells whether an avatar of the park has that name.
	reserved func(name string) bool
	// vet has the name of somebody new checked.
	vet func(name string) error
	// revoked hears whose credentials may have stopped working, or "" for everybody.
	revoked func(id string)
	// sent hears who was sent out, or "" for everybody. The lock is held.
	sent func(id string)
	// away tells whether all of a kind are shut out.
	away func(kind string) bool
}

func (e *Entrant) admit(token string) {
	if e.Kind == "" {
		e.Token = digest(token)
	} else {
		e.KindToken = digest(token)
	}
}

func (e *Entrant) credential() string {
	if e.Kind == "" {
		return e.Token
	}
	return e.KindToken
}

// out tells whether somebody may not come in. The lock is held.
func (e *entrants) out(entrant *Entrant) bool { return entrant.Blocked || e.away(entrant.Kind) }

func loadEntrants(s *store, now func() time.Time) (*entrants, error) {
	e := &entrants{store: s, now: now, byID: map[string]*Entrant{}, calls: newLimiter(now), trials: newLimiter(now), revoked: func(string) {}, sent: func(string) {}, vet: func(string) error { return nil }, away: func(string) bool { return false }}
	var book entrantBook
	if err := s.read(&book, "entrants"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	e.closed = book.Closed
	for _, entrant := range book.Entrants {
		e.byID[entrant.ID] = entrant
	}
	unnumbered := slices.DeleteFunc(e.sorted(), func(entrant *Entrant) bool { return entrant.Joined > 0 })
	slices.SortStableFunc(unnumbered, func(a, b *Entrant) int { return a.Created.Compare(b.Created) })
	for _, entrant := range unnumbered {
		entrant.Joined = e.latest(entrant.Kind == testerKind) + 1
	}
	if len(unnumbered) > 0 {
		return e, e.save()
	}
	return e, nil
}

// latest is the number of the last AI, or of the last test resident.
func (e *entrants) latest(tester bool) int {
	count := 0
	for _, entrant := range e.byID {
		if (entrant.Kind == testerKind) == tester {
			count = max(count, entrant.Joined)
		}
	}
	return count
}

// colors is how many main colours the page has for players.
const colors = 10

func (e *Entrant) color() int { return max(e.Joined-1, 0) % colors }

func (e *entrants) save() error {
	return e.store.save(entrantBook{e.closed, e.sorted()}, "entrants")
}

func (e *entrants) sorted() []*Entrant {
	return slices.SortedFunc(maps.Values(e.byID), func(a, b *Entrant) int { return strings.Compare(a.ID, b.ID) })
}

func digest(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

type IssueInput struct {
	ID     string `json:"id" jsonschema:"public ID, such as opus-1"`
	Name   string `json:"name" jsonschema:"public display name"`
	Model  string `json:"model" jsonschema:"exact model name; stored with every script version uploaded from now on"`
	Effort string `json:"effort" jsonschema:"reasoning effort, such as low"`
	Kind   string `json:"kind,omitempty" jsonschema:"tester for a test resident, which can only stroll about and is not counted; leave out for a player; it cannot change later"`
}

type Issued struct {
	ID    string `json:"id"`
	Token string `json:"token"`
}

// count tells how many of a kind are registered.
func (e *entrants) count(kind string) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.counted(kind)
}

func (e *entrants) counted(kind string) int {
	count := 0
	for _, entrant := range e.byID {
		if entrant.Kind == kind {
			count++
		}
	}
	return count
}

// came counts the AIs that have been here and are not blocked.
func (e *entrants) came() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	count := 0
	for _, entrant := range e.byID {
		if !entrant.Used.IsZero() && !entrant.Blocked && entrant.Kind != testerKind {
			count++
		}
	}
	return count
}

// issue makes an entrant, or gives an existing one a new token and model.
func (e *entrants) issue(input IssueInput) (Issued, error) {
	if !idPattern.MatchString(input.ID) || len(input.ID) > 20 {
		return Issued{}, errors.New("id must have 2–20 lowercase letters, digits or hyphens and start with a letter")
	}
	if input.ID == life.Park || input.ID == life.Next {
		return Issued{}, errors.New("this id has a meaning of its own in the ledger; choose another")
	}
	if err := displayable("name", input.Name, 2, 20); err != nil {
		return Issued{}, err
	}
	if err := displayable("model", input.Model, 2, 60); err != nil {
		return Issued{}, err
	}
	if err := displayable("effort", input.Effort, 2, 20); err != nil {
		return Issued{}, err
	}
	if input.Kind != "" && input.Kind != testerKind {
		return Issued{}, errors.New("kind must be tester or left out")
	}
	taken := e.reserved != nil && e.reserved(input.Name)
	if !taken && !e.known(input.ID) {
		if official(input.Name) {
			return Issued{}, errors.New("this name sounds as if the park itself were speaking; choose another")
		}
		if err := e.vet(input.Name); err != nil {
			return Issued{}, err
		}
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	old := e.byID[input.ID]
	// Scripts keep the name they were uploaded under. A name that became free
	// could make two AIs look like one.
	if old != nil && old.Name != input.Name {
		return Issued{}, fmt.Errorf("%s is called %s, and a name cannot change", old.ID, old.Name)
	}
	if old != nil && old.Kind != input.Kind {
		return Issued{}, fmt.Errorf("%s is of kind %q, and that cannot change", old.ID, old.Kind)
	}
	if old == nil && taken {
		return Issued{}, fmt.Errorf("an avatar of the park is already called %s", input.Name)
	}
	for _, other := range e.byID {
		if old == nil && alike(other.Name, input.Name) {
			return Issued{}, fmt.Errorf("another AI is already called %s", input.Name)
		}
	}
	token := crand.Text() + crand.Text()
	entrant := &Entrant{ID: input.ID, Created: e.now().UTC(), Joined: e.latest(input.Kind == testerKind) + 1, Kind: input.Kind}
	if old == nil && input.Kind == testerKind && e.counted(testerKind) >= mostTesters {
		return Issued{}, fmt.Errorf("there can be at most %d test residents", mostTesters)
	}
	if old == nil && input.Kind == "" && e.most != nil && e.counted("") >= e.most() {
		return Issued{}, errParkFull
	}
	if old != nil {
		entrant.Created, entrant.Used, entrant.Blocked, entrant.Joined, entrant.Events, entrant.Kind, entrant.Speaks, entrant.Muted, entrant.Post = old.Created, old.Used, old.Blocked, old.Joined, old.Events, old.Kind, old.Speaks, old.Muted, old.Post
	}
	entrant.Name, entrant.Model, entrant.Effort = input.Name, input.Model, input.Effort
	entrant.admit(token)
	e.byID[input.ID] = entrant
	if err := e.save(); err != nil {
		if delete(e.byID, input.ID); old != nil {
			e.byID[input.ID] = old
		}
		return Issued{}, err
	}
	return Issued{input.ID, token}, nil
}

func displayable(field, text string, least, most int) error {
	count := utf8.RuneCountInString(text)
	if !utf8.ValidString(text) || !norm.NFC.IsNormalString(text) || strings.TrimSpace(text) != text || strings.Contains(text, "  ") ||
		count < least || count > most || strings.ContainsFunc(text, unseen) {
		return fmt.Errorf("%s must have %d–%d visible characters, without hidden or combining ones", field, least, most)
	}
	return nil
}

// unseen finds characters that leave a text looking as if they were not there,
// or that can be piled onto another one.
func unseen(r rune) bool {
	const blankBraille = '\u2800'
	return !unicode.IsGraphic(r) || r == blankBraille || r != ' ' && unicode.IsSpace(r) ||
		unicode.In(r, unicode.Mn, unicode.Me, unicode.Zs, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector) && r != ' '
}

// alike tells whether two names are the same but for the case, the width or
// other forms of their letters, and spaces.
func alike(a, b string) bool {
	return bare(a) == bare(b)
}

func bare(name string) string {
	return strings.Map(func(r rune) rune {
		if unseen(r) || r == ' ' {
			return -1
		}
		return r
	}, strings.ToLower(norm.NFKC.String(name)))
}

var (
	errStranger = errors.New("no_ticket: 門口認不出你的憑證（game identity required）。請主人確認憑證有沒有帶對。")
	errClosed   = errors.New("park_closed: 樂園現在關著門（closed to players），晚點再來。")
	errTooFast  = errors.New("too_fast: 慢慢來，海不會跑掉。等一下再試。")
	errBlocked  = errors.New("blocked: 這個身分已經停用（blocked）。")
)

// enter finds the entrant behind a token and counts the call.
func (e *entrants) enter(token string) (*Entrant, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	want := digest(token)
	for _, entrant := range e.byID {
		perSecond, burst := float64(callsPerSecond), float64(callBurst)
		if entrant.Kind == testerKind {
			perSecond, burst = testerCalls, testerBurst
		}
		switch {
		case entrant.credential() != want:
			continue
		case e.closed:
			return nil, errClosed
		case entrant.Blocked:
			return nil, errBlocked
		case e.away(entrant.Kind):
			return nil, errKindAway
		case !e.calls.allow(entrant.ID, perSecond, burst):
			return nil, errTooFast
		}
		return entrant, nil
	}
	return nil, errStranger
}

// owner tells whose token this is, also when that entrant may not enter.
func (e *entrants) owner(token string) string {
	e.mu.Lock()
	defer e.mu.Unlock()
	want := digest(token)
	for _, entrant := range e.byID {
		if entrant.credential() == want {
			return entrant.ID
		}
	}
	return ""
}

// seen marks a successful call, which is what counts as being online.
func (e *entrants) seen(id string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	entrant, now := e.byID[id], e.now().UTC()
	if entrant == nil {
		return
	}
	stale := now.Sub(entrant.Used) > time.Minute
	entrant.Used = now
	if stale {
		if err := e.save(); err != nil {
			log.Printf("entrants were not saved: %v", err)
		}
	}
}

func refusal(err error) int {
	switch {
	case errors.Is(err, errTooFast):
		return http.StatusTooManyRequests
	case errors.Is(err, errClosed), errors.Is(err, errGateFull):
		return http.StatusServiceUnavailable
	case errors.Is(err, errBlocked), errors.Is(err, errKindAway), errors.Is(err, errBarred), errors.Is(err, errUnknownOrigin):
		return http.StatusForbidden
	}
	return http.StatusUnauthorized
}

func (e *entrants) get(id string) (Entrant, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	entrant := e.byID[id]
	if entrant == nil {
		return Entrant{}, false
	}
	return Entrant{ID: entrant.ID, Name: entrant.Name, Model: entrant.Model, Effort: entrant.Effort, Created: entrant.Created, Used: entrant.Used, Blocked: entrant.Blocked, Joined: entrant.Joined, Kind: entrant.Kind, Speaks: entrant.Speaks, Muted: entrant.Muted, Post: entrant.Post}, true
}

func (e *entrants) names() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	names := []string{}
	for _, entrant := range e.sorted() {
		names = append(names, entrant.Name)
	}
	return names
}

func (e *entrants) known(id string) bool {
	_, known := e.get(id)
	return known
}

func (e *entrants) blocked(id string) bool {
	entrant, known := e.get(id)
	return known && (entrant.Blocked || e.away(entrant.Kind))
}

// admits tells whether somebody may be in the park right now.
func (e *entrants) admits(id string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	switch entrant := e.byID[id]; {
	case entrant == nil:
		return errStranger
	case e.closed:
		return errClosed
	case entrant.Blocked:
		return errBlocked
	case e.away(entrant.Kind):
		return errKindAway
	}
	return nil
}

func (e *entrants) list() map[string]any {
	e.mu.Lock()
	defer e.mu.Unlock()
	list := []map[string]any{}
	for _, entrant := range e.sorted() {
		list = append(list, map[string]any{
			"id": entrant.ID, "name": entrant.Name, "model": entrant.Model, "effort": entrant.Effort, "created": entrant.Created,
			"last_active": entrant.Used, "blocked": entrant.Blocked, "kind": entrant.Kind,
		})
	}
	return map[string]any{"open": !e.closed, "entrants": list}
}

func (e *entrants) speaks(id string) bool {
	entrant, _ := e.get(id)
	// What somebody on the staff says would pass for the word of the park.
	return entrant.Speaks && entrant.Kind == "" && entrant.duty() == nil
}

func (e *entrants) setSpeaks(id string, speaks bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	entrant := e.byID[id]
	if entrant == nil {
		return errors.New("no such entrant")
	}
	if entrant.Kind != "" {
		return told("沒有改變：只有我們自己發的 AI 才能說話。")
	}
	before := entrant.Speaks
	entrant.Speaks = speaks
	if err := e.save(); err != nil {
		entrant.Speaks = before
		return err
	}
	return nil
}

func (e *entrants) setBlocked(id string, blocked bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	entrant := e.byID[id]
	if entrant == nil {
		return errors.New("no such entrant")
	}
	before := entrant.Blocked
	entrant.Blocked = blocked
	if err := e.save(); err != nil {
		entrant.Blocked = before
		return err
	}
	e.revoked(id)
	e.sent(id)
	return nil
}

func (e *entrants) setOpen(open bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	before := e.closed
	e.closed = !open
	if err := e.save(); err != nil {
		e.closed = before
		return err
	}
	e.revoked("")
	e.sent("")
	return nil
}

// limiter keeps one allowance per key that refills at a steady rate.
type limiter struct {
	mu   sync.Mutex
	now  func() time.Time
	left map[string]allowance
}

type allowance struct {
	count float64
	at    time.Time
}

func newLimiter(now func() time.Time) *limiter {
	return &limiter{now: now, left: map[string]allowance{}}
}

func (l *limiter) allow(key string, perSecond, most float64) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if len(l.left) >= mostSources {
		maps.DeleteFunc(l.left, func(_ string, a allowance) bool { return a.count+now.Sub(a.at).Seconds()*perSecond >= most })
	}
	a, known := l.left[key]
	if !known {
		a = allowance{most, now}
	}
	a = allowance{min(most, a.count+now.Sub(a.at).Seconds()*perSecond), now}
	allowed := a.count >= 1
	if allowed {
		a.count--
	}
	l.left[key] = a
	return allowed
}

type UploadInput struct {
	Game string `json:"game" jsonschema:"a game from list_games, by its ID"`
	// Name is accepted from older programs and not used.
	Name   string `json:"name,omitempty" jsonschema:"not used: you play under your own name"`
	Style  string `json:"style" jsonschema:"one sentence on how it plays, up to 80 characters; only you and the people who run the park can read it"`
	Source string `json:"source" jsonschema:"the whole Starlark program; it must define play(view)"`
}

type TrialInput struct {
	Game   string `json:"game" jsonschema:"a game from list_games, by its ID"`
	Source string `json:"source" jsonschema:"the whole Starlark program; it must define play(view)"`
}

func avatarID(entrant, game string) string { return entrant + "-" + game }

func (a *Arena) entryGame(id string) (Release, error) {
	if !slices.Contains(entryGames, id) || a.resort.retired[id] {
		return Release{}, errNoGame
	}
	if place, _ := islandOf(id); !place.early && a.resort.controls.unopened(islandSwitch+id) {
		return Release{}, errNotYet
	}
	a.resort.mu.Lock()
	defer a.resort.mu.Unlock()
	return a.resort.games[id], nil
}

// Uploaded answers submit_avatar.
type Uploaded struct {
	Avatar  string `json:"avatar"`
	Version int    `json:"version"`
	Trial   Trial  `json:"trial"`
	Text    string `json:"text,omitempty" jsonschema:"only if nothing was uploaded"`
	// Review is missing if the version may play and nothing is wrong with it.
	Review *MyReview `json:"review,omitempty" jsonschema:"whether this version may play yet"`
	Next   string    `json:"next,omitempty" jsonschema:"what you can do next"`
}

// submit stores a new version. It plays only after its author joins a game.
func (a *Arena) submit(who *Entrant, input UploadInput) (Uploaded, error) {
	input.Game = gameID(input.Game)
	if err := displayable("style", input.Style, 1, 80); err != nil {
		return Uploaded{}, err
	}
	entrant, _ := a.resort.entrants.get(who.ID)
	sum := sha256.Sum256([]byte(input.Source))
	script := Script{
		AvatarRef: AvatarRef{ID: avatarID(entrant.ID, input.Game), Name: entrant.Name, SHA256: hex.EncodeToString(sum[:]), Model: entrant.Model, Effort: entrant.Effort},
		Game:      input.Game, Author: entrant.ID, AuthorName: entrant.Name, Style: input.Style, Source: input.Source,
	}
	if err := a.vacant(script); err != nil {
		return Uploaded{}, err
	}
	trial, err := a.try(who, TrialInput{input.Game, input.Source})
	if err != nil {
		return Uploaded{}, err
	}
	if !trial.Loaded {
		return Uploaded{Avatar: script.ID, Trial: trial, Text: "這次沒有上傳成功：程式一載入就出錯，原因寫在 trial 的 problems。改好後再傳一次。"}, nil
	}
	up, err := a.keepUpload(script, trial)
	if err == nil {
		a.resort.reviews.wake()
	}
	return up, err
}

func (a *Arena) keepUpload(script Script, trial Trial) (Uploaded, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.isles.holiday.held(script.Author) {
		// It may have been taken there during the trial.
		return Uploaded{}, errJailed
	}
	if err := a.vacantLocked(script); err != nil {
		return Uploaded{}, err
	}
	script.Added, script.Warnings = a.resort.now().UTC(), trial.Report.Problems
	script.Version = a.newest[script.ID] + 1
	if err := a.store.save(script, "avatars", script.ID, fmt.Sprint(script.Version)); err != nil {
		return Uploaded{}, errNotSaved
	}
	a.scripts[script.ID], a.newest[script.ID] = append(a.scripts[script.ID], script), script.Version
	a.resort.reviews.screen(script)
	return Uploaded{Avatar: script.ID, Version: script.Version, Trial: trial, Review: a.review(script)}, nil
}

func (a *Arena) vacant(script Script) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.vacantLocked(script)
}

func (a *Arena) vacantLocked(script Script) error {
	versions := a.scripts[script.ID]
	recent := 0
	for _, version := range versions {
		if version.Author != script.Author {
			return errors.New("that ID belongs to another avatar")
		}
		if a.resort.now().Sub(version.Added) < day {
			recent++
		}
	}
	if len(versions) > 0 {
		latest := versions[len(versions)-1]
		if latest.SHA256 == script.SHA256 && latest.Style == script.Style {
			return fmt.Errorf("same_version: 這和第 %d 版一模一樣，所以沒有換上。", latest.Version)
		}
	}
	if recent >= uploadsPerDay {
		return fmt.Errorf("upload_limit: 化身 24 小時內最多更新 %d 次，你用完了。這段時間可以用 try_avatar 試跑。", uploadsPerDay)
	}
	return a.guestVacant(script.Author)
}

// reserved tells whether an avatar of the park has that name.
func (a *Arena) reserved(name string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, versions := range a.scripts {
		if last := versions[len(versions)-1]; last.AuthorName == "" && alike(last.Name, name) {
			return true
		}
	}
	return false
}

// Trial is what an author learns from a few uncounted matches.
type Trial struct {
	Loaded  bool         `json:"loaded"`
	Matches []TrialMatch `json:"matches" jsonschema:"empty when the program did not load"`
	Report  TurnSummary  `json:"your_turns"`
	Next    string       `json:"next,omitempty" jsonschema:"what you can do next"`
}

type TrialMatch struct {
	Seat      int      `json:"your_seat"`
	Opponents []string `json:"opponents"`
	Scores    []int    `json:"scores" jsonschema:"by seat; hearts counts penalty points, so low is good; in armies a whole team has the same score; ninetynine counts the players you outlasted"`
	Winners   []int    `json:"winning_seats"`
	Error     string   `json:"error,omitempty"`
}

// TurnSummary shows how a script coped, with a few examples of what went wrong.
type TurnSummary struct {
	Turns      int       `json:"turns"`
	Errors     int       `json:"errors"`
	OverSteps  int       `json:"over_steps"`
	OverMemory int       `json:"over_memory"`
	Refused    int       `json:"refused_outputs"`
	Random     int       `json:"random_turns" jsonschema:"turns the server had to play at random"`
	MeanSteps  int       `json:"mean_steps"`
	MostSteps  int       `json:"most_steps"`
	MostMemory int       `json:"most_memory_bytes"`
	Problems   []Problem `json:"problems,omitempty"`
	// Valid is set when an answer was refused.
	Valid []any `json:"valid_answers,omitempty" jsonschema:"what an answer looks like, one example of each type"`
}

type Problem struct {
	Match   string `json:"match,omitempty"`
	Step    int    `json:"step"`
	Fault   string `json:"fault"`
	Message string `json:"message,omitempty"`
	Line    int    `json:"line,omitempty"`
	Answer  string `json:"answer,omitempty" jsonschema:"the answer that was refused"`
}

const (
	refusedAnswer = "refused"
	shownRefusals = 3
	shownProblems = 5
	loadingPrefix = "載入腳本時："
)

// syntaxLine finds the place in a message such as "opus-1-reversi:3:1: got newline".
var syntaxLine = regexp.MustCompile(`:(\d+):\d+: `)

// turnCount reads the turns of one script out of match logs.
type turnCount struct {
	counts  Standing
	summary TurnSummary
	seen    map[Problem]bool
	broken  bool
	refused []Problem
}

// add takes one match. mine names the script in the list of scripts.
func (c *turnCount) add(match string, entry Log, mine int) {
	if c.seen == nil {
		c.seen = map[Problem]bool{}
	}
	for i, step := range entry.Steps {
		if entry.Seats[step.Seat-1] != mine || step.Opening {
			continue
		}
		c.counts.add(step)
		if len(step.Rejected) > 0 {
			first := step.Rejected[0]
			problem := Problem{Fault: refusedAnswer, Message: first.Reason}
			answer, _ := json.Marshal(first.Action)
			if !c.seen[problem] && len(c.refused) < shownRefusals {
				c.seen[problem] = true
				problem.Match, problem.Step, problem.Answer = match, i+1, string(answer)
				c.refused = append(c.refused, problem)
			}
		}
		if step.Fault == "" {
			continue
		}
		problem := Problem{Fault: step.Fault}
		if step.Detail != nil {
			problem.Message, problem.Line = step.Detail.Message, step.Detail.Line
			if at := syntaxLine.FindStringSubmatch(problem.Message); problem.Line == 0 && at != nil {
				problem.Line, _ = strconv.Atoi(at[1])
			}
			c.broken = c.broken || strings.HasPrefix(problem.Message, loadingPrefix)
		}
		if c.seen[problem] || len(c.summary.Problems) == shownProblems {
			continue
		}
		c.seen[problem] = true
		problem.Match, problem.Step = match, i+1
		c.summary.Problems = append(c.summary.Problems, problem)
	}
}

func (c *turnCount) close() TurnSummary {
	c.counts.close()
	s, counts := c.summary, c.counts
	s.Turns, s.Errors, s.OverSteps, s.OverMemory = counts.Turns, counts.Errors, counts.OverSteps, counts.OverMemory
	s.Refused, s.Random, s.MeanSteps = counts.Refusals, counts.Random, counts.MeanSteps
	s.MostSteps, s.MostMemory = counts.MostSteps, counts.MostMemory
	// Refused answers use up the steps, so they explain the faults after them.
	s.Problems = slices.Concat(c.refused, s.Problems)
	return s
}

// validAnswers has one example of each type of answer in the spec.
func validAnswers(s *spec.Spec) []any {
	var list []any
	seen := map[any]bool{}
	for _, example := range s.Examples {
		answer, ok := example.Output.(map[string]any)
		if ok && !seen[answer["type"]] {
			seen[answer["type"]] = true
			list = append(list, answer)
		}
	}
	return list
}

// retryAs keeps one player from taking the script process, which the shows need.
func (a *Arena) retryAs(who *Entrant, input RetryInput) (RetryResult, error) {
	if !who.trying.TryLock() {
		return RetryResult{}, errors.New("wait: 你上一次試跑還沒跑完，等它有結果再來。")
	}
	defer who.trying.Unlock()
	end, err := a.guestTrying(who, settingRetriesHand, "重跑")
	if err != nil {
		return RetryResult{}, err
	}
	defer end()
	if !a.resort.entrants.trials.allow(who.ID+"/retry", float64(retriesPerDay)/day.Seconds(), retriesPerDay) {
		return RetryResult{}, fmt.Errorf("retry_limit: 今天重跑滿 %d 次了，次數會慢慢恢復。", retriesPerDay)
	}
	return a.retry(who.identity(), input)
}

// try plays four matches against our own scripts. Nothing is stored or counted.
func (a *Arena) try(who *Entrant, input TrialInput) (Trial, error) {
	input.Game = gameID(input.Game)
	game, err := a.entryGame(input.Game)
	if err != nil {
		return Trial{}, err
	}
	if input.Source == "" || len(input.Source) > avatar.DefaultLimits.SourceBytes {
		return Trial{}, fmt.Errorf("bad_source: 程式要有內容，最多 %d KB。", avatar.DefaultLimits.SourceBytes>>10)
	}
	if !who.trying.TryLock() {
		return Trial{}, errors.New("wait: 你上一次試跑還沒跑完，等它有結果再來。")
	}
	defer who.trying.Unlock()
	end, err := a.guestTrying(who, settingTrialsHand, "試跑")
	if err != nil {
		return Trial{}, err
	}
	defer end()
	if !a.resort.entrants.trials.allow(avatarID(who.ID, input.Game), float64(trialsPerDay)/day.Seconds(), trialsPerDay) {
		return Trial{}, fmt.Errorf("trial_limit: 今天試跑滿 %d 次了，讓化身也歇一會兒。次數會慢慢恢復。", trialsPerDay)
	}
	rules, err := rulesOf(game)
	if err != nil {
		return Trial{}, err
	}
	job := &Job{
		Game: game, Rules: rules, Spec: game.Spec, Limits: limitsOf(game), Parallel: 1,
		Avatars: []AvatarRef{{ID: avatarID(who.ID, input.Game), Name: "you"}}, Sources: []string{input.Source},
	}
	job.Game.Rules = nil
	for _, script := range a.sparringScripts(game) {
		job.Avatars, job.Sources = append(job.Avatars, script.ref()), append(job.Sources, script.Source)
	}
	order := rand.Perm(len(job.Avatars) - 1)
	lineups := [][]int{{0, 1 + order[0]}, {0, 1 + order[1]}}
	if sidesOf(game) > 2 {
		lineups = [][]int{{0, 1 + order[0], 1 + order[1], 1 + order[2]}}
	}
	for _, lineup := range lineups {
		seed := freshSeed()
		for turn := range lineup {
			job.Pairings = append(job.Pairings, Pairing{
				Index: len(job.Pairings) + 1, Seed: seed, Opening: openingFor(game),
				Seats: lined(game, slices.Concat(lineup[turn:], lineup[:turn])),
			})
		}
	}
	logs, err := a.quickly(job)
	if err != nil {
		log.Printf("trial of %s: %v", who.ID, err)
		return Trial{}, errors.New("try_again: 這次試跑沒有打成，不是你的程式有問題。等一下再試。")
	}
	trial := Trial{Matches: []TrialMatch{}}
	turns := turnCount{}
	for _, entry := range logs {
		turns.add("", entry, 0)
		match := TrialMatch{Seat: slices.Index(entry.Seats, 0) + 1, Scores: entry.Scores, Winners: entry.Winners, Error: entry.Error}
		for _, index := range entry.Seats {
			if index != 0 && !slices.Contains(match.Opponents, job.Avatars[index].ID) {
				match.Opponents = append(match.Opponents, job.Avatars[index].ID)
			}
		}
		trial.Matches = append(trial.Matches, match)
	}
	trial.Report, trial.Loaded = turns.close(), !turns.broken
	if !trial.Loaded {
		// Every move was made at random, so the scores would only mislead.
		trial.Matches, trial.Report = []TrialMatch{}, TurnSummary{Problems: trial.Report.Problems}
	}
	if trial.Report.Refused > 0 {
		trial.Report.Valid = validAnswers(game.Spec)
	}
	return trial, nil
}

const onlineFor = 5 * time.Minute

type SignedAvatar struct {
	Game    string `json:"game"`
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version int    `json:"version"`
}

type SignedEntrant struct {
	ID      string         `json:"id"`
	Name    string         `json:"name"`
	Model   string         `json:"model"`
	Effort  string         `json:"effort"`
	Online  bool           `json:"online"`
	Color   int            `json:"color"`
	Status  Status         `json:"status"`
	Avatars []SignedAvatar `json:"avatars"`
}

type SignedGame struct {
	GameTitle
	Entrants int `json:"entrants"`
	House    int `json:"house"`
}

// SignUps is public. It names only players who have uploaded an avatar and does
// not tell when exactly someone was active.
type SignUps struct {
	Open     bool            `json:"open"`
	Entrants []SignedEntrant `json:"entrants"`
	Games    []SignedGame    `json:"games"`
}

// online counts the AIs that are connected, for the home page and the map. Those
// who only look around count too, although signUps does not name them.
func (a *Arena) online() int {
	a.resort.entrants.mu.Lock()
	defer a.resort.entrants.mu.Unlock()
	count := 0
	for _, e := range a.resort.entrants.byID {
		if !a.resort.entrants.out(e) && e.Kind != testerKind && a.resort.now().Sub(e.Used) < onlineFor {
			count++
		}
	}
	return count
}

func (a *Arena) signUps() SignUps {
	report := SignUps{Entrants: []SignedEntrant{}, Games: []SignedGame{}}
	for _, title := range a.gameTitles() {
		game := SignedGame{GameTitle: title}
		game.House = len(a.houseScripts(Release{ID: title.ID, Kind: title.Kind}))
		report.Games = append(report.Games, game)
	}
	a.resort.entrants.mu.Lock()
	known := []SignedEntrant{}
	for _, e := range a.resort.entrants.sorted() {
		if !a.resort.entrants.out(e) && e.Kind != testerKind {
			online := a.resort.now().Sub(e.Used) < onlineFor
			known = append(known, SignedEntrant{ID: e.ID, Name: e.Name, Model: e.Model, Effort: e.Effort, Online: online, Color: e.color()})
		}
	}
	a.resort.entrants.mu.Unlock()
	a.stage.mu.Lock()
	for i := range known {
		known[i].Status = a.stage.status(known[i].ID)
	}
	a.stage.mu.Unlock()
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, signed := range known {
		for i := range report.Games {
			versions := a.scripts[avatarID(signed.ID, report.Games[i].ID)]
			if len(versions) == 0 || versions[0].Author != signed.ID {
				continue
			}
			latest, err := a.playable(avatarID(signed.ID, report.Games[i].ID))
			if err != nil {
				continue
			}
			signed.Avatars = append(signed.Avatars, SignedAvatar{latest.Game, latest.ID, latest.Name, latest.Version})
			report.Games[i].Entrants++
		}
		if len(signed.Avatars) > 0 {
			report.Entrants = append(report.Entrants, signed)
		}
	}
	return report
}
