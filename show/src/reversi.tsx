import React, {memo} from "react";
import {Board, CellFrame, Disc} from "./kit/board";
import {Bulbs, Burst, CastleHall, THROW_FROM} from "./kit/scenes";
import {START} from "./kit/reversi";
import type {Color, Move, Pt} from "./kit/reversi";
import type {Event, Player} from "./feed";
import {latest, takeover} from "./game";
import type {Game, Scene, View} from "./game";
import {looksOf} from "./look";
import {Host, Plate, Robot, STILL, cheering, waving} from "./parts";
import type {Pose} from "./parts";

const THROW = 9;
const LEAD = 8;
const CLIMAX = 8;
const BIG = 7;
const STEADY = 6;
const CORNERS = ["1,1", "8,1", "1,8", "8,8"];
const COLORS: Color[] = ["B", "W"];
type Moment = Pick<Scene, "events" | "step" | "frame">;

const placed = (event?: Event) => !!event?.move?.piece;
const flipsOf = (event: Event): Pt[] => (event.flipped ?? []).map(({x, y}) => [x, y]);
const isBig = (event?: Event) => (event?.flipped?.length ?? 0) >= BIG;
const reach = (event: Event, [x, y]: Pt) => Math.max(Math.abs(x - event.move!.to.x), Math.abs(y - event.move!.to.y));
/** Frames from the throw until the last disc has turned. */
const framesOf = (event: Event) => placed(event) ? THROW + Math.max(7, ...flipsOf(event).map((at) => 12 + 3 * reach(event, at))) : 0;
const landed = ({events, step, frame}: Moment) => step <= 0 || !placed(events[step]) || frame >= THROW + 6 ? step : step - 1;
const countsAt = (scene: Moment): [number, number] => scene.events[landed(scene)]?.position.scores ?? [2, 2];
/** Whose turn it is on screen: the next player only once every disc has turned. */
const turnOf = ({events, step, frame}: Moment): number => !events[step] || frame < framesOf(events[step]) ? 0 : events[step].position.seat ?? 0;

// Built only from moves already shown, so every viewer reads the same line and no result leaks.
function lineAt(events: Event[], step: number, players: Player[], ended: boolean) {
  const names = players.map((player) => player.name);
  if (step <= 0) return `歡迎來到黑白棋島！${names[0]} 執黑先下，${names[1]} 執白。`;
  const leader = (at: number) => Math.sign(events[at].position.scores[0] - events[at].position.scores[1]);
  if (ended) {
    const {scores: [black, white], winner} = events[step].position;
    return winner ? `比賽結束！${names[winner - 1]} 以 ${Math.max(black, white)} 比 ${Math.min(black, white)} 獲勝！` : `比賽結束！${black} 比 ${white}，雙方平手！`;
  }
  return latest(step, 1, (at) => {
    const event = events[at];
    const name = names[(event.seat ?? 1) - 1];
    if (takeover(event, name)) return takeover(event, name);
    if (event.opening) return at === 1 ? "開局先由系統隨機下幾步。" : "";
    if (event.move && !event.move.piece) return `${name} 無棋可下，停一手。`;
    if (isBig(event)) return `${name} 一口氣翻了 ${event.flipped!.length} 顆！`;
    if (event.move && CORNERS.includes(`${event.move.to.x},${event.move.to.y}`)) return `${name} 拿下角落！`;
    // Early leads swap almost every move, so only the end of a steady one is news.
    const ahead = leader(at);
    if (at <= 20 || !ahead || !Array.from({length: STEADY}, (_, back) => leader(at - 1 - back)).every((side) => side === -ahead)) return "";
    const {scores} = event.position;
    return `棋子數換 ${names[ahead > 0 ? 0 : 1]} 領先，${Math.max(...scores as number[])} 比 ${Math.min(...scores as number[])}。`;
  });
}

function pose(scene: Scene, seat: number): Pose {
  const {events, step, frame, ended, time} = scene;
  if (step <= 0) return waving(time, seat);
  const event = events[step];
  const {winner, board} = event.position;
  if (ended) return !winner ? {...STILL, mood: "ok"} : winner === seat ? cheering(time) : {...STILL, mood: "sad"};
  const scores = countsAt(scene);
  const lead = seat === 1 ? scores[0] - scores[1] : scores[1] - scores[0];
  const own = event.seat === seat;
  const arm = !own || !placed(event) || frame >= THROW + 4 ? 15 : frame < THROW ? 15 + 90 * Math.min(1, frame / 5) : 105 - 22 * (frame - THROW);
  if (isBig(event) && frame >= THROW + 6) return {...STILL, arm, mood: own ? "greedy" : "wow"};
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
  const move: Move = {x, y, color, flips: flipsOf(event), from};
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
    </Plate>
  );
}

function statusOf(scene: Scene) {
  const {events, step, players, ended} = scene;
  if (step <= 0) return "即將開始";
  if (ended) return `共 ${step} 步`;
  const next = turnOf(scene);
  const mover = events[step].seat;
  return [`第 ${step} 步`, next ? `輪到 ${players[next - 1].name}` : mover && `${players[mover - 1].name} 下棋`].filter(Boolean).join(" · ");
}

const hostLook = (scene: Scene, small: boolean): [number, number] => small ? [0, 1] : [(turnOf(scene) || scene.events[scene.step]?.seat) === 2 ? 1 : -1, 0.8];

function Wide({scene, line}: View) {
  const {events, step, frame, time, ended} = scene;
  const looks = looksOf(scene.players);
  return (
    <div className="stage wide reversi">
      <svg viewBox="0 0 1920 1080" aria-hidden="true"><Hall bulbs={false} /></svg>
      <svg className="lights" viewBox="0 0 1920 240" aria-hidden="true"><Lights y={78} time={Math.floor(time * 6) / 6} /></svg>
      <svg viewBox="0 0 1920 1080" role="img" aria-label="黑白棋棋盤">
        <g transform="translate(655 196) scale(.7625)"><Table events={events} step={step} frame={frame} small={false} /></g>
      </svg>
      {[1, 2].map((seat) => (
        <svg key={seat} className={`robot robot-${seat}`} viewBox="-210 -460 420 490" aria-hidden="true">
          <Robot look={looks[seat - 1]} pose={pose(scene, seat)} seat={seat} time={time} scale={1.5} flip={seat === 2} />
        </svg>
      ))}
      <Host line={line} look={hostLook(scene, false)} excited={ended || isBig(events[step])} time={time} />
      <Side scene={scene} seat={1} />
      <Side scene={scene} seat={2} />
      <p className="status">{statusOf(scene)}</p>
    </div>
  );
}

function Small({scene, line}: View) {
  const {events, step, frame, time, ended} = scene;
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
      <Host line={line} look={hostLook(scene, true)} excited={ended || isBig(events[step])} time={time} />
      <div className="pair">{row(1)}{row(2)}</div>
      <p className="status">{statusOf(scene)}</p>
      <svg className="board" viewBox="-50 -50 900 900" role="img" aria-label="黑白棋棋盤"><Table events={events} step={step} frame={frame} small /></svg>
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
  title: "黑白棋", goal: "夾住對手的棋子就能翻成自己的，最後棋子多的贏。", progress: (aired) => `第 ${aired - 1} 步`, tally: (score) => `${score} 顆`, framesOf, landed, scores: countsAt, lineAt, Wide, Small, Mini,
  describe: (event) => placed(event) ? `最後一步：${event.seat === 1 ? "黑" : "白"}棋下在第 ${event.move!.to.x} 欄第 ${event.move!.to.y} 列，翻了 ${event.flipped?.length ?? 0} 顆` : "",
};
