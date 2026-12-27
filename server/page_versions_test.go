package main

import (
	"crypto/sha256"
	"fmt"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestPageVersions(t *testing.T) {
	p := openPark(t, t.TempDir())
	get := func(address string) string {
		answer := httptest.NewRecorder()
		p.handler.ServeHTTP(answer, httptest.NewRequest("GET", address, nil))
		return answer.Body.String()
	}
	named := regexp.MustCompile(`(?:src|href)="(/[^"?]+\.(?:js|css))(\?[^"]*|)"`)
	pages := []string{flatFront, "/reversi", "/recap", "/photo/none"}
	files, _ := assets.ReadDir("web")
	for _, file := range files {
		if page, ok := strings.CutSuffix(file.Name(), ".html"); ok && !slices.Contains([]string{"index", "world", "photo"}, page) {
			pages = append(pages, "/"+page)
		}
	}
	for _, page := range pages {
		parts := named.FindAllStringSubmatch(get(page), -1)
		if len(parts) == 0 {
			t.Errorf("%s names only %d programs and styles", page, len(parts))
		}
		for _, part := range parts {
			sum := sha256.Sum256([]byte(get(part[1] + part[2])))
			if want := fmt.Sprintf("?v=%x", sum[:6]); part[2] != want {
				t.Errorf("%s names %s%s, whose content is %s", page, part[1], part[2], want)
			}
		}
	}
	page := []byte(`<script src="/none.js"></script><script src="https://example.com/show.js"></script><a href="/visit.md">`)
	if got := withVersions("a.html", page); string(got) != string(page) {
		t.Errorf("changed: %s", got)
	}
	if got := string(withVersions("a.js", []byte(`src="/show.js"`))); strings.Contains(got, "?v=") {
		t.Error("a program was changed:", got)
	}
}
