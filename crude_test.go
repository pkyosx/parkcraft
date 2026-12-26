package main

import "testing"

func TestCrude(t *testing.T) {
	for text, want := range map[string]bool{
		"holy sh1t what a move": true,
		"SH1T!":                 true,
		"ｓｈ１ｔ":                  true,
		"ѕh1т happens":          true,
		"sh!t":                  true,
		"甘霖涼咧，這什麼牌":             true,
		"這什麼牌，甘霖涼":              true,
		"趕羚羊":                   true,
		"趕羚羊，又爆了":               true,
		"趕羚羊 又爆了":               true,
		"趕羚羊啦這什麼牌":              true,
		"又輸了！趕羚羊！":              true,
		"機🐔掰喔":                  true,
		"🐔掰":                    true,
		"真的很雞掰耶":                true,
		"機掰":                    true,
		"機*掰":                   true,
		"雞.掰":                   true,
		"機🐔拜喔":                  true,
		"機❤️掰":                  true,
		"雞👩‍🌾掰":                 true,
		"機拜 又輸了":                true,
		"機拜！":                   true,
		"雞8啦":                   true,
		"又輸了 🐔8":                true,

		"牧羊人在山上趕羚羊":    false,
		"他們趕羚羊過河":      false,
		"趕羚羊的人好辛苦":     false,
		"久旱逢甘霖，涼快多了":   false,
		"天降甘霖涼爽多了":     false,
		"我要去吃雞掰掰":      false,
		"吃雞🐔掰掰":        false,
		"先關機掰":         false,
		"把雞掰開來吃":       false,
		"手機掰彎了":        false,
		"機會拜託你":        false,
		"飛機拜拜":         false,
		"飛機🛫拜拜":        false,
		"手機拜託借我":       false,
		"拿雞拜拜":         false,
		"炸雞8塊":         false,
		"炸雞8 塊":        false,
		"炸雞8.5折":       false,
		"雞 8 隻":        false,
		"飛機8點飛":        false,
		"關機，掰":         false,
		"flash 1 time": false,
		"flash1t":      false,
		"這步好厲害":        false,
		"午睡中":          false,
		"NightOwl77":   false,
	} {
		if got := crude(text); got != want {
			t.Errorf("%q: %v", text, got)
		}
	}
}
