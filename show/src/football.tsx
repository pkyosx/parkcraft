import React, {useEffect, useRef} from "react";
import "../../web/pitch.js";
import type {Event as Move, Player} from "./feed";
import {TAKEOVER} from "./game";
import type {Game, Scene, View} from "./game";
import {TALLY} from "./tally";
import {looksOf} from "./look";
import {footballCues} from "./newcues";
import {Host, modelName, tidy} from "./parts";

type Incident = {tick: number; type: string; /** 0–4 play for the first team, 5–9 for the second. */ player: number; other: number};
type Event = Move & {frames: number[][]; incidents?: Incident[]; seats?: {seat: number; auto?: boolean; fault?: string}[]; /** What happened, in the words the AI players read too. */ text?: string};
type Drawn = {name: string; note: string; color: string};
type Pitch = {
  resize(width: number, height: number): void;
  draw(scene: {events: Move[]; step: number; since: number; now: number; players: Drawn[]; ended: boolean; still: boolean; small: boolean; bare: boolean}): void;
};
declare const FootballPitch: {new (canvas: HTMLCanvasElement): Pitch; /** Milliseconds the last picture of a step stays on. */ extra(event: Event): number};

/** Milliseconds between two pictures of the server. */
const TICK = 100;
/** Steps are half a second long, so a remark stays for several of them. */
const HOLD = 7;
const FUNNY = ["goal", "own_goal", "empty_goal", "half_time", "whiff", "bump", "post", "save", "tackle"];

const read = (move?: Move) => move as Event | undefined;
const has = (event: Event | undefined, ...types: string[]) => event?.incidents?.some(({type}) => types.includes(type)) ?? false;
const scored = (event?: Event) => has(event, "goal", "own_goal", "empty_goal");
const played = (event: Event) => event.frames.length * TICK;
const sinceOf = ({frame}: Scene) => frame / 0.03;

function framesOf(move: Move) {
  const event = read(move)!;
  return (played(event) + FootballPitch.extra(event)) * 0.03;
}

/** A goal counts once the ball is in the net. */
const landed = (scene: Scene) => scene.step <= 0 || scene.still || sinceOf(scene) >= played(read(scene.events[scene.step])!) - 1 ? scene.step : scene.step - 1;

function lineAt(events: Move[], step: number, players: Player[], ended: boolean) {
  if (step <= 0) return "歡迎來到足球島！每隊五個人，全靠一位選手指揮。";
  if (ended) return `${read(events[step])!.text}${events[step].position.winners ? "" : "平手，大家一起慶祝！"}`;
  let best = FUNNY.length, line = "";
  for (let at = step; at > Math.max(0, step - HOLD); at--) {
    const event = read(events[at])!;
    const rank = FUNNY.findIndex((type) => has(event, type));
    if (rank >= 0 && rank < best) [best, line] = [rank, event.text ?? ""];
  }
  const out = read(events[step])!.seats?.find(({auto}) => auto);
  return line || (out ? `${players[out.seat - 1].name} ${TAKEOVER[out.fault ?? "error"] ?? TAKEOVER.error}，先由章魚代為指揮。` : "");
}

function paint(pitch: Pitch, node: HTMLCanvasElement, scene: Scene, now: number, since: number, small: boolean, bare: boolean) {
  if (!scene.events[scene.step] || !node.clientWidth) return;
  const looks = looksOf(scene.players);
  const players = scene.players.map((player, seat) => ({name: player.name, color: looks[seat].color, note: player.house ? "樂園選手" : modelName(player)}));
  pitch.resize(node.clientWidth, node.clientHeight);
  pitch.draw({events: scene.events, step: scene.step, since: scene.still ? played(read(scene.events[scene.step])!) : since, now, players, still: scene.still, small, bare, ended: scene.ended});
}

