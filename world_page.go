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
	"net/url"
	"path"
	"strconv"
	"strings"
	"sync"

	"ai-resort/internal/world"
)

//go:embed web/world.html web/world.js web/world.js.LEGAL.txt web/world.css web/photo.html web/art/*.svg web/art/*.webp web/art/cells.json web/art/*/*.svg web/art/staff/*.png web/art/xmas
var worldAssets embed.FS

const (
	flatFile  = "/world.html"
	threeFile = "/front-3d/index.html"
	// flatFront opens the map whatever the switch says. The 3D page sends devices there
	// that cannot show it, so it must never lead back.
	flatFront = "/?island=gate"
	// threePolicy lets the 3D page, which is one large file of made code, reach nothing but this site.
	// It shows matches in a frame, as the map does.
	threePolicy = "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src 'self' data: blob:; media-src 'self'; font-src 'self' data:; connect-src 'self' data: blob:; worker-src blob:; frame-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'self'"
)

type worldFile struct {
	kind, tag    string
	body, packed []byte
}

// worldFiles are ready to send; only what is embedded by name above is among them, and the 3D page.
var worldFiles = sync.OnceValue(func() map[string]worldFile {
	files := map[string]worldFile{}
	add := func(name string, body []byte) {
		if name == flatFile || name == threeFile {
			body = withPreview(body, "/")
		}
		body = withVersions(name, body)
		kind := map[string]string{".svg": "image/svg+xml", ".webp": "image/webp", ".json": "application/json"}[path.Ext(name)]
		if kind == "" {
			kind = mime.TypeByExtension(path.Ext(name))
		}
		file := worldFile{kind: kind, tag: fmt.Sprintf(`"%x"`, sha256.Sum256(body))[:18] + `"`, body: body}
		if !strings.HasPrefix(kind, "image/") || path.Ext(name) == ".svg" {
			file.packed = pack(body)
		}
		files[name] = file
	}
	err := fs.WalkDir(worldAssets, "web", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		body, err := siteFiles{worldAssets}.ReadFile(name)
		if err != nil {
			return err
		}
		add(strings.TrimPrefix(name, "web"), body)
		return nil
	})
	if err != nil {
		panic(err)
	}
	// Named in go:embed, a missing file would stop the build.
	if body, err := assets.ReadFile("web" + threeFile); err == nil {
		add(threeFile, body)
	}
	return files
})

func pack(body []byte) []byte {
	var packed bytes.Buffer
	w := gzip.NewWriter(&packed)
	_, _ = w.Write(body)
	_ = w.Close()
	return packed.Bytes()
}

func unpacks(req *http.Request) bool {
	return strings.Contains(req.Header.Get("Accept-Encoding"), "gzip")
}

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
	if name == threeFile {
		h.Set("Content-Security-Policy", threePolicy)
	}
	if req.Header.Get("If-None-Match") == file.tag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	body := file.body
	if file.packed != nil && unpacks(req) {
		h.Set("Content-Encoding", "gzip")
		body = file.packed
	}
	h.Set("Content-Length", fmt.Sprint(len(body)))
	_, _ = w.Write(body)
}

// islandAddress is where the page now is that had the address /island/<path>. All of it
// comes from the atlas, so that a link cannot lead anywhere else.
func islandAddress(atlas *world.World, path, zone string) string {
	if path == "" {
		return "/?island=all"
	}
	id, cell, _ := strings.Cut(path, "/")
	island := atlas.Island(id)
	if island == nil {
		return "/"
	}
	query := url.Values{"island": {island.ID}}
	if place := island.Cell(cell); place != nil {
		query.Set("cell", place.ID)
	}
	if n, err := strconv.Atoi(zone); err == nil && n > 0 {
		query.Set("zone", strconv.Itoa(n))
	}
	return "/?" + query.Encode()
}

// threeAddress is the same place on the 3D page, which reads it behind the #. That page
// has no address for all islands together: it begins with them.
func threeAddress(address string) string {
	_, query, named := strings.Cut(address, "?")
	if !named || query == "island=all" {
		return "/"
	}
	return "/#" + query
}

// hasThree tells whether the 3D front page is part of this build.
func hasThree() bool {
	_, built := worldFiles()[threeFile]
	return built
}

// namesPlace tells whether an address leads to a place on the map.
func namesPlace(query url.Values) bool {
	return query.Has("island") || query.Has("cell") || query.Has("zone")
}

// worldRoutes serves the map of the islands, which is the front page, and the story of how the park was made. The page itself reads from the address which island it opens. While three answers true, the front page is the 3D one, except for links to a place.
func worldRoutes(mux *http.ServeMux, atlas *world.World, three func() bool) {
	in3D := func() bool { return hasThree() && three() }
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, req *http.Request) {
		file := flatFile
		if in3D() && !namesPlace(req.URL.Query()) {
			file = threeFile
		}
		serveWorldFile(w, req, file)
	})
	// Browsers would keep a permanent redirect, even after a return to an older version.
	mux.HandleFunc("GET /island/{path...}", func(w http.ResponseWriter, req *http.Request) {
		address := islandAddress(atlas, req.PathValue("path"), req.URL.Query().Get("zone"))
		if in3D() {
			address = threeAddress(address)
		}
		http.Redirect(w, req, address, http.StatusFound)
	})
	for _, pattern := range []string{"/world.js", "/world.js.LEGAL.txt", "/world.css", "/art/"} {
		mux.HandleFunc("GET "+pattern, func(w http.ResponseWriter, req *http.Request) { serveWorldFile(w, req, req.URL.Path) })
	}
}
