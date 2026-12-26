import {TALLY} from "./tally";
import React, {memo} from "react";
import {MovingCard} from "./kit/cards";
import type {CardPose} from "./kit/cards";
import {T, clamp01, lerp} from "./kit/util";
import {Hands, MiniTable, SmallTable, WideTable, inFront, inHand} from "./cardtable";
import type {Layout, Setting} from "./cardtable";
import {OpenHands, isOpen, useFaces} from "./openhands";
import type {Event, Player} from "./feed";
import {Finale, Shout, nextLine, rolling} from "./finale";
import type {Ending} from "./finale";
import {latest} from "./game";
import {moon, said, tiebreak, tied, welcome, won} from "./kinds/hearts";
import {looksOf} from "./look";
import type {Game, Scene, View} from "./game";
import {momentLine, paceOf, shared, stale} from "./moments";
import {STILL, cheering, tidy, waving} from "./parts";
import type {Pose} from "./parts";
import {takeover, tookOver} from "./takeover";
import {inTurn, lineFor} from "./turns";

const DEAL = 24;
export const PASS = 20;
export const LAND = 10;
const SHOW = 36;
/** At half speed, or before any heart is out, the cards need not lie there as long. */
const SHOW_CLOSE = 24;
const RISE = 8;
const COLLECT = 13;
const HEAVY = 4;
/** So many points in one hand, and nobody else has any: the same as moonFrom in moments.go. */
const CHALLENGE = 20;
type Play = {seat: number; card: string};
type Moment = Pick<Scene, "events" | "step" | "frame" | "still">;

const suits: Record<string, string> = {C: "梅花", D: "方塊", S: "黑桃", H: "紅心"};
const cardName = (card: string) => suits[card.slice(-1)] + card.slice(0, -1);
const trickOf = (event?: Event) => event?.action === "play" ? event.position.trick as {number: number; plays: Play[]; winner?: number; points: number} : undefined;
const closing = (event: Event) => !!trickOf(event)?.winner;
export const lastPass = (event: Event) => event.action === "pass" && event.position.phase === "playing";

/** When the cards of a finished trick set off, and when they are with the winner. */
export const leaves = (event: Event) => event.moment?.close || !event.position.hearts_broken ? SHOW_CLOSE : SHOW;
export const reached = (event: Event) => leaves(event) + COLLECT;

function framesOf(event: Event) {
  if (event.action === "deal") return DEAL;
  if (event.action === "pass") return lastPass(event) ? PASS + LAND : 0;
  return closing(event) ? reached(event) + RISE : LAND + 2;
}
/** A trick counts once its cards have reached the winner. Only then do faces change, and the octopus speaks after the points. */
const landed = ({events, step, frame, still}: Moment) => step <= 0 || still || frame >= (closing(events[step]) ? reached(events[step]) : LAND) ? step : step - 1;
const remarked = (scene: Scene) => closing(scene.events[scene.step] ?? {} as Event) && !scene.still && scene.frame < framesOf(scene.events[scene.step]) ? scene.step - 1 : landed(scene);
export const pointsAt = (scene: Scene): number[] => {
  const position = scene.events[landed(scene)]?.position;
  return scene.ended && position.scores ? rolling(position.points_taken, position.scores, scene) : position?.points_taken ?? [0, 0, 0, 0];
};
/** Somebody who had every point so far and was announced, and the step at which another player got in between. */
export function challengeAt(events: Event[], step: number) {
  let from = step;
  while (from >= 0 && events[from].moment?.kind !== "moon") from--;
  if (from < 0) return;
  const {seat} = events[from].moment!;
  const failed = events.findIndex(({position: {points_taken: taken}}, at) => at > from && at <= step && taken.some((points: number, other: number) => other !== seat - 1 && points));
  return {seat, points: events[step].position.points_taken[seat - 1] as number, failed: failed < 0 ? undefined : failed};
}
/** How long a failed challenge stays on the name plate. */
const FAILED = 4;

/** Of players with the same points, the one with the most tricks wins. */
function extraTricks({tricks}: {tricks: number[]}) {
  const [first, second] = [...tricks].sort((a, b) => b - a);
  return first - second;
}

