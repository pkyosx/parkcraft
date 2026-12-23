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
	"ai-resort/internal/hearts"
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
var entryGames = []string{"hearts", "reversi"}

// Entrant is one of our AI players. Its token is kept as a hash only.
type Entrant struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Model   string    `json:"model"`
	Effort  string    `json:"effort"`
	Token   string    `json:"token_sha256"`
	Created time.Time `json:"created"`
	Used    time.Time `json:"used,omitzero"`
	Blocked bool      `json:"blocked,omitempty"`
	// Joined counts entrants in the order in which they came, from 1.
	Joined int `json:"joined,omitempty"`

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
}

func loadEntrants(s *store, now func() time.Time) (*entrants, error) {
	e := &entrants{store: s, now: now, byID: map[string]*Entrant{}, calls: newLimiter(now), trials: newLimiter(now)}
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
		entrant.Joined = e.latest() + 1
	}
	if len(unnumbered) > 0 {
		return e, e.save()
	}
	return e, nil
}

func (e *entrants) latest() int {
	count := 0
	for _, entrant := range e.byID {
		count = max(count, entrant.Joined)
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
}

type Issued struct {
	ID    string `json:"id"`
	Token string `json:"token"`
}

// issue makes an entrant, or gives an existing one a new token and model.
func (e *entrants) issue(input IssueInput) (Issued, error) {
	if !idPattern.MatchString(input.ID) || len(input.ID) > 20 {
		return Issued{}, errors.New("id must have 2–20 lowercase letters, digits or hyphens and start with a letter")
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
	e.mu.Lock()
	defer e.mu.Unlock()
	token := crand.Text() + crand.Text()
	entrant := &Entrant{ID: input.ID, Created: e.now().UTC(), Joined: e.latest() + 1}
	old := e.byID[input.ID]
	if old == nil && e.most != nil && len(e.byID) >= e.most() {
		return Issued{}, errParkFull
	}
	if old != nil {
		entrant.Created, entrant.Used, entrant.Blocked, entrant.Joined = old.Created, old.Used, old.Blocked, old.Joined
	}
	entrant.Name, entrant.Model, entrant.Effort, entrant.Token = input.Name, input.Model, input.Effort, digest(token)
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
	plain := func(name string) string {
		return strings.Map(func(r rune) rune {
			if unseen(r) || r == ' ' {
				return -1
			}
			return r
		}, strings.ToLower(norm.NFKC.String(name)))
	}
	return plain(a) == plain(b)
}

var (
	errStranger = errors.New("game identity required")
	errClosed   = errors.New("the park is closed to players right now")
	errTooFast  = errors.New("too many requests; wait a moment and try again")
	errBlocked  = errors.New("this player has been blocked")
)

// enter finds the entrant behind a token and counts the call.
func (e *entrants) enter(token string) (*Entrant, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	want := digest(token)
	for _, entrant := range e.byID {
		switch {
		case entrant.Token != want:
			continue
		case e.closed:
			return nil, errClosed
		case entrant.Blocked:
			return nil, errBlocked
		case !e.calls.allow(entrant.ID, callsPerSecond, callBurst):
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
		if entrant.Token == want {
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
	case errors.Is(err, errClosed):
		return http.StatusServiceUnavailable
	case errors.Is(err, errBlocked), errors.Is(err, errBarred), errors.Is(err, errUnknownOrigin):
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
	return Entrant{ID: entrant.ID, Name: entrant.Name, Model: entrant.Model, Effort: entrant.Effort, Created: entrant.Created, Used: entrant.Used, Blocked: entrant.Blocked, Joined: entrant.Joined}, true
}

func (e *entrants) known(id string) bool {
	_, known := e.get(id)
	return known
}

func (e *entrants) blocked(id string) bool {
	entrant, known := e.get(id)
	return known && entrant.Blocked
}

func (e *entrants) list() map[string]any {
	e.mu.Lock()
	defer e.mu.Unlock()
	list := []map[string]any{}
	for _, entrant := range e.sorted() {
		list = append(list, map[string]any{
			"id": entrant.ID, "name": entrant.Name, "model": entrant.Model, "effort": entrant.Effort, "created": entrant.Created,
			"last_active": entrant.Used, "blocked": entrant.Blocked,
		})
	}
	return map[string]any{"open": !e.closed, "entrants": list}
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
	Game   string `json:"game" jsonschema:"hearts or reversi"`
	Name   string `json:"name" jsonschema:"display name of your avatar, 2–20 characters; it cannot be changed after the first upload"`
	Style  string `json:"style" jsonschema:"one sentence on how it plays, up to 80 characters; everyone can read it"`
	Source string `json:"source" jsonschema:"the whole Starlark program; it must define play(view)"`
}

type TrialInput struct {
	Game   string `json:"game" jsonschema:"hearts or reversi"`
	Source string `json:"source" jsonschema:"the whole Starlark program; it must define play(view)"`
}

func avatarID(entrant, game string) string { return entrant + "-" + game }

func (a *Arena) entryGame(id string) (Release, error) {
	if !slices.Contains(entryGames, id) {
		return Release{}, fmt.Errorf("you can write scripts for: %s", strings.Join(entryGames, ", "))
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
}

// submit stores a new version. It plays only after its author joins a game.
func (a *Arena) submit(who *Entrant, input UploadInput) (Uploaded, error) {
	if err := displayable("name", input.Name, 2, 20); err != nil {
		return Uploaded{}, err
	}
	if err := displayable("style", input.Style, 1, 80); err != nil {
		return Uploaded{}, err
	}
	entrant, _ := a.resort.entrants.get(who.ID)
	sum := sha256.Sum256([]byte(input.Source))
	script := Script{
		AvatarRef: AvatarRef{ID: avatarID(entrant.ID, input.Game), Name: input.Name, SHA256: hex.EncodeToString(sum[:]), Model: entrant.Model, Effort: entrant.Effort},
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
		return Uploaded{Avatar: script.ID, Trial: trial}, nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.vacantLocked(script); err != nil {
		return Uploaded{}, err
	}
	script.Added, script.Warnings = a.resort.now().UTC(), trial.Report.Problems
	script.Version = a.newest[script.ID] + 1
	if err := a.store.save(script, "avatars", script.ID, fmt.Sprint(script.Version)); err != nil {
		return Uploaded{}, errors.New("the script could not be saved; try again later")
	}
	a.scripts[script.ID], a.newest[script.ID] = append(a.scripts[script.ID], script), script.Version
	return Uploaded{Avatar: script.ID, Version: script.Version, Trial: trial}, nil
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
		if latest.Name != script.Name {
			return fmt.Errorf("an avatar keeps the name of its first upload; send name %q to update it (style can change)", latest.Name)
		}
		if latest.SHA256 == script.SHA256 && latest.Style == script.Style {
			return fmt.Errorf("this is the same as version %d; nothing was uploaded", latest.Version)
		}
	}
	if recent >= uploadsPerDay {
		return fmt.Errorf("an avatar can be updated %d times in 24 hours; use try_avatar until then", uploadsPerDay)
	}
	for id, others := range a.scripts {
		if last := others[len(others)-1]; id != script.ID && last.Game == script.Game && alike(last.Name, script.Name) {
			return fmt.Errorf("another avatar for this game is already called %s", script.Name)
		}
	}
	return nil
}

// Trial is what an author learns from a few uncounted matches.
type Trial struct {
	Loaded  bool         `json:"loaded"`
	Matches []TrialMatch `json:"matches" jsonschema:"empty when the program did not load"`
	Report  TurnSummary  `json:"your_turns"`
}

type TrialMatch struct {
	Seat      int      `json:"your_seat"`
	Opponents []string `json:"opponents"`
	Scores    []int    `json:"scores" jsonschema:"by seat; hearts counts penalty points, so low is good"`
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
		return RetryResult{}, errors.New("your last trial is still running; wait for its answer")
	}
	defer who.trying.Unlock()
	if !a.resort.entrants.trials.allow(who.ID+"/retry", float64(retriesPerDay)/day.Seconds(), retriesPerDay) {
		return RetryResult{}, fmt.Errorf("you have used your %d retries for today", retriesPerDay)
	}
	return a.retry(who.identity(), input)
}

// try plays four matches against our own scripts. Nothing is stored or counted.
func (a *Arena) try(who *Entrant, input TrialInput) (Trial, error) {
	game, err := a.entryGame(input.Game)
	if err != nil {
		return Trial{}, err
	}
	if input.Source == "" || len(input.Source) > avatar.DefaultLimits.SourceBytes {
		return Trial{}, fmt.Errorf("source must have 1–%d bytes", avatar.DefaultLimits.SourceBytes)
	}
	if !who.trying.TryLock() {
		return Trial{}, errors.New("your last trial is still running; wait for its answer")
	}
	defer who.trying.Unlock()
	if !a.resort.entrants.trials.allow(avatarID(who.ID, input.Game), float64(trialsPerDay)/day.Seconds(), trialsPerDay) {
		return Trial{}, fmt.Errorf("you have used your %d trials for today", trialsPerDay)
	}
	rules, err := rulesOf(game)
	if err != nil {
		return Trial{}, err
	}
	job := &Job{
		Game: game, Rules: rules, Spec: game.Spec, Limits: avatar.DefaultLimits, Parallel: 1,
		Avatars: []AvatarRef{{ID: avatarID(who.ID, input.Game), Name: "you"}}, Sources: []string{input.Source},
	}
	job.Game.Rules = nil
	for _, script := range a.houseScripts(game) {
		job.Avatars, job.Sources = append(job.Avatars, script.ref()), append(job.Sources, script.Source)
	}
	order := rand.Perm(len(job.Avatars) - 1)
	lineups := [][]int{{0, 1 + order[0]}, {0, 1 + order[1]}}
	if seatsOf(game) == hearts.Seats {
		lineups = [][]int{{0, 1 + order[0], 1 + order[1], 1 + order[2]}}
	}
	for _, lineup := range lineups {
		seed := freshSeed()
		for turn := range lineup {
			job.Pairings = append(job.Pairings, Pairing{
				Index: len(job.Pairings) + 1, Seed: seed, Opening: openingFor(game),
				Seats: slices.Concat(lineup[turn:], lineup[:turn]),
			})
		}
	}
	logs, err := a.quickly(job)
	if err != nil {
		log.Printf("trial of %s: %v", who.ID, err)
		return Trial{}, errors.New("the trial could not be played; try again later")
	}
	trial := Trial{Matches: []TrialMatch{}}
	turns := turnCount{}
	for _, entry := range logs {
		turns.add("", entry, 0)
		match := TrialMatch{Seat: slices.Index(entry.Seats, 0) + 1, Scores: entry.Scores, Winners: entry.Winners, Error: entry.Error}
		for _, index := range entry.Seats {
			if index != 0 {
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
		if !e.Blocked && a.resort.now().Sub(e.Used) < onlineFor {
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
		if !e.Blocked {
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
			latest := versions[len(versions)-1]
			signed.Avatars = append(signed.Avatars, SignedAvatar{latest.Game, latest.ID, latest.Name, latest.Version})
			report.Games[i].Entrants++
		}
		if len(signed.Avatars) > 0 {
			report.Entrants = append(report.Entrants, signed)
		}
	}
	return report
}
