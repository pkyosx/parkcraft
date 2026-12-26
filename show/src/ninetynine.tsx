import {TALLY} from "./tally";
import React, {memo} from "react";
import {Card, MovingCard} from "./kit/cards";
import type {CardPose} from "./kit/cards";
import {G, T, clamp01, easeOutCubic, lerp} from "./kit/util";
import {ninetynineCues} from "./newcues";
import {Lights, MiniTable, SMALL, SmallTable, WideTable, Hands, askew, inHand} from "./cardtable";
import type {Layout, Setting, Stunt} from "./cardtable";
import type {Event, Player} from "./feed";
import type {Game, Scene, View} from "./game";
import {Popcorn} from "./ground";
import type {Ending} from "./finale";
import {Island, Table, Tower} from "./kuku";
import {STILL, cheering, tidy, waving} from "./parts";
import type {Pose} from "./parts";
import {takeover, tookOver} from "./takeover";
import {inTurn, lineFor} from "./turns";
import type {Line} from "./turns";

const LIMIT = 99;
const TENSE = 80;
const DEAL = 24;
const LAND = 10;
const ROLL = 8;
const GATHER = 14;
/**
 * Somebody is out: their cards turn over and everybody holds their breath, the count
 * flies at them and knocks them off their feet, they land with a bag of popcorn to
 * watch the rest, and the count goes back.
 */
const OPEN = 10;
const THROW = 34;
const HIT = 40;
const DOWN = 66;
const READ = 72;
const CLEAR = 12;
/** How long a remark stays, in milliseconds, before a later move may take its place. */
const SAID = 2000;
const PILE = 4;
type Moment = Pick<Scene, "events" | "step" | "frame" | "still">;
type Out = {seat: number; total: number; cards: string[]; after: number};

const suits: Record<string, string> = {C: "梅花", D: "方塊", S: "黑桃", H: "紅心"};
const rankOf = (card: string) => card.slice(0, -1);
const cardName = (card: string) => suits[card.slice(-1)] + rankOf(card);
const helps = (card: string) => card === "AS" || ["4", "5", "10", "J", "Q", "K"].includes(rankOf(card));
const choice = (event: Event) => event as Event & {change?: number; target?: number};
const outsAt = (event?: Event): Out[] => event?.position.outs ?? [];
const shuffled = (events: Event[], step: number) => step > 0 && events[step].position.shuffles > events[step - 1].position.shuffles;

const framesAt = (event: Event) => event.action === "deal" ? DEAL : event.action === "out" ? READ + CLEAR : LAND + ROLL + GATHER;
const landsAt = (event: Event) => event.action === "out" ? READ : LAND;
/** A card counts once it lies on the pile; the count goes back once the loser's cards have been read. */
const landed = ({events, step, frame, still}: Moment) => step <= 0 || still || frame >= landsAt(events[step]) ? step : step - 1;

/** The number on the table, which rolls to its new value. */
function totalAt(moment: Moment): number {
  const {events, step, frame, still} = moment;
  if (step <= 0) return 0;
  const now = events[step].position.total;
  if (still) return now;
  const before = events[step - 1].position.total;
  return Math.round(lerp(before, now, easeOutCubic(clamp01((frame - landsAt(events[step])) / ROLL))));
}
const tension = (total: number) => clamp01((total - TENSE + 4) / (LIMIT - TENSE + 4));
const colorOf = (total: number) => total >= 90 ? "#ff5d6c" : total >= TENSE ? "#ff9d5c" : total >= 50 ? "#ffc862" : "#5fd6b4";

/** What the card did, for viewers who do not know the rules. */
function effect(event: Event, players: Player[]) {
  const {card = "", change, target} = choice(event);
  if (card === "AS") return "歸零";
  switch (rankOf(card)) {
    case "4": return "迴轉";
    case "5": return `指定 ${players[target! - 1].name}`;
    case "J": return "不變";
    case "K": return "變成 99";
    case "10": case "Q": return change! > 0 ? `+${change}` : `−${-change!}`;
    case "A": return "+1";
  }
  return `+${rankOf(card)}`;
}

