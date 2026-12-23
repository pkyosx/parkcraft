import React, {memo} from "react";
import {MovingCard} from "./kit/cards";
import type {CardPose} from "./kit/cards";
import {T, clamp01, lerp} from "./kit/util";
import {Hands, MiniTable, SmallTable, WideTable, inFront, inHand} from "./cardtable";
import type {Layout, Setting} from "./cardtable";
import type {Event, Player} from "./feed";
import {latest, takeover} from "./game";
import type {Game, Scene, View} from "./game";
import {STILL, cheering, waving} from "./parts";
import type {Pose} from "./parts";

const DEAL = 24;
const PASS = 20;
const LAND = 10;
const SHOW = 36;
const COLLECT = 13;
const HEAVY = 4;
type Play = {seat: number; card: string};
type Moment = Pick<Scene, "events" | "step" | "frame" | "still">;

const suits: Record<string, string> = {C: "梅花", D: "方塊", S: "黑桃", H: "紅心"};
const cardName = (card: string) => suits[card.slice(-1)] + card.slice(0, -1);
const trickOf = (event?: Event) => event?.action === "play" ? event.position.trick as {number: number; plays: Play[]; winner?: number; points: number} : undefined;
const closing = (event: Event) => !!trickOf(event)?.winner;
const lastPass = (event: Event) => event.action === "pass" && event.position.phase === "playing";

function framesOf(event: Event) {
  if (event.action === "deal") return DEAL;
  if (event.action === "pass") return lastPass(event) ? PASS + LAND : PASS;
  return closing(event) ? SHOW + COLLECT : LAND + 2;
}
/** A trick counts once its cards have reached the winner. */
const landed = ({events, step, frame, still}: Moment) => step <= 0 || still || frame >= (closing(events[step]) ? SHOW + 8 : LAND) ? step : step - 1;
const pointsAt = (scene: Scene): number[] => {
  const position = scene.events[landed(scene)]?.position;
  return (scene.ended && position.scores) || (position?.points_taken ?? [0, 0, 0, 0]);
};

function lineAt(events: Event[], step: number, players: Player[], ended: boolean) {
  const names = players.map((player) => player.name);
  if (step <= 0) return "歡迎來到傷心小棧！收到的分數越少越好。";
  if (ended) {
    const {scores, winners, points_taken: taken} = events[step].position;
    const moon = taken.indexOf(26);
    if (moon >= 0) return `${names[moon]} 收下全部分牌，自己記 0 分，其他三家各記 26 分！`;
    return `比賽結束！${winners.map((seat: number) => names[seat - 1]).join("、")} 只拿 ${Math.min(...scores)} 分，${winners.length > 1 ? "並列第一" : "獲勝"}！`;
  }
  return latest(step, 1, (at) => {
    const event = events[at];
    const name = names[(event.seat ?? 1) - 1];
    if (takeover(event, name)) return takeover(event, name);
    if (event.action === "pass") return at === 1 ? "先各傳三張牌給左邊的化身。" : "";
    if (event.card === "2C") return `${name} 有梅花 2，由它先出牌。`;
    const trick = trickOf(event);
    if (trick?.winner) {
      const winner = names[trick.winner - 1];
      if (trick.plays.some((play) => play.card === "QS")) return `${winner} 收下黑桃 Q，一次多 ${trick.points} 分！`;
      const all = event.position.points_taken[trick.winner - 1];
      if (trick.points && all >= 13 && all === event.position.points_taken.reduce((sum: number, points: number) => sum + points, 0)) {
        return `分牌都在 ${winner} 手上，全部收齊就會變成 0 分！`;
      }
      if (trick.points >= HEAVY) return `${winner} 這一墩收了 ${trick.points} 分。`;
    }
    if (event.position.hearts_broken && !events[at - 1].position.hearts_broken) return `${name} 打出${event.card === "QS" ? "黑桃 Q" : "第一張紅心"}，之後可以先出紅心了。`;
    return "";
  });
}

