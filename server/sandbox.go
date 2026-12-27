package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
)

// worker is a running script process. Each system isolates it in its own way, in
// sandbox_darwin.go and sandbox_linux.go; elsewhere scripts are refused.
type worker struct {
	output io.Reader
	// wait releases the process and tells what is known about how it ended.
	wait func() error
}

// The last line a worker writes tells the server that it was not cut short.
const (
	workerDone   = "done"
	workerFailed = "failed: "
)

var errOpen = errors.New("the sandbox is not active")

// confined fails unless the sandbox holds. Some systems switch protections off
// without saying so, and scripts must not run unprotected then.
func confined() error {
	if listener, err := net.Listen("tcp", "127.0.0.1:0"); err == nil {
		listener.Close()
		return fmt.Errorf("%w: the network is open", errOpen)
	}
	if conn, err := net.Dial("udp", "192.0.2.1:9"); err == nil {
		conn.Close()
		return fmt.Errorf("%w: other computers can be reached", errOpen)
	}
	for _, folder := range writable {
		if file, err := os.CreateTemp(folder, "octopark-*"); err == nil {
			return errors.Join(fmt.Errorf("%w: files can be written in %s", errOpen, folder), file.Close(), os.Remove(file.Name()))
		}
	}
	for _, folder := range private {
		if _, err := os.ReadDir(folder); err == nil {
			return fmt.Errorf("%w: %s can be read", errOpen, folder)
		}
	}
	if exec.CommandContext(context.Background(), "/bin/echo").Run() == nil {
		return fmt.Errorf("%w: programs can be started", errOpen)
	}
	if mayGainRights() {
		return fmt.Errorf("%w: more rights can be gained", errOpen)
	}
	return nil
}
