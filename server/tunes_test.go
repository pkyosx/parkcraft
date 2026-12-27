package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTuneRoutes(t *testing.T) {
	mux := http.NewServeMux()
	tuneRoutes(mux)
	for _, file := range []string{"/tunes/christmas-day.mp3", "/tunes/christmas-night.mp3", "/sounds/disc.mp3"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", file, nil))
		if w.Code != 200 || w.Header().Get("Content-Type") != "audio/mpeg" || w.Header().Get("ETag") == "" {
			t.Error(file, w.Code, w.Header())
		}
	}
}