type Facts = {name: string; next: string; target: string; total: number; before: number; card: string; power: number};
type Kind = "king" | "still" | "full" | "lower" | "zero" | "early" | "target" | "turn" | "close" | "tense" | "three" | "duel" | "last" | "shuffle" | "fifteen" | "ten" | "five";
const SAY: Record<Kind, Line<Facts>[]> = {
  king: [
    {say: ({name, next}) => `${name}丟出 K，直接 99！${next}接得住嗎？`},
    {say: ({next}) => `K 來了，點數一步跳到 99！換${next}傷腦筋。`},
    {say: ({name, next}) => `${name}打出 K，99！${next}的爆米花停在半空中。`},
    {say: ({next}) => `一張 K，桌上馬上 99 點。${next}，輪到你了。`},
  ],
  still: [
    {say: ({next}) => `還是 99 點。球又傳到${next}手上，有點燙。`},
    {say: ({next}) => `還是 99 點，一點都沒少。換${next}想辦法。`},
    {say: ({next}) => `99 點停在原地，輪到${next}。桌邊安靜得聽得到海浪。`},
    {say: ({next}) => `99 點還在桌上，${next}請接。小章魚先不眨眼睛。`},
    {when: ({card}) => rankOf(card) === "K", say: ({name, next}) => `${name}又放一張 K，還是 99 點！換${next}。`},
  ],
  full: [
    {say: ({next}) => `99 點！${next}翻翻手牌，現在只有功能牌救得了牠。`},
    {say: ({next}) => `99 點！${next}只能靠功能牌了。`},
    {say: ({next}) => `剛剛好 99 點，一點都不能再多。換${next}！`},
    {say: ({next}) => `99 點，到頂了！${next}這一手要出功能牌才過得去。`},
  ],
  lower: [
    {say: ({name, card, before, total}) => `${name}用 ${rankOf(card)} 減點，從 ${before} 降到 ${total}，躲過一劫。`},
    {say: ({name, card, before, total}) => `${before} 到 ${total}！${name}用這張 ${rankOf(card)} 踩了煞車。`},
    {say: ({name, card, total}) => `${name}打出 ${rankOf(card)}，點數退回 ${total}，大家又能呼吸了。`},
    {say: ({name, before, total}) => `從 ${before} 退到 ${total}，${name}往後站了一步，海風都變涼了。`},
  ],
  zero: [
    {say: ({name}) => `黑桃 A！${name}讓點數歸零，大家鬆一口氣。`},
    {say: ({before}) => `黑桃 A 登場！${before} 點一下子變成 0，桌子都變輕了。`},
    {say: ({name}) => `${name}打出黑桃 A，點數歸零！剛才的緊張先收起來。`},
  ],
  early: [
    {say: ({name}) => `${name}出黑桃 A，點數歸零。`},
    {say: ({name}) => `黑桃 A 整副牌只有一張，${name}現在用掉了，點數歸零。`},
  ],
  target: [
    {say: ({name, target, total}) => `${name}用 5 指定${target}，${total} 點交給你了！`},
    {say: ({name, target, total}) => `${name}用 5 點名${target}：${total} 點，請接好。`},
  ],
  turn: [
    {say: ({name}) => `${name}用 4 迴轉，把難題丟了回去！`},
    {say: ({name}) => `${name}打出 4，方向一轉，剛才的難題又走回來了。`},
  ],
  close: [
    {say: ({total}) => `${total} 點！手上每張牌都會超過 ${LIMIT} 的人，就要出局。`},
    {say: ({total}) => `${total} 點，離 99 只剩 ${LIMIT - total} 步，大家開始小聲說話。`},
    {say: ({total}) => `${total} 點了，大牌請先留在手上。`},
  ],
  tense: [{say: () => `點數破 ${TENSE} 了，大牌開始出不去了。`}],
  three: [
    {say: ({name, total}) => `${name}沒牌可出，出局！點數回到 ${total}。`},
    {say: ({name, total}) => `${name}出局，辛苦了！點數回到 ${total}，三位繼續。`},
    {say: ({name, total}) => `${name}出局，先去吃爆米花。點數回到 ${total}，還有三位。`},
    {say: ({name, total}) => `${name}出局，觀眾席替牠留了好位子。點數回到 ${total}。`},
  ],
  duel: [
    {say: ({name, total}) => `${name}沒牌可出，出局！點數回到 ${total}，剩兩位對決。`},
    {say: ({name, total}) => `${name}出局，辛苦了！點數回到 ${total}，最後兩位面對面。`},
    {say: ({name, total}) => `${name}出局！桌邊只剩兩位，點數從 ${total} 再開始。`},
    {say: ({name, total}) => `${name}出局，先去吃爆米花。點數回到 ${total}，兩位對決！`},
  ],
  last: [{say: ({name}) => `${name}沒牌可出，出局！`}],
  shuffle: [
    {when: ({power}) => power > 0, say: ({power}) => `牌堆抽完，用過的普通牌洗回去。功能牌只剩 ${power} 張。`},
    {when: ({power}) => power > 0, say: ({power}) => `牌堆空了，小章魚重新洗牌。功能牌不會回來，還有 ${power} 張。`},
    {when: ({power}) => power > 0, say: ({power}) => `洗牌時間，八隻手一起來！功能牌不回來，還剩 ${power} 張。`},
    {when: ({power}) => !power, say: () => "重新洗牌。功能牌都用完了，接下來只剩普通牌。"},
  ],
  fifteen: [
    {say: () => "救命的功能牌只剩 15 張，用掉就沒有了。"},
    {say: () => "功能牌剩 15 張，用一張就少一張。"},
    {say: () => "小章魚數了數，功能牌還有 15 張，洗牌也不會回來。"},
  ],
  ten: [
    {say: () => "功能牌只剩 10 張，出牌前請多想一下。"},
    {say: () => "功能牌剩 10 張。小章魚八隻手，差一點就拿得完。"},
    {say: () => "還有 10 張功能牌。99 點會越來越難過關。"},
  ],
  five: [
    {say: () => "功能牌只剩 5 張！接近 99 點時，路越來越窄了。"},
    {say: () => "最後 5 張功能牌，用完就不會再有了。"},
    {say: () => "功能牌剩 5 張，小朋友一隻手就數得完。"},
  ],
};
/** Situations that share a subject also share the pause between remarks. */
const ABOUT: Partial<Record<Kind, string>> = {king: "king", still: "full", full: "full", lower: "lower", zero: "zero", early: "zero", target: "target", turn: "turn", close: "close", shuffle: "shuffle"};
/** These speak to whoever is up, so they are over once that one has played. */
const PASSING: Kind[] = ["king", "still", "full", "target", "close"];
/** These name the number of helping cards, which must agree with the one on the table. */
const COUNTING: Kind[] = ["shuffle", "fifteen", "ten", "five"];
const WELCOME: Line<void>[] = [
  {say: () => "歡迎來到九九！桌上點數不能超過 99，接不下去的人就出局。"},
  {say: () => "九九開張！輪流出牌加點數，不能超過 99，最後留下的贏。"},
  {say: () => "四位都坐好了！點數會一路往上爬，沒有牌可以出的就出局。"},
];
const WON: Line<string>[] = [
  {say: (name) => `${name}撐到最後，獲勝！`},
  {say: (name) => `比賽結束！${name}留到最後，獲勝！四位都辛苦了。`},
  {say: (name) => `${name}獲勝！99 點的懸崖邊，今天牠站得最穩。`},
  {say: (name) => `最後留下的是${name}，獲勝！爆米花大家一起吃。`},
];
/** Plays before the octopus comes back to the same subject. */
const PAUSE = 6;

