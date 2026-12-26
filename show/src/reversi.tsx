import {TALLY} from "./tally";
import React, {memo} from "react";
import {Board, CellFrame, Disc} from "./kit/board";
import {Bulbs, Burst, CastleHall, THROW_FROM} from "./kit/scenes";
import {START, legalMoves} from "./kit/reversi";
import type {Color, Move, Pt} from "./kit/reversi";
import {lerp} from "./kit/util";
import type {Event, Player} from "./feed";
import {latest} from "./game";
import type {Game, Scene, View} from "./game";
import {Finale, nextLine} from "./finale";
import type {Ending} from "./finale";
import {drawn, said, welcome, won} from "./kinds/reversi";
import {looksOf} from "./look";
import {Camera, momentLine, stale, closeness} from "./moments";
import {Outlook} from "./outlook";
import {Host, Plate, Robot, STILL, cheering, waving, tidy} from "./parts";
import type {Pose} from "./parts";
import {takeover, tookOver} from "./takeover";
import {inTurn, lineFor} from "./turns";

export const THROW = 9;
/** Frames between the landing and the first turn, for one turn, and at most between the first and the last. */
const PAUSE = 4;
const TURN = 9;
const SPREAD = 16;
const LEAD = 8;
const CLIMAX = 8;
const BIG = 7;
const STEADY = 6;
const CORNERS = ["1,1", "8,1", "1,8", "8,8"];
const COLORS: Color[] = ["B", "W"];
type Moment = Pick<Scene, "events" | "step" | "frame">;

const placed = (event?: Event) => !!event?.move?.piece;
const passed = (event?: Event) => !!event?.move && !event.move.piece;
const inCorner = (event: Event) => placed(event) && CORNERS.includes(`${event.move!.to.x},${event.move!.to.y}`);
/** One line of discs after the other, each from the new disc outwards. */
const flipsOf = (event: Event): Pt[] => {
  const {x, y} = event.move!.to;
  const line = ([a, b]: Pt) => Math.atan2(b - y, a - x);
  return (event.flipped ?? []).map(({x: a, y: b}): Pt => [a, b]).sort((a, b) => line(a) - line(b) || reach(event, a) - reach(event, b));
};
const isBig = (event?: Event) => (event?.flipped?.length ?? 0) >= BIG;
const reach = (event: Event, [x, y]: Pt) => Math.max(Math.abs(x - event.move!.to.x), Math.abs(y - event.move!.to.y));
/** When each disc begins to turn, in frames after the new one has landed. Many discs follow each other faster, so that every move fits in its time. */
const startsOf = (count: number) => Array.from({length: count}, (_, n) => PAUSE + n * Math.min(4, SPREAD / Math.max(1, count - 1)));
/** The frames at which the discs show their other side; the sound uses them too. */
export const turnsOf = (event: Event) => startsOf(event.flipped?.length ?? 0).map((start) => THROW + start + TURN / 2);
/** Frames from the throw until the last disc has turned. */
export const framesOf = (event: Event) => placed(event) ? THROW + Math.max(7, ...startsOf(event.flipped?.length ?? 0).map((start) => start + TURN)) : 0;
/** Faces, words and what follows from the board wait until the last disc has turned. */
const landed = ({events, step, frame}: Moment) => step <= 0 || !placed(events[step]) || frame >= framesOf(events[step]) ? step : step - 1;
const scoresAt = (scene: Moment): [number, number] => scene.events[landed(scene)]?.position.scores ?? [2, 2];
/** The number of discs of each colour that can be seen: every disc counts from the moment it shows its other side. */
export function countsAt(scene: Moment): [number, number] {
  const {events, step, frame} = scene;
  const event = events[step];
  if (landed(scene) === step || frame < THROW) return scoresAt(scene);
  const turned = turnsOf(event).filter((at) => frame >= at).length;
  return scoresAt(scene).map((count, at) => at === event.seat! - 1 ? count + 1 + turned : count - turned) as [number, number];
}
/** Whose turn it is on screen: the next player only once every disc has turned, and nobody while somebody passes. */
const turnOf = ({events, step, frame}: Moment): number => !events[step] || passed(events[step]) || events[step].position.result || frame < framesOf(events[step]) ? 0 : events[step].position.seat ?? 0;

