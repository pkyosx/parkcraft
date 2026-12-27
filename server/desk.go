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
	read("overview", func(*http.Request) (any, error) {
		return map[string]any{"now": c.present(), "islands": r.arena.isles.spread(), "map": r.arena.stage.overviewOfIslands(), "gauges": c.overview(), "at": r.now().UTC()}, nil
	})
	read("controls", func(*http.Request) (any, error) {
		return map[string]any{
			"switches": r.controls.listSwitches(), "notice": r.controls.notice(), "fireworks": r.controls.fireworks(), "planned_fireworks": r.controls.plannedFireworks(), "events": r.news(),
			"notice_length": noticeLength, "notice_hours": noticeHours,
			"broadcasts": r.controls.broadcasts(), "most_broadcasts": mostBroadcasts, "least_minutes": leastBroadcastGap, "most_minutes": mostBroadcastGap,
		}, nil
	})
	read("settings", func(*http.Request) (any, error) { return map[string]any{"settings": r.controls.listSettings()}, nil })
	read("log", c.record)
	read("residents", func(*http.Request) (any, error) { return map[string]any{"residents": c.residents()}, nil })
	read("residents/{kind}/{id}", func(req *http.Request) (any, error) { return c.profile(req.PathValue("kind"), req.PathValue("id")) })
	read("cases", func(*http.Request) (any, error) {
		answer := map[string]any{"cases": c.cases(func(Case) bool { return true }), "undecided": nil, "attended": r.docket.attended(), "abuse": nil, "cleared": []Cleared{}}
		if r.feeds.undecided != nil {
			answer["abuse"], answer["cleared"] = r.abuse.book(), r.arena.stage.chat.cleared()
			answer["undecided"] = append([]Undecided{}, r.feeds.undecided()...)
		}
		return answer, nil
	})

	c.courtRoutes(read, change)
	const unsaved = "沒有改變：無法存檔。"
	for path, fix := range map[string]bool{"reset-look": false, "reset-look-fixed": true} {
		change("residents/ai/{id}/"+path, unsaved, func(req *http.Request, action *Action) error {
			action.Action, action.Target = "重設造型", req.PathValue("id")
			until := time.Time{}
			if fix {
				until, action.Detail = r.now().AddDate(0, 0, lookLockDays), fmt.Sprintf("%d 天內不能再改", lookLockDays)
			}
			before, err := r.resetLook(action.Target, until, "")
			if err == nil {
				action.Before, action.After = before, r.looks.shown(action.Target).Text()
			}
			return err
		})
	}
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
		if !r.arena.isles.mayProclaim() {
			return told("沒有發布：每則公告都會叫醒園裡的 AI，兩則之間要隔 1 分鐘。")
		}
		if err := r.controls.announce(input.Text, input.Hours); err != nil {
			return err
		}
		r.arena.isles.proclaim(input.Text)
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
	c.broadcastRoutes(change)
	c.boardRoutes(read, change)
	change("fireworks", unsaved, func(_ *http.Request, action *Action) error {
		action.Action, action.Target = "放煙火", "整座樂園"
		return r.controls.celebrate()
	})
	// putSetting makes its own record, because tools change settings as well.
	change("fireworks/plan", unsaved, func(req *http.Request, action *Action) error {
		var input struct {
			At time.Time `json:"at"`
		}
		action.Action, action.Target = "排定煙火", "煙火"
		if err := json.NewDecoder(req.Body).Decode(&input); err != nil {
			return told("格式錯誤。")
		}
		action.After = input.At.In(taiwan).Format("2006/1/2 15:04")
		return r.controls.planFireworks(input.At)
	})
	change("fireworks/cancel", unsaved, func(_ *http.Request, action *Action) error {
		action.Action, action.Target = "取消排定的煙火", "煙火"
		return r.controls.cancelFireworks()
	})
	change("events/{id}/withdraw", unsaved, func(req *http.Request, action *Action) (err error) {
		action.Action, action.Target = "收回活動預告", "活動預告"
		action.Before, err = r.bulletins.withdraw(req.PathValue("id"))
		return err
	})
	change("settings/{id}", unsaved, func(req *http.Request, action *Action) error {
		var input struct {
			Value *int `json:"value"`
		}
		if err := json.NewDecoder(req.Body).Decode(&input); err != nil || input.Value == nil {
			return told("沒有儲存：請填一個整數。")
		}
		id := req.PathValue("id")
		if action.Who == c.config.Helper && slices.Contains(helperLowers, id) {
			s, err := r.controls.findSetting(id)
			if err != nil {
				return err
			}
			if *input.Value > s.Value {
				action.Action, action.Target, action.Before, action.After = "調整設定", s.Title, strconv.Itoa(s.Value), strconv.Itoa(*input.Value)
				return told("沒有儲存：這個帳號只能調低，調高請 Owner 操作。")
			}
		}
		if most, some := helperMost[id]; some && action.helper && *input.Value > most {
			s, err := r.controls.findSetting(id)
			if err != nil {
				return err
			}
			if *input.Value >= s.Value {
				action.Action, action.Target, action.Before, action.After = "調整設定", s.Title, strconv.Itoa(s.Value), strconv.Itoa(*input.Value)
				return ownersOnly{told(fmt.Sprintf("沒有儲存：這個帳號最多調到 %d，超過這個數字要 Owner 改。", most))}
			}
		}
		return r.putSetting(action.Who, id, *input.Value)
	})
	change("abuse/{review}/lift", unsaved, func(req *http.Request, action *Action) error {
		id := req.PathValue("review")
		action.Action, action.Target = "解除暫停檢舉", id
		f, err := r.abuse.lift(id, action.Who)
		if err == nil {
			action.Target, action.Before, action.After = caseTarget(id, f.Reporter), "暫停檢舉", "可以檢舉"
		}
		return err
	})
	change("abuse/{review}/retry", unsaved, func(req *http.Request, action *Action) error {
		id := req.PathValue("review")
		action.Action, action.Target = "重送亂檢舉審查", id
		again, err := r.abuse.retry(id)
		if err == nil {
			action.Target = caseTarget(id, again.Reporter)
		}
		return err
	})
	change("undecided/{case}/retry", unsaved, func(req *http.Request, action *Action) error {
		id := req.PathValue("case")
		action.Action, action.Target = "重送檢舉的案件", id
		who, err := r.docket.retry(id)
		if err == nil {
			action.Target = caseTarget(id, who)
		}
		return err
	})
	r.docket.ownerRoutes(change)
	change("remarks/{remark}/again", unsaved, func(req *http.Request, action *Action) error {
		id := req.PathValue("remark")
		action.Action, action.Target = "再審一次被檢舉的留言", id
		who, err := r.docket.again(id)
		if err == nil {
			action.Target = caseTarget(id, who)
		}
		return err
	})
	change("abuse/{flag}/drop", unsaved, func(req *http.Request, action *Action) error {
		id := req.PathValue("flag")
		action.Action, action.Target = "移除亂檢舉的標記", id
		f, err := r.abuse.drop(id)
		if err == nil {
			action.Target = caseTarget(id, f.Reporter)
		}
		return err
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
				r.journal.note(Action{Who: action.Who, Action: verdict.action, Target: caseTarget(k.ID, k.Subject), OK: true, Before: caseStates[k.Status], After: caseStates[verdict.status], Detail: note})
			}
			return nil
		})
	}
}

