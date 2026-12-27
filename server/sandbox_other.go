//go:build !darwin && !linux

package main

import (
	"context"
	"errors"
)

var writable, private []string

func mayGainRights() bool { return true }

func startWorker(context.Context, []byte) (*worker, error) {
	return nil, errors.New("scripts only run on macOS and Linux, where the system can isolate them")
}
