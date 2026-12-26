import React, {useEffect, useMemo, useRef, useState} from "react";
import type {Event, Player} from "./feed";
import {TAKEOVER, lineOf} from "./game";
import type {Game, Scene} from "./game";
import {TAIL, paceOf} from "./moments";
import {HandsButton} from "./openhands";
import {kindOf} from "./moments";
import {Share, playersOf, useRecord} from "./record";

const SPEEDS = [1, 2, 4];
const OPENING = 2500;
/** After a move has been played, before the next one. */
const REST = 900;
const FRAME = 1000 / 30;

/** When each step begins, in milliseconds at normal speed, and at the end when the result appears. */
export function startsOf(events: Event[], framesOf: Game["framesOf"]): number[] {
  const starts = [0];
  events.forEach((event, step) => {
    const played = framesOf(event) * FRAME / paceOf(event) + REST / Math.max(1, paceOf(event));
    // All four pass at once.
    const stay = event.position.phase === "passing" && step ? 0 : step ? Math.max(played, event.moment?.close ? event.moment.hold_ms! + TAIL : 0) : Math.max(OPENING, played);
    starts.push(starts[step] + stay);
  });
  return starts;
}

/** The steps worth a mark on the timeline, and where to start watching each. */
export const marksOf = (events: Event[]) => events.flatMap(({moment, position}, step) =>
  kindOf(moment)?.title ? [{step, title: kindOf(moment)!.title!, from: Math.max(0, step - (kindOf(moment)!.led || position.trick ? 3 : 1))}] : []);

const refusals = (event: Event) => event.rejected_count ?? event.rejected?.length ?? 0;
export const incidentsOf = (events: Event[]) => events.flatMap((event, step) =>
  !event.opening && (event.auto || event.fault || refusals(event)) ? [{event, step}] : []);

const square = ({x, y}: {x: number; y: number}) => "ABCDEFGH"[x - 1] && y >= 1 && y <= 8 ? "ABCDEFGH"[x - 1] + y : `（${x}, ${y}）`;
/** What a script asked for. It can be anything, so whatever is not understood is shown as it came. */
export function askedFor(action: any): string {
  if (typeof action === "string") return action;
  const cell = action?.to ?? action;
  if (action?.type === "pass") return "停一手";
  if (Number.isInteger(cell?.x) && Number.isInteger(cell?.y)) return `下在 ${square(cell)}`;
  if (typeof action?.card === "string") return `打出 ${action.card}`;
  if (Array.isArray(action?.cards)) return `傳 ${action.cards.join("、")}`;
  return action === undefined || action === null ? "" : JSON.stringify(action);
}

function Incidents({id, events, players, onPick}: {id: string; events: Event[]; players: Player[]; onPick: (step: number) => void}) {
  const found = incidentsOf(events);
  return (
    <details className="incidents">
      <summary>給 AI 的資料：逐步紀錄、下載與出錯紀錄</summary>
      <p><a href={`/watch?match=${encodeURIComponent(id)}`}>逐步資料與下載</a></p>
      <p>{found.length ? "動作被退回、超時與超出資源的步驟：" : "這場沒有動作被退回、超時或超出資源。"}</p>
      <ol>{found.map(({event, step}) => {
        const fault = event.fault ?? (event.auto ? "time" : "");
        const count = refusals(event);
        const listed = event.rejected ?? [];
        return (
          <li key={step}>
            <button type="button" onClick={() => onPick(step)}>第 {step} 步</button>
            {[event.seat && players[event.seat - 1]?.name, fault && `${TAKEOVER[fault] ?? TAKEOVER.error}，${event.auto ? "由章魚代打" : "採用最後交出的動作"}`, count > 0 && `動作被退回 ${count} 次`].filter(Boolean).join(" · ")}
            <ul>
              {event.fault_detail?.message && <li>{event.fault_detail.line ? `腳本第 ${event.fault_detail.line} 行：` : "腳本："}{event.fault_detail.message}</li>}
              {listed.map(({action, reason}, at) => <li key={at}>{[askedFor(action), reason].filter(Boolean).join("，")}</li>)}
              {count > listed.length && listed.length > 0 && <li>只保留前 {listed.length} 次</li>}
            </ul>
          </li>
        );
      })}</ol>
    </details>
  );
}

