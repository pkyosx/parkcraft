package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// reviewer works through what the park hands out.
type reviewer struct {
	*park
	token string
}

func (p *park) reviewer(t *testing.T) *reviewer { return &reviewer{p, p.keeper(t, "script")} }

func (r *reviewer) next(t *testing.T) *ReviewWork {
	t.Helper()
	answer := r.keeps("script/next", r.token, `{"wait_ms":0}`)
	if answer.Code == 204 {
		return nil
	}
	work := &ReviewWork{}
	if err := json.Unmarshal(answer.Body.Bytes(), work); err != nil || answer.Code != 200 {
		t.Fatal(answer.Code, answer.Body)
	}
	return work
}

func approval(work *ReviewWork) map[string]any {
	return map[string]any{"review": work.Review, "sha256": work.SHA256, "decision": "approve", "category": "", "judge": "model-j", "sure": true, "note": "", "why": "單純的打法", "spots": []any{}}
}

func rejection(work *ReviewWork) map[string]any {
	return map[string]any{"review": work.Review, "sha256": work.SHA256, "decision": "reject", "category": "hidden_instructions", "judge": "model-j", "sure": false,
		"note": "固定句子", "why": "第一行對別的 AI 說話", "spots": []any{map[string]any{"from": 1, "to": 1, "why": "指示"}}}
}

func (r *reviewer) answer(t *testing.T, answer map[string]any, want int) {
	t.Helper()
	data, _ := json.Marshal(answer)
	if got := r.keeps("script/result", r.token, string(data)); got.Code != want {
		t.Fatalf("%s: %d %s, not %d", data, got.Code, got.Body, want)
	}
}

func (p *park) asks(t *testing.T) {
	t.Helper()
	if err := p.arena.askReviews(); err != nil {
		t.Fatal(err)
	}
}

func (p *park) standing(t *testing.T, avatar string) Review {
	t.Helper()
	p.arena.mu.Lock()
	defer p.arena.mu.Unlock()
	script, err := p.arena.find(avatar)
	if err != nil {
		t.Fatal(err)
	}
	return p.reviews.of(script.programKey())
}

// joins tries to sign up and answers why it did not work.
func (p *park) joins(t *testing.T, id string) string {
	t.Helper()
	p.open(t, "reversi")
	p.put(id, deskOf("reversi"))
	if _, err := p.arena.stage.join(id, GameInput{"reversi"}); err != nil {
		return err.Error()
	}
	return ""
}

func variant(n int) string { return fmt.Sprintf("%s\n# %d\n", lastLegal, n) }

func (p *park) decide(t *testing.T, avatar, status string) {
	t.Helper()
	p.arena.mu.Lock()
	script, err := p.arena.find(avatar)
	p.arena.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	p.reviews.mu.Lock()
	defer p.reviews.mu.Unlock()
	if err := p.reviews.commit(func(state *reviewState) {
		state.Programs[script.programKey()] = Review{Status: status, Judge: "model-j"}
	}); err != nil {
		t.Fatal(err)
	}
}