function situationAt(events: Event[], at: number, players: number): Kind | undefined {
  const event = events[at];
  const {position: {total, power_left: power}, card = ""} = event;
  const {total: before, power_left: powerBefore} = events[at - 1].position;
  if (event.action === "out") return (["last", "duel", "three"] as const)[players - outsAt(event).length - 1];
  const rank = rankOf(card);
  if (rank === "K" && before < LIMIT) return "king";
  if (card === "AS") return before >= TENSE ? "zero" : "early";
  if (choice(event).target && total >= TENSE) return "target";
  if (rank === "4" && total >= TENSE) return "turn";
  if (total === LIMIT) return before === LIMIT ? "still" : "full";
  if (total < before && before >= 90) return "lower";
  if (total >= 90 && before < 90) return "close";
  if (total >= TENSE && !events.slice(0, at).some((earlier) => earlier.position.total >= TENSE)) return "tense";
  if (shuffled(events, at)) return "shuffle";
  return power < powerBefore ? ({15: "fifteen", 10: "ten", 5: "five"} as Record<number, Kind>)[power] : undefined;
}

/** The situations told up to a step. One that comes too soon after its subject is left out, and takes no turn. */
function toldBy(events: Event[], step: number, players: number) {
  const told: (Kind | undefined)[] = [];
  const last = new Map<string, number>();
  let plays = 0;
  for (let at = 1; at <= step; at++) {
    if (events[at].action === "play") plays++;
    const kind = tookOver(events[at]) ? undefined : situationAt(events, at, players);
    const about = kind && ABOUT[kind];
    if (about && plays - (last.get(about) ?? -PAUSE) < PAUSE) continue;
    if (about) last.set(about, plays);
    told[at] = kind;
  }
  return told;
}

function factsAt(events: Event[], at: number, names: string[]): Facts {
  const {seat = 1, card = "", position: {seat: next, total, power_left: power}} = events[at];
  const {target} = choice(events[at]);
  return {name: names[seat - 1], next: names[next - 1], target: target ? names[target - 1] : "", total, before: events[at - 1].position.total, card, power};
}

function lineAt(events: Event[], step: number, players: Player[], ended: boolean, match: string) {
  const names = players.map((player) => player.name);
  if (step <= 0) return inTurn(WELCOME, [undefined], match);
  if (ended) return inTurn(WON, [names[events[step].position.winners[0] - 1]], match);
  const told = toldBy(events, step, players.length);
  const remark = (at: number) => takeover(events, at, names, match) || lineFor(SAY, (n) => told[n], (n) => factsAt(events, n, names), at, match);
  const now = remark(step);
  if (now || step < 2) return now;
  const before = told[step - 1];
  if (before && (PASSING.includes(before) || COUNTING.includes(before) && events[step].position.power_left !== events[step - 1].position.power_left)) return "";
  // One step later there is still time to finish reading, unless that step was a long one.
  const since = Date.parse(events[step].at) - Date.parse(events[step - 1].at) - landsAt(events[step - 1]) / 0.03;
  return since <= SAID ? remark(step - 1) : "";
}

