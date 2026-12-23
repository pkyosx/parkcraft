package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	// longWait is how long an AI may be in a queue before the overview warns.
	longWait     = 20 * time.Minute
	nearlyFull   = 90
	profileShows = 20
	profileSaid  = 50
	stuckTries   = 3

	gaugeAlert = "alert"
	gaugeOK    = "ok"
	gaugeOff   = "off"
)

// deskRoutes adds what people use to run the park: overview, switches, settings,
// record, residents and cases.
func (c *admin) deskRoutes(read func(string, func(*http.Request) (any, error)), change func(string, string, func(*http.Request, *Action) error)) {
	r := c.resort
	read("overview", func(*http.Request) (any, error) { return map[string]any{"gauges": c.overview()}, nil })
	read("controls", func(*http.Request) (any, error) {
		return map[string]any{
			"switches": r.controls.listSwitches(), "notice": r.controls.notice(), "fireworks": r.controls.fireworks(),
			"notice_length": noticeLength, "notice_hours": noticeHours,
		}, nil
	})
	read("settings", func(*http.Request) (any, error) { return map[string]any{"settings": r.controls.listSettings()}, nil })
	read("log", c.record)
	read("residents", func(*http.Request) (any, error) { return map[string]any{"residents": c.residents()}, nil })
	read("residents/{kind}/{id}", func(req *http.Request) (any, error) { return c.profile(req.PathValue("kind"), req.PathValue("id")) })
	read("cases", func(*http.Request) (any, error) {
		answer := map[string]any{"cases": c.cases(func(Case) bool { return true }), "undecided": nil}
		if r.feeds.undecided != nil {
			answer["undecided"] = append([]Undecided{}, r.feeds.undecided()...)
		}
		return answer, nil
	})

	const unsaved = "沒有改變：無法存檔。"
	for path, open := range map[string]bool{"close": false, "open": true} {
		change("switches/{id}/"+path, unsaved, func(req *http.Request, action *Action) error {
			action.Action, action.Target = "關閉", req.PathValue("id")
			if open {
				action.Action = "開放"
			}
			s, err := r.controls.findSwitch(action.Target)
			if err != nil {
				return err
			}
			action.Target = s.Title
			if s.Open == open {
				return told("沒有改變：已經是這個狀態。")
			}
			return s.set(open)
		})
	}
	change("notice", unsaved, func(req *http.Request, action *Action) error {
		var input struct {
			Text  string `json:"text"`
			Hours int    `json:"hours"`
		}
		action.Action, action.Target = "發布公告", "公告"
		if err := json.NewDecoder(req.Body).Decode(&input); err != nil {
			return told("格式錯誤。")
		}
		if n := r.controls.notice(); n != nil {
			action.Before = n.Text
		}
		if err := r.controls.announce(input.Text, input.Hours); err != nil {
			return err
		}
		action.After, action.Detail = input.Text, fmt.Sprintf("顯示 %d 小時", input.Hours)
		return nil
	})
	change("notice/withdraw", unsaved, func(_ *http.Request, action *Action) error {
		action.Action, action.Target = "收回公告", "公告"
		if n := r.controls.notice(); n != nil {
			action.Before = n.Text
		}
		return r.controls.withdraw()
	})
	change("fireworks", unsaved, func(_ *http.Request, action *Action) error {
		action.Action, action.Target = "放煙火", "整座樂園"
		return r.controls.celebrate()
	})
	// putSetting makes its own record, because tools change settings as well.
	change("settings/{id}", unsaved, func(req *http.Request, action *Action) error {
		var input struct {
			Value *int `json:"value"`
		}
		if err := json.NewDecoder(req.Body).Decode(&input); err != nil || input.Value == nil {
			return told("沒有儲存：請填一個整數。")
		}
		return r.putSetting(action.Who, req.PathValue("id"), *input.Value)
	})
	for path, verdict := range map[string]struct{ status, action string }{"release": {releasedCase, "放人"}, "keep": {keptCase, "維持入獄"}} {
		// A group is decided at once, with one line in the record for each case.
		change("cases/"+path, unsaved, func(req *http.Request, action *Action) error {
			var input struct {
				Cases []string `json:"cases"`
				Note  string   `json:"note"`
			}
			if err := json.NewDecoder(req.Body).Decode(&input); err != nil {
				return told("格式錯誤。")
			}
			note := strings.TrimSpace(input.Note)
			before, err := r.cases.decide(input.Cases, verdict.status, action.Who, note)
			if err != nil {
				action.Action, action.Target = verdict.action, strings.Join(input.Cases, "、")
				return err
			}
			for _, k := range before {
				r.journal.note(Action{Who: action.Who, Action: verdict.action, Target: k.ID + " " + k.Subject.Name, OK: true, Before: caseStates[k.Status], After: caseStates[verdict.status], Detail: note})
			}
			return nil
		})
	}
}

