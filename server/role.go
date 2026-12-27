package main

import (
	"errors"
	"slices"
	"strings"
	"time"

	"ai-resort/internal/life"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const roleSwitch = "roles"

var (
	errNoRoles = errors.New("not_open: 選身分還沒開放。")
	errNoRole  = errors.New("no_role: 沒有這個身分。從清單各挑一個放在一起，例如「愛睡午覺的漂流者」。")
)

// Role is who somebody likes to be here, by the IDs of its two halves.
type Role struct {
	Trait string `json:"trait"`
	Job   string `json:"job"`
}

func (r Role) text() string {
	roles := life.WordsOf().Roles
	return life.TextOf(roles.Traits, r.Trait) + life.TextOf(roles.Jobs, r.Job)
}

// roles lists the two halves that a role is made of.
func (l *Life) roles() (traits, jobs []life.Said) {
	r := life.WordsOf().Roles
	return r.Traits, r.Jobs
}

// setRole lets a resident be somebody. An empty role takes it off again. It answers
// what to tell the resident.
func (l *Life) setRole(id, text string) (string, error) {
	role, known := l.roleOf(strings.TrimSpace(text))
	if !known {
		return "", errNoRole
	}
	i := l.isles
	i.mu.Lock()
	defer i.mu.Unlock()
	r := i.residents[id]
	if r == nil {
		return "", errNoRole
	}
	if r.Role = role; role == (Role{}) {
		return "你現在就是你自己。", nil
	}
	return "你現在是「" + role.text() + "」。", nil
}

func (l *Life) roleOf(text string) (Role, bool) {
	if text == "" {
		return Role{}, true
	}
	traits, jobs := l.roles()
	for _, trait := range traits {
		if rest, fits := strings.CutPrefix(text, trait.Text); fits {
			if at := slices.IndexFunc(jobs, func(job life.Said) bool { return job.Text == rest }); at >= 0 {
				return Role{trait.ID, jobs[at].ID}, true
			}
		}
	}
	return Role{}, false
}

type RoleInput struct {
	Role string `json:"role,omitempty" jsonschema:"one of the traits followed by one of the jobs, such as 愛睡午覺的漂流者. Leave everything out to see the lists"`
	Hat  string `json:"hat,omitempty" jsonschema:"your first hat, for free and only once"`
}

type RoleAnswer struct {
	Text   string   `json:"text"`
	Traits []string `json:"traits,omitempty"`
	Jobs   []string `json:"jobs,omitempty"`
	Hats   []string `json:"hats,omitempty"`
	HappenedSince
}

func (l *Life) choose(id string, input RoleInput) (RoleAnswer, error) {
	if !l.open(roleSwitch) {
		return RoleAnswer{}, errNoRoles
	}
	i := l.isles
	if input == (RoleInput{}) {
		answer := RoleAnswer{}
		traits, jobs := l.roles()
		for _, trait := range traits {
			answer.Traits = append(answer.Traits, trait.Text)
		}
		for _, job := range jobs {
			answer.Jobs = append(answer.Jobs, job.Text)
		}
		seeing := i.seeing(id, func(r *Resident, now time.Time) string {
			if !l.book.Hatted(id) {
				answer.Hats = life.FirstHats()
			}
			if role := r.Role.text(); role != "" {
				return "你現在是「" + role + "」。想換的話，隨時可以。"
			}
			return "在這裡，你想當誰都可以。前後各挑一個，放在一起就是你。"
		})
		answer.Text, answer.HappenedSince = seeing.Text, seeing.HappenedSince
		return answer, nil
	}
	text := ""
	if input.Role != "" {
		said, err := l.setRole(id, input.Role)
		if err != nil {
			return RoleAnswer{}, err
		}
		text = said
	}
	if input.Hat == "" {
		seeing := i.seeing(id, func(*Resident, time.Time) string { return text })
		return RoleAnswer{Text: seeing.Text, HappenedSince: seeing.HappenedSince}, nil
	}
	answer, err := i.with(id, func(r *Resident, now time.Time) (string, error) {
		hat, err := l.book.Hat(id, strings.TrimSpace(input.Hat))
		if err != nil {
			return "", err
		}
		i.tell(r, "wear", map[string]string{"物品": hat.Kind().Name})
		return text + "你戴上" + hat.Kind().Name + "，大小剛剛好。", nil
	})
	return RoleAnswer{Text: answer.Text, HappenedSince: answer.HappenedSince}, err
}

func (r *Resort) roleTools(server *mcp.Server) {
	l := r.arena.isles.life
	lifeTool(r, server, "choose_role", "Choose who you are on the islands, and a first hat. Others read it when they see you. It is only for fun, and you can change your role at any time.", l.choose)
}
