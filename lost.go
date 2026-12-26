package main

import (
	"net/http"
	"strings"
)

// lostPage stands in for the bare "404 page not found" and leaves every other answer alone.
type lostPage struct {
	http.ResponseWriter
	page []byte
	lost bool
}

func (l *lostPage) WriteHeader(status int) {
	h := l.Header()
	if status != http.StatusNotFound || !strings.HasPrefix(h.Get("Content-Type"), "text/plain") {
		l.ResponseWriter.WriteHeader(status)
		return
	}
	l.lost = true
	h.Del("X-Content-Type-Options")
	h.Del("Content-Length")
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	l.ResponseWriter.WriteHeader(status)
	_, _ = l.ResponseWriter.Write(l.page)
}

func (l *lostPage) Write(body []byte) (int, error) {
	if l.lost {
		return len(body), nil
	}
	return l.ResponseWriter.Write(body)
}

func (l *lostPage) Unwrap() http.ResponseWriter { return l.ResponseWriter }

// orLost shows people a page of the park where the browser would get a bare "404 page not found".
// A page that is there but switched off answers the same, so nobody can tell it from a wrong address.
// Programs, and everything under /api and /mcp, still get the plain answer.
func orLost(next http.Handler) http.Handler {
	page, _ := assets.ReadFile("web/lost.html")
	page = withVersions("lost.html", page)
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		reads := req.Method == http.MethodGet || req.Method == http.MethodHead
		if reads && strings.Contains(req.Header.Get("Accept"), "text/html") && !strings.HasPrefix(req.URL.Path, "/api/") && !strings.HasPrefix(req.URL.Path, "/mcp") {
			w = &lostPage{ResponseWriter: w, page: page}
		}
		next.ServeHTTP(w, req)
	})
}
