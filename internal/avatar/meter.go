package avatar

import (
	"errors"
	"fmt"
	"math"
	"math/bits"
	"slices"
	"strings"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

const (
	stepsSpent   = "運算步數用完"
	maxIntBits   = 1024
	maxNumeral   = 400
	maxNesting   = 64
	maxCallDepth = 200

	slotBytes   = 16
	boxedBytes  = 64
	dictBytes   = 512
	entryBytes  = 160
	appendBytes = 40
	seqBytes    = 48
	bytesPerOp  = 16
	hugeLength  = 1 << 32
	submitSteps = 1000
	maxRange    = 1 << 41
)

// limitError stops a script that asked for more than its allowance.
type limitError struct{ fault, detail string }

func (e *limitError) Error() string { return e.detail }

// meter charges for work before the interpreter does it. Memory is the total a
// call puts into containers and strings; nothing is given back when a value is
// dropped, so the count never depends on the garbage collector.
type meter struct {
	thread *starlark.Thread
	limit  uint64
	used   uint64
	frames uint64
	peak   uint64
	depth  int
	over   *limitError
}

func (m *meter) stop(fault, format string, args ...any) error {
	if m.over == nil {
		m.over = &limitError{fault, fmt.Sprintf(format, args...)}
	}
	return m.over
}

func (m *meter) steps(n int) error {
	if n <= 0 {
		return nil
	}
	if err := m.thread.AddSteps(uint64(n)); err != nil {
		return m.stop(OverSteps, stepsSpent)
	}
	return nil
}

func (m *meter) memory(n int) error {
	need := uint64(max(n, 0))
	if m.used+m.frames+need > m.limit {
		return m.stop(OverMemory, "已用 %s，再要 %s，超過上限 %s", megabytes(m.used+m.frames), megabytes(need), megabytes(m.limit))
	}
	m.used += need
	m.peak = max(m.peak, m.used+m.frames)
	return nil
}

func (m *meter) charge(steps, memory int) error {
	if err := m.memory(memory); err != nil {
		return err
	}
	return m.steps(steps)
}

func megabytes(n uint64) string { return fmt.Sprintf("%.2f MB", float64(n)/(1<<20)) }

func (m *meter) text(n int) error { return m.charge(n/bytesPerOp, n+slotBytes) }

func (m *meter) Enter(slots int) error {
	m.depth++
	m.frames += uint64(slots * slotBytes)
	if m.depth > maxCallDepth {
		m.Leave(slots)
		return m.stop(OverMemory, "函式呼叫超過 %d 層", maxCallDepth)
	}
	if err := m.charge(slots/bytesPerOp, 0); err != nil {
		m.Leave(slots)
		return err
	}
	return nil
}

func (m *meter) Leave(slots int) {
	m.depth--
	m.frames -= uint64(slots * slotBytes)
}

func isScalar(v starlark.Value) bool {
	switch v.(type) {
	case starlark.Int, starlark.Bool, starlark.NoneType, starlark.Float:
		return true
	}
	return false
}

// boxed is the memory behind a slot. Small integers and constants need none.
func boxed(v starlark.Value) int {
	switch v := v.(type) {
	case starlark.Bool, starlark.NoneType:
		return 0
	case starlark.Int:
		if n, ok := v.Int64(); ok && n == int64(int32(n)) {
			return 0
		}
	}
	return boxedBytes
}

// elementBytes is what one element drawn from an iterable costs to store.
func elementBytes(v starlark.Value) int {
	switch v := v.(type) {
	case *starlark.List, starlark.Tuple, *starlark.Dict:
		return slotBytes
	case starlark.Sequence:
		if v.Type() == "range" && v.Len() > 0 {
			r := v.(starlark.Indexable)
			return slotBytes + max(boxed(r.Index(0)), boxed(r.Index(v.Len()-1)))
		}
	}
	return slotBytes + boxedBytes
}

func (m *meter) length(v starlark.Value) (int, error) {
	if n := starlark.Len(v); n >= 0 {
		return min(n, hugeLength), nil
	}
	return 0, fmt.Errorf("%s has no length", v.Type())
}

// size is a length that later multiplications cannot overflow.
func size(v starlark.Value) int { return min(max(starlark.Len(v), 0), hugeLength) }

const elemsType = "string.elems"

type purpose int

const (
	forCompare purpose = iota
	forHash
	forText
	// forFormat allows for %f and %d, which print every digit of a float.
	forFormat
	forFreeze
)

// walk charges for every node an operation may visit. Shared parts are visited
// again each time, as comparing, hashing and printing do, so a small value that
// refers to itself many times runs out of steps here instead of in the operation.
func (m *meter) walk(v starlark.Value, why purpose, seen map[starlark.Value]bool, depth int) (size int, err error) {
	if depth > maxNesting {
		return 0, m.stop(OverMemory, "資料巢狀超過 %d 層", maxNesting)
	}
	if depth > 0 {
		if err := m.steps(1); err != nil {
			return 0, err
		}
	}
	if why == forFreeze {
		switch v.(type) {
		case *starlark.List, *starlark.Dict, *starlark.Function:
			if seen[v] {
				return 0, nil
			}
			seen[v] = true
		}
	}
	switch v := v.(type) {
	case starlark.String:
		size = 4*len(v) + 2
		if why == forFreeze {
			return size, nil
		}
		return size, m.steps(len(v) / bytesPerOp)
	case starlark.Int:
		size = 20
		if _, small := v.Int64(); !small {
			size = maxIntBits / 3
		}
	case *starlark.List:
		if why == forHash {
			break
		}
		for i := range v.Len() {
			if err := m.child(&size, v.Index(i), why, seen, depth); err != nil {
				return 0, err
			}
		}
	case starlark.Tuple:
		for _, item := range v {
			if err := m.child(&size, item, why, seen, depth); err != nil {
				return 0, err
			}
		}
	case *starlark.Dict:
		if why == forHash {
			break
		}
		for key, value := range v.Entries() {
			if err := m.child(&size, key, why, seen, depth); err != nil {
				return 0, err
			}
			if err := m.child(&size, value, why, seen, depth); err != nil {
				return 0, err
			}
		}
	case *starlark.Function:
		size = len(v.Name()) + 32
		switch why {
		case forHash:
			return 0, fmt.Errorf("unhashable type: function")
		case forFreeze:
			for i := range v.NumParams() {
				if value := v.ParamDefault(i); value != nil {
					if err := m.child(&size, value, why, seen, depth); err != nil {
						return 0, err
					}
				}
			}
			for i := range v.NumFreeVars() {
				if _, value := v.FreeVar(i); value != nil {
					if err := m.child(&size, value, why, seen, depth); err != nil {
						return 0, err
					}
				}
			}
		}
	case *starlark.Builtin:
		if why == forHash {
			return 0, fmt.Errorf("unhashable type: function")
		}
		size = 64
		if why == forFreeze && v.Receiver() != nil {
			return size, m.child(&size, v.Receiver(), why, seen, depth)
		}
	case starlark.Float:
		if size = 24; why == forFormat {
			size = 330
		}
	default:
		size = 64
		if v.Type() == elemsType {
			n := starlark.Len(v)
			return 4*n + 64, m.steps(n)
		}
	}
	return size, nil
}

func (m *meter) child(size *int, v starlark.Value, why purpose, seen map[starlark.Value]bool, depth int) error {
	n, err := m.walk(v, why, seen, depth+1)
	*size += n + 2
	return err
}

func (m *meter) traverse(v starlark.Value, why purpose) error {
	if isScalar(v) {
		return nil
	}
	_, err := m.walk(v, why, nil, 0)
	return err
}

// unit is the cost of comparing v once.
func (m *meter) unit(v starlark.Value) (int, error) {
	if isScalar(v) {
		return 1, nil
	}
	before := m.thread.Steps
	err := m.traverse(v, forCompare)
	return int(m.thread.Steps-before) + 1, err
}

func bitLen(v starlark.Int) int {
	if n, ok := v.Int64(); ok {
		if n < 0 {
			n = -(n + 1)
		}
		return bits.Len64(uint64(n)) + 1
	}
	return v.BigInt().BitLen()
}

func (m *meter) integer(size int) error {
	if size > maxIntBits {
		return m.stop(OverMemory, "整數超過 %d 位元", maxIntBits)
	}
	if size > 64 {
		return m.steps(4)
	}
	return nil
}

func (m *meter) repeat(v starlark.Value, times starlark.Int) error {
	length, err := m.length(v)
	if err != nil {
		return nil
	}
	n, ok := times.Int64()
	if times.Sign() <= 0 || length == 0 {
		return nil
	}
	if !ok || n > math.MaxInt32 || int64(length)*n > math.MaxInt32 {
		return m.stop(OverMemory, "重複後的資料太大")
	}
	total := length * int(n)
	if _, isText := v.(starlark.String); isText {
		return m.text(total)
	}
	return m.charge(total, total*slotBytes+seqBytes)
}

func (m *meter) Binary(op syntax.Token, x, y starlark.Value, inplace bool) error {
	switch op {
	case syntax.EQL, syntax.NEQ, syntax.LT, syntax.LE, syntax.GT, syntax.GE:
		if isScalar(x) || isScalar(y) {
			return nil
		}
		if a, ok := x.(starlark.String); ok {
			if b, ok := y.(starlark.String); ok {
				return m.steps(min(len(a), len(b)) / bytesPerOp)
			}
		}
		if err := m.traverse(x, forCompare); err != nil {
			return err
		}
		return m.traverse(y, forCompare)
	case syntax.IN:
		return m.contains(x, y)
	}
	if a, ok := x.(starlark.Int); ok {
		if b, ok := y.(starlark.Int); ok {
			switch op {
			case syntax.STAR:
				return m.integer(bitLen(a) + bitLen(b))
			case syntax.LTLT:
				shift, ok := b.Int64()
				if !ok || shift > maxIntBits {
					return m.stop(OverMemory, "整數超過 %d 位元", maxIntBits)
				}
				return m.integer(bitLen(a) + int(max(shift, 0)))
			}
			return m.integer(max(bitLen(a), bitLen(b)) + 1)
		}
	}
	switch op {
	case syntax.PLUS:
		if a, ok := x.(starlark.String); ok {
			if b, ok := y.(starlark.String); ok {
				return m.text(len(a) + len(b))
			}
			return nil
		}
		if list, ok := x.(*starlark.List); ok && inplace {
			if _, ok := y.(starlark.Iterable); ok {
				return m.extend(list, y)
			}
		}
		if isScalar(x) || isScalar(y) {
			return nil
		}
		total := size(x) + size(y)
		return m.charge(total, total*slotBytes+seqBytes)
	case syntax.STAR:
		if n, ok := y.(starlark.Int); ok {
			return m.repeat(x, n)
		}
		if n, ok := x.(starlark.Int); ok {
			return m.repeat(y, n)
		}
	case syntax.PERCENT:
		if format, ok := x.(starlark.String); ok {
			if _, isDict := y.(*starlark.Dict); isDict {
				return fmt.Errorf("%% formatting with a dict is not available")
			}
			size, err := m.walk(y, forFormat, nil, 0)
			if err != nil {
				return err
			}
			return m.text(len(format) + size)
		}
	case syntax.PIPE:
		if b, ok := y.(*starlark.Dict); ok {
			total := b.Len()
			if err := m.rehash(b); err != nil {
				return err
			}
			if a, ok := x.(*starlark.Dict); ok && !inplace {
				total += a.Len()
				if err := m.rehash(a); err != nil {
					return err
				}
			}
			return m.charge(4*total, total*entryBytes+dictBytes)
		}
	}
	return nil
}

// rehash charges for hashing every key again, as copying a dict does.
func (m *meter) rehash(dict *starlark.Dict) error {
	if err := m.steps(dict.Len()); err != nil {
		return err
	}
	for key := range dict.Entries() {
		if err := m.traverse(key, forHash); err != nil {
			return err
		}
	}
	return nil
}

func (m *meter) contains(x, y starlark.Value) error {
	switch y := y.(type) {
	case *starlark.Dict:
		return m.traverse(x, forHash)
	case starlark.String:
		if x, ok := x.(starlark.String); ok {
			return m.steps((len(x) + len(y)) / bytesPerOp)
		}
	case *starlark.List, starlark.Tuple:
		return m.search(x, starlark.Len(y))
	}
	return nil
}

func (m *meter) search(x starlark.Value, length int) error {
	cost, err := m.unit(x)
	if _, ok := x.(starlark.Float); ok {
		cost = 10 // comparing with a large integer is slow
	}
	if err != nil {
		return err
	}
	return m.product(length, cost)
}

func (m *meter) product(a, b int) error {
	if a > 0 && b > math.MaxInt32/a {
		return m.steps(math.MaxInt32)
	}
	return m.steps(a * b)
}

func (m *meter) extend(_ *starlark.List, y starlark.Value) error {
	n, err := m.length(y)
	if err != nil {
		return err
	}
	return m.charge(n, n*(appendBytes+elementBytes(y)-slotBytes))
}

func (m *meter) Expand(v starlark.Value) error {
	n := size(v)
	if dict, ok := v.(*starlark.Dict); ok {
		if err := m.rehash(dict); err != nil {
			return err
		}
	}
	return m.charge(4*n, n*(elementBytes(v)+2*slotBytes))
}

func (m *meter) Index(x, y starlark.Value) error {
	if _, ok := x.(*starlark.Dict); ok {
		return m.traverse(y, forHash)
	}
	return nil
}

func (m *meter) entry(dict *starlark.Dict, key, value starlark.Value) error {
	if err := m.traverse(key, forHash); err != nil {
		return err
	}
	if dict != nil {
		if _, found, err := dict.Get(key); err == nil && found {
			return m.memory(boxed(value))
		}
	}
	return m.charge(4, entryBytes+boxed(key)+boxed(value))
}

func (m *meter) SetIndex(x, y, z starlark.Value) error {
	if dict, ok := x.(*starlark.Dict); ok {
		return m.entry(dict, y, z)
	}
	return m.memory(boxed(z))
}

func (m *meter) Slice(x, lo, hi, step starlark.Value) error {
	if n, ok := step.(starlark.Int); ok {
		if v, ok := n.Int64(); !ok || v > 1<<20 || v < -1<<20 {
			return errors.New("slice step out of bounds")
		}
	}
	n := size(x)
	if step == starlark.None {
		bound := func(v starlark.Value, fallback int) int {
			i, err := starlark.AsInt32(v)
			if err != nil {
				return fallback
			}
			if i < 0 {
				i += n
			}
			return min(max(i, 0), n)
		}
		n = max(bound(hi, n)-bound(lo, 0), 0)
	}
	switch x.(type) {
	case starlark.String:
		return m.text(n)
	case *starlark.List, starlark.Tuple:
		return m.charge(n, n*slotBytes+seqBytes)
	}
	return nil
}

func (m *meter) Make(kind starlark.Made, n int, elems ...starlark.Value) error {
	size := 0
	for _, elem := range elems {
		size += boxed(elem)
	}
	switch kind {
	case starlark.MadeDict:
		return m.charge(8, dictBytes)
	case starlark.MadeEntry:
		return m.entry(nil, elems[0], elems[1])
	case starlark.MadeElement:
		return m.memory(appendBytes + size)
	case starlark.MadeFunction:
		return m.memory(boxedBytes + n*(2*slotBytes+boxedBytes))
	}
	return m.memory(seqBytes + n*slotBytes + size)
}

func (m *meter) Call(fn starlark.Value, args starlark.Tuple, kwargs []starlark.Tuple) error {
	switch fn := fn.(type) {
	case *starlark.Function:
		// Each named argument is looked up among all the parameters.
		if err := m.product(len(kwargs), 1+fn.NumParams()/8); err != nil {
			return err
		}
		if fn.HasKwargs() {
			return m.charge(8+4*len(kwargs), dictBytes+len(kwargs)*(entryBytes+boxedBytes)+(len(args)+3)*slotBytes)
		}
		if fn.HasVarargs() {
			return m.memory(seqBytes + len(args)*(slotBytes+boxedBytes))
		}
	case *starlark.Builtin:
		name := fn.Name()
		if fn.Receiver() != nil {
			name = fn.Receiver().Type() + "." + name
		}
		price, ok := prices[name]
		if !ok {
			return fmt.Errorf("%s is not available", name)
		}
		for _, pair := range kwargs {
			if key := string(pair[0].(starlark.String)); !slices.Contains(keywords[name], key) && !slices.Contains(keywords[name], "*") {
				return fmt.Errorf("%s takes no keyword argument %q", name, key[:min(len(key), 60)])
			}
		}
		if err := m.charge(4*len(kwargs), len(kwargs)*(entryBytes+2*boxedBytes)); err != nil || price == nil {
			return err
		}
		return price(m, fn.Receiver(), args)
	}
	return nil
}

// keywords lists the arguments that may be named. Prices only see positional
// arguments, so nothing whose size matters belongs here.
var keywords = map[string][]string{
	"sorted": {"key", "reverse"}, "min": {"key"}, "max": {"key"}, "int": {"base"},
	"dict": {"*"}, "dict.update": {"*"},
}

// price charges for one built-in call. Arguments are not validated yet, so a
// price must accept anything and leave type errors to the function.
type price func(m *meter, recv starlark.Value, args starlark.Tuple) error

func textLen(v starlark.Value) int {
	switch v := v.(type) {
	case starlark.String:
		return len(v)
	case starlark.Tuple:
		total := 0
		for _, item := range v {
			if s, ok := item.(starlark.String); ok {
				total += len(s)
			}
		}
		return total
	}
	return 0
}

func scan(m *meter, recv starlark.Value, args starlark.Tuple) error {
	total := textLen(recv)
	for _, arg := range args {
		if tuple, ok := arg.(starlark.Tuple); ok {
			if err := m.product(len(tuple), 1+textLen(recv)/bytesPerOp); err != nil {
				return err
			}
		}
		total += textLen(arg)
	}
	return m.text(2 * total)
}

// copyOf prices building a sequence with extra bytes beside each element.
func copyOf(extra int) price {
	return func(m *meter, _ starlark.Value, args starlark.Tuple) error {
		if len(args) == 0 {
			return m.memory(seqBytes)
		}
		if _, ok := args[0].(starlark.Iterable); !ok {
			return nil
		}
		n, err := m.length(args[0])
		if err != nil {
			return err
		}
		return m.charge(n, seqBytes+n*(elementBytes(args[0])+extra))
	}
}

func eachItem(m *meter, _ starlark.Value, args starlark.Tuple) error {
	if len(args) == 0 {
		return nil
	}
	return m.steps(size(args[0]))
}

func numeral(m *meter, _ starlark.Value, args starlark.Tuple) error {
	if len(args) > 0 && textLen(args[0]) > maxNumeral {
		return m.stop(OverMemory, "數字文字超過 %d 字", maxNumeral)
	}
	return m.steps(4)
}

func firstKey(m *meter, recv starlark.Value, args starlark.Tuple) error {
	if len(args) == 0 {
		return nil
	}
	return m.traverse(args[0], forHash)
}

func shift(m *meter, recv starlark.Value, args starlark.Tuple) error {
	if len(args) == 0 {
		return nil
	}
	return m.steps(starlark.Len(recv) / 8)
}

func find(m *meter, recv starlark.Value, args starlark.Tuple) error {
	if len(args) == 0 {
		return nil
	}
	return m.search(args[0], starlark.Len(recv))
}

func entries(bytes int) price {
	return func(m *meter, recv starlark.Value, _ starlark.Tuple) error {
		n := size(recv)
		return m.charge(n, seqBytes+n*bytes)
	}
}

func merge(m *meter, _ starlark.Value, args starlark.Tuple) error {
	if err := m.memory(dictBytes); err != nil || len(args) == 0 {
		return err
	}
	if _, err := m.walk(args[0], forCompare, nil, 0); err != nil {
		return err
	}
	n := size(args[0])
	return m.charge(4*n, n*(entryBytes+2*boxedBytes))
}

var prices map[string]price

func init() {
	prices = map[string]price{
		"submit": nil, "steps_left": nil,
		// These three charge as they go; see builtins.go.
		"sorted": nil, "min": nil, "max": nil,
		"abs": nil, "bool": nil, "chr": nil, "ord": nil, "len": nil, "type": nil,
		"range": func(_ *meter, _ starlark.Value, args starlark.Tuple) error {
			for _, arg := range args {
				if n, ok := arg.(starlark.Int); ok {
					if v, ok := n.Int64(); !ok || v > maxRange || v < -maxRange {
						return errors.New("range: number out of bounds")
					}
				}
			}
			return nil
		},
		"any": eachItem, "all": eachItem, "int": numeral, "float": numeral,
		"list": copyOf(0), "tuple": copyOf(0), "reversed": copyOf(0), "enumerate": copyOf(seqBytes + 2*slotBytes),
		"dict": merge,
		"str": func(m *meter, _ starlark.Value, args starlark.Tuple) error {
			if len(args) == 0 {
				return nil
			}
			if _, ok := args[0].(starlark.String); ok {
				return nil
			}
			size, err := m.walk(args[0], forText, nil, 0)
			if err != nil {
				return err
			}
			return m.charge(size/4, size)
		},
		"zip": func(m *meter, _ starlark.Value, args starlark.Tuple) error {
			if len(args) == 0 {
				return nil
			}
			rows, width := math.MaxInt32, seqBytes+slotBytes
			for _, arg := range args {
				if _, ok := arg.(starlark.Iterable); !ok {
					return nil
				}
				n, err := m.length(arg)
				if err != nil {
					return err
				}
				rows, width = min(rows, n), width+elementBytes(arg)
			}
			if err := m.memory(seqBytes + rows*width); err != nil {
				return err
			}
			return m.product(rows, len(args))
		},

		"dict.clear": entries(0), "dict.get": firstKey, "dict.pop": firstKey, "dict.popitem": nil,
		"dict.items": entries(seqBytes + 3*slotBytes), "dict.keys": entries(slotBytes), "dict.values": entries(slotBytes),
		"dict.update": merge,
		"dict.setdefault": func(m *meter, recv starlark.Value, args starlark.Tuple) error {
			if len(args) == 0 {
				return nil
			}
			var value starlark.Value = starlark.None
			if len(args) > 1 {
				value = args[1]
			}
			return m.entry(recv.(*starlark.Dict), args[0], value)
		},

		"list.append": func(m *meter, _ starlark.Value, args starlark.Tuple) error {
			if len(args) == 0 {
				return nil
			}
			return m.memory(appendBytes + boxed(args[0]))
		},
		"list.extend": func(m *meter, recv starlark.Value, args starlark.Tuple) error {
			if len(args) == 0 {
				return nil
			}
			if _, ok := args[0].(starlark.Iterable); !ok {
				return nil
			}
			return m.extend(recv.(*starlark.List), args[0])
		},
		"list.insert": func(m *meter, recv starlark.Value, args starlark.Tuple) error {
			if len(args) < 2 {
				return nil
			}
			return m.charge(starlark.Len(recv)/8, appendBytes+boxed(args[1]))
		},
		"list.clear": entries(0), "list.pop": shift, "list.index": find, "list.remove": find,

		"string.elems": nil,
		"string.join": func(m *meter, recv starlark.Value, args starlark.Tuple) error {
			if len(args) == 0 {
				return nil
			}
			if err := eachItem(m, nil, args); err != nil {
				return err
			}
			iter := starlark.Iterate(args[0])
			if iter == nil {
				return nil
			}
			defer iter.Done()
			total := 0
			var item starlark.Value
			for iter.Next(&item) {
				total += textLen(item) + textLen(recv)
			}
			return m.text(total)
		},
		"string.replace": func(m *meter, recv starlark.Value, args starlark.Tuple) error {
			if err := scan(m, recv, args); err != nil || len(args) < 2 {
				return err
			}
			recvText, _ := recv.(starlark.String)
			old, ok := args[0].(starlark.String)
			if !ok {
				return nil
			}
			hits := strings.Count(string(recvText), string(old))
			if width := textLen(args[1]); width > 0 && hits > math.MaxInt32/width {
				return m.stop(OverMemory, "取代後的文字太大")
			} else {
				return m.text(hits * width)
			}
		},
	}
	for _, name := range []string{"split", "rsplit", "splitlines"} {
		prices["string."+name] = func(m *meter, recv starlark.Value, args starlark.Tuple) error {
			if err := scan(m, recv, args); err != nil {
				return err
			}
			parts := textLen(recv)/2 + 1
			if len(args) > 0 && textLen(args[0]) > 0 {
				parts = strings.Count(string(recv.(starlark.String)), string(args[0].(starlark.String))) + 1
			}
			return m.charge(parts, parts*(slotBytes+boxedBytes))
		}
	}
	for _, name := range []string{
		"count", "endswith", "find", "index", "isalpha", "isdigit", "lower", "partition", "removeprefix",
		"removesuffix", "rfind", "rindex", "rpartition", "startswith", "upper",
	} {
		prices["string."+name] = scan
	}
	for _, name := range []string{"strip", "lstrip", "rstrip"} {
		prices["string."+name] = func(m *meter, recv starlark.Value, args starlark.Tuple) error {
			if err := scan(m, recv, args); err != nil || len(args) == 0 {
				return err
			}
			return m.product(textLen(recv), 1+textLen(args[0])/bytesPerOp)
		}
	}
	trimUniverse()
}