const leaderAt = (events: Event[], at: number) => Math.sign(events[at].position.scores[0] - events[at].position.scores[1]);
/** Early leads swap almost every move, so only the end of a steady one is news. */
const overtaken = (events: Event[], at: number) => at > 20 && leaderAt(events, at) !== 0 &&
  Array.from({length: STEADY}, (_, back) => leaderAt(events, at - 1 - back)).every((side) => side === -leaderAt(events, at));

function happened(events: Event[], at: number): keyof typeof said | undefined {
  const event = events[at];
  if (tookOver(event)) return;
  if (event.opening) return at === 1 ? "opening" : undefined;
  if (passed(event)) return "pass";
  if (inCorner(event)) return "corner";
  if (isBig(event)) return "flips";
  if (overtaken(events, at)) return "lead";
}

function tell(events: Event[], at: number, names: string[]) {
  const {seat = 1, flipped, position: {scores, board}} = events[at];
  const own = events.slice(0, at + 1).filter((event) => event.seat === seat);
  return {
    name: names[seat - 1], other: names[2 - seat], count: flipped?.length ?? 0, most: Math.max(...scores), least: Math.min(...scores),
    leads: at > 0 && leaderAt(events, at - 1) * leaderAt(events, at) < 0, passes: own.filter(passed).length, corners: own.filter(inCorner).length,
    full: [board[0][0], board[0][7], board[7][0], board[7][7]].every((disc) => disc !== "."),
  };
}

function remark(events: Event[], at: number, names: string[], match: string): string {
  const event = events[at];
  const line = momentLine(event, names) || lineFor(said, (step) => happened(events, step), (step) => tell(events, step, names), at, match);
  const {seat, board, result} = event.position;
  if (line || result || !seat || legalMoves(board, COLORS[seat - 1]).length) return line;
  // The board already shows that the next player has nowhere to go. Told only with the pass itself, it would come a whole move late.
  return remark([...events.slice(0, at + 1), {at: "", seat, move: {to: {x: 0, y: 0}}, position: event.position}], at + 1, names, match);
}

// Built only from moves already shown, so every viewer reads the same line and no result leaks.
function lineAt(events: Event[], step: number, players: Player[], ended: boolean, match: string) {
  const names = players.map((player) => player.name);
  if (step <= 0) return inTurn(welcome, [{black: names[0], white: names[1]}], match);
  if (ended) {
    const {scores, winner} = events[step].position;
    const score = {most: Math.max(...scores), least: Math.min(...scores)};
    return winner ? inTurn(won, [{...score, name: names[winner - 1]}], match) : inTurn(drawn, [score], match);
  }
  return latest(step, 1, (at) => takeover(events, at, names, match) || (stale(events[at], step - at) ? "" : remark(events, at, names, match)));
}

function nowLine({events, step, players}: Scene) {
  const [black, white] = events[step].position.scores;
  return `現在是第 ${step} 步，${black === white ? "雙方一樣多" : `${players[black > white ? 0 : 1].name} 領先`}。最後棋子多的贏！`;
}

/** Squares still free, once there are only a few. */
const LAST = 5;
function lastSquares(scene: Scene) {
  const [black, white] = scoresAt(scene);
  const free = 64 - black - white;
  return !scene.ended && free > 0 && free <= LAST ? `最後 ${free} 格` : "";
}

function pose(scene: Scene, seat: number): Pose {
  const {events, step, frame, ended, time} = scene;
  if (step <= 0) return waving(time, seat);
  const event = events[step];
  const {winner, board} = event.position;
  if (ended) return !winner ? {...STILL, mood: "ok"} : winner === seat ? cheering(time) : {...STILL, mood: "wow"};
  const scores = scoresAt(scene);
  const lead = seat === 1 ? scores[0] - scores[1] : scores[1] - scores[0];
  const own = event.seat === seat;
  const arm = !own || !placed(event) || frame >= THROW + 4 ? 15 : frame < THROW ? 15 + 90 * Math.min(1, frame / 5) : 105 - 22 * (frame - THROW);
  if (isBig(event) && landed(scene) === step) return {...STILL, arm, mood: own ? "greedy" : "wow"};
  const tense = Math.abs(lead) <= LEAD && board.join("").split(".").length - 1 <= CLIMAX;
  const mood = lead >= LEAD ? "happy" : turnOf(scene) === seat ? tense ? "angry" : "think" : lead <= -LEAD ? "sad" : "ok";
  return {...STILL, arm, mood, sweat: lead <= -LEAD};
}