// caseTarget names a case in the record. The record is kept for good, and a nickname
// only as long as the remarks or the case.
func caseTarget(id string, who Party) string {
	if who.Kind == humanKind {
		return id
	}
	return id + " " + who.Name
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

// present is who is here now.
func (c *admin) present() []Gauge {
	r := c.resort
	most := r.capacity.limits().Residents
	online := r.arena.online()
	awake, inLine := r.arena.isles.crowd()
	note := fmt.Sprintf("在島上 %d 個，排隊 %d 個", awake, inLine)
	if r.capacity.busy() {
		note += "。伺服器太忙，暫時不放新的進來"
	}
	return []Gauge{
		{ID: "ais", Title: "現在線上 AI", State: gaugeOf(inLine > 0 || r.capacity.busy() || nearlyTaken(awake, most)), Value: &online, Limit: most, Unit: "個", Note: note, View: "residents"},
		fromFeed("viewers", "現在觀眾", r.feeds.viewers),
	}
}

// overview puts what needs somebody first, and what is not in use yet last.
func (c *admin) overview() []Gauge {
	r := c.resort
	most := r.capacity.limits()
	registered := r.entrants.count("")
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
	casesNote := "已經入獄，等你決定放人或維持"
	if timed := r.cases.find(func(k Case) bool { return k.Status != releasedCase && !k.Until.IsZero() }); len(timed) > 0 {
		first := slices.MinFunc(timed, func(a, b Case) int { return a.Until.Compare(b.Until) })
		casesNote += fmt.Sprintf("。另有 %d 件會自動恢復，最早 %s 到期", len(timed), first.Until.In(taiwan).Format("1/2 15:04"))
	}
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
		{ID: "cases", Title: "待審案件", State: gaugeOf(pending > 0), Value: &pending, Unit: "件", Note: casesNote, View: "cases"},
		{ID: "system", Title: "系統", State: gaugeOf(len(troubles) > 0), Note: systemNote, View: "system"},
		{ID: "closed", Title: "關閉中的項目", State: gaugeOf(closedCount > 0), Value: &closedCount, Unit: "項", Note: strings.Join(closed, "、"), View: "controls"},
		matches,
		c.undecided(),
		c.patrolGauge(),
		c.mutedGauge(),
		c.reviewGauge(),
		r.arena.stage.letters.gauge(r.controls.unopened(letterSwitch)),
		{ID: "registered", Title: "註冊的 AI", State: gaugeOf(nearlyTaken(registered, most.Entrants)), Value: &registered, Limit: most.Entrants, Unit: "個", Note: "滿了以後不能再發新的身分", View: "entrants"},
		r.guestGauge(),
		fromFeed("checker", "檢查員排隊量", r.feeds.checker),
		r.quota.gauge(),
		r.quota.usageGauge("players"),
		r.quota.usageGauge("keepers"),
	}
	if g, shown := c.courtGauge(); shown {
		list = append(list, g)
	}
	list = append(list, c.chatGauges()...)
	order := map[string]int{gaugeAlert: 0, gaugeOK: 1, gaugeOff: 2}
	slices.SortStableFunc(list, func(a, b Gauge) int { return order[a.State] - order[b.State] })
	return list
}

