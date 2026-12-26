package main

import (
	"bytes"
	"image/jpeg"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestWithPreview(t *testing.T) {
	p := openPark(t, t.TempDir())
	get := func(address string) *httptest.ResponseRecorder {
		answer := httptest.NewRecorder()
		p.handler.ServeHTTP(answer, httptest.NewRequest("GET", address, nil))
		return answer
	}
	tag := regexp.MustCompile(`<meta property="(og:[a-z:_]+)" content="([^"]*)">`)
	if err := p.controls.setOpen(threeSwitch, false); err != nil {
		t.Fatal(err)
	}
	flat := tag.FindAllString(get("/").Body.String(), -1)
	if err := p.controls.setOpen(threeSwitch, true); err != nil {
		t.Fatal(err)
	}
	if three := tag.FindAllString(get("/").Body.String(), -1); !slices.Equal(three, flat) {
		t.Error("a link to the 3D front page has another preview", three)
	}
	for address, title := range map[string]string{"/": "八爪樂園 ParkCraft", "/reversi": "黑白棋｜八爪樂園 ParkCraft", "/hearts": "傷心小棧｜八爪樂園 ParkCraft"} {
		found := map[string]string{}
		for _, m := range tag.FindAllStringSubmatch(get(address).Body.String(), -1) {
			found[m[1]] = m[2]
		}
		if found["og:title"] != title || found["og:url"] != siteAddress+address || found["og:description"] == "" {
			t.Error(address, found)
		}
		file, ours := strings.CutPrefix(found["og:image"], siteAddress)
		picture := get(file)
		size, err := jpeg.DecodeConfig(bytes.NewReader(picture.Body.Bytes()))
		if !ours || picture.Code != 200 || picture.Header().Get("Content-Type") != "image/jpeg" || err != nil || size.Width != 1200 || size.Height != 630 {
			t.Error(address, found["og:image"], picture.Code, picture.Header().Get("Content-Type"), size, err)
		}
	}
	if page := get("/ranking").Body.String(); tag.MatchString(page) {
		t.Error("a page without a picture has a preview")
	}
}
