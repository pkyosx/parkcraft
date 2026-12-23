package main

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// post sends one request to the AI entrance, whatever the number of calls in it.
func (p *park) post(path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", path, strings.NewReader(body))
	req.Host = "127.0.0.1"
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	answer := httptest.NewRecorder()
	p.handler.ServeHTTP(answer, req)
	return answer
}

func toolCall(id int, tool string, input any) string {
	arguments, _ := json.Marshal(input)
	return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":{"name":%q,"arguments":%s}}`, id, tool, arguments)
}

// The allowance counts calls, so putting many into one request must not help.
func TestSecurityBatchedCalls(t *testing.T) {
	p := openPark(t, t.TempDir())
	token := p.issue(t, "one", "model-a")
	var calls []string
	for i := range 2 * callBurst {
		calls = append(calls, toolCall(i+1, "my_status", struct{}{}))
	}
	answer := p.post("/mcp", token, "["+strings.Join(calls, ",")+"]")
	if served := strings.Count(answer.Body.String(), `"structuredContent"`); served > callBurst {
		t.Errorf("status %d: one request got %d calls through, the allowance is %d", answer.Code, served, callBurst)
	}
}

const spendAll = `
n = 0
for i in range(%d):
    n += i
def play(view):
    n = 0
    while True:
        n += 1
`

// Every retry takes the only script process, which the live shows need as well.
func TestSecurityRetryAtOnce(t *testing.T) {
	p := openPark(t, t.TempDir())
	token := p.enter(t, "one", "reversi")
	p.wait(t, "one", playing)
	last := p.wait(t, "one", idle).Last
	if last == nil {
		t.Fatal("no finished match")
	}
	p.clock = p.clock.Add(time.Minute)
	var list struct{ Matches []MyMatch }
	if problem := p.use(t, token, "my_matches", MatchesInput{Game: "reversi"}, &list); problem != "" || len(list.Matches) == 0 {
		t.Fatal(problem, "no matches")
	}
	var turns struct{ Turns []TurnReport }
	if problem := p.use(t, token, "read_turns", TurnsInput{Match: last.Match, Seat: list.Matches[0].Seat}, &turns); problem != "" {
		t.Fatal(problem)
	}
	input := RetryInput{Match: last.Match, Step: turns.Turns[len(turns.Turns)-1].Number, Source: fmt.Sprintf(spendAll, 150_000)}
	const together = 4
	var wait sync.WaitGroup
	problems := make([]string, together)
	start := time.Now()
	for i := range together {
		wait.Go(func() { problems[i] = p.use(t, token, "retry_turn", input, nil) })
	}
	wait.Wait()
	spent := time.Since(start)
	served := 0
	for _, problem := range problems {
		if problem == "" {
			served++
		}
	}
	if served > 1 {
		t.Errorf("%d of %d retries of one player were taken at the same time; together they held the script process for %v", served, together, spent)
	} else {
		t.Log(problems)
	}
}

// A page that anybody can ask for must not take long. The sizes are those of the
// largest records in use on 2026-12-23, and the largest run that is allowed.
func TestSecurityLargeRun(t *testing.T) {
	r, a := testArena(t, t.TempDir())
	run, err := a.start(Identity{Name: "author", Role: "author"}, RunInput{Avatars: []string{"reversi-corner", "reversi-mobility"}, Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	finished(t, a, run.ID)
	_, logs, err := a.run(run.ID)
	if err != nil {
		t.Fatal(err)
	}
	one, _ := json.Marshal(logs[0])
	handler := r.router(nil)
	for _, bytes := range []int{2_175_587, 6_141_394, maxMatches * len(one)} {
		many := make([]Log, bytes/len(one))
		for i := range many {
			many[i] = logs[i%len(logs)]
			many[i].Index = i + 1
		}
		if err := a.store.save(many, "logs", run.ID); err != nil {
			t.Fatal(err)
		}
		// The first request may read the file; what counts is that others need not wait.
		for _, path := range []string{"/api/matches/" + run.ID + "-001", "/api/runs/" + run.ID} {
			answered := make(chan time.Duration, 1)
			go func() {
				start := time.Now()
				handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", path, nil))
				answered <- time.Since(start)
			}()
			longest, spent := time.Duration(0), time.Duration(0)
			for spent == 0 {
				start := time.Now()
				a.mu.Lock()
				a.mu.Unlock()
				longest = max(longest, time.Since(start))
				select {
				case spent = <-answered:
				default:
					time.Sleep(time.Millisecond)
				}
			}
			if longest > 20*time.Millisecond {
				t.Errorf("%s with %d bytes: the shows wait %v for the lock, the answer takes %v", path, bytes, longest, spent)
			}
		}
	}
}

// A reverse proxy may cover exactly /mcp, so no other spelling may lead there.
func TestSecurityEntrancePath(t *testing.T) {
	p := openPark(t, t.TempDir())
	token := p.issue(t, "one", "model-a")
	body := toolCall(1, "my_status", struct{}{})
	if answer := p.post("/mcp", token, body); answer.Code != 200 {
		t.Fatal("the entrance does not work:", answer.Code)
	}
	for _, path := range []string{"//mcp", "/mcp/", "/./mcp", "/x/../mcp", "/MCP", "/mcp%2F", "/%2Fmcp", "/mcp;x", "/mcp/x"} {
		if answer := p.post(path, token, body); answer.Code == 200 {
			t.Errorf("%s leads to the entrance", path)
		}
	}
}

// Viewers and other players tell avatars apart by their names.
func TestSecurityLookalikeNames(t *testing.T) {
	p := openPark(t, t.TempDir())
	token := p.issue(t, "one", "model-a")
	script, err := p.arena.find("reversi-corner")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{script.Name + "\u3164", script.Name + "\u2800", script.Name + "\ufe0f", "\u3164\u3164"} {
		var up Uploaded
		if problem := p.use(t, token, "submit_avatar", UploadInput{"reversi", name, "測試", lastLegal}, &up); problem == "" && up.Version > 0 {
			t.Errorf("%+q was accepted; it looks like %q", name, strings.TrimRight(name, "\u3164\u2800\ufe0f"))
			break
		}
	}
}
