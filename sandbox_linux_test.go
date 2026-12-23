package main

import (
	"io"
	"net"
	"testing"
)

// deploy/linux/test.sh offers this test program under the same isolation as the
// script service, on a socket of its own.
const probeSocket = "/run/octopark/probe.sock"

func privatePaths(*testing.T) map[string]string {
	return map[string]string{"the credentials": "/etc/octopark/identities.json", "the stored matches": "/opt/octopark/data", "the system settings": "/etc/passwd", "the list of programs": "/proc"}
}

func probeIsolated(t *testing.T, input []byte) []byte {
	t.Helper()
	conn, err := net.Dial("unix", probeSocket)
	if err != nil {
		t.Fatalf("run the tests with deploy/linux/test.sh: %v", err)
	}
	defer conn.Close()
	if _, err := conn.Write(input); err != nil {
		t.Fatal(err)
	}
	if err := conn.(*net.UnixConn).CloseWrite(); err != nil {
		t.Fatal(err)
	}
	output, err := io.ReadAll(conn)
	if err != nil {
		t.Fatal(err)
	}
	return output
}

// breakIsolation makes the service unusable and names what the error mentions.
func breakIsolation(t *testing.T) string {
	working := scriptSocket
	scriptSocket = "/run/octopark/nothing.sock"
	t.Cleanup(func() { scriptSocket = working })
	return "isolated script service is not available"
}
