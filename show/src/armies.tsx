import React, {useContext, useEffect, useRef, useState} from "react";
import "../../web/armies-field.js";
import type {Event as Move, Player} from "./feed";
import {Rising} from "./audience";
import {CHEERS} from "./feed";
import {Bursts} from "./room";
import {Shout} from "./finale";
import type {Ending} from "./finale";
import type {Game, Scene, View} from "./game";
import {paceOf} from "./moments";
import {armiesCues} from "./newcues";
import {TALLY, TEAMS as NAMES} from "./tally";

type Picture = {
  events: Move[]; step: number; since: number; now: number; still: boolean; small: boolean; ended: boolean;
  players: {name: string}[]; chosen?: number; line?: string; bare?: boolean;
};
type Field = {resize(width: number, height: number): void; draw(picture: Picture): void; seatAt(x: number, y: number): number; width: number; height: number; spots: {seat: number; x: number; y: number; size: number}[]};
declare const ArmiesField: {
  new (canvas: HTMLCanvasElement): Field;
  heightFor(width: number, small: boolean): number;
  remark(events: Move[], step: number): string;
  describe(event: Move, names: string[]): string;
  /** Names with a number for avatars that sit in several places. */
  labels(players: {name: string}[]): string[];
  ACT: number;
  POP: number;
  DONE: number;
};

const SEATS = 10, PICKS = 20;
const TEAMS = NAMES.armies;
const COLORS = ["#e0503f", "#1f86c4"];
const PICK = 1000;
/** The server holds every round for at least five seconds. */
const lasting = (event?: Move) => event?.action === "round" ? ArmiesField.DONE : PICK;
const sinceOf = ({frame}: Scene) => frame / 0.03;
const landed = (scene: Scene) => scene.step <= 0 || scene.still || sinceOf(scene) >= lasting(scene.events[scene.step]) - 1 ? scene.step : scene.step - 1;
const pointsAt = (scene: Scene): number[] => scene.events[landed(scene)]?.position.points ?? [0, 0];
const told = (scene: Scene) => {
  const event = scene.events[landed(scene)];
  return event ? ArmiesField.describe(event, ArmiesField.labels(scene.players)) : "即將開始";
};

/** What a still picture shows, by canvas; it is drawn again only when that changes. */
const shown = new WeakMap<HTMLCanvasElement, string>();

function paint(field: Field, node: HTMLCanvasElement, scene: Scene, now: number, since: number, more: Partial<Picture>) {
  // Before the match there is no event yet, but somebody introduces those who come.
  if (!scene.events[scene.step] && !more.line || !node.clientWidth) return;
  const picture = scene.still ? [scene.step, scene.ended, more.chosen, more.line, node.clientWidth, node.clientHeight, devicePixelRatio].join() : "";
  if (picture && shown.get(node) === picture) return;
  shown.set(node, picture);
  field.resize(node.clientWidth, node.clientHeight);
  field.draw({events: scene.events, step: scene.step, since, now, still: scene.still, small: false, ended: scene.ended, players: scene.players, ...more});
}

