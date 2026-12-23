package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"fmt"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
	"sync"
)

//go:embed web/world.html web/world.js web/world.js.LEGAL.txt web/world.css web/art/*.svg web/art/*.webp web/art/cells.json web/art/*/*.svg
var worldAssets embed.FS

type worldFile struct {
	kind, tag    string
	body, packed []byte
}

// worldFiles are ready to send; only what is embedded by name above is among them.
var worldFiles = sync.OnceValue(func() map[string]worldFile {
	files := map[string]worldFile{}
	err := fs.WalkDir(worldAssets, "web", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		body, err := worldAssets.ReadFile(name)
		if err != nil {
			return err
		}
		kind := map[string]string{".svg": "image/svg+xml", ".webp": "image/webp", ".json": "application/json"}[path.Ext(name)]
		if kind == "" {
			kind = mime.TypeByExtension(path.Ext(name))
		}
		file := worldFile{kind: kind, tag: fmt.Sprintf(`"%x"`, sha256.Sum256(body))[:18] + `"`, body: body}
		if path.Ext(name) != ".webp" {
			var packed bytes.Buffer
			w := gzip.NewWriter(&packed)
			_, _ = w.Write(body)
			_ = w.Close()
			file.packed = packed.Bytes()
		}
		files[strings.TrimPrefix(name, "web")] = file
		return nil
	})
	if err != nil {
		panic(err)
	}
	return files
})

func serveWorldFile(w http.ResponseWriter, req *http.Request, name string) {
	file, ok := worldFiles()[name]
	if !ok {
		http.NotFound(w, req)
		return
	}
	h := w.Header()
	h.Set("Content-Type", file.kind)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "no-cache")
	h.Set("ETag", file.tag)
	h.Set("Vary", "Accept-Encoding")
	if req.Header.Get("If-None-Match") == file.tag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	body := file.body
	if file.packed != nil && strings.Contains(req.Header.Get("Accept-Encoding"), "gzip") {
		h.Set("Content-Encoding", "gzip")
		body = file.packed
	}
	h.Set("Content-Length", fmt.Sprint(len(body)))
	_, _ = w.Write(body)
}

// worldRoutes serves the map of the islands. The page itself reads from the address which island it opens.
func worldRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /island/", func(w http.ResponseWriter, req *http.Request) { serveWorldFile(w, req, "/world.html") })
	for _, pattern := range []string{"/world.js", "/world.js.LEGAL.txt", "/world.css", "/art/"} {
		mux.HandleFunc("GET "+pattern, func(w http.ResponseWriter, req *http.Request) { serveWorldFile(w, req, req.URL.Path) })
	}
}
