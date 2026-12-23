package main

import (
	"bufio"
	"crypto/hmac"
	crand "crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"ai-resort/internal/avatar"
	"ai-resort/internal/spec"
)

// AvatarRef pins the exact script a match used.
type AvatarRef struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version int    `json:"version"`
	SHA256  string `json:"sha256"`
	// What follows is kept with every version, because an author may change models.
	Author AuthorRef `json:"author,omitzero"`
	Model  string    `json:"model,omitempty"`
	Effort string    `json:"effort,omitempty"`
	House  bool      `json:"house,omitempty"`
}

type Pairing struct {
	Index   int    `json:"index"`
	Seats   []int  `json:"seats"`
	Seed    string `json:"seed"`
	Opening int    `json:"opening"`
}

// Job is everything a worker process needs. It never sees credentials or files.
type Job struct {
	Game     Release         `json:"game"`
	Rules    json.RawMessage `json:"rules"`
	Spec     *spec.Spec      `json:"spec"`
	Limits   avatar.Limits   `json:"limits"`
	Avatars  []AvatarRef     `json:"avatars"`
	Sources  []string        `json:"sources"`
	Pairings []Pairing       `json:"pairings"`
	Parallel int             `json:"parallel"`
	Retry    *Retry          `json:"retry,omitempty"`
}

// Retry asks for one recorded turn to be decided again by another script.
type Retry struct {
	Log    Log `json:"log"`
	Step   int `json:"step"`
	Avatar int `json:"avatar"`
}

type Step struct {
	Seat   int `json:"seat"`
	Action any `json:"action"`
	Turn
}

// Log is enough to rebuild a match without running any script again.
type Log struct {
	Pairing
	Steps   []Step `json:"steps"`
	Scores  []int  `json:"scores"`
	Winners []int  `json:"winners"`
	// Error is set when the match was abandoned. It has no result then.
	Error string `json:"error,omitempty"`
	Hash  string `json:"hash"`
}

// derive is one-way: a value handed to a script says nothing about the seed or
// about values derived under another label, such as the deal.
func derive(seed, label string, parts ...int) [32]byte {
	h := hmac.New(sha256.New, []byte(seed))
	h.Write([]byte(label))
	for _, part := range parts {
		_ = binary.Write(h, binary.BigEndian, int64(part))
	}
	return [32]byte(h.Sum(nil))
}

func generator(seed, label string, parts ...int) *rand.Rand {
	return rand.New(rand.NewChaCha8(derive(seed, label, parts...)))
}

// turnSeed is the number a script receives as view["seed"].
func turnSeed(seed string, seat, number int) int {
	value := derive(seed, "turn", seat, number)
	return int(binary.BigEndian.Uint32(value[:]) >> 1)
}

// freshSeed is long enough that nobody can try every seed against what a script saw.
func freshSeed() string {
	var value [32]byte
	_, _ = crand.Read(value[:])
	return hex.EncodeToString(value[:])
}

type loaded struct {
	avatar  *avatar.Avatar
	failure *avatar.LoadError
}

func loadAvatar(ref AvatarRef, source string, limits avatar.Limits) loaded {
	a, err := avatar.Load(ref.ID, source, limits)
	if err == nil {
		return loaded{avatar: a}
	}
	var failure *avatar.LoadError
	if !errors.As(err, &failure) {
		failure = &avatar.LoadError{Fault: avatar.Failed, Detail: avatar.FaultDetail{Message: err.Error()}}
	}
	return loaded{failure: failure}
}

func (l loaded) play(view map[string]any, check func(any) error) avatar.Outcome {
	if l.failure != nil {
		detail := l.failure.Detail
		detail.Message = loadingPrefix + detail.Message
		return avatar.Outcome{Fault: l.failure.Fault, Detail: &detail}
	}
	return l.avatar.Play(view, check)
}

func (j *Job) release() (Release, error) {
	game := j.Game
	rules, err := decodeRules(game.Kind, j.Rules)
	game.Rules, game.Spec = rules, j.Spec
	return game, err
}

func (j *Job) table(id string, game Release, pairing Pairing, at time.Time) (contested, error) {
	players := make([]Participant, len(pairing.Seats))
	for i, index := range pairing.Seats {
		ref := j.Avatars[index]
		players[i] = Participant{Seat: i + 1, ID: ref.ID, Name: ref.Name, Version: ref.Version}
	}
	return opened(id, game, players, &j.Limits, dealt(generator(pairing.Seed, "deal")), at)
}

// duel plays one match. Everything random comes from the pairing's seed, so the
// same scripts, seed and limits always give the same log.
func (j *Job) duel(game Release, players []loaded, pairing Pairing) (log Log) {
	log = Log{Pairing: pairing, Steps: []Step{}}
	defer func() {
		if r := recover(); r != nil {
			log.Error = fmt.Sprintf("internal error: %v", r)
		}
		log.Hash = j.hash(log)
	}()
	fail := func(err error) Log { log.Error = err.Error(); return log }
	at := time.Unix(0, 0)
	t, err := j.table("", game, pairing, at)
	if err != nil {
		return fail(err)
	}
	for number := 0; t.turnOf() > 0; number++ {
		seat := t.turnOf()
		step := Step{Seat: seat}
		if number < pairing.Opening {
			step.Action, step.Opening = t.random(seat, generator(pairing.Seed, "opening", number)), true
		} else {
			view, err := j.view(game, t, pairing, number)
			if err != nil {
				return fail(err)
			}
			if step, err = decide(game, t, players[pairing.Seats[seat-1]], view, pairing, number); err != nil {
				return fail(err)
			}
		}
		if err := t.act(seat, step.Action, step.Turn, at); err != nil {
			return fail(fmt.Errorf("seat %d: %w", seat, err))
		}
		log.Steps = append(log.Steps, step)
	}
	log.Scores, log.Winners = t.standing()
	return log
}

