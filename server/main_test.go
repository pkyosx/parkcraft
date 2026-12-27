package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// logged collects the server log, which names every call that failed unexpectedly.
func logged(t *testing.T) *bytes.Buffer {
	t.Helper()
	var out bytes.Buffer
	log.SetOutput(&out)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	return &out
}

func rpc(t *testing.T, handler http.Handler, token, tool, arguments string) string {
	t.Helper()
	body := fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":%q,"arguments":%s}}`, tool, arguments)
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(body))
	for name, value := range map[string]string{"Authorization": "Bearer " + token, "Content-Type": "application/json", "Accept": "application/json, text/event-stream"} {
		req.Header.Set(name, value)
	}
	answer := httptest.NewRecorder()
	handler.ServeHTTP(answer, req)
	data, err := io.ReadAll(answer.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestAddTool(t *testing.T) {
	out := logged(t)
	r, _, id := seatedHearts(t)
	server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	addTool(server, "faulty", "Fails halfway through a change.", func(_ struct{}) (any, error) {
		return r.heartsAction("one", id, func(table *heartsTable, seat int, _ time.Time) error {
			if err := table.pass(seat, table.hand.Cards(seat)[:3], false, r.now()); err != nil {
				return err
			}
			panic("halfway")
		})
	})
	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
	before, _ := json.Marshal(heartsView(t, r, "one", id))
	for range 2 {
		if answer := rpc(t, handler, "", "faulty", "{}"); !strings.Contains(answer, `"isError":true`) || strings.Contains(answer, "halfway") {
			t.Fatal(answer)
		}
	}
	if after, _ := json.Marshal(heartsView(t, r, "one", id)); !bytes.Equal(before, after) {
		t.Fatalf("the table kept half a change:\n%s\n%s", before, after)
	}
	if !strings.Contains(out.String(), "tool faulty failed: halfway") {
		t.Fatalf("log: %s", out)
	}
}

func TestResortProtect(t *testing.T) {
	for _, game := range []string{"lighthouse", "reversi", "hearts", "ninetynine", "armies"} {
		r := newResort()
		view, err := r.open("p1", game)
		if err != nil {
			t.Fatal(err)
		}
		data, _ := json.Marshal(view)
		var opened struct{ Match struct{ ID string } }
		_ = json.Unmarshal(data, &opened)
		id := opened.Match.ID
		for seat := 2; seat <= seatsOf(r.games[game]); seat++ {
			if _, err := r.join(fmt.Sprintf("p%d", seat), id); err != nil {
				t.Fatal(err)
			}
		}
		rng := generator("1", game)
		table := r.matches[id].(contested)
		state := func() string {
			views := []any{table.replay()}
			for seat := 1; seat <= seatsOf(r.games[game]); seat++ {
				views = append(views, table.specView(seat), table.view(fmt.Sprintf("p%d", seat)))
			}
			data, _ := json.Marshal(views)
			return string(data)
		}
		for step := 0; table.turnOf() > 0; step++ {
			seat, before := table.turnOf(), state()
			action := table.random(seat, rng)
			func() {
				defer func() { _ = recover() }()
				defer r.protect(id)()
				if err := table.act(seat, action, Turn{}, r.now()); err != nil {
					t.Error(err)
				}
				panic("late")
			}()
			if state() != before {
				t.Fatalf("%s step %d was not undone", game, step)
			}
			if err := table.act(seat, action, Turn{}, r.now()); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestAsset(t *testing.T) {
	get := func(file, tag string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/"+strings.TrimSuffix(file, "index.html"), nil)
		req.Header.Set("If-None-Match", tag)
		answer := httptest.NewRecorder()
		asset(file)(answer, req)
		return answer
	}
	for _, file := range []string{"index.html", "show.js", "show.css"} {
		first := get(file, "")
		tag := first.Header().Get("ETag")
		if again := get(file, tag); first.Code != 200 || first.Body.Len() == 0 || tag == "" || again.Code != 304 || again.Body.Len() != 0 {
			t.Error(file, first.Code, first.Body.Len(), tag, again.Code, again.Body.Len())
		}
		if other := get(file, `"another"`); other.Code != 200 || other.Body.Len() != first.Body.Len() {
			t.Error(file, "after a change:", other.Code, other.Body.Len())
		}
	}

	ask := func(method, file string, header ...string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "/"+strings.TrimSuffix(file, "index.html"), nil)
		for n := 0; n < len(header); n += 2 {
			req.Header.Set(header[n], header[n+1])
		}
		answer := httptest.NewRecorder()
		asset(file)(answer, req)
		return answer
	}
	for _, file := range []string{"index.html", "show.js", "grid.js", "show.css", "privacy.html"} {
		plain, packed := ask("GET", file), ask("GET", file, "Accept-Encoding", "gzip, br")
		size := packed.Body.Len()
		if packed.Header().Get("Content-Encoding") != "gzip" || packed.Header().Get("Content-Length") != strconv.Itoa(size) || size >= plain.Body.Len() {
			t.Error(file, "is not packed", packed.Header(), size)
		}
		reader, err := gzip.NewReader(packed.Body)
		if err != nil {
			t.Fatal(file, err)
		}
		if body, err := io.ReadAll(reader); err != nil || string(body) != plain.Body.String() {
			t.Error(file, "is another one when packed", err)
		}
		for _, header := range []string{"ETag", "Content-Type", "Cache-Control", "Vary"} {
			if one := plain.Header().Get(header); one == "" || one != packed.Header().Get(header) {
				t.Error(file, header, "changes when packed", plain.Header(), packed.Header())
			}
		}
		if plain.Header().Get("Content-Encoding") != "" {
			t.Error(file, "is packed for somebody who did not ask")
		}
		if again := ask("GET", file, "Accept-Encoding", "gzip", "If-None-Match", plain.Header().Get("ETag")); again.Code != 304 || again.Body.Len() != 0 || again.Header().Get("Content-Encoding") != "" {
			t.Error(file, "is sent again", again.Code, again.Header())
		}
		if part := ask("GET", file, "Accept-Encoding", "gzip", "Range", "bytes=0-9"); part.Code != 206 || part.Body.String() != plain.Body.String()[:10] {
			t.Error(file, "in parts:", part.Code, part.Header())
		}
	}
	if font := ask("GET", "octo-sans.woff2", "Accept-Encoding", "gzip"); font.Code != 200 || font.Header().Get("Content-Encoding") != "" {
		t.Error("the font is packed twice", font.Header())
	}
}

func TestAssets(t *testing.T) {
	files, err := assets.ReadDir("web")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		if kind := path.Ext(file.Name()); !file.IsDir() && !slices.Contains([]string{".html", ".js", ".css", ".webp", ".jpg", ".woff2", ".txt"}, kind) {
			t.Errorf("web/%s would be public", file.Name())
		}
	}
}

func TestResortRouter(t *testing.T) {
	out := logged(t)
	r, a := testArena(t, t.TempDir())
	handler := r.router([]Identity{{"boss", "author", "token-author"}, {"one", "player", "token-one"}, {"two", "player", "token-two"}})
	for path, want := range map[string]int{"/": 200, "/watch": 200, "/court": 200, "/court.css": 200, "/court.js": 200, "/show.js": 200, "/art/park-tall-day.webp": 200, "/art/park-tall-dusk-xmas.webp": 200, "/art/park-wide-night-xmas-small.webp": 200, "/pano-phone-day.webp": 404, "/web/show.js": 404, "/places/": 404, "/places/gate/plaza-day.webp": 404, "/places/ninetynine/pier-day.webp": 404, "/web/places/gate/plaza-day.webp": 404, "/art/places/gate/plaza-day.webp": 404, "/art/gate/plaza-day.webp": 404, "/holiday/..%2F..%2Fplaces%2Fgate%2Fplaza-day.webp": 404, "/gate/plaza-day.webp": 404, "/main.go": 404, "/admin/admin.js": 404} {
		answer := httptest.NewRecorder()
		handler.ServeHTTP(answer, httptest.NewRequest("GET", path, nil))
		if answer.Code != want {
			t.Errorf("%s answered %d, not %d", path, answer.Code, want)
		}
	}
	for path, script := range map[string]string{flatFront: "/world.js", "/reversi": "/show.js", "/recap": "/show.js"} {
		answer := httptest.NewRecorder()
		handler.ServeHTTP(answer, httptest.NewRequest("GET", path, nil))
		if !strings.Contains(answer.Body.String(), `src="`+script+`?v=`) {
			t.Errorf("%s does not open %s", path, script)
		}
	}
	started, err := a.start(operator, RunInput{Avatars: []string{"reversi-corner", "reversi-random"}, Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	finished(t, a, started.ID)
	opened, err := r.open("one", "reversi")
	if err != nil {
		t.Fatal(err)
	}
	board := opened.(View).Match.ID
	if _, err := r.join("two", board); err != nil {
		t.Fatal(err)
	}
	waiting, _ := r.open("one", "hearts")
	table := waiting.(HeartsView).Match.ID
	inputs := []string{`{}`, `null`, `[]`, `{"match":""}`, `{"run":"r"}`, `{"run":"r99999999999999999999"}`, `{"avatar":"@"}`, `{"avatar":"reversi-corner@-1"}`, `{"game":"nope"}`,
		`{"avatars":[],"rounds":1}`, `{"avatars":null,"rounds":-1}`, `{"avatars":["@","@1"],"rounds":1}`, `{"avatars":["reversi-corner","reversi-random"],"rounds":9223372036854775807}`,
		`{"base":"reversi-corner","candidate":"hearts-random","opponents":null,"rounds":1}`, `{"base":"reversi-corner@1","candidate":"reversi-corner@1","opponents":[],"rounds":1}`,
		`{"id":"x1","rules":{},"spec":{}}`, `{"id":"x1","rules":{},"spec":null}`, `{"game":"reversi","first":{"name":"a","prefer":["score"]},"second":{"name":"b","prefer":[]}}`}
	for _, match := range []string{board, table, "r1-001", "r1-000", "r1-99999999999999999999"} {
		for _, rest := range []string{``, `,"turn":-1,"piece":"B","to":{"x":4,"y":3}`, `,"turn":1,"piece":"B","to":{"x":4,"y":3}`, `,"turn":1,"piece":"","to":{"x":4,"y":3}`, `,"turn":1,"piece":"black","to":{"x":-9,"y":99}`,
			`,"turn":1,"piece":"black","to":{"x":9223372036854775807,"y":0}`, `,"cards":null`, `,"cards":["","QS","ZZZ"]`, `,"turn":1,"card":""`, `,"turn":0,"card":"2C"`,
			`,"turn":1,"action":null`, `,"turn":1,"action":{}`, `,"turn":1,"action":{"type":"place","x":1e300,"y":"a"}`, `,"turn":1,"action":{"type":["pass"],"cards":{"a":1}}`, `,"turn":1,"action":{"type":"place","x":4.5,"y":3}`,
			`,"seat":0`, `,"seat":-1,"step":1`, `,"seat":1,"step":-1`, `,"seat":1,"step":99999`, `,"seat":1,"step":1`, `,"step":-1,"avatar":"reversi-corner"`, `,"step":7,"avatar":"@"`} {
			inputs = append(inputs, `{"match":"`+match+`"`+rest+`}`)
		}
	}
	for _, token := range []string{"token-author", "token-one"} {
		for _, tool := range toolNames(t, handler, token) {
			for _, input := range inputs {
				if answer := rpc(t, handler, token, tool, input); !strings.Contains(answer, `"jsonrpc"`) {
					t.Fatalf("%s %s: %s", tool, input, answer)
				}
			}
		}
	}
	if strings.Contains(out.String(), "failed:") {
		t.Fatalf("a call failed unexpectedly: %.3000s", out)
	}
	if _, err := r.view("one", board); err != nil {
		t.Fatal(err)
	}
}

func toolNames(t *testing.T, handler http.Handler, token string) []string {
	t.Helper()
	server := httptest.NewServer(handler)
	defer server.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(context.Background(), &mcp.StreamableClientTransport{
		Endpoint: server.URL + "/mcp", HTTPClient: &http.Client{Transport: bearer(token)},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	list, err := session.ListTools(context.Background(), nil)
	if err != nil || len(list.Tools) == 0 {
		t.Fatalf("%+v %v", list, err)
	}
	names := []string{}
	for _, tool := range list.Tools {
		names = append(names, tool.Name)
	}
	return names
}

func TestResortRetire(t *testing.T) {
	p := openPark(t, t.TempDir())
	garden := starter()
	garden.Title = "花徑"
	if _, err := p.publish("author", "garden", garden, renamed(t, "garden")); err != nil {
		t.Fatal(err)
	}
	old := `{"id":"OLDTABLE","game":"lighthouse","version":1,"position":{"result":"score"},"events":[{}]}`
	if err := os.MkdirAll(filepath.Join(p.dir, "matches"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.dir, "matches", "OLDTABLE.json"), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"keeper-one", "keeper-two"} {
		if err := p.arena.adopt("# id: " + id + "\n# name: " + id + "\n# game: lighthouse\n" + lastLegal); err != nil {
			t.Fatal(err)
		}
	}
	run, err := p.arena.start(operator, RunInput{Avatars: []string{"keeper-one", "keeper-two"}, Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	finished(t, p.arena, run.ID)
	retiredRun := run.ID
	stored := func() map[string]string {
		found := map[string]string{}
		_ = filepath.WalkDir(p.dir, func(path string, entry os.DirEntry, _ error) error {
			if !entry.IsDir() {
				data, _ := os.ReadFile(path)
				found[path] = string(data)
			}
			return nil
		})
		return found
	}
	before := stored()

	p.retired = []string{"lighthouse", "garden"}
	token := p.issue(t, "opus-1", "model-a")
	for range 2 {
		p.start(t)
		p.arena.scan()
		for path, want := range map[string]int{
			"/api/lobby": 200, "/api/entrants": 200, "/api/avatars": 200, "/api/specs": 200, "/api/runs": 200, "/api/ranking/reversi": 200,
			"/api/ranking/lighthouse": 404, "/api/specs/lighthouse": 404, "/api/specs/garden": 404, "/api/matches/OLDTABLE": 404,
			"/api/matches/" + matchID(retiredRun, 1): 404, "/api/runs/" + retiredRun: 404,
		} {
			answer := httptest.NewRecorder()
			p.handler.ServeHTTP(answer, httptest.NewRequest("GET", path, nil))
			body := answer.Body.String()
			if answer.Code != want || strings.Contains(body, "lighthouse") || strings.Contains(body, "garden") || strings.Contains(body, "board-") || strings.Contains(body, "keeper-") {
				t.Errorf("%s: %d %.200s", path, answer.Code, body)
			}
		}
		var listed Listing
		if problem := p.use(t, token, "list_games", struct{}{}, &listed); problem != "" || len(listed.Games) != len(newResort().games)-1 {
			t.Error(problem, len(listed.Games), "games")
		}
		for tool, input := range map[string]any{
			"try_avatar": TrialInput{"lighthouse", lastLegal}, "submit_avatar": UploadInput{"lighthouse", "燈塔派", "測試", lastLegal},
			"read_spec": GameInput{"lighthouse"}, "read_ranking": GameInput{"lighthouse"},
		} {
			if problem := p.use(t, token, tool, input, nil); problem == "" {
				t.Errorf("%s still works", tool)
			}
		}
		if problem := p.use(t, "token-one", "open_match", GameInput{"lighthouse"}, nil); problem == "" {
			t.Error("a table was opened")
		}
		for _, id := range p.retired {
			if _, err := p.publish("author", id, garden, renamed(t, id)); err == nil {
				t.Errorf("%s was published again", id)
			}
		}
	}
	after := stored()
	for path, data := range before {
		if after[path] != data {
			t.Error("changed:", path)
		}
	}
	next, err := p.arena.start(operator, RunInput{Avatars: []string{"reversi-corner", "reversi-mobility"}, Rounds: 1})
	if err != nil || next.ID != fmt.Sprintf("r%d", p.arena.lastRun) || next.ID == retiredRun {
		t.Error("the next run is", next.ID, "after", retiredRun, err)
	}
	finished(t, p.arena, next.ID)

	for _, avatar := range p.avatars() {
		if strings.HasPrefix(avatar.ID, "board-") || strings.HasPrefix(avatar.ID, "keeper-") {
			t.Error("the console counts", avatar.ID)
		}
	}

	p.retired = nil
	p.start(t)
	if _, err := p.replay(matchID(retiredRun, 1)); err != nil {
		t.Error("the records are lost:", err)
	}
}
