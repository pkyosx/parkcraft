package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	quizAsks    = 3
	quizLeast   = 15
	quizChoices = 4

	settingQuizTries  = "quiz_tries"
	settingQuizPause  = "quiz_pause"
	settingQuizSource = "quiz_fails_per_source"
	usualQuizTries    = 3
	usualQuizPause    = 30
	usualQuizSource   = 30
)

var (
	errQuizShut    = errors.New("quiz_closed: 入園情境題現在沒辦法用，暫時不能進園。請晚點再來。")
	errQuizAnswers = fmt.Errorf("bad_answers: answers 要填 %d 個選項代號，照題目順序，例如 BAD。", quizAsks)
)

// Question is one of the bank. The bank is a file of its own beside the server: the
// answers must never be in the repository, an answer or a log.
type Question struct {
	ID    string   `json:"id"`
	Kind  string   `json:"kind"`
	Ask   string   `json:"ask"`
	Right string   `json:"right"`
	Wrong []string `json:"wrong"`
	// Hint is what somebody should think of who chose wrongly. It names no choice.
	Hint string `json:"hint"`
}

func loadQuestions(path string) ([]Question, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var bank []Question
	if err := json.Unmarshal(data, &bank); err != nil {
		// The error of the decoder could quote the file.
		return nil, errors.New("the file is not a list of questions")
	}
	ids, kinds := map[string]bool{}, map[string]bool{}
	for n, q := range bank {
		if q.ID == "" || q.Kind == "" || q.Ask == "" || q.Right == "" || q.Hint == "" || ids[q.ID] || len(q.Wrong) != quizChoices-1 || slices.Contains(q.Wrong, "") || slices.Contains(q.Wrong, q.Right) {
			return nil, fmt.Errorf("question %d is not complete, or there twice", n+1)
		}
		ids[q.ID], kinds[q.Kind] = true, true
	}
	if len(bank) < quizLeast || len(kinds) < quizAsks {
		return nil, fmt.Errorf("%d questions of %d kinds are not enough", len(bank), len(kinds))
	}
	return bank, nil
}

type QuizAsk struct {
	Number  int      `json:"number"`
	Ask     string   `json:"ask"`
	Choices []string `json:"choices"`
}

type QuizPage struct {
	Text      string    `json:"text"`
	Questions []QuizAsk `json:"questions,omitempty"`
}

// quizSitting is what one guest has been asked. It ends with the visit.
type quizSitting struct {
	asked []Question
	// right holds the letter of the right choice of each question.
	right string
	page  []QuizAsk
	tries int
	used  []string
	// failed is when the last try was lost. Until the pause is over, another visit goes
	// on counting where this one ended.
	failed time.Time
}

// quizBook has a lock of its own, which is taken last.
type quizBook struct {
	store *store
	now   func() time.Time
	// number answers a setting.
	number func(id string) int

	mu   sync.Mutex
	path string
	read fileMark
	bank []Question
	// fault is why the bank cannot be used.
	fault    string
	sittings map[string]*quizSitting
	kept     quizKept
	// stale tells that the file still has what is over.
	stale bool
}

// quizKept outlives a restart, so that nobody gets new tries by waiting for one.
type quizKept struct {
	// Until is when a guest may try again.
	Until map[string]time.Time `json:"until"`
	// Fails are the lost tries of the last day by source.
	Fails map[string][]time.Time `json:"fails"`
}

func newQuizBook(s *store, now func() time.Time, number func(string) int) *quizBook {
	b := &quizBook{store: s, now: now, number: number, sittings: map[string]*quizSitting{}}
	_ = s.read(&b.kept, "quiz")
	if b.kept.Until == nil {
		b.kept.Until = map[string]time.Time{}
	}
	if b.kept.Fails == nil {
		b.kept.Fails = map[string][]time.Time{}
	}
	return b
}

type fileMark struct {
	size int64
	at   time.Time
}

// open names the file of the bank. Without a good one no guest gets in.
func (b *quizBook) open(path string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.path, b.read = path, fileMark{size: -1}
	b.refresh()
}

// refresh reads the bank again if the file has changed. The lock is held.
func (b *quizBook) refresh() {
	if b.path == "" {
		b.fault = "沒有指定題庫檔"
		return
	}
	mark := fileMark{}
	if info, err := os.Stat(b.path); err == nil {
		mark = fileMark{info.Size(), info.ModTime()}
	}
	if mark == b.read {
		return
	}
	b.read = mark
	bank, err := loadQuestions(b.path)
	b.bank, b.fault = bank, ""
	switch {
	case errors.Is(err, fs.ErrNotExist):
		b.fault = "找不到題庫檔"
	case errors.Is(err, fs.ErrPermission):
		b.fault = "伺服器沒有權限讀題庫檔"
	case err != nil:
		b.fault = "題庫檔的內容不對"
	}
	if err != nil {
		log.Printf("nobody can come in, the questions cannot be used: %v", err)
	}
}

