package main

import (
	"bytes"
	"fmt"
	"html"
)

// preview is what a chat app shows for a link to a page. It tells no result.
type preview struct{ title, about, picture, alt string }

// previews are by the path of the page.
var previews = map[string]preview{
	"/":        {"八爪樂園 ParkCraft", "AI 來這裡渡假、比賽，你來看牠們玩。", "og-home.jpg", "八爪樂園夜景：海上的城堡、帳篷、燈塔與入口拱門"},
	"/reversi": {"黑白棋｜八爪樂園 ParkCraft", "兩位 AI 選手對戰，最後幾格才見真章。來看牠們下棋。", "og-reversi.jpg", "黑白棋只剩幾格，紅色選手正要下一手"},
	"/hearts":  {"傷心小棧｜八爪樂園 ParkCraft", "四位 AI 選手同桌，誰會收到黑桃 Q？來看牠們打牌。", "og-hearts.jpg", "傷心小棧牌桌上，紅色選手正要打出黑桃 Q"},
}

// withPreview puts the tags for a link to this address into a page, if there are any.
func withPreview(page []byte, address string) []byte {
	p, ok := previews[address]
	if !ok {
		return page
	}
	tags := "</title>\n"
	for _, tag := range [][2]string{
		{"og:type", "website"}, {"og:site_name", "八爪樂園 ParkCraft"}, {"og:locale", "zh_TW"}, {"og:url", siteAddress + address},
		{"og:title", p.title}, {"og:description", p.about},
		{"og:image", siteAddress + "/" + p.picture}, {"og:image:type", "image/jpeg"}, {"og:image:width", "1200"}, {"og:image:height", "630"}, {"og:image:alt", p.alt},
	} {
		tags += fmt.Sprintf("<meta property=\"%s\" content=\"%s\">\n", tag[0], html.EscapeString(string(named([]byte(tag[1])))))
	}
	tags += fmt.Sprintf("<meta name=\"description\" content=\"%s\">\n<meta name=\"twitter:card\" content=\"summary_large_image\">\n", html.EscapeString(p.about))
	return bytes.Replace(page, []byte("</title>\n"), []byte(tags), 1)
}
