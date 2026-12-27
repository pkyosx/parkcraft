package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func privatePaths(t *testing.T) map[string]string {
	t.Helper()
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string]string{"the home folder": home}
	if _, err := os.Stat(filepath.Join(home, ".ssh")); err == nil {
		paths["~/.ssh"] = filepath.Join(home, ".ssh")
	}
	return paths
}

func probeIsolated(t *testing.T, input []byte) []byte {
	t.Helper()
	command, err := isolated(context.Background(), probeEnv+"=1")
	if err != nil {
		t.Fatal(err)
	}
	command.Stdin = bytes.NewReader(input)
	output, err := command.Output()
	if err != nil {
		t.Fatal(err)
	}
	return output
}

// breakIsolation makes the sandbox unusable and names what the error mentions.
func breakIsolation(t *testing.T) string {
	working := profile
	profile = "(version 1) (broken"
	t.Cleanup(func() { profile = working })
	return "sandbox-exec"
}
