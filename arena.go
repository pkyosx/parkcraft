package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"ai-resort/internal/avatar"
	"ai-resort/internal/spec"
	"ai-resort/internal/world"
)

//go:embed avatars
var builtInAvatars embed.FS

const (
	platform      = "platform"
	workerEnv     = "OCTOPARK_WORKER"
	maxMatches    = 2000
	maxScripts    = 50
	workerSilence = 3 * time.Minute
	// openingPlies vary board games, which would otherwise repeat because
	// scripts are deterministic. Both seat orders share the same opening.
	openingPlies = 6
)

// Script is one stored version of an avatar.
type Script struct {
	AvatarRef
	Game   string `json:"game"`
	Author string `json:"author"`
	// AuthorName is empty for our own scripts.
	AuthorName string    `json:"author_name,omitempty"`
	Style      string    `json:"style"`
	Added      time.Time `json:"added"`
	Source     string    `json:"source,omitempty"`
	// Warnings are what went wrong in the trial before the upload.
	Warnings []Problem `json:"warnings,omitempty"`
	// Lent names our avatar of which this is a copy.
	Lent string `json:"lent,omitempty"`
}

type Run struct {
	ID       string          `json:"id"`
	Author   string          `json:"author"`
	Game     Release         `json:"game"`
	Rules    json.RawMessage `json:"rules"`
	Spec     *spec.Spec      `json:"spec,omitempty"`
	Avatars  []AvatarRef     `json:"avatars"`
	Compare  bool            `json:"compare,omitempty"`
	Rounds   int             `json:"rounds"`
	Opening  int             `json:"opening,omitempty"`
	Seed     string          `json:"seed,omitempty"`
	Limits   avatar.Limits   `json:"limits"`
	Status   string          `json:"status"`
	Error    string          `json:"error,omitempty"`
	Created  time.Time       `json:"created"`
	Finished time.Time       `json:"finished,omitzero"`
	Total    int             `json:"total"`
	Done     int             `json:"done"`
	Result   *Result         `json:"result,omitempty"`
	// Supersedes names an earlier run whose results this one replaces once done.
	Supersedes   string `json:"supersedes,omitempty"`
	SupersededBy string `json:"superseded_by,omitempty"`
	// Ranking marks runs of the ranking we had before live shows. Rematch means
	// that the second script is the version before, for comparison only.
	Ranking bool `json:"ranking,omitempty"`
	Rematch bool `json:"rematch,omitempty"`

	Digest *Digest `json:"digest,omitempty"`
}

const (
	queued   = "queued"
	running  = "running"
	complete = "done"
	failed   = "failed"
	// Runs of the earlier ranking could be cancelled.
	cancelled = "cancelled"
	// batch is how many matches one script process plays before others get a turn.
	batch = 10
)

type Arena struct {
	resort  *Resort
	store   *store
	folder  string
	mu      sync.Mutex
	scripts map[string][]Script
	// newest and lastRun count unreadable files too, so numbers are never reused.
	newest   map[string]int
	lastRun  int
	problems []string
	runs     []*Run
	logs     map[string][]Log
	records  records
	queue    chan *Run
	// quick holds short jobs that people wait for. They go between two batches of
	// a run, so that never more than one script process works.
	quick chan func()
	// trying is held while a guest runs a program.
	trying sync.Mutex
	stage  *Stage
	isles  *Isles
}