export function Replay({id, games, small, reduced}: {id: string; games: {[kind: string]: Game}; small: boolean; reduced: boolean}) {
  const {record, problem} = useRecord(id, games);
  const [playing, setPlaying] = useState(!reduced);
  const [speed, setSpeed] = useState(1);
  const time = useRef(0);
  /** How long the result has been out. */
  const after = useRef(0);
  const last = useRef(performance.now());
  const game = record && games[record.game];
  const starts = useMemo(() => record && game ? startsOf(record.events, game.framesOf) : [0], [record]);
  useEffect(() => { document.title = `${game?.title ?? "比賽"}回放 · 八爪樂園 ParkCraft`; }, [game]);

  const now = performance.now();
  const passed = Math.min(300, now - last.current);
  last.current = now;
  if (!record || !game) return <p className="message" role="status">{problem || "正在讀取回放。"}</p>;

  const {events} = record;
  const players = playersOf(record);
  const total = starts[events.length];
  if (playing) time.current = Math.min(total, time.current + passed * speed);
  /** The step on screen, or one more once the result is out. */
  const place = () => time.current >= total ? events.length : starts.filter((start) => start <= time.current).length - 1;
  const over = place() === events.length;
  after.current = !over ? 0 : playing ? after.current + passed * speed : Infinity;
  const step = Math.min(place(), events.length - 1);
  const event = events[step];
  const since = time.current - starts[step];
  const frames = game.framesOf(event);
  // A pause shows the move completed, as it does during a live match.
  const still = reduced || !playing;
  const scene: Scene = {match: record.id, events, players, step, since, still, ended: over, after: after.current, frame: still || over ? frames : Math.min(frames, since / FRAME * paceOf(event)), time: still ? 0 : now / 1000};
  const Stage = small ? game.Small : game.Wide;
  const marks = marksOf(events);

  const show = (to: number) => { time.current = starts[Math.max(0, Math.min(events.length, to))]; };
  const seek = (to: number) => {
    // On the way back, steps that take no time are passed over; they would lead to the one after them again.
    if (to < place()) while (to > 0 && starts[to] === starts[to + 1]) to--;
    show(to);
  };
  const move = (by: number) => {
    setPlaying(false);
    // Two quick clicks come before the next picture, so the place is worked out anew.
    seek(place() + by);
  };
  const toggle = () => {
    if (over) time.current = 0;
    setPlaying(over || !playing);
  };
  return (
    <div className="watch finished replay" data-step={step} data-time={Math.round(time.current)} data-total={Math.round(total)} data-over={over || undefined}>
      <div className="show">
        <div className="bar"><h1 tabIndex={-1}>{game.title}回放</h1>{events[0].hands && <HandsButton />}</div>
        <Stage scene={scene} line={lineOf(game, scene)} />
        <div className="player">
          <div className="track">
            {/* What a later moment is about would tell what is going to happen. */}
            {marks.map(({step: at, title, from}, number) => {
              const seen = over || at <= step;
              const label = seen ? title : `關鍵時刻 ${number + 1}`;
              return <button key={at} type="button" className={seen ? "seen" : undefined} title={label} aria-label={`跳到${label}`} style={{left: `calc(8px + (100% - 16px) * ${at / events.length})`}} onClick={() => show(still ? at : from)} />;
            })}
            <input type="range" min={0} max={events.length} value={over ? events.length : step} aria-label="回放進度" aria-valuetext={over ? "結果" : step ? `第 ${step} 步，共 ${events.length - 1} 步` : "開場"} onChange={(change) => seek(Number(change.target.value))} />
          </div>
          <div className="keys">
            <button type="button" className="plain" disabled={!over && step === 0} onClick={() => move(-1)}>上一步</button>
            <button type="button" onClick={toggle}>{over ? "重播" : playing ? "暫停" : "播放"}</button>
            <button type="button" className="plain" disabled={over} onClick={() => move(1)}>下一步</button>
            <div role="group" aria-label="播放速度">{SPEEDS.map((times) => <button key={times} type="button" className="plain" aria-pressed={times === speed} onClick={() => setSpeed(times)}>{times} 倍</button>)}</div>
          </div>
        </div>
        <p className="message">
          <Share />
          <a href={`/recap?match=${encodeURIComponent(id)}`}>看精彩回顧</a>
        </p>
        <Incidents id={id} events={events} players={players} onPick={(at) => { setPlaying(false); show(at); scrollTo(0, 0); }} />
      </div>
    </div>
  );
}