const sum = (points: number[]) => points.reduce((total, some) => total + some, 0);
/** The seat that has every point so far and enough of them to be after all 26, or 0. */
const challengerAt = ({position: {points_taken: taken}}: Event) => 1 + taken.findIndex((points: number) => points >= CHALLENGE && points === sum(taken));

function happened(events: Event[], at: number): keyof typeof said | undefined {
  const event = events[at];
  if (tookOver(event)) return;
  if (event.action === "pass") return at === 4 ? "pass" : undefined;
  if (event.action !== "play") return;
  if (event.card === "2C") return "clubs";
  const {winner, points, plays} = trickOf(event)!;
  if (winner && points) {
    const {points_taken: taken} = event.position;
    const challenger = challengerAt(events[at - 1]);
    if (challenger && challenger !== winner) return "broken";
    if (taken[winner - 1] === 26) return "all";
    // Whoever has every point may want them, so this comes before the queen.
    if (taken[winner - 1] >= 13 && taken[winner - 1] === sum(taken)) return "near";
    if (plays.some(({card}) => card === "QS")) return "queen";
    if (points >= HEAVY) return "heavy";
  }
  const unlocked = event.position.hearts_broken && !events[at - 1].position.hearts_broken;
  if (event.card === "QS") return unlocked ? "unlocked" : "queen_out";
  return unlocked ? "heart" : undefined;
}

function tell(events: Event[], at: number, names: string[]) {
  const {seat = 1, position} = events[at];
  const {winner = 0, points = 0} = trickOf(events[at]) ?? {};
  return {
    name: names[seat - 1], taker: names[winner - 1], count: points, total: sum(position.points_taken), challenger: names[challengerAt(events[Math.max(0, at - 1)]) - 1],
    heavies: events.filter((event, step) => step <= at && trickOf(event)?.winner === winner && happened(events, step) === "heavy").length,
  };
}

function lineAt(events: Event[], step: number, players: Player[], ended: boolean, match: string) {
  const names = players.map((player) => player.name);
  // Whoever sees four open hands for the first time may think that the players see them too.
  if (step <= 0) return events[0]?.hands && isOpen() ? "歡迎來到傷心小棧！你看得到大家的牌，牠們只看得到自己的。" : inTurn(welcome, [undefined], match);
  if (ended) {
    const {scores, winners, points_taken: taken, tie} = events[step].position;
    const all = taken.indexOf(26);
    if (all >= 0) return inTurn(moon, [{name: names[all]}], match);
    const points = Math.min(...scores);
    if (tie && winners.length === 1) {
      const equal = [winners[0], ...tie.seats.filter((seat: number) => seat !== winners[0])].map((seat) => names[seat - 1]);
      return inTurn(tiebreak, [{name: equal[0], names: equal.join("、"), points, extra: extraTricks(tie)}], match);
    }
    return winners.length > 1 ? inTurn(tied, [{names: winners.map((seat: number) => names[seat - 1]).join("、"), points}], match) : inTurn(won, [{name: names[winners[0] - 1], points}], match);
  }
  return latest(step, 1, (at) => takeover(events, at, names, match) || (stale(events[at], step - at) ? "" :
    momentLine(events[at], names) || lineFor(said, (n) => happened(events, n), (n) => tell(events, n, names), at, match)));
}

