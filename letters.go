package main

import (
	"crypto/rand"
	"encoding/base32"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	letterSwitch = "letters"
	letterLimit  = 500
	// letterLife is told to people on the page about privacy. It counts from when
	// somebody at the console was done with a letter.
	letterLife = 90 * day

	letterSpan      = day
	lettersEach     = 3
	lettersSource   = 10
	lettersPark     = 200
	mostOpenLetters = 2000
	// Whoever is in jail has places of their own, so that nobody can take away their
	// only way to object by filling the park.
	lettersHeld    = 50
	mostHeldOpen   = 200
	mostReplies    = 10
	letterCodeSize = 10
	// letterNotice names the promise in web/letter.html, that an AI may help.
	letterNotice = "ai-helper-1"
)

// Letter is what a person wrote to those who run the park. The AIs on
// the islands must never read any of it: no tool, event, guide or log may have the text.
// The AI that runs the park can, through the console.
type Letter struct {
	ID     string    `json:"id"`
	Viewer string    `json:"viewer"`
	Source string    `json:"source"`
	At     time.Time `json:"at"`
	Text   string    `json:"text"`
	// Code is the hash of what opens the letter in another browser.
	Code    string        `json:"code"`
	Held    bool          `json:"held,omitempty"`
	Read    time.Time     `json:"read,omitzero"`
	Done    time.Time     `json:"done,omitzero"`
	Replies []LetterReply `json:"replies,omitempty"`
	// Notice names what the page said about who reads it when it was written. It is empty
	// if the page did not name it.
	Notice string `json:"notice,omitempty"`
}

type LetterReply struct {
	At   time.Time `json:"at"`
	By   string    `json:"by"`
	Text string    `json:"text"`
}

// posted is left of a letter for the limits, also after it was deleted.
type posted struct {
	At     time.Time `json:"at"`
	Viewer string    `json:"viewer,omitempty"`
	Source string    `json:"source"`
	Held   bool      `json:"held,omitempty"`
}

type lettersState struct {
	Last    int      `json:"last"`
	Letters []Letter `json:"letters"`
	Posted  []posted `json:"posted"`
}

// letters is kept in one file that backups leave out: else a letter would stay in
// them after it was deleted.
type letters struct {
	store   *store
	now     func() time.Time
	viewers *viewers
	open    func() bool
	help    helplines

	mu    sync.Mutex
	state lettersState
	// misses counts wrong codes by source.
	misses tanks
}

// codePace is far more than anybody needs who mistypes a code.
var codePace = Pace{Rate: 10. / 3600, Burst: 10}

func loadLetters(s *store, viewers *viewers, now func() time.Time) *letters {
	l := &letters{store: s, now: now, viewers: viewers, open: func() bool { return true }, help: helplines{"1925", "119"}, misses: tanks{}}
	if err := s.read(&l.state, "letters"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("letters: %v", err)
	}
	return l
}

var (
	errNoLetter    = errors.New("no such letter")
	errLettersFull = errors.New("too many letters wait for an answer")
)

// lettersSent is told to somebody who has to wait before the next letter.
type lettersSent struct {
	who   string
	most  int
	until time.Time
	wait  time.Duration
}

func (lettersSent) Error() string { return "too many letters today" }

// fitLetter keeps the lines, but nothing that cannot be seen or turns the text.
func fitLetter(text string) (string, error) {
	if !utf8.ValidString(text) {
		return "", told("內容有讀不懂的字元，請重新輸入。")
	}
	var lines []string
	for line := range strings.Lines(strings.ReplaceAll(text, "\r", "\n")) {
		line = tidyLine(line)
		if line != "" || len(lines) > 0 && lines[len(lines)-1] != "" {
			lines = append(lines, line)
		}
	}
	text = strings.TrimSpace(strings.Join(lines, "\n"))
	switch n := utf8.RuneCountInString(text); {
	case n == 0:
		return "", told("請先寫下你想說的話。")
	case n > letterLimit:
		return "", told(fmt.Sprintf("最多 %d 個字，現在是 %d 個字。", letterLimit, n))
	}
	return text, nil
}

