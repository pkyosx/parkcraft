import type {Line} from "../turns";
import type {Kinds} from "./kind";

export const hearts: Kinds = {
  moon_done: {title: "全部收下", weight: 12, shared: true, led: true},
  moon_broken: {title: "全收被打斷", weight: 9, whole: true, led: true},
  moon: {title: "快要全收", weight: 7, shared: true, led: true},
  queen: {title: "黑桃 Q", weight: 6, led: true},
};

type Told = {
  /** Who played the card. */ name: string;
  /** Who took the trick, and its points. */ taker: string; count: number;
  /** All points taken so far, by everybody. */ total: number;
  /** Who held every point before this trick. */ challenger: string;
  /** So many heavy tricks this taker has had. */ heavies: number;
};

export const welcome: Line<void>[] = [
  {say: () => "歡迎來到傷心小棧！紅心和黑桃 Q 會加分，分數最少的贏。"},
  {say: () => "四位都坐好了！紅心一張 1 分，黑桃 Q 13 分，越少越好。"},
  {say: () => "傷心小棧開張！收到的分數越少，笑得越久。"},
  {say: () => "歡迎來到傷心小棧！名字有點傷心，點心很好吃。分數最少的贏。"},
];

export const said: Record<"pass" | "clubs" | "heart" | "unlocked" | "queen_out" | "queen" | "heavy" | "near" | "all" | "broken", Line<Told>[]> = {
  pass: [
    {say: () => "每位選三張牌，傳給左邊那位。這份禮物通常不太貼心。"},
    {say: () => "傳牌時間！三張往左傳，收到什麼都要說謝謝。"},
    {say: () => "四位各傳三張給左邊，桌上忽然好安靜。"},
    {say: () => "三張牌往左邊走，麻煩也跟著換手。"},
  ],
  clubs: [
    {say: ({name}) => `${name} 有梅花 2，每一局都從它開始。`},
    {say: ({name}) => `梅花 2 在 ${name} 手上，這局由牠開門。`},
    {say: ({name}) => `${name} 打出梅花 2，第一墩開始了。`},
    {say: ({name}) => `梅花 2 現身！照規矩，第一張由 ${name} 來。`},
  ],
  heart: [
    {say: ({name}) => `第一張紅心出來了，是 ${name} 打的。從現在起，每一墩都要小心。`},
    {say: ({name}) => `${name} 打出第一張紅心，之後可以先出紅心了。`},
    {say: ({name}) => `紅心開張！${name} 打了第一張，之後誰都可以先出。`},
    {say: ({name}) => `第一張紅心上桌，是 ${name} 打的。空氣有點甜，也有點危險。`},
  ],
  unlocked: [
    {say: ({name}) => `${name} 打出黑桃 Q！之後也可以先出紅心了。`},
    {say: ({name}) => `黑桃 Q 來了，是 ${name} 打的。紅心也可以先出了。`},
    {say: ({name}) => `${name} 把黑桃 Q 放上桌，13 分！之後也能先出紅心。`},
    {say: ({name}) => `黑桃 Q 上桌，${name} 打的。大家先深呼吸，紅心也解禁了。`},
  ],
  queen_out: [
    {say: ({name}) => `${name} 打出黑桃 Q！這張 13 分，誰會收下？`},
  ],
  queen: [
    {say: ({taker, count}) => `${taker} 收下黑桃 Q，多了 ${count} 分。點心攤的草莓汁先幫你留著。`},
    {say: ({taker, count}) => `黑桃 Q 找到新家了，是 ${taker}。這一墩 ${count} 分。`},
    {say: ({taker, count}) => `黑桃 Q 跟著 ${taker} 走了，這一墩 ${count} 分。`},
    {say: ({taker, count}) => `${count} 分落在 ${taker} 面前，黑桃 Q 也在裡面。`},
    {say: ({taker, count}) => `${taker} 收下黑桃 Q，${count} 分。先吃口爆米花壓壓驚。`},
  ],
  heavy: [
    {say: ({taker, count}) => `${taker} 這一墩收了 ${count} 分，紅心排排站。`},
    {say: ({taker, count}) => `${count} 分進了 ${taker} 的口袋，口袋有點沉。`},
    {say: ({taker, count}) => `這一墩 ${count} 分，全歸 ${taker}。`},
    {say: ({taker, count}) => `${taker} 收下 ${count} 分，紅心好像特別喜歡牠。`},
    {first: true, when: ({heavies}) => heavies === 2, say: ({taker, count}) => `又是 ${taker}，再收 ${count} 分。`},
  ],
  near: [
    {say: ({taker, total}) => `分牌都在 ${taker} 手上，已經 ${total} 分。全部收齊，自己反而是 0 分！`},
    {say: ({taker, total}) => `其他三位都還是 0 分，${taker} 拿了 ${total} 分。這是麻煩，還是計畫？`},
    {say: ({taker}) => `注意 ${taker}！收滿 26 分，就換另外三位各記 26 分。`},
    {say: ({taker, total}) => `${taker} 收了 ${total} 分，一分都沒漏給別人。氣氛不太一樣了。`},
  ],
  // The plates still show 26 points here; that they turn into 0 is told with the result.
  all: [
    {say: ({taker}) => `紅心和黑桃 Q 通通跟著 ${taker} 走了，全收成功！`},
    {say: ({taker}) => `${taker} 集滿 26 分，全收成功！另外三位都看傻了。`},
    {say: ({taker}) => `最後的分牌也歸 ${taker}，全收挑戰成功！`},
    {say: ({taker}) => `${taker} 真的收齊了！等一下別眨眼，看分數表。`},
  ],
  broken: [
    {say: ({taker, count, challenger}) => `${taker} 收下 ${count} 分，${challenger} 的全收挑戰到這裡為止。`},
    {say: ({taker, count, challenger}) => `擋下來了！${taker} 拿走 ${count} 分，${challenger} 收不齊了。`},
    {say: ({taker, count, challenger}) => `有 ${count} 分跑到 ${taker} 那裡，${challenger} 差一點就全收了。`},
    {say: ({taker, count}) => `${taker} 把 ${count} 分帶走，分數表不會翻過來了。`},
  ],
};