const Hall = memo(CastleHall);
const Lights = memo(Bulbs);

export const Table = memo(({events, step, frame, small}: Moment & {small: boolean}) => {
  const event = events[step];
  if (step <= 0 || !placed(event)) return <Board size={800} cells={event?.position.board ?? START} legs={!small} />;
  const color = COLORS[event.seat! - 1];
  const from: Pt = small ? [color === "B" ? 150 : 650, -160] : [...THROW_FROM[color]];
  const {x, y} = event.move!.to;
  const move: Move = {x, y, color, flips: flipsOf(event), starts: startsOf(event.flipped?.length ?? 0), from};
  return (
    <Board size={800} cells={events[step - 1].position.board} move={move} progress={Math.max(0.0001, frame / framesOf(event))} legs={!small}>
      {frame >= THROW + 4 && <CellFrame x={x} y={y} />}
      <Burst x={(x - 0.5) * 100} y={(y - 0.5) * 100} progress={(frame - THROW) / 16} />
    </Board>
  );
});

function Side({scene, seat}: {scene: Scene; seat: number}) {
  const count = countsAt(scene)[seat - 1];
  return (
    <Plate player={scene.players[seat - 1]} className={`seat-${seat}`} label={`${seat === 1 ? "黑棋" : "白棋"} ${count} 顆`}>
      <svg viewBox="-50 -52 100 104" aria-hidden="true"><circle r={44} fill="none" stroke="#fff4dc" strokeWidth={5} cy={-2} /><Disc color={COLORS[seat - 1]} /></svg>
      <b>{count}</b>
      <Outlook cells={scene.events[landed(scene)]?.position.board ?? START} color={COLORS[seat - 1]} ended={scene.ended} />
    </Plate>
  );
}

function statusOf(scene: Scene) {
  const {events, step, players, ended} = scene;
  if (step <= 0) return "即將開始";
  if (ended) return nextLine(scene.next) || `共 ${step} 步`;
  const next = turnOf(scene);
  const mover = events[step].seat;
  return [`第 ${step} 步`, next ? `輪到 ${players[next - 1].name}` : mover && `${players[mover - 1].name} ${passed(events[step]) ? "停一手" : "下棋"}`].filter(Boolean).join(" · ");
}

/** How much larger the wide board gets: as wide as the space between the players. */
const NEARER = 1.18;

const hostLook = (scene: Scene, small: boolean): [number, number] => small ? [0, 1] : [(turnOf(scene) || scene.events[scene.step]?.seat) === 2 ? 1 : -1, 0.8];

/** The octopus jumps with its words, once the move is over. */
const excited = (scene: Scene) => scene.ended || landed(scene) === scene.step && (!!scene.events[scene.step]?.moment || isBig(scene.events[scene.step]));

/** So many discs behind makes a comeback, and so few between the two make a close match. */
const BEHIND = 10;
const CLOSE = 4;
function storyOf(events: Event[], players: Player[]) {
  const {scores, winner} = events.at(-1)!.position;
  if (!winner) return [];
  const behind = Math.max(...events.map(({position: {scores: now}}) => now[2 - winner] - now[winner - 1]));
  return [
    behind >= BEHIND && `${players[winner - 1].name} 最多落後 ${behind} 顆，最後逆轉！`,
    Math.abs(scores[0] - scores[1]) <= CLOSE && `${players[2 - winner].name} 只差最後一手，下次再來！`,
  ].flatMap((say) => say ? [{say: tidy(say)}] : []);
}

function endingOf(events: Event[], players: Player[]): Ending {
  const {scores, winner} = events.at(-1)!.position;
  return {
    winners: winner ? [winner] : [], words: winner ? tidy(`${players[winner - 1].name} 獲勝！`) : "平手！", more: `${Math.max(...scores)} 比 ${Math.min(...scores)}`,
    story: storyOf(events, players),
  };
}
const End = ({scene}: {scene: Scene}) => scene.ended ? <Finale scene={scene} ending={endingOf(scene.events, scene.players)} players={scene.players} looks={looksOf(scene.players)} /> : null;

