package main

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestOrLost(t *testing.T) {
	r, _ := testArena(t, t.TempDir())
	site := r.router(nil)
	ask := func(method, path, accept string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		req.Header.Set("Accept", accept)
		answer := httptest.NewRecorder()
		site.ServeHTTP(answer, req)
		return answer
	}
	const browser = "text/html,application/xhtml+xml,*/*;q=0.8"
	for _, path := range []string{"/nope", "/ranking/nope", "/%3Cscript%3E"} {
		got := ask("GET", path, browser)
		if got.Code != http.StatusNotFound || !strings.Contains(got.Body.String(), "找不到這一頁") || !strings.Contains(got.Body.String(), `<a href="/">`) || !strings.HasPrefix(got.Header().Get("Content-Type"), "text/html") {
			t.Errorf("%s in a browser: %d %s %.80s", path, got.Code, got.Header().Get("Content-Type"), got.Body)
		}
	}
	for _, c := range []struct{ method, path, accept string }{{"GET", "/nope", "*/*"}, {"POST", "/nope", browser}, {"GET", "/api/nope", browser}} {
		if got := ask(c.method, c.path, c.accept); got.Code != http.StatusNotFound || got.Body.String() != "404 page not found\n" {
			t.Errorf("%s %s for %s: %d %.80s", c.method, c.path, c.accept, got.Code, got.Body)
		}
	}
	for _, path := range []string{"/", "/ranking", "/AGENTS.md"} {
		if got := ask("GET", path, browser); got.Code != http.StatusOK {
			t.Errorf("%s: %d", path, got.Code)
		}
	}
	off := http.NewServeMux()
	off.HandleFunc("GET /off", http.NotFound)
	off.HandleFunc("GET /own", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("own words"))
	})
	site = orLost(off)
	if switched, wrong := ask("GET", "/off", browser), ask("GET", "/nope", browser); switched.Code != wrong.Code || switched.Body.String() != wrong.Body.String() || !reflect.DeepEqual(switched.Header(), wrong.Header()) {
		t.Errorf("a page that is switched off can be told from a wrong address: %v %v", switched.Header(), wrong.Header())
	}
	if got := ask("GET", "/own", browser); got.Body.String() != "own words" {
		t.Errorf("a page with its own words: %.80s", got.Body)
	}
}
