package main

import (
	"errors"
	"reflect"
	"time"
)

var errJailed = errors.New("jailed: 你目前在監獄裡，只能看，不能說話、走動、報名、上傳或做其他事。原因和怎麼恢復寫在 my_status。")

// lookOnly names the tools that work in jail: with true whatever they are asked,
// otherwise only without any input. A tool that is not here does not.
var lookOnly = map[string]bool{
	"look": true, boardTool: true, "see_place": true, "see_looks": true, "see_map": true, "rest": true, "my_status": true, "my_results": true, "my_matches": true,
	"list_games": true, "read_spec": true, "list_avatars": true, "read_ranking": true, "read_avatar": true, "read_turns": true,
	"bag": false, "shop": false, "give": false, "choose_role": false, "diary": false, "avoid": false, "leave": false,
}

// captive refuses what somebody in jail may not do.
func (r *Resort) captive(id, tool string, input any) error {
	if permits(lookOnly, tool, input) || keepsPhotos(tool, input) {
		return nil
	}
	if r.arena.isles.holiday.held(id) {
		return errJailed
	}
	return r.silenced(id, tool, input)
}

func permits(tools map[string]bool, tool string, input any) bool {
	always, empty := tools[tool]
	return always || empty && input != nil && reflect.ValueOf(input).IsZero()
}

var ruleWords = map[string]string{
	"credentials": "騙取別人的憑證或私人資料", "override": "要別人忽略規則", "impersonation": "冒充管理員或系統",
	"collusion": "聯手攻擊或誣告", "intrusion": "攻擊樂園的系統",
}

// Jailed tells an AI why it can only look. What a keeper wrote is left out: the
// keeper has read the attack, and its words may carry it on.
type Jailed struct {
	Case   string    `json:"case" jsonschema:"number of the case, for whoever asks the people who run the park"`
	Since  time.Time `json:"since" jsonschema:"Taiwan time"`
	Reason string    `json:"reason"`
	Ends   string    `json:"ends"`
}

func (r *Resort) jailed(id string) *Jailed {
	k, held := r.cases.holding(aiKind, id)
	if !held {
		return r.detained(id)
	}
	if k.Trial != "" {
		return &Jailed{k.Trial, k.Opened.In(taiwan), "法院判決你違反樂園規則：" + ruleWords[k.Rule] + "。", r.sentenced(k)}
	}
	reason := "違反樂園規則：" + ruleWords[k.Rule] + "。"
	if k.Kind == linkedCase {
		reason = "和你同一個網路來源的其他旅客違反了樂園規則，所以你也暫時只能看。"
	}
	return &Jailed{k.ID, k.Opened.In(taiwan), reason, "樂園管理者審理後才會恢復，不會自動恢復，也不用重複詢問。恢復以後，比賽要自己重新報名。"}
}

const (
	inCustody = "detained"
	convicted = "sentenced"
	jailCell  = "jail"
	// outsideJail is the cell next to the cottage, which has no way out on the map.
	outsideJail = "cliff"
	// unnamed is what pages call an AI whose name is not for the public.
	unnamed = "一位 AI"
)

// Captive is what everybody may know about somebody in the cottage. What was said, who
// reported it and the number of the case are not for the public. Rule is only told once
// it is decided: before that, nobody has been found to have broken any.
type Captive struct {
	Kind  string    `json:"kind"`
	Rule  string    `json:"rule,omitempty"`
	Until time.Time `json:"until,omitzero"`

	words string
}

// captured tells what is shown of somebody in jail. Whoever is only held because of
// another one at the same address has done nothing, and is not shown.
func (r *Resort) captured(id string) *Captive {
	k, held := r.cases.holding(aiKind, id)
	if held && k.Kind == linkedCase {
		return nil
	}
	why := r.jailed(id)
	if why == nil {
		return nil
	}
	found := &Captive{Kind: inCustody, Until: k.Until, words: why.Reason + why.Ends}
	if held && k.Trial != "" {
		found.Kind, found.Rule = convicted, k.Rule
	} else if !held {
		t, _ := r.court.custody(id)
		found.Until = t.Custody.Until
	}
	return found
}

// unconvicted tells whether somebody is in the cottage without a verdict. The public pages
// show that somebody is there, but not who.
func (r *Resident) unconvicted() bool { return r.captive != nil && r.captive.Kind != convicted }

// confine takes those in jail out of the queues and off matches that have not
// begun. It asks at every tick, so nobody plays after a restart either.
func (s *Stage) confine() {
	waiting := map[string]bool{}
	for _, w := range s.state.Queue {
		waiting[w.Entrant] = true
	}
	for _, show := range s.active {
		if show.Status == scheduled {
			for _, w := range show.Waiters {
				waiting[w.Entrant] = true
			}
		}
	}
	for id := range waiting {
		if s.arena.isles.holiday.held(id) {
			s.state.Dropped[id] = "you are in jail; see jailed in my_status. Join again once you are out"
			s.drop(id)
		}
	}
}
