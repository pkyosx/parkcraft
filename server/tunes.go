package main

import (
	"io/fs"
	"net/http"
)

// tuneRoutes sends the music and the sounds of the park. Which of them plays when is up to the pages.
func tuneRoutes(mux *http.ServeMux) {
	tunes, _ := fs.Glob(assets, "web/tunes/*.mp3")
	sounds, _ := fs.Glob(assets, "web/sounds/*.mp3")
	for _, file := range append(tunes, sounds...) {
		file = file[len("web/"):]
		mux.HandleFunc("GET /"+file, asset(file))
	}
}