func newArena(r *Resort, s *store, folder string) *Arena {
	a := &Arena{resort: r, store: s, folder: folder, scripts: map[string][]Script{}, newest: map[string]int{}, logs: map[string][]Log{}, queue: make(chan *Run, 200),
		quick: make(chan func())}
	if r.entrants == nil {
		r.entrants, _ = loadEntrants(nil, func() time.Time { return r.now() })
	}
	s.each("avatars/*/*", func(name string, data []byte) error {
		var script Script
		if err := json.Unmarshal(data, &script); err != nil {
			return err
		}
		if name != strconv.Itoa(script.Version) {
			return errors.New("the file name is not its version")
		}
		// Older versions were uploaded under a name of their own.
		if script.AuthorName != "" {
			script.Name = script.AuthorName
		}
		// The file may have been edited, and approvals are for the text.
		script.SHA256 = sumOf(script.Source)
		a.scripts[script.ID] = append(a.scripts[script.ID], script)
		return nil
	})
	if s != nil {
		files, _ := filepath.Glob(filepath.Join(s.dir, "avatars/*/*.json"))
		for _, file := range files {
			id := filepath.Base(filepath.Dir(file))
			version, _ := strconv.Atoi(strings.TrimSuffix(filepath.Base(file), ".json"))
			a.newest[id] = max(a.newest[id], version)
		}
	}
	for _, versions := range a.scripts {
		slices.SortFunc(versions, func(x, y Script) int { return x.Version - y.Version })
	}
	for _, problem := range a.scan() {
		log.Printf("script not used: %s", problem)
	}
	number := func(id string) int { n, _ := strconv.Atoi(strings.TrimPrefix(id, "r")); return n }
	s.each("runs/*", func(name string, data []byte) error {
		a.lastRun = max(a.lastRun, number(name))
		run := &Run{}
		if err := json.Unmarshal(data, run); err != nil {
			return err
		}
		if r.retired[run.Game.ID] {
			return nil
		}
		if run.ID != name || run.Spec == nil {
			return errors.New("not a complete run")
		}
		if err := run.Spec.Prepare(); err != nil {
			return err
		}
		a.runs = append(a.runs, run)
		return nil
	})
	slices.SortFunc(a.runs, func(x, y *Run) int { return number(x.ID) - number(y.ID) })
	for _, run := range a.runs {
		a.supersede(run)
	}
	go a.serve()
	for _, run := range a.runs {
		// The same seed gives the same matches, so an interrupted run starts over.
		switch {
		case run.Status != queued && run.Status != running:
		case run.Ranking:
			a.update(run, func() { run.Status, run.Done, run.Finished = cancelled, 0, time.Now().UTC() })
		default:
			run.Status, run.Done = queued, 0
			a.queue <- run
		}
	}
	now := func() time.Time { return r.now() }
	r.journal, r.controls, r.cases = &journal{store: s, now: now}, newControls(s, now), newCasebook(s, now)
	r.bulletins = loadBulletins(s, r.controls, now)
	r.bulletins.nameOf = r.publicName
	r.past = loadPastNews(s, r.controls, now)
	r.bulletins.past = r.past
	r.board = loadNoticeBoard(s, r.controls, now)
	r.past.jailed = func(id string) bool { return r.cases.held(aiKind, id) }
	r.abuse = newAbuse(s, now, r.controls)
	r.setUpCourt(s)
	r.quota = &quotaDesk{now: now}
	r.capacity, r.keepers = newCapacity(s), loadKeepers(s)
	r.speech, r.stories, r.chat, r.readers.on = newCheckDesk(verdictNight), newCheckDesk(verdictNight), newCheckDesk(verdictCare), map[string]chan struct{}{}
	var err error
	if r.reviews, err = loadReviews(s, now, r.controls.state.Reviewed); err != nil {
		log.Fatalf("reviews: %v", err)
	}
	r.reviews.guest, r.reviews.listed, r.reviews.hand = r.entrants.isGuest, r.entrants.known, r.handOf
	if opened, _ := r.reviews.asked(); opened && !r.controls.state.Reviewed {
		if err := r.controls.change(func(state *controlsState) { state.Reviewed = true }); err != nil {
			log.Printf("controls were not saved: %v", err)
		}
	}
	r.entrants.most = func() int { return r.capacity.limits().Entrants }
	r.entrants.reserved, r.entrants.revoked, r.entrants.vet = a.reserved, r.readers.stop, r.vetName
	a.isles = newIsles(s, r.entrants, r.capacity, func() time.Time { return r.now() }, r.retired)
	r.looks = newWardrobe(s, now)
	a.isles.wardrobe(r.looks)
	r.entrants.sent = a.isles.door.end
	r.quiz = newQuizBook(s, now, r.guestNumber)
	r.hearings = newHearings(func() time.Time { return r.now() })
	a.isles.door.begun = func(id string) {
		r.quiz.begin(id)
		r.hearings.begin(id)
	}
	for _, island := range a.isles.world.Islands {
		if island.ID != world.Gate {
			r.controls.addIsland(island.ID, island.Name, island.Desk(), island.Status == world.Open)
		}
	}
	a.isles.neighbours = r.sources.neighbours
	a.isles.shut = func(id string) error {
		switch {
		case id == world.Gate || r.controls.allows(islandSwitch+id):
			return nil
		case r.controls.unopened(islandSwitch + id):
			return errNotReady
		}
		return errNoLanding
	}
	a.isles.manage(r.controls)
	a.isles.life.manage(r.controls)
	a.isles.scenes.manage(r.controls)
	a.isles.scenes.trios.networks = r.sources.networks
	a.isles.scenes.barred = func(id string) bool {
		// Whoever has to be silent can still use things.
		return a.isles.book.blocked(id) || a.isles.holiday.held(id) || r.court.muted(id)
	}
	a.isles.scenes.trios.barred = a.isles.scenes.barred
	a.isles.keepsakes.manage(r.controls)
	a.isles.manageChampions(r.controls)
	r.capacity.manage(r.controls)
	r.manageSignUps(a.isles)
	r.manageEntrance()
	a.isles.manageTalk(r)
	r.managePictures()
	r.patrols = newPatrols(s, a.isles.talk, a.isles.placeName, r.now)
	r.controls.patrolled = r.patrols.onDuty
	r.patrols.refer = r.sue
	r.patrols.listed = a.isles.listed
	r.mutings = newMutings(s, r.now, func(id string) (Entrant, bool) { return r.entrants.get(id) })
	r.mutings.restore(r.entrants.setMuted)
	a.isles.opened = func(id string, suspects []string, garbled bool) {
		r.mutings.open(id, suspects, r.patrols.listings(suspects), garbled)
	}
	r.patrols.manage(r.controls)
	r.patrols.beside = a.isles.policeSpots
	r.patrols.post = a.isles.postOf
	r.patrols.guest = func(id string) bool { return a.isles.kindOf(id) != "" }
	a.isles.guestsTalk = func() bool { return r.controls.allows(guestTalkSwitch) }
	a.isles.stopGuests = r.stopGuests
	a.isles.reports.review = r.patrols.reported
	a.isles.reports.progress, a.isles.reports.tell = r.patrols.progress, a.isles.reportRead
	a.isles.reports.numbered = func(key string) (string, error) { return r.sources.numbered(key) }
	a.isles.parkLines.manage(r)
	r.feeds.place = a.isles.placeOf
	a.isles.holiday.steer(r)
	a.isles.photos.steer(r)
	a.stage = newStage(a)
	a.stage.audience.most = func() int { return r.capacity.limits().Viewers }
	a.stage.audience.showEnds = a.stage.showEnds
	r.feeds.viewers = func() Reading {
		most, count, taken := r.capacity.limits().Viewers, a.stage.audience.count(), a.stage.audience.taken()
		reading := Reading{Value: count, Limit: most, Unit: "人", Alert: taken > testedViewers || nearlyTaken(taken, most)}
		if taken > testedViewers {
			reading.Note = fmt.Sprintf("伺服器只測過 %d 人，現在占用 %d 個名額", testedViewers, taken)
		} else if taken > count {
			reading.Note = fmt.Sprintf("占用 %d 個名額，同一個來源最多只算 %d 人", taken, mostPerSource)
		}
		return reading
	}
	a.stage.steer(r.controls)
	r.papers = loadPapers(r, s)
	r.controls.steerEvening()
	return a
}

