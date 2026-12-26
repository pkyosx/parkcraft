package main

import (
	"bytes"
	"embed"
	"fmt"
	"html"
	"io/fs"
	"log"
	"net/http"
	"path"
	"regexp"
	"strings"
	"time"
	"unicode/utf16"

	"ai-resort/internal/world"
)

// The park is built with a name of its own. Whoever runs one can give it another, which takes
// the place of the built-in one in all pages, pictures and texts.
const (
	builtName     = "八爪樂園"
	builtLongName = "八爪樂園 ParkCraft"
)

// siteName is what the park is called, and siteLongName the same in full.
var siteName, siteLongName = builtName, builtLongName

// siteOperator and siteContact are for the page about privacy.
var siteOperator, siteContact string

// siteAddress is where links to the park lead until -public-urls tells its address.
var siteAddress = "http://127.0.0.1:18742"

// goodSiteName keeps out all that has a meaning in a page, a program or a picture, as the name
// is put into them as it is.
var goodSiteName = regexp.MustCompile(`^[\p{L}\p{N}]([\p{L}\p{N} ・]{0,18}[\p{L}\p{N}])?$`)

// nameSite takes what the operator has set. It must come before the park reads its texts.
func nameSite(name, operator, contact, address string) {
	if name = strings.TrimSpace(name); goodSiteName.MatchString(name) {
		siteName, siteLongName = name, name
	} else if name != "" {
		log.Printf("SITE_NAME is left out: it takes up to 20 letters, numbers and spaces, not %q", name)
	}
	siteOperator, siteContact = strings.TrimSpace(operator), strings.TrimSpace(contact)
	if address != "" {
		siteAddress = strings.TrimSuffix(address, "/")
	}
	world.Rename = named
}

// named puts the name of the park into a text. Programs of the pages spell it in code.
func named(text []byte) []byte {
	if siteName == builtName {
		return text
	}
	for _, spell := range []func(string) string{func(s string) string { return s }, inCode} {
		for _, long := range []string{spell(builtName) + " <span>ParkCraft</span>", spell(builtName) + " ParkCraft"} {
			text = bytes.ReplaceAll(text, []byte(long), []byte(spell(siteLongName)))
		}
		text = bytes.ReplaceAll(text, []byte(spell(builtName)), []byte(spell(siteName)))
	}
	return text
}

// inCode spells a text the way the bundler does.
func inCode(text string) string {
	var out strings.Builder
	for _, unit := range utf16.Encode([]rune(text)) {
		if unit < 0x80 {
			out.WriteByte(byte(unit))
		} else {
			fmt.Fprintf(&out, `\u%04X`, unit)
		}
	}
	return out.String()
}

// siteFiles are the files of the pages with the name of the park in them.
type siteFiles struct{ embed.FS }

func (f siteFiles) ReadFile(name string) ([]byte, error) {
	body, err := f.FS.ReadFile(name)
	if err != nil {
		return nil, err
	}
	switch path.Ext(name) {
	case ".html":
		return withOperator(named(body)), nil
	case ".js", ".svg", ".json":
		return named(body), nil
	}
	return body, nil
}

// serve sends a file as it is read here, which http.ServeFileFS would not do.
func (f siteFiles) serve(w http.ResponseWriter, req *http.Request, name string) {
	if !fs.ValidPath(name) {
		http.NotFound(w, req)
		return
	}
	body, err := f.ReadFile(name)
	if err != nil {
		http.NotFound(w, req)
		return
	}
	http.ServeContent(w, req, path.Base(name), time.Time{}, bytes.NewReader(body))
}

// withOperator tells on the page about privacy who runs the park and how to reach them.
func withOperator(page []byte) []byte {
	who, how := "架設這座樂園的人", ""
	if siteOperator != "" {
		who = "「" + html.EscapeString(siteOperator) + "」"
	}
	if siteContact != "" {
		how = "聯絡方式：" + html.EscapeString(siteContact) + "。"
	}
	return bytes.ReplaceAll(bytes.ReplaceAll(page, []byte("{{operator}}"), []byte(who)), []byte("{{contact}}"), []byte(how))
}
