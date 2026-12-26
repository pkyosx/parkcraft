package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const ticket = "SECRETTICKET"

func folder(t *testing.T, header, park string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{"header": header, "park": park} {
		if text != "" {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	return dir
}

// answers gives one answer after the other, and the last one from then on.
func answers(t *testing.T, list ...func(w http.ResponseWriter)) (r *receiver, out *bytes.Buffer, asked *[]string) {
	t.Helper()
	asked = &[]string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != "POST" || req.Header.Get("Authorization") != "Bearer "+ticket {
			t.Error("asked with", req.Method, req.Header)
		}
		*asked = append(*asked, req.URL.RequestURI())
		list[min(len(*asked), len(list))-1](w)
	}))
	t.Cleanup(server.Close)
	r, err := load(folder(t, "Authorization: Bearer "+ticket+"\n", server.URL+"/\n"))
	if err != nil {
		t.Fatal(err)
	}
	out = &bytes.Buffer{}
	r.out, r.pause, r.away = out, time.Millisecond, time.Millisecond
	return r, out, asked
}

func says(status int, text string) func(http.ResponseWriter) {
	return func(w http.ResponseWriter) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, text)
	}
}

func hangUp(w http.ResponseWriter) {
	c, _, _ := w.(http.Hijacker).Hijack()
	_ = c.Close()
}

func TestLoad(t *testing.T) {
	good := "Authorization: Bearer " + ticket
	for name, c := range map[string]struct {
		header, park string
		ok           bool
	}{
		"a park":           {good + "\r\n", "https://park.example\r\n", true},
		"below a path":     {good, "https://park.example/west/", true},
		"on this computer": {good, "http://127.0.0.1:8080", true},
		"without a ticket": {"", "https://park.example", false},
		"without a park":   {good, "", false},
		"an empty ticket":  {"Authorization: Bearer ", "https://park.example", false},
		"a ticket alone":   {ticket, "https://park.example", false},
		"two lines":        {good + "\nX: y", "https://park.example", false},
		"not encrypted":    {good, "http://park.example", false},
		"a name for local": {good, "http://localhost.example", false},
		"another protocol": {good, "file:///etc/hosts", false},
		"with a password":  {good, "https://me:word@park.example", false},
		"with a question":  {good, "https://park.example/?a=b", false},
		"not an address":   {good, "park", false},
	} {
		_, err := load(folder(t, c.header, c.park))
		if (err == nil) != c.ok {
			t.Error(name, err)
		}
		if err != nil && strings.Contains(err.Error(), ticket) {
			t.Error(name, "shows the ticket:", err)
		}
	}
}

