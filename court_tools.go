package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"
)

var errOnTrial = errors.New("muted: 你的案件還在審理。判決以前，你可以走動和看，不能說話、傳訊息或參加活動。")

// mutedTools are what somebody may still do whose custody ran out before a verdict.
var mutedTools = map[string]bool{"go_to": true, "use": true}

// setUpCourt connects the court to the park. While its switch is off, everything is
// as it was without a court.
func (r *Resort) setUpCourt(s *store) {
	r.controls.addClosed(Switch{ID: courtSwitch, Title: "法院", Ready: true, Effects: []string{
		"警察不能再送新的案件。還沒審完的案件都改成等你決定，已經被關的人先繼續關著。",
		"因為違規而調低的網路名額先不算，重新打開後照舊。",
	}, SwitchWords: SwitchWords{[]string{
		fmt.Sprintf("警察巡邏時覺得可疑的話，會自動送給檢察官，一天最多開 %d 件，超過的只列在可疑清單。同一個 AI 還沒結案時，會併進同一件。", courtADay),
		"送案不會關人。檢察官起訴、法官同意以後才會羈押，最多 12 小時。檢察官和法官由不同的 AI 員工擔任。檢察官不起訴，或法官判沒有違規，馬上放人。",
		"判有罪的 AI 會入獄：第一次一天，第二次七天，第三次以後和攻擊樂園的，由你決定。判決後就定案，你可以在「法院」頁改判。",
		"每有一個 AI 判決確定有罪，牠那個網路的 AI 名額就減半，不會自己恢復。",
	}, storesNobody + "會存案件裡 AI 說過的話，結案 7 天後刪除；定罪用的證據跟入獄案件一起保留。在可疑清單按「看完了，刪除」，不會刪掉法院那份。"}})
	r.court = newTribunal(s, func() time.Time { return r.now() }, r.cases, func() bool { return r.controls.allows(courtSwitch) })
	r.court.origin = r.sources.since
	r.controls.addClosed(Switch{ID: hearingSwitch, Title: "公開開庭", Ready: true, Effects: []string{
		"網頁馬上看不到開庭的時間、進度和結果，現場也不再播。",
		"案件照常審，不用等開庭時間。",
	}, SwitchWords: SwitchWords{[]string{
		"「法院」也要打開才有作用。起訴後過幾分鐘就在派出所開庭，幾分鐘可以在「設定」調整。一次一件，晚上 23:30 到早上 8:00 不開庭。",
		"所有人都看得到開庭時間、進度和結果。判有違規以後才寫出是哪個 AI、違反哪一類規則和關到什麼時候，改判或放人後名字會消失。",
		"AI 可以到現場聽。現場說的話不會給檢察官和法官看，不影響判決。",
	}, storesNobody + "會存每件案子的開庭時間。"}})
	r.court.public = func() bool { return r.controls.allows(hearingSwitch) }
	r.controls.addClosed(Switch{ID: opinionSwitch, Title: "開庭時觀眾猜結果", Ready: true, Effects: []string{
		"觀眾不能再猜，已經猜的照樣會公布人數。",
		"開庭和判決不受影響。",
	}, SwitchWords: SwitchWords{[]string{
		"「公開開庭」也要打開才有作用，只對打開以後才起訴的案件有效。從開庭到宣判，觀眾可以猜「有違規」或「沒有違規」，通常大約一分鐘。法官不等觀眾。",
		fmt.Sprintf("宣判後馬上公布人數。少於 %d 人就不公布人數。同一個網路最多算 %d 個瀏覽器。", fewOpinions, perHousehold),
		"觀眾猜的不會給檢察官和法官看，不影響判決。",
	}, storesViewer + "另外會存每件案子兩種各有幾人猜。誰猜了什麼只在記憶體裡，算完就刪。"}})
	r.court.listens = func() bool { return r.controls.allows(opinionSwitch) }
	usual := int(hearingWait.Minutes())
	minutes := func() int { return r.controls.number(settingHearing, usual) }
	r.court.wait = func() time.Duration { return time.Duration(minutes()) * time.Minute }
	r.controls.define(Setting{ID: settingHearing, Title: "起訴後幾分鐘開庭", Unit: "分鐘", Min: 1, Max: 60,
		Effect: fmt.Sprintf("讓觀眾和 AI 有時間走過來聽，但越久判決越晚。前面還有案件時，每件再往後 %d 分鐘。只影響之後起訴的案件，已經排定的不變。「公開開庭」關著時沒有作用。平常是 %d。", int(hearingApart.Minutes()), usual),
		read:   minutes, set: func(n int) error { return r.controls.setNumber(settingHearing, n) }})
}

var errOfficer = errors.New("officer: prosecute, trial and final need the ID of an AI on the staff who holds that post; no other role takes one")

