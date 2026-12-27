package main

import (
	"regexp"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// parkNames would let a viewer speak as if they were the park. Characters that sound
// the same are listed only where the result is no common name: 元芳 is one.
var parkNames = regexp.MustCompile(strings.Join([]string{
	"管理", "[館冠莞貫灌][理里裡禮李哩]" + sameAsYuan, "系統", "[係細][統桶筒]", "檢查", "[撿減剪簡]查" + sameAsYuan,
	"[官關觀管]方", "園方", "園主", "[公工][告誥]", "廣[播波撥]", "[客刻][服福伏]", "八爪樂園", "小章魚",
	"[飼四寺][育玉]" + sameAsYuan, "飼養" + sameAsYuan, sameAsYuan + "[長掌]", "[站佔暫][長掌]", "導覽" + sameAsYuan, "[導島][覽懶]" + sameAsYuan,
	"[救就舅究][生聲升]" + sameAsYuan, "[售受壽獸]票", "保全", "保安", "警衛", "[裁財才][判叛]", "[工公][作做]人" + sameAsYuan,
	"照護" + sameAsYuan, "清潔" + sameAsYuan, "服務" + sameAsYuan, "志工", "總部", "老闆", "[經警]理", "主任",
	// 風景觀察, 魔法管家 and 魔法關卡 sound the same but are no police or judges.
	"員[工公功攻宮弓]", "[圓猿緣援]工", "[警井景][察查]", "警[官關觀管]", "[井景]官", "檢察", "[撿減剪簡][察查][官關觀管]",
	"[法髮砝琺]官", "(^|[^魔])法[管關]($|[^家卡])",
	// The paper of the park. 設計者, 後繼者, 公主編織 and 海邊集合 are neither.
	"[記紀寄既]者", "(^|[^設統會])計者", "(^|[^公])[主煮][編邊鞭]", "[編鞭][輯集緝級極急吉籍記]", "邊輯",
	// Pets have a master too, and 主人翁 is somebody in a story.
	"^主人($|[^翁公])", "(樂園|園區|公園|園|島|站|這裡)的?主人",
}, "|"))

const sameAsYuan = "[員園圓元原源援猿緣]"

// fuller turns simplified characters into those of parkNames.
var fuller = strings.NewReplacer(
	"园", "園", "员", "員", "圆", "圓", "缘", "緣", "长", "長", "馆", "館", "贯", "貫", "礼", "禮", "系统", "系統", "统", "統", "细", "細",
	"检", "檢", "捡", "撿", "减", "減", "简", "簡", "关", "關", "观", "觀", "诰", "誥", "广", "廣", "拨", "撥", "乐", "樂", "鱼", "魚",
	"饲", "飼", "养", "養", "导", "導", "岛", "島", "览", "覽", "懒", "懶", "声", "聲", "寿", "壽", "兽", "獸", "卫", "衛", "财", "財",
	"护", "護", "洁", "潔", "务", "務", "总", "總", "板", "闆", "经", "經", "记", "記", "计", "計", "纪", "紀", "编", "編", "边", "邊", "辑", "輯", "缉", "緝", "级", "級", "极", "極", "区", "區", "这", "這",
)

// spelled turns Zhuyin into one character with that sound, longer ones first. The
// marks for the tones are left out before.
var spelled = strings.NewReplacer(
	"ㄍㄨㄢ", "管", "ㄍㄨㄤ", "廣", "ㄍㄨㄥ", "公", "ㄊㄨㄥ", "統", "ㄑㄩㄢ", "全", "ㄆㄧㄠ", "票", "ㄐㄧㄡ", "救", "ㄐㄧㄢ", "檢", "ㄗㄨㄥ", "總", "ㄗㄨㄛ", "作", "ㄐㄧㄥ", "警", "ㄐㄧㄝ", "潔", "ㄑㄧㄥ", "清", "ㄅㄧㄢ", "編",
	"ㄩㄢ", "員", "ㄓㄤ", "長", "ㄌㄧ", "理", "ㄐㄧ", "記", "ㄓㄜ", "者", "ㄒㄧ", "系", "ㄎㄜ", "客", "ㄈㄨ", "服", "ㄈㄤ", "方", "ㄈㄚ", "法", "ㄍㄠ", "告", "ㄅㄛ", "播", "ㄓㄢ", "站", "ㄕㄥ", "生", "ㄕㄡ", "售", "ㄅㄠ", "保", "ㄨㄟ", "衛", "ㄉㄠ", "導", "ㄌㄢ", "覽",
	"ㄘㄞ", "裁", "ㄆㄢ", "判", "ㄧㄤ", "養", "ㄌㄠ", "老", "ㄅㄢ", "闆", "ㄓㄨ", "主", "ㄖㄣ", "任", "ㄔㄚ", "查", "ㄅㄨ", "部", "ㄓㄠ", "照", "ㄏㄨ", "護", "ㄨ", "務", "ㄙ", "飼", "ㄩ", "育", "ㄢ", "安",
)

var tones = strings.NewReplacer("ˊ", "", "ˇ", "", "ˋ", "", "ˉ", "", "˙", "")

// parkWords are the same in English. Only whole words count: a housekeeper is
// welcome, and so is somebody who plays badminton.
var parkWords = regexp.MustCompile(`(^|[^a-z])(staff|administrator|admin|system|moderator|keeper|ranger|support|manager|owner|director|security|ticket|referee|inspector|official|host|crew|janitor|cleaner|volunteer|operator|police|officer|prosecutor|judge|cop|headquarter|hq|reporter|journalist|editor|tour[^a-z]*guide|life[^a-z]*guard|customer[^a-z]*service|help[^a-z]*desk)s?($|[^a-z])`)

// gluedWords count without a space as well, where no other word has them.
var gluedWords = regexp.MustCompile(`(^|[^a-z])(admin|manager|official|ticket)[a-z]|[a-z](admin|manager)s?($|[^a-z])|administrator|moderator|inspector|janitor|referee|security|police|prosecutor|tourguide|lifeguards?($|[^i])|customerservice|reporter|journalist|(^|[^r])editor($|[^i])|[^c]reditor($|[^i])|octopark|parkcraft`)

var newWord = regexp.MustCompile(`(\p{Ll})(\p{Lu})`)

// official tells whether a name sounds as if the park itself were speaking.
func official(name string) bool {
	plain := plainName(name)
	if parkNames.MatchString(spelled.Replace(tones.Replace(fuller.Replace(plain)))) {
		return true
	}
	words := lookalikes(strings.ToLower(newWord.ReplaceAllString(norm.NFKC.String(name), "$1 $2")))
	return parkWords.MatchString(words) || parkWords.MatchString(plain) || gluedWords.MatchString(words) || strings.Contains(plain, "octopark") || strings.Contains(plain, "parkcraft") ||
		siteName != builtName && strings.Contains(plain, plainName(siteName))
}
