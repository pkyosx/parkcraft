package avatar

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestMain ends the run if a script escapes the metering, before it can exhaust
// the machine.
func TestMain(m *testing.M) {
	go func() {
		for range time.Tick(20 * time.Millisecond) {
			var stats runtime.MemStats
			runtime.ReadMemStats(&stats)
			if stats.HeapAlloc > 400<<20 {
				fmt.Fprintf(os.Stderr, "heap reached %d MB\n", stats.HeapAlloc>>20)
				os.Exit(3)
			}
		}
	}()
	os.Exit(m.Run())
}

func anything(action any) error {
	if text, ok := action.(string); ok && strings.HasPrefix(text, "bad") {
		return errors.New("bad action")
	}
	return nil
}

func load(t *testing.T, source string) *Avatar {
	t.Helper()
	a, err := Load("test", source, DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// exhausting programs each try to spend far more than a turn allows.
var exhausting = map[string]string{
	"while loop":          "while True:\n    pass",
	"for loop":            "n = 0\nfor i in range(1000000000):\n    n += i",
	"straight-line body":  "while True:\n    " + strings.Repeat("x = 1; ", 20000),
	"endless recursion":   "def f():\n    return f()\nf()",
	"wide frames":         "def f():\n    " + strings.Repeat("%s", 1) + "\n    return f()\nf()",
	"sort a range":        "sorted(range(3000000))",
	"sort with key":       "sorted(range(300000), key=lambda x: -x)",
	"sort nested keys":    "a = [1]\nfor i in range(9):\n    a = [a, a, a, a, a, a]\nsorted([a, a, a, a, a, a, a, a], key=lambda x: x)",
	"repeat list":         "[0] * 20000000",
	"repeat list lots":    "a = []\nwhile True:\n    a.append([0] * 1000)",
	"repeat tuple":        "(0,) * 20000000",
	"list of range":       "list(range(100000000))",
	"list of big range":   "list(range(1 << 40, (1 << 40) + 900000))",
	"unpack range":        "def f(*a):\n    return len(a)\nf(*range(50000000))",
	"extend range":        "a = []\na.extend(range(100000000))",
	"extend in place":     "a = []\na += range(100000000)",
	"double list":         "a = [0]\nwhile True:\n    a = a + a",
	"double list slices":  "a = [0] * 1000\nb = []\nwhile True:\n    b.append(a[:])",
	"repeat text":         "'x' * 200000000",
	"double text":         "s = 'x'\nwhile True:\n    s += s",
	"replace text":        "s = 'x' * 10000\ns.replace('x', s)",
	"join text":           "s = 'x' * 100000\ns.join([s] * 1000)",
	"format text":         "s = 'x' * 100000\n('%s' * 1000) % ((s,) * 1000)",
	"many texts":          "a = []\nwhile True:\n    a.append('x' * 100)",
	"print shared data":   "a = [1]\nfor i in range(60):\n    a = [a, a]\nstr(a)",
	"compare shared data": "a = [1]\nb = [1]\nfor i in range(9):\n    a = [a] * 30\n    b = [b] * 30\na == b",
	"hash shared data":    "a = (1,)\nfor i in range(60):\n    a = (a, a)\n{a: 1}",
	"look up shared data": "a = (1,)\nfor i in range(60):\n    a = (a, a)\na in {}",
	"find in list":        "a = ['x' * 100000] * 10000\nb = 'x' * 99999 + 'y'\nwhile True:\n    b in a",
	"deep nesting":        "a = []\nfor i in range(100000):\n    a = [a]\nstr(a)",
	"square integer":      "n = 3\nwhile True:\n    n = n * n",
	"shift integer":       "n = 1\nwhile True:\n    n = n << 500",
	"parse integer":       "int('9' * 100000)",
	"many dicts":          "a = []\nwhile True:\n    a.append({})",
	"big dict":            "d = {}\ni = 0\nwhile True:\n    d[i] = i\n    i += 1",
	"crowded dict":        "d = {}\ni = 0\nwhile True:\n    d[i << 32] = i\n    i += 1",
	"many tuples":         "a = []\nwhile True:\n    a.append((1, 2, 3))",
	"many big integers":   "a = [0] * 100000\nfor i in range(100000):\n    a[i] = (1 << 60) + i",
	"many closures":       "a = []\ndef f(x):\n    return lambda: x\nwhile True:\n    a.append(f(1))",
	"unpack huge range":   "def f(*a):\n    pass\nf(*range(1 << 40))",
	"parse by keyword":    "int('9' * 300, base=36)\nint('z' * 400, 36)",
	"print text elements": "s = ('x' * 1000000).elems()\nwhile True:\n    str(s)",
	"keep text elements":  "s = ('x' * 100000).elems()\na = []\nwhile True:\n    a.append(str(s))",
	"compare elements":    "a = ('x' * 5000000).elems()\nb = ('x' * 5000000).elems()\nwhile True:\n    a == b",
	"strip many":          "('é' * 500000).strip('a' * 2000000 + 'é')",
	"merge long keys":     "d = {'x' * 3000000: 1}\nwhile True:\n    d | d",
	"merge in place":      "k = 'x' * 3000000\nd = {k: 1}\ne = {k: 1}\nwhile True:\n    d |= e",
	"long keyword names":  "def f(**k):\n    pass\nd = {'x' * 3000000: 1}\nwhile True:\n    f(**d)",
	"clear a big dict":    "d = {i: 0 for i in range(50000)}\nc = d.clear\nwhile True:\n    c()",
	"format floats":       "t = (1.7e308,) * 1000\nf = '%f' * 1000\na = []\nwhile True:\n    a.append(f % t)",
	"many bound methods":  "a = []\nwhile True:\n    a.append(a.append)",
	"comprehension":       "[[y for y in range(1000)] for x in range(1000000)]",
	"dict comprehension":  "{x: x for x in range(100000000)}",
	"enumerate range":     "enumerate(range(10000000))",
	"zip ranges":          "zip(range(10000000), range(10000000))",
	"dict pairs":          "dict(zip(range(100000), range(100000)))",
	"any over range":      "while True:\n    any([0] * 1000)",
	"split text":          "('x ' * 1000000).split()",
	"elements of text":    "list(('x' * 1000000).elems())",
	"insert at front":     "a = [0] * 100000\nwhile True:\n    a.insert(0, 1)",
	"keyword arguments":   "def f(**k):\n    return k\na = []\nwhile True:\n    a.append(f(x=1))",
}

func init() {
	var locals strings.Builder
	for i := range 20000 {
		fmt.Fprintf(&locals, "v%d=0;", i)
	}
	exhausting["wide frames"] = "def f(go):\n    if go:\n        return f(go)\n    " + locals.String() + "\nf(True)"
}

func overLimit(fault string) bool { return fault == OverSteps || fault == OverMemory }

func indent(source string) string { return "    " + strings.ReplaceAll(source, "\n", "\n    ") }

func TestPlay(t *testing.T) {
	t.Run("returns the action", func(t *testing.T) {
		got := load(t, "def play(view):\n    return {'type': 'place', 'x': view['x'] + 1}").Play(map[string]any{"x": 2}, anything)
		want := map[string]any{"type": "place", "x": 3.0}
		if !reflect.DeepEqual(got.Action, want) || got.Fault != "" {
			t.Fatalf("got %+v", got)
		}
	})
	t.Run("asks again after a refusal and keeps charging", func(t *testing.T) {
		got := load(t, "def play(view):\n    return 'good' if view['rejected'] else 'bad'").Play(nil, anything)
		if got.Action != "good" || got.Refusals != 1 || got.Rejected[0].Reason != "bad action" || got.Usage.Steps < RejectionSteps {
			t.Fatalf("got %+v", got)
		}
	})
	t.Run("stops asking when refusals use up the allowance", func(t *testing.T) {
		got := load(t, "def play(view):\n    return 'bad'").Play(nil, anything)
		if got.Action != nil || got.Fault != OverSteps || got.Refusals < 90 || got.Refusals > 100 || len(got.Rejected) != 20 {
			t.Fatalf("got %+v", got)
		}
	})
	t.Run("interruption keeps the last legal submission", func(t *testing.T) {
		got := load(t, "def play(view):\n    submit('first')\n    submit('second')\n    reason = submit('bad')\n    submit(reason)\n    submit('bad')\n    while True:\n        pass").Play(nil, anything)
		if got.Action != "second" && got.Action != "bad action" || got.Fault != OverSteps {
			t.Fatalf("got %+v", got)
		}
	})
	t.Run("script error keeps the last legal submission", func(t *testing.T) {
		got := load(t, "def play(view):\n    submit('first')\n    return [][1]").Play(nil, anything)
		if got.Action != "first" || got.Fault != Failed || got.Detail.Line != 3 {
			t.Fatalf("got %+v", got)
		}
	})
	t.Run("repeated submissions use up the allowance", func(t *testing.T) {
		a := load(t, "def play(view):\n    a = ['é'[:0] + 'x' * 256] * 60\n    while True:\n        submit(a)")
		if got, cost := measured(func() Outcome { return a.Play(nil, anything) }); got.Fault != OverSteps || cost.elapsed > time.Second {
			t.Fatalf("got %+v in %s", got, cost)
		}
	})
	t.Run("invalid text is refused", func(t *testing.T) {
		for _, value := range []string{"'é'[:1]", "{'é'[:1]: 1}"} {
			if got := load(t, "def play(view):\n    return "+value).Play(nil, anything); got.Action != nil || got.Refusals == 0 {
				t.Errorf("%s: %+v", value, got)
			}
		}
	})
	t.Run("unpriced arguments are refused", func(t *testing.T) {
		// What really runs either succeeds or fails with another message.
		for call, refusal := range map[string]string{
			"int(x='9' * 4000000)":                  "int takes no keyword argument",
			"any(iterable=[1])":                     "any takes no keyword argument",
			"len(range(-(1 << 63), (1 << 63) - 1))": "range: number out of bounds",
			"range(0, 1 << 62, 1 << 34)[::1 << 30]": "range: number out of bounds",
		} {
			if got := load(t, "def play(view):\n    return "+call).Play(nil, anything); got.Fault != Failed || !strings.Contains(got.Detail.Message, refusal) {
				t.Errorf("%s: %+v", call, got)
			}
		}
	})
	t.Run("named arguments", func(t *testing.T) {
		got := load(t, "def play(view):\n    a = [3, 1, 2]\n    return [max(a, key=lambda x: -x), min(a, key=lambda x: -x), sorted(a, key=lambda x: x, reverse=True), int('ff', base=16), list(enumerate(a, 5))[0][0], dict(b=1)['b']]").Play(nil, anything)
		if want := []any{1.0, 3.0, []any{3.0, 2.0, 1.0}, 255.0, 5.0, 1.0}; !reflect.DeepEqual(got.Action, want) {
			t.Fatalf("got %+v", got)
		}
	})
	t.Run("messages stay short", func(t *testing.T) {
		got, cost := measured(func() Outcome {
			return load(t, "def play(view):\n    return {}[('\\x01' * 1000000,) * 13]").Play(nil, anything)
		})
		if got.Fault != Failed || cost.allocated > 32<<20 {
			t.Fatalf("got %+v in %s", got.Detail, cost)
		}
	})
	t.Run("nothing carries over between turns", func(t *testing.T) {
		a := load(t, "seen = []\ndef play(view):\n    seen.append(1)\n    return len(seen)")
		if got := a.Play(nil, anything); got.Fault != Failed || !strings.Contains(got.Detail.Message, "frozen") {
			t.Fatalf("got %+v", got)
		}
	})
	t.Run("repeats exactly", func(t *testing.T) {
		source := "def play(view):\n    d = {}\n    for i in range(500):\n        d['k%d' % (i * 7919 % 101)] = i * 1.1\n    return str(sorted(d.items(), key=lambda p: -p[1])[:3])"
		first := load(t, source).Play(nil, anything)
		if second := load(t, source).Play(nil, anything); !reflect.DeepEqual(first, second) || first.Action == nil {
			t.Fatalf("got %+v then %+v", first, second)
		}
	})
	t.Run("exhausting programs are interrupted", func(t *testing.T) {
		for name, body := range exhausting {
			a := load(t, "def play(view):\n    submit('safe')\n"+indent(body)+"\n    return 'finished'")
			outcome, cost := measured(func() Outcome { return a.Play(nil, anything) })
			t.Logf("%-20s %s  steps=%d counted=%dKB  %s", name, cost, outcome.Usage.Steps, outcome.Usage.Memory>>10, outcome.Fault)
			if !overLimit(outcome.Fault) || outcome.Action != "safe" {
				t.Errorf("%s: got %+v", name, outcome)
			}
			if cost.elapsed > 3*time.Second || cost.allocated > 200<<20 {
				t.Errorf("%s: cost %s", name, cost)
			}
		}
	})
	t.Run("oversized memory requests are refused before they are made", func(t *testing.T) {
		for _, name := range []string{"repeat list", "repeat text", "list of range", "replace text", "square integer", "many dicts"} {
			a := load(t, "def play(view):\n"+indent(exhausting[name])+"\n    return 1")
			if outcome, cost := measured(func() Outcome { return a.Play(nil, anything) }); outcome.Fault != OverMemory || cost.allocated > 32<<20 {
				t.Errorf("%s: %+v %s", name, outcome, cost)
			}
		}
	})
	t.Run("the outside world is out of reach", func(t *testing.T) {
		for _, name := range []string{"open", "print", "getattr", "dir", "hash", "time", "os", "json", "set", "fail"} {
			if _, err := Load("test", "def play(view):\n    return "+name, DefaultLimits); err == nil || !strings.Contains(err.Error(), "undefined") {
				t.Errorf("%s: %v", name, err)
			}
		}
		if _, err := Load("test", "load('/etc/hosts', 'x')\ndef play(view):\n    return x", DefaultLimits); err == nil {
			t.Error("load was accepted")
		}
	})
}

type cost struct {
	elapsed   time.Duration
	allocated uint64
}

func (c cost) String() string {
	return fmt.Sprintf("%8s alloc=%4dMB", c.elapsed.Round(time.Millisecond), c.allocated>>20)
}

func measured(run func() Outcome) (Outcome, cost) {
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	start := time.Now()
	outcome := run()
	elapsed := time.Since(start)
	runtime.ReadMemStats(&after)
	return outcome, cost{elapsed, after.TotalAlloc - before.TotalAlloc}
}

func TestLoad(t *testing.T) {
	t.Run("exhausting top level is interrupted", func(t *testing.T) {
		for name, body := range exhausting {
			_, err := Load("test", body+"\ndef play(view):\n    return 1", DefaultLimits)
			var failure *LoadError
			if !errors.As(err, &failure) || !overLimit(failure.Fault) {
				t.Errorf("%s: got %v", name, err)
			}
		}
	})
	t.Run("freezing shared data is charged", func(t *testing.T) {
		_, err := Load("test", "a = (1,)\nfor i in range(60):\n    a = (a, a)\ndef play(view):\n    return 1", DefaultLimits)
		var failure *LoadError
		if !errors.As(err, &failure) || !overLimit(failure.Fault) {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("functions that share defaults freeze once", func(t *testing.T) {
		load(t, "def f():\n    pass\ndef make(f):\n    def g(a=f, b=f):\n        pass\n    return g\nfor i in range(60):\n    f = make(f)\ndef play(view):\n    return 1")
	})
	t.Run("nested recursive functions load", func(t *testing.T) {
		a := load(t, "def make():\n    def count(n):\n        return 0 if n == 0 else 1 + count(n - 1)\n    return count\ncount = make()\ndef play(view):\n    return count(5)")
		if got := a.Play(nil, anything); got.Action != 5.0 {
			t.Fatalf("got %+v", got)
		}
	})
	t.Run("oversized or malformed scripts are refused", func(t *testing.T) {
		for name, source := range map[string]string{
			"too long":    strings.Repeat("#", DefaultLimits.SourceBytes+1),
			"syntax":      "def play(view",
			"no play":     "x = 1",
			"big literal": "x = 0x" + strings.Repeat("f", 200000) + valid,
			"bytes":       "x = b'x'" + valid,
			"parameters":  "def f(" + names(300) + "):\n    pass" + valid,
			"captures":    "def f(" + names(250) + "):\n    return " + strings.Repeat("lambda:", 300) + "(" + strings.Repeat(names(250), 100) + ")" + valid,
			"conditions":  "x = [1 for i in ()" + strings.Repeat(" if i", 50000) + "]" + valid,
			"many elifs":  "def f(x):\n  if x:x\n" + strings.Repeat("  elif x:x\n", 22000) + valid,
			"unknown":     strings.Repeat("a", 100000) + " = 1\n" + strings.Repeat("b", 100000) + valid,
			"unknowns":    numbered("a%05d = 1\n", 6000) + numbered("b%05d\n", 6000) + valid,
			"parentheses": strings.Repeat("(", 100000),
			"long sum":    "x = 1" + strings.Repeat("+1", 100000),
			"negations":   "x = " + strings.Repeat("not ", 60000) + "1",
			"lambdas":     "x = " + strings.Repeat("lambda:", 30000) + "1",
			"attributes":  "x = 1" + strings.Repeat(".a", 100000),
			"elifs":       "def play(view):\n  if 1:\n    pass\n" + strings.Repeat("  elif 1:\n    pass\n", 12000) + "x[1]=1",
		} {
			start := time.Now()
			if _, err := Load("test", source, DefaultLimits); err == nil {
				t.Errorf("%s was accepted", name)
			}
			if elapsed := time.Since(start); elapsed > time.Second {
				t.Errorf("%s took %s", name, elapsed)
			}
		}
	})
}

const valid = "\ndef play(view):\n    return 1\n"

func numbered(format string, n int) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, format, i)
	}
	return b.String()
}

func names(n int) string { return numbered("p%05d,", n) }