function nowLine({events, step, players}: Scene) {
  const plays = events.slice(0, step + 1).filter((event) => event.action === "play").length;
  return `現在是第 ${plays} 手，桌上 ${events[step].position.total} 點，還有 ${players.length - outsAt(events[step]).length} 位在場。接不下去就出局！`;
}

const endingOf = (events: Event[], players: Player[]): Ending => {
  const {winners} = events.at(-1)!.position;
  return {winners, words: tidy(`${players[winners[0] - 1].name} 獲勝！`)};
};

function pose(scene: Scene, seat: number): Pose {
  const {events, step, frame, ended, time, still} = scene;
  if (step <= 0) return waving(time, seat);
  const event = events[step];
  const {position} = event;
  if (ended) return position.winners.includes(seat) ? cheering(time) : {...STILL, ...WATCHING, mood: "happy"};
  const place = outsAt(event).findIndex((out) => out.seat === seat);
  if (event.action === "out" && event.seat === seat && !still && frame < DOWN + 6) return frame < HIT ? {...STILL, mood: "wow", sweat: true} : {...STILL, mood: "wow", arm: 150, armL: 150};
  if (place >= 0) return {...STILL, ...WATCHING, mood: event.action === "out" && event.seat !== seat || totalAt(scene) >= 95 ? "wow" : "ok"};
  if (event.action === "out") return {...STILL, mood: still || frame >= OPEN ? "wow" : "ok"};
  const total = totalAt(scene);
  const arm = event.seat === seat && !still && frame < LAND ? 15 + 85 * Math.min(1, frame / 4) : 15;
  const turn = position.seat === seat && landed(scene) === step;
  if (turn) return {...STILL, arm, mood: total >= 95 ? "wow" : "think", sweat: total >= TENSE};
  return {...STILL, arm, mood: event.seat === seat && total >= TENSE ? "happy" : "ok", sweat: total >= 95};
}

/** Those who are out hold popcorn and enjoy the rest of the game. */
const WATCHING = {arm: 70};
const snack = <g transform="translate(92 -58) scale(1.7)"><Popcorn /></g>;

function stunt({events, step, frame, still, ended}: Scene, seat: number): Stunt | undefined {
  const event = events[step];
  if (step <= 0 || !outsAt(event).some((out) => out.seat === seat)) return undefined;
  const seated: Stunt = {x: 0, y: 0, r: 0, s: 0.84, held: snack};
  if (event.action !== "out" || event.seat !== seat || still || ended) return seated;
  if (frame < HIT) return {x: frame > THROW - 14 ? 3 * Math.sin(frame * 2.4) : 0, y: 0, r: 0, s: 1};
  const flight = (frame - HIT) / (DOWN - HIT);
  const arc = flight * (1 - flight);
  // Above the seat at the top there is no room: straight up would be out of sight.
  const [x, y] = seat === 3 ? [-1320 * arc, -400 * arc] : [0, -1900 * arc];
  if (flight < 1) return {x, y, r: 720 * flight * (seat === 4 ? 1 : -1), s: lerp(1, 0.84, flight)};
  const bounce = clamp01((frame - DOWN) / 12);
  return {...seated, y: -46 * Math.sin(Math.PI * bounce) * (1 - bounce)};
}

type Places = {pile: {x: number; y: number}; deck: {x: number; y: number}; meter: {x: number; y: number; r: number}; power: {x: number; y: number}; ring: {x: number; y: number; rx: number; ry: number}; text: number; word: {x: number; y: number}};
const WIDE_PLACES: Places = {pile: {x: 872, y: 520}, deck: {x: 736, y: 520}, meter: {x: 1062, y: 502, r: 96}, power: {x: 1062, y: 632}, ring: {x: 960, y: 520, rx: 441, ry: 222}, text: 26, word: {x: 872, y: 412}};
const SMALL_PLACES: Places = {pile: {x: 300, y: 262}, deck: {x: 300, y: 400}, meter: {x: 478, y: 262, r: 92}, power: {x: 478, y: 400}, ring: {x: 400, y: 310, rx: 352, ry: 277}, text: 28, word: {x: 545, y: 142}};
/** The players around the table of a phone. */
const BODIES = [{x: 572, y: 546}, {x: 64, y: 360}, {x: 236, y: 96}, {x: 736, y: 360}];
const placesOf = (layout: Layout) => layout === SMALL ? SMALL_PLACES : WIDE_PLACES;