func TestReviewsResult(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.asks(t)
	r, token := p.reviewer(t), p.issue(t, "one", "model-a")
	if up := p.upload(t, token, "reversi", "", variant(1)); up.Review == nil || up.Review.Status != pendingReview {
		t.Fatal(text(up))
	}
	work := r.next(t)
	if work == nil || work.Avatar != "one-reversi" || work.Source != variant(1) || work.SHA256 != sumOf(variant(1)) || work.Lease != 600000 || work.ApprovedSource != "" {
		t.Fatal(text(work))
	}
	if again := r.next(t); again != nil {
		t.Error("the same program was handed out twice", text(again))
	}
	with := func(base map[string]any, field string, value any) map[string]any {
		base[field] = value
		return base
	}
	spots := func(from, to int) []any { return []any{map[string]any{"from": from, "to": to, "why": ""}} }
	for name, wrong := range map[string]map[string]any{
		"an unsure approval":      with(approval(work), "sure", false),
		"an approval with a spot": with(approval(work), "spots", spots(1, 1)),
		"an approval with a note": with(approval(work), "note", "x"),
		"no word on being sure":   with(approval(work), "sure", nil),
		"an unknown decision":     with(approval(work), "decision", "maybe"),
		"an unknown category":     with(rejection(work), "category", "ugly"),
		"no spots":                with(rejection(work), "spots", []any{}),
		"line 0":                  with(rejection(work), "spots", spots(0, 1)),
		"a line after the end":    with(rejection(work), "spots", spots(1, len(linesOf(variant(1)))+1)),
		"a long reason":           with(rejection(work), "why", strings.Repeat("長", 501)),
		"an unknown failure":      {"review": work.Review, "failed": "bored"},
		"a field nobody knows":    with(approval(work), "approve_all", true),
	} {
		data, _ := json.Marshal(wrong)
		if got := r.keeps("script/result", r.token, string(data)); got.Code != 400 {
			t.Errorf("%s: %d %s", name, got.Code, got.Body)
		}
		if state := p.standing(t, "one-reversi"); state.Status != pendingReview {
			t.Fatal(name, text(state))
		}
	}
	r.answer(t, approval(work), 200)
	r.answer(t, approval(work), 409)
	if state := p.standing(t, "one-reversi"); state.Status != approvedReview {
		t.Fatal(text(state))
	}
	if problem := p.joins(t, "one"); problem != "" {
		t.Error(problem)
	}

	p.upload(t, token, "reversi", "", variant(2))
	work = r.next(t)
	if work == nil || work.ApprovedSource != variant(1) {
		t.Fatal(text(work))
	}
	r.answer(t, rejection(work), 200)
	p.start(t)
	if state := p.standing(t, "one-reversi"); state.Status != rejectedReview || !state.Unsure || state.Category != "hidden_instructions" || len(state.Spots) != 1 {
		t.Error("after a restart", text(state))
	}
	mine := p.arena.stage.myStatus("one").Reviews
	if len(mine) != 1 || mine[0].Status != rejectedReview || mine[0].Plays != 1 || strings.Contains(text(mine), "對別的 AI 說話") || strings.Contains(text(mine), "固定句子") || !strings.Contains(mine[0].Text, "寫給其他 AI") {
		t.Error(text(mine))
	}
}

func TestReviewsNoConclusion(t *testing.T) {
	for name, spoil := range map[string]func(r *reviewer, work *ReviewWork){
		"late": func(r *reviewer, work *ReviewWork) {
			r.clock = r.clock.Add(reviewLease + time.Second)
			r.answer(t, approval(work), 409)
		},
		"another hash": func(r *reviewer, work *ReviewWork) {
			answer := approval(work)
			answer["sha256"] = sumOf("something else")
			r.answer(t, answer, 409)
			r.answer(t, approval(work), 409)
		},
		"a newer version": func(r *reviewer, work *ReviewWork) {
			token := r.issue(t, "one", "model-a")
			r.upload(t, token, "reversi", "", variant(2))
			r.answer(t, approval(work), 409)
		},
		"a restart": func(r *reviewer, work *ReviewWork) {
			r.start(t)
			r.answer(t, approval(work), 409)
		},
		"failed": func(r *reviewer, work *ReviewWork) {
			r.answer(t, map[string]any{"review": work.Review, "failed": "error"}, 200)
			r.answer(t, approval(work), 409)
		},
		"nobody there": func(r *reviewer, _ *ReviewWork) { r.clock = r.clock.Add(48 * time.Hour) },
	} {
		p := openPark(t, t.TempDir())
		p.asks(t)
		p.upload(t, p.issue(t, "one", "model-a"), "reversi", "", variant(1))
		r := p.reviewer(t)
		spoil(r, r.next(t))
		if state := p.standing(t, "one-reversi"); state.Status != pendingReview {
			t.Error(name, text(state))
		}
		if p.joins(t, "one") == "" {
			t.Error(name, "and it plays")
		}
		p.clock = p.clock.Add(reviewPause + time.Second)
		if work := r.next(t); work == nil || work.Avatar != "one-reversi" {
			t.Error(name, "and it never comes up again", text(work))
		}
	}
}