function pose(scene: Scene, seat: number): Pose {
  const {events, step, frame, ended, time, still} = scene;
  if (step <= 0) return waving(time, seat);
  const event = events[step];
  if (ended) return event.position.winners.includes(seat) ? cheering(time) : {...STILL, mood: event.position.scores[seat - 1] === Math.max(...event.position.scores) ? "sad" : "ok"};
  const acting = event.seat === seat && !still && frame < LAND;
  const arm = acting ? 15 + 85 * Math.min(1, frame / 4) : 15;
  const trick = trickOf(event);
  if (trick?.winner && trick.points && (still || frame >= SHOW)) {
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

const Cards = memo(({events, step, frame, still, layout}: Moment & {layout: Layout}) => {
  const event = events[step];
  const {hands, center} = layout;
  const hand = (seat: number): CardPose => inHand(layout, seat);
  const slot = (seat: number): CardPose => inFront(layout, seat);
  const trick = trickOf(event);
  const parts: React.ReactNode[] = [<Hands key="hands" counts={handsAt({events, step, frame, still})} layout={layout} />];
  if (event?.action === "pass" && !(still && lastPass(event))) {
    event.position.passed.forEach((passed: boolean, at: number) => {
      if (!passed) return;
      const to = hands[(at + 1) % 4];
      const rest = {x: lerp(to.x, center.x, 0.34), y: lerp(to.y, center.y, 0.34), r: to.r, s: layout.hand * 1.2, up: 0};
      const merge = lastPass(event) ? clamp01((frame - PASS) / LAND) : 0;
      for (let n = 0; n < 3; n++) {
        const sideways = (n - 1) * 34;
        const spot = to.r % 180 ? {...rest, y: rest.y + sideways} : {...rest, x: rest.x + sideways};
        const moving = event.seat === at + 1 && !still;
        parts.push(merge ? <MovingCard key={`pass${at}${n}`} from={spot} to={{...to, s: layout.hand, up: 0, o: 0}} progress={merge} /> :
          <MovingCard key={`pass${at}${n}`} from={{...hands[at], s: layout.hand, up: 0}} to={spot} progress={moving ? (frame - n * 3) / 14 : 1} arc={50} />);
      }
    });
  }
  if (trick) {
    const gather = still ? 0 : clamp01((frame - SHOW) / COLLECT);
    trick.plays.forEach(({seat, card}, at) => {
      const current = at === trick.plays.length - 1 && !still;
      const glow = trick.winner === seat && (still || frame >= LAND + 4) ? "#ffc862" : undefined;
      if (trick.winner && gather >= 1) return;
      parts.push(<g key={card} data-card={card} data-seat={seat}>{trick.winner && gather > 0 ?
        <MovingCard card={card} from={slot(seat)} to={{...hands[trick.winner - 1], s: 0.25, up: 1, o: 0}} progress={gather} glow={glow} /> :
        <MovingCard card={card} from={hand(seat)} to={slot(seat)} progress={current ? frame / LAND : 1} glow={glow} />}</g>);
    });
    if (trick.winner && trick.points > 0 && (still || frame >= SHOW + 6 && !(event.position.phase === "complete" && gather >= 1))) {
      const {x, y} = hands[trick.winner - 1];
      const rise = still ? 1 : clamp01((frame - SHOW - 6) / 8);
      parts.push(<T key="points" x={lerp(x, center.x, 0.42)} y={lerp(y, center.y, 0.42) + layout.popup / 3 - 14 * rise} size={layout.popup} fill={trick.points >= 13 ? "#ff8d98" : "#ffc862"} stroke="#3a1a30" sw={12} o={rise}>{`+${trick.points}`}</T>);
    }
  }
  return <g>{parts}</g>;
});

function statusOf(scene: Scene) {
  const {events, step, players, ended, frame, still} = scene;
  if (step <= 0) return step < 0 ? "即將開始" : "發牌";
  if (ended) return "共 13 墩";
  const event = events[step];
  const next = still || frame >= framesOf(event) ? event.position.seat : 0;
  const name = (seat: number) => players[seat - 1].name;
  if (event.action === "pass") return next ? `第 1 墩 · 輪到 ${name(next)}` : "傳牌";
  const trick = trickOf(event)!;
  const doing = trick.winner && (still || frame >= LAND + 4) ? `${name(trick.winner)} 收下這一墩` : next ? `輪到 ${name(next)}` : `${name(event.seat!)} 出牌`;
  return `第 ${trick.number} 墩 · ${doing}`;
}

const heavy = (event?: Event) => (trickOf(event)?.points ?? 0) >= 13;

const setting = ({scene, line}: View): Setting => {
  const {events, step, frame, still, ended} = scene;
  return {
    name: "hearts", label: "傷心小棧牌桌", scene, line, excited: ended || heavy(events[step]), status: statusOf(scene),
    pose: (seat) => pose(scene, seat),
    plate: (seat) => {
      const points = pointsAt(scene)[seat - 1];
      return {label: `${points} 分`, body: <><b>{points}</b><i>分</i></>};
    },
    cards: (layout) => <Cards events={events} step={step} frame={frame} still={still} layout={layout} />,
  };
};
const Wide = (view: View) => <WideTable {...setting(view)} />;
const Small = (view: View) => <SmallTable {...setting(view)} />;
const Mini = ({scene}: {scene: Scene}) => <MiniTable players={scene.players} cards={setting({scene, line: ""}).cards} scores={pointsAt(scene)} />;

export const hearts: Game = {
  title: "傷心小棧", goal: "收到紅心和黑桃 Q 會加分，分數最少的贏。", framesOf,
  progress: (aired) => aired < 6 ? "傳牌中" : `第 ${Math.ceil((aired - 5) / 4)} 墩`, tally: (score) => `${score} 分`, landed: (scene) => landed(scene), scores: pointsAt, lineAt, Wide, Small, Mini,
  describe: (event, players) => event.action === "play" ? `最後一步：${players[event.seat! - 1].name} 打出${cardName(event.card!)}` : "",
};