/** Arrows along the edge of the table, running the way the turn goes. */
function Ring({ring, direction, time}: {ring: Places["ring"]; direction: number; time: number}) {
  const count = 16;
  return (
    <g data-direction={direction}>{Array.from({length: count}, (_, n) => {
      const turn = ((n + direction * (time * 0.5 % 1)) / count) * 2 * Math.PI;
      // Seats follow each other clockwise, which on a screen is the way angles grow.
      const [x, y] = [ring.x + ring.rx * Math.cos(turn), ring.y + ring.ry * Math.sin(turn)];
      const angle = Math.atan2(ring.ry * Math.cos(turn), -ring.rx * Math.sin(turn)) * 180 / Math.PI + (direction < 0 ? 180 : 0);
      return <path key={n} d="M-7 -8L5 0L-7 8" transform={`translate(${x} ${y}) rotate(${angle})`} fill="none" stroke="#bff3e0" strokeWidth={5} strokeLinecap="round" strokeLinejoin="round" opacity={0.75} />;
    })}</g>
  );
}

/** The count, inside a ring that is full at 99. */
function Meter({place: {x, y, r}, total, time}: {place: Places["meter"]; total: number; time: number}) {
  const strain = tension(total);
  const beat = time ? Math.max(0, Math.sin(time * (5 + 5 * strain))) ** 4 * strain : 0;
  const shake = time && total >= 90 ? Math.sin(time * 53) * 3 * strain : 0;
  const color = colorOf(total);
  const round = 2 * Math.PI * (r - 9);
  return (
    <G x={x + shake} y={y} s={1 + 0.1 * beat}>
      <circle r={r + 14 + 16 * beat} fill={color} opacity={0.14 + 0.3 * strain} />
      <circle r={r} fill="#1d1838" />
      <circle r={r - 9} fill="none" stroke="#3b3463" strokeWidth={12} />
      <circle r={r - 9} fill="none" stroke={color} strokeWidth={12} strokeLinecap="round" strokeDasharray={`${round * total / LIMIT} ${round}`} transform="rotate(-90)" />
      <T x={0} y={r * 0.33} size={r * 0.98} w={800} fill={total >= TENSE ? color : "#fff4dc"}>{total}</T>
    </G>
  );
}

