import React from "react";
import {flushSync} from "react-dom";
import {createRoot} from "react-dom/client";
import {MiniWalker} from "../kit/mini";
import {AiWalker} from "../kit/walker";
import {MAIN} from "../look";
import type {Sky} from "./map";
import {SeatedAvatar} from "../kit/seated";

/** How a resident is drawn. Players are drawn as the avatar that plays for them. */
export type Posture = "walk" | "stand" | "talk" | "sit" | "ground" | "sleep" | "away" | "awaysit" | "skate" | "sled" | "front" | "side" | "back";

const BOX = {x: -150, y: -335, w: 300, h: 390};
/** How large a resident stands in the park, against the size it is drawn in. */
export const FIGURE = 0.36;
const SIZES = [0.06, 0.12, 0.25, 0.5, 1];
export const STEPS = 8;

const HAIR: ["short" | "bob", string][] = [["bob", "#5b3a2e"], ["short", "#2f2638"], ["bob", "#8a4f2d"], ["short", "#5b3a2e"], ["short", "#c98a3c"], ["bob", "#2f2638"], ["bob", "#c98a3c"], ["short", "#8a4f2d"], ["short", "#3d2f55"], ["bob", "#7a3b3b"]];

/** The evening and the night darken clothes, skin and casing. Screens and eyes stay bright, so that faces can be seen. */
const DIM: Record<Sky, [number, number, number, number]> = {day: [0, 0, 0, 0], dusk: [160, 64, 106, 0.14], night: [29, 26, 74, 0.34]};
const dim = (hex: string, sky: Sky) => {
  const [r, g, b, p] = DIM[sky];
  return "#" + [r, g, b].map((to, n) => Math.round(parseInt(hex.slice(1 + n * 2, 3 + n * 2), 16) * (1 - p) + to * p).toString(16).padStart(2, "0")).join("");
};
const SHELL = "#e9e3ff", CREAM = "#fff4dc", FOOT = "#3b335c", SKIN = "#f2c09a", TROUSERS = "#4a5a8c";

/** Seen from behind: somebody who looks at the sea or into the fire. */
function Away({kind, color, hair, bob, shell, skin, foot, sits}: {kind: string; color: string; hair: string; bob: boolean; shell: string; skin: string; foot: string; sits: boolean}) {
  const human = kind === "human";
  return <>
    <ellipse cy={sits ? -36 : 1} rx={62} ry={9} fill="#000" opacity={0.22} />
    {!sits && [-22, 22].map((x) => <g key={x}><path d={`M${x} -50V-14`} stroke={human ? foot : color} strokeWidth={22} strokeLinecap="round" /><rect x={x - 16} y={-17} width={32} height={18} rx={9} fill={foot} /></g>)}
    <path d="M-42 -118Q-66 -100 -60 -76M42 -118Q66 -100 60 -76" fill="none" stroke={color} strokeWidth={20} strokeLinecap="round" /><circle cx={-60} cy={-74} r={14} fill={skin} /><circle cx={60} cy={-74} r={14} fill={skin} />
    <rect x={-52} y={-146} width={104} height={sits ? 110 : 106} rx={34} fill={color} />
    {human ? <path d={bob ? "M-66 -158V-208Q-66 -274 0 -274Q66 -274 66 -208V-158Q0 -140 -66 -158Z" : "M-58 -190Q-68 -272 0 -272Q68 -272 58 -190Q40 -160 0 -158Q-40 -160 -58 -190Z"} fill={hair} /> :
      <><rect x={-78} y={-264} width={156} height={116} rx={22} fill={shell} /><path d="M-34 -222H34M-34 -202H34" stroke="#000" strokeOpacity={0.14} strokeWidth={9} strokeLinecap="round" /><circle cy={-172} r={7} fill="#000" opacity={0.14} /></>}
  </>;
}
/** Legs over the edge of a seat, down to the ground. */
const Dangling = ({color, foot}: {color: string; foot: string}) => <><ellipse cx={4} cy={40} rx={58} ry={9} fill="#000" opacity={0.2} />{[-22, 24].map((x) => <g key={x}><path d={`M${x} -48Q${x + 4} -20 ${x + 2} 22`} fill="none" stroke={color} strokeWidth={22} strokeLinecap="round" /><rect x={x - 13} y={20} width={34} height={18} rx={9} fill={foot} /></g>)}</>;

