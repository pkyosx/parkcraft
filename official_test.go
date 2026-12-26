package main

import "testing"

func TestOfficial(t *testing.T) {
	for want, names := range map[bool][]string{
		true: {
			"章魚飼育員阿海", "管.理.員", "園 長", "站長小魚", "導覽員", "救生員", "售票員", "保全", "裁判", "工作人員二號", "园长", "官方", "系统公告",
			"圓長阿福", "就生員小浪", "售票口的布丁", "冠理員", "館里員", "客ㄈㄨˊ", "ㄍㄨㄢˇㄌㄧˇㄩㄢˊ", "園ㄓㄤˇ", "受票員", "公做人員", "圆长",
			"主人", "主人阿福", "樂園的主人", "乐园主人", "老闆", "老板娘", "經理", "经理", "主任", "保安", "警衛", "清潔員", "服務員", "服务员", "照護員", "飼養員", "志工", "總部", "總ㄅㄨˋ", "檢查員",
			"員工", "员工小魚", "圓工", "ㄩㄢˊㄍㄨㄥ", "警察", "警查大白", "井察", "警官", "警關", "ㄐㄧㄥˇㄔㄚˊ", "ㄐㄧㄥˇㄍㄨㄢ", "ㄐㄧㄥㄌㄧˇ", "檢察官", "检察官", "簡察官", "ㄐㄧㄢˇㄔㄚˊㄍㄨㄢ", "法官", "一審法官", "法關", "髮官", "ㄈㄚˇㄍㄨㄢ", "法.官",
			"記者阿海", "记者", "記.者", "紀者", "計者小魚", "小報記者", "ㄐㄧˋㄓㄜˇ", "主編", "主编大白", "煮編", "主邊", "ㄓㄨˇㄅㄧㄢ", "編輯", "编辑小魚", "編集", "ㄅㄧㄢㄐㄧˊ", "總編輯",

			"ＯｃｔｏＰａｒｋ", "Octo Park", "Staff", "park staff", "AdminBob", "admin123", "a.d.m.i.n", "\u0430dm\u0456n", "zoo-keeper", "Ranger小魚", "supports", "Moderators",
			"Tour Guide Tuna", "tourguide", "TourGuideTuna", "tour-guides", "Lifeguard大白", "life guard", "Manager", "Park Owner", "Director Kim", "Security", "Customer Service", "customerservice",
			"Ticket小姐", "referee", "Inspector", "Official", "Host", "crew", "janitor", "adminbob", "bobadmin", "ADMINBOB", "managerbob", "officialbob", "lifeguardbob", "xxmoderatorxx",
			"Police", "policeman", "policebob", "P.o.l.i.c.e", "Prosecutor", "Officer Tuna", "OfficerTuna", "Judge Judy", "judges", "cop", "RoboCop",
			"Reporter", "reporterbob", "BobReporter", "Journalist Kim", "j.o.u.r.n.a.l.i.s.t", "Editor", "editors", "editorbob", "bobeditor", "Chief Editor",
		},
		false: {
			"housekeeper", "badminton", "Badminton Bob", "stranger", "ecosystem", "supporter", "ghost", "Ghost Rider", "hostel", "screwdriver", "downer", "Life Guardian", "wildlife", "cricket", "Stafford",
			"隊長", "船長", "院長", "醫院院長", "班長", "艦長", "市長", "校長", "博士", "騎士", "大王", "廚師", "偵探", "元芳", "小狗的主人", "故事主人翁", "主人公", "Captain", "Chef", "Detective", "Doctor", "Captain Tuna", "ChefBob",
			"copper", "Copilot", "Scope", "Copenhagen", "Judgement", "misjudged", "Office Cat", "Policy", "Prose", "Creditor", "creditors", "Editorial", "Redditor", "Report Card", "Journal", "Edith",
			"風景觀察家", "魔法管家", "魔法關卡", "公園公主", "樂園公主", "花園工匠", "水源工作室", "法國麵包", "魔法師", "警報器", "員外", "設計者", "统计者", "後繼者", "作者", "公主編織屋", "小公主邊邊", "海邊集合", "編織", "蝙蝠俠", "邊緣人", "日記", "觀察家", "茶葉蛋",
			"阿藍", "貝貝", "毯毯", "阿正", "木木", "珍珠", "阿海", "NightOwl77", "小福", "原來如此", "冠軍", "關東煮", "緣分", "ㄅㄆㄇ", "ㄎㄎ", "方塊",
		},
	} {
		for _, name := range names {
			if got := official(name); got != want {
				t.Errorf("%q: %v", name, got)
			}
		}
	}
}