var header = regexp.MustCompile(`^#\s*([a-z]+):\s*(.+?)\s*$`)

// scan picks up new and changed scripts. A changed script becomes the next
// version; earlier versions stay. A file in the extra folder replaces the
// built-in script with the same ID. Files that cannot be used are described in
// the answer and do not hold up the others.
func (a *Arena) scan() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	problems := []string{}
	extra := map[string]string{}
	folders := []fs.FS{builtInAvatars}
	if a.folder != "" {
		folders = append(folders, os.DirFS(a.folder))
	}
	type file struct{ path, source string }
	found := make([][]file, len(folders))
	for i, folder := range folders {
		err := fs.WalkDir(folder, ".", func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || filepath.Ext(path) != ".star" {
				return err
			}
			source, err := fs.ReadFile(folder, path)
			if err != nil {
				problems = append(problems, fmt.Sprintf("%s: %v", path, err))
				return nil
			}
			if id := describe(string(source)).ID; i > 0 && id != "" {
				if first, taken := extra[id]; taken {
					problems = append(problems, fmt.Sprintf("%s: %s already has this id", path, first))
					return nil
				}
				extra[id] = path
			}
			found[i] = append(found[i], file{path, string(source)})
			return nil
		})
		if err != nil {
			problems = append(problems, err.Error())
		}
	}
	for i := range found {
		for _, item := range found[i] {
			id := describe(item.source).ID
			if _, replaced := extra[id]; i == 0 && replaced && len(a.scripts[id]) > 0 {
				continue
			}
			if err := a.adopt(item.source); err != nil {
				problems = append(problems, fmt.Sprintf("%s: %v", item.path, err))
			}
		}
	}
	a.problems = problems
	return problems
}

func describe(source string) Script {
	about := map[string]string{"author": platform}
	for line := range strings.Lines(source) {
		field := header.FindStringSubmatch(strings.TrimRight(line, "\r\n"))
		if field == nil {
			break
		}
		about[field[1]] = field[2]
	}
	sum := sha256.Sum256([]byte(source))
	return Script{
		AvatarRef: AvatarRef{ID: about["id"], Name: about["name"], SHA256: hex.EncodeToString(sum[:])},
		Game:      about["game"], Author: about["author"], Style: about["style"], Added: time.Now().UTC(), Source: source,
	}
}

func (a *Arena) adopt(source string) error {
	script := describe(source)
	if !idPattern.MatchString(script.ID) || script.Name == "" || script.Game == "" {
		return errors.New("a script starts with # id:, # name: and # game: lines")
	}
	if len(source) > avatar.DefaultLimits.SourceBytes {
		return fmt.Errorf("script is over %d bytes", avatar.DefaultLimits.SourceBytes)
	}
	versions := a.scripts[script.ID]
	if len(versions) > 0 {
		latest := versions[len(versions)-1]
		if latest.SHA256 == script.SHA256 {
			return nil
		}
		if latest.Author != script.Author || latest.Game != script.Game {
			return fmt.Errorf("%s already belongs to %s for %s", script.ID, latest.Author, latest.Game)
		}
	}
	script.Version = a.newest[script.ID] + 1
	if err := a.store.save(script, "avatars", script.ID, strconv.Itoa(script.Version)); err != nil {
		return err
	}
	a.scripts[script.ID], a.newest[script.ID] = append(versions, script), script.Version
	return nil
}

// find reads "id" as the latest version and "id@2" as version 2.
func (a *Arena) find(name string) (Script, error) {
	id, wanted, pinned := strings.Cut(name, "@")
	versions := a.scripts[id]
	at := len(versions) - 1
	if pinned {
		at = slices.IndexFunc(versions, func(s Script) bool { return strconv.Itoa(s.Version) == wanted })
	}
	if at < 0 {
		return Script{}, fmt.Errorf("no_avatar: 沒有叫「%s」的化身（no script）。用 list_avatars 看看有哪些。", name)
	}
	return versions[at], nil
}