function figure(kind: string, paint: string, posture: Posture, frame: number, flip: boolean, sky: Sky) {
  const [body, shell, cream, foot] = [paint, SHELL, CREAM, FOOT].map((one) => dim(one, sky));
  const [look, hairColor] = HAIR[MAIN.indexOf(paint)];
  const person = {look, hairColor: dim(hairColor, sky), skinColor: dim(SKIN, sky), legColor: dim(TROUSERS, sky)};
  if (posture === "front" || posture === "side" || posture === "back") return <SeatedAvatar view={posture} scale={1 / FIGURE} color={body} shellColor={dim("#fffaf0", sky)} keyColor={dim("#ffc862", sky)} handColor={cream} footColor={foot} stoolColor={dim("#a8714b", sky)} mood={frame ? "think" : "ok"} flip={flip} />;
  if (posture === "skate" || posture === "sled") {
    const walker = {scale: 6.4, color: body, shadow: false, ...(kind === "human" ? {kind: "human" as const, ...person} : {kind: "ai" as const, shellColor: shell, legColor: foot})};
    return posture === "skate" ? <g transform={`scale(${flip ? -1 : 1} 1)`}>
      <ellipse rx={78} ry={11} fill="#000" opacity={0.14} /><path d="M-140 8q50 14 94 0" fill="none" stroke="#fff" strokeWidth={8} strokeLinecap="round" opacity={0.7} />
      <g transform="rotate(8)"><MiniWalker {...walker} y={-14} pose="walk" frame={0} /></g><path d="M-66 -8h58M14 -12h58" stroke="#8b93a8" strokeWidth={10} strokeLinecap="round" />
    </g> : <g transform={`scale(${flip ? -1 : 1} 1)`}>
      <MiniWalker {...walker} x={-14} y={-34} scale={5.9} pose="sit" />
      <path d="M-116 0H94Q144 0 144 -38" fill="none" stroke="#8b93a8" strokeWidth={14} strokeLinecap="round" /><path d="M-76 0V-28M60 0V-28" stroke="#8f5f40" strokeWidth={13} /><rect x={-110} y={-52} width={210} height={30} rx={13} fill="#e2586a" /><path d="M100 -42q38 -6 38 -38" fill="none" stroke="#e2586a" strokeWidth={16} strokeLinecap="round" />
    </g>;
  }
  if (posture === "away" || posture === "awaysit") return <g transform={`scale(${flip ? -1 : 1} 1)`}><Away kind={kind} color={body} hair={person.hairColor} bob={look === "bob"} shell={shell} skin={kind === "human" ? person.skinColor : cream} foot={kind === "human" ? person.legColor : foot} sits={posture === "awaysit"} /></g>;
  if (kind === "human") {
    return <MiniWalker kind="human" scale={6.7} color={body} {...person} pose={posture === "walk" ? "walk" : posture === "stand" || posture === "talk" ? "stand" : "sit"} frame={Math.floor(frame / 4) % 2 as 0 | 1} flip={flip} aside />;
  }
  return <>{posture === "sit" && <g transform={`scale(${flip ? -1 : 1} 1)`}><Dangling color={dim(paint, sky)} foot={foot} /></g>}<AiWalker bodyColor={body} shellColor={shell} handColor={cream} footColor={foot} pose={posture === "ground" ? "rest" : posture} flip={flip} step={frame / STEPS} time={1 + frame * 0.23} look={posture === "stand" ? [0.8, 0] : undefined} /></>;
}

type Job = {key: string; kind: string; color: string; posture: Posture; frame: number; size: number; flip: boolean; sky: Sky};
/** Pictures made in one go: starting one costs far more than another figure in it. */
const SHEET = 24;
const ACROSS = 6;

