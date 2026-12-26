import React from "react";
import type {Player} from "./feed";
import type {Scene} from "./game";
import {T, clamp01, easeOutCubic, lerp} from "./kit/util";
import type {Look} from "./look";

/** The last picture is left alone for a moment before anything is announced. */
export const BREATH = 600;
/** After that, in milliseconds: the winner from close by, points that still change, and then the places. */
export const NEAR = 1400;
const OTHERS = 1600;
const TAKER = 2150;
const ROLL = 500;
export const ROLLED = TAKER + ROLL;
const PAPER = 3400;

type End = Pick<Scene, "ended" | "after" | "still">;
/** Points on their way from what was taken to what counts: first everybody else, then whoever took everything. */
export function rolling(from: number[], to: number[], {after = Infinity}: End): number[] {
  const taker = from.indexOf(Math.max(...from));
  return from.map((points, at) => Math.round(lerp(points, to[at], clamp01((after - (at === taker ? TAKER : OTHERS)) / ROLL))));
}

const chance = (n: number) => { const x = Math.sin(n * 127.1 + 11.7) * 43758.5453; return x - Math.floor(x); };
const Paper = ({ms, colors}: {ms: number; colors: string[]}) => (
  <svg className="paper" viewBox="0 0 1000 1000" preserveAspectRatio="none" aria-hidden="true">{Array.from({length: 70}, (_, n) => {
    const fall = ms / (1400 + chance(n) * 1400) - chance(n + 300) * 0.35;
    const all = [...colors, "#ffc862", "#fff8ea", "#b9a7e8"];
    return fall > 0 && fall < 1.05 && <rect key={n} x={-6} y={-4} width={12} height={8} fill={all[n % all.length]} transform={`translate(${chance(n + 100) * 1000 + Math.sin(ms / 260 + n) * 18} ${fall * 1000}) rotate(${ms / 3.5 + n * 57})`} />;
  })}</svg>
);

/** Big words across the stage, the same everywhere in the park. */
export function Shout({ms, words, more, seat, middle}: {ms: number; words: string; more?: string; /** Who won alone and must stay in view. */ seat?: number; /** Play goes on, so nobody at the table may be covered. */ middle?: boolean}) {
  if (ms < 0 || ms > NEAR) return null;
  const size = Math.min(150, 960 / Math.max(1, words.length)) * lerp(0.5, 1, easeOutCubic(clamp01(ms / 220)));
  return (
    <svg className={middle ? "shouted middle" : "shouted"} data-seat={seat} viewBox="0 0 1000 300" aria-hidden="true" opacity={clamp01((NEAR - ms) / 200)}>
      <T x={500} y={170} size={size} fill="#ffc862" stroke="#3a1a30" sw={22}>{words}</T>
      {more && <T x={500} y={262} size={Math.min(64, 1000 / more.length)} fill="#fff4dc" stroke="#3a1a30" sw={14} o={clamp01((ms - 220) / 180)}>{more}</T>}
    </svg>
  );
}

export type Ending = {winners: number[]; words: string; more?: string; /** The points that count; only where a table of places says more than the board. */ points?: number[]; /** The lowest wins. */ low?: boolean; /** Points still change after the last move. */ rolls?: boolean; /** What made this match worth watching, if anything did. With a seat it stands under that player's place. */ story?: {say: string; seat?: number}[]};

/** How a match closes: what it came to, paper in the winner's colour, and the places. */
export function Finale({scene, ending, players, looks}: {scene: End; ending: Ending; players: Player[]; looks: Look[]}) {
  if (!scene.ended) return null;
  const {after = Infinity, still} = scene;
  const {winners, words, more, points, story = []} = ending;
  const settled = after >= (ending.rolls ? ROLLED + 100 : NEAR + 300);
  const open = story.filter(({seat}) => !seat);
  const places = points && players.map((player, at) => ({player, at, points: points[at]})).sort((a, b) => (ending.low ? a.points - b.points : b.points - a.points) || Number(winners.includes(b.at + 1)) - Number(winners.includes(a.at + 1)));
  return (
    <>
      {!still && after < PAPER && winners.length > 0 && <Paper ms={after} colors={winners.map((seat) => looks[seat - 1].color)} />}
      {!still && <Shout ms={after} words={words} more={more} seat={winners.length === 1 ? winners[0] : undefined} />}
      {places && settled && <ol className="places">{places.map(({player, at, points: count}) => (
        <li key={at}><b>{places.filter((other) => (ending.low ? other.points < count : other.points > count) || other.points === count && winners.includes(other.at + 1) && !winners.includes(at + 1)).length + 1}</b><i style={{background: looks[at].color}} /><span>{player.name}</span><em>{count} 分</em>{story.filter(({seat}) => seat === at + 1).map(({say}) => <p key={say} className="story">{say}</p>)}</li>
      ))}</ol>}
      {open.length > 0 && settled && <div className="story">{open.map(({say}) => <p key={say}>{say}</p>)}</div>}
    </>
  );
}

/** Instead of the number of moves, once the match is over. */
export const nextLine = (seconds?: number) => seconds === undefined || seconds <= 0 ? "" : seconds <= 90 ? `下一場 ${Math.ceil(seconds)} 秒後開始` : `下一場約 ${Math.ceil(seconds / 60)} 分鐘後開始`;
