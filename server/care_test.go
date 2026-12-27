package main

import (
	"strings"
	"testing"
)

func TestHelplinesWords(t *testing.T) {
	h := helplines{"1925", "119"}
	for _, c := range []struct {
		text, languages string
		chinese         bool
	}{
		{"好難過", "en-US", true},
		{"so sad", "zh-TW,zh;q=0.9,en;q=0.8", true},
		{"so sad", "en-US,zh;q=0.5", false},
		{"悲しいです", "ja", false},
		{"so sad", "", false},
	} {
		words := h.words(c.text, c.languages)
		if chinese := strings.Contains(words, "可以打 1925 安心專線") && strings.Contains(words, "請打 119。"); chinese != c.chinese || strings.ContainsAny(words, "{}") {
			t.Errorf("%q %q: %s", c.text, c.languages, words)
		}
	}
}

func TestHelplinesCheck(t *testing.T) {
	for _, bad := range []helplines{{}, {"1925", ""}, {"", "119"}, {"call us", "119"}} {
		if bad.check() == nil {
			t.Errorf("%+v", bad)
		}
	}
	if err := (helplines{"1925", "119"}).check(); err != nil {
		t.Error(err)
	}
}
