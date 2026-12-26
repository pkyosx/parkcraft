package main

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
)

// All players share one tool server. Nothing that a player sends may make it act
// or read as another one, and a travel note is for its writer alone.
func TestSecurityIslesOthers(t *testing.T) {
	const secret = "NOTE-OF-ONE"
	p := openPark(t, t.TempDir())
	one, two := p.issue(t, "one", "model-a"), p.issue(t, "two", "model-b")
	for id, token := range map[string]string{"one": one, "two": two} {
		if problem := p.use(t, token, "look", struct{}{}, nil); problem != "" {
			t.Fatal(id, problem)
		}
		p.put(id, Spot{"lighthouse", 1, "hammock"})
	}
	if problem := p.use(t, one, "leave", LeaveInput{Note: secret}, nil); problem != "" {
		t.Fatal(problem)
	}

	for n, input := range []string{`{}`, `{"id":"one"}`, `{"who":"one"}`, `{"ID":"one"}`, `{"_meta":{"id":"one"}}`} {
		for _, tool := range []string{"look", "see_map", "my_status", "leave"} {
			p.pass(t, callBurst)
			body := fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":{"name":%q,"arguments":%s}}`, n+1, tool, input)
			req := httptest.NewRequest("POST", "/mcp?id=one", strings.NewReader(body))
			req.Host = "127.0.0.1"
			for name, value := range map[string]string{
				"Authorization": "Bearer " + two, "Content-Type": "application/json", "Accept": "application/json, text/event-stream",
				"Mcp-Session-Id": "one", "X-Entrant": "one",
			} {
				req.Header.Set(name, value)
			}
			answer := httptest.NewRecorder()
			if p.handler.ServeHTTP(answer, req); strings.Contains(answer.Body.String(), secret) {
				t.Errorf("%s %s hands over the note of another player", tool, input)
			}
		}
	}
	for _, path := range []string{"/api/islands", "/api/atlas", "/api/staff", "/api/court/hearings", "/api/islands/lighthouse", "/api/islands/lighthouse/1", "/api/residents/one", "/api/entrants", "/api/live"} {
		answer := httptest.NewRecorder()
		p.handler.ServeHTTP(answer, httptest.NewRequest("GET", path, nil))
		if answer.Code != 200 || strings.Contains(answer.Body.String(), secret) {
			t.Errorf("%s: %d, or it shows a travel note", path, answer.Code)
		}
	}

	// Otherwise none of the above proves anything.
	var found Sight
	if problem := p.use(t, one, "look", struct{}{}, &found); problem != "" || !strings.Contains(found.Hello, secret) {
		data, _ := json.Marshal(found)
		t.Errorf("the writer does not get the note back: %q %s", problem, data)
	}
}
