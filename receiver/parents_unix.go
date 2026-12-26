//go:build darwin || linux

package main

import (
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

// parents answers whether the program that started this one, and the one above that,
// are still the same. Whoever loses its parent gets another one.
func parents() func() bool {
	parent := os.Getppid()
	above := parentOf(parent)
	return func() bool {
		if os.Getppid() != parent {
			return false
		}
		now := parentOf(parent)
		return now == above || now == 0
	}
}

// parentOf answers 0 if it cannot be found out.
func parentOf(process int) int {
	id := strconv.Itoa(process)
	if runtime.GOOS == "linux" {
		stat, _ := os.ReadFile("/proc/" + id + "/stat")
		// The name in brackets may have spaces and brackets of its own.
		fields := strings.Fields(string(stat[strings.LastIndexByte(string(stat), ')')+1:]))
		if len(fields) < 2 {
			return 0
		}
		parent, _ := strconv.Atoi(fields[1])
		return parent
	}
	said, _ := exec.Command("/bin/ps", "-o", "ppid=", "-p", id).Output()
	parent, _ := strconv.Atoi(strings.TrimSpace(string(said)))
	return parent
}