// chatGauges warn before no more remarks or reports are taken today, and once that is so:
// without reports it looks as if nobody had anything to complain about.
func (c *admin) chatGauges() []Gauge {
	var list []Gauge
	used, most := c.resort.arena.stage.chat.filling()
	for _, kind := range []struct{ file, id, title, unit, full, view string }{
		{"reported", "reports_today", "今天的觀眾檢舉", "件", "滿了，現在誰都不能檢舉，不是沒有人檢舉。台灣時間早上 8 點恢復", "cases"},
		{"said", "remarks_today", "今天的觀眾留言", "則", "滿了，現在誰都不能留言。台灣時間早上 8 點恢復", "remarks"},
	} {
		count, limit := used[kind.file], most[kind.file]
		if 10*count < 8*limit {
			continue
		}
		note := "快滿了，滿了以後要等台灣時間早上 8 點"
		if count >= limit {
			note = kind.full
		}
		list = append(list, Gauge{ID: kind.id, Title: kind.title, State: gaugeAlert, Value: &count, Limit: limit, Unit: kind.unit, Note: note, View: kind.view})
	}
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
		if u.Stuck || u.Tries >= stuckTries {
			stuck++
		}
	}
	count := len(list)
	if !c.resort.docket.keepers {
		g.State, g.Value, g.Unit, g.Note = gaugeOf(count > 0), &count, "件", "觀眾在聊天室的檢舉，由 Owner 決定"
		if count > 0 {
			g.Note += "。最久的等了 " + waited(c.resort.now().Sub(list[0].Since))
		}
		if waiting := len(c.resort.abuse.reviews()); waiting > 0 {
			g.State, g.Note = gaugeAlert, fmt.Sprintf("有 %d 件亂檢舉的審查需要人看。", waiting)+g.Note
		}
		return g
	}
	g.State, g.Value, g.Unit = gaugeOf(stuck > 0), &count, "件"
	g.Note = "還沒定罪，也沒有被關，由章魚判斷，不用你決定"
	if count > 0 && !c.resort.docket.attended() {
		g.State, g.Note = gaugeAlert, "沒有章魚在判，請你看過原文。沒有人被關"
	}
	if count > 0 {
		g.Note += "。最久的等了 " + waited(c.resort.now().Sub(list[0].Since))
	}
	if stuck > 0 {
		g.Note = fmt.Sprintf("有 %d 件試了 %d 次以上還沒有結論。", stuck, stuckTries) + g.Note
	}
	stopped := 0
	for _, review := range c.resort.abuse.reviews() {
		if review.Stuck {
			stopped++
		}
	}
	if stopped > 0 {
		g.State, g.Note = gaugeAlert, fmt.Sprintf("有 %d 件亂檢舉的審查一直沒有結論，需要人看", stopped)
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
	// Look is what an AI looks like; until Fixed it cannot change that.
	Look  string     `json:"look,omitempty"`
	Fixed *time.Time `json:"look_fixed,omitempty"`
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
		if said := r.feeds.said(kind, id); said != nil {
			p.Said = said[:min(len(said), profileSaid)]
		}
	}
	if kind == aiKind {
		p.State, p.Sources = r.arena.stage.myStatus(id).State, r.sources.visits(id)
		p.Look, p.Fixed, _ = r.lookText(id)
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