// ListedScript is a version as everybody may see it. How an AI's program plays is
// told to its author alone, because others would read whatever is written there.
type ListedScript struct {
	Script
	Style  string    `json:"style,omitempty"`
	Review *MyReview `json:"review,omitempty" jsonschema:"only for your own versions that are not approved"`
}

// listScripts leaves out scripts that have no game to play, and versions of others
// that may not play.
func (a *Arena) listScripts(who Identity) []ListedScript {
	a.resort.mu.Lock()
	games := slices.Collect(maps.Values(a.resort.games))
	a.resort.mu.Unlock()
	a.mu.Lock()
	defer a.mu.Unlock()
	list := []ListedScript{}
	for _, versions := range a.scripts {
		if !slices.ContainsFunc(games, versions[0].suits) {
			continue
		}
		for _, script := range versions {
			item := ListedScript{Script: script}
			if mine := who.owns(script); mine {
				item.Review = a.review(script)
			} else if !a.resort.reviews.allows(script) {
				continue
			}
			if who.owns(script) || script.Author == platform {
				item.Style = script.Style
			}
			item.Source, item.Warnings = "", nil
			list = append(list, item)
		}
	}
	slices.SortFunc(list, func(x, y ListedScript) int {
		return strings.Compare(fmt.Sprintf("%s/%s/%06d", x.Game, x.ID, x.Version), fmt.Sprintf("%s/%s/%06d", y.Game, y.ID, y.Version))
	})
	return list
}

func (i Identity) owns(s Script) bool {
	// Whoever borrows a program of ours does not get to read it.
	return i.Name != "" && s.Author == i.Name && s.Lent == "" || s.Author == platform && i.Role == "author"
}

func (a *Arena) ownsAll(who Identity, refs []AvatarRef) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return !slices.ContainsFunc(refs, func(ref AvatarRef) bool {
		script, err := a.find(fmt.Sprintf("%s@%d", ref.ID, ref.Version))
		return err != nil || !who.owns(script)
	})
}

func (a *Arena) source(who Identity, name string) (Script, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	script, err := a.find(name)
	if err == nil && !who.owns(script) {
		err = errors.New("not_yours: 只有作者能看這份程式。")
	}
	if err != nil {
		return Script{}, err
	}
	return script, nil
}

type RunInput struct {
	Avatars []string `json:"avatars" jsonschema:"script IDs, or id@version. Reversi, football and board games: two or more, every pair plays. Card games: exactly four, repeats allowed."`
	Rounds  int      `json:"rounds" jsonschema:"how many different deals or openings; each one is played with every script in every seat"`
	Seed    string   `json:"seed,omitempty" jsonschema:"leave out for a long random seed. A short one of your own is only for repeating experiments: scripts could guess it. Only for runs in which every script is yours."`
	// Supersedes is optional.
	Supersedes string `json:"supersedes,omitempty" jsonschema:"ID of a finished run of yours whose results this run replaces; it stays readable and is marked superseded_by"`
}

type CompareInput struct {
	Base      string   `json:"base" jsonschema:"id@version to compare against"`
	Candidate string   `json:"candidate" jsonschema:"id@version of the changed script"`
	Opponents []string `json:"opponents" jsonschema:"Reversi: one or more. Card games: exactly three, repeats allowed."`
	Rounds    int      `json:"rounds"`
	Seed      string   `json:"seed,omitempty"`
}

func (a *Arena) start(who Identity, input RunInput) (Run, error) {
	return a.enqueue(who, input.Avatars, input.Rounds, input.Seed, input.Supersedes, false)
}

func (a *Arena) compare(who Identity, input CompareInput) (Run, error) {
	return a.enqueue(who, append([]string{input.Base, input.Candidate}, input.Opponents...), input.Rounds, input.Seed, "", true)
}

