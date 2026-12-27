package main

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Who is refused gets the answer at once, also with content announced that never comes.
func TestPublicRefusalDoesNotWait(t *testing.T) {
	p := openPark(t, t.TempDir())
	p.guestsOn(t)
	if err := p.controls.setOpen(entranceSwitch, true); err != nil {
		t.Fatal(err)
	}
	site := httptest.NewServer(p.publicSite(p.handler, parkName))
	defer site.Close()
	ask := func(path, address string) (int, error) {
		line, err := net.Dial("tcp", site.Listener.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		defer line.Close()
		_, _ = fmt.Fprintf(line, "POST %s HTTP/1.1\r\nHost: "+parkName+"\r\nX-Forwarded-For: %s\r\nX-Forwarded-Proto: https\r\nContent-Length: 1000\r\n\r\n{", path, address)
		_ = line.SetReadDeadline(time.Now().Add(3 * time.Second))
		answer, err := http.ReadResponse(bufio.NewReader(line), nil)
		if err != nil {
			return 0, err
		}
		return answer.StatusCode, nil
	}
	if code, err := ask("/mcp", "203.0.113.9"); err != nil {
		t.Error("a stranger:", code, err)
	}
	// One after the other, until the pace of one source refuses a sign-up.
	for n := range 400 {
		code, err := ask("/mcp/sign_up", "203.0.113.10")
		if err != nil {
			t.Fatal("sign-up", n, err)
		}
		if code != 200 {
			t.Log("sign-up", n, "was refused at once:", code)
			return
		}
	}
	t.Error("no sign-up was refused")
}
