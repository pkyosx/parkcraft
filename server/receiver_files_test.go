package main

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestReceiverRoutes(t *testing.T) {
	p := openPark(t, t.TempDir())
	get := func(path string) *httptest.ResponseRecorder { return p.guest("203.0.113.1").send("GET", path, "") }
	guide := get("/receiver/").Body.String()
	for _, name := range []string{"main.go", "parents_unix.go", "parents_windows.go", "build.sh"} {
		if answer := get("/receiver/" + name); answer.Code != 200 || !strings.HasPrefix(answer.Header().Get("Content-Type"), "text/plain") || !strings.Contains(guide, name) {
			t.Error(name, answer.Code, answer.Header())
		}
	}
	for _, path := range []string{"/receiver/main_test.go", "/receiver/dist", "/receiver/dist/SHA256SUMS", "/receiver/none", "/receiver/%2e%2e%2fmain.go"} {
		if answer := get(path); answer.Code != 404 {
			t.Error(path, answer.Code)
		}
	}
	sums := strings.Split(strings.TrimSpace(get("/receiver/SHA256SUMS").Body.String()), "\n")
	if len(sums) != 5 {
		t.Fatal(sums)
	}
	missing := 0
	for _, line := range sums {
		sum, name, _ := strings.Cut(line, "  ")
		if !strings.Contains(guide, name) {
			t.Error("the guide does not name", name)
		}
		answer := get("/receiver/" + name)
		if answer.Code == 404 {
			missing++
			continue
		}
		found := sha256.Sum256(answer.Body.Bytes())
		if hex.EncodeToString(found[:]) != sum || answer.Header().Get("Content-Type") != "application/octet-stream" {
			t.Error(name, "is not what the source makes; run receiver/pack.sh")
		}
	}
	if err := checkReceiver(); (err == nil) != (missing == 0) {
		t.Error(missing, "programs are missing, and the check before installing says", err)
	}
	if missing == len(sums) {
		t.Skip("run receiver/pack.sh first to check the programs as well")
	}
	if missing > 0 {
		t.Error(missing, "programs are missing; run receiver/pack.sh")
	}
	if before := get("/receiver/" + oldReceiver + "linux-amd64"); before.Code != 200 || before.Body.String() != get("/receiver/"+aReceiver).Body.String() {
		t.Error("the program under its old name:", before.Code)
	}
	mux, slow := http.NewServeMux(), &timedRecorder{ResponseRecorder: httptest.NewRecorder()}
	receiverRoutes(mux)
	mux.ServeHTTP(slow, httptest.NewRequest("GET", "/receiver/"+aReceiver, nil))
	if left := time.Until(slow.until); slow.Code != 200 || left < receiverSpan-time.Minute || left > receiverSpan {
		t.Error("a slow download may go on for", left, slow.Code)
	}
}

const aReceiver = receiverProgram + "linux-amd64"

func TestOpenReceiver(t *testing.T) {
	if _, err := openReceiver(aReceiver); err != nil {
		t.Skip("run receiver/pack.sh first")
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	program, err := openReceiver(aReceiver)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadFull(program, make([]byte, 1000)); err != nil {
		t.Fatal(err)
	}
	runtime.ReadMemStats(&after)
	if used := after.TotalAlloc - before.TotalAlloc; used > 200_000 {
		t.Errorf("reading the start of a program takes %d bytes of memory", used)
	}
}

type timedRecorder struct {
	*httptest.ResponseRecorder
	until time.Time
}

func (r *timedRecorder) SetWriteDeadline(until time.Time) error {
	r.until = until
	return nil
}
