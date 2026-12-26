// Package avatar runs player scripts. A script defines play(view) and returns an
// action; it can call submit(action) first to leave a provisional answer.
package avatar

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

type Limits struct {
	Steps       int `json:"steps"`
	MemoryBytes int `json:"memory_bytes"`
	SourceBytes int `json:"source_bytes"`
}

var DefaultLimits = Limits{Steps: 1_000_000, MemoryBytes: 16 << 20, SourceBytes: 256 << 10}

// RejectionSteps is charged for every refused action, which bounds how often a
// script can be asked again within one turn.
const RejectionSteps = 10_000

const (
	maxActionNodes = 64
	maxActionText  = 256
	maxActionBytes = 400
	keptRejections = 20
	// ShownRejections is how many of the latest refusals a script is told about.
	ShownRejections = 3
	// hangGuard only fires if the metering has a hole. It depends on the
	// machine, so a match that reaches it is abandoned instead of recorded.
	hangGuard = 30 * time.Second
)

// Faults stop a turn before play returns a legal action.
const (
	OverSteps  = "steps"
	OverMemory = "memory"
	Failed     = "error"
	Hung       = "hung"
)

type Rejection struct {
	Action any    `json:"action"`
	Reason string `json:"reason"`
	// Attempt counts refusals within the turn, from 1.
	Attempt int `json:"attempt"`
}

type FaultDetail struct {
	Message string `json:"message"`
	Line    int    `json:"line,omitempty"`
}

type Usage struct {
	Steps  int `json:"steps"`
	Memory int `json:"memory_bytes"`
}

type Outcome struct {
	// Action is nil when the script never offered a legal one.
	Action   any
	Fault    string
	Detail   *FaultDetail
	Rejected []Rejection
	Refusals int
	Submits  int
	Usage    Usage
}

type Avatar struct {
	limits  Limits
	play    starlark.Callable
	Loading Outcome
}

var dialect = &syntax.FileOptions{While: true, TopLevelControl: true, GlobalReassign: true, Recursion: true}

func (l Limits) thread() (*starlark.Thread, *meter) {
	thread := &starlark.Thread{Name: "avatar"}
	thread.SetMaxExecutionSteps(uint64(l.Steps))
	m := &meter{thread: thread, limit: uint64(l.MemoryBytes)}
	thread.Guard = m
	return thread, m
}

func builtin(name string, call func(*starlark.Thread, starlark.Tuple) (starlark.Value, error)) *starlark.Builtin {
	return starlark.NewBuiltin(name, func(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
		if len(kwargs) > 0 {
			return nil, fmt.Errorf("%s takes no keyword arguments", b.Name())
		}
		return call(thread, args)
	})
}

type session struct {
	check     func(any) error
	outcome   *Outcome
	tentative any
	recent    []Rejection
}

const sessionKey = "session"

var predeclared = starlark.StringDict{
	"submit": builtin("submit", func(thread *starlark.Thread, args starlark.Tuple) (starlark.Value, error) {
		if len(args) != 1 {
			return nil, errors.New("submit takes one action")
		}
		s, ok := thread.Local(sessionKey).(*session)
		if !ok {
			return nil, errors.New("submit only works inside play")
		}
		action, reason, err := s.offer(thread, args[0])
		if err != nil {
			return nil, err
		}
		if reason != "" {
			return starlark.String(reason), nil
		}
		s.tentative = action
		s.outcome.Submits++
		return starlark.None, nil
	}),
	"steps_left": builtin("steps_left", func(thread *starlark.Thread, args starlark.Tuple) (starlark.Value, error) {
		if len(args) != 0 {
			return nil, errors.New("steps_left takes no arguments")
		}
		return starlark.MakeInt(thread.Guard.(*meter).left()), nil
	}),
}

func (m *meter) left() int {
	return int(m.thread.StepLimit() - min(m.thread.Steps, m.thread.StepLimit()))
}

