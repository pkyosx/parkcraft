package avatar

import (
	"testing"
	"time"
)

// Two layers, 64 inputs, 32 hidden cells and one output: 2,080 weights.
const network = `
HIDDEN = [[(i * j) % 7 - 3 for i in range(64)] for j in range(32)]
OUTPUT = [j % 5 - 2 for j in range(32)]

def play(view):
    cells = view["cells"]
    total = 0
    for j in range(32):
        value = 0
        for i, weight in enumerate(HIDDEN[j]):
            value += weight * cells[i]
        if value > 0:
            total += OUTPUT[j] * value
    return total
`

func BenchmarkAvatarPlay(b *testing.B) {
	cells := make([]any, 64)
	for i := range cells {
		cells[i] = i%3 - 1
	}
	for name, source := range map[string]string{
		"full allowance, counting":  "def play(view):\n    n = 0\n    while True:\n        n += 1",
		"full allowance, lists":     "def play(view):\n    a = [0] * 64\n    while True:\n        for i in range(64):\n            a[i] = a[i - 1] + 1",
		"full allowance, functions": "def f(x):\n    return x + 1\ndef play(view):\n    n = 0\n    while True:\n        n = f(n)",
		"full allowance, 64 bits":   "def play(view):\n    n = 0x7e7e7e7e7e7e7e7e\n    while True:\n        n ^= (n << 7) & 0x7e7e7e7e7e7e7e7e",
		"network 64-32-1":           network,
	} {
		b.Run(name, func(b *testing.B) {
			a, err := Load("bench", source, DefaultLimits)
			if err != nil {
				b.Fatal(err)
			}
			steps, slowest := 0, time.Duration(0)
			for b.Loop() {
				start := time.Now()
				steps = a.Play(map[string]any{"cells": cells}, anything).Usage.Steps
				slowest = max(slowest, time.Since(start))
			}
			b.ReportMetric(float64(steps), "steps/turn")
			b.ReportMetric(float64(slowest.Microseconds())/1000, "ms-slowest")
		})
	}
}
