package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

const reasonLength = 200

// AdminReview is one version of an avatar and where its review stands.
type AdminReview struct {
	Avatar  string     `json:"avatar"`
	Name    string     `json:"name"`
	Version int        `json:"version"`
	Game    string     `json:"game"`
	Author  *AuthorRef `json:"author"`
	Added   time.Time  `json:"added"`
	SHA256  string     `json:"sha256"`
	// Plays marks the version that is used now, Latest the newest one.
	Plays  bool `json:"plays"`
	Latest bool `json:"latest"`
	// Held is a program that the reviewer has tried in vain.
	Held bool `json:"held,omitempty"`
	// Again tells whether it can be sent to the reviewer once more.
	Again bool `json:"again,omitempty"`
	Out   bool `json:"out,omitempty"`
	// Resumes is when programs of an author who was rejected often are reviewed again.
	Resumes *time.Time `json:"resumes,omitempty"`
	// Counts tells whether the conclusion decides who plays already.
	Counts bool `json:"counts"`
	// Lent is how many AIs from outside have a copy of this very program.
	Lent int `json:"lent,omitempty"`
	Review
}

type reviewReport struct {
	Opened  *time.Time    `json:"opened"`
	On      bool          `json:"on"`
	Seen    *time.Time    `json:"seen"`
	Working bool          `json:"working"`
	Unsaved bool          `json:"unsaved"`
	Reviews []AdminReview `json:"reviews"`
}

