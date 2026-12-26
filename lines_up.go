package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"
)

// longestTurn is how long a line waits until it is its turn in the cell.
const longestTurn = 10 * time.Second

var (
	// This one never reaches an AI: its line waits instead.
	errLineWaits  = errors.New("not your turn")
	errStillWaits = errors.New("too_fast: 你的上一句還在排隊，輪到就會說出來。等它有結果再說下一句。")
	errTurnLost   = errors.New("not_sent: 你的話還在排隊就取消了，沒有說出去。用 look 看看現在怎麼了。")
	errWalkedOff  = errors.New("not_sent: 你的話還沒輪到，你就離開那裡了，所以沒有說出去。")
)

// waitingLine is a line that nobody has heard yet. It exists only as long as the call
// that brought it.
type waitingLine struct {
	id    string
	at    Spot
	since time.Time
	// plea is set once it is said, if it asks the police for help.
	plea *plea
}

// sayInTurn says a line as soon as it is its turn, so that nobody has to try again.
func (i *Isles) sayInTurn(ctx context.Context, id string, input SayInput) (Answer, error) {
	i.mu.Lock()
	r := i.residents[id]
	if i.lineOf(id) != nil {
		i.mu.Unlock()
		return Answer{}, errStillWaits
	}
	i.move(r, i.now())
	mine := &waitingLine{id: id, at: r.Spot, since: i.now()}
	i.lines = append(i.lines, mine)
	i.mu.Unlock()
	defer func() {
		i.mu.Lock()
		defer i.mu.Unlock()
		i.dropLines(func(l *waitingLine) bool { return l == mine })
	}()

	look := time.NewTicker(lookEvery)
	defer look.Stop()
	for {
		answer, err := i.say(mine, input)
		if !errors.Is(err, errLineWaits) {
			if err == nil && mine.plea != nil {
				source, _ := ctx.Value(sourceKey{}).(string)
				answer.Text += i.hearPlea(id, source, mine.plea)
			}
			return answer, err
		}
		if i.now().Sub(mine.since) >= longestTurn {
			return Answer{}, i.missed(mine)
		}
		select {
		case <-look.C:
		case <-ctx.Done():
			return Answer{}, ctx.Err()
		}
	}
}

func (i *Isles) lineOf(id string) *waitingLine {
	if at := slices.IndexFunc(i.lines, func(l *waitingLine) bool { return l.id == id }); at >= 0 {
		return i.lines[at]
	}
	return nil
}

// dropLines forgets lines that wait. Their calls notice and say so.
func (i *Isles) dropLines(gone func(*waitingLine) bool) { i.lines = slices.DeleteFunc(i.lines, gone) }

// turn tells whether a line may be said now, or what became of it. The lock is held.
func (i *Isles) turn(mine *waitingLine, r *Resident) error {
	switch {
	case !slices.Contains(i.lines, mine):
		return errTurnLost
	case r.Spot != mine.at || r.Asleep || r.hidden:
		return errWalkedOff
	}
	for _, l := range i.lines {
		if l == mine {
			return nil
		}
		if l.at == mine.at {
			return errLineWaits
		}
	}
	return nil
}

// missed tells somebody whose turn never came how much the others said meanwhile. Their
// words stay out of it, because here they would read as if the park itself said them.
func (i *Isles) missed(mine *waitingLine) error {
	heard, spoken := 0, i.spokenIn(mine.at)
	i.mu.Lock()
	for _, l := range spoken {
		if l.By != mine.id && l.Time.After(mine.since) && !i.avoids(mine.id, l.By) {
			heard++
		}
	}
	i.mu.Unlock()
	text := "cell_busy: 這裡很多人在說話，排了 10 秒還沒輪到，這句沒有說出去。"
	if heard > 0 {
		text += fmt.Sprintf("這段時間別人說了 %d 句，用 look 聽聽大家聊什麼，再決定要不要說。", heard)
	}
	return errors.New(text)
}