/** The page redraws about 30 times a second. Between two of its pictures the runners move on here. */
function Field({scene, small}: {scene: Scene; small: boolean}) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const latest = useRef({scene, at: 0});
  latest.current = {scene, at: performance.now()};
  const still = scene.still;
  const pitch = useRef<Pitch>(null);
  useEffect(() => {
    if (still) return;
    const node = canvas.current!, drawn = pitch.current ??= new FootballPitch(node);
    let id = 0;
    const next = () => {
      const {scene, at} = latest.current, now = performance.now();
      const event = scene.events[scene.step];
      if (event) paint(drawn, node, scene, now, Math.min(sinceOf(scene) + Math.min(now - at, 60), framesOf(event) / 0.03), small, false);
      id = requestAnimationFrame(next);
    };
    next();
    return () => cancelAnimationFrame(id);
  }, [still, small]);
  // A still picture needs no loop; it is drawn when the page is.
  useEffect(() => {
    if (still) paint(pitch.current ??= new FootballPitch(canvas.current!), canvas.current!, scene, 0, 0, small, false);
  });
  return <canvas ref={canvas} aria-hidden="true" />;
}

/** There can be several of these on a page, so they only draw when the page does. */
function Tiny({scene}: {scene: Scene}) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const pitch = useRef<Pitch>(null);
  useEffect(() => {
    pitch.current ??= new FootballPitch(canvas.current!);
    paint(pitch.current, canvas.current!, scene, performance.now(), sinceOf(scene), true, true);
  });
  return <canvas ref={canvas} className="pitch" aria-hidden="true" />;
}

const Stage = ({scene, line, small}: View & {small: boolean}) => {
  const {scores, half} = scene.events[landed(scene)]?.position ?? {scores: [0, 0], half: 1};
  return (
    <div className={`stage ${small ? "small" : "wide"} football`} role="group" aria-label={`${half === 1 ? "上" : "下"}半場，${scene.players.map(({name}, at) => `${name} ${scores[at]} 球`).join("，")}`}>
      <Field scene={scene} small={small} />
      <Host line={line} look={[0.6, -0.4]} excited={scene.ended || landed(scene) === scene.step && scored(read(scene.events[scene.step]))} time={scene.time} />
    </div>
  );
};

const scoresOf = (scene: Scene): number[] => scene.events[landed(scene)]?.position.scores ?? [0, 0];

function nowLine(scene: Scene) {
  const event = scene.events[landed(scene)];
  if (!event || landed(scene) <= 0) return "兩隊正要開球。";
  const {half, left} = event.position, [one, two] = scoresOf(scene);
  return `${half === 1 ? "上" : "下"}半場還有 ${Math.ceil(left / 10)} 秒，${scene.players[0].name} ${one} 比 ${two} ${scene.players[1].name}。`;
}

export const football: Game = {
  title: "足球",
  goal: "把球踢進對方球門就得分，時間到時進球多的贏。",
  progress: (aired) => aired > 181 ? "下半場" : "上半場",
  cues: footballCues({perTick: TICK * 0.03, netAt: (event) => played(event as Event) * 0.03}),
  tally: TALLY.football, framesOf, landed, scores: scoresOf, lineAt, nowLine,
  endingOf: (events, players) => {
    const {scores, winners = []} = events.at(-1)!.position;
    return {winners, words: winners.length ? tidy(`${players[winners[0] - 1].name} 獲勝！`) : "平手！", more: `${Math.max(...scores)} 比 ${Math.min(...scores)}`};
  },
  // This text appears as the step begins, before the ball is in the net, so goals are left to the octopus.
  describe: (move) => scored(read(move)) ? "" : read(move)?.text ?? "",
  Wide: (view) => <Stage {...view} small={false} />,
  Small: (view) => <Stage {...view} small />,
  Mini: ({scene}) => {
    const looks = looksOf(scene.players), scores = scoresOf(scene);
    return (
      <>
        <Tiny scene={scene} />
        <ul>{scene.players.map((player, at) => <li key={player.id}><i style={{background: looks[at].color}} /><span>{player.name}</span><b>{scores[at]}</b></li>)}</ul>
      </>
    );
  },
};