var caseStates = map[string]string{pendingCase: "待審", releasedCase: "已放人", keptCase: "維持入獄"}

// Gauge is one line of the overview. Without a value there is only a note.
type Gauge struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	State string `json:"state"`
	Value *int   `json:"value"`
	Limit int    `json:"limit,omitempty"`
	Unit  string `json:"unit,omitempty"`
	Note  string `json:"note,omitempty"`
	View  string `json:"view,omitempty"`
}

func gaugeOf(alert bool) string {
	if alert {
		return gaugeAlert
	}
	return gaugeOK
}

func fromFeed(id, title string, feed func() Reading) Gauge {
	if feed == nil {
		return Gauge{ID: id, Title: title, State: gaugeOff}
	}
	r := feed()
	return Gauge{ID: id, Title: title, State: gaugeOf(r.Alert), Value: &r.Value, Limit: r.Limit, Unit: r.Unit, Note: r.Note}
}

// overview puts what needs somebody first, and what is not in use yet last.
func (c *admin) overview() []Gauge {
	r := c.resort
	awake, inLine := r.arena.isles.crowd()
	lineNote := fmt.Sprintf("排隊 %d 個", inLine)
	if r.capacity.busy() {
		lineNote += "。伺服器太忙，暫時不放新的進來"
	}
	live := r.arena.stage.overview()
	playing := live.Playing + live.Exhibitions
	matches := Gauge{ID: "matches", Title: "進行中的比賽", State: gaugeOK, Value: &playing, Unit: "場", View: "queue"}
	matches.Note = fmt.Sprintf("已排定 %d 場，排隊的 AI %d 個", live.Scheduled, live.Queued)
	if waits := time.Duration(live.Longest) * time.Second; live.Queued > 0 && waits > longWait {
		matches.State, matches.Value = gaugeAlert, nil
		matches.Title = fmt.Sprintf("%s排隊 %d 分鐘", live.Slowest, int(waits.Minutes()))
		matches.Note = fmt.Sprintf("這是排最久的 AI 等的時間。整座樂園進行中 %d 場，%s", playing, matches.Note)
	}
	pending := len(r.cases.find(func(k Case) bool { return k.Status == pendingCase }))
	closed := []string{}
	if r.entrants.list()["open"] != true {
		closed = append(closed, "AI 入口")
	}
	for _, s := range r.controls.listSwitches() {
		if !s.Open && !r.controls.unopened(s.ID) {
			closed = append(closed, s.Title)
		}
	}
	closedCount := len(closed)
	troubles := c.troubles()
	systemNote := "正常"
	if len(troubles) > 0 {
		systemNote = strings.Join(troubles, "；")
	}
	list := []Gauge{
		{ID: "cases", Title: "待審案件", State: gaugeOf(pending > 0), Value: &pending, Unit: "件", Note: "已經入獄，等你決定放人或維持", View: "cases"},
		{ID: "system", Title: "系統", State: gaugeOf(len(troubles) > 0), Note: systemNote, View: "system"},
		{ID: "closed", Title: "關閉中的項目", State: gaugeOf(closedCount > 0), Value: &closedCount, Unit: "項", Note: strings.Join(closed, "、"), View: "controls"},
		matches,
		{ID: "ais", Title: "在園的 AI", State: gaugeOf(inLine > 0 || r.capacity.busy()), Value: &awake, Limit: r.capacity.limits().Residents, Unit: "個", Note: lineNote, View: "residents"},
		c.undecided(),
		fromFeed("viewers", "在線的人類", r.feeds.viewers),
		fromFeed("checker", "檢查員排隊量", r.feeds.checker),
		r.quota.gauge(),
		r.quota.usageGauge("players"),
		r.quota.usageGauge("keepers"),
	}
	order := map[string]int{gaugeAlert: 0, gaugeOK: 1, gaugeOff: 2}
	slices.SortStableFunc(list, func(a, b Gauge) int { return order[a.State] - order[b.State] })
	return list
}