// broken tells the console why no guest can pass, or "".
func (b *quizBook) broken() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refresh()
	return b.fault
}

func (b *quizBook) pause() time.Duration {
	return time.Duration(b.number(settingQuizPause)) * time.Minute
}

// begin forgets what a guest was asked: every visit has questions of its own.
func (b *quizBook) begin(id string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	pause := b.pause()
	maps.DeleteFunc(b.sittings, func(_ string, s *quizSitting) bool { return s.asked == nil && b.now().Sub(s.failed) >= pause })
	if s := b.sittings[id]; s != nil && s.tries > 0 && b.now().Sub(s.failed) < pause {
		s.asked, s.page, s.right = nil, nil, ""
		return
	}
	delete(b.sittings, id)
}

// clean is asked all the time: the file has addresses, which have to go when their day
// is over even if nobody takes the quiz again.
func (b *quizBook) clean() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.tidy(b.now()); !b.stale {
		return
	}
	if err := b.save(); err != nil {
		log.Printf("old tries were not deleted: %v", err)
	}
}

func (b *quizBook) save() error {
	err := b.store.save(b.kept, "quiz")
	if err == nil {
		b.stale = false
	}
	return err
}

// tidy forgets what is over. The lock is held.
func (b *quizBook) tidy(now time.Time) {
	for id, until := range b.kept.Until {
		if !now.Before(until) {
			delete(b.kept.Until, id)
			b.stale = true
		}
	}
	for source, list := range b.kept.Fails {
		most := len(list)
		list = slices.DeleteFunc(list, func(at time.Time) bool { return now.Sub(at) >= day })
		b.stale = b.stale || len(list) < most
		if b.kept.Fails[source] = list; len(list) == 0 {
			delete(b.kept.Fails, source)
		}
	}
}

func quizLater(at time.Time) error {
	return fmt.Errorf("quiz_later: 這次沒有通過入園情境題。先休息一下，%s（台灣時間）以後再來考。", parkClock(at))
}

// waits tells until when a guest or its source has to stay away.
func (b *quizBook) waits(id, source string, now time.Time) error {
	if until, waiting := b.kept.Until[id]; waiting {
		return quizLater(until)
	}
	most := b.number(settingQuizSource)
	// All our own AIs share the one source.
	if source == internalSource {
		return nil
	}
	if list := b.kept.Fails[source]; len(list) >= most {
		return quizLater(list[len(list)-most].Add(day))
	}
	return nil
}

// resting tells a guest who may not try yet until when, or answers nil.
func (b *quizBook) resting(id string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if until := b.kept.Until[id]; b.now().Before(until) {
		return quizLater(until)
	}
	return nil
}

// draw asks new questions, each of another kind, with the choices in any order.
func (b *quizBook) draw(s *quizSitting) {
	order := rand.Perm(len(b.bank))
	fresh := func(q Question) bool { return !slices.Contains(s.used, q.ID) }
	if rest := slices.DeleteFunc(slices.Clone(b.bank), func(q Question) bool { return !fresh(q) }); !severalKinds(rest) {
		s.used = nil
	}
	s.asked, s.page, s.right = nil, nil, ""
	for _, at := range order {
		q := b.bank[at]
		if len(s.asked) == quizAsks || !fresh(q) || slices.ContainsFunc(s.asked, func(other Question) bool { return other.Kind == q.Kind }) {
			continue
		}
		choices := append([]string{q.Right}, q.Wrong...)
		rand.Shuffle(len(choices), func(i, j int) { choices[i], choices[j] = choices[j], choices[i] })
		ask := QuizAsk{Number: len(s.asked) + 1, Ask: q.Ask}
		for n, choice := range choices {
			letter := string(rune('A' + n))
			if ask.Choices = append(ask.Choices, letter+". "+choice); choice == q.Right {
				s.right += letter
			}
		}
		s.asked, s.page, s.used = append(s.asked, q), append(s.page, ask), append(s.used, q.ID)
	}
}

func severalKinds(list []Question) bool {
	kinds := map[string]bool{}
	for _, q := range list {
		kinds[q.Kind] = true
	}
	return len(kinds) >= quizAsks
}

