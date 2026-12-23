package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Places an unprotected process could write to and list.
var (
	writable = []string{"/private/tmp"}
	private  = []string{"/Users"}
)

// profile lets the worker run its own program and nothing else: no network, no
// writing, no other programs. Go needs the listing of / and sysctl to start.
var profile = `(version 1)
(deny default)
(allow process-exec (literal (param "SELF")))
(allow file-read* (literal (param "SELF")))
(allow file-read-data (literal "/"))
(allow sysctl-read)
`

// The profile already keeps every other program from starting.
func mayGainRights() bool { return false }

func isolated(ctx context.Context, env ...string) (*exec.Cmd, error) {
	self, err := os.Executable()
	if err == nil {
		// The sandbox compares real paths.
		self, err = filepath.EvalSymlinks(self)
	}
	if err != nil {
		return nil, err
	}
	command := exec.CommandContext(ctx, "/usr/bin/nice", "-n", "15", "/usr/bin/sandbox-exec", "-D", "SELF="+self, "-p", profile, self)
	command.Env, command.Dir = env, "/"
	return command, nil
}

func startWorker(ctx context.Context, input []byte) (*worker, error) {
	command, err := isolated(ctx, workerEnv+"=1", fmt.Sprintf("GOMAXPROCS=%d", 1), "GOMEMLIMIT=512MiB")
	if err != nil {
		return nil, err
	}
	command.Stdin = bytes.NewReader(input)
	var problem bytes.Buffer
	command.Stderr = &problem
	output, err := command.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := command.Start(); err != nil {
		return nil, err
	}
	return &worker{output: output, wait: func() error {
		if err := command.Wait(); err != nil {
			text := strings.TrimSpace(problem.String())
			return fmt.Errorf("%w %s", err, text[:min(len(text), 300)])
		}
		return nil
	}}, nil
}
