package main

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// quotaSilence is how long the last report counts. One comes every five minutes.
const quotaSilence = 15 * time.Minute

var quotaProblems = map[string]string{"no_recent_reading": "最近沒有呼叫過模型，讀不到用量", "gateway_down": "閘道沒有回應，讀不到用量"}

// Quota is how much of the week's model budget has been used,
// by the park and by everything else. Times are in Unix seconds.
type Quota struct {
	Used        *int   `json:"used_percent"`
	Resets      int64  `json:"resets_at"`
	Read        int64  `json:"read_at"`
	PlayersStop int    `json:"players_stop_at"`
	KeepersStop int    `json:"keepers_stop_at"`
	AllStop     int    `json:"all_stop_at"`
	Problem     string `json:"problem"`
}

// Usage is what one program of the park has asked of the models. Tokens are all
// of them: input, output and cache.
type Usage struct {
	CallsDay   int `json:"calls_24h"`
	TokensDay  int `json:"tokens_24h"`
	CallsWeek  int `json:"calls_7d"`
	TokensWeek int `json:"tokens_7d"`
}

var usageTitles = map[string]string{"players": "玩家用掉的 token", "keepers": "管理員用掉的 token"}

// usageNotes keep people from reading more into the numbers than there is.
var usageNotes = map[string]string{
	"players": "只算樂園自己的 AI 玩家，從開始記錄起累計。次數是送到 Claude 的請求數，token 大多是便宜的快取",
	"keepers": "從開始記錄起累計",
}

// grouped writes a number with a comma after every three digits.
func grouped(n int) string {
	digits := strconv.Itoa(n)
	for at := len(digits) - 3; at > 0; at -= 3 {
		digits = digits[:at] + "," + digits[at:]
	}
	return digits
}

type usageReport struct {
	Usage
	came time.Time
}

type quotaDesk struct {
	now  func() time.Time
	mu   sync.Mutex
	last Quota
	came time.Time
	// usage is by part of the park and then by program.
	usage map[string]map[string]usageReport
}

// putUsage takes the latest report of one program. The caller knows from its
// credential which one it is; part is players or keepers.
func (d *quotaDesk) putUsage(part, program string, u Usage) error {
	if usageTitles[part] == "" || program == "" {
		return errors.New("the part must be players or keepers, and the program needs a name")
	}
	if u.CallsDay < 0 || u.TokensDay < 0 || u.CallsWeek < u.CallsDay || u.TokensWeek < u.TokensDay {
		return errors.New("7 days cannot have less than 24 hours, and nothing is below zero")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.usage == nil {
		d.usage = map[string]map[string]usageReport{}
	}
	if d.usage[part] == nil {
		d.usage[part] = map[string]usageReport{}
	}
	d.usage[part][program] = usageReport{u, d.now()}
	return nil
}

func (d *quotaDesk) usageGauge(part string) Gauge {
	d.mu.Lock()
	defer d.mu.Unlock()
	g := Gauge{ID: part, Title: usageTitles[part], State: gaugeOff}
	if len(d.usage[part]) == 0 {
		return g
	}
	var sum Usage
	var silent []string
	for _, program := range slices.Sorted(maps.Keys(d.usage[part])) {
		u := d.usage[part][program]
		sum.CallsDay, sum.TokensDay = sum.CallsDay+u.CallsDay, sum.TokensDay+u.TokensDay
		sum.CallsWeek, sum.TokensWeek = sum.CallsWeek+u.CallsWeek, sum.TokensWeek+u.TokensWeek
		if d.now().Sub(u.came) > quotaSilence {
			silent = append(silent, fmt.Sprintf("%s 從 %s 起沒有更新", program, u.came.In(taiwan).Format("1/2 15:04")))
		}
	}
	g.State, g.Value, g.Unit = gaugeOf(len(silent) > 0), &sum.TokensDay, "token"
	g.Note = strings.Join(append(silent, fmt.Sprintf("過去 24 小時，呼叫 %s 次。過去 7 天共 %s token、呼叫 %s 次", grouped(sum.CallsDay), grouped(sum.TokensWeek), grouped(sum.CallsWeek)), usageNotes[part]), "。")
	return g
}

func (d *quotaDesk) put(q Quota) error {
	percent := func(n int) bool { return n >= 0 && n <= 100 }
	switch {
	case (q.Used == nil) != (q.Problem != ""):
		return errors.New("send either used_percent or a problem")
	case q.Problem != "" && quotaProblems[q.Problem] == "":
		return errors.New("unknown problem")
	case q.Used != nil && !percent(*q.Used), !percent(q.PlayersStop), !percent(q.KeepersStop), !percent(q.AllStop):
		return errors.New("percentages must be 0–100")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.last, d.came = q, d.now()
	return nil
}

func (d *quotaDesk) gauge() Gauge {
	d.mu.Lock()
	defer d.mu.Unlock()
	g := Gauge{ID: "quota", Title: "每週模型用量", State: gaugeOff}
	if d.came.IsZero() {
		return g
	}
	moment := func(at int64) string { return time.Unix(at, 0).In(taiwan).Format("1/2 15:04") }
	g.Value, g.Unit = d.last.Used, "%"
	var notes []string
	if d.now().Sub(d.came) > quotaSilence {
		notes = append(notes, fmt.Sprintf("沒有更新，最後一次收到是 %s", moment(d.came.Unix())))
	}
	if d.last.Problem != "" {
		notes = append(notes, quotaProblems[d.last.Problem])
	}
	if used := d.last.Used; used != nil {
		switch {
		case *used >= d.last.AllStop:
			notes = append(notes, "全部的 AI 都不再開始新的工作")
		case *used >= d.last.KeepersStop:
			notes = append(notes, "玩家和管理員都不再開始新的工作")
		case *used >= d.last.PlayersStop:
			notes = append(notes, "玩家不再開始新的一趟")
		}
	}
	g.State = gaugeOf(len(notes) > 0)
	notes = append(notes, "所有程式合計的模型用量")
	if d.last.Used != nil {
		notes = append(notes, fmt.Sprintf("%s 讀取，%s 重新計算", moment(d.last.Read), moment(d.last.Resets)))
	}
	g.Note = strings.Join(notes, "。")
	return g
}
