package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func sampleQuestions(n int) []Question {
	var bank []Question
	for i := range n {
		bank = append(bank, Question{ID: fmt.Sprintf("q%d", i), Kind: fmt.Sprintf("kind%d", i%5), Ask: fmt.Sprintf("ask%d?", i), Right: fmt.Sprintf("SECRET-%d", i), Wrong: []string{"w1", "w2", "w3"}, Hint: fmt.Sprintf("hint%d。", i)})
	}
	return bank
}

func bankFile(t *testing.T, bank any) string {
	t.Helper()
	data, err := json.Marshal(bank)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "bank.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

type quizTable struct {
	*quizBook
	clock time.Time
	dir   string
}

func openQuiz(t *testing.T, dir string, clock time.Time) *quizTable {
	t.Helper()
	q := &quizTable{clock: clock, dir: dir}
	q.quizBook = newQuizBook(&store{dir: dir}, func() time.Time { return q.clock }, func(id string) int {
		return map[string]int{settingQuizTries: usualQuizTries, settingQuizPause: usualQuizPause, settingQuizSource: 7}[id]
	})
	q.open(bankFile(t, sampleQuestions(quizLeast)))
	return q
}

// letter finds the choice with some text in it.
func (a QuizAsk) letter(right bool) string {
	at := slices.IndexFunc(a.Choices, func(c string) bool { return strings.Contains(c, "SECRET") == right })
	return a.Choices[at][:1]
}

func answersTo(page QuizPage, right bool) string {
	var list string
	for n, ask := range page.Questions {
		list += ask.letter(right || n > 0)
	}
	return list
}

func TestQuizBookTake(t *testing.T) {
	dir := t.TempDir()
	q := openQuiz(t, dir, time.Now())
	ask := func(id, source, answers string) QuizPage {
		t.Helper()
		page, passed, err := q.take(id, source, answers)
		if err != nil || passed {
			t.Fatal(id, answers, passed, err)
		}
		return page
	}
	refused := func(id, source, answers, want string) string {
		t.Helper()
		page, passed, err := q.take(id, source, answers)
		if err == nil || passed || !strings.HasPrefix(err.Error(), want) {
			t.Fatalf("%s: %s %v %v, not %s", id, text(page), passed, err, want)
		}
		return err.Error()
	}
	first := ask("one", "a", "ABC")
	if len(first.Questions) != quizAsks || text(ask("one", "a", "")) != text(first) {
		t.Error("the questions change while somebody thinks:", text(first))
	}
	for _, bad := range []string{"A", "ABCD", "ABE", "1 2 3", "SECRET"} {
		refused("one", "a", bad, "bad_answers")
	}
	right := answersTo(first, true)
	if _, passed, err := q.take("one", "a", strings.ToLower(strings.Join(strings.Split(right, ""), ", "))); !passed || err != nil {
		t.Error("the right answers do not pass:", err)
	}
	if again := ask("one", "a", right); len(again.Questions) != quizAsks {
		t.Error("another visit has no questions")
	}

	page := ask("two", "b", "")
	next := ask("two", "b", answersTo(page, false))
	if !strings.Contains(next.Text, "沒有全對") || !strings.Contains(next.Text, "hint") || strings.Contains(next.Text, "SECRET") || strings.Contains(next.Text, page.Questions[0].Ask) {
		t.Error("told after a lost try:", next.Text)
	}
	for _, old := range page.Questions {
		if slices.ContainsFunc(next.Questions, func(n QuizAsk) bool { return n.Ask == old.Ask }) {
			t.Error("asked again:", old.Ask)
		}
	}
	next = ask("two", "b", answersTo(next, false))
	refused("two", "b", answersTo(next, false), "quiz_later")
	refused("two", "b", "", "quiz_later")
	q = openQuiz(t, dir, q.clock)
	refused("two", "b", "", "quiz_later")
	q.clock = q.clock.Add(usualQuizPause * time.Minute)
	ask("two", "b", "")

	for n := range 4 {
		id := fmt.Sprintf("new-%d", n)
		page := ask(id, "b", "")
		if n < 3 {
			ask(id, "b", answersTo(page, false))
		} else {
			refused(id, "b", answersTo(page, false), "quiz_later")
		}
	}
	refused("newest", "b", "", "quiz_later")
	ask("elsewhere", "c", "")
	q.clock = q.clock.Add(day)
	ask("newest", "b", "")
}

func TestQuizBookBegin(t *testing.T) {
	q := openQuiz(t, t.TempDir(), time.Now())
	lose := func() (QuizPage, error) {
		t.Helper()
		q.begin("one")
		page, _, err := q.take("one", "a", "")
		if err != nil {
			t.Fatal(err)
		}
		page, _, err = q.take("one", "a", answersTo(page, false))
		return page, err
	}
	for range usualQuizTries - 1 {
		if _, err := lose(); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := lose(); err == nil || !strings.HasPrefix(err.Error(), "quiz_later") {
		t.Error("leaving and coming back gives new tries:", err)
	}
	q.clock = q.clock.Add(usualQuizPause * time.Minute)
	if page, err := lose(); err != nil || !strings.Contains(page.Text, fmt.Sprintf("還可以考 %d 次", usualQuizTries-1)) {
		t.Error("the tries do not come back after the pause:", page.Text, err)
	}
}

func TestQuizBookClean(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.quiz.open(bankFile(t, sampleQuestions(quizLeast)))
	const address = "203.0.113.77"
	kept := func() string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(p.dir, "quiz.json"))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	page, _, err := p.quiz.take("one", address, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := p.quiz.take("one", address, answersTo(page, false)); err != nil || !strings.Contains(kept(), address) {
		t.Fatal("a lost try is not kept", err)
	}
	p.clock = p.clock.Add(day - time.Second)
	if p.arena.stage.tendCrowd(p.clock); !strings.Contains(kept(), address) {
		t.Error("forgotten too early")
	}
	p.start(t)
	p.clock = p.clock.Add(time.Second)
	if p.arena.stage.tendCrowd(p.clock); strings.Contains(kept(), address) {
		t.Error("the address stays on file when nobody takes the quiz again:", kept())
	}
}

func TestQuizBookRefresh(t *testing.T) {
	q := openQuiz(t, t.TempDir(), time.Now())
	good := q.path
	var said bytes.Buffer
	log.SetOutput(&said)
	defer log.SetOutput(os.Stderr)
	put := func(data string) {
		t.Helper()
		if err := os.WriteFile(good, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	asks := func() error { _, _, err := q.take("one", "a", ""); return err }
	kept, err := os.ReadFile(good)
	if err != nil {
		t.Fatal(err)
	}
	if q.broken() != "" || asks() != nil {
		t.Fatal(q.broken())
	}
	put("[]")
	if q.broken() != "題庫檔的內容不對" || asks() != errQuizShut {
		t.Error("a bad file:", q.broken(), asks())
	}
	if err := os.Remove(good); err != nil {
		t.Fatal(err)
	}
	if q.broken() != "找不到題庫檔" || asks() != errQuizShut {
		t.Error("no file:", q.broken(), asks())
	}
	put(string(kept))
	if q.broken() != "" || asks() != nil {
		t.Error("a good file is not taken up without a restart:", q.broken(), asks())
	}
}

func TestQuizBookDraw(t *testing.T) {
	q := openQuiz(t, t.TempDir(), time.Now())
	places, asked := map[string]bool{}, map[string]bool{}
	for range 300 {
		s := &quizSitting{}
		q.draw(s)
		kinds := map[string]bool{}
		for n, one := range s.asked {
			kinds[one.Kind], asked[one.ID], places[s.right[n:n+1]] = true, true, true
			if !strings.HasSuffix(s.page[n].Choices[s.right[n]-'A'], one.Right) {
				t.Fatal("the wrong choice counts as right")
			}
		}
		if len(kinds) != quizAsks {
			t.Fatal("not every question is of another kind")
		}
	}
	if len(places) != quizChoices || len(asked) != quizLeast {
		t.Error("the order or the questions are not random:", places, len(asked))
	}
}

func TestLoadQuestions(t *testing.T) {
	bank := sampleQuestions(quizLeast)
	if _, err := loadQuestions(bankFile(t, bank)); err != nil {
		t.Error(err)
	}
	twice, empty, few := slices.Clone(bank), slices.Clone(bank), slices.Clone(bank)
	twice[1].ID, empty[2].Hint, few[3].Wrong = twice[0].ID, "", []string{"w1"}
	var said bytes.Buffer
	log.SetOutput(&said)
	defer log.SetOutput(os.Stderr)
	for name, wrong := range map[string]any{"too few": bank[1:], "twice": twice, "without a hint": empty, "too few choices": few, "not a list": "SECRET-1"} {
		q := openQuiz(t, t.TempDir(), time.Now())
		q.open(bankFile(t, wrong))
		if _, passed, err := q.take("one", "a", ""); err != errQuizShut || passed {
			t.Errorf("%s: %v", name, err)
		}
	}
	if !strings.Contains(said.String(), "nobody can come in") || strings.Contains(said.String(), "SECRET") {
		t.Error("the log says", said.String())
	}
}