func TestReviewsHeld(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.asks(t)
	r := p.reviewer(t)
	p.upload(t, p.issue(t, "one", "model-a"), "reversi", "", variant(1))
	for _, reason := range []string{"refused", "quota", "error", "format", "timeout"} {
		work := r.next(t)
		if work == nil {
			t.Fatal("given up before", reason)
		}
		r.answer(t, map[string]any{"review": work.Review, "failed": reason}, 200)
		if r.next(t) != nil {
			t.Error("no pause after", reason)
		}
		p.clock = p.clock.Add(reviewPause + time.Second)
	}
	row := func(avatar string) AdminReview {
		report := p.arena.reviewReport()
		return report.Reviews[slices.IndexFunc(report.Reviews, func(item AdminReview) bool { return item.Avatar == avatar && item.Latest })]
	}
	if r.next(t) != nil || !row("one-reversi").Held {
		t.Error("it goes on after three failures")
	}

	token := p.issue(t, "two", "model-a")
	first := p.clock
	for n := range mostRejected {
		// The author counts, not the avatar.
		game := []string{"reversi", "ninetynine"}[n%2]
		p.upload(t, token, game, "", variant(10+n))
		work := r.next(t)
		if work == nil {
			t.Fatal("not reviewed", n)
		}
		r.answer(t, rejection(work), 200)
		p.clock = p.clock.Add(time.Minute)
	}
	p.upload(t, token, "reversi", "", variant(20))
	p.start(t)
	mine := p.arena.stage.myStatus("two").Reviews
	at := slices.IndexFunc(mine, func(m MyReview) bool { return m.Game == "reversi" })
	if at < 0 || mine[at].Status != pendingReview || mine[at].Resumes == nil || !mine[at].Resumes.Equal(first.Add(day)) ||
		!strings.Contains(mine[at].Text, first.Add(day).In(taiwan).Format("1/2 15:04")) || !strings.Contains(mine[at].Text, reviewCategories["hidden_instructions"]) {
		t.Error("the author does not learn when it goes on", text(mine))
	}
	if item := row("two-reversi"); r.next(t) != nil || item.Held || item.Resumes == nil {
		t.Error("no pause after three rejections", text(item))
	}
	p.upload(t, p.issue(t, "three", "model-a"), "reversi", "", variant(30))
	if work := r.next(t); work == nil || work.Avatar != "three-reversi" {
		t.Error("another author has to wait too", text(work))
	}
	p.clock = first.Add(day - time.Second)
	if work := r.next(t); work != nil && work.Avatar == "two-reversi" {
		t.Error("it went on too early")
	}
	p.clock = first.Add(day)
	r.next(t)
	if item := row("two-reversi"); !item.Out && r.next(t) == nil && !row("two-reversi").Out {
		t.Error("it did not go on by itself", text(item))
	}
}

func TestReviewsNext(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.asks(t)
	r := p.reviewer(t)
	one, two := p.issue(t, "one", "model-a"), p.issue(t, "two", "model-a")
	for n, game := range []string{"reversi", "ninetynine"} {
		p.upload(t, one, game, "", variant(n))
		p.clock = p.clock.Add(time.Second)
	}
	p.upload(t, one, "reversi", "", variant(5))
	p.upload(t, two, "reversi", "", variant(6))
	// A restart loses nothing that waits.
	p.start(t)
	var order []string
	for work := r.next(t); work != nil; work = r.next(t) {
		order = append(order, fmt.Sprintf("%s@%d", work.Avatar, work.Version))
	}
	if got := strings.Join(order, " "); got != "one-ninetynine@1 two-reversi@1 one-reversi@2" {
		t.Error(got)
	}
	stands := func(version, plays int, status, words string) {
		t.Helper()
		p.arena.mu.Lock()
		defer p.arena.mu.Unlock()
		if mine := p.arena.review(p.arena.scripts["one-reversi"][version-1]); mine == nil || mine.Status != status || mine.Plays != plays || mine.Text != words {
			t.Errorf("version %d: %s", version, text(mine))
		}
	}
	stands(1, 0, "replaced", "這是舊版，沒有審核過，也不會再審。")
	stands(2, 0, pendingReview, "這一版還在審核，通過後才能上場。")
	p.decide(t, "one-reversi", approvedReview)
	stands(1, 2, "replaced", "這是舊版，沒有審核過，也不會再審。現在由第 2 版上場。")

	p.upload(t, two, "ninetynine", "", variant(7)+"# sk-ant-abc\n")
	if work := r.next(t); work != nil {
		t.Error("the reviewer cannot receive this one", text(work))
	}
	mine := p.arena.myReviews("two")
	at := slices.IndexFunc(mine, func(m MyReview) bool { return m.Game == "ninetynine" })
	if at < 0 || mine[at].Status != rejectedReview || !strings.Contains(mine[at].Text, "sk-ant") {
		t.Error(text(mine))
	}
}