func (a *Arena) enqueue(who Identity, names []string, rounds int, seed, supersedes string, compare bool) (Run, error) {
	if len(names) > maxScripts {
		return Run{}, fmt.Errorf("name at most %d scripts", maxScripts)
	}
	problems := a.scan()
	run := &Run{Author: who.Name, Compare: compare, Rounds: rounds, Status: queued, Created: time.Now().UTC()}
	if run.Seed = seed; seed == "" {
		run.Seed = freshSeed()
	}
	if len(run.Seed) > 100 {
		return Run{}, errors.New("seed is too long")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	game, mine := "", true
	for i, name := range names {
		script, err := a.find(name)
		if err != nil {
			return Run{}, explained(err, problems)
		}
		mine = mine && who.owns(script)
		if i == 0 {
			game = script.Game
		}
		if script.Game != game {
			return Run{}, fmt.Errorf("%s plays %s, not %s", name, script.Game, game)
		}
		if !who.owns(script) && !a.resort.reviews.allows(script) {
			return Run{}, fmt.Errorf("%s is not approved", name)
		}
		if compare && i < 2 && !who.owns(script) {
			return Run{}, errors.New("only the author can compare versions of a script")
		}
		run.Avatars = append(run.Avatars, script.ref())
	}
	if seed != "" && !mine {
		return Run{}, errors.New("leave out seed: it would reveal what other authors' scripts saw")
	}
	a.resort.mu.Lock()
	release, ok := a.resort.games[game]
	a.resort.mu.Unlock()
	if !ok || release.Spec == nil {
		return Run{}, fmt.Errorf("game %q is not listed", game)
	}
	if supersedes != "" {
		at := slices.IndexFunc(a.runs, func(old *Run) bool { return old.ID == supersedes })
		if at < 0 || a.runs[at].Status != complete || a.runs[at].Author != who.Name || a.runs[at].Game.ID != game || a.runs[at].Compare {
			return Run{}, fmt.Errorf("%s is not a finished tournament of yours for %s", supersedes, game)
		}
		run.Supersedes = supersedes
	}
	run.Game, run.Spec, run.Limits = release, release.Spec, limitsOf(release)
	run.Rules, _ = json.Marshal(release.Rules)
	run.Game.Rules = nil
	if rules, ok := release.Rules.(Rules); ok {
		run.Opening = openingPlies
		if release.Kind == boardKind {
			run.Opening = min(openingPlies, rules.TurnLimit/4)
		}
	}
	pairings, err := run.pairings()
	if err != nil {
		return Run{}, err
	}
	run.Total = len(pairings)
	if run.Total > maxMatches {
		return Run{}, fmt.Errorf("%d matches requested; the limit is %d", run.Total, maxMatches)
	}
	run.ID = fmt.Sprintf("r%d", a.lastRun+1)
	if len(a.queue) == cap(a.queue) {
		return Run{}, errors.New("too many runs are waiting")
	}
	if err := a.store.save(run, "runs", run.ID); err != nil {
		return Run{}, err
	}
	a.runs = append(a.runs, run)
	a.lastRun++
	a.queue <- run
	short := run.brief()
	if !mine {
		short.Seed = ""
	}
	return short, nil
}

func explained(err error, problems []string) error {
	if len(problems) == 0 {
		return err
	}
	return fmt.Errorf("%w; script files not used: %s", err, strings.Join(problems, "; "))
}

// brief leaves out the contract, which read_spec serves.
func (run *Run) brief() Run {
	short := *run
	short.Spec, short.Digest = nil, nil
	return short
}

// circles are the orders four players can sit in, apart from rotation. Using them
// in turn lets every script sit before every other one.
var circles = [][]int{{0, 1, 2, 3}, {0, 1, 3, 2}, {0, 2, 1, 3}, {0, 2, 3, 1}, {0, 3, 1, 2}, {0, 3, 2, 1}}

// pairings puts every line-up in every seat on the same deals.
func (run *Run) pairings() ([]Pairing, error) {
	if run.Rounds < 1 {
		return nil, errors.New("rounds must be at least 1")
	}
	seats, count := sidesOf(run.Game), len(run.Avatars)
	var lineups [][]int
	switch {
	case run.Compare && run.Avatars[0].ID != run.Avatars[1].ID:
		return nil, errors.New("compare two versions of the same script")
	case run.Compare && seats > 2:
		if count != seats+1 {
			return nil, fmt.Errorf("%s needs exactly %d opponents", run.Game.ID, seats-1)
		}
		lineups = [][]int{{0, 2, 3, 4}, {1, 2, 3, 4}}
	case run.Compare:
		if count < 3 {
			return nil, errors.New("name at least one opponent")
		}
		for version := range 2 {
			for opponent := 2; opponent < count; opponent++ {
				lineups = append(lineups, []int{version, opponent})
			}
		}
	case seats > 2:
		if count != seats {
			return nil, fmt.Errorf("%s needs exactly %d scripts", run.Game.ID, seats)
		}
		lineups = [][]int{{0, 1, 2, 3}}
	default:
		if count < 2 {
			return nil, errors.New("name at least two scripts")
		}
		for i := range count {
			for j := i + 1; j < count; j++ {
				lineups = append(lineups, []int{i, j})
			}
		}
	}
	if len(lineups)*seats > maxMatches/run.Rounds {
		return nil, fmt.Errorf("more than %d matches requested", maxMatches)
	}
	// Both versions in a comparison meet each opponent on the same seeds.
	distinct := len(lineups)
	if run.Compare {
		distinct /= 2
	}
	var list []Pairing
	for i, lineup := range lineups {
		for round := range run.Rounds {
			value := derive(run.Seed, "round", i%distinct, round)
			seed := hex.EncodeToString(value[:])
			order := lineup
			if seats == len(circles[0]) {
				order = make([]int, seats)
				for i, at := range circles[round%len(circles)] {
					order[i] = lineup[at]
				}
			}
			for turn := range seats {
				list = append(list, Pairing{
					Index: len(list) + 1, Seed: seed, Opening: run.Opening,
					Seats: lined(run.Game, slices.Concat(order[turn:], order[:turn])),
				})
			}
		}
	}
	return list, nil
}

func (a *Arena) job(run *Run) (*Job, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	job := &Job{Game: run.Game, Rules: run.Rules, Spec: run.Spec, Limits: run.Limits, Avatars: run.Avatars, Parallel: 1}
	for _, ref := range run.Avatars {
		script, err := a.find(fmt.Sprintf("%s@%d", ref.ID, ref.Version))
		if err != nil {
			return nil, err
		}
		job.Sources = append(job.Sources, script.Source)
	}
	return job, nil
}

func (a *Arena) serve() {
	for {
		var run *Run
		select {
		case task := <-a.quick:
			task()
			continue
		case run = <-a.queue:
		}
		a.update(run, func() { run.Status = running })
		logs, result, err := a.finish(run)
		a.update(run, func() {
			run.Finished = time.Now().UTC()
			if a.store == nil {
				a.logs[run.ID] = logs
			}
			if len(logs) > 0 {
				run.Digest = run.digest(logs)
			}
			if err != nil {
				run.Status, run.Error = failed, err.Error()
				return
			}
			run.Status, run.Result = complete, result
			a.supersede(run)
		})
	}
}

func (a *Arena) finish(run *Run) (logs []Log, result *Result, err error) {
	defer func() {
		if problem := recover(); problem != nil {
			log.Printf("run %s failed: %v\n%s", run.ID, problem, debug.Stack())
			err = errors.New("internal error")
		}
	}()
	if logs, err = a.execute(run); err != nil {
		return logs, nil, err
	}
	return logs, run.tally(logs), a.store.save(logs, "logs", run.ID)
}

// supersede marks the run that a finished one replaces.
func (a *Arena) supersede(run *Run) {
	if run.Status != complete || run.Supersedes == "" {
		return
	}
	for _, old := range a.runs {
		if old.ID == run.Supersedes {
			old.SupersededBy = run.ID
		}
	}
}

func (a *Arena) update(run *Run, change func()) {
	a.mu.Lock()
	defer a.mu.Unlock()
	change()
	if err := a.store.save(run, "runs", run.ID); err != nil {
		log.Printf("run %s was not saved: %v", run.ID, err)
	}
}

func (a *Arena) execute(run *Run) ([]Log, error) {
	job, err := a.job(run)
	if err != nil {
		return nil, err
	}
	pairings, err := run.pairings()
	if err != nil {
		return nil, err
	}
	logs := make([]Log, len(pairings))
	receive := func(line []byte) error {
		var entry Log
		if err := json.Unmarshal(line, &entry); err != nil {
			return err
		}
		if entry.Index < 1 || entry.Index > len(logs) {
			return errors.New("unexpected match from the worker")
		}
		logs[entry.Index-1] = entry
		a.mu.Lock()
		defer a.mu.Unlock()
		run.Done++
		return nil
	}
	open := func(p Pairing) bool { return logs[p.Index-1].Index == 0 }
	for {
		left := slices.DeleteFunc(slices.Clone(pairings), func(p Pairing) bool { return !open(p) })
		if len(left) == 0 {
			return logs, nil
		}
		a.yield()
		job.Pairings = left[:min(batch, len(left))]
		if err := dispatch(job, receive); err != nil {
			return nil, err
		}
		if slices.ContainsFunc(job.Pairings, open) {
			return nil, errors.New("a match is missing")
		}
	}
}

// yield lets waiting quick jobs go first.
func (a *Arena) yield() {
	for {
		select {
		case task := <-a.quick:
			task()
		default:
			return
		}
	}
}

// dispatch runs a job in a separate low-priority process with an empty
// environment, isolated by the system. Scripts never run inside the server.
func dispatch(job *Job, receive func([]byte) error) error {
	input, err := json.Marshal(job)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	process, err := startWorker(ctx, input)
	if err != nil {
		return fmt.Errorf("the isolated script process did not start: %w", err)
	}
	silence := time.AfterFunc(workerSilence, cancel)
	defer silence.Stop()
	reader := bufio.NewReader(process.output)
	var failure error
	ending := ""
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			break
		}
		silence.Reset(workerSilence)
		if line[0] != '{' {
			ending = strings.TrimSpace(string(line))
			continue
		}
		if failure = receive(line); failure != nil {
			cancel()
			break
		}
	}
	err = process.wait()
	switch {
	case failure != nil:
		return failure
	case strings.HasPrefix(ending, workerFailed):
		return fmt.Errorf("the isolated script process stopped: %s", strings.TrimPrefix(ending, workerFailed))
	case ending != workerDone:
		return fmt.Errorf("the isolated script process ended early: %w", errors.Join(err, ctx.Err(), io.ErrUnexpectedEOF))
	}
	return nil
}

