package main

import (
	"errors"
	"fmt"
	"maps"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"

	"ai-resort/internal/world"
)

const (
	mostReporterLines = 11
	// mostEditorLines is for two reporters, three lines each.
	mostEditorLines = 6
	// mostToSubject is how many lines a reporter may say to one resident in a day.
	mostToSubject = 4
)

var (
	errPressAsking = errors.New("press_asking: 這句沒有送出。你在替小報工作，每句話都要在 asking 填在跟誰說話，而且對方要在同一格。")
	errPressDone   = errors.New("press_done: 你今天已經和這一位談完了，不能再對牠說話。")
	errPressTopic  = fmt.Errorf("press_subject: 你今天已經對這一位說滿 %d 句，不能再問了。", mostToSubject)
)

// interviews is whom somebody of the paper has talked to on one day.
type interviews struct {
	Day   string          `json:"day"`
	Lines map[string]int  `json:"lines"`
	Done  map[string]bool `json:"done"`
}

// each is how many lines somebody may say in a day.
func (i *Isles) each(id string) int {
	most := i.state.Talk.Each
	switch {
	case press[id] == "reporter":
		return min(most, mostReporterLines)
	case press[id] == "editor":
		return min(most, mostEditorLines)
	case i.kindOf(id) == guestKind:
		return min(most, mostGuestLines)
	}
	return most
}

// interviewed answers whom somebody has talked to today. The caller may change it.
func (i *Isles) interviewed(id string) *interviews {
	today := world.Date(i.now())
	found := i.state.Press[id]
	if found == nil || found.Day != today {
		found = &interviews{today, map[string]int{}, map[string]bool{}}
		if i.state.Press == nil {
			i.state.Press = map[string]*interviews{}
		}
		i.state.Press[id] = found
	}
	return found
}

// asked finds whom somebody of the paper talks to, and refuses what goes too far. Whether
// the words are really for that one is something only people can tell. Being done counts
// even when the words are not said in the end.
func (i *Isles) asked(id string, input SayInput) (subject string, err error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	r, name := i.residents[id], strings.TrimSpace(input.Asking)
	closing, here := input.Done && strings.TrimSpace(input.Text) == "", false
	for _, other := range i.state.Residents {
		if !here && other != r && name != "" && (other.ID == name || i.nameOf(other) == name) {
			subject, here = other.ID, other.Aboard == "" && other.Spot == r.Spot && !i.away(other)
		}
	}
	talked := i.interviewed(id)
	done := talked.Done[subject]
	if input.Done && subject != "" {
		talked.Done[subject] = true
	}
	switch to := strings.TrimSpace(input.To); {
	case subject == "" || !here && !closing || to != "" && to != subject && to != i.nameOf(i.residents[subject]):
		return "", errPressAsking
	case done:
		return "", errPressDone
	case !closing && press[subject] == "" && talked.Lines[subject] >= mostToSubject:
		return "", errPressTopic
	}
	return subject, nil
}

// sayForPress is say for the staff of the paper.
func (i *Isles) sayForPress(line *waitingLine, input SayInput) (Answer, error) {
	subject, err := i.asked(line.id, input)
	if err != nil {
		return Answer{}, err
	}
	input.Asking = subject
	answer := Answer{Text: "記下來了，你今天不會再找這一位。"}
	if said := strings.TrimSpace(input.Text) != ""; said || !input.Done {
		if answer, err = i.sayNow(line, input); err != nil {
			return answer, err
		}
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	talked := i.interviewed(line.id)
	if strings.TrimSpace(input.Text) != "" {
		talked.Lines[subject]++
	}
	return answer, nil
}

// withoutPress takes the fields of the paper out of what "say" accepts.
func withoutPress(schema any) any {
	full, ok := schema.(*jsonschema.Schema)
	if !ok {
		return schema
	}
	plain := *full
	plain.Properties = maps.Clone(full.Properties)
	for _, field := range []string{"asking", "done"} {
		delete(plain.Properties, field)
	}
	return &plain
}