function Wide({scene, line}: View) {
  const {events, step, frame, time} = scene;
  const looks = looksOf(scene.players);
  const size = 0.7625 * lerp(1, NEARER, scene.ended ? 0 : closeness(scene));
  return (
    <div className="stage wide reversi">
      {/* Only the board comes nearer during a match, downwards and between the players, so it never reaches the octopus or the scores. */}
      <Camera scene={scene} x={960} y={540} zoom={1} spots={[[375, 650], [1545, 650]]}>
      <svg viewBox="0 0 1920 1080" aria-hidden="true"><Hall bulbs={false} /></svg>
      <svg className="lights" viewBox="0 0 1920 240" aria-hidden="true"><Lights y={78} time={Math.floor(time * 6) / 6} /></svg>
      <svg viewBox="0 0 1920 1080" role="img" aria-label="黑白棋棋盤">
        <g className="cells" transform={`translate(${960 - 400 * size} 196) scale(${size})`}><Table events={events} step={step} frame={frame} small={false} /></g>
      </svg>
      {[1, 2].map((seat) => (
        <svg key={seat} className={`robot robot-${seat}`} viewBox="-210 -460 420 490" aria-hidden="true">
          <Robot look={looks[seat - 1]} pose={pose(scene, seat)} seat={seat} time={time} scale={1.5} flip={seat === 2} />
        </svg>
      ))}
      <Side scene={scene} seat={1} />
      <Side scene={scene} seat={2} />
      <p className="status">{tidy(statusOf(scene))}</p>
      {lastSquares(scene) && <p key={lastSquares(scene)} className="last">{lastSquares(scene)}</p>}
      </Camera>
      <Host line={line} look={hostLook(scene, false)} excited={excited(scene)} time={time} />
      <End scene={scene} />
    </div>
  );
}

function Small({scene, line}: View) {
  const {events, step, frame, time} = scene;
  const looks = looksOf(scene.players);
  const row = (seat: number) => (
    <div className="row">
      <svg viewBox="-125 -285 250 295" aria-hidden="true"><Robot look={looks[seat - 1]} pose={pose(scene, seat)} seat={seat} time={time} /></svg>
      <Side scene={scene} seat={seat} />
    </div>
  );
  return (
    <div className="stage small reversi">
      <svg className="hall" viewBox="0 0 1920 1080" preserveAspectRatio="xMidYMid slice" aria-hidden="true"><Hall /></svg>
      <Host line={line} look={hostLook(scene, true)} excited={excited(scene)} time={time} />
      <div className="pair">{row(1)}{row(2)}</div>
      <p key={lastSquares(scene)} className={lastSquares(scene) ? "status last" : "status"}>{lastSquares(scene) || tidy(statusOf(scene))}</p>
      <svg className="board" viewBox="-50 -50 900 900" role="img" aria-label="黑白棋棋盤"><Table events={events} step={step} frame={frame} small /></svg>
      <End scene={scene} />
    </div>
  );
}

function Mini({scene}: {scene: Scene}) {
  const {events, step, frame, players} = scene;
  return (
    <>
      <svg viewBox="-50 -50 900 900" aria-hidden="true"><Table events={events} step={step} frame={frame} small /></svg>
      <ul>{countsAt(scene).map((count, at) => <li key={at}><i className={at ? "white" : "black"} /><span>{players[at].name}</span><b>{count}</b></li>)}</ul>
    </>
  );
}

export const reversi: Game = {
  title: "黑白棋", goal: "夾住對手的棋子就能翻成自己的，最後棋子多的贏。",
  early: {goal: "現在棋子多還不算贏，搶到角落、能下的地方多，才比較有利。", until: 40}, progress: (aired) => `第 ${aired - 1} 步`, tally: TALLY.reversi, framesOf, landed, scores: countsAt, lineAt, nowLine, endingOf, Wide, Small, Mini,
  describe: (event) => placed(event) ? `最後一步：${event.seat === 1 ? "黑" : "白"}棋下在第 ${event.move!.to.x} 欄第 ${event.move!.to.y} 列，翻了 ${event.flipped?.length ?? 0} 顆` : "",
};
