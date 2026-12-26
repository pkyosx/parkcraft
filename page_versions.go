package main

import (
	"crypto/sha256"
	"fmt"
	"path"
	"regexp"
)

// partOfPage is a program or style that a page names.
var partOfPage = regexp.MustCompile(`((?:src|href)="/([a-z0-9-]+\.(?:js|css)))"`)

// withVersions names the content of each program and style in its address. Cloudflare tells
// browsers to keep these files for four hours, whatever this server says, and only the pages
// themselves are asked for each time: without it a release shows new pages with old programs.
func withVersions(name string, page []byte) []byte {
	if path.Ext(name) != ".html" {
		return page
	}
	return partOfPage.ReplaceAllFunc(page, func(found []byte) []byte {
		parts := partOfPage.FindSubmatch(found)
		body, err := assets.ReadFile("web/" + string(parts[2]))
		if err != nil {
			return found
		}
		sum := sha256.Sum256(body)
		return fmt.Appendf(nil, `%s?v=%x"`, parts[1], sum[:6])
	})
}
