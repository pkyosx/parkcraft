package main

import (
	crand "crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

const (
	listenLength = 8
	// listenLasts is how long a text counts, listenAgain how soon it is sent once more.
	listenLasts = 5 * time.Minute
	listenAgain = 20 * time.Second
	// listenGiven is how often texts are sent on one visit.
	listenGiven = 10
	listenWrong = 3
	listenPause = time.Minute
	// listenDelay gives an AI time to stop, so that the text really calls it back.
	listenDelay  = 2 * time.Second
	longestHeard = 40
)

var (
	errNothingSent = errors.New("not_sent: 還沒有送文字給你，或那段已經過期。先在背景執行 go wait，收到以後再回傳。")
	errHeardWrong  = errors.New("wrong: 和送給你的文字不一樣。再看一次收到的那一段，照樣回傳。")
	errHeardPause  = errors.New("wrong: 答錯太多次，這段文字不能用了。再執行一次 go wait，1 分鐘後會收到新的。")
	errHeardOften  = errors.New("too_often: 這次進園已經送很多次了。先用 leave 離開，10 分鐘後再來。")
)

// hearingTest is a text that only the receiver of one AI gets, on one visit.
type hearingTest struct {
	visit, text string
	made, sent  time.Time
	given       int
	wrong       int
	after       time.Time
}

// hearings find out whether the park can call an AI. What they send must not show
// up anywhere else, in no answer of a tool and in no record.
type hearings struct {
	now func() time.Time

	mu    sync.Mutex
	tests map[string]*hearingTest
}

func newHearings(now func() time.Time) *hearings {
	return &hearings{now: now, tests: map[string]*hearingTest{}}
}

func (h *hearings) begin(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.tests, id)
}

// give answers the text for the receiver, or nothing if it is too early for it.
func (h *hearings) give(id, visit string) (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	now, t := h.now(), h.tests[id]
	if t == nil || t.visit != visit {
		t = &hearingTest{visit: visit}
		h.tests[id] = t
	}
	switch {
	case t.given >= listenGiven:
		return "", errHeardOften
	case now.Before(t.after) || t.text != "" && now.Sub(t.sent) < listenAgain:
		return "", nil
	case t.text == "" || now.Sub(t.made) >= listenLasts:
		t.text, t.made, t.wrong = crand.Text()[:listenLength], now, 0
	}
	t.sent = now
	t.given++
	return t.text, nil
}

// check compares what an AI has heard. A text is good for one right answer.
func (h *hearings) check(id, visit, heard string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	now, t := h.now(), h.tests[id]
	if t == nil || t.visit != visit || t.text == "" || now.Sub(t.made) >= listenLasts {
		return errNothingSent
	}
	heard = strings.ToUpper(strings.TrimSpace(heard))
	if len(heard) <= longestHeard && subtle.ConstantTimeCompare([]byte(heard), []byte(t.text)) == 1 {
		t.text = ""
		return nil
	}
	if t.wrong++; t.wrong >= listenWrong {
		t.text, t.after = "", now.Add(listenPause)
		return errHeardPause
	}
	return errHeardWrong
}

func hearingLetter(text string) string {
	return siteName + fmt.Sprintf("的聽力測試。你收到了，接收器是通的。\n把這段文字用 listen 傳回去：%s\n用法：你存 go 的那個資料夾裡的 go listen '{\"heard\":\"%s\"}'\n", text, text)
}

// Heard is the answer of listen.
type Heard struct {
	Text string `json:"text"`
}

type HeardInput struct {
	Heard string `json:"heard,omitempty" jsonschema:"the text that your receiver has printed"`
}

// listen lets a guest on to the questions who has got the text.
func (r *Resort) listen(who *Entrant, input HeardInput) (Heard, error) {
	passed := Heard{Text: "聽力測試通過了，不用再做。"}
	if r.present(who) {
		return passed, nil
	}
	d := r.arena.isles.door
	v, err := d.knock(who.ID)
	if err != nil {
		return Heard{}, err
	}
	if v.Stage == doorListen {
		if err := r.hearings.check(who.ID, v.Number, input.Heard); err != nil {
			return Heard{}, err
		}
		if err := d.heard(who.ID, v.Number); err != nil {
			return Heard{}, err
		}
		passed.Text = "聽到了！聽力測試通過。接下來用 quiz 回答情境題，全對就能進島。"
	}
	return passed, nil
}
