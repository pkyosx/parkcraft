package main

import (
	"compress/gzip"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWorldRoutes(t *testing.T) {
	handler := openPark(t, t.TempDir()).handler
	get := func(address string, header ...string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", address, nil)
		for n := 0; n < len(header); n += 2 {
			req.Header.Set(header[n], header[n+1])
		}
		answer := httptest.NewRecorder()
		handler.ServeHTTP(answer, req)
		return answer
	}
	for address, kind := range map[string]string{
		"/island/": "text/html", "/island/snow": "text/html", "/island/snow/rink?zone=2": "text/html",
		"/world.js": "text/javascript", "/world.css": "text/css", "/art/cells.json": "application/json",
		"/art/snow/ground-day.svg": "image/svg+xml", "/art/park-wide-day.webp": "image/webp",
	} {
		if answer := get(address); answer.Code != 200 || !strings.HasPrefix(answer.Header().Get("Content-Type"), kind) || answer.Body.Len() == 0 {
			t.Error(address, answer.Code, answer.Header(), answer.Body.Len())
		}
	}
	for _, address := range []string{"/art/", "/art/snow", "/art/snow/", "/art/none.svg", "/art/%2e%2e/index.html", "/world.html"} {
		if answer := get(address); answer.Code != 404 {
			t.Error(address, answer.Code)
		}
	}
	plain, packed := get("/art/snow/ground-day.svg"), get("/art/snow/ground-day.svg", "Accept-Encoding", "gzip")
	reader, err := gzip.NewReader(packed.Body)
	if err != nil {
		t.Fatal(err)
	}
	if size := packed.Header().Get("Content-Length"); packed.Header().Get("Content-Encoding") != "gzip" || size == plain.Header().Get("Content-Length") {
		t.Error("a picture is sent as it is", packed.Header())
	}
	if text, err := io.ReadAll(reader); err != nil || string(text) != plain.Body.String() {
		t.Error("the packed picture is another one", err)
	}
	if again := get("/world.js", "If-None-Match", get("/world.js").Header().Get("ETag")); again.Code != 304 || again.Body.Len() != 0 {
		t.Error("a file the browser has is sent again", again.Code)
	}
}