function pose(scene: Scene, seat: number): Pose {
  const {events, step, frame, ended, time, still} = scene;
  if (step <= 0) return waving(time, seat);
  const event = events[step];
  if (ended) return event.position.winners.includes(seat) ? cheering(time) : {...STILL, mood: "wow"};
  // Everybody looks up when the queen of spades falls.
  if (event.moment?.kind === "queen_out" && (still || frame >= LAND - 2)) return {...STILL, mood: "wow", hop: !still && event.seat !== seat ? 14 * Math.sin(Math.PI * clamp01((frame - LAND + 2) / 6)) : 0};
  // Whoever takes everything is as puzzled as the others are shocked.
  if (shared(event) && landed(scene) === step) {
    const passed = still ? 0 : (scene.since - reached(event) / 0.03 / paceOf(event)) * 0.03 * paceOf(event) - (seat % 4) * 2;
    if (event.moment!.seat === seat) return {...STILL, mood: "think", puzzled: true, arm: 118 + (time ? 9 * Math.sin(time * 6) : 0), armL: 118 - (time ? 9 * Math.sin(time * 6) : 0)};
    return {...STILL, mood: "wow", sweat: true, armL: 70, arm: 70, hop: still ? 0 : 30 * Math.abs(Math.sin(Math.PI * clamp01(passed / 14) * 2))};
  }
  const acting = event.seat === seat && !still && frame < LAND;
  const arm = acting ? 15 + 85 * Math.min(1, frame / 4) : 15;
  const trick = trickOf(event);
  if (trick?.winner && trick.points && landed(scene) === step) {
    if (trick.winner === seat) return {...STILL, arm, mood: trick.points >= 13 ? "wow" : "sad", sweat: trick.points >= HEAVY};
    return {...STILL, arm, mood: trick.points >= 13 ? "happy" : "ok"};
  }
  const points = pointsAt(scene);
  const worst = points[seat - 1] >= 8 && points[seat - 1] === Math.max(...points);
  const thinking = event.position.seat === seat && (still || frame >= framesOf(event));
  return {...STILL, arm, mood: thinking ? "think" : worst ? "sad" : "ok", sweat: worst};
}

function handsAt({events, step, frame, still}: Moment): number[] {
  const event = events[step];
  if (step < 0) return [0, 0, 0, 0];
  if (step === 0) return [0, 1, 2, 3].map(() => still ? 13 : Math.ceil(13 * clamp01(frame / DEAL)));
  if (event.action === "pass" && !(lastPass(event) && (still || frame >= PASS))) return event.position.passed.map((passed: boolean) => passed ? 10 : 13);
  return event.position.card_counts;
}

/** What everybody holds, as far as the server tells, and while the cards are being passed also which ones. */
export function heldAt({events, step, frame, still}: Moment): {hands: string[][]; sent?: string[][]} | undefined {
  let from = step;
  while (from >= 0 && !events[from].hands) from--;
  if (from < 0) return;
  const event = events[step];
  const hands = events[from].hands!;
  if (step === 0) return {hands: hands.map((cards) => still ? cards : cards.slice(0, Math.ceil(13 * clamp01(frame / DEAL))))};
  if (lastPass(event) && from === step && !still && frame < PASS + LAND) {
    const dealt = events[0].hands ?? hands;
    const sent = dealt.map((cards, at) => cards.filter((card) => !hands[at].includes(card)));
    return {sent, hands: dealt.map((cards, at) => cards.filter((card) => !sent[at].includes(card)))};
  }
  const played = new Set(events.slice(from + 1, step + 1).map(({card}) => card));
  return {hands: hands.map((cards) => cards.filter((card) => !played.has(card)))};
}
const queen = (card: string) => card === "QS";
const counts = (card: string) => card === "QS" || card.endsWith("H");

