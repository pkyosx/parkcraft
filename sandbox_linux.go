package main

import (
	"context"
	"errors"
	"net"
	"syscall"
)

// Places an unprotected process could write to and list. The service shows
// scripts an empty file system, so none of them may exist.
var (
	writable = []string{"/tmp", "/var/tmp", "/dev/shm", "/run", "/"}
	private  = []string{"/etc", "/home", "/root", "/var", "/opt/octopark/data", "/proc"}
)

// scriptSocket belongs to the systemd service in deploy/linux. Every connection
// starts one worker under an account of its own.
var scriptSocket = "/run/octopark/script.sock"

// mayGainRights tells whether a set-user-ID program would still get its rights.
func mayGainRights() bool {
	const getNoNewPrivs = 39
	on, _, problem := syscall.RawSyscall6(syscall.SYS_PRCTL, getNoNewPrivs, 0, 0, 0, 0, 0)
	return problem != 0 || on != 1
}

func startWorker(ctx context.Context, input []byte) (*worker, error) {
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "unix", scriptSocket)
	if err != nil {
		return nil, errors.Join(errors.New("the isolated script service is not available"), err)
	}
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	sent := make(chan error, 1)
	go func() {
		_, err := conn.Write(input)
		sent <- errors.Join(err, conn.(*net.UnixConn).CloseWrite())
	}()
	return &worker{output: conn, wait: func() error {
		stop()
		conn.Close()
		return <-sent
	}}, nil
}