/** The page redraws about 30 times a second. Between two of its pictures the characters move on here. */
function Stage({scene, line, small}: View & {small: boolean}) {
  const {seats} = useContext(Bursts);
  const canvas = useRef<HTMLCanvasElement>(null);
  const field = useRef<Field>(null);
  const intro = scene.step < 0 ? line : undefined;
  const latest = useRef({scene, intro, at: 0});
  const [chosen, setChosen] = useState(0);
  latest.current = {scene, intro, at: performance.now()};
  const {still} = scene;
  useEffect(() => {
    const node = canvas.current!;
    const fit = () => { node.style.height = small ? `${ArmiesField.heightFor(node.clientWidth, true)}px` : ""; };
    const watch = new ResizeObserver(fit);
    watch.observe(node);
    fit();
    return () => watch.disconnect();
  }, [small]);
  useEffect(() => {
    if (still) return;
    const node = canvas.current!, drawn = field.current ??= new ArmiesField(node);
    let id = 0;
    const next = () => {
      const {scene, intro, at} = latest.current, now = performance.now();
      // A round stays on screen after its last movement, until the server sends the next.
      const since = sinceOf(scene) + (scene.frame < lasting(scene.events[scene.step]) * 0.03 ? Math.min(now - at, 60) : 0);
      paint(drawn, node, scene, now, since, {small, chosen, line: intro});
      id = requestAnimationFrame(next);
    };
    next();
    return () => cancelAnimationFrame(id);
  }, [still, small, chosen]);
  // A still picture needs no loop; it is drawn when the page is.
  useEffect(() => {
    if (still) paint(field.current ??= new ArmiesField(canvas.current!), canvas.current!, scene, 0, 0, {small, chosen, line: intro});
  });
  const turn = (event: React.KeyboardEvent) => {
    const way = ({ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1} as Record<string, number>)[event.key];
    if (event.key === "Escape") setChosen(0);
    if (!way) return;
    event.preventDefault();
    setChosen((chosen - 1 + way + (chosen ? 0 : way < 0 ? 1 : 0) + SEATS) % SEATS + 1);
  };
  const pick = ({nativeEvent: {offsetX, offsetY}}: React.MouseEvent) => {
    const seat = field.current?.seatAt(offsetX, offsetY) ?? 0;
    setChosen(seat === chosen ? 0 : seat);
  };
  return (
    <div className={`stage ${small ? "small" : "wide"} armies`}>
      <canvas ref={canvas} tabIndex={0} role="img" onClick={pick} onKeyDown={turn}
        aria-label={`${told(scene)}。${chosen ? `正在標出 ${ArmiesField.labels(scene.players)[chosen - 1]} 帶的角色。` : ""}點上場的 AI 或按方向鍵，可以標出牠帶的 10 個角色。`} />
      {field.current?.width && <svg className="cheers" viewBox={`0 0 ${field.current.width} ${field.current.height}`} aria-hidden="true">
        {field.current.spots.map(({seat, x, y, size}) => (seats[seat - 1] ?? []).map((burst) => {
          const kind = CHEERS.indexOf(burst.cheer);
          // Side by side above the head, or the numbers would cover each other.
          return <g key={burst.id} transform={`translate(${x} ${y}) scale(${size / 130}) translate(${84 + (kind - 1) * 62} ${30 + kind * 52})`}><Rising bursts={[burst]} still={still} small /></g>;
        }))}
      </svg>}
      {scene.ended && !still && <Shout ms={scene.after ?? Infinity} {...endingOf(scene.events)} />}
    </div>
  );
}

/** There can be several of these on a page, so they only draw when the page does. */
function Tiny({scene}: {scene: Scene}) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const field = useRef<Field>(null);
  useEffect(() => {
    paint(field.current ??= new ArmiesField(canvas.current!), canvas.current!, scene, performance.now(), sinceOf(scene), {bare: true});
  });
  return <canvas ref={canvas} aria-hidden="true" />;
}

/** The first event is the start; the picks come before the rounds. */
const progress = (aired: number) => aired < 2 + PICKS ? "搶角色" : `第 ${aired - 1 - PICKS} 回合`;

function nowLine({events, step}: Scene) {
  const {action, position: {round, points: [coral, wave]}} = events[step];
  if (action !== "round") return "兩隊正在輪流搶角色。";
  return `現在是第 ${round} 回合，${coral === wave ? `兩隊同分，都是 ${coral} 分` : `${TEAMS[coral > wave ? 0 : 1]}以 ${Math.max(coral, wave)} 比 ${Math.min(coral, wave)} 領先`}。`;
}

function endingOf(events: Move[]): Ending {
  const {winners = [], winning_team: team, points: [coral, wave]} = events.at(-1)!.position;
  return {winners, words: team ? `${TEAMS[team - 1]}獲勝！` : "平手！", more: team ? `${Math.max(coral, wave)} 比 ${Math.min(coral, wave)}` : `兩隊都是 ${coral} 分`};
}

export const armies: Game = {
  teams: TEAMS.map((name, at) => ({name, color: COLORS[at], seats: Array.from({length: SEATS / 2}, (_, n) => at * SEATS / 2 + n)})),
  title: "兩軍大戰", goal: "占住旗子、把對手打成泡泡都能得分，30 回合後分數高的隊伍贏。",
  progress, tally: TALLY.armies, nowLine, endingOf,
  framesOf: (event) => lasting(event) * 0.03,
  cues: armiesCues({act: ArmiesField.ACT * 0.03, pop: ArmiesField.POP * 0.03, pace: paceOf}),
  landed,
  lineAt: (events: Move[], step: number, _: Player[]) => step < 0 ? "" : ArmiesField.remark(events, step),
  // This text appears as a round begins, before its result is on the screen.
  describe: (event, players) => event.action === "round" ? "" : ArmiesField.describe(event, ArmiesField.labels(players)),
  Wide: (view) => <Stage {...view} small={false} />,
  Small: (view) => <Stage {...view} small />,
  Mini: ({scene}) => (
    <>
      <Tiny scene={scene} />
      <ul>{TEAMS.map((name, at) => <li key={name}><i style={{background: COLORS[at]}} /><span>{name}</span><b>{pointsAt(scene)[at]}</b></li>)}</ul>
    </>
  ),
};