const Cards = memo(({events, step, frame, still, ended, layout}: Moment & Pick<Scene, "ended"> & {layout: Layout}) => {
  const event = events[step];
  const {hands, center} = layout;
  const faces = useFaces();
  const held = faces && step >= 0 ? heldAt({events, step, frame, still}) : undefined;
  const hand = (seat: number): CardPose => held ? {...layout.open[seat - 1], r: 0, s: layout.hand, up: 1} : inHand(layout, seat);
  const slot = (seat: number): CardPose => inFront(layout, seat);
  const trick = trickOf(event);
  const parts: React.ReactNode[] = [held ? <OpenHands key="hands" hands={held.hands} rows={layout.open} few={layout.few ? counts : undefined} special={queen} /> : <Hands key="hands" counts={handsAt({events, step, frame, still})} layout={layout} />];
  if (event?.action === "pass" && !(still && lastPass(event))) {
    event.position.passed.forEach((passed: boolean, at: number) => {
      if (!passed) return;
      const to = hands[(at + 1) % 4];
      const near = held?.sent ? 0.5 : 0.34;
      const rest = {x: lerp(to.x, center.x, near), y: lerp(to.y, center.y, near), r: to.r, s: layout.hand * 1.2, up: 0};
      const merge = lastPass(event) ? clamp01((frame - PASS) / LAND) : 0;
      for (let n = 0; n < 3; n++) {
        const card = held?.sent?.[at][n];
        const sideways = (n - 1) * (!card ? 34 : to.r % 180 ? 82 : 60);
        const spot = to.r % 180 ? {...rest, y: rest.y + sideways} : {...rest, x: rest.x + sideways};
        const moving = lastPass(event) && !still;
        // Open cards stay upright, to be read on their way.
        const lie = card ? {r: 0, up: 1} : {up: 0};
        parts.push(merge ? <MovingCard key={`pass${at}${n}`} card={card} from={{...spot, ...lie}} to={{...to, s: layout.hand, ...lie, o: 0}} progress={merge} /> :
          <MovingCard key={`pass${at}${n}`} card={card} from={{...hands[at], s: layout.hand, ...lie}} to={{...spot, ...lie}} progress={moving ? (frame - n * 3) / 14 : 1} arc={50} />);
      }
    });
  }
  if (trick) {
    const gather = still ? 0 : clamp01((frame - leaves(event)) / COLLECT);
    trick.plays.forEach(({seat, card}, at) => {
      const current = at === trick.plays.length - 1 && !still;
      const glow = trick.winner === seat && (still || frame >= LAND + 4) ? "#ffc862" : undefined;
      if (trick.winner && gather >= 1) return;
      parts.push(<g key={card} data-card={card} data-seat={seat}>{trick.winner && gather > 0 ?
        <MovingCard card={card} from={slot(seat)} to={{...hands[trick.winner - 1], s: 0.25, up: 1, o: 0}} progress={gather} glow={glow} /> :
        <MovingCard card={card} from={hand(seat)} to={slot(seat)} progress={current ? frame / LAND : 1} glow={glow} />}</g>);
    });
    if (trick.winner && trick.points > 0 && !ended && (still || frame >= reached(event))) {
      const {x, y} = hands[trick.winner - 1];
      const rise = still ? 1 : clamp01((frame - reached(event)) / RISE);
      parts.push(<T key="points" x={lerp(x, center.x, 0.42)} y={lerp(y, center.y, 0.42) + layout.popup / 3 - 14 * rise} size={layout.popup} fill={trick.points >= 13 ? "#ff8d98" : "#ffc862"} stroke="#3a1a30" sw={12} o={rise}>{`+${trick.points}`}</T>);
    }
  }
  return <g>{parts}</g>;
});

function statusOf(scene: Scene) {
  const {events, step, players, ended, frame, still} = scene;
  if (step <= 0) return step < 0 ? "即將開始" : "發牌";
  if (ended) return nextLine(scene.next) || "共 13 墩";
  const event = events[step];
  const next = still || frame >= framesOf(event) ? event.position.seat : 0;
  const name = (seat: number) => players[seat - 1].name;
  if (event.action === "pass") return next ? `第 1 墩 · 輪到 ${name(next)}` : "傳牌";
  const trick = trickOf(event)!;
  const doing = trick.winner && (still || frame >= LAND + 4) ? `${name(trick.winner)} 收下這一墩` : next ? `輪到 ${name(next)}` : `${name(event.seat!)} 出牌`;
  return `第 ${trick.number} 墩 · ${doing}`;
}

function nowLine({events, step, players}: Scene) {
  const {points_taken: taken} = events[step].position;
  const trick = trickOf(events[step]), most = Math.max(...taken);
  const all = most && taken.filter(Boolean).length === 1;
  return trick ? `現在是第 ${trick.number} 墩，${most ? all ? `分牌都在 ${players[taken.indexOf(most)].name} 手上` : `${players[taken.indexOf(most)].name} 收了最多，有 ${most} 分` : "還沒有人收到分數"}。分數越少越好！` : "";
}

