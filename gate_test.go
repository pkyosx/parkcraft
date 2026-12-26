package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

const parkName, otherName = "octopark.example.ts.net", "park.example"

type outsider struct {
	t    *testing.T
	site http.Handler
}

func (c outsider) ask(method, path, token, address, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Host = parkName
	req.Header.Set("X-Forwarded-For", address)
	req.Header.Set("X-Forwarded-Proto", "https")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	answer := httptest.NewRecorder()
	c.site.ServeHTTP(answer, req)
	return answer
}

func (c outsider) expect(what string, answer *httptest.ResponseRecorder, want int) {
	c.t.Helper()
	if answer.Code != want {
		c.t.Errorf("%s: %d %s, not %d", what, answer.Code, answer.Body, want)
	}
}

func TestResortPublicSite(t *testing.T) {
	const here = "203.0.113.1"
	look := toolCall(1, "look", struct{}{})
	open := func(t *testing.T) (*park, outsider, Welcome) {
		t.Helper()
		p := openPark(t, t.TempDir())
		p.guestsOn(t)
		if err := p.controls.setOpen(entranceSwitch, true); err != nil {
			t.Fatal(err)
		}
		_, welcome := p.asksIn(here)
		p.through(t, welcome.Token)
		return p, outsider{t, p.publicSite(p.handler, parkName)}, welcome
	}

	t.Run("takes programs as files only while guests may upload", func(t *testing.T) {
		p, c, welcome := open(t)
		p.asks(t)
		for _, open := range []bool{false, true, false} {
			if err := p.openUploads(open); err != nil {
				t.Fatal(err)
			}
			// It gets as far as the form, which this is not.
			want := map[bool]int{false: 404, true: 400}[open]
			for _, tool := range []string{"try_avatar", "submit_avatar"} {
				c.expect(tool, c.ask("POST", "/mcp/"+tool, welcome.Token, here, "{}"), want)
			}
		}
		if err := p.openUploads(true); err != nil {
			t.Fatal(err)
		}
		c.expect("too much", c.ask("POST", "/mcp/submit_avatar", welcome.Token, here, strings.Repeat("x", uploadSize+1)), 413)
	})

	t.Run("lets only its own pages frame it", func(t *testing.T) {
		p, c, _ := open(t)
		if err := p.controls.setOpen(threeSwitch, true); err != nil {
			t.Fatal(err)
		}
		for path, want := range map[string]string{"/": threePolicy, flatFront: "frame-ancestors 'self'", "/hearts": "frame-ancestors 'self'", "/privacy": "frame-ancestors 'self'", "/mcp": "frame-ancestors 'self'"} {
			if got := c.ask("GET", path, "", here, "").Header().Get("Content-Security-Policy"); got != want {
				t.Errorf("%s: %q", path, got)
			}
		}
	})

	t.Run("answers no AI until the entrance is open", func(t *testing.T) {
		p := openPark(t, t.TempDir())
		p.guestsOn(t)
		_, welcome := p.asksIn(here)
		c := outsider{t, p.publicSite(p.handler, parkName)}
		for _, path := range []string{"/mcp", "/mcp/sign_up"} {
			answer := c.ask("POST", path, welcome.Token, here, look)
			if c.expect(path, answer, 404); strings.TrimSpace(answer.Body.String()) != "not available" {
				t.Error(path, answer.Body)
			}
		}
		c.expect("a page", c.ask("GET", "/api/live", "", here, ""), 200)
	})

	t.Run("lets a guest in, and nobody else", func(t *testing.T) {
		p, c, welcome := open(t)
		c.expect("sign-up", c.ask("POST", "/mcp/sign_up", "", "203.0.113.2", ""), 200)
		c.expect("a guest", c.ask("POST", "/mcp", welcome.Token, here, look), 200)
		tester, err := p.entrants.issue(IssueInput{ID: "tester", Name: "測試一號", Model: "test", Effort: "low", Kind: testerKind})
		if err != nil {
			t.Fatal(err)
		}
		if err := p.letKind(testerKind, true); err != nil {
			t.Fatal(err)
		}
		for who, token := range map[string]string{"an AI of ours": p.issue(t, "own", "model-a"), "a test resident": tester.Token, "the author": "token-author", "an old player": "token-one", "a stranger": "guess", "nobody": ""} {
			c.expect(who, c.ask("POST", "/mcp", token, "203.0.113.3", look), 401)
		}
		c.expect("no address", c.ask("POST", "/mcp", welcome.Token, "", look), 403)
	})

	t.Run("hides every other address below the AI entrance", func(t *testing.T) {
		_, c, welcome := open(t)
		for _, path := range []string{"/mcp/", "/mcp/submit_avatar", "/mcp/try_avatar", "/mcp/sign_up/", "/mcp/events/", "//mcp/events", "//mcp", "//mcp/submit_avatar", "/x/../mcp", "/%6dcp/submit_avatar", "/mcp%2Fsubmit_avatar", "/events", "/%65vents", "//events", "/keeper/check/next", "/admin/", "/admin/api/summary"} {
			for _, method := range []string{"GET", "POST"} {
				c.expect(method+" "+path, c.ask(method, path, welcome.Token, here, "{}"), 404)
			}
		}
		c.expect("GET /mcp", c.ask("GET", "/mcp", welcome.Token, here, ""), 405)
	})

	t.Run("slows down who guesses, and nobody at another address", func(t *testing.T) {
		p, c, welcome := open(t)
		for range 10 {
			c.expect("a guess", c.ask("POST", "/mcp", "guess", here, look), 401)
		}
		c.expect("one guess too many", c.ask("POST", "/mcp", "guess", here, look), 429)
		c.expect("a guest next to them", c.ask("POST", "/mcp", welcome.Token, here, look), 200)
		c.expect("somebody elsewhere", c.ask("POST", "/mcp", "guess", "203.0.113.9", look), 401)
		p.clock = p.clock.Add(11 * time.Second)
		c.expect("later", c.ask("POST", "/mcp", "guess", here, look), 401)
	})

	t.Run("closes at once", func(t *testing.T) {
		p, c, welcome := open(t)
		own := p.issue(t, "own", "model-a")
		if err := p.shutGuestsOut(); err != nil {
			t.Fatal(err)
		}
		c.expect("a guest", c.ask("POST", "/mcp", welcome.Token, here, look), 404)
		c.expect("a page", c.ask("GET", "/api/live", "", here, ""), 200)
		if answer := p.post("/mcp", own, look); answer.Code != 200 {
			t.Error("our own AI from inside:", answer.Code, answer.Body)
		}
	})

	t.Run("leaves room for everybody else", func(t *testing.T) {
		p, _, _ := open(t)
		for id, n := range map[string]int{settingFromSource: 100, settingGuestsHere: 200} {
			if _, err := p.controls.put("Alice", id, n); err != nil {
				t.Fatal(err)
			}
		}
		inside, leave := make(chan bool), make(chan bool)
		c := outsider{t, p.publicSite(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if req.URL.Path == "/mcp" {
				inside <- true
				<-leave
			}
		}), parkName)}
		var done sync.WaitGroup
		rest := func(token, address string) {
			done.Go(func() { c.ask("POST", "/mcp", token, address, look) })
			<-inside
		}
		sign := func(address string) string {
			_, welcome := p.asksIn(address)
			if welcome.Token == "" {
				t.Fatal("no credential at", address)
			}
			p.clock = p.clock.Add(6 * time.Second)
			return welcome.Token
		}
		greedy := sign("203.0.113.50")
		for range callsOfGuest {
			rest(greedy, "203.0.113.50")
		}
		c.expect("one credential too often", c.ask("POST", "/mcp", greedy, "203.0.113.50", look), 503)
		var office []string
		for range 30 {
			office = append(office, sign("203.0.113.60"))
		}
		for _, token := range office {
			rest(token, "203.0.113.60")
		}
		for _, token := range office[:callsOfSource-len(office)] {
			rest(token, "203.0.113.60")
		}
		c.expect("one address too often", c.ask("POST", "/mcp", office[29], "203.0.113.60", look), 503)
		c.expect("a wait next to them", c.ask("POST", "/mcp/events", office[29], "203.0.113.60", ""), 200)
		rest(sign("203.0.113.70"), "203.0.113.70")
		c.expect("a page", c.ask("GET", "/", "", "203.0.113.60", ""), 200)
		close(leave)
		done.Wait()
		go func() { <-inside }()
		c.expect("afterwards", c.ask("POST", "/mcp", greedy, "203.0.113.50", look), 200)
	})

	t.Run("limits how long a request takes to come, not its answer", func(t *testing.T) {
		usual := publicPatience
		publicPatience = 300 * time.Millisecond
		defer func() { publicPatience = usual }()
		p, _, welcome := open(t)
		site := httptest.NewServer(p.publicSite(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			select {
			case <-req.Context().Done():
				w.WriteHeader(500)
			case <-time.After(3 * publicPatience):
			}
		}), parkName))
		defer site.Close()
		send := func(body io.Reader) int {
			req, _ := http.NewRequest("POST", site.URL+"/mcp", body)
			req.Host = parkName
			req.Header.Set("Authorization", "Bearer "+welcome.Token)
			req.Header.Set("X-Forwarded-For", here)
			req.Header.Set("X-Forwarded-Proto", "https")
			answer, err := http.DefaultClient.Do(req)
			if err != nil {
				return 0
			}
			answer.Body.Close()
			return answer.StatusCode
		}
		if code := send(strings.NewReader(look)); code != 200 {
			t.Error("a long answer:", code)
		}
		slow, end := io.Pipe()
		defer end.Close()
		go func() { _, _ = end.Write([]byte("{")) }()
		if code := send(slow); code == 200 {
			t.Error("a request that never ends was answered")
		}
	})

	t.Run("answers to the public names of the park and to no other", func(t *testing.T) {
		p, _, _ := open(t)
		public, inner := httptest.NewServer(p.publicSite(p.handler, parkName, otherName)), httptest.NewServer(p.handler)
		defer public.Close()
		defer inner.Close()
		send := func(site *httptest.Server, path, host, token, body string, headers ...string) (int, string) {
			t.Helper()
			req, _ := http.NewRequest("POST", site.URL+path, strings.NewReader(body))
			req.Host = host
			for n, pair := 0, append([]string{"X-Forwarded-For", here, "X-Forwarded-Proto", "https", "Content-Type", "application/json", "Accept", "application/json, text/event-stream"}, headers...); n < len(pair); n += 2 {
				req.Header.Set(pair[n], pair[n+1])
			}
			if token != "" {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			answer, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer answer.Body.Close()
			content, _ := io.ReadAll(answer.Body)
			return answer.StatusCode, string(content)
		}
		code, content := send(public, "/mcp/sign_up", parkName, "", "")
		var guest Welcome
		if err := json.Unmarshal([]byte(content), &guest); code != 200 || err != nil {
			t.Fatal("sign-up:", code, content)
		}
		p.through(t, guest.Token)
		for _, visit := range []struct {
			tool    string
			input   any
			refused bool
		}{{"look", nil, false}, {"go_to", map[string]string{"place": "碼頭"}, false}, {"rest", map[string]int{"seconds": 1}, false}, {"submit_avatar", map[string]string{"game": "reversi", "style": "x", "source": "x"}, true}, {"leave", nil, false}} {
			if visit.input == nil {
				visit.input = struct{}{}
			}
			code, content := send(public, "/mcp", parkName, guest.Token, toolCall(1, visit.tool, visit.input))
			if code != 200 || strings.Contains(content, `"isError":true`) != visit.refused {
				t.Errorf("%s: %d %s", visit.tool, code, content)
			}
		}
		for _, host := range []string{strings.ToUpper(parkName), parkName + ":443", otherName, strings.ToUpper(otherName), otherName + ":443"} {
			if code, content := send(public, "/mcp", host, guest.Token, look); code != 200 {
				t.Errorf("as %q: %d %s", host, code, content)
			}
		}
		for _, host := range []string{"x" + parkName, parkName + "x", "a." + parkName, parkName + ".example.net", parkName + ":80", parkName + ".", "a." + otherName, otherName + ".", otherName + ":80", parkName + "," + otherName, "127.0.0.1", "localhost"} {
			for _, path := range []string{"/mcp", "/mcp/sign_up"} {
				if code, _ := send(public, path, host, guest.Token, look); code != 403 {
					t.Errorf("%s as %q: %d, not 403", path, host, code)
				}
			}
		}
		code, content = send(public, "/mcp/sign_up", otherName, "", "")
		var second Welcome
		if err := json.Unmarshal([]byte(content), &second); code != 200 || err != nil {
			t.Fatal("sign-up at the other name:", code, content)
		}
		p.through(t, second.Token)
		for _, host := range []string{parkName, otherName} {
			if code, content := send(public, "/mcp", host, second.Token, look); code != 200 {
				t.Errorf("signed up at the other name, as %q: %d %s", host, code, content)
			}
			for _, path := range []string{"/events", "/admin/", "/admin/api/summary", "/keeper/check/next", "/mcp/submit_avatar", "/mcp/try_avatar", "/mcp/tips"} {
				if code, _ := send(public, path, host, second.Token, ""); code != 404 {
					t.Errorf("%s as %q: %d, not 404", path, host, code)
				}
			}
		}
		if code, _ := send(public, "/mcp", parkName, guest.Token, look, "Origin", "https://elsewhere.example"); code != 403 {
			t.Error("from the page of another site:", code)
		}
		if code, _ := send(public, "/mcp", parkName, "", look); code != 401 {
			t.Error("without a credential:", code)
		}
		if code, _ := send(inner, "/mcp", parkName, guest.Token, look); code != 403 {
			t.Error("at the inner port:", code)
		}
		if err := p.controls.setOpen(entranceSwitch, false); err != nil {
			t.Fatal(err)
		}
		for _, host := range []string{parkName, otherName} {
			for _, path := range []string{"/mcp", "/mcp/sign_up", "/mcp/events"} {
				if code, _ := send(public, path, host, second.Token, look); code != 404 {
					t.Errorf("%s as %q after the entrance was closed: %d", path, host, code)
				}
			}
		}
	})

	t.Run("answers no AI without https, and leads viewers to it", func(t *testing.T) {
		p, _, welcome := open(t)
		site := p.publicSite(p.handler, parkName, otherName)
		ask := func(method, host, path, token string, schemes ...string) *httptest.ResponseRecorder {
			req := httptest.NewRequest(method, path, strings.NewReader(look))
			req.Host = host
			req.Header = http.Header{"X-Forwarded-For": {here}, "X-Forwarded-Proto": schemes, "Content-Type": {"application/json"}, "Accept": {"application/json, text/event-stream"}, "Cf-Visitor": {`{"scheme":"https"}`}}
			if token != "" {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			answer := httptest.NewRecorder()
			site.ServeHTTP(answer, req)
			return answer
		}
		for _, host := range []string{parkName, otherName} {
			for _, schemes := range [][]string{nil, {""}, {"http"}, {"HTTPS"}, {"ftp"}, {"https,http"}, {"https, https"}, {"https", "http"}, {"http", "https"}, {"https", "https"}} {
				for _, path := range []string{"/mcp", "/mcp/events"} {
					if answer := ask("POST", host, path, welcome.Token, schemes...); answer.Code != 403 || !strings.Contains(answer.Body.String(), "重新報名換一張憑證") {
						t.Errorf("%s as %q by %q: %d %s", path, host, schemes, answer.Code, answer.Body)
					}
				}
				if answer := ask("POST", host, "/mcp/sign_up", "", schemes...); answer.Code != 403 || !strings.Contains(answer.Body.String(), "https_needed") || strings.Contains(answer.Body.String(), "憑證") {
					t.Errorf("sign-up as %q by %q: %d %s", host, schemes, answer.Code, answer.Body)
				}
				if answer := ask("POST", host, "/admin/api/summary", "", schemes...); answer.Code != 404 {
					t.Errorf("the console as %q by %q: %d", host, schemes, answer.Code)
				}
				if answer, want := ask("GET", host, "/watch?match=m1", "", schemes...), "https://"+host+"/watch?match=m1"; answer.Code != 307 || answer.Header().Get("Location") != want {
					t.Errorf("a page as %q by %q: %d to %q", host, schemes, answer.Code, answer.Header().Get("Location"))
				}
			}
			if answer := ask("POST", host, "/mcp", welcome.Token, "https"); answer.Code != 200 {
				t.Errorf("a guest as %q: %d %s", host, answer.Code, answer.Body)
			}
			if answer := ask("GET", host, "/api/live", "", "https"); answer.Code != 200 {
				t.Errorf("a page as %q: %d", host, answer.Code)
			}
		}
		if to := ask("GET", "evil.example", "//evil.example/x", "", "http").Header().Get("Location"); to != "https://"+parkName+"//evil.example/x" {
			t.Errorf("a stranger's name leads to %q", to)
		}
	})

	t.Run("lets no AI in without a public name", func(t *testing.T) {
		p, _, welcome := open(t)
		c := outsider{t, p.publicSite(p.handler)}
		c.expect("a guest", c.ask("POST", "/mcp", welcome.Token, here, look), 404)
		c.expect("sign-up", c.ask("POST", "/mcp/sign_up", "", here, ""), 404)
		c.expect("a page", c.ask("GET", "/api/live", "", here, ""), 200)
	})

	t.Run("does not wait for the content of a sign-up", func(t *testing.T) {
		p, _, welcome := open(t)
		site := httptest.NewServer(p.publicSite(p.handler, parkName))
		defer site.Close()
		dial := func(address, scheme string) net.Conn {
			line, err := net.Dial("tcp", site.Listener.Addr().String())
			if err != nil {
				t.Fatal(err)
			}
			_, _ = fmt.Fprintf(line, "POST /mcp/sign_up HTTP/1.1\r\nHost: "+parkName+"\r\nX-Forwarded-For: %s\r\nX-Forwarded-Proto: %s\r\nContent-Length: 1000\r\n\r\n{", address, scheme)
			return line
		}
		var lines []net.Conn
		for n := range 4 * callsOfSource {
			line := dial(fmt.Sprintf("203.0.113.%d", 10+n%4), "https")
			defer line.Close()
			lines = append(lines, line)
		}
		for n, line := range lines {
			// From here, not from the start of the line: a busy computer needs a while for all of them.
			_ = line.SetReadDeadline(time.Now().Add(publicPatience / 2))
			if answer, err := http.ReadResponse(bufio.NewReader(line), nil); err != nil || answer.StatusCode != 200 && answer.StatusCode != 429 {
				t.Fatal("sign-up", n, "got no answer before its content:", err)
			}
		}
		plain := dial(here, "http")
		defer plain.Close()
		_ = plain.SetReadDeadline(time.Now().Add(publicPatience / 2))
		if answer, err := http.ReadResponse(bufio.NewReader(plain), nil); err != nil || answer.StatusCode != 403 {
			t.Fatal("a sign-up without https got no refusal before its content:", err)
		}
		req, _ := http.NewRequest("POST", site.URL+"/mcp", strings.NewReader(look))
		req.Host = parkName
		for name, value := range map[string]string{"Authorization": "Bearer " + welcome.Token, "X-Forwarded-For": here, "X-Forwarded-Proto": "https", "Content-Type": "application/json", "Accept": "application/json, text/event-stream"} {
			req.Header.Set(name, value)
		}
		answer, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer answer.Body.Close()
		if answer.StatusCode != 200 {
			t.Error("a guest next to them:", answer.StatusCode)
		}
	})
}

func TestPublicNames(t *testing.T) {
	got := publicNames([]string{"https://" + otherName, "http://plain.example", "https://" + parkName + "/"})
	if !slices.Equal(got, []string{otherName, parkName}) {
		t.Error(got)
	}
}

func TestPublicName(t *testing.T) {
	for address, want := range map[string]string{
		"https://" + parkName: parkName, "https://" + parkName + "/": parkName, "https://" + parkName + ":443": parkName,
		"": "", parkName: "", "http://" + parkName: "", "https://": "", "https://" + parkName + ":8443": "", "https://" + parkName + "/park": "", "https://me@" + parkName: "", "https://" + parkName + "/?a=b": "", "https://bad name": "",
	} {
		if name := publicName(address); name != want {
			t.Errorf("%q: %q, not %q", address, name, want)
		}
	}
}
