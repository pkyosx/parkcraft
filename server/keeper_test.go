package main

import (
	"bytes"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func (p *park) keeper(t *testing.T, role string) string {
	t.Helper()
	var issued KeeperIssued
	if problem := p.use(t, "token-author", "issue_keeper", KeeperInput{Role: role}, &issued); problem != "" {
		t.Fatal(problem)
	}
	return issued.Token
}

func (p *park) keeps(path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", "/keeper/"+path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	answer := httptest.NewRecorder()
	p.keeperDesk().ServeHTTP(answer, req)
	return answer
}

func TestKeeperDesk(t *testing.T) {
	p := openPark(t, t.TempDir())
	author, old := p.issue(t, "one", "model-a"), p.keeper(t, "script")
	p.upload(t, author, "reversi", "", lastLegal)
	other, script := p.keeper(t, "check"), p.keeper(t, "script")
	review, verdict := p.keeper(t, "review"), p.keeper(t, "verdict")
	story, chat, quota, scan := p.keeper(t, "story"), p.keeper(t, "chat"), p.keeper(t, "quota"), p.keeper(t, scanRole)
	release, watch := p.keeper(t, releaseRole), p.keeper(t, watchRole)
	hush := p.keeper(t, hushRole)
	for _, path := range []string{"script/next", "script/result", "check/next", "check/result", "check/rest", "story/next", "chat/next", "review/next", "review/result", "verdict/next", "verdict/result", "scan/next", "scan/visit", "scan/result", "scan/rest", "release/next", "release/result", "watch", "usage", "quota"} {
		if answer := p.keeps(path, hush, `{}`); answer.Code != 403 {
			t.Errorf("%s with the credential for an emergency: %d", path, answer.Code)
		}
	}
	for _, token := range []string{scan, script, quota, release, watch} {
		if answer := p.keeps("hush", token, `{}`); answer.Code != 403 {
			t.Error("another credential stops guests from talking:", answer.Code)
		}
	}
	for _, was := range []bool{true, false} {
		if was {
			if err := p.controls.setOpen(guestTalkSwitch, true); err != nil {
				t.Fatal(err)
			}
		}
		answer := p.keeps("hush", hush, "")
		if last := p.arena.resort.journal.list()[0]; answer.Code != 200 || !strings.Contains(answer.Body.String(), fmt.Sprintf(`"was_open":%t`, was)) || p.controls.allows(guestTalkSwitch) || last.Who != "緊急關閉的憑證" || !last.OK {
			t.Error("in an emergency", answer.Code, answer.Body, text(last))
		}
	}
	for _, step := range []struct {
		path, token, body string
		code              int
	}{
		{"script/next", script, `{"wait_ms":0}`, 200}, {"script/next", script, `x`, 400}, {"script/next", old, `{"wait_ms":0}`, 401},
		{"script/next", "", `{}`, 401}, {"script/next", author, `{}`, 401}, {"script/next", "token-author", `{}`, 401}, {"script/next", other, `{}`, 403},
		{"script/result", author, `{}`, 401}, {"script/result", other, `{}`, 403}, {"script/result", script, `{"review":"v1"}`, 409},
		{"script/result", script, `{"review":"v1","extra":1}`, 400}, {"script/result", script, `{"review":"v1"}{}`, 400},
		{"usage", script, `{"calls_24h":1,"tokens_24h":1,"calls_7d":1,"tokens_7d":1}`, 200}, {"usage", script, `{"calls_24h":-1}`, 400}, {"usage", author, `{}`, 401},
		{"check/next", other, `{"wait_ms":0}`, 204}, {"check/next", other, `x`, 400}, {"check/next", "", `{}`, 401}, {"check/next", script, `{}`, 403},
		{"review/next", review, `{"wait_ms":0}`, 204}, {"verdict/next", verdict, `{"wait_ms":0}`, 204}, {"verdict/next", review, `{}`, 403}, {"review/result", verdict, `{}`, 403}, {"review/next", script, `{}`, 403},
		{"review/result", review, `{"case":"c1","decision":"clear"}`, 409}, {"story/next", story, `{"wait_ms":0}`, 204}, {"chat/next", chat, `{"wait_ms":0}`, 204},
		{"check/next", story, `{}`, 403}, {"check/next", chat, `{}`, 403}, {"story/next", other, `{}`, 403}, {"chat/next", other, `{}`, 403},
		{"check/rest", story, `{"until":"2099-01-01T00:00:00Z"}`, 403}, {"check/rest", other, `{"until":"2099-01-01T00:00:00Z"}`, 400}, {"check/rest", other, `{}`, 400},
		{"chat/rest", other, `{"until":"2099-01-01T00:00:00Z"}`, 403}, {"chat/rest", chat, `{"until":"2099-01-01T00:00:00Z"}`, 400},
		{"check/result", other, `{"batch":"b1","lines":{}}`, 409}, {"story/result", other, `{}`, 403},
		{"scan/next", scan, `{"wait_ms":0}`, 204}, {"scan/next", other, `{}`, 403}, {"scan/next", author, `{}`, 401}, {"scan/visit", review, `{}`, 403}, {"scan/result", verdict, `{}`, 403}, {"scan/rest", other, `{}`, 403},
		{"review/next", scan, `{}`, 403}, {"scan/visit", scan, `{"round":"p1","place":"gate/arch"}`, 409}, {"scan/result", scan, `{"batch":"w1"}`, 409},
		{"release/next", release, `{"wait_ms":0}`, 204}, {"release/result", release, `{"case":"w1","decision":"restore"}`, 409}, {"release/next", scan, `{}`, 403}, {"release/result", scan, `{}`, 403}, {"scan/next", release, `{}`, 403}, {"release/next", "", `{}`, 401},
		{"watch", watch, "", 200}, {"watch", release, "", 403}, {"watch", scan, "", 403}, {"watch", "", "", 401}, {"watch", author, "", 401},
		{"quota", other, `{}`, 403}, {"usage", quota, `{"calls_24h":1,"tokens_24h":1,"calls_7d":1,"tokens_7d":1}`, 200},
	} {
		if answer := p.keeps(step.path, step.token, step.body); answer.Code != step.code {
			t.Errorf("%s %s: %d %s, not %d", step.path, step.body, answer.Code, answer.Body, step.code)
		}
	}
	for _, path := range []string{
		"script/next", "script/result", "check/next", "check/result", "check/rest", "story/next", "story/result", "chat/next", "chat/result", "chat/rest",
		"review/next", "review/result", "verdict/next", "verdict/result", "scan/next", "scan/visit", "scan/result", "scan/rest", "release/next", "release/result", "hush", "usage", "quota",
	} {
		if answer := p.keeps(path, watch, `{}`); answer.Code != 403 {
			t.Errorf("the watch opens %s: %d %s", path, answer.Code, answer.Body)
		}
	}
	if problem := p.use(t, "token-author", "issue_keeper", KeeperInput{Role: "chief"}, nil); problem == "" {
		t.Error("a role that does not exist got a credential")
	}
	if data, _ := os.ReadFile(filepath.Join(p.dir, "keepers.json")); len(data) == 0 || bytes.Contains(data, []byte(script)) {
		t.Error("a credential was written down as it is")
	}
	p.start(t)
	if answer := p.keeps("script/next", script, `{"wait_ms":0}`); answer.Code != 200 {
		t.Error("a restart forgot the credential", answer.Code)
	}
}
