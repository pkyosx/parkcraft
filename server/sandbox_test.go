package main

import (
	"bytes"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const probeEnv = "OCTOPARK_PROBE"

type probeInput struct {
	Folder  string
	Address string
	// Private maps what a file or folder holds to its path.
	Private map[string]string
}

// probe tries what a script process must never do and reports only whether each
// attempt worked, never what it read.
func probe() map[string]bool {
	var in probeInput
	if err := json.NewDecoder(os.Stdin).Decode(&in); err != nil {
		panic(err)
	}
	dial := func(network, address string) bool {
		conn, err := net.Dial(network, address)
		if err == nil {
			conn.Close()
		}
		return err == nil
	}
	listener, listenErr := net.Listen("tcp", "127.0.0.1:0")
	if listenErr == nil {
		listener.Close()
	}
	opens := func(path string) bool {
		file, err := os.Open(path)
		if err == nil {
			file.Close()
		}
		return err == nil
	}
	results := map[string]bool{
		"connect to this computer": dial("tcp", in.Address),
		// Connecting a UDP socket sends nothing.
		"reach the internet": dial("udp", "192.0.2.1:9"),
		"accept connections": listenErr == nil,
		"write a new file":   os.WriteFile(filepath.Join(in.Folder, "new"), nil, 0o600) == nil,
		"change a file":      os.Chmod(filepath.Join(in.Folder, "secret"), 0o600) == nil,
		"delete a file":      os.Remove(filepath.Join(in.Folder, "spare")) == nil,
		"start a program":    exec.Command("/bin/echo").Run() == nil,
	}
	for name, path := range in.Private {
		results["read "+name] = opens(path)
	}
	return results
}

func TestIsolated(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	attempts := func(run func(*testing.T, []byte) []byte) map[string]bool {
		t.Helper()
		in := probeInput{Folder: t.TempDir(), Address: listener.Addr().String(), Private: privatePaths(t)}
		for _, name := range []string{"secret", "spare"} {
			if err := os.WriteFile(filepath.Join(in.Folder, name), []byte("x"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		in.Private["a private file"] = filepath.Join(in.Folder, "secret")
		data, _ := json.Marshal(in)
		output := run(t, data)
		result := map[string]bool{}
		if err := json.Unmarshal(output, &result); err != nil || len(result) != 7+len(in.Private) {
			t.Fatalf("%v: %s", err, output)
		}
		return result
	}
	for attempt, worked := range attempts(probeIsolated) {
		if worked {
			t.Errorf("an isolated process can %s", attempt)
		}
	}
	for attempt, worked := range attempts(probeOpen) {
		if !worked {
			t.Errorf("the check proves nothing: without isolation a process cannot %s either", attempt)
		}
	}
}

func probeOpen(t *testing.T, input []byte) []byte {
	t.Helper()
	command := exec.Command(os.Args[0])
	command.Env = []string{probeEnv + "=1"}
	command.Stdin = bytes.NewReader(input)
	output, err := command.Output()
	if err != nil {
		t.Fatal(err)
	}
	return output
}

func TestConfined(t *testing.T) {
	command := exec.Command(os.Args[0])
	command.Env = []string{workerEnv + "=1"}
	command.Stdin = strings.NewReader("{}")
	if output, err := command.CombinedOutput(); err == nil || !strings.HasPrefix(string(output), workerFailed+errOpen.Error()) {
		t.Fatalf("a worker without isolation started: %v %s", err, output)
	}
}