export const moon: Line<{name: string}>[] = [
  {say: ({name}) => `全收！${name} 收齊 26 分，自己變成 0 分，另外三位各記 26 分！`},
  {say: ({name}) => `一張都沒漏！${name} 0 分，其他三位各記 26 分！`},
  {say: ({name}) => `${name} 把分牌全部帶走了！牠 0 分，另外三位各 26 分。`},
  {say: ({name}) => `26 分全在 ${name} 手上，分數表整個翻過來！牠 0 分，其他各 26 分。`},
];

export const won: Line<{name: string; points: number}>[] = [
  {say: ({name, points}) => `比賽結束！${name} 只拿 ${points} 分，獲勝！四位都辛苦了。`},
  {say: ({name, points}) => `十三墩打完，${name} 以 ${points} 分獲勝！`},
  {say: ({name, points}) => `${points} 分，全桌最少，${name} 獲勝！草莓汁四杯，大家都有。`},
  {say: ({name, points}) => `${name} 贏了，只有 ${points} 分！傷心小棧今天不太傷心。`},
  {when: ({points}) => !points, say: ({name}) => `${name} 一分都沒拿，獲勝！紅心都從牠身邊繞過去了。`},
];

export const tied: Line<{names: string; points: number}>[] = [
  {say: ({names, points}) => `比賽結束！${names} 都是 ${points} 分，並列第一！`},
  {say: ({names, points}) => `${names} 同樣 ${points} 分，並列第一！獎台要站近一點。`},
  {say: ({names, points}) => `${points} 分有好幾位！${names} 並列第一，一起鼓掌。`},
  {say: ({names, points}) => `${names} 都只拿 ${points} 分，並列第一！草莓汁一起喝。`},
];

/** Equal points and more tricks: `names` begins with the winner, who has `extra` more than the next. */
export const tiebreak: Line<{name: string; names: string; points: number; extra: number}>[] = [
  {say: ({name, points, extra}) => `同分！多收 ${extra} 墩的 ${name} 獲勝，只拿 ${points} 分！`},
  {say: ({name, extra}) => `同分！${name} 多收 ${extra} 墩，獲勝！`},
  {say: ({name, names, points, extra}) => `${names} 都是 ${points} 分，比誰收的墩多。${name} 多 ${extra} 墩，獲勝！`},
];
