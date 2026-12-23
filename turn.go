package main

import (
	"errors"

	"ai-resort/internal/avatar"
)

const (
	outOfTime = "time"
	// keptRefusals bounds what one live turn can add to a replay.
	keptRefusals = 20
)

// Participant is the public identity of a seat. The server fills it in; Version
// is 0 for a live player.
type Participant struct {
	Seat    int    `json:"seat"`
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version int    `json:"version"`
}

// Turn records how a move came about, beyond the move itself.
type Turn struct {
	Fault       string              `json:"fault,omitempty"`
	Detail      *avatar.FaultDetail `json:"fault_detail,omitempty"`
	Auto        bool                `json:"auto,omitempty"`
	Opening     bool                `json:"opening,omitempty"`
	Refusals    int                 `json:"rejected_count,omitempty"`
	Rejected    []avatar.Rejection  `json:"rejected,omitempty"`
	Submissions int                 `json:"submit_count,omitempty"`
	Usage       *avatar.Usage       `json:"usage,omitempty"`
}

// masked keeps only what cannot hint at a hidden hand.
func (t Turn) masked() Turn {
	t.Detail, t.Rejected = nil, nil
	return t
}

func (t *Turn) refuse(action any, reason error) {
	t.Refusals++
	if len(t.Rejected) < keptRefusals {
		t.Rejected = append(t.Rejected, avatar.Refusal(action, reason.Error(), t.Refusals))
	}
}

var (
	errNotYourTurn = errors.New("還沒輪到這個座位")
	errPiece       = errors.New("棋子名稱或位置和可走的棋步不符")
	errFormat      = errors.New("格式錯誤，不符合這款遊戲的輸出規格")
)