var letterCodes = base32.NewEncoding("23456789ABCDEFGHJKLMNPQRSTUVWXYZ").WithPadding(base32.NoPadding)

func newLetterCode() string {
	secret := make([]byte, letterCodeSize)
	_, _ = rand.Read(secret)
	code := letterCodes.EncodeToString(secret)
	return code[:4] + "-" + code[4:8] + "-" + code[8:12] + "-" + code[12:]
}

func hashOfCode(code string) string {
	return hashOf("letter " + strings.Map(func(r rune) rune {
		if r == '-' || r == ' ' {
			return -1
		}
		return r
	}, strings.ToUpper(code)))
}

// change works on a copy and saves it before it counts. The lock is held.
func (l *letters) change(edit func(state *lettersState) error) error {
	state := l.state
	state.Letters, state.Posted = slices.Clone(state.Letters), slices.Clone(state.Posted)
	if err := edit(&state); err != nil {
		return err
	}
	if err := l.store.save(state, "letters"); err != nil {
		log.Printf("letters were not saved: %v", err)
		return errStays
	}
	l.state = state
	return nil
}

// next tells when somebody may write again, and which limit is in the way.
func (s *lettersState) next(now time.Time, me posted) (wait lettersSent, full bool) {
	check := func(who string, most int, counts func(posted) bool) {
		var times []time.Time
		for _, p := range s.Posted {
			if now.Sub(p.At) < letterSpan && counts(p) {
				times = append(times, p.At)
			}
		}
		if len(times) < most {
			return
		}
		if until := times[len(times)-most].Add(letterSpan); until.After(wait.until) {
			wait, full = lettersSent{who, most, until, until.Sub(now)}, true
		}
	}
	if me.Viewer != "" {
		check("你", lettersEach, func(p posted) bool { return p.Viewer == me.Viewer })
	}
	if me.Source != "" {
		check("你的網路", lettersSource, func(p posted) bool { return p.Source == me.Source })
	}
	most := lettersPark
	if me.Held {
		most = lettersHeld
	}
	check("整座樂園", most, func(p posted) bool { return p.Held == me.Held })
	return wait, full
}

func (s *lettersState) full(held bool) bool {
	open := 0
	for _, x := range s.Letters {
		if x.Done.IsZero() && x.Held == held {
			open++
		}
	}
	return held && open >= mostHeldOpen || !held && open >= mostOpenLetters
}

func (l *letters) send(viewer, source, text, notice string) (code string, err error) {
	if notice != letterNotice {
		notice = ""
	}
	held := l.viewers.held(viewer)
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now().UTC()
	me := posted{At: now, Viewer: viewer, Source: source, Held: held}
	if wait, full := l.state.next(now, me); full {
		return "", wait
	}
	if l.state.full(held) {
		return "", errLettersFull
	}
	code = newLetterCode()
	return code, l.change(func(state *lettersState) error {
		state.Last++
		state.Posted = append(state.Posted, me)
		state.Letters = append(state.Letters, Letter{ID: "n" + strconv.Itoa(state.Last), Viewer: viewer, Source: source, At: now, Text: text, Code: hashOfCode(code), Held: held, Notice: notice})
		return nil
	})
}

// forget deletes the letters of a viewer. That they were sent still counts for the
// network and the park.
func (l *letters) forget(viewer string) error {
	return l.remove(func(x Letter) bool { return viewer != "" && x.Viewer == viewer }, viewer)
}

func (l *letters) remove(gone func(Letter) bool, viewer string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !slices.ContainsFunc(l.state.Letters, gone) && (viewer == "" || !slices.ContainsFunc(l.state.Posted, func(p posted) bool { return p.Viewer == viewer })) {
		return nil
	}
	return l.change(func(state *lettersState) error {
		state.Letters = slices.DeleteFunc(state.Letters, gone)
		for i := range state.Posted {
			if viewer != "" && state.Posted[i].Viewer == viewer {
				state.Posted[i].Viewer = ""
			}
		}
		return nil
	})
}