func (a *Arena) listRuns() []Run {
	a.mu.Lock()
	defer a.mu.Unlock()
	list := []Run{}
	for _, run := range slices.Backward(a.runs) {
		list = append(list, run.brief())
	}
	return list
}

var arenaMatch = regexp.MustCompile(`^(r\d+)-(\d+)$`)

// records keeps the matches of the runs that were asked for last. They are large,
// and anybody may ask, so only one is read at a time and nobody else waits for it.
type records struct {
	mu   sync.Mutex
	last []record
}

type record struct {
	id    string
	stamp string
	logs  []Log
}

const keptRecords = 2

func (r *records) read(s *store, id string) ([]Log, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	stamp := s.stamp("logs", id)
	at := slices.IndexFunc(r.last, func(kept record) bool { return kept.id == id })
	if at >= 0 {
		kept := r.last[at]
		if r.last = slices.Delete(r.last, at, at+1); kept.stamp == stamp {
			r.last = append(r.last, kept)
			return kept.logs, nil
		}
	}
	r.last = slices.Delete(r.last, 0, max(0, len(r.last)-keptRecords+1))
	found := record{id: id, stamp: stamp}
	if err := s.read(&found.logs, "logs", id); err != nil {
		return nil, err
	}
	r.last = append(r.last, found)
	return found.logs, nil
}

