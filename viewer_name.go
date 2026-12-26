package main

import (
	"encoding/json"
	"errors"
	"net/http"
)

const (
	viewerNameSwitch = "viewer_names"
	// mostNames leaves room for viewers without a name. A school shares one source.
	mostNames       = 4000
	namesFromSource = 60
)

var (
	errNameUnfit = errors.New("a name must have 1 to 20 characters")
	errNamesFull = errors.New("too many viewers have a name already")

	renamePace  = Pace{Rate: 10. / 3600, Burst: 5}
	renamerPace = Pace{Rate: 60. / 3600, Burst: 60}
)

// keyOfName is the same for names that look alike. A name of signs alone, such as
// emoji, counts as it is.
func keyOfName(name string) string {
	if plain := plainName(name); plain != "" || name == "" {
		return plain
	}
	return "=" + bare(name)
}

// tryName is fitName with a limit for each source. Names that are refused count too:
// else somebody could find out by trying who is here.
func (v *viewers) tryName(viewer, origin, name string) (string, error) {
	v.mu.Lock()
	now := v.now()
	v.renamers.clear(renamerPace, now)
	wait := v.renamers.wait(origin, 1, renamerPace, now)
	v.mu.Unlock()
	if wait > 0 {
		return "", slowDown{wait}
	}
	name, err := v.fitName(viewer, name)
	if errors.Is(err, errNameRefused) {
		v.countName(origin)
	}
	return name, err
}

func (v *viewers) countName(origin string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.renamers.take(origin, 1, renamerPace, v.now())
}

// fitName answers the name as it will be shown. The caller must not hold the lock.
func (v *viewers) fitName(viewer, name string) (string, error) {
	name, err := fitLine("the name", name, 1, nickLimit)
	if err != nil || displayable("the name", name, 1, nickLimit) != nil {
		return "", errNameUnfit
	}
	if official(name) || v.taken(name) {
		return "", errNameRefused
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	return name, v.sameName(viewer, name)
}

// sameName is asked with the lock held.
func (v *viewers) sameName(viewer, name string) error {
	if v.wasRemoved(name) {
		return errNameRefused
	}
	key := keyOfName(name)
	for id, other := range v.known {
		if id != viewer && other.key == key {
			return errNameRefused
		}
	}
	return nil
}

// rename gives a viewer who has entered a name, and answers it as it will be shown.
func (v *viewers) rename(viewer, origin, name string) (string, error) {
	if name == v.nameOf(viewer) && name != "" {
		return name, nil
	}
	name, err := v.tryName(viewer, origin, name)
	if err != nil {
		return "", err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	known := v.known[viewer]
	if known == nil {
		return "", errTooMany
	}
	if err := v.sameName(viewer, name); err != nil {
		return "", err
	}
	if known.Name == "" {
		if err := v.roomForName(known); err != nil {
			return "", err
		}
	}
	now := v.now()
	v.renames.clear(renamePace, now)
	v.renamers.clear(renamerPace, now)
	if wait := max(v.renames.wait(viewer, 1, renamePace, now), v.renamers.wait(origin, 1, renamerPace, now)); wait > 0 {
		return "", slowDown{wait}
	}
	v.renames.take(viewer, 1, renamePace, now)
	v.renamers.take(origin, 1, renamerPace, now)
	known.Name, known.key, known.Removed, v.dirty = name, keyOfName(name), false, true
	return name, nil
}

func (v *viewers) roomForName(viewer *Viewer) error {
	all, near := 0, 0
	for _, other := range v.known {
		if other.Name == "" {
			continue
		}
		all++
		if other.source() == viewer.source() {
			near++
		}
	}
	if all >= mostNames || near >= namesFromSource {
		return errNamesFull
	}
	return nil
}

// source is where a viewer took part from last.
func (v *Viewer) source() string {
	if len(v.Visits) == 0 {
		return ""
	}
	return v.Visits[len(v.Visits)-1].Source
}

// unname takes back a name that did not pass, unless the viewer has another by now.
func (v *viewers) unname(viewer, name string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if known := v.known[viewer]; known != nil && name != "" && known.Name == name {
		known.Name, known.key, v.dirty = "", "", true
	}
}

func (v *viewers) nameOf(viewer string) string {
	v.mu.Lock()
	defer v.mu.Unlock()
	if known := v.known[viewer]; known != nil {
		return known.Name
	}
	return ""
}

// greet answers the name of somebody who comes back, and counts their days anew. It
// takes no address: only looking at a page must not leave one.
func (v *viewers) greet(w http.ResponseWriter, req *http.Request) (name string, removed bool) {
	cookie, err := cookieOf(req)
	if err != nil {
		return "", false
	}
	viewer := viewerOf(req)
	v.mu.Lock()
	known := v.known[viewer]
	if known == nil || known.Name == "" {
		defer v.mu.Unlock()
		return "", known != nil && known.Removed
	}
	name = known.Name
	known.Last, v.dirty = v.now().UTC(), true
	v.mu.Unlock()
	setViewerCookie(w, req, cookie.Value, v.life(viewer))
	return name, false
}

func (v *viewers) nameRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/viewer", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		name, removed := v.greet(w, req)
		writeJSON(w, http.StatusOK, map[string]any{"open": v.naming(), "name": name, "removed": removed, "limit": nickLimit})
	})
	mux.Handle("POST /api/viewer/name", fromViewer(512, func(w http.ResponseWriter, req *http.Request, body []byte) {
		w.Header().Set("Cache-Control", "no-store")
		var input struct{ Name string }
		name := ""
		origin, _, err := originOf(req)
		// Everything that needs no address comes before enter, which keeps it.
		switch {
		case err != nil:
		case json.Unmarshal(body, &input) != nil:
			err = errNameUnfit
		case !v.naming():
			err = errOff
		default:
			name, err = v.tryName(viewerOf(req), origin, input.Name)
		}
		if err == nil && crude(name) {
			v.countName(origin)
			err = errNameRefused
		}
		viewer := ""
		if err == nil {
			viewer, err = v.enter(w, req)
		}
		if err == nil {
			name, err = v.rename(viewer, origin, name)
		}
		if err != nil {
			refuseViewer(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"name": name})
	}))
}