// Load compiles the script and runs its top level under one full allowance. The
// globals are frozen afterwards, so no turn can leave anything for the next.
func Load(name, source string, limits Limits) (*Avatar, error) {
	if len(source) > limits.SourceBytes {
		return nil, fmt.Errorf("script is %d bytes; the limit is %d", len(source), limits.SourceBytes)
	}
	a := &Avatar{limits: limits}
	file, err := dialect.Parse(name, source, 0)
	if err != nil {
		// Parentheses would compare a truth value with a number.
		return nil, errors.New(strings.Replace(err.Error(), "(use parens)", "(write a <= b and b < c)", 1))
	}
	if err := inspect(file); err != nil {
		return nil, err
	}
	program, err := starlark.FileProgram(file, predeclared.Has)
	if err != nil {
		return nil, err
	}
	thread, m := limits.thread()
	globals, err := guarded(thread, func() (starlark.StringDict, error) {
		globals, err := program.Init(thread, predeclared)
		if err != nil {
			return nil, err
		}
		seen := make(map[starlark.Value]bool)
		for _, name := range globals.Keys() {
			if _, err := m.walk(globals[name], forFreeze, seen, 0); err != nil {
				return nil, err
			}
		}
		globals.Freeze()
		return globals, nil
	})
	m.report(&a.Loading, err)
	if err != nil {
		return nil, &LoadError{Fault: a.Loading.Fault, Detail: *a.Loading.Detail}
	}
	play, ok := globals["play"].(*starlark.Function)
	if !ok {
		return nil, &LoadError{Fault: Failed, Detail: FaultDetail{Message: "程式裡要有 play(view)，化身才知道怎麼出手（must define play(view)）"}}
	}
	a.play = play
	return a, nil
}

type LoadError struct {
	Fault  string
	Detail FaultDetail
}

func (e *LoadError) Error() string {
	if e.Detail.Line > 0 {
		return fmt.Sprintf("line %d: %s", e.Detail.Line, e.Detail.Message)
	}
	return e.Detail.Message
}

func guarded[T any](thread *starlark.Thread, run func() (T, error)) (result T, err error) {
	alarm := time.AfterFunc(hangGuard, func() { thread.Cancel(Hung) })
	defer alarm.Stop()
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("internal error: %v", r)
		}
	}()
	return run()
}

func (m *meter) report(o *Outcome, err error) {
	o.Usage = Usage{Steps: int(m.thread.StepLimit()) - m.left(), Memory: int(m.peak)}
	if err == nil {
		return
	}
	detail := &FaultDetail{Message: err.Error()}
	o.Fault, o.Detail = Failed, detail
	switch {
	case m.over != nil:
		o.Fault, detail.Message = m.over.fault, m.over.detail
	case m.left() == 0:
		o.Fault, detail.Message = OverSteps, stepsSpent
	case strings.HasSuffix(err.Error(), "cancelled: "+Hung):
		o.Fault = Hung
	}
	var failure *starlark.EvalError
	if errors.As(err, &failure) {
		for i := range failure.CallStack {
			if at := failure.CallStack.At(i).Pos; at.Line > 0 {
				detail.Line = int(at.Line)
				break
			}
		}
	}
	detail.Message = shortened(detail.Message, 300)
}

func shortened(text string, limit int) string {
	if len(text) > limit {
		return strings.ToValidUTF8(text[:limit], "") + "…"
	}
	return text
}

// Refusal keeps what was offered in a size that is safe to store. Anything
// longer is kept as shortened text.
func Refusal(action any, reason string, attempt int) Rejection {
	if data, err := json.Marshal(action); err != nil || len(data) > maxActionBytes {
		action = shortened(string(data), maxActionBytes)
	}
	return Rejection{action, reason, attempt}
}

func (s *session) offer(thread *starlark.Thread, value starlark.Value) (action any, reason string, err error) {
	m := thread.Guard.(*meter)
	if err := m.steps(submitSteps); err != nil {
		return nil, "", err
	}
	if _, err := m.walk(value, forText, nil, 0); err != nil {
		return nil, "", err
	}
	nodes := 0
	action, err = export(value, &nodes)
	if err != nil {
		action, err = "<"+value.Type()+">", fmt.Errorf("格式錯誤：%w", err)
	} else {
		err = s.check(action)
	}
	if err == nil {
		return action, "", nil
	}
	s.outcome.Refusals++
	refusal := Refusal(action, err.Error(), s.outcome.Refusals)
	if len(s.outcome.Rejected) < keptRejections {
		s.outcome.Rejected = append(s.outcome.Rejected, refusal)
	}
	if s.recent = append(s.recent, refusal); len(s.recent) > ShownRejections {
		s.recent = s.recent[1:]
	}
	return action, refusal.Reason, m.steps(RejectionSteps)
}