// view is what the seat to act reads at the given step of a pairing.
func (j *Job) view(game Release, t contested, pairing Pairing, number int) (map[string]any, error) {
	seat := t.turnOf()
	return scriptView(game, t, seat, turnSeed(pairing.Seed, seat, number), j.Limits.Steps)
}

// decide asks a script for one turn and falls back to a random action.
func decide(game Release, t contested, player loaded, view map[string]any, pairing Pairing, number int) (Step, error) {
	seat := t.turnOf()
	outcome := player.play(view, judge(game, t, seat))
	if outcome.Fault == avatar.Hung {
		return Step{}, errors.New("a turn passed the safety time limit")
	}
	step := Step{Seat: seat, Action: outcome.Action, Turn: turnFrom(outcome)}
	if step.Auto {
		step.Action = t.random(seat, generator(pairing.Seed, "fallback", seat, number))
	}
	return step, nil
}

func judge(game Release, t contested, seat int) func(any) error {
	return func(action any) error {
		if err := t.check(seat, action); err != nil {
			return err
		}
		if game.Spec.CheckOutput(action) != nil {
			return errFormat
		}
		return nil
	}
}

func turnFrom(o avatar.Outcome) Turn {
	return Turn{
		Fault: o.Fault, Detail: o.Detail, Auto: o.Action == nil, Refusals: o.Refusals, Rejected: o.Rejected,
		Submissions: o.Submits, Usage: &o.Usage,
	}
}

func (j *Job) hash(log Log) string {
	log.Hash = ""
	data, _ := json.Marshal(struct {
		Game    string
		Version int
		Limits  avatar.Limits
		Avatars []AvatarRef
		Log     Log
	}{j.Game.ID, j.Game.Version, j.Limits, j.Avatars, log})
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// rebuild replays the first steps of a log on a fresh table.
func (j *Job) rebuild(id string, log Log, steps int, at time.Time) (contested, error) {
	game, err := j.release()
	if err != nil {
		return nil, err
	}
	t, err := j.table(id, game, log.Pairing, at)
	if err != nil {
		return nil, err
	}
	for _, step := range log.Steps[:steps] {
		if err := t.act(step.Seat, step.Action, step.Turn, at); err != nil {
			return nil, err
		}
	}
	return t, nil
}

func (j *Job) retry(game Release) (Step, error) {
	r := j.Retry
	view, err := j.viewAt(r.Log, r.Step)
	if err != nil {
		return Step{}, err
	}
	t, err := j.rebuild("", r.Log, r.Step, time.Unix(0, 0))
	if err != nil {
		return Step{}, err
	}
	return decide(game, t, loadAvatar(j.Avatars[r.Avatar], j.Sources[r.Avatar], j.Limits), view, r.Log.Pairing, r.Step)
}

// work is the body of a worker process: one job in, one log per line out.
func work(in io.Reader, out io.Writer) error {
	var job Job
	if err := json.NewDecoder(in).Decode(&job); err != nil {
		return err
	}
	if err := job.Spec.Prepare(); err != nil {
		return err
	}
	game, err := job.release()
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(out)
	if job.Retry != nil {
		step, err := job.retry(game)
		if err != nil {
			return err
		}
		return encoder.Encode(step)
	}
	players := make([]loaded, len(job.Sources))
	for i, source := range job.Sources {
		players[i] = loadAvatar(job.Avatars[i], source, job.Limits)
	}
	runtime.GOMAXPROCS(max(job.Parallel, 1))
	queue := make(chan Pairing)
	var mu sync.Mutex
	var workers sync.WaitGroup
	for range max(job.Parallel, 1) {
		workers.Go(func() {
			for pairing := range queue {
				log := job.duel(game, players, pairing)
				mu.Lock()
				_ = encoder.Encode(log)
				mu.Unlock()
			}
		})
	}
	for _, pairing := range job.Pairings {
		queue <- pairing
	}
	close(queue)
	workers.Wait()
	return nil
}

func workerMain() {
	out := bufio.NewWriter(os.Stdout)
	err := confined()
	if err == nil {
		err = work(os.Stdin, flushing{out})
	}
	if err != nil {
		fmt.Fprintln(flushing{out}, workerFailed+strings.ReplaceAll(err.Error(), "\n", "; "))
		os.Exit(1)
	}
	fmt.Fprintln(flushing{out}, workerDone)
}

type flushing struct{ *bufio.Writer }

func (f flushing) Write(p []byte) (int, error) {
	n, err := f.Writer.Write(p)
	if err == nil {
		err = f.Flush()
	}
	return n, err
}

func decodeRules(kind string, raw json.RawMessage) (any, error) {
	if kind == heartsKind {
		var rules HeartsRules
		err := json.Unmarshal(raw, &rules)
		return rules, err
	}
	var rules Rules
	if err := json.Unmarshal(raw, &rules); err != nil {
		return nil, err
	}
	return rules, rules.validate()
}