// run finds a run and its matches. Callers share the matches and must not change
// them.
func (a *Arena) run(id string) (Run, []Log, error) {
	a.mu.Lock()
	at := slices.IndexFunc(a.runs, func(run *Run) bool { return run.ID == id })
	if at < 0 {
		a.mu.Unlock()
		return Run{}, nil, errors.New("run not found")
	}
	run, logs := *a.runs[at], a.logs[id]
	a.mu.Unlock()
	if run.Status != complete && (run.Status != cancelled || run.Done == 0) {
		return run, nil, nil
	}
	if a.store == nil {
		return run, logs, nil
	}
	logs, err := a.records.read(a.store, id)
	return run, logs, err
}

func (a *Arena) match(id string) (Run, Log, error) {
	if isShow(id) {
		show, entry, err := a.stage.finished(id)
		if err != nil {
			return Run{}, Log{}, err
		}
		return a.stage.run(show), entry, nil
	}
	parts := arenaMatch.FindStringSubmatch(id)
	if parts == nil {
		return Run{}, Log{}, errNoMatch
	}
	run, logs, err := a.run(parts[1])
	if err != nil {
		return Run{}, Log{}, err
	}
	index, _ := strconv.Atoi(parts[2])
	// A cancelled run can have gaps.
	at := slices.IndexFunc(logs, func(entry Log) bool { return entry.Index == index })
	if at < 0 {
		return Run{}, Log{}, errNoMatch
	}
	entry := logs[at]
	entry.Steps = slices.Clone(entry.Steps)
	return run, entry, nil
}

// matchID names a match of a run. A show is a run of one match.
func matchID(run string, index int) string {
	if isShow(run) {
		return run
	}
	return fmt.Sprintf("%s-%03d", run, index)
}

func (a *Arena) replay(id string) (any, error) {
	run, entry, err := a.match(id)
	if err != nil {
		return nil, err
	}
	job, err := a.job(&run)
	if err != nil {
		return nil, err
	}
	// Only the author may read what went wrong inside a script.
	for i := range entry.Steps {
		if step := &entry.Steps[i]; run.Avatars[entry.Seats[step.Seat-1]].Author.ID != "" {
			step.Detail = nil
		}
	}
	t, err := job.shown().rebuild(id, entry, len(entry.Steps), run.Created)
	if err != nil {
		return nil, err
	}
	t.setRanking(run.Ranking)
	return t.replay(), nil
}

// TurnReport is one turn as its own author sees it.
type TurnReport struct {
	Step
	Number int            `json:"step"`
	View   map[string]any `json:"view,omitempty"`
}

type TurnsInput struct {
	Match string `json:"match"`
	Seat  int    `json:"seat"`
	Step  int    `json:"step,omitempty" jsonschema:"one step, with the view the script received; leave out to list every step of the seat without views"`
	From  int    `json:"from,omitempty" jsonschema:"list from this step on; next tells which one when a list goes on"`
}

// turnsBytes keeps an answer readable: Claude Code puts one of more than 25,000
// tokens in a file, and every token has at least one byte.
const turnsBytes = 24 << 10

type TurnsPart struct {
	Next  string       `json:"next,omitempty"`
	Turns []TurnReport `json:"turns"`
}

// turnsPart gives as many whole turns as fit, and says how to go on.
func (a *Arena) turnsPart(who Identity, input TurnsInput) (TurnsPart, error) {
	list, err := a.turns(who, input)
	if err != nil {
		return TurnsPart{}, err
	}
	size := len("[")
	for i, turn := range list {
		data, err := json.Marshal(turn)
		if err != nil {
			return TurnsPart{}, err
		}
		if size += len(data) + len(","); i > 0 && size > turnsBytes {
			next := fmt.Sprintf("後面還有。再用一次 read_turns，match 填 %s、seat 填 %d、from 填 %d。", input.Match, input.Seat, turn.Number)
			return TurnsPart{Next: next, Turns: list[:i]}, nil
		}
	}
	return TurnsPart{Turns: list}, nil
}

func (a *Arena) turns(who Identity, input TurnsInput) ([]TurnReport, error) {
	run, entry, err := a.match(input.Match)
	if err != nil {
		return nil, err
	}
	if input.Seat < 1 || input.Seat > len(entry.Seats) {
		return nil, errors.New("no_seat: 這場沒有這個座位。")
	}
	job, err := a.job(&run)
	if err != nil {
		return nil, err
	}
	if err := a.authored(who, run.Avatars[entry.Seats[input.Seat-1]]); err != nil {
		return nil, err
	}
	list := []TurnReport{}
	for i, step := range entry.Steps {
		if step.Seat != input.Seat || input.Step != 0 && input.Step != i+1 || input.Step == 0 && i+1 < input.From {
			continue
		}
		report := TurnReport{Step: step, Number: i + 1}
		if input.Step != 0 && !step.Opening {
			if report.View, err = job.viewAt(entry, i); err != nil {
				return nil, err
			}
		}
		list = append(list, report)
	}
	if input.Step != 0 && len(list) == 0 {
		return nil, errors.New("not_yours: 那一步是別人下的。不填 step，就會列出你自己的每一步。")
	}
	return list, nil
}