func (l *letters) tidy(now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	old := func(x Letter) bool { return !x.Done.IsZero() && now.Sub(x.Done) >= letterLife }
	past := func(p posted) bool { return now.Sub(p.At) >= letterSpan }
	if !slices.ContainsFunc(l.state.Letters, old) && !slices.ContainsFunc(l.state.Posted, past) {
		return
	}
	_ = l.change(func(state *lettersState) error {
		state.Letters, state.Posted = slices.DeleteFunc(state.Letters, old), slices.DeleteFunc(state.Posted, past)
		return nil
	})
}

// SentLetter is a letter as its author gets it, who never learns who replied.
type SentLetter struct {
	ID      string       `json:"id"`
	At      time.Time    `json:"at"`
	Text    string       `json:"text"`
	Done    bool         `json:"done"`
	Replies []SentLetter `json:"replies,omitempty"`
}

func (x Letter) forAuthor() SentLetter {
	sent := SentLetter{ID: x.ID, At: x.At, Text: x.Text, Done: !x.Done.IsZero()}
	for _, r := range x.Replies {
		sent.Replies = append(sent.Replies, SentLetter{At: r.At, Text: r.Text})
	}
	return sent
}

// has tells whether a viewer wrote a letter that is still kept.
func (l *letters) has(viewer string) bool {
	return viewer != "" && len(l.of(func(x Letter) bool { return x.Viewer == viewer })) > 0
}

// wrongCodes is told to a source that guessed too often.
type wrongCodes struct{ wait time.Duration }

func (wrongCodes) Error() string { return "too many wrong codes" }