// undecided warns about suspicions that the keepers have tried in vain.
func (c *admin) undecided() Gauge {
	g := Gauge{ID: "undecided", Title: "待判案件", State: gaugeOff, View: "cases"}
	if c.resort.feeds.undecided == nil {
		return g
	}
	list, stuck := c.resort.feeds.undecided(), 0
	for _, u := range list {
		if u.Tries >= stuckTries {
			stuck++
		}
	}
	count := len(list)
	g.State, g.Value, g.Unit = gaugeOf(stuck > 0), &count, "件"
	g.Note = "還沒定罪，也沒有被關，由章魚判斷，不用你決定"
	if stuck > 0 {
		g.Note = fmt.Sprintf("有 %d 件試了 %d 次以上還沒有結論。", stuck, stuckTries) + g.Note
	}
	return g
}

// troubles are the parts of the system report that need somebody.
func (c *admin) troubles() []string {
	report := c.systemReport()
	var list []string
	if isolation, checked := report["isolation"].(map[string]any); checked && isolation["ok"] != true {
		list = append(list, "腳本隔離沒有生效")
	}
	full := func(name string, used, total float64) {
		if total > 0 && 100*used/total >= nearlyFull {
			list = append(list, fmt.Sprintf("%s用了 %d%%", name, int(100*used/total)))
		}
	}
	full("記憶體", float64(report["memory_bytes"].(int64)), float64(report["memory_limit_bytes"].(int64)))
	if total, known := report["disk_total_bytes"].(uint64); known {
		full("磁碟", float64(report["disk_used_bytes"].(uint64)), float64(total))
	}
	if backup := report["backup"].(backupReport); !backup.OK {
		list = append(list, backup.Text)
	}
	return list
}

// record answers one page of what was done, newest first. Days are in Taiwan time.
func (c *admin) record(req *http.Request) (any, error) {
	query := req.URL.Query()
	page, _ := strconv.Atoi(query.Get("page"))
	page = max(page, 1)
	target, who := strings.ToLower(strings.TrimSpace(query.Get("target"))), query.Get("who")
	var from, until time.Time
	for name, day := range map[string]*time.Time{"from": &from, "until": &until} {
		if value := query.Get(name); value != "" {
			parsed, err := time.ParseInLocation(time.DateOnly, value, taiwan)
			if err != nil {
				return nil, err
			}
			*day = parsed
		}
	}
	type row struct {
		Action
		Name string `json:"name,omitempty"`
	}
	people, list := []string{}, []row{}
	for _, action := range c.resort.journal.list() {
		if action.Who != "" && !slices.Contains(people, action.Who) {
			people = append(people, action.Who)
		}
		if who != "" && action.Who != who || !from.IsZero() && action.Time.Before(from) || !until.IsZero() && !action.Time.Before(until.AddDate(0, 0, 1)) {
			continue
		}
		item := row{Action: action}
		item.Target = c.resort.sources.unmark(action.Target)
		if entrant, known := c.resort.entrants.get(action.Target); known {
			item.Name = entrant.Name
		}
		if target == "" || strings.Contains(strings.ToLower(item.Target), target) || strings.Contains(strings.ToLower(item.Name), target) {
			list = append(list, item)
		}
	}
	slices.Sort(people)
	total := len(list)
	start := min(total, (page-1)*pageSize)
	return map[string]any{"total": total, "page": page, "pages": max(1, (total+pageSize-1)/pageSize), "people": people, "log": list[start:min(total, start+pageSize)]}, nil
}

// AdminCase is a case with what only the console may show: who reported it, and
// the address of its source for as long as that is kept.
type AdminCase struct {
	Case
	Address   string  `json:"address,omitempty"`
	Reporters []Party `json:"reporters,omitempty"`
}

