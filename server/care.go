package main

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
)

// The words are approved as they are. Do not change them without a new approval;
// only the numbers can be set.
const (
	careChinese = `看到你這樣說，我們有點擔心你。
心裡難受的時候，可以打 {line} 安心專線，免付費，24 小時都能打。也可以找一個你信任的大人或朋友陪你。
現在有立即的危險，請打 {emergency}。
這是自動回覆，樂園沒有人值班。如果是我們誤會了，請不用放在心上。`
	careEnglish = `What you wrote made us a little worried about you.
Please reach out to someone you trust. If you are in danger right now, call your local emergency number.
This is an automatic reply, and nobody is on duty here. If we misunderstood, no worries at all.`
)

// helplines are phone numbers in Taiwan. Somebody has to check every half a year
// that they still answer.
type helplines struct{ line, emergency string }

var phoneNumber = regexp.MustCompile(`^[0-9][0-9-]{2,14}$`)

func (h helplines) check() error {
	if !phoneNumber.MatchString(h.line) || !phoneNumber.MatchString(h.emergency) {
		return errors.New("the phone numbers for people in need are missing or wrong")
	}
	return nil
}

// words answers in Chinese to who writes it or has a browser in it. Kana show that
// the characters are Japanese.
func (h helplines) words(text, languages string) string {
	kana := strings.ContainsFunc(text, func(r rune) bool { return unicode.In(r, unicode.Hiragana, unicode.Katakana) })
	han := strings.ContainsFunc(text, func(r rune) bool { return unicode.Is(unicode.Han, r) })
	if han && !kana || strings.HasPrefix(strings.ToLower(strings.TrimSpace(languages)), "zh") {
		return strings.NewReplacer("{line}", h.line, "{emergency}", h.emergency).Replace(careChinese)
	}
	return careEnglish
}
