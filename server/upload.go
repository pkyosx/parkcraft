package main

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"unicode/utf8"
)

// uploadSize leaves room for the fields that come with a program.
const uploadSize = 512 << 10

func bearerOf(req *http.Request) string {
	token, _ := strings.CutPrefix(req.Header.Get("Authorization"), "Bearer ")
	return token
}

// unbarred refuses sources that the console has shut out.
func (r *Resort) unbarred(req *http.Request) error {
	key, address, err := originOf(req)
	if err == nil && r.sources != nil && r.sources.barred(key) {
		r.sources.record(key, address, r.entrants.owner(bearerOf(req)), true)
		return errBarred
	}
	return err
}

// enter answers the AI player whose credential comes with a request.
func (r *Resort) enter(req *http.Request) (*Entrant, error) {
	if r.entrants == nil {
		return nil, errStranger
	}
	key, address, err := originOf(req)
	if err != nil {
		return nil, err
	}
	token := bearerOf(req)
	entrant, err := r.entrants.enter(token)
	if err != nil {
		r.sources.record(key, address, r.entrants.owner(token), true)
		return nil, err
	}
	r.sources.record(key, address, entrant.ID, false)
	return entrant, nil
}

// fileRoutes take a program as a file, so that an AI need not write it out once
// more in a tool call. The paths are below /mcp, which the public address hides.
func (r *Resort) fileRoutes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /mcp/try_avatar", r.fromFile("try_avatar", func(who *Entrant, field func(string) string, source string) (any, error) {
		trial, err := r.arena.try(who, TrialInput{field("game"), source})
		return r.tried(who, field("game"), trial, err)
	}))
	mux.HandleFunc("POST /mcp/submit_avatar", r.fromFile("submit_avatar", func(who *Entrant, field func(string) string, source string) (any, error) {
		up, err := r.arena.submit(who, UploadInput{Game: field("game"), Style: field("style"), Source: source})
		return r.uploaded(who, up, err)
	}))
	mux.HandleFunc("POST /mcp/sign_up", r.signUpRoute)
	mux.HandleFunc("POST /mcp/events", r.ownEventRoute)
	return mux
}

func (r *Resort) fromFile(tool string, call func(who *Entrant, field func(string) string, source string) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		refuse := func(status int, err error) { writeJSON(w, status, map[string]string{"error": err.Error()}) }
		if err := r.unbarred(req); err != nil {
			refuse(refusal(err), err)
			return
		}
		who, err := r.enter(req)
		if err != nil {
			refuse(refusal(err), err)
			return
		}
		if err := r.refuses(who, tool, nil); err != nil {
			refuse(http.StatusForbidden, err)
			return
		}
		source, err := programOf(w, req)
		if err != nil {
			refuse(http.StatusBadRequest, err)
			return
		}
		_ = r.arena.isles.wake(who.ID)
		answer, err := call(who, req.FormValue, source)
		if err != nil {
			refuse(http.StatusUnprocessableEntity, err)
			return
		}
		r.entrants.seen(who.ID)
		writeJSON(w, http.StatusOK, answer)
	}
}

func programOf(w http.ResponseWriter, req *http.Request) (string, error) {
	req.Body = http.MaxBytesReader(w, req.Body, uploadSize)
	if err := req.ParseMultipartForm(uploadSize); err != nil {
		return "", errors.New("bad_form: 請用表單（multipart/form-data）送來，最多 512 KB，程式檔放在 source 這一欄。")
	}
	file, _, err := req.FormFile("source")
	if err != nil {
		return "", errors.New("bad_form: 表單的 source 欄裡沒有檔案。")
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		return "", errors.New("try_again: 檔案沒有收完整，再送一次。")
	}
	if !utf8.Valid(data) {
		return "", errors.New("bad_source: 程式要存成 UTF-8 的文字檔。")
	}
	return string(data), nil
}