const heavy = (event?: Event) => (trickOf(event)?.points ?? 0) >= 13;

/** With more points than this between the first two, no single trick decided the match. */
const CLOSE = 5;
/** The last trick without which the second would not have been behind. Of several in second place, the one listed first. */
function storyOf(events: Event[]) {
  const {scores, points_taken: taken} = events.at(-1)!.position;
  const [first, second] = [...scores].sort((a, b) => a - b);
  const gap = second - first;
  if (!gap || gap > CLOSE || taken.includes(26)) return [];
  const seat: number = scores.indexOf(second) + 1;
  const trick = events.map(trickOf).filter((some) => some?.winner === seat && some.points >= gap).at(-1);
  if (!trick) return [];
  const what = trick.plays.some(({card}) => card === "QS") ? "張黑桃 Q" : trick.points === 1 ? "張紅心" : ` ${trick.points} 分`;
  return [{seat, say: `只差 ${gap} 分，差在第 ${trick.number} 墩那${what}`}];
}

function endingOf(events: Event[], players: Player[]): Ending {
  const {scores, winners, points_taken: taken, tie} = events.at(-1)!.position;
  const names = winners.map((seat: number) => players[seat - 1].name).join("、");
  const moon = taken.includes(26);
  return {winners, points: scores, low: true, rolls: moon, story: storyOf(events), words: tidy(moon ? "全部收齊！" : `${names} ${winners.length > 1 ? "並列第一！" : "獲勝！"}`), more: tidy(moon ? `${names} 收下全部 26 分` : tie && winners.length === 1 ? `同分，多收 ${extraTricks(tie)} 墩` : `只拿 ${Math.min(...scores)} 分`)};
}

const setting = ({scene, line}: View): Setting => {
  const {events, step, frame, still, ended, players} = scene;
  const told = landed(scene);
  const challenge = ended ? undefined : challengeAt(events, told);
  const failing = challenge?.failed === step && told === step;
  return {
    name: "hearts", label: "傷心小棧牌桌", scene, line, excited: ended || remarked(scene) === step && (!!events[step]?.moment || heavy(events[step])), status: statusOf(scene),
    pose: (seat) => pose(scene, seat),
    plate: (seat) => {
      const points = pointsAt(scene)[seat - 1];
      const note = challenge?.seat !== seat ? "" : challenge.failed === undefined ? `全收挑戰 ${challenge.points}／26` : told - challenge.failed < FAILED ? "挑戰失敗！" : "";
      return {label: [`${points} 分`, note].filter(Boolean).join("，"), body: <><b>{points}</b><i>分</i>{note && <em className="challenge">{note}</em>}</>};
    },
    cards: (layout) => <Cards events={events} step={step} frame={frame} still={still} ended={ended} layout={layout} />,
    over: ended ? <Finale scene={scene} ending={endingOf(events, players)} players={players} looks={looksOf(players)} /> :
      failing && !still ? <Shout ms={scene.since - reached(events[step]) / 0.03 / paceOf(events[step])} words="挑戰失敗！" middle /> : undefined,
  };
};
const Wide = (view: View) => <WideTable {...setting(view)} />;
const Small = (view: View) => <SmallTable {...setting(view)} />;
const Mini = ({scene}: {scene: Scene}) => <MiniTable players={scene.players} cards={setting({scene, line: ""}).cards} scores={pointsAt(scene)} />;

export const hearts: Game = {
  title: "傷心小棧", goal: "紅心每張 1 分，黑桃 Q 13 分，分數最少的贏。26 分全收，反而算 0 分！", framesOf,
  progress: (aired) => aired < 6 ? "傳牌中" : `第 ${Math.ceil((aired - 5) / 4)} 墩`, tally: TALLY.hearts, landed: remarked, scores: pointsAt, lineAt, nowLine, endingOf, Wide, Small, Mini,
  describe: (event, players) => event.action === "play" ? `最後一步：${players[event.seat! - 1].name} 打出${cardName(event.card!)}` : "",
};
