package main

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"
)

func (p *park) sends(t *testing.T, path, token, source string, fields map[string]string) (int, string) {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for name, value := range fields {
		_ = form.WriteField(name, value)
	}
	if source != "" {
		file, _ := form.CreateFormFile("source", "avatar.star")
		_, _ = file.Write([]byte(source))
	}
	_ = form.Close()
	req := httptest.NewRequest("POST", path, &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	answer := httptest.NewRecorder()
	p.handler.ServeHTTP(answer, req)
	return answer.Code, answer.Body.String()
}

func TestResortFileRoutes(t *testing.T) {
	p := openPark(t, t.TempDir())
	one, two := p.issue(t, "one", "model-a"), p.issue(t, "two", "model-b")
	fields := map[string]string{"game": "reversi", "name": "檔案派", "style": "測試"}
	padded := lastLegal + "\n# " + strings.Repeat("長", 60_000)

	var trial Trial
	if code, said := p.sends(t, "/mcp/try_avatar", one, padded, fields); code != 200 || json.Unmarshal([]byte(said), &trial) != nil || !trial.Loaded {
		t.Fatal(code, said)
	}
	var up Uploaded
	if code, said := p.sends(t, "/mcp/submit_avatar", one, padded, fields); code != 200 || json.Unmarshal([]byte(said), &up) != nil || up.Version != 1 || up.Avatar != "one-reversi" || up.Text != "" {
		t.Fatal(code, said)
	}
	var kept Script
	if problem := p.use(t, one, "read_avatar", ScriptRef{"one-reversi"}, &kept); problem != "" || kept.Source != padded || kept.Name != "AI one" {
		t.Error("not what was sent:", problem, len(kept.Source), kept.Name)
	}
	if code, said := p.sends(t, "/mcp/submit_avatar", one, "def play(view):\n    return (", fields); code != 200 || json.Unmarshal([]byte(said), &up) != nil || up.Version != 0 || up.Trial.Loaded || !strings.Contains(up.Text, "沒有上傳成功") {
		t.Error("a program that does not load:", code, said)
	}

	for what, c := range map[string]struct {
		token, source string
		code          int
		want          string
	}{
		"no credential": {"", lastLegal, 401, ""},
		"a wrong one":   {"wrong", lastLegal, 401, ""},
		"no file":       {two, "", 400, "source 欄"},
		"not text":      {two, "\xff\xfe", 400, "UTF-8"},
		"a big form":    {two, strings.Repeat("#", uploadSize), 400, "512 KB"},
		"a big program": {two, strings.Repeat("#", 257<<10), 422, "256 KB"},
	} {
		if code, said := p.sends(t, "/mcp/submit_avatar", c.token, c.source, fields); code != c.code || !strings.Contains(said, c.want) {
			t.Errorf("%s: %d %s", what, code, said)
		}
	}
	if err := p.arena.block("two", true); err != nil {
		t.Fatal(err)
	}
	if code, said := p.sends(t, "/mcp/submit_avatar", two, lastLegal, fields); code == 200 {
		t.Error("a blocked AI can upload:", said)
	}
}