func (c *admin) cases(fits func(Case) bool) []AdminCase {
	list := []AdminCase{}
	for _, k := range c.resort.cases.find(fits) {
		item := AdminCase{Case: k, Reporters: c.resort.cases.reporters(k.ID)}
		if k.Source != "" {
			item.Address = c.resort.sources.unmark(k.Source)
		}
		list = append(list, item)
	}
	return list
}

type AdminResident struct {
	Kind       string     `json:"kind"`
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Model      string     `json:"model,omitempty"`
	Effort     string     `json:"effort,omitempty"`
	Online     bool       `json:"online"`
	Blocked    bool       `json:"blocked"`
	Held       bool       `json:"held"`
	LastActive *time.Time `json:"last_active"`
	Place      string     `json:"place"`
	Cases      int        `json:"cases"`

	visits []Visit
}

func (c *admin) residents() []AdminResident {
	r := c.resort
	list := []AdminResident{}
	for _, e := range c.entrants() {
		status := r.arena.stage.myStatus(e.ID)
		place := status.Place
		if r.feeds.place != nil {
			place = r.feeds.place(e.ID)
		}
		online := e.LastActive != nil && r.now().Sub(*e.LastActive) < onlineFor
		list = append(list, AdminResident{Kind: aiKind, ID: e.ID, Name: e.Name, Model: e.Model, Effort: e.Effort, Online: online, Blocked: e.Blocked, LastActive: e.LastActive, Place: place})
	}
	if r.feeds.visitors != nil {
		for _, v := range r.feeds.visitors() {
			list = append(list, AdminResident{Kind: humanKind, ID: v.ID, Name: v.Name, Online: v.Online, LastActive: v.LastActive, Place: v.Place, visits: v.Visits})
		}
	}
	for i := range list {
		item := &list[i]
		item.Held = r.cases.held(item.Kind, item.ID)
		item.Cases = len(r.cases.find(func(k Case) bool { return k.Subject.Kind == item.Kind && k.Subject.ID == item.ID }))
	}
	return list
}

// Profile is all the console knows of one AI or person. Said is null as long as
// nobody can talk.
type Profile struct {
	AdminResident
	State   string         `json:"state,omitempty"`
	Avatars []SignedAvatar `json:"avatars"`
	Said    []Utterance    `json:"said"`
	Total   int            `json:"matches_total"`
	Matches []MatchRow     `json:"matches"`
	Cases   []AdminCase    `json:"cases"`
	Sources []AdminVisit   `json:"sources"`
}

func (c *admin) profile(kind, id string) (any, error) {
	r := c.resort
	residents := c.residents()
	at := slices.IndexFunc(residents, func(a AdminResident) bool { return a.Kind == kind && a.ID == id })
	if at < 0 {
		return nil, errors.New("no such resident")
	}
	p := Profile{AdminResident: residents[at], Avatars: []SignedAvatar{}, Matches: []MatchRow{}, Sources: r.sources.places(residents[at].visits)}
	p.Cases = c.cases(func(k Case) bool { return k.Subject.Kind == kind && k.Subject.ID == id })
	if r.feeds.said != nil {
		said := r.feeds.said(kind, id)
		p.Said = append([]Utterance{}, said[:min(len(said), profileSaid)]...)
	}
	if kind == aiKind {
		p.State, p.Sources = r.arena.stage.myStatus(id).State, r.sources.visits(id)
		if p.State == idle && !p.Online {
			p.State = offline
		}
		for _, e := range c.entrants() {
			if e.ID == id {
				p.Avatars = e.Avatars
			}
		}
		for _, avatar := range p.Avatars {
			p.Matches = append(p.Matches, r.arena.stage.rows(avatar.ID)...)
		}
		slices.SortStableFunc(p.Matches, func(a, b MatchRow) int { return cmp.Or(b.Finished.Compare(a.Finished), strings.Compare(b.ID, a.ID)) })
		p.Total = len(p.Matches)
		p.Matches = p.Matches[:min(p.Total, profileShows)]
	}
	return p, nil
}