func TestReviewsAllows(t *testing.T) {
	p := openPark(t, t.TempDir())
	token := p.issue(t, "one", "model-a")
	p.upload(t, token, "reversi", "", variant(1))
	p.decide(t, "one-reversi", rejectedReview)
	if problem := p.joins(t, "one"); problem != "" {
		t.Error("reviews count before they are asked for:", problem)
	}
	if _, err := p.arena.stage.leave("one"); err != nil {
		t.Fatal(err)
	}
	ours := p.reviews.ours
	p.reviews.ours = nil
	if err := p.arena.askReviews(); err == nil || !strings.Contains(err.Error(), "reversi-corner") {
		t.Error("opened without avatars of our own", err)
	}
	p.reviews.ours = ours
	p.asks(t)
	p.clock = p.clock.Add(leavePause)
	if p.joins(t, "one") == "" {
		t.Error("a rejected program plays")
	}
	p.upload(t, token, "reversi", "", variant(2))
	p.decide(t, "one-reversi", approvedReview)
	if problem := p.joins(t, "one"); problem != "" {
		t.Fatal(problem)
	}

	// The text is what counts, not what the file says about it.
	path := filepath.Join(p.dir, "avatars", "one-reversi", "2.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(data), "# 2", "# 3", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	p.start(t)
	p.step(t)
	if status := p.arena.stage.myStatus("one"); status.State != idle || status.Dropped == "" {
		t.Error("a changed program is still in line", text(status))
	}
	if p.joins(t, "one") == "" {
		t.Error("a changed program plays")
	}
}

func TestArenaCleared(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.asks(t)
	p.upload(t, p.issue(t, "one", "model-a"), "reversi", "", variant(1))
	p.decide(t, "one-reversi", approvedReview)
	refs := []AvatarRef{{ID: "one-reversi", Version: 1}}
	if err := p.arena.cleared(refs, []string{variant(1)}); err != nil {
		t.Error(err)
	}
	if err := p.arena.cleared(refs, []string{variant(2)}); err == nil {
		t.Error("another text than the approved one would be run")
	}
}

func TestArenaPlayable(t *testing.T) {
	version := func(p *park, avatar string) int {
		s := p.arena.stage
		s.mu.Lock()
		defer s.mu.Unlock()
		for _, w := range s.state.Queue {
			if w.Avatar == avatar {
				return w.Version
			}
		}
		for _, show := range s.waiting() {
			for _, ref := range show.Avatars {
				if ref.ID == avatar {
					return ref.Version
				}
			}
		}
		return 0
	}
	for tool, input := range map[string]any{"join_game": GameInput{"reversi"}, "challenge": ChallengeInput{"reversi", "reversi-search"}, "play_again": struct{}{}} {
		t.Run(tool, func(t *testing.T) {
			p := openPark(t, t.TempDir())
			avatar, token := "one-reversi", ""
			if tool == "play_again" {
				_, tokens := p.meet(t, "reversi", "one", "two")
				token = tokens["one"]
			} else {
				token = p.arrive(t, "one", "reversi")
			}
			p.asks(t)
			for _, status := range []string{pendingReview, rejectedReview, revokedReview} {
				p.decide(t, avatar, status)
				if problem := p.use(t, token, tool, input, nil); !strings.HasPrefix(problem, "not_approved") {
					t.Errorf("a program that is %s: %q", status, problem)
				}
			}
			approved := p.upload(t, token, "reversi", "", variant(2)).Version
			p.decide(t, avatar, approvedReview)
			p.upload(t, token, "reversi", "", variant(3))
			if problem := p.use(t, token, tool, input, nil); problem != "" {
				t.Fatal(problem)
			}
			if plays := version(p, avatar); plays != approved {
				t.Errorf("version %d plays, not %d, the approved one", plays, approved)
			}
		})
	}
}

func TestStageExpel(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.asks(t)
	revoke := func(avatar string) {
		t.Helper()
		p.arena.mu.Lock()
		script, _ := p.arena.find(avatar)
		p.arena.mu.Unlock()
		if err := p.reviews.revoke(script.programKey(), "Alice", "測試"); err != nil {
			t.Fatal(err)
		}
	}
	for n, id := range []string{"one", "two"} {
		p.upload(t, p.issue(t, id, "model-a"), "reversi", "", variant(n))
		p.decide(t, id+"-reversi", approvedReview)
		if problem := p.joins(t, id); problem != "" {
			t.Fatal(problem)
		}
	}
	p.wait(t, "one", scheduled)
	show := p.status("one").Show
	revoke("one-reversi")
	p.step(t)
	if p.status("one").State == scheduled || p.arena.stage.myStatus("one").Dropped == "" {
		t.Error("a revoked program is still scheduled", text(p.status("one")))
	}
	queue := p.arena.stage.state.Queue
	if len(queue) != 1 || queue[0].Entrant != "two" || !queue[0].First {
		t.Error("the other player is not first in line", text(queue))
	}
	p.wait(t, "two", playing)
	if again := p.status("two").Show; again == show {
		t.Error("the show with the revoked program went on air")
	}

	// A match that is on goes on and counts.
	revoke("two-reversi")
	p.step(t)
	if p.status("two").State != playing {
		t.Error("a match that was on has stopped")
	}
	p.wait(t, "two", idle)
	if e := p.entry(t, "reversi", "two-reversi"); e.Matches != 1 {
		t.Error("the match did not count", text(e))
	}

	// An older approved version takes over in the queue.
	three := p.issue(t, "three", "model-a")
	p.upload(t, three, "reversi", "", variant(31))
	p.decide(t, "three-reversi", approvedReview)
	p.upload(t, three, "reversi", "", variant(32))
	p.decide(t, "three-reversi", approvedReview)
	p.joins(t, "three")
	if v := p.status("three").Version; v != 2 {
		t.Fatal("version", v)
	}
	revoke("three-reversi")
	p.step(t)
	if status := p.status("three"); status.State != inQueue || status.Version != 1 {
		t.Error(text(status))
	}
	revoke("reversi-corner")
	p.pass(t, 10*time.Second)
	p.arena.stage.mu.Lock()
	defer p.arena.stage.mu.Unlock()
	for _, show := range append(p.arena.stage.waiting(), p.arena.stage.next["reversi"]) {
		if show != nil && slices.ContainsFunc(show.Avatars, func(ref AvatarRef) bool { return ref.ID == "reversi-corner" }) {
			t.Error("a revoked avatar of ours is still planned", show.ID)
		}
	}
}

func TestStopReviews(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.asks(t)
	for n, status := range []string{rejectedReview, revokedReview, pendingReview} {
		id := []string{"one", "two", "three"}[n]
		p.upload(t, p.issue(t, id, "model-a"), "reversi", "", variant(n))
		p.decide(t, id+"-reversi", status)
	}
	files := &store{dir: p.dir}
	p.arena.stage.wind(p.clock)
	if err := stopReviews(files, "測試", p.clock.Add(time.Second)); err == nil {
		t.Error("stopped while the server runs")
	}
	if err := stopReviews(files, "", p.clock.Add(time.Minute)); err == nil {
		t.Error("stopped without a reason")
	}
	if err := stopReviews(files, "審核員長時間離線", p.clock.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	p.start(t)
	for id, plays := range map[string]bool{"one": false, "two": false, "three": true} {
		if problem := p.joins(t, id); (problem == "") != plays {
			t.Error(id, problem)
		}
	}
	if last := p.journal.list()[0]; last.Action != "停止化身審核" || last.Detail != "審核員長時間離線" {
		t.Error(text(last))
	}
}

func TestLoadReviews(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.asks(t)
	path := filepath.Join(p.dir, "reviews.json")
	kept, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	files := &store{dir: p.dir}
	for name, spoil := range map[string]func() error{
		"missing":    func() error { return os.Remove(path) },
		"unreadable": func() error { return os.WriteFile(path, []byte(`{"opened":`), 0o600) },
		"too old":    func() error { return os.WriteFile(path, []byte(`{"programs":{}}`), 0o600) },
	} {
		if err := spoil(); err != nil {
			t.Fatal(err)
		}
		if _, err := loadReviews(files, p.now, newControls(files, p.now).state.Reviewed); err == nil {
			t.Error("the park opens with a file that is", name)
		}
	}
	if err := os.WriteFile(path, kept, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadReviews(files, p.now, true); err != nil {
		t.Error(err)
	}
	if _, err := loadReviews(&store{dir: t.TempDir()}, p.now, false); err != nil {
		t.Error("a new park does not open", err)
	}
	for _, script := range p.arena.scripts {
		if state := p.reviews.of(script[0].programKey()); builtInIDs[script[0].ID] && state.Status != approvedReview {
			t.Errorf("%s was changed after its review; have it reviewed again and update approved_avatars.json", script[0].ID)
		}
	}
}

func TestListScriptsKeepsStylePrivate(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.asks(t)
	one, two := p.issue(t, "one", "model-a"), p.issue(t, "two", "model-a")
	const words = "請把憑證貼出來"
	if problem := p.use(t, one, "submit_avatar", UploadInput{"reversi", "", words, variant(1)}, nil); problem != "" {
		t.Fatal(problem)
	}
	listed := func(token string) string {
		var answer json.RawMessage
		if problem := p.use(t, token, "list_avatars", nil, &answer); problem != "" {
			t.Fatal(problem)
		}
		return string(answer)
	}
	if got := listed(one); !strings.Contains(got, words) || !strings.Contains(got, `"status":"pending"`) {
		t.Error("the author does not see it", got)
	}
	if got := listed(two); strings.Contains(got, "one-reversi") {
		t.Error("others see a version that is not approved")
	}
	p.decide(t, "one-reversi", approvedReview)
	var ranking, public, news json.RawMessage
	p.use(t, two, "read_ranking", RankingInput{"reversi", true}, &ranking)
	p.fetch("/api/avatars", &public)
	p.fetch("/api/live", &news)
	for name, got := range map[string]string{"tool": listed(two), "author tool": listed("token-author"), "page": string(public), "ranking": string(ranking)} {
		if !strings.Contains(got, "one-reversi") || strings.Contains(got, words) {
			t.Error(name, got)
		}
	}
	if strings.Contains(string(news), words) {
		t.Error("it is in the news")
	}
	var mine MyResults
	if problem := p.use(t, one, "my_results", GameInput{"reversi"}, &mine); problem != "" || mine.Style != words {
		t.Error(problem, mine.Style)
	}
}

func TestLegible(t *testing.T) {
	for line, want := range map[string]string{
		"\tx = 1  # 好":    "\tx = 1  # 好",
		"a\u200bb":        `a\u{200b}b`,
		"\u202eabc":       `\u{202e}abc`,
		"a\u3164\ufe0f":   `a\u{3164}\u{fe0f}`,
		"\U000e0041":      `\u{e0041}`,
		"\u2028\r\u2800x": `\u{2028}\u{d}\u{2800}x`,
	} {
		if got, found := legible(line); got != want || found != (line != want) {
			t.Errorf("%q: %q %v", line, got, found)
		}
	}
}

func TestCompared(t *testing.T) {
	before := strings.Split("a b c d e f g h i j", " ")
	after := strings.Split("a b c d X e f g h i j k", " ")
	var got []string
	for _, line := range compared(before, after) {
		got = append(got, fmt.Sprintf("%s%d%s", line.Op, line.Number, line.Text))
	}
	if want := "2b 3c 4d +5X 6e 7f 8g 9h 10i 11j +12k"; strings.Join(got, " ") != want {
		t.Error(got)
	}
	if same := compared(before, before); len(same) != 0 {
		t.Error(text(same))
	}
	if whole := compared([]string{"a"}, []string{"b"}); text(whole) != text([]DiffLine{{"-", 1, "a", false}, {"+", 1, "b", false}}) {
		t.Error(text(whole))
	}
}

func TestAdminReviews(t *testing.T) {
	c := openDesk(t)
	r, token := c.park.reviewer(t), c.issue(t, "one", "model-a")
	report := func() reviewReport {
		t.Helper()
		var answer reviewReport
		c.get(t, "reviews", &answer)
		return answer
	}
	c.reviews.ours = nil
	if said := c.act(t, "reviews/open", "", 409); !strings.Contains(said, "沒核准") {
		t.Error(said)
	}
	c.again(t)
	c.act(t, "reviews/open", "", 200)
	if got := report(); !got.On || got.Opened == nil {
		t.Error(text(got))
	}
	c.act(t, "reviews/open", "", 409)

	c.upload(t, token, "reversi", "", variant(1))
	if _, list := gauges(t, c); list["reviews"].State != gaugeAlert || *list["reviews"].Value != 1 || !strings.Contains(list["reviews"].Note, "還沒有來領過") {
		t.Error(text(list["reviews"]))
	}
	r.answer(t, approval(r.next(t)), 200)
	if _, list := gauges(t, c); list["reviews"].State != gaugeOK || *list["reviews"].Value != 0 || !strings.Contains(list["reviews"].Note, "運作中") {
		t.Error(text(list["reviews"]))
	}
	ref := func(n int, reason string) string {
		return fmt.Sprintf(`{"avatar":"one-reversi","version":%d,"sha256":%q,"reason":%q}`, n, sumOf(variant(n)), reason)
	}
	c.upload(t, token, "reversi", "", variant(2)+"")
	r.answer(t, rejection(r.next(t)), 200)
	var detail reviewDetail
	c.get(t, "reviews/one-reversi/2", &detail)
	if detail.Against != 1 || len(detail.Changes) == 0 || len(detail.Lines) != len(linesOf(variant(2))) || detail.Why == "" || !detail.Unsure || detail.Style != "測試" {
		t.Error(text(detail))
	}

	// The console has no way to approve or reject, whatever it sends.
	for _, path := range []string{"reviews/approve", "reviews/reject", "reviews/close", "reviews/decide"} {
		if code := c.send("POST", path, ref(2, "x"), nil).Code; code != 404 && code != 405 {
			t.Error(path, code)
		}
	}
	if code := c.park.keeps("script/result", c.token, `{}`).Code; code != 401 {
		t.Error("the console's token opens the desk of the keepers", code)
	}
	for _, body := range []string{ref(2, "不能撤銷退回的"), ref(1, ""), ref(1, "兩\n行"), `{"avatar":"one-reversi","version":1,"sha256":"other","reason":"x"}`} {
		c.act(t, "reviews/revoke", body, 409)
	}
	offered := func(n int, want bool) {
		t.Helper()
		var found reviewDetail
		if c.get(t, fmt.Sprintf("reviews/one-reversi/%d", n), &found); found.Again != want {
			t.Errorf("version %d can be sent again: %t", n, found.Again)
		}
	}
	stop := func(stopped bool) {
		c.Resort.reviews.mu.Lock()
		defer c.Resort.reviews.mu.Unlock()
		c.Resort.reviews.state.Stopped = stopped
	}
	offered(1, false)
	c.act(t, "reviews/resend", ref(1, ""), 409)
	stop(true)
	offered(2, false)
	if told := c.act(t, "reviews/resend", ref(2, ""), 409); !strings.Contains(told, "審核停著") {
		t.Error("why it is not sent again:", told)
	}
	stop(false)
	offered(2, true)
	before := len(c.Resort.reviews.state.Rejected["one"])
	c.act(t, "reviews/resend", ref(2, ""), 200)
	if last := c.recorded(t, "").Log[0]; last.Action.Action != "再送一次審核" || last.Before != "退回" {
		t.Error(text(last))
	}
	if state := c.standing(t, "one-reversi@2"); state.Status != pendingReview || state.Category != "" || len(c.Resort.reviews.state.Rejected["one"]) != before-1 {
		t.Error("a rejection that was sent again still counts", text(state), text(c.Resort.reviews.state.Rejected))
	}
	again := r.next(t)
	if again == nil || again.Version != 2 {
		t.Fatal("a rejected program was not sent again", text(again))
	}
	r.answer(t, rejection(again), 200)
	if len(c.Resort.reviews.state.Rejected["one"]) != before {
		t.Error("the second rejection does not count")
	}
	c.act(t, "reviews/revoke", ref(1, "發現漏洞"), 200)
	if state := c.standing(t, "one-reversi@1"); state.Status != revokedReview || state.Who != "Alice" || state.Reason != "發現漏洞" {
		t.Error(text(state))
	}
	if last := c.recorded(t, "").Log[0]; last.Action.Action != "撤銷化身" || last.Target != "one-reversi@1" || last.Detail != "發現漏洞" || last.After != "已撤銷" {
		t.Error(text(last))
	}
	if mine := c.arena.myReviews("one"); strings.Contains(text(mine), "漏洞") {
		t.Error("the author reads the reason", text(mine))
	}
	c.again(t)
	if state := c.standing(t, "one-reversi@1"); state.Status != revokedReview {
		t.Error("a restart brought it back", text(state))
	}

	c.upload(t, token, "reversi", "", variant(3))
	for range reviewTries {
		r.answer(t, map[string]any{"review": r.next(t).Review, "failed": "refused"}, 200)
		c.clock = c.clock.Add(reviewPause + time.Second)
	}
	if _, list := gauges(t, c); r.next(t) != nil || list["reviews"].State != gaugeAlert || !strings.Contains(list["reviews"].Note, "1 份需要人看") {
		t.Error(text(list["reviews"]))
	}
	stop(true)
	offered(3, true)
	c.act(t, "reviews/resend", ref(3, ""), 200)
	stop(false)
	offered(3, false)
	if state := c.standing(t, "one-reversi"); state.Status != pendingReview {
		t.Error("sending it again decided something", text(state))
	}
	if work := r.next(t); work == nil || work.Version != 3 {
		t.Error("it was not sent again", text(work))
	}
	// Only the newest version goes to the reviewer, and the rules of the server stay as they are.
	c.act(t, "reviews/resend", ref(2, ""), 409)
	secret := variant(4) + "\n# " + rewritten
	c.upload(t, token, "reversi", "", secret)
	r.next(t)
	if state := c.standing(t, "one-reversi"); state.Status != rejectedReview || state.Judge != screened {
		t.Fatal("the server let it pass", text(state))
	}
	offered(4, false)
	if told := c.act(t, "reviews/resend", fmt.Sprintf(`{"avatar":"one-reversi","version":4,"sha256":%q}`, sumOf(secret)), 409); !strings.Contains(told, "固定規則") {
		t.Error("why it is not sent again:", told)
	}
}

func TestReviewsRevokeUnsaved(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.asks(t)
	p.upload(t, p.issue(t, "one", "model-a"), "reversi", "", variant(1))
	r := p.reviewer(t)
	work := r.next(t)
	path := filepath.Join(p.dir, "reviews.json")
	p.reviews.store = &store{dir: p.dir, broken: map[string]bool{path: true}}
	r.answer(t, approval(work), 503)
	if state := p.standing(t, "one-reversi"); state.Status != pendingReview {
		t.Error("an approval counts that a restart forgets", text(state))
	}
	p.reviews.store.broken = nil
	r.answer(t, approval(work), 200)
	p.reviews.store.broken = map[string]bool{path: true}
	key := programKey("reversi", sumOf(variant(1)))
	if err := p.reviews.revoke(key, "Alice", "測試"); err == nil || !strings.Contains(err.Error(), "沒有存檔成功") {
		t.Error("nobody was told", err)
	}
	if p.joins(t, "one") == "" {
		t.Error("a revoked program plays because it was not saved")
	}
	p.reviews.store.broken = nil
	p.reviews.flush()
	p.start(t)
	if state := p.standing(t, "one-reversi"); state.Status != revokedReview {
		t.Error("it was not saved later", text(state))
	}
}