func (a *Arena) authored(who Identity, ref AvatarRef) error {
	_, err := a.source(who, fmt.Sprintf("%s@%d", ref.ID, ref.Version))
	if err != nil {
		return errors.New("not_yours: 只有坐在那個座位的作者能看。")
	}
	return nil
}

func (j *Job) viewAt(entry Log, number int) (map[string]any, error) {
	game, err := j.release()
	if err != nil {
		return nil, err
	}
	t, err := j.rebuild("", entry, number, time.Unix(0, 0))
	if err != nil {
		return nil, err
	}
	return j.view(game, t, entry.Pairing, number)
}

type RetryInput struct {
	Match  string `json:"match"`
	Step   int    `json:"step" jsonschema:"a step from read_turns"`
	Avatar string `json:"avatar,omitempty" jsonschema:"id@version to run on the same view and seed"`
	Source string `json:"source,omitempty" jsonschema:"or a whole changed program that is not uploaded yet"`
}

type RetryResult struct {
	Original Step `json:"original"`
	Retry    Step `json:"retry"`
	Changed  bool `json:"changed"`
}

// retry gives one recorded turn to another version of the script.
func (a *Arena) retry(who Identity, input RetryInput) (RetryResult, error) {
	run, entry, err := a.match(input.Match)
	if err != nil {
		return RetryResult{}, err
	}
	if input.Step < 1 || input.Step > len(entry.Steps) || entry.Steps[input.Step-1].Opening {
		return RetryResult{}, errors.New("no script decided that step")
	}
	original := entry.Steps[input.Step-1]
	if err := a.authored(who, run.Avatars[entry.Seats[original.Seat-1]]); err != nil {
		return RetryResult{}, err
	}
	if len(input.Source) > avatar.DefaultLimits.SourceBytes {
		return RetryResult{}, fmt.Errorf("source must have at most %d bytes", avatar.DefaultLimits.SourceBytes)
	}
	script := Script{AvatarRef: AvatarRef{ID: "draft"}, Game: run.Game.ID, Source: input.Source}
	if input.Source == "" {
		if input.Avatar == "" {
			return RetryResult{}, errors.New("send the changed program as source, or the version to run as avatar")
		}
		problems := a.scan()
		if script, err = a.source(who, input.Avatar); err != nil {
			return RetryResult{}, explained(err, problems)
		}
	}
	if script.Game != run.Game.ID && !(script.Game == boardKind && run.Game.Kind == boardKind) {
		return RetryResult{}, errors.New("that script plays another game")
	}
	job, err := a.job(&run)
	if err != nil {
		return RetryResult{}, err
	}
	job.Avatars, job.Sources = append(slices.Clone(job.Avatars), script.AvatarRef), append(job.Sources, script.Source)
	job.Retry = &Retry{Log: entry, Step: input.Step - 1, Avatar: len(job.Avatars) - 1}
	result := RetryResult{Original: original}
	if err := a.aside(job, &result.Retry); err != nil {
		log.Printf("retry of %s: %v", input.Match, err)
		return RetryResult{}, errors.New("try_again: 這次重跑沒有成功，不是你的程式有問題。等一下再試。")
	}
	result.Changed = !sameJSON(original.Action, result.Retry.Action)
	return result, nil
}

type VerifyResult struct {
	Match     string `json:"match"`
	Identical bool   `json:"identical"`
	Recorded  string `json:"recorded_hash"`
	Rerun     string `json:"rerun_hash"`
}

// verify plays a recorded match again from its scripts and seed.
func (a *Arena) verify(id string) (VerifyResult, error) {
	run, entry, err := a.match(id)
	if err != nil {
		return VerifyResult{}, err
	}
	job, err := a.job(&run)
	if err != nil {
		return VerifyResult{}, err
	}
	job.Pairings = []Pairing{entry.Pairing}
	var again Log
	if err := a.aside(job, &again); err != nil {
		return VerifyResult{}, err
	}
	return VerifyResult{Match: id, Identical: sameJSON(again, entry), Recorded: entry.Hash, Rerun: again.Hash}, nil
}

// soon runs one short job before the next batch of matches.
func (a *Arena) soon(job *Job, receive func([]byte) error) error {
	done := make(chan error, 1)
	a.quick <- func() { done <- dispatch(job, receive) }
	return <-done
}

func (a *Arena) quickly(job *Job) ([]Log, error) {
	logs := []Log{}
	err := a.soon(job, func(line []byte) error {
		var entry Log
		err := json.Unmarshal(line, &entry)
		logs = append(logs, entry)
		return err
	})
	return logs, err
}

// once plays a single match for the public.
func (a *Arena) once(run *Run, pairing Pairing) (Log, error) {
	job, err := a.job(run)
	if err == nil {
		err = a.cleared(run.Avatars, job.Sources)
	}
	if err != nil {
		return Log{}, err
	}
	job.Pairings = []Pairing{pairing}
	var entry Log
	return entry, a.aside(job, &entry)
}

func (a *Arena) aside(job *Job, answer any) error {
	received := false
	err := a.soon(job, func(line []byte) error {
		received = true
		return json.Unmarshal(line, answer)
	})
	if err == nil && !received {
		err = errors.New("the worker gave no answer")
	}
	return err
}

func sameJSON(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return bytes.Equal(x, y)
}
