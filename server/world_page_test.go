package main

import (
	"compress/gzip"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWorldRoutes(t *testing.T) {
	c := openDesk(t)
	get := func(address string, header ...string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", address, nil)
		for n := 0; n < len(header); n += 2 {
			req.Header.Set(header[n], header[n+1])
		}
		answer := httptest.NewRecorder()
		c.park.handler.ServeHTTP(answer, req)
		return answer
	}
	for address, kind := range map[string]string{
		"/": "text/html", "/?island=snow&cell=rink&zone=2": "text/html",
		"/world.js": "text/javascript", "/world.css": "text/css", "/art/cells.json": "application/json",
		"/art/snow/ground-day.svg": "image/svg+xml", "/art/park-wide-day.webp": "image/webp", "/art/staff/junior.png": "image/png",
	} {
		if answer := get(address); answer.Code != 200 || !strings.HasPrefix(answer.Header().Get("Content-Type"), kind) || answer.Body.Len() == 0 {
			t.Error(address, answer.Code, answer.Header(), answer.Body.Len())
		}
	}
	for _, address := range []string{"/", flatFront} {
		if _, told, _ := strings.Cut(get(address).Body.String(), "<noscript>"); !strings.Contains(told, `<a href="/visit.md">`) || get("/visit.md").Code != 200 {
			t.Error("an AI that only gets the page is not told what to read:", address)
		}
	}
	for address, want := range map[string]string{
		"/island/": "/", "/island/?zone=2": "/", "/island/snow": "/#island=snow", "/island/snow/": "/#island=snow",
		"/island/snow/rink?zone=2": "/#cell=rink&island=snow&zone=2", "/island/snow/nowhere": "/#island=snow",
		"/island/snow?zone=-1": "/#island=snow", "/island/snow?zone=a%26island=gate": "/#island=snow", "/island/snow?next=https://example.com": "/#island=snow",
		"/island/nowhere": "/", "/island/%2F%2Fexample.com": "/", "/island/https:%2F%2Fexample.com": "/", "/island/snow%0d%0aX-Bad:1": "/",
	} {
		if answer := get(address); answer.Code != 302 || answer.Header().Get("Location") != want {
			t.Error(address, answer.Code, answer.Header().Get("Location"))
		}
	}
	for _, address := range []string{"/art/", "/art/snow", "/art/snow/", "/art/none.svg", "/art/%2e%2e/index.html", "/world.html", "/front-3d", "/front-3d/", "/front-3d/index.html"} {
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

	flat, three := get(flatFront).Body.String(), string(worldFiles()[threeFile].body)
	if !strings.Contains(flat, `src="/world.js?v=`) || !strings.Contains(three, flatFront) || !strings.Contains(three, "webgl2") {
		t.Fatal("the pages are not what they should be", flat, len(three))
	}
	places := []string{flatFront, "/?island=all", "/?island=snow&cell=rink&zone=2", "/?island=", "/?cell=rink", "/?zone=2", "/?utm_source=x&island=snow"}
	fronts := func(when, front, mark string) {
		t.Helper()
		policy := ""
		if front == three {
			policy = threePolicy
		}
		for _, address := range []string{"/", "/?utm_source=x"} {
			answer := get(address)
			if answer.Code != 200 || answer.Body.String() != front {
				t.Errorf("%s: %s is another page: %d", when, address, answer.Code)
			}
			h := answer.Header()
			if h.Get("Content-Type") != "text/html; charset=utf-8" || h.Get("Cache-Control") != "no-cache" || h.Get("ETag") == "" || h.Get("Vary") != "Accept-Encoding" || h.Get("X-Content-Type-Options") != "nosniff" || h.Get("Content-Security-Policy") != policy {
				t.Errorf("%s: %s: %v", when, address, h)
			}
		}
		for _, address := range places {
			if answer := get(address); answer.Code != 200 || answer.Body.String() != flat {
				t.Errorf("%s: %s does not open the map: %d", when, address, answer.Code)
			}
		}
		all := "/?island=all"
		if front == three {
			all = "/"
		}
		for address, want := range map[string]string{"/island/": all, "/island/nowhere": "/", "/island/snow": "/" + mark + "island=snow", "/island/snow/rink?zone=2": "/" + mark + "cell=rink&island=snow&zone=2"} {
			if to := get(address).Header().Get("Location"); to != want {
				t.Errorf("%s: %s leads to %s", when, address, to)
			}
		}
	}
	fronts("in a new park", three, "#")
	c.act(t, "switches/"+threeSwitch+"/close", "", 200)
	fronts("in 2D", flat, "?")
	flatTag := get("/").Header().Get("ETag")
	c.act(t, "switches/"+threeSwitch+"/open", "", 200)
	fronts("in 3D", three, "#")
	c.again(t)
	fronts("in 3D after a restart", three, "#")
	if answer := get("/", "If-None-Match", flatTag); answer.Code != 200 || answer.Body.String() != three {
		t.Error("whoever has the map does not get the 3D page:", answer.Code)
	}
	threeTag := get("/").Header().Get("ETag")
	if again := get("/", "If-None-Match", threeTag); again.Code != 304 || again.Body.Len() != 0 {
		t.Error("the 3D page is sent again", again.Code)
	}
	small := get("/", "Accept-Encoding", "gzip")
	if reader, err = gzip.NewReader(small.Body); err != nil || small.Header().Get("Content-Encoding") != "gzip" {
		t.Fatal("the 3D page is not packed", small.Header(), err)
	}
	if text, err := io.ReadAll(reader); err != nil || string(text) != three {
		t.Error("the packed 3D page is another one", err)
	}
	c.act(t, "switches/"+threeSwitch+"/close", "", 200)
	fronts("in 2D again", flat, "?")
	if answer := get("/", "If-None-Match", threeTag); answer.Code != 200 || answer.Body.String() != flat {
		t.Error("whoever has the 3D page keeps it:", answer.Code)
	}

	c.act(t, "switches/"+threeSwitch+"/open", "", 200)
	file := worldFiles()[threeFile]
	t.Cleanup(func() { worldFiles()[threeFile] = file })
	delete(worldFiles(), threeFile)
	c.again(t)
	fronts("in a build without the 3D page", flat, "?")
	if s, err := c.controls.findSwitch(threeSwitch); err != nil || s.Ready {
		t.Error("the console does not tell that the 3D page is missing", err)
	}
}
