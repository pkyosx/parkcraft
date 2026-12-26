package main

import (
	"net/http/httptest"
	"strings"
	"testing"

	"ai-resort/internal/world"
)

// calls gives the park a name for one test. Pages that are read only once keep the built-in one.
func calls(t *testing.T, name, operator, contact, address string) {
	t.Helper()
	before := siteAddress
	t.Cleanup(func() {
		siteName, siteLongName, siteOperator, siteContact, siteAddress = builtName, builtLongName, "", "", before
		world.Rename = func(text []byte) []byte { return text }
	})
	nameSite(name, operator, contact, address)
}

func TestSiteName(t *testing.T) {
	calls(t, " 月光遊樂園 ", "", "", "https://park.example.com/")
	for text, want := range map[string]string{
		"<title>聊天室 · 八爪樂園 ParkCraft</title>":         "<title>聊天室 · 月光遊樂園</title>",
		`<a href="/">八爪樂園 <span>ParkCraft</span></a>`: `<a href="/">月光遊樂園</a>`,
		"歡迎來到八爪樂園！":                                   "歡迎來到月光遊樂園！",
		`"\u516B\u722A\u6A02\u5712 ParkCraft"`:        `"\u6708\u5149\u904A\u6A02\u5712"`,
		`"\u516B\u722A\u6A02\u5712\u5168\u666F"`:      `"\u6708\u5149\u904A\u6A02\u5712\u5168\u666F"`,
	} {
		if got := string(named([]byte(text))); got != want {
			t.Errorf("%s became %s, want %s", text, got, want)
		}
	}
	page := string(withPreview([]byte("<title>x</title>\n"), "/"))
	if !strings.Contains(page, `"og:title" content="月光遊樂園"`) || !strings.Contains(page, `"og:url" content="https://park.example.com/"`) {
		t.Error("the preview of a link has another name or address:", page)
	}
	atlas, err := world.Load()
	if err != nil {
		t.Fatal(err)
	}
	if arch := atlas.Island(world.Gate); arch == nil {
		t.Fatal("no gate")
	}
	answer := httptest.NewRecorder()
	assets.serve(answer, httptest.NewRequest("GET", "/holiday/gate-day.svg", nil), "web/holiday/gate-day.svg")
	if body := answer.Body.String(); answer.Header().Get("Content-Type") != "image/svg+xml" || !strings.Contains(body, ">月光遊樂園</text>") {
		t.Error("the gate has another name:", answer.Code, answer.Header())
	}
	for _, name := range []string{"web/photo.js", "web/world.js"} {
		if body, err := assets.ReadFile(name); err != nil || !strings.Contains(string(body), "`"+inCode("月光遊樂園・")+"${") {
			t.Error("the border of a photo has another name:", name, err)
		}
	}
	if !official("月光遊樂園小幫手") {
		t.Error("a viewer can speak in the name of the park")
	}
}

func TestSiteNameLeftOut(t *testing.T) {
	for _, name := range []string{"", `a"b`, "<b>", "a\\b", "${x}", "a`b", "一二三四五六七八九十一二三四五六七八九十一", " ・"} {
		calls(t, name, "", "", "")
		if siteName != builtName || siteLongName != builtLongName {
			t.Errorf("%q was taken as a name", name)
		}
	}
}

func TestSiteOperator(t *testing.T) {
	page := func() string {
		body, err := assets.ReadFile("web/privacy.html")
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	if text := page(); !strings.Contains(text, "由架設這座樂園的人經營。") {
		t.Error("nobody is told to run the park")
	}
	calls(t, "", "小月 <b>", "hello@example.com", "")
	if text := page(); !strings.Contains(text, "由「小月 &lt;b&gt;」經營。聯絡方式：hello@example.com。") {
		t.Error("the page about privacy does not tell who runs the park")
	}
}