const Cards = memo(({events, step, frame, still, ended, time, players, layout}: Moment & {ended: boolean; time: number; players: Player[]; layout: Layout}) => {
  const event = events[step];
  const places = placesOf(layout);
  if (!event) return null;
  const position = events[Math.max(0, landed({events, step, frame, still}))].position;
  const size = layout.card * 0.92;
  const resting = (n: number): CardPose => { const lean = askew(n); return {x: places.pile.x + lean.x, y: places.pile.y + lean.y, r: lean.r, s: size, up: 1}; };
  const deck: CardPose = {...places.deck, r: 0, s: layout.hand * 1.15, up: 0};
  const parts: React.ReactNode[] = [];

  // Hands. The loser's lies open for everybody to check.
  const counts: number[] = step === 0 ? [0, 1, 2, 3].map(() => still ? 5 : Math.ceil(5 * clamp01(frame / DEAL))) : [...event.position.card_counts];
  parts.push(<Hands key="hands" counts={counts} layout={layout} />);
  if (event.action === "out") {
    const {cards} = outsAt(event).at(-1)!;
    const small = layout === SMALL;
    const hand = layout.hands[event.seat! - 1];
    // Beside the table's middle there is less room, and on a phone the players sit right below.
    const side = event.seat! % 2 === 0;
    // They also stand at one end of this row, so the cards make room.
    const aside = side ? Math.sign(hand.x - layout.center.x) * (small ? 68 : 16) : small ? event.seat === 1 ? -76 : 76 : 0;
    const spot = {x: hand.x + aside, y: side && small ? 188 : small && event.seat === 3 ? 52 : hand.y};
    const gap = side ? small ? 36 : 50 : small ? 70 : 62;
    const gone = still ? 0 : clamp01((frame - READ) / CLEAR);
    parts.push(<g key="open" data-open={event.seat}>{cards.map((card, n) => {
      const pose = {x: spot.x + (n - 2) * gap, y: spot.y, r: (n - 2) * 3, s: small && !side ? 0.72 : 0.62, up: 1};
      return <MovingCard key={card} card={card} from={inHand(layout, event.seat!)} to={{...pose, o: 1 - gone}} progress={still ? 1 : frame / OPEN} />;
    })}</g>);
  }

  // The pile: plain cards since the last shuffle, and the card played last. A card that helps burns away under the next one.
  const plays = events.map((played, at) => ({played, at})).slice(0, step + 1).filter(({played, at}) => played.action === "play" && at > 0);
  const since = plays.filter(({at}) => at < step).reduce((from, {at}, n) => shuffled(events, at) ? n + 1 : from, 0);
  const newest = plays.at(-1);
  const shown = plays.slice(since).filter(({played, at}) => !helps(played.card!) || at === newest?.at || at === newest!.at - 1 || events[at + 1]?.action === "out" && at === newest!.at - 2).slice(-PILE - 1);
  const gather = event.action === "play" && shuffled(events, step) && !still ? clamp01((frame - LAND - ROLL) / GATHER) : 0;
  for (const {played, at} of shown) {
    const card = played.card!;
    const current = at === step;
    const burning = helps(card) && at !== newest!.at;
    const burnt = burning ? still ? 1 : clamp01(frame / (LAND + 4)) : 0;
    if (burnt >= 1) continue;
    const rest = resting(at);
    parts.push(<g key={`${at}`} data-card={current ? card : undefined}>{burning ?
      <MovingCard card={card} from={rest} to={{...rest, y: rest.y! - 46, s: size * 0.86, o: 0}} progress={burnt} glow="#ff8a3c" /> : gather && !helps(card) ?
        <MovingCard card={card} from={rest} to={{...deck, o: 0.2}} progress={gather} /> :
        <MovingCard card={card} from={inHand(layout, played.seat!)} to={rest} progress={current && !still ? frame / LAND : 1} arc={40} glow={current && helps(card) && (still || frame >= LAND) ? "#ffc862" : undefined} />}</g>);
  }

  // How much is left: the draw pile and the cards that help.
  const left: number = position.draw_left;
  parts.push(<g key="deck" data-left={left}>{left > 0 && <>{[0, 1, 2].filter((n) => left > n * 6).map((n) => <G key={n} x={deck.x + n * 3} y={deck.y - n * 4} s={deck.s}><Card /></G>)}</>}
    <T x={places.deck.x} y={places.deck.y + 78} size={places.text} fill="#fff4dc" stroke="#174c40" sw={6}>{`牌堆 ${left}`}</T></g>);
  parts.push(<T key="power" x={places.power.x} y={places.power.y + (layout === SMALL ? 78 : 10)} size={places.text} fill="#ffc862" stroke="#174c40" sw={6}>{`功能牌剩 ${position.power_left}`}</T>);

  if (event.action === "play" && (still || frame >= LAND)) {
    const rise = still ? 1 : clamp01((frame - LAND) / 6);
    parts.push(<T key="effect" x={places.word.x} y={places.word.y - 8 * rise} size={layout.popup * (rankOf(event.card!) === "5" ? 0.5 : 0.74)} fill={helps(event.card!) ? "#ffc862" : "#fff4dc"} stroke="#17343a" sw={12} o={rise}>{effect(event, players)}</T>);
  }
  return <g>{parts}{layout !== SMALL && <Count events={events} step={step} frame={frame} still={still} ended={ended} time={time} layout={layout} />}</g>;
});

/** The count, on its way to a loser as well, and the word that they are out. On a phone it lies over the players, who tumble across it. */
function Count({events, step, frame, still, ended, time, layout}: Moment & {ended: boolean; time: number; layout: Layout}) {
  const event = events[step];
  if (!event) return null;
  const places = placesOf(layout);
  const small = layout === SMALL;
  const out = event.action === "out";
  const total = totalAt({events, step, frame, still});
  const word = small && event.seat === 3 ? {x: 690, y: 192, size: 60} : {x: small && event.seat === 4 ? 460 : places.word.x, y: places.word.y, size: layout.popup * 0.9};
  let thrown: React.ReactNode;
  if (out && !still && frame >= THROW && frame < HIT + 5) {
    const go = clamp01((frame - THROW) / (HIT - THROW));
    // A phone has no room behind the hands: there it flies at the player, clear of the open cards, and shrinks.
    const goal = small ? BODIES[event.seat! - 1] : layout.hands[event.seat! - 1];
    const far = small ? go : go * 1.25;
    const [x, y] = [lerp(places.meter.x, goal.x, far), lerp(places.meter.y, goal.y, far)];
    thrown = <G x={x} y={y} s={small ? 1 - 0.35 * go : 1 + 0.5 * go} r={go * 360}><T x={0} y={places.meter.r * 0.33} size={places.meter.r * 0.98} w={800} fill="#ff5d6c" stroke="#3a1a30" sw={14}>{outsAt(event).at(-1)!.total}</T></G>;
  }
  return (
    <g>
      {/* Once it is over the light is on the winner, who may sit right behind the word. */}
      {out && !ended && (still || frame >= OPEN) && <T x={word.x} y={word.y} size={word.size} fill="#ff8d98" stroke="#3a1a30" sw={12}>出局！</T>}
      {!small && thrown}
      <g data-total={total}><Meter place={places.meter} total={total} time={time} /></g>
      {small && thrown}
    </g>
  );
}