func TestReceiverWait(t *testing.T) {
	for name, c := range map[string]struct {
		answers   []func(http.ResponseWriter)
		out, err  string
		asked     int
		confirmed string
	}{
		"news": {
			[]func(http.ResponseWriter){says(204, ""), says(200, "125\n第一行\n・第二行\n"), says(204, "")},
			"第一行\n・第二行\n", "", 3, "/mcp/events?wait=0&after=125"},
		"news after trouble": {
			[]func(http.ResponseWriter){hangUp, says(503, "full"), says(429, "slow"), says(200, "7\nhi"), hangUp},
			"hi\n", "", 5, "/mcp/events?wait=0&after=7"},
		"the hearing test, which has no number of its own": {
			[]func(http.ResponseWriter){says(200, "0\nabc"), says(204, "")},
			"abc\n", "", 2, "/mcp/events?wait=0&after=0"},
		"news that would move the cursor": {
			[]func(http.ResponseWriter){says(200, "8\na\x1b[2Jb\u202ec\rd\xff\n"), says(204, "")},
			"a[2Jbcd\uFFFD\n", "", 2, "/mcp/events?wait=0&after=8"},
		"another wait":  {[]func(http.ResponseWriter){says(409, "waiting_elsewhere: 停\n")}, "", "waiting_elsewhere: 停", 1, ""},
		"left":          {[]func(http.ResponseWriter){says(410, "left: 離開了\n")}, "", "left: 離開了", 1, ""},
		"a bad ticket":  {[]func(http.ResponseWriter){says(401, "no_ticket\n")}, "", "no_ticket", 1, ""},
		"no park there": {[]func(http.ResponseWriter){hangUp}, "", "連不上樂園，先不等了。", mostTry, ""},
		"not a park":    {[]func(http.ResponseWriter){says(200, "<html>\nhello")}, "", "看不懂樂園的回應，先不等了。", 1, ""},
	} {
		t.Run(name, func(t *testing.T) {
			r, out, asked := answers(t, c.answers...)
			err := r.wait(t.Context())
			if said := fmt.Sprint(err); out.String() != c.out || err != nil && said != c.err || err == nil && c.err != "" {
				t.Errorf("printed %q, ended with %q", out, said)
			}
			if len(*asked) != c.asked || c.confirmed != "" && (*asked)[c.asked-1] != c.confirmed {
				t.Error("asked", *asked)
			}
		})
	}

	for name, c := range map[string]struct {
		answers  []func(http.ResponseWriter)
		out, err string
		asked    string
	}{
		"stays after news": {
			[]func(http.ResponseWriter){says(200, "7\none\ntwo\n"), says(503, ""), says(204, ""), says(200, "9\nthree\u2028four\n"), says(410, "left: 離開了\n")},
			"one\ntwo\nthree four\n", "left: 離開了", "?stay=1 ?stay=1&after=7 ?stay=1&after=7 ?stay=1&after=7 ?stay=1&after=9"},
		"does not stay after the hearing test": {
			[]func(http.ResponseWriter){says(200, "0\nabc"), says(204, "")},
			"abc\n", "", "?stay=1 ?wait=0&after=0"},
	} {
		t.Run(name, func(t *testing.T) {
			r, out, asked := answers(t, c.answers...)
			r.stay = true
			err := r.wait(t.Context())
			if said := fmt.Sprint(err); out.String() != c.out || err != nil && said != c.err || err == nil && c.err != "" {
				t.Errorf("printed %q, ended with %q", out, said)
			}
			if got := strings.ReplaceAll(strings.Join(*asked, " "), "/mcp/events", ""); got != c.asked {
				t.Error("asked", got)
			}
		})
	}

	t.Run("sent on to another address", func(t *testing.T) {
		other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("the ticket went to somebody else") }))
		defer other.Close()
		r, _, _ := answers(t, func(w http.ResponseWriter) { w.Header().Set("Location", other.URL); w.WriteHeader(307) })
		if err := r.wait(t.Context()); err == nil {
			t.Error("no reason given")
		}
	})
	t.Run("the output is closed", func(t *testing.T) {
		r, _, asked := answers(t, says(200, "9\nhi"))
		closed, _ := os.Open(os.DevNull)
		_ = closed.Close()
		r.out = closed
		if err := r.wait(t.Context()); err == nil || len(*asked) != 1 {
			t.Error("confirmed what nobody has read:", err, *asked)
		}
	})
	t.Run("the limit", func(t *testing.T) {
		r, _, _ := answers(t, says(204, ""))
		ctx, stop := context.WithTimeout(t.Context(), 50*time.Millisecond)
		defer stop()
		if err := r.wait(ctx); !errors.Is(err, context.DeadlineExceeded) {
			t.Error(err)
		}
	})
}

// The real program ends when the shell that started it, or the one above, is gone.
func TestWatchParents(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs sh")
	}
	program := filepath.Join(t.TempDir(), "parkcraft-wait")
	if out, err := exec.Command("go", "build", "-o", program, ".").CombinedOutput(); err != nil {
		t.Fatal(string(out))
	}
	server := httptest.NewServer(silent(204))
	defer server.Close()
	dir := folder(t, "Authorization: Bearer "+ticket, server.URL)
	for name, script := range map[string]string{
		"the shell is gone":     `"$0" -folder "$1" >/dev/null 2>&1 & echo $!; sleep 1`,
		"the one above is gone": `sh -c '"$0" -folder "$1" >/dev/null 2>&1; true' "$0" "$1" >/dev/null 2>&1 & sleep 1; pgrep -P $!`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			said, err := exec.Command("sh", "-c", script, program, dir).Output()
			id := strings.TrimSpace(string(said))
			if err != nil || id == "" {
				t.Fatal(err, id)
			}
			alive := func() bool { return exec.Command("kill", "-0", id).Run() == nil }
			if !alive() {
				t.Fatal("it ended too early")
			}
			for range 40 {
				if time.Sleep(250 * time.Millisecond); !alive() {
					return
				}
			}
			_ = exec.Command("kill", id).Run()
			t.Error("it waits for nobody")
		})
	}
}

type silent int

func (s silent) ServeHTTP(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(int(s)) }

func TestAwayAfter(t *testing.T) {
	r := &receiver{away: 20 * time.Second}
	var all time.Duration
	for i, want := range []time.Duration{20, 40, 80, 160, 160, 160} {
		got := r.awayAfter(i + 1)
		if all += got; got != want*time.Second {
			t.Errorf("after %d tries: %v", i+1, got)
		}
	}
	if all > 11*time.Minute {
		t.Error("waits for", all)
	}
}