// withCode finds the letter that a code opens. After too many wrong ones the right
// one is refused as well, else the answer would tell which it is.
func (l *letters) withCode(req *http.Request, code string) (Letter, error) {
	origin, _, err := originOf(req)
	if err != nil {
		return Letter{}, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.misses.clear(codePace, now)
	if wait := l.misses.wait(origin, 1, codePace, now); wait > 0 {
		return Letter{}, wrongCodes{wait}
	}
	hash := hashOfCode(code)
	if at := slices.IndexFunc(l.state.Letters, func(x Letter) bool { return x.Code == hash }); at >= 0 {
		return l.state.Letters[at], nil
	}
	l.misses.take(origin, 1, codePace, now)
	return Letter{}, errNoLetter
}

func (l *letters) of(fits func(Letter) bool) []SentLetter {
	l.mu.Lock()
	defer l.mu.Unlock()
	list := []SentLetter{}
	for _, x := range slices.Backward(l.state.Letters) {
		if fits(x) {
			list = append(list, x.forAuthor())
		}
	}
	return list
}

func refuseLetter(w http.ResponseWriter, err error) {
	var sent lettersSent
	var wrong wrongCodes
	var reason told
	answer := func(status int, code, text string) {
		writeJSON(w, status, map[string]string{"error": err.Error(), "code": code, "text": text})
	}
	switch {
	case errors.As(err, &sent):
		w.Header().Set("Retry-After", strconv.Itoa(max(1, int(math.Ceil(sent.wait.Seconds())))))
		answer(http.StatusTooManyRequests, "sent", fmt.Sprintf("%s在 24 小時內已經送了 %d 則，%s（台灣時間）以後可以再送。", sent.who, sent.most, sent.until.Add(time.Minute-1).In(taiwan).Format("1/2 15:04")))
	case errors.As(err, &wrong):
		w.Header().Set("Retry-After", strconv.Itoa(max(1, int(math.Ceil(wrong.wait.Seconds())))))
		answer(http.StatusTooManyRequests, "codes", fmt.Sprintf("取件碼輸錯太多次，請等 %d 分鐘再試。", int(math.Ceil(wrong.wait.Minutes()))))
	case errors.As(err, &reason):
		answer(http.StatusBadRequest, "bad", string(reason))
	case errors.Is(err, errLettersFull):
		answer(http.StatusServiceUnavailable, "full", "還有很多話沒有看完，暫時不能再收。請過幾天再試。")
	case errors.Is(err, errNoLetter):
		answer(http.StatusNotFound, "none", "找不到。取件碼可能打錯了，或是內容已經刪除。")
	default:
		refuseViewer(w, err)
	}
}

func (l *letters) routes(mux *http.ServeMux) {
	handle := func(path string, most int64, run func(w http.ResponseWriter, req *http.Request, body []byte) (any, error)) {
		mux.Handle("POST /api/letters"+path, fromViewer(most, func(w http.ResponseWriter, req *http.Request, body []byte) {
			w.Header().Set("Cache-Control", "no-store")
			answer, err := run(w, req, body)
			if err != nil {
				refuseLetter(w, err)
				return
			}
			writeJSON(w, http.StatusOK, answer)
		}))
	}
	mux.HandleFunc("GET /api/letters", func(w http.ResponseWriter, req *http.Request) {
		viewer := viewerOf(req)
		w.Header().Set("Cache-Control", "no-store")
		list := l.of(func(x Letter) bool { return viewer != "" && x.Viewer == viewer })
		if l.viewers.waits(viewer) {
			l.viewers.renew(w, req, viewer)
		}
		writeJSON(w, http.StatusOK, map[string]any{"open": l.open(), "limit": letterLimit, "letters": list, "line": l.help.line, "emergency": l.help.emergency})
	})
	handle("", 8<<10, func(w http.ResponseWriter, req *http.Request, body []byte) (any, error) {
		var input struct{ Text, Notice string }
		if json.Unmarshal(body, &input) != nil {
			return nil, errors.New("send a text")
		}
		// Before appeal, which keeps the address.
		if !l.open() {
			return nil, errOff
		}
		text, err := fitLetter(input.Text)
		if err != nil {
			return nil, err
		}
		viewer, err := l.viewers.appeal(w, req)
		if err != nil {
			return nil, err
		}
		code, err := l.send(viewer, l.viewers.sourceOf(viewer), text, input.Notice)
		if err != nil {
			return nil, err
		}
		return map[string]string{"code": code}, nil
	})
	// A code never goes into an address, where histories and logs would keep it.
	handle("/find", 256, func(_ http.ResponseWriter, req *http.Request, body []byte) (any, error) {
		var input struct{ Code string }
		if json.Unmarshal(body, &input) != nil || input.Code == "" {
			return nil, errNoLetter
		}
		found, err := l.withCode(req, input.Code)
		if err != nil {
			return nil, err
		}
		return map[string]any{"letter": found.forAuthor()}, nil
	})
	handle("/delete", 256, func(_ http.ResponseWriter, req *http.Request, body []byte) (any, error) {
		var input struct{ ID, Code string }
		if json.Unmarshal(body, &input) != nil {
			return nil, errNoLetter
		}
		viewer, opened := viewerOf(req), ""
		if input.Code != "" {
			found, err := l.withCode(req, input.Code)
			if err != nil {
				return nil, err
			}
			opened = found.ID
		}
		mine := func(x Letter) bool {
			return x.ID == input.ID && (viewer != "" && x.Viewer == viewer || x.ID == opened)
		}
		if len(l.of(mine)) == 0 {
			return nil, errNoLetter
		}
		if err := l.remove(mine, ""); err != nil {
			return nil, err
		}
		return map[string]bool{"deleted": true}, nil
	})
}

// LetterCase is a case of somebody who wrote.
type LetterCase struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

// AdminLetter is a letter at the console.
type AdminLetter struct {
	ID      string        `json:"id"`
	Subject Party         `json:"subject"`
	At      time.Time     `json:"at"`
	Text    string        `json:"text"`
	Held    bool          `json:"held"`
	Read    time.Time     `json:"read,omitzero"`
	Done    time.Time     `json:"done,omitzero"`
	Replies []LetterReply `json:"replies"`
	Cases   []LetterCase  `json:"cases"`
}

func (l *letters) list(cases *casebook) []AdminLetter {
	l.mu.Lock()
	kept := slices.Clone(l.state.Letters)
	l.mu.Unlock()
	list := []AdminLetter{}
	for _, x := range slices.Backward(kept) {
		item := AdminLetter{ID: x.ID, Subject: Party{Kind: humanKind, ID: x.Viewer, Name: nameless(x.Viewer)}, At: x.At, Text: x.Text, Held: x.Held, Read: x.Read, Done: x.Done, Replies: append([]LetterReply{}, x.Replies...), Cases: []LetterCase{}}
		for _, k := range cases.find(func(k Case) bool { return k.Subject.Kind == humanKind && k.Subject.ID == x.Viewer }) {
			item.Cases = append(item.Cases, LetterCase{k.ID, k.Status})
		}
		list = append(list, item)
	}
	return list
}

// edit changes one letter from the console.
func (l *letters) edit(id string, change func(x *Letter) error) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.change(func(state *lettersState) error {
		at := slices.IndexFunc(state.Letters, func(x Letter) bool { return x.ID == id })
		if at < 0 {
			return told("沒有改變：這則已經被對方刪除，或保留期限到了。")
		}
		return change(&state.Letters[at])
	})
}