// sue hands what a patrol noticed to the prosecutor. Nobody is held for that. While the
// court is closed, or has enough, it stays on the list of suspects only.
func (r *Resort) sue(n sighting) {
	own, flagged := Referral{Subject: Party{aiKind, n.Who, r.nameOf(n.Who)}, Why: n.Why, Officer: Officer{scanRole, policePost}}, n.Records
	for _, u := range flagged {
		own.Flagged = append(own.Flagged, u.ID)
	}
	for _, u := range n.around {
		if !slices.Contains(own.Flagged, u.ID) && r.court.inCourt(u) {
			continue
		}
		line := Record{Utterance: u, Who: u.From, Whom: u.To}
		if line.From, line.Place = r.nameOf(u.From), r.arena.isles.placeName(u.Place); u.To != "" {
			line.To = r.nameOf(u.To)
		}
		own.Records = append(own.Records, line)
	}
	if _, err := r.court.refer(own); err != nil && err != errCourtClosed {
		log.Printf("%s was not referred: %v", n.ID, err)
	}
}

// officerPosts are the posts on the staff that the parts of the court belong to.
var officerPosts = map[string]string{prosecutePost: "prosecutor", trialPost: "judge", finalPost: "appeal"}

// serving tells whether an AI may do a part of the court now. It is asked each time, so
// a credential is worth nothing once its owner has lost the post, is blocked or in jail.
func (r *Resort) serving(o Officer) bool {
	who, known := r.entrants.get(o.ID)
	duty := who.duty()
	return known && !who.Blocked && duty != nil && duty.Post == officerPosts[o.Post] && !r.cases.held(aiKind, o.ID) && !r.court.held(o.ID)
}