// Play asks for one action. The view is built from JSON values for this call
// only. A refused return value is reported in view["rejected"] and play is called
// again with what is left of the same allowance.
func (a *Avatar) Play(view map[string]any, check func(any) error) Outcome {
	var outcome Outcome
	s := &session{check: check, outcome: &outcome}
	thread, m := a.limits.thread()
	thread.SetLocal(sessionKey, s)
	action, err := guarded(thread, func() (any, error) {
		for {
			input := make(map[string]any, len(view)+2)
			for key, value := range view {
				input[key] = value
			}
			input["compute_left"] = m.left()
			input["rejected"] = rejections(s.recent)
			arg, err := convert(input)
			if err != nil {
				return nil, err
			}
			result, err := starlark.Call(thread, a.play, starlark.Tuple{arg}, nil)
			if err != nil {
				return nil, err
			}
			if result == starlark.None && s.tentative != nil {
				return s.tentative, nil
			}
			action, reason, err := s.offer(thread, result)
			if err != nil {
				return nil, err
			}
			if reason == "" {
				return action, nil
			}
		}
	})
	m.report(&outcome, err)
	outcome.Action = action
	if err != nil {
		outcome.Action = s.tentative
	}
	return outcome
}

func rejections(list []Rejection) []any {
	result := make([]any, 0, len(list))
	for _, r := range list {
		result = append(result, map[string]any{"action": r.Action, "reason": r.Reason, "attempt": r.Attempt})
	}
	return result
}

// convert turns decoded JSON into script values. Object keys are sorted because
// dictionaries remember insertion order.
func convert(v any) (starlark.Value, error) {
	switch v := v.(type) {
	case nil:
		return starlark.None, nil
	case string:
		return starlark.String(v), nil
	case bool:
		return starlark.Bool(v), nil
	case int:
		return starlark.MakeInt(v), nil
	case float64:
		if v == math.Trunc(v) && math.Abs(v) < 1<<53 {
			return starlark.MakeInt64(int64(v)), nil
		}
		return starlark.Float(v), nil
	case []any:
		items := make([]starlark.Value, len(v))
		for i, item := range v {
			var err error
			if items[i], err = convert(item); err != nil {
				return nil, err
			}
		}
		return starlark.NewList(items), nil
	case map[string]any:
		dict := starlark.NewDict(len(v))
		for _, key := range sortedKeys(v) {
			item, err := convert(v[key])
			if err != nil {
				return nil, err
			}
			if err := dict.SetKey(starlark.String(key), item); err != nil {
				return nil, err
			}
		}
		return dict, nil
	}
	return nil, fmt.Errorf("cannot pass %T to a script", v)
}

func export(v starlark.Value, nodes *int) (any, error) {
	if *nodes++; *nodes > maxActionNodes {
		return nil, errors.New("動作太大")
	}
	switch v := v.(type) {
	case starlark.NoneType:
		return nil, nil
	case starlark.Bool:
		return bool(v), nil
	case starlark.Int:
		if n, ok := v.Int64(); ok && n > -1<<53 && n < 1<<53 {
			return float64(n), nil
		}
		return nil, errors.New("整數太大")
	case starlark.Float:
		if f := float64(v); !math.IsNaN(f) && !math.IsInf(f, 0) {
			return f, nil
		}
		return nil, errors.New("數字不是有限值")
	case starlark.String:
		if len(v) > maxActionText {
			return nil, errors.New("文字太長")
		}
		if !utf8.ValidString(string(v)) {
			return nil, errors.New("文字不是有效的 UTF-8")
		}
		return string(v), nil
	case *starlark.List, starlark.Tuple:
		sequence := v.(starlark.Indexable)
		items := []any{}
		for i := range sequence.Len() {
			item, err := export(sequence.Index(i), nodes)
			if err != nil {
				return nil, err
			}
			items = append(items, item)
		}
		return items, nil
	case *starlark.Dict:
		object := map[string]any{}
		for key, value := range v.Entries() {
			name, ok := key.(starlark.String)
			if !ok || len(name) > maxActionText || !utf8.ValidString(string(name)) {
				return nil, errors.New("欄位名稱必須是短文字")
			}
			item, err := export(value, nodes)
			if err != nil {
				return nil, err
			}
			object[string(name)] = item
		}
		return object, nil
	}
	return nil, fmt.Errorf("動作不能包含 %s", v.Type())
}

func sortedKeys(m map[string]any) []string { return slices.Sorted(maps.Keys(m)) }
