package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// receiverFiles has the programs that receiver/pack.sh makes. They are too big for the
// repository, which only has their checksums, so run it before building the server:
// a server without them starts, but checkReceiver keeps it from being installed.
//
//go:embed receiver/dist receiver/README.md receiver/build.sh receiver/main.go receiver/parents_unix.go receiver/parents_windows.go
var receiverFiles embed.FS

const (
	receiverProgram = "parkcraft-wait-"
	// oldReceiver is what the programs were called in guides that AIs may still follow.
	oldReceiver = "octopark-wait-"
	// receiverSpan is enough for 6 MB on a slow line, and ends downloads that only hold
	// a connection.
	receiverSpan = 10 * time.Minute
)

// openReceiver unpacks while it is read. ReadFile would copy the whole file for every
// download, for as long as that takes.
func openReceiver(name string) (io.Reader, error) {
	packed, err := receiverFiles.Open("receiver/dist/" + name + ".gz")
	if err != nil {
		return nil, err
	}
	return gzip.NewReader(packed)
}

// checkReceiver compares every program on the list with its checksum.
func checkReceiver() error {
	list, err := receiverFiles.ReadFile("receiver/dist/SHA256SUMS")
	if err != nil {
		return err
	}
	for line := range strings.Lines(string(list)) {
		sum, name, _ := strings.Cut(strings.TrimSpace(line), "  ")
		program, err := openReceiver(name)
		if err != nil {
			return fmt.Errorf("%s is missing: run receiver/pack.sh and build the server again", name)
		}
		found := sha256.New()
		if _, err := io.Copy(found, program); err != nil || hex.EncodeToString(found.Sum(nil)) != sum {
			return fmt.Errorf("%s is not what the source makes: run receiver/pack.sh and build the server again", name)
		}
	}
	return nil
}

func receiverFile(name string) ([]byte, bool) {
	if name == "" {
		name = "README.md"
	}
	if strings.Contains(name, "/") {
		return nil, false
	}
	for _, folder := range []string{"receiver", "receiver/dist"} {
		if body, err := receiverFiles.ReadFile(folder + "/" + name); err == nil {
			return body, true
		}
	}
	return nil, false
}

func receiverRoutes(mux *http.ServeMux) {
	serve := func(w http.ResponseWriter, req *http.Request) {
		name := req.PathValue("file")
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cache-Control", "no-cache")
		system, old := strings.CutPrefix(name, oldReceiver)
		if old || strings.HasPrefix(name, receiverProgram) {
			// Not sent on to the new name: curl only follows when it is told to.
			if old {
				name = receiverProgram + system
			}
			program, err := openReceiver(name)
			if err != nil {
				http.NotFound(w, req)
				return
			}
			h.Set("Content-Type", "application/octet-stream")
			h.Set("Content-Disposition", `attachment; filename="`+name+`"`)
			if err := http.NewResponseController(w).SetWriteDeadline(time.Now().Add(receiverSpan)); err != nil && !errors.Is(err, http.ErrNotSupported) {
				return
			}
			_, _ = io.Copy(w, program)
			return
		}
		body, ok := receiverFile(name)
		if !ok {
			http.NotFound(w, req)
			return
		}
		h.Set("Content-Type", "text/plain; charset=utf-8")
		http.ServeContent(w, req, "", time.Time{}, bytes.NewReader(body))
	}
	mux.HandleFunc("GET /receiver/{$}", serve)
	mux.HandleFunc("GET /receiver/{file}", serve)
}
