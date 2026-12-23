package avatar

import (
	"errors"
	"fmt"
	"math/bits"
	"slices"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

// The universe is process-wide, and this package is its only user. Whatever a
// script cannot name needs no price.
func trimUniverse() {
	for name := range starlark.Universe {
		if _, ok := starlark.Universe[name].(*starlark.Builtin); ok {
			if _, priced := prices[name]; !priced {
				delete(starlark.Universe, name)
			}
		}
	}
	parse := starlark.Universe["int"].(*starlark.Builtin)
	starlark.Universe["int"] = starlark.NewBuiltin("int", func(thread *starlark.Thread, _ *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
		value, err := parse.CallInternal(thread, args, kwargs)
		if err != nil {
			return nil, err
		}
		return value, thread.Guard.(*meter).integer(bitLen(value.(starlark.Int)))
	})
	starlark.Universe["sorted"] = starlark.NewBuiltin("sorted", sorted)
	starlark.Universe["min"] = starlark.NewBuiltin("min", extreme(syntax.LT))
	starlark.Universe["max"] = starlark.NewBuiltin("max", extreme(syntax.GT))
}

// keyed lists the items with their sort keys and charges for comparing each key
// rounds times.
func keyed(thread *starlark.Thread, items starlark.Iterable, key starlark.Callable, rounds func(int) int) (values, keys []starlark.Value, err error) {
	m := thread.Guard.(*meter)
	n, err := m.length(items)
	if err != nil {
		return nil, nil, err
	}
	if err := m.charge(n, seqBytes+n*(elementBytes(items)+2*slotBytes)); err != nil {
		return nil, nil, err
	}
	values = make([]starlark.Value, 0, n)
	iter := items.Iterate()
	defer iter.Done()
	var item starlark.Value
	for iter.Next(&item) {
		values = append(values, item)
	}
	keys = values
	if key != nil {
		keys = make([]starlark.Value, 0, n)
		for _, value := range values {
			result, err := starlark.Call(thread, key, starlark.Tuple{value}, nil)
			if err != nil {
				return nil, nil, err
			}
			if err := m.memory(boxed(result)); err != nil {
				return nil, nil, err
			}
			keys = append(keys, result)
		}
	}
	largest := 1
	for _, value := range keys {
		cost, err := m.unit(value)
		if err != nil {
			return nil, nil, err
		}
		largest = max(largest, cost)
	}
	return values, keys, m.product(n*rounds(n), largest)
}

func sorted(thread *starlark.Thread, _ *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	var items starlark.Iterable
	var key starlark.Callable
	var reverse bool
	if err := starlark.UnpackArgs("sorted", args, kwargs, "iterable", &items, "key?", &key, "reverse?", &reverse); err != nil {
		return nil, err
	}
	values, keys, err := keyed(thread, items, key, func(n int) int { return bits.Len(uint(n)) })
	if err != nil {
		return nil, err
	}
	order := make([]int, len(values))
	for i := range order {
		order[i] = i
	}
	var failure error
	slices.SortStableFunc(order, func(a, b int) int {
		if failure != nil {
			return 0
		}
		if reverse {
			a, b = b, a
		}
		less, err := starlark.Compare(syntax.LT, keys[a], keys[b])
		if err == nil && less {
			return -1
		}
		more, err2 := starlark.Compare(syntax.GT, keys[a], keys[b])
		failure = errors.Join(err, err2)
		if more {
			return 1
		}
		return 0
	})
	if failure != nil {
		return nil, failure
	}
	result := make([]starlark.Value, len(order))
	for i, from := range order {
		result[i] = values[from]
	}
	return starlark.NewList(result), nil
}

func extreme(better syntax.Token) func(*starlark.Thread, *starlark.Builtin, starlark.Tuple, []starlark.Tuple) (starlark.Value, error) {
	return func(thread *starlark.Thread, b *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
		var key starlark.Callable
		if err := starlark.UnpackArgs(b.Name(), nil, kwargs, "key?", &key); err != nil {
			return nil, err
		}
		var items starlark.Iterable = args
		if len(args) == 1 {
			var ok bool
			if items, ok = args[0].(starlark.Iterable); !ok {
				return nil, fmt.Errorf("%s: %s is not iterable", b.Name(), args[0].Type())
			}
		}
		values, keys, err := keyed(thread, items, key, func(int) int { return 1 })
		if err != nil {
			return nil, err
		}
		if len(values) == 0 {
			return nil, fmt.Errorf("%s: no values", b.Name())
		}
		best := 0
		for i := range values {
			ok, err := starlark.Compare(better, keys[i], keys[best])
			if err != nil {
				return nil, err
			}
			if ok {
				best = i
			}
		}
		return values[best], nil
	}
}
