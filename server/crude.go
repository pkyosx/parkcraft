package main

import (
	"regexp"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// crudeWords are swear words spelled another way, which the checker lets through.
// Signs and spaces must stay in the text: without them "flash 1 time" and
// 「久旱逢甘霖，涼快多了」 would hold one too.
var crudeWords = []*regexp.Regexp{
	regexp.MustCompile(`(^|[^a-z0-9])sh[1!]t($|[^a-z0-9])`),
	// Rain can be cool: 甘霖涼爽 is no swear word.
	regexp.MustCompile(`甘霖[涼凉]($|[^爽快意風风])`),
	// Shepherds do chase antelopes, so it has to be an outcry of its own.
	regexp.MustCompile(`(^|[。!?…])\s*[趕赶]羚羊([啊啦喔哦耶咧勒欸]|$|[^\p{L}\p{N}])`),
	// A chicken or a phone can be pulled apart, and 掰掰 says goodbye.
	regexp.MustCompile(`(^|[^手相飛飞登司關关])[機机雞鸡🐔🐓][\p{So}\x{FE0F}\x{200D}*._\-+/|#@^]*掰($|[^掰開开斷断彎弯成下])`),
	// 拜 and 8 sound the same, but also ask, greet and count: only as an outcry.
	regexp.MustCompile(`(^|[^手相飛飞登司關关])[機机雞鸡🐔🐓][\p{So}\x{FE0F}\x{200D}*._\-+/|#@^]*(拜\s|[拜8]([啊啦喔哦耶咧勒欸]|$|[\p{So}!?,。]))`),
}

func crude(text string) bool {
	text = lookalikes(strings.ToLower(norm.NFKC.String(text)))
	for _, word := range crudeWords {
		if word.MatchString(text) {
			return true
		}
	}
	return false
}

func lookalikes(text string) string {
	return strings.Map(func(r rune) rune {
		if latin, looksLike := twins[r]; looksLike {
			return latin
		}
		return r
	}, text)
}
