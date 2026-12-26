import React, {useEffect, useRef, useState} from "react";
import type {Event} from "./feed";
import {lineOf} from "./game";
import type {Game, Scene} from "./game";
import {kindOf, paceOf} from "./moments";
import type {Moment} from "./moments";
import {Share, playersOf, useRecord} from "./record";

export type Shot = {/** The step to remember, or the last one for the result. */ step: number; from: number; /** How long each step before it is shown. */ pace: number; title: string; start: number; end: number};

const PICKED = 3;
/** Most steps pass quickly; the one to remember plays as it did live. */
const INTRO = 2000;
/** Before it, three cards of the same trick, or one whole move. */
const CARD_IN = 400;
const MOVE_IN = 1200;
/** The octopus speaks last, about 2.5 seconds in, and has to be read. */
const REMEMBER = 4300;
const RESULT = 4500;
const FADE = 220;

const worth = (moment: Moment, late: number) => {
  const {weight = 0, led} = kindOf(moment)!;
  return weight + (led ? 0 : (moment.count ?? 0) / 5) + (moment.lead && moment.kind !== "lead" ? 3 : 0) + 2 * late;
};

/** The move after which the winner stayed ahead until the end. Only somebody who knows the whole match can tell.
 * Games that count nothing before the end have no such move. */
export function decisive(events: Event[]): {step: number; moment: Moment} | undefined {
  const {winner, winners, scores} = events.at(-1)!.position;
  const won: number[] = winners ?? (winner ? [winner] : []);
  // Taking everything turns the points around at once; that has a moment of its own.
  if (won.length !== 1 || events.some(({moment}) => moment?.kind === "moon_done")) return;
  const before = events.at(-2)?.position;
  if (!before?.points_taken && !before?.scores) return;
  const seat = won[0];
  const ahead = ({position}: Event) => {
    const now: number[] | undefined = position.points_taken ?? position.scores;
    return !!now && now.every((points, at) => at === seat - 1 || (position.points_taken ? points > now[seat - 1] : points < now[seat - 1]));
  };
  let step = events.length - 1;
  while (step > 0 && ahead(events[step - 1])) step--;
  // Somebody who led from early on was never in danger.
  if (!ahead(events[step]) || step < events.length / 2) return;
  return {step, moment: {...events[step].moment, kind: "decisive", seat, score: [scores[seat - 1], ...scores.filter((_: number, at: number) => at !== seat - 1)]}};
}

/** Up to three things to remember, in the order in which they happened. A match with fewer gets a shorter recap. */
export function highlights(events: Event[]): {step: number; moment: Moment}[] {
  const last = events.length - 1;
  const end = decisive(events);
  return events
    .flatMap((event, step) => {
      const moment = step === end?.step ? end.moment : event.moment;
      return moment && kindOf(moment)?.weight ? [{step, moment, worth: worth(moment, step / last)}] : [];
    })
    .sort((a, b) => b.worth - a.worth).slice(0, PICKED).sort((a, b) => a.step - b.step).map(({step, moment}) => ({step, moment}));
}

export function shotsOf(events: Event[]): Shot[] {
  let at = 0;
  const shot = (step: number, title: string, before: number, stay: number): Shot => {
    // A trick is only understood from its first card on; a disc from the move before.
    const from = Math.max(0, step - before);
    const pace = before > 1 ? CARD_IN : MOVE_IN;
    const start = at;
    at += (step - from) * pace + stay;
    return {step, from, pace, title, start, end: at};
  };
  return [
    shot(0, "開場", 0, INTRO),
    ...highlights(events).map(({step, moment}) => shot(step, kindOf(moment)!.title!, kindOf(moment)!.led || events[step].position.trick ? 3 : 1, REMEMBER)),
    shot(events.length - 1, "結果", 0, RESULT),
  ];
}

export const lengthOf = (shots: Shot[]) => shots.at(-1)!.end;

/** What is on screen at a time in the recap. */
export function frameAt(shots: Shot[], time: number) {
  const shot = shots.find(({end}) => time < end) ?? shots.at(-1)!;
  const inside = Math.min(time, shot.end) - shot.start;
  const step = Math.min(shot.step, shot.from + Math.floor(inside / shot.pace));
  return {shot, step, since: inside - (step - shot.from) * shot.pace, veil: 1 - Math.min(1, inside / FADE)};
}

export function Recap({id, games, small, reduced}: {id: string; games: {[kind: string]: Game}; small: boolean; reduced: boolean}) {
  const {record, problem} = useRecord(id, games);
  const [playing, setPlaying] = useState(!reduced);
  const time = useRef(0);
  const last = useRef(performance.now());
  const game = record && games[record.game];
  useEffect(() => { document.title = `${game?.title ?? "比賽"}精彩回顧 · 八爪樂園 ParkCraft`; }, [game]);

  const now = performance.now();
  const passed = Math.min(250, now - last.current);
  last.current = now;
  if (!record || !game) return <p className="message" role="status">{problem || "正在讀取精彩回顧。"}</p>;

  const events = marked(record.events);
  const shots = shotsOf(events);
  const total = lengthOf(shots);
  if (playing) time.current = Math.min(total, time.current + passed);
  const over = time.current >= total;
  const {shot, step, since, veil} = frameAt(shots, time.current);
  const event = events[step];
  const frames = game.framesOf(event);
  // Reduced motion shows each scene as a picture of the moment itself.
  const shown = reduced ? shot.step : step;
  const players = playersOf(record);
  const scene: Scene = {
    match: record.id, events, players, step: shown, since, still: reduced, ended: shot.title === "結果", after: reduced ? Infinity : since,
    frame: reduced || shot.title === "結果" ? game.framesOf(events[shown]) : Math.min(frames, since * 0.03 * paceOf(event)), time: reduced ? 0 : now / 1000,
  };
  const Stage = small ? game.Small : game.Wide;
  const jump = (to: Shot) => {
    time.current = to.start;
    if (over) setPlaying(!reduced);
  };
  const toggle = () => {
    if (over) time.current = 0;
    setPlaying(over || !playing);
  };
  return (
    <div className="watch finished recap" data-time={Math.round(time.current)} data-total={total} data-step={shown}>
      <div className="show">
        <div className="bar">
          <h1 tabIndex={-1}>{game.title}精彩回顧</h1>
          <button type="button" onClick={toggle}>{over ? "再看一次" : playing ? "暫停" : "播放"}</button>
        </div>
        <div className={shot.title === "開場" ? "cut prologue" : "cut"} style={{["--veil" as string]: reduced ? 0 : veil}}>
          <Stage scene={scene} line={lineOf(game, scene)} />
        </div>
        <ol className="scenes">{shots.map((other) => (
          <li key={other.start}><button type="button" aria-current={other === shot ? "step" : undefined} onClick={() => jump(other)}>{other.title}</button></li>
        ))}</ol>
        <p className="message">
          <Share />
          <a href={`/replay?match=${encodeURIComponent(id)}`}>看整場回放</a>
        </p>
      </div>
    </div>
  );
}

let source: Event[] | null = null;
let result: Event[] = [];
/** Only the scenes in the recap are told as moments, including the ones picked to fill it. */
export function marked(events: Event[]) {
  if (events === source) return result;
  const chosen = new Map<number, Moment>(highlights(events).map(({step, moment}) => [step, {...moment, close: true, hold_ms: 2500}]));
  source = events;
  result = events.map((event, step) => ({...event, moment: chosen.get(step) ?? (event.moment && !kindOf(event.moment)?.weight ? event.moment : undefined)}));
  return result;
}