/** Where the board with the cards that still help stands, beside whoever is up. */
const BOARDS = [{x: 1290, y: 806}, {x: 548, y: 306}, {x: 728, y: 186}, {x: 1372, y: 306}];
const CLOSE = 97;
const RANKS = ["♠A", "4", "5", "10", "J", "Q", "K", "A", "2"];
const kindOf = (card: string) => card === "AS" ? "♠A" : rankOf(card);

/**
 * The cards that still fit and how many of each may be in a hand or the draw pile,
 * worked out from what everybody has seen: the hands stay secret.
 */
function saviours(events: Event[], step: number) {
  const {total} = events[step].position;
  let shuffle = step;
  while (shuffle > 0 && !shuffled(events, shuffle)) shuffle--;
  const seen = (rank: string, from: number) => events.slice(from, step + 1)
    .flatMap((event) => event.action === "out" ? outsAt(event).at(-1)!.cards : event.card ? [event.card] : [])
    .filter((card) => kindOf(card) === rank).length;
  // Helping cards burn for good. Plain ones come back with each shuffle, along with the card played just before it.
  return RANKS.map((rank) => {
    const plain = rank === "A" || rank === "2";
    if (plain && total + (rank === "A" ? 1 : 2) > LIMIT) return {rank, left: 0};
    return {rank, left: (rank === "♠A" ? 1 : rank === "A" ? 3 : 4) - seen(rank, plain ? shuffle + 1 : 1)};
  }).filter(({left}) => left > 0);
}

/** The cards that would save whoever is up, once the count is so high that few do. */
function chances({events, step, ended, ...rest}: Scene) {
  const event = events[step];
  if (step <= 0 || ended || event.action !== "play" || landed({events, step, ...rest}) !== step || event.position.total < CLOSE) return;
  return saviours(events, step);
}
const labelOf = (fits: {rank: string; left: number}[]) => fits.map(({rank, left}) => `${rank}x${left}`).join(" ");

function Board({scene}: {scene: Scene}) {
  const fits = chances(scene);
  if (!fits) return null;
  const {x, y} = BOARDS[scene.events[scene.step].position.seat - 1];
  const columns = fits.length > 5 ? Math.ceil(fits.length / 2) : fits.length;
  const rows = fits.length > 5 ? 2 : fits.length ? 1 : 0;
  const [width, height] = [218, rows ? 68 + 64 * rows : 46];
  const pitch = Math.min(50, (width - 8) / columns);
  return (
    <g data-fits={labelOf(fits)} transform={`translate(${x} ${y}) scale(1.32)`}>
      <rect x={-width / 2} y={-height / 2} width={width} height={height} rx={16} fill="#fff4dc" stroke="#ffc862" strokeWidth={4} />
      <T x={0} y={-height / 2 + 31} size={22} fill="#5b3a4d">{rows ? "還沒出現的救命牌" : "能救命的牌用完了"}</T>
      {rows > 0 && <T x={0} y={-height / 2 + 54} size={18} fill="#a3486a">有一張就能過關</T>}
      {fits.map(({rank, left}, n) => {
        const row = Math.floor(n / columns);
        const count = row ? fits.length - columns : columns;
        return (
          <G key={rank} x={(n % columns - (count - 1) / 2) * pitch} y={-height / 2 + 92 + row * 62}>
            <rect x={-20} y={-29} width={40} height={57} rx={7} fill="#fff" stroke="#c9a7b4" strokeWidth={2} />
            <T x={0} y={-3} size={rank.length > 1 ? 21 : 27} w={800} fill="#2a2140">{rank}</T>
            <T x={0} y={20} size={16} w={800} fill="#a3486a">{`${left} 張`}</T>
          </G>
        );
      })}
    </g>
  );
}

/** The same on a phone, in a line of its own: beside a player it would seem to belong to the neighbour. */
function Chances({scene}: {scene: Scene}) {
  const fits = chances(scene);
  return (
    <div className="chances">{fits && <div data-fits={labelOf(fits)}>
      <strong>{fits.length ? "還沒出現的救命牌，有一張就能過關" : "能救命的牌用完了"}</strong>
      <ul>{fits.map(({rank, left}) => <li key={rank}><b>{rank}</b>{left} 張</li>)}</ul>
    </div>}</div>
  );
}

/** Everybody still in shares the best place so far, so only those who are out have one. */
function placeOf(scene: Scene, seat: number) {
  const seen = scene.events[Math.max(0, scene.ended || scene.step < 0 ? scene.step : landed({...scene, frame: scene.events[scene.step]?.action === "out" && scene.frame >= OPEN ? READ : scene.frame}))];
  const at = outsAt(seen).findIndex((out) => out.seat === seat);
  if (at >= 0) return scene.players.length - at;
  return scene.ended ? 1 : 0;
}