function markup(jobs: Job[]) {
  const holder = document.createElement("div");
  const root = createRoot(holder);
  const rows = Math.ceil(jobs.length / ACROSS);
  flushSync(() => root.render(
    <svg xmlns="http://www.w3.org/2000/svg" viewBox={`0 0 ${BOX.w * ACROSS} ${BOX.h * rows}`}>
      {jobs.map(({key, kind, color, posture, frame, flip, sky}, n) => <svg key={key} x={n % ACROSS * BOX.w} y={Math.floor(n / ACROSS) * BOX.h} width={BOX.w} height={BOX.h} viewBox={`${BOX.x} ${BOX.y} ${BOX.w} ${BOX.h}`}>{figure(kind, color, posture, frame, flip, sky)}</svg>)}
    </svg>));
  const text = holder.innerHTML;
  root.unmount();
  return text;
}

/** Residents as pictures, made when first needed in the size the screen asks for. */
export class Sprites {
  private readonly made = new Map<string, HTMLCanvasElement | null>();
  private waiting: Job[] = [];
  working = false;
  sky: Sky = "day";
  constructor(private readonly ready: () => void) {}

  draw(to: CanvasRenderingContext2D, kind: string, color: number, posture: Posture, frame: number, x: number, y: number, scale: number, flip: boolean, ratio: number) {
    const size = SIZES.find((one) => one >= scale * ratio) ?? SIZES[SIZES.length - 1];
    let picture = this.get(kind, color, posture, frame, size, flip, true);
    // Until it is there, the same figure in another size or standing still will do.
    if (!picture) for (const [as, still] of [[posture, 0], ["stand", 0]] as const) for (const other of [size, ...SIZES]) picture ||= this.get(kind, color, as, still, other, flip, false);
    if (picture) to.drawImage(picture, x + BOX.x * scale, y + BOX.y * scale, BOX.w * scale, BOX.h * scale);
  }

  private get(kind: string, color: number, posture: Posture, frame: number, size: number, flip: boolean, wanted: boolean) {
    const still = posture === "walk" ? frame % STEPS : ["talk", "front", "side", "back"].includes(posture) ? frame % 2 : 0;
    const key = `${kind}/${color % MAIN.length}/${posture}/${still}/${size}/${flip}/${this.sky}`;
    const found = this.made.get(key);
    if (found === undefined && wanted) {
      this.made.set(key, null);
      this.waiting.push({key, kind, color: MAIN[color % MAIN.length], posture, frame: still, size, flip, sky: this.sky});
      void this.work();
    }
    return found;
  }

  private async work() {
    if (this.working) return;
    this.working = true;
    // Everybody asked for in this frame comes along.
    await Promise.resolve();
    while (this.waiting.length) {
      // What was asked for last is on the screen now.
      const {size} = this.waiting[this.waiting.length - 1];
      const jobs = this.waiting.filter((job) => job.size === size).slice(-SHEET);
      this.waiting = this.waiting.filter((job) => !jobs.includes(job));
      await this.make(jobs).catch(() => {});
      this.ready();
    }
    this.working = false;
    this.ready();
  }

  private async make(jobs: Job[]) {
    const [w, h] = [Math.ceil(BOX.w * jobs[0].size), Math.ceil(BOX.h * jobs[0].size)];
    const image = new Image();
    image.src = "data:image/svg+xml;charset=utf-8," + encodeURIComponent(markup(jobs));
    [image.width, image.height] = [w * ACROSS, h * Math.ceil(jobs.length / ACROSS)];
    await image.decode();
    jobs.forEach(({key}, n) => {
      const picture = document.createElement("canvas");
      [picture.width, picture.height] = [w, h];
      const c = picture.getContext("2d")!;
      c.drawImage(image, -(n % ACROSS) * w, -Math.floor(n / ACROSS) * h, image.width, image.height);
      this.made.set(key, picture);
    });
  }
}
