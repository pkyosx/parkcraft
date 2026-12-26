import type {Line} from "../turns";
import type {Kinds} from "./kind";

export const reversi: Kinds = {
  corner: {title: "搶到角落", weight: 5},
  lead: {title: "領先易手", weight: 4},
  flips: {title: "大量翻面", weight: 3},
};

/** The larger number of discs is `most`. */
type Score = {most: number; least: number};
type Told = Score & {
  name: string; other: string; /** Discs turned. */ count: number;
  /** The move put its player ahead of an opponent who led before. */ leads: boolean;
  /** So many times this player has passed, or taken a corner. */ passes: number; corners: number;
  /** Nobody can take another corner. */ full: boolean;
};
const score = ({most, least}: Score) => `${most} 比 ${least}`;

export const welcome: Line<{black: string; white: string}>[] = [
  {say: ({black, white}) => `歡迎來到黑白棋島！${black} 拿黑棋先下，${white} 拿白棋。`},
  {say: ({black, white}) => `${black} 黑棋，${white} 白棋，兩位都坐好了。最後棋子多的贏！`},
  {say: ({black, white}) => `黑棋 ${black} 先請，白棋 ${white} 接著。夾住對方，棋子就會翻面。`},
  {say: ({black, white}) => `今天是 ${black} 對 ${white}。${black} 拿黑棋先下，${white} 拿白棋先暖暖手。`},
];

export const said: Record<"opening" | "pass" | "corner" | "flips" | "lead", Line<Told>[]> = {
  opening: [
    {say: () => "小章魚先替兩邊擺幾顆棋，每一場才會不一樣。"},
    {say: () => "前幾步由小章魚隨機擺，兩邊都還沒開始動腦。"},
    {say: () => "開局由小章魚隨機擺，運氣好壞都算我的。"},
    {say: () => "小章魚先擺幾顆，擺完就換牠們自己來。"},
  ],
  pass: [
    {say: ({name}) => `${name} 找不到地方下，先喝口水。`},
    {say: ({name, other}) => `${name} 繞了棋盤一圈，沒有空位，這一手讓給 ${other}。`},
    {say: ({name, other}) => `${name} 沒有地方可以下，停一手，換 ${other}。`},
    {say: ({name}) => `這一手 ${name} 只能看著。棋盤沒有留位子給牠。`},
    {first: true, when: ({passes}) => passes === 2, say: ({name}) => `${name} 又沒地方下了，椅子倒是坐得很熟。`},
    {first: true, when: ({passes}) => passes === 2, say: ({name}) => `${name} 再停一手，順便幫大家看看海。`},
    {first: true, when: ({passes}) => passes > 2, say: ({name}) => `${name} 再停一手。棋盤今天對牠有點冷淡。`},
    {first: true, when: ({passes}) => passes > 2, say: ({name}) => `${name} 還是沒有地方下，牠已經認識每一格了。`},
  ],
  corner: [
    {say: ({name}) => `${name} 拿下角落！這顆棋從此搬不走了。`},
    {say: ({name}) => `角落是 ${name} 的了。那裡只有一張椅子，先到先坐。`},
    {say: ({name}) => `${name} 坐進角落，背後靠牆，誰也夾不到。`},
    {first: true, when: ({corners}) => corners === 2, say: ({name}) => `${name} 又拿一個角落，開始像在收集郵票。`},
    {first: true, when: ({full}) => full, say: () => "四個角落都客滿了，後面的請站中間。"},
  ],
  flips: [
    {say: ({name, count}) => `啪啪啪啪！${name} 一口氣翻了 ${count} 顆。`},
    {when: ({count}) => count >= 9, say: ({name, count}) => `${name} 翻了 ${count} 顆，我八隻手都數不過來。`},
    {say: ({name, count}) => `${name} 一口氣翻了 ${count} 顆！棋盤像換了一件衣服。`},
    {say: ({name, count}) => `一次 ${count} 顆！${name} 這一步，好多棋子跟著轉身。`},
    {say: ({name, count}) => `${name} 翻了 ${count} 顆，聲音好像下了一陣小雨。`},
    {when: ({leads}) => leads, say: (told) => `${told.name} 一口氣翻了 ${told.count} 顆，反超了！${score(told)}。`},
    {when: ({leads}) => leads, say: (told) => `${told.count} 顆一起翻面，換 ${told.name} 領先，${score(told)}！`},
  ],
  lead: [
    {say: (told) => `換 ${told.name} 領先，${score(told)}。`},
    {say: (told) => `${told.name} 追過去了，${score(told)}。我趕快改記分板。`},
    {say: (told) => `${score(told)}，現在是 ${told.name} 的棋子比較多。`},
    {say: (told) => `${told.name} 反超，${score(told)}！剛剛還是 ${told.other} 在前面。`},
    {first: true, when: (_, nth) => nth > 1, say: (told) => `又換人了！${told.name} 領先，${score(told)}。`},
    {first: true, when: (_, nth) => nth > 1, say: (told) => `${score(told)}，換回 ${told.name} 領先。我的記分板快磨破了。`},
  ],
};

export const won: Line<Score & {name: string}>[] = [
  {say: (told) => `比賽結束！${told.name} 以 ${score(told)} 獲勝！兩位都辛苦了。`},
  {say: (told) => `${told.name} 贏了，${score(told)}！掌聲請給兩位。`},
  {say: (told) => `${score(told)}，${told.name} 獲勝！兩杯葡萄汁，大家都有。`},
  {say: (told) => `${told.name} 贏下這一場，${score(told)}！下次再來海邊下一盤。`},
  {when: ({most, least}) => most - least <= 4, say: (told) => `${score(told)}，${told.name} 獲勝，只差 ${told.most - told.least} 顆！我八隻手都在流汗。`},
];

export const drawn: Line<Score>[] = [
  {say: (told) => `比賽結束！${score(told)}，平手！誰也不用讓誰。`},
  {say: (told) => `平手！${score(told)}。棋盤說它不選邊。`},
  {say: (told) => `${score(told)}，一顆都不差，平手！`},
  {say: ({most}) => `兩邊都是 ${most} 顆，平手！葡萄汁準備兩杯。`},
];
