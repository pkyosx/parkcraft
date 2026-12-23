package starlark

import "go.starlark.net/syntax"

// Guard is called before the interpreter does work whose size depends on the
// operands, so that the application can charge for it or refuse. An error from
// any method stops the program.
//
// Installing a Guard also changes Thread.Steps to count every instruction.
type Guard interface {
	Binary(op syntax.Token, x, y Value, inplace bool) error
	Call(fn Value, args Tuple, kwargs []Tuple) error
	// Expand precedes *args and **kwargs.
	Expand(x Value) error
	Index(x, y Value) error
	SetIndex(x, y, z Value) error
	Slice(x, lo, hi, step Value) error
	// Make precedes a literal, comprehension element or closure.
	Make(kind Made, n int, elems ...Value) error
	Enter(slots int) error
	Leave(slots int)
}

type Made int

const (
	MadeTuple Made = iota
	MadeList
	MadeDict
	MadeEntry
	MadeElement
	MadeFunction
)

// AddSteps charges n steps and fails once the limit is reached.
func (thread *Thread) AddSteps(n uint64) error {
	if n >= thread.maxSteps-min(thread.Steps, thread.maxSteps) {
		thread.Steps = thread.maxSteps
		return thread.checkStepsSlow()
	}
	thread.Steps += n
	return nil
}

func (thread *Thread) StepLimit() uint64 { return thread.maxSteps }

// brief names a value in an error message at a bounded cost.
func brief(v Value) string {
	switch v := v.(type) {
	case String:
		if len(v) > 60 {
			return v[:60].String() + "..."
		}
		return v.String()
	case Int, Float, Bool, NoneType:
		return v.String()
	}
	return "of type " + v.Type()
}