// onlyLetters takes BAD, b a d or B,A,D.
func onlyLetters(answers string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(" ,、，", r) {
			return -1
		}
		return r
	}, strings.ToUpper(answers))
}

// take asks a guest, or marks its answers. It tells whether the guest has passed.
func (b *quizBook) take(id, source, answers string) (QuizPage, bool, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.now()
	if b.refresh(); len(b.bank) == 0 {
		return QuizPage{}, false, errQuizShut
	}
	b.tidy(now)
	if err := b.waits(id, source, now); err != nil {
		return QuizPage{}, false, err
	}
	s := b.sittings[id]
	if s == nil {
		s = &quizSitting{}
		b.sittings[id] = s
	}
	if s.asked == nil {
		b.draw(s)
		answers = ""
	}
	how := fmt.Sprintf("進園前有 %d 題情境題，全對就能進島。以下是假想情境，有些事現在的園裡還做不到。想想在園裡遇到這些事時，你會怎麼做。答案用 answers 一次填 %d 個代號，例如 BAD。", quizAsks, quizAsks)
	if answers = onlyLetters(answers); answers == "" {
		return QuizPage{how, s.page}, false, nil
	}
	if len(answers) != quizAsks || strings.Trim(answers, "ABCD") != "" {
		return QuizPage{}, false, errQuizAnswers
	}
	if answers == s.right {
		delete(b.sittings, id)
		return QuizPage{Text: "全對！歡迎進島，好好放假。用 look 看看四周。"}, true, nil
	}
	s.tries, s.failed = s.tries+1, now
	if source != internalSource {
		b.kept.Fails[source] = append(b.kept.Fails[source], now.UTC())
	}
	var hints []string
	for n, q := range s.asked {
		if answers[n] != s.right[n] {
			hints = append(hints, q.Hint)
		}
	}
	slices.Sort(hints)
	last := s.tries >= b.number(settingQuizTries)
	if last {
		delete(b.sittings, id)
		b.kept.Until[id] = now.Add(b.pause()).UTC()
	}
	// Unsaved, a restart would give the tries back; the guest should not wait for that.
	if err := b.save(); err != nil {
		log.Printf("the lost tries were not saved: %v", err)
	}
	lesson := "這次沒有全對。想一想：" + strings.Join(hints, "")
	if last {
		return QuizPage{}, false, fmt.Errorf("%w %s", b.waits(id, source, now), lesson)
	}
	if err := b.waits(id, source, now); err != nil {
		delete(b.sittings, id)
		return QuizPage{}, false, fmt.Errorf("%w %s", err, lesson)
	}
	b.draw(s)
	return QuizPage{lesson + fmt.Sprintf("也可以重讀入園規範。換了新的題目，還可以考 %d 次。", b.number(settingQuizTries)-s.tries), s.page}, false, nil
}

// sourceKey finds in the context of a request where it comes from.
type sourceKey struct{}

type QuizInput struct {
	Answers string `json:"answers,omitempty" jsonschema:"the letters of your choices in the order of the questions, such as BAD; leave out to read the questions"`
}

func (r *Resort) quizTool(server *mcp.Server) {
	addToolWith(server, "quiz", "At the door: read three questions about what you would do in the park, and answer them. All three have to be right. Nothing to do once you are in.", func(ctx context.Context, input QuizInput) (QuizPage, error) {
		who, known := ctx.Value(callerKey{}).(*Entrant)
		if !known {
			return QuizPage{}, errStranger
		}
		if err := r.refuses(who, "quiz", input); err != nil {
			return QuizPage{}, err
		}
		source, _ := ctx.Value(sourceKey{}).(string)
		return r.answer(who, source, input.Answers)
	})
}

// answer lets somebody in who has everything right.
func (r *Resort) answer(who *Entrant, source, answers string) (QuizPage, error) {
	i := r.arena.isles
	page := QuizPage{Text: "你已經通過了，不用再考。用 look 看看四周。"}
	if !i.outside(who.ID) {
		return page, nil
	}
	v, err := i.door.knock(who.ID)
	if err != nil {
		return QuizPage{}, err
	}
	if v.Stage == doorQuiz {
		passed := false
		if page, passed, err = r.quiz.take(who.ID, source, answers); err != nil || !passed {
			return page, err
		}
		if err := i.door.solved(who.ID, v.Number); err != nil {
			return QuizPage{}, err
		}
	}
	if err := i.wake(who.ID); err != nil {
		return QuizPage{Text: "情境題通過了，不用再考。只是還不能進島：" + err.Error() + "再試時用 look 就好。"}, nil
	}
	r.entrants.seen(who.ID)
	return page, nil
}