// row describes a version. The arena is locked.
func (a *Arena) row(script Script) AdminReview {
	r := a.resort.reviews
	key := script.programKey()
	item := AdminReview{Avatar: script.ID, Name: script.Name, Version: script.Version, Game: script.Game, Added: script.Added, SHA256: sumOf(script.Source)}
	if script.Author != platform {
		item.Author = &AuthorRef{script.Author, script.AuthorName}
	}
	item.Latest = a.scripts[script.ID][len(a.scripts[script.ID])-1].Version == script.Version
	if now, err := a.playable(script.ID); err == nil {
		item.Plays = now.Version == script.Version
	}
	var hand []string
	if item.Latest {
		hand = r.hand(script.Author)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	item.Counts = !r.state.Opened.IsZero()
	if item.Review = r.known(key); item.Status == pendingReview && item.Latest {
		item.Held = item.Review.held()
		for _, work := range r.leases {
			item.Out = item.Out || work.key == key && !r.now().After(work.until)
		}
	}
	item.Again = item.Latest && r.final(item.Review) == nil
	if until, _ := r.pause(hand); !until.IsZero() {
		item.Resumes = &until
	}
	return item
}

// reviewReport lists the newest version of every avatar, and older ones that there
// is a conclusion about.
func (a *Arena) reviewReport() reviewReport {
	newest := a.newestScripts()
	report := reviewReport{Reviews: []AdminReview{}}
	a.mu.Lock()
	defer a.mu.Unlock()
	lent := map[string]int{}
	for _, script := range newest {
		if script.Lent != "" {
			lent[script.programKey()]++
		}
	}
	for _, script := range newest {
		for _, version := range slices.Backward(a.scripts[script.ID]) {
			// A copy has no review of its own.
			if version.Lent != "" {
				continue
			}
			if item := a.row(version); item.Status != demoReview && (item.Latest || item.Status != pendingReview) {
				item.Lent = lent[version.programKey()]
				report.Reviews = append(report.Reviews, item)
			}
		}
	}
	r := a.resort.reviews
	r.mu.Lock()
	defer r.mu.Unlock()
	report.On, report.Unsaved = !r.state.Opened.IsZero() && !r.state.Stopped, r.unsaved
	if opened := r.state.Opened; !opened.IsZero() {
		report.Opened = &opened
	}
	if seen := r.seen; !seen.IsZero() {
		report.Seen, report.Working = &seen, r.now().Sub(seen) < reviewSilent
	}
	return report
}

// DiffLine is a line of a program. Op is "+" for a new one, "-" for one that is gone.
type DiffLine struct {
	Op     string `json:"op,omitempty"`
	Number int    `json:"number"`
	Text   string `json:"text"`
	// Hidden tells that the line has characters which are written out here because
	// nobody would see them.
	Hidden bool `json:"hidden,omitempty"`
}

func shownLine(op string, number int, line string) DiffLine {
	text, found := legible(line)
	return DiffLine{op, number, text, found}
}

const (
	diffCells   = 4_000_000
	diffContext = 3
)

// compared lists what changed between two programs, with a few lines around each
// change. A number of 0 stands for a gap. Very large changes are shown as a whole.
func compared(before, after []string) []DiffLine {
	head := 0
	for head < len(before) && head < len(after) && before[head] == after[head] {
		head++
	}
	tail := 0
	for tail < len(before)-head && tail < len(after)-head && before[len(before)-1-tail] == after[len(after)-1-tail] {
		tail++
	}
	old, fresh := before[head:len(before)-tail], after[head:len(after)-tail]
	var list []DiffLine
	for i, line := range after[:head] {
		list = append(list, shownLine("", i+1, line))
	}
	i, j := 0, 0
	if len(old)*len(fresh) <= diffCells {
		// common[i][j] is how many lines the rests from i and j have in common.
		common := make([][]int32, len(old)+1)
		for i := range common {
			common[i] = make([]int32, len(fresh)+1)
		}
		for i := len(old) - 1; i >= 0; i-- {
			for j := len(fresh) - 1; j >= 0; j-- {
				if old[i] == fresh[j] {
					common[i][j] = common[i+1][j+1] + 1
				} else {
					common[i][j] = max(common[i+1][j], common[i][j+1])
				}
			}
		}
		for i < len(old) && j < len(fresh) {
			switch {
			case old[i] == fresh[j]:
				list = append(list, shownLine("", head+j+1, fresh[j]))
				i, j = i+1, j+1
			case common[i+1][j] >= common[i][j+1]:
				list = append(list, shownLine("-", head+i+1, old[i]))
				i++
			default:
				list = append(list, shownLine("+", head+j+1, fresh[j]))
				j++
			}
		}
	}
	for ; i < len(old); i++ {
		list = append(list, shownLine("-", head+i+1, old[i]))
	}
	for ; j < len(fresh); j++ {
		list = append(list, shownLine("+", head+j+1, fresh[j]))
	}
	for i := len(after) - tail; i < len(after); i++ {
		list = append(list, shownLine("", i+1, after[i]))
	}
	near := make([]bool, len(list))
	for at, line := range list {
		if line.Op != "" {
			for i := max(0, at-diffContext); i <= min(len(list)-1, at+diffContext); i++ {
				near[i] = true
			}
		}
	}
	short := []DiffLine{}
	for at, line := range list {
		if near[at] {
			short = append(short, line)
		} else if at > 0 && near[at-1] {
			short = append(short, DiffLine{})
		}
	}
	return short
}

type reviewDetail struct {
	AdminReview
	Style string     `json:"style"`
	Lines []DiffLine `json:"lines"`
	// Against is the approved version that Changes compares with.
	Against int        `json:"against,omitempty"`
	Changes []DiffLine `json:"changes"`
}

func (a *Arena) reviewDetail(id, number string) (any, error) {
	a.mu.Lock()
	script, err := a.find(id + "@" + number)
	if err != nil {
		a.mu.Unlock()
		return nil, err
	}
	detail := reviewDetail{AdminReview: a.row(script), Style: script.Style, Lines: []DiffLine{}, Changes: []DiffLine{}}
	before, compares := a.approvedBefore(id, script.Version)
	a.mu.Unlock()
	lines := linesOf(script.Source)
	for i, line := range lines {
		detail.Lines = append(detail.Lines, shownLine("", i+1, line))
	}
	if compares {
		detail.Against, detail.Changes = before.Version, compared(linesOf(before.Source), lines)
	}
	return detail, nil
}

type programRef struct {
	Avatar  string `json:"avatar"`
	Version int    `json:"version"`
	SHA256  string `json:"sha256"`
	Reason  string `json:"reason"`
}

// chosenProgram finds what somebody at the console was looking at.
func (a *Arena) chosenProgram(req *http.Request, action *Action) (Script, programRef, error) {
	var input programRef
	if err := json.NewDecoder(req.Body).Decode(&input); err != nil {
		return Script{}, input, told("格式錯誤。")
	}
	action.Target = input.Avatar + "@" + strconv.Itoa(input.Version)
	a.mu.Lock()
	defer a.mu.Unlock()
	script, err := a.find(action.Target)
	if err != nil || sumOf(script.Source) != input.SHA256 {
		return Script{}, input, told("沒有改變：程式和你看到的不同，請重新整理。")
	}
	return script, input, nil
}

func (c *admin) reviewRoutes(read func(string, func(*http.Request) (any, error)), change func(string, string, func(*http.Request, *Action) error)) {
	a, r := c.resort.arena, c.resort.reviews
	const unsaved = "沒有改變：無法存檔。"
	read("reviews", func(*http.Request) (any, error) { return a.reviewReport(), nil })
	read("reviews/{id}/{version}", func(req *http.Request) (any, error) {
		return a.reviewDetail(req.PathValue("id"), req.PathValue("version"))
	})
	change("reviews/revoke", unsaved, func(req *http.Request, action *Action) error {
		action.Action = "撤銷化身"
		script, input, err := a.chosenProgram(req, action)
		if err != nil {
			return err
		}
		reason := strings.TrimSpace(input.Reason)
		if displayable("reason", reason, 1, reasonLength) != nil {
			return told(fmt.Sprintf("沒有撤銷：原因要有 1 到 %d 個字，而且只能一行。", reasonLength))
		}
		action.Before, action.After, action.Detail = reviewStates[approvedReview], reviewStates[revokedReview], reason
		if err = r.revoke(script.programKey(), action.Who, reason); err != nil {
			action.Detail = reasonOf(err) + "原因：" + reason
		}
		return err
	})
	change("reviews/resend", unsaved, func(req *http.Request, action *Action) error {
		action.Action = "再送一次審核"
		script, _, err := a.chosenProgram(req, action)
		if err == nil && !slices.ContainsFunc(a.newestScripts(), func(newest Script) bool { return newest.ID == script.ID && newest.Version == script.Version }) {
			err = told("沒有改變：只有最新的一版會送審。")
		}
		if err == nil {
			action.Before = reviewStates[r.of(script.programKey()).Status]
			err = r.resend(script)
		}
		if err == nil {
			r.wake()
		}
		return err
	})
	change("reviews/open", unsaved, func(_ *http.Request, action *Action) error {
		action.Action, action.Target = "打開化身審核", "化身審核"
		return a.askReviews()
	})
}

var reviewStates = map[string]string{pendingReview: "待審", approvedReview: "核准", rejectedReview: "退回", revokedReview: "已撤銷"}

// reviewGauge tells how many programs wait, for how long, and whether anybody
// reviews them.
func (c *admin) reviewGauge() Gauge {
	g := Gauge{ID: "reviews", Title: "化身待審", State: gaugeOff, View: "reviews"}
	report := c.resort.arena.reviewReport()
	if report.Opened == nil && report.Seen == nil {
		return g
	}
	waiting, held := 0, 0
	var since time.Time
	for _, item := range report.Reviews {
		if item.Status != pendingReview {
			continue
		}
		if waiting++; item.Held {
			held++
		}
		if since.IsZero() || item.Added.Before(since) {
			since = item.Added
		}
	}
	silent := waiting > held && !report.Working
	stopped := report.Opened != nil && !report.On
	g.State, g.Value, g.Unit = gaugeOf(held > 0 || silent || stopped || report.Unsaved), &waiting, "份"
	var notes []string
	if report.Unsaved {
		notes = append(notes, "有審核結論沒有存檔成功，伺服器會一直重試")
	}
	if stopped {
		notes = append(notes, "審核已由伺服器指令停止，待審的程式也能上場")
	}
	if held > 0 {
		notes = append(notes, fmt.Sprintf("%d 份需要人看", held))
	}
	switch {
	case report.Seen == nil:
		notes = append(notes, "審核員還沒有來領過工作")
	case !report.Working:
		notes = append(notes, "審核員從 "+report.Seen.In(taiwan).Format("1/2 15:04")+" 起沒有來領工作")
	default:
		notes = append(notes, "審核員運作中")
	}
	if waiting > 0 {
		notes = append(notes, "最久等了 "+waited(c.resort.now().Sub(since)))
	}
	if report.Opened == nil {
		notes = append(notes, "審核還沒打開，待審的程式照常上場")
	}
	g.Note = strings.Join(notes, "。")
	return g
}

func waited(span time.Duration) string {
	switch {
	case span < time.Hour:
		return fmt.Sprintf("%d 分鐘", max(1, int(span.Minutes())))
	case span < 2*day:
		return fmt.Sprintf("%d 小時", int(span.Hours()))
	}
	return fmt.Sprintf("%d 天", int(span.Hours()/24))
}