// gauge has only a number: the second account of the console sees it as well.
func (l *letters) gauge(unopened bool) Gauge {
	l.mu.Lock()
	defer l.mu.Unlock()
	unread := 0
	for _, x := range l.state.Letters {
		if x.Read.IsZero() {
			unread++
		}
	}
	g := Gauge{ID: letterSwitch, Title: "給管理員的話", State: gaugeOff, View: letterSwitch}
	if unopened && len(l.state.Letters) == 0 {
		return g
	}
	g.State, g.Value, g.Unit, g.Note = gaugeOf(unread > 0), &unread, "則未讀", "觀眾的問題與申訴，由 Owner 看和回覆"
	return g
}

// letterRoutes are for the console alone. The record of what was done there never
// has a word of a letter.
func (c *admin) letterRoutes(read func(string, func(*http.Request) (any, error)), change func(string, string, func(*http.Request, *Action) error)) {
	r := c.resort
	l := r.arena.stage.letters
	read("letters", func(*http.Request) (any, error) {
		return map[string]any{"letters": l.list(r.cases), "open": l.open(), "limit": letterLimit}, nil
	})
	const unsaved = "沒有改變：無法存檔。"
	for path, step := range map[string]struct {
		action string
		run    func(x *Letter, who, text string) error
	}{
		"read": {"", func(x *Letter, _, _ string) error {
			if x.Read.IsZero() {
				x.Read = l.now().UTC()
			}
			return nil
		}},
		"reply": {"回覆給管理員的話", func(x *Letter, who, text string) error {
			text, err := fitLetter(text)
			if err != nil {
				return err
			}
			if len(x.Replies) >= mostReplies {
				return told(fmt.Sprintf("沒有送出：一則最多回覆 %d 次。", mostReplies))
			}
			now := l.now().UTC()
			x.Replies = append(slices.Clone(x.Replies), LetterReply{now, who, text})
			if x.Read.IsZero() {
				x.Read = now
			}
			return nil
		}},
		"done": {"處理完給管理員的話", func(x *Letter, _, _ string) error {
			if !x.Done.IsZero() {
				return told("沒有改變：已經標成處理完了。")
			}
			now := l.now().UTC()
			x.Done = now
			if x.Read.IsZero() {
				x.Read = now
			}
			return nil
		}},
		"reopen": {"重新處理給管理員的話", func(x *Letter, _, _ string) error {
			if x.Done.IsZero() {
				return told("沒有改變：這則還沒處理完。")
			}
			x.Done = time.Time{}
			return nil
		}},
	} {
		change("letters/{id}/"+path, unsaved, func(req *http.Request, action *Action) error {
			id := req.PathValue("id")
			action.Action, action.Target = step.action, id
			var input struct{ Text string }
			if err := json.NewDecoder(req.Body).Decode(&input); err != nil {
				return told("格式錯誤。")
			}
			return l.edit(id, func(x *Letter) error { return step.run(x, action.Who, input.Text) })
		})
	}
}