function statusOf(scene: Scene) {
  const {events, step, players, ended} = scene;
  if (step <= 0) return step < 0 ? "即將開始" : "發牌";
  const plays = events.slice(0, step + 1).filter((event) => event.action === "play").length;
  if (ended) return `共 ${plays} 手`;
  const event = events[step];
  const name = (seat: number) => players[seat - 1].name;
  if (event.action === "out") return `第 ${plays} 手 · ${name(event.seat!)} 出局`;
  return `第 ${plays} 手 · ${landed(scene) === step ? `輪到 ${name(event.position.seat)}` : `${name(event.seat!)} 出牌`}`;
}

const setting = ({scene, line: remark}: View): Setting => {
  const {events, step, frame, still, ended, time, players} = scene;
  const event = events[step];
  const revealed = event?.action === "out" && !still && frame >= OPEN && frame < READ;
  const line = revealed ? `${players[event.seat! - 1].name}手上每一張都會超過 ${LIMIT}，出局！` : remark;
  const total = totalAt(scene);
  const strain = ended ? 0 : tension(total);
  const pulse = time ? 0.75 + 0.25 * Math.sin(time * (5 + 5 * strain)) : 1;
  // Whoever plays until the card lies, and a loser for as long as the status line names them.
  const turn = step <= 0 ? 0 : ended ? event.position.winners[0] : event.action !== "out" && landed(scene) === step ? event.position.seat : event.seat!;
  const active = ended ? 0 : turn;
  return {
    name: "ninetynine", label: `九九牌桌，目前 ${total} 點`, scene, line, excited: ended || total >= 90 && event?.action !== "out" || event?.action === "out" && frame >= HIT, status: statusOf(scene),
    pose: (seat) => pose(scene, seat),
    stunt: (seat) => stunt(scene, seat),
    lit: turn,
    plate: (seat) => {
      const place = placeOf(scene, seat);
      if (!place) return {label: active === seat ? "輪到這位" : "還在場", body: null, className: active === seat ? "active" : ""};
      return {label: `第 ${place} 名`, body: <><i>第</i><b>{place}</b><i>名</i></>, className: place === 1 ? "active" : "out"};
    },
    cloth: (layout) => <Ring ring={placesOf(layout).ring} direction={scene.events[Math.max(0, landed(scene))]?.position.direction ?? 1} time={time} />,
    cards: (layout) => <Cards events={events} step={step} frame={frame} still={still} ended={ended} time={time} players={players} layout={layout} />,
    above: (layout) => <>
      {/* The table hides the pool of light at the feet of the seat behind it. */}
      {turn === 3 && layout !== SMALL && <ellipse cx={960} cy={300} rx={176} ry={26} fill="#fff1c4" opacity={0.5} />}
      {layout === SMALL ? <Count events={events} step={step} frame={frame} still={still} ended={ended} time={time} layout={layout} /> : <Board scene={scene} />}
    </>,
    place: (layout) => ({scene: <><Island />{layout !== SMALL && <><Lights time={time} /><Tower close={!ended && total >= 90} /></>}</>, table: <Table small={layout === SMALL} />}),
    note: <Chances scene={scene} />,
    mood: <div className="tension" aria-hidden="true" style={{opacity: strain * pulse}} />,
  };
};
const Wide = (view: View) => <WideTable {...setting(view)} />;
const Small = (view: View) => <SmallTable {...setting(view)} />;
const Mini = ({scene}: {scene: Scene}) => (
  <MiniTable players={scene.players} cards={(layout) => { const {cloth, cards, above} = setting({scene, line: ""}); return <>{cloth?.(layout)}{cards(layout)}{above?.(layout)}</>; }} scores={scene.players.map((_, at) => { const place = placeOf(scene, at + 1); return place ? `第 ${place} 名` : "在場"; })} />
);

export const ninetynine: Game = {
  title: "九九", goal: "輪流出牌加點數，桌上不能超過 99；接不下去就出局，最後留下的人贏。", framesOf: framesAt, cues: ninetynineCues({LAND, ROLL, OPEN, HIT, DOWN}),
  progress: (aired) => `已播 ${aired - 1} 步`, tally: TALLY.ninetynine, landed: (scene) => landed(scene), lineAt, nowLine, endingOf, Wide, Small, Mini,
  describe(event, players) {
    const name = event.seat ? players[event.seat - 1].name : "";
    if (event.action === "out") return `最後一步：${name} 出局，手牌是${outsAt(event).at(-1)!.cards.map(cardName).join("、")}`;
    return event.action === "play" ? `最後一步：${name} 打出${cardName(event.card!)}，${effect(event, players)}，桌上 ${event.position.total} 點` : "";
  },
};