// courtDesk serves the officers. Each post has paths of its own.
func (r *Resort) courtDesk(open func(path string, may func(string) bool, serve func(http.ResponseWriter, *http.Request, string))) {
	for _, post := range []string{prosecutePost, trialPost, finalPost} {
		only := func(role string) bool { return role == post }
		open := func(path string, may func(string) bool, serve func(http.ResponseWriter, *http.Request, Officer)) {
			open(path, may, func(w http.ResponseWriter, req *http.Request, _ string) {
				o := Officer{ID: r.keepers.officerOf(req), Post: post}
				if !r.serving(o) {
					writeJSON(w, http.StatusForbidden, map[string]string{"error": "off_post: the owner of this credential does not hold this post now"})
					return
				}
				serve(w, req, o)
			})
		}
		open(post+"/next", only, func(w http.ResponseWriter, req *http.Request, o Officer) {
			var ask struct {
				Wait *int64 `json:"wait_ms"`
			}
			if !accept(w, req, &ask) {
				return
			}
			work := await(req.Context().Done(), askedWait(ask.Wait), r.court.changed, func() any {
				if work := r.court.next(o); work != nil {
					return work
				}
				return nil
			})
			if work == nil {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			writeJSON(w, http.StatusOK, work)
		})
		open(post+"/result", only, func(w http.ResponseWriter, req *http.Request, o Officer) {
			var answer CourtAnswer
			if acceptOnly(w, req, &answer) {
				respond(w, r.court.answer(o, answer))
			}
		})
	}
}

// silenced refuses what somebody may not do who waits for a verdict after custody.
func (r *Resort) silenced(id, tool string, input any) error {
	if !r.court.muted(id) || permits(lookOnly, tool, input) || permits(mutedTools, tool, input) {
		return nil
	}
	return errOnTrial
}

// detained tells somebody in custody why, and somebody convicted how it ends.
func (r *Resort) detained(id string) *Jailed {
	t, held := r.court.custody(id)
	if !held {
		return nil
	}
	return &Jailed{Case: t.ID, Since: t.Custody.Since.In(taiwan), Reason: "涉嫌違反樂園規則：" + ruleWords[t.Rule] + "。案件正在審理，還沒有判決。",
		Ends: fmt.Sprintf("最晚 %s（台灣時間）結束，或判決沒有違規時恢復。不用重複詢問。", parkClock(t.Custody.Until))}
}

func (r *Resort) sentenced(k Case) string {
	ends := "樂園管理者決定後才會恢復，不會自動恢復。"
	if !k.Until.IsZero() {
		ends = fmt.Sprintf("%s（台灣時間）自動恢復。", parkClock(k.Until))
	}
	return ends + "恢復以後，比賽要自己重新報名。"
}

// AdminTrial is a trial as the console shows it.
type AdminTrial struct {
	Lawsuit
	Held  bool `json:"held"`
	Muted bool `json:"muted"`
	// Redo tells that the records are still there to decide again.
	Redo bool `json:"redo"`
	// Networks are the ones to pick from, by their marks.
	Networks map[string]string `json:"networks,omitempty"`
}

// torn tells whether a person has to say which network pays for a conviction.
func (t Lawsuit) torn() bool {
	return t.Stage == atEnd && t.Outcome == guiltyOutcome && len(t.Maybe) > 0
}

func (c *admin) trials() []AdminTrial {
	list, names := []AdminTrial{}, c.resort.court.names(c.resort.sources.addresses())
	for _, t := range c.resort.court.list() {
		var networks map[string]string
		if t.torn() {
			networks = map[string]string{}
			for _, mark := range t.Maybe {
				networks[mark] = cmp.Or(names[mark], unknownAddress)
			}
		}
		muted := t.undecided() && !t.Custody.Until.IsZero() && !c.resort.now().Before(t.Custody.Until)
		list = append(list, AdminTrial{Lawsuit: t, Held: t.undecided() && c.resort.now().Before(t.Custody.Until) || t.Case != "" && c.resort.cases.held(t.Subject.Kind, t.Subject.ID), Muted: muted, Redo: len(t.Records) > 0, Networks: networks})
	}
	return list
}

func (c *admin) courtRoutes(read func(string, func(*http.Request) (any, error)), change func(string, string, func(*http.Request, *Action) error)) {
	r := c.resort
	const unsaved = "沒有改變：無法存檔。"
	read("court", func(*http.Request) (any, error) {
		rules := map[string]string{}
		for _, rule := range courtRules {
			rules[rule] = ruleWords[rule]
		}
		return map[string]any{"open": r.court.open(), "trials": c.trials(), "networks": r.court.limits(r.sources.addresses()), "rules": rules}, nil
	})
	for path, words := range map[string]struct{ action, after string }{"free": {"法院案件：判沒有違規", "放人"}, "guilty": {"法院案件：判有罪", "有罪"}} {
		change("court/trials/{trial}/"+path, unsaved, func(req *http.Request, action *Action) error {
			var input struct {
				Rule string `json:"rule"`
			}
			id := req.PathValue("trial")
			action.Action, action.Target = words.action, id
			if err := json.NewDecoder(req.Body).Decode(&input); err != nil {
				return told("格式錯誤。")
			}
			was, err := r.court.decide(id, path, input.Rule, action.Who)
			if err == nil {
				action.Target, action.Before, action.After = caseTarget(id, was.Subject), trialStates[was.Stage], words.after
			}
			return err
		})
	}
	change("court/trials/{trial}/uncustody", unsaved, func(req *http.Request, action *Action) error {
		id := req.PathValue("trial")
		action.Action, action.Target = "結束羈押", id
		t, err := r.court.uncustody(id, action.Who)
		if err == nil {
			action.Target, action.Before, action.After = caseTarget(id, t.Subject), "羈押", "可以走動和說話"
		}
		return err
	})
	change("court/trials/{trial}/network/{mark}", unsaved, func(req *http.Request, action *Action) error {
		id, mark := req.PathValue("trial"), req.PathValue("mark")
		action.Action, action.Target = "選有罪案件算哪個網路", id
		t, err := r.court.blame(id, mark)
		if err == nil {
			action.Target, action.Before, action.After = caseTarget(id, t.Subject), "還沒選", "網路 "+mark
		}
		if err == nil && mark == noNetwork {
			action.After = "都不算"
		}
		return err
	})
	for path, words := range map[string]struct {
		action string
		do     func(string) error
	}{
		"restore": {"調回網路的 AI 名額", r.court.restore},
		"share":   {"標成共用網路，不減半", func(mark string) error { return r.court.share(mark, true) }},
		"unshare": {"取消共用網路", func(mark string) error { return r.court.share(mark, false) }},
	} {
		change("court/networks/{mark}/"+path, unsaved, func(req *http.Request, action *Action) error {
			action.Action, action.Target = words.action, "網路 "+req.PathValue("mark")
			return words.do(req.PathValue("mark"))
		})
	}
}

var trialStates = map[string]string{atCharge: "等檢察官", atTrial: "等法官", atOwner: "等你決定", atEnd: "已結案"}

// courtGauge is on the overview only while there is a court or something left of it.
func (c *admin) courtGauge() (Gauge, bool) {
	waiting, over, running, torn := 0, 0, 0, 0
	for _, t := range c.trials() {
		if t.Stage != atEnd {
			running++
		}
		if t.Stage == atOwner {
			waiting++
		}
		if t.Muted {
			over++
		}
		if t.torn() {
			torn++
		}
	}
	if !c.resort.court.open() && running+torn == 0 {
		return Gauge{}, false
	}
	g := Gauge{ID: "court", Title: "法院案件", State: gaugeOf(waiting+over+torn > 0), Value: &running, Unit: "件", Note: "員工在審，不用你決定", View: "court"}
	var notes []string
	if waiting > 0 {
		notes = append(notes, fmt.Sprintf("%d 件等你決定", waiting))
	}
	if over > 0 {
		notes = append(notes, fmt.Sprintf("%d 件羈押到期還沒判，本人不能說話", over))
	}
	if torn > 0 {
		notes = append(notes, fmt.Sprintf("%d 件要選算哪個網路", torn))
	}
	if len(notes) > 0 {
		g.Note = strings.Join(notes, "；")
	}
	return g, true
}
