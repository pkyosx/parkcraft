import React from "react";
import {flushSync} from "react-dom";
import {createRoot} from "react-dom/client";
import {MiniWalker} from "../kit/mini";
import {AiWalker} from "../kit/walker";
import {PERSON_ROOM, Person, handLook} from "../kit/person";
import type {LookData, PersonPose} from "../kit/person";
import {MAIN} from "../main-colors";
import type {Sky} from "./map";
import {SeatedAvatar} from "../kit/seated";
import {Staff, emptyHanded} from "./staff";
import type {Duty} from "./staff";
import {HeldPictures, fromBehind, handOf} from "./held";
import {Album} from "./album";
import {RIM_ROOM, rim} from "./rim";
import {bathing, isBath} from "./bath";
import type {Bath} from "./bath";
import type {Dressed} from "./people";

/** How a resident is drawn. Players are drawn as the avatar that plays for them. */
export type Posture = "walk" | "stand" | "talk" | "sit" | "ground" | "sleep" | "away" | "awaysit" | "skate" | "sled" | "front" | "side" | "back" | Bath | "write" | Gesture;
/** What residents do with their hands when they meet. */
export type Gesture = "hi" | "clap" | "reach" | "open" | "high" | "hold" | "tickle" | "self" | "scratch" | "cheer" | "laugh";
type Hands = [[number, number], [number, number]];
const GESTURES: Record<Gesture, [Hands, Hands]> = {
  hi: [[[-60, -76], [92, -214]], [[-60, -76], [66, -226]]], clap: [[[2, -112], [16, -112]], [[-16, -106], [38, -106]]], reach: [[[70, -112], [84, -124]], [[70, -120], [84, -138]]],
  open: [[[84, -112], [92, -134]], [[84, -112], [92, -134]]], high: [[[-58, -76], [92, -216]], [[-58, -76], [92, -216]]], hold: [[[-60, -76], [74, -78]], [[-60, -76], [74, -78]]],
  tickle: [[[76, -98], [70, -124]], [[62, -116], [84, -104]]], self: [[[34, -112], [-30, -104]], [[34, -112], [-30, -104]]], scratch: [[[-60, -76], [70, -248]], [[-60, -76], [70, -248]]],
  cheer: [[[-88, -206], [88, -206]], [[-88, -206], [88, -206]]], laugh: [[[-26, -92], [28, -92]], [[-22, -84], [24, -84]]],
};

type Box = {x: number; y: number; w: number; h: number};
const roomy = ({x, y, w, h}: Box): Box => ({x: x - RIM_ROOM, y: y - RIM_ROOM, w: w + 2 * RIM_ROOM, h: h + 2 * RIM_ROOM});
const BOX = roomy({x: -150, y: -335, w: 300, h: 390});
const PERSON = roomy({x: -PERSON_ROOM.left, y: -PERSON_ROOM.top, w: PERSON_ROOM.left + PERSON_ROOM.right, h: PERSON_ROOM.top + PERSON_ROOM.bottom});
/** How large a resident stands in the park, against the size it is drawn in. */
export const FIGURE = 0.36;
const SIZES = [0.06, 0.12, 0.25, 0.5, 1];
/** Closer together, as everybody has pictures of their own. */
const PERSON_SIZES = [0.06, 0.12, 0.18, 0.25, 0.35, 0.5, 0.7, 1];
const bytesOf = (box: Box, size: number) => Math.ceil(box.w * size) * Math.ceil(box.h * size) * 4;
export const STEPS = 8;

const HAIR: ["short" | "bob", string][] = [["bob", "#5b3a2e"], ["short", "#2f2638"], ["bob", "#8a4f2d"], ["short", "#5b3a2e"], ["short", "#c98a3c"], ["bob", "#2f2638"], ["bob", "#c98a3c"], ["short", "#8a4f2d"], ["short", "#3d2f55"], ["bob", "#7a3b3b"]];

/** The evening and the night darken the ground, and clothes, skin and casing only a little, so that everybody stands out. Screens and eyes stay bright. */
const DIM: Record<Sky, [number, number, number, number]> = {day: [0, 0, 0, 0], dusk: [160, 64, 106, 0.05], night: [29, 26, 74, 0.06]};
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
/** The paper on the lap of somebody who writes, and the pencil in the hand. */
const Sheet = ({flip, frame}: {flip: boolean; frame: number}) => <g transform={`scale(${flip ? -1 : 1} 1)`}><path d="M-20 -80H62L70 -50H-12Z" fill="#fffaf0" stroke="#8a7f9c" strokeWidth={3} strokeLinejoin="round" /><path d={frame ? "M58 -112L42 -72" : "M48 -118L32 -78"} stroke="#e2a03c" strokeWidth={8} strokeLinecap="round" /></g>;

function figure(kind: string, paint: string, posture: Posture, frame: number, flip: boolean, sky: Sky) {
  const [body, shell, cream, foot] = [paint, SHELL, CREAM, FOOT].map((one) => dim(one, sky));
  const [look, hairColor] = HAIR[MAIN.indexOf(paint)] ?? HAIR[0];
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
  if (kind === "human" && isBath(posture)) return posture === "footbath" ? <><g transform={`scale(${flip ? -1 : 1} 1)`}><Dangling color={person.legColor} foot={foot} /></g><MiniWalker kind="human" y={-20} scale={6.7} color={body} {...person} pose="sit" shadow={false} flip={flip} aside /></> : <MiniWalker kind="human" scale={6.7} color={body} {...person} pose="stand" shadow={false} />;
  if (posture === "soak" || posture === "sand") return <AiWalker bodyColor={body} shellColor={shell} handColor={cream} footColor={foot} pose="stand" shadow={false} time={1} eyeOpen={frame ? 1 : 0.15} />;
  if (posture === "away" || posture === "awaysit") return <g transform={`scale(${flip ? -1 : 1} 1)`}><Away kind={kind} color={body} hair={person.hairColor} bob={look === "bob"} shell={shell} skin={kind === "human" ? person.skinColor : cream} foot={kind === "human" ? person.legColor : foot} sits={posture === "awaysit"} /></g>;
  if (kind === "human") {
    return <MiniWalker kind="human" scale={6.7} color={body} {...person} pose={posture === "walk" ? "walk" : posture === "stand" || posture === "talk" ? "stand" : "sit"} frame={Math.floor(frame / 4) % 2 as 0 | 1} flip={flip} aside />;
  }
  if (posture in GESTURES) return <AiWalker bodyColor={body} shellColor={shell} handColor={cream} footColor={foot} pose="stand" flip={flip} time={1} look={[0.8, 0]} eyeOpen={posture === "laugh" ? 0.15 : 1} hands={GESTURES[posture as Gesture][frame % 2]} />;
  const sits = posture === "sit" || posture === "footbath" || posture === "write";
  return <>{sits && <g transform={`scale(${flip ? -1 : 1} 1)`}><Dangling color={dim(paint, sky)} foot={foot} /></g>}<AiWalker bodyColor={body} shellColor={shell} handColor={cream} footColor={foot} pose={posture === "ground" ? "rest" : sits ? "sit" : posture as "walk"} flip={flip} step={frame / STEPS} time={1 + frame * 0.23} look={posture === "stand" ? [0.8, 0] : posture === "write" ? [0.4, 0.9] : undefined} hands={posture === "write" ? [[-14, -90], frame ? [48, -88] : [38, -94]] : undefined} />{posture === "write" && <Sheet flip={flip} frame={frame} />}</>;
}

/** An AI as it wants to look, always facing right: the picture is turned around when it is drawn. */
function person(look: LookData, posture: Posture, frame: number, sky: Sky, carries?: boolean) {
  const all = {look, carries, tint: sky === "day" ? undefined : (hex: string) => dim(hex, sky)};
  if (posture === "skate") return <>
    <ellipse rx={78} ry={11} fill="#000" opacity={0.14} /><path d="M-140 8q50 14 94 0" fill="none" stroke="#fff" strokeWidth={8} strokeLinecap="round" opacity={0.7} />
    <g transform="rotate(8)"><Person {...all} y={-14} pose="walk" step={0.25} shadow={false} /></g><path d="M-66 -8h58M14 -12h58" stroke="#8b93a8" strokeWidth={10} strokeLinecap="round" />
  </>;
  if (posture === "sled") return <>
    <Person {...all} x={-24} y={-44} scale={0.92} pose="ground" shadow={false} />
    <path d="M-116 0H94Q144 0 144 -38" fill="none" stroke="#8b93a8" strokeWidth={14} strokeLinecap="round" /><path d="M-76 0V-28M60 0V-28" stroke="#8f5f40" strokeWidth={13} /><rect x={-110} y={-52} width={210} height={30} rx={13} fill="#e2586a" /><path d="M100 -42q38 -6 38 -38" fill="none" stroke="#e2586a" strokeWidth={16} strokeLinecap="round" />
  </>;
  if (isBath(posture)) return <Person {...all} {...bathing(posture, look, frame)} />;
  return <Person {...all} pose={(posture === "sit" || posture === "write" ? "chair" : posture) as PersonPose} frame={frame} step={frame / STEPS} time={1} />;
}

type Job = {key: string; kind: string; color: string; posture: Posture; frame: number; size: number; flip: boolean; sky: Sky; look?: LookData; carries?: boolean};
/** Whom to draw. The color is that of an avatar, or of somebody without a look. */
export type Who = {kind: string; color: string; dressed?: Dressed; /** What it holds, a picture of web/art/held. */ item?: string};
/** Pictures made in one go: starting one costs far more than another figure in it. */
const SHEET = 24;
const ACROSS = 6;
/** People have many more parts, and the page has to go on in between. */
const PEOPLE = 6;
/** What the pictures of people may take, in bytes. */
const MOST = 40e6;

/** Which picture of a posture is shown. Far away, half of the steps are enough. */
const frameOf = (posture: Posture, frame: number, size: number, dressed: boolean) => posture === "walk" ? (dressed && size < 0.25 ? frame - frame % 2 : frame) % STEPS : ["talk", "front", "side", "back", "soak", "sand"].includes(posture) || posture === "write" && !dressed || posture in GESTURES ? frame % 2 : 0;

/** What lies on the ground below a figure: its shadow and the trace on the ice. It gets no edge. */
const GROUND = 'ellipse[fill="#000"], path[stroke="#fff"][opacity="0.7"]';
const SHADE = 1.55;
/** Two sheets, one below the other: the figures, and what lies on the ground below them. */
function markup(jobs: Job[]) {
  const holder = document.createElement("div");
  const root = createRoot(holder);
  const rows = Math.ceil(jobs.length / ACROSS);
  const box = jobs[0].look ? PERSON : BOX;
  flushSync(() => root.render(
    <svg xmlns="http://www.w3.org/2000/svg" viewBox={`0 0 ${box.w * ACROSS} ${box.h * rows * 2}`}>
      {jobs.map(({key, kind, color, posture, frame, flip, sky, look, carries}, n) => <svg key={key} x={n % ACROSS * box.w} y={Math.floor(n / ACROSS) * box.h} width={box.w} height={box.h} viewBox={`${box.x} ${box.y} ${box.w} ${box.h}`}>{look ? person(look, posture, frame, sky, carries) : figure(kind, color, posture, frame, flip, sky)}</svg>)}
    </svg>));
  const sheet = holder.firstElementChild!;
  for (const one of [...sheet.children]) {
    const below = one.cloneNode(true) as Element;
    below.setAttribute("y", String(Number(one.getAttribute("y")) + rows * box.h));
    for (const part of below.querySelectorAll("path, rect, circle, ellipse, polygon, polyline, line, text, image, use")) if (!part.matches(GROUND) && !part.closest("defs, clipPath, mask")) part.remove();
    // The shadow tells where somebody stands.
    for (const part of below.querySelectorAll('ellipse[fill="#000"]')) part.setAttribute("opacity", String(Number(part.getAttribute("opacity")) * SHADE));
    for (const part of one.querySelectorAll(GROUND)) if (!part.closest("defs, clipPath, mask")) part.remove();
    sheet.append(below);
  }
  const text = holder.innerHTML;
  root.unmount();
  return text;
}

/** Residents as pictures, made when first needed in the size the screen asks for. */
export class Sprites {
  private readonly made = new Map<string, HTMLCanvasElement | null>();
  readonly people = new Album<HTMLCanvasElement>(MOST);
  private waiting: Job[] = [];
  /** Bytes of the people that are asked for. */
  private coming = 0;
  working = false;
  sky: Sky = "day";
  get busy() { return this.working || this.staff.loading > 0 || this.things.loading > 0; }
  private readonly staff: Staff;
  private readonly things: HeldPictures;
  /** `more` are sizes for pictures that are larger than any screen shows them. */
  constructor(private readonly ready: () => void, private readonly more: number[] = []) { this.staff = new Staff(ready); this.things = new HeldPictures(ready); }

  /** False until the picture is there. */
  drawStaff(to: CanvasRenderingContext2D, duty: Duty, posture: Posture, frame: number, x: number, y: number, scale: number, flip: boolean, ratio: number, item?: string) {
    const inHand = item && this.things.has(item) ? () => { this.things.draw(to, item, [0, 0], 1, {side: flip ? -1 : 1, sky: this.sky, dim: DIM[this.sky], ratio: scale * ratio}); } : undefined;
    return this.staff.draw(to, inHand ? emptyHanded(duty) : duty, x, y, scale, {step: posture === "walk" ? frame / STEPS : null, asleep: posture === "sleep", flip, sky: this.sky, dim: DIM[this.sky], ratio, inHand});
  }

  /** A figure that can be seen as clearly as `share` says, as a shadow made of light unless it is `whole`. */
  drawRising(to: CanvasRenderingContext2D, who: Who, share: number, whole: boolean, x: number, y: number, scale: number, ratio: number) {
    if (share <= 0) return;
    const box = who.dressed ? PERSON : BOX, [w, h] = [Math.ceil(box.w * scale * ratio), Math.ceil(box.h * scale * ratio)], c = this.shadow.getContext("2d")!;
    if (this.shadow.width < w || this.shadow.height < h) [this.shadow.width, this.shadow.height] = [w, h];
    c.globalCompositeOperation = "source-over"; c.clearRect(0, 0, this.shadow.width, this.shadow.height);
    this.draw(c, who, "stand", 0, -box.x * scale * ratio, -box.y * scale * ratio, scale * ratio, false, 1);
    if (!whole) { c.globalCompositeOperation = "source-atop"; c.globalAlpha = 0.82; c.fillStyle = "#b094f5"; c.fillRect(0, 0, w, h); c.globalAlpha = 1; }
    to.save(); to.globalAlpha *= share;
    to.drawImage(this.shadow, 0, 0, w, h, x + box.x * scale, y + box.y * scale, w / ratio, h / ratio);
    to.restore();
  }
  private readonly shadow = document.createElement("canvas");

  draw(to: CanvasRenderingContext2D, who: Who, posture: Posture, frame: number, x: number, y: number, scale: number, flip: boolean, ratio: number) {
    const sizes = [...who.dressed ? PERSON_SIZES : SIZES, ...this.more];
    const size = sizes.find((one) => one >= scale * ratio) ?? sizes[sizes.length - 1];
    let picture = this.get(who, posture, frame, size, flip, true), shown = posture, at = frameOf(posture, frame, size, !!who.dressed);
    // Until it is there, the same figure in another size or standing still will do.
    if (!picture) for (const [as, still] of [[posture, 0], ["stand", 0]] as const) for (const other of [size, ...sizes]) if (!picture && (picture = this.get(who, as, still, other, flip, false))) [shown, at] = [as, still];
    if (!picture) return;
    const box = who.dressed ? PERSON : BOX;
    const hold = () => this.hold(to, who, shown, at, x, y, scale, flip, ratio), behind = fromBehind(shown);
    if (behind) hold();
    if (!who.dressed || !flip) to.drawImage(picture, x + box.x * scale, y + box.y * scale, box.w * scale, box.h * scale);
    else {
      to.save(); to.translate(x, y); to.scale(-scale, scale);
      to.drawImage(picture, box.x, box.y, box.w, box.h);
      to.restore();
    }
    if (!behind) hold();
  }

  /** The thing in the hand. In front of the figure it covers the hand, which is drawn once more on top. */
  private hold(to: CanvasRenderingContext2D, {kind, color, dressed, item}: Who, posture: Posture, frame: number, x: number, y: number, scale: number, flip: boolean, ratio: number) {
    if (!item) return;
    const {build, skin} = dressed ? handLook(dressed.look) : {build: undefined, skin: kind === "human" ? SKIN : posture === "skate" || posture === "sled" ? color : CREAM};
    const {at: [aside, up], r} = handOf(kind, build, posture, frame / STEPS), hx = flip ? -aside : aside, hand: [number, number] = [x + hx * scale, y + up * scale];
    // Hanging down, things would reach far below the feet of the small ones.
    const there = this.things.draw(to, item, hand, build === "small" ? scale * 0.8 : scale, {side: Math.sign(hx), sky: this.sky, dim: DIM[this.sky], ratio});
    if (!there || fromBehind(posture)) return;
    to.fillStyle = dim(skin, this.sky);
    to.beginPath(); to.arc(hand[0], hand[1], r * scale, 0, 7); to.fill();
  }

  private get({kind, color, dressed}: Who, posture: Posture, frame: number, size: number, flip: boolean, wanted: boolean): HTMLCanvasElement | null | undefined {
    const still = frameOf(posture, frame, size, !!dressed);
    const now = performance.now();
    if (dressed) {
      const key = `${dressed.key}/${posture}/${still}/${size}/${this.sky}`;
      const found = this.people.get(key, now) ?? this.made.get(key);
      if (found === undefined && wanted) {
        // Without room for every step, one picture of everybody has to do.
        if (still && this.people.full(now, this.coming)) return this.get({kind, color, dressed}, posture, 0, size, flip, true);
        this.ask({key, kind, color, posture, frame: still, size, flip: false, sky: this.sky, look: dressed.look, carries: dressed.carries});
      }
      return found;
    }
    const key = `${kind}/${color}/${posture}/${still}/${size}/${flip}/${this.sky}`;
    const found = this.made.get(key);
    if (found === undefined && wanted) this.ask({key, kind, color, posture, frame: still, size, flip, sky: this.sky});
    return found;
  }

  private ask(job: Job) {
    this.made.set(job.key, null);
    this.waiting.push(job);
    if (job.look) this.coming += bytesOf(PERSON, job.size);
    void this.work();
  }

  private async work() {
    if (this.working) return;
    this.working = true;
    // Everybody asked for in this frame comes along.
    await Promise.resolve();
    while (this.waiting.length) {
      // What was asked for last is on the screen now.
      const {size, look} = this.waiting[this.waiting.length - 1];
      const jobs = this.waiting.filter((job) => job.size === size && !job.look === !look).slice(look ? -PEOPLE : -SHEET);
      this.waiting = this.waiting.filter((job) => !jobs.includes(job));
      await this.make(jobs).catch(() => {});
      if (look) this.coming -= jobs.length * bytesOf(PERSON, size);
      if (look) await new Promise((done) => setTimeout(done));
      this.ready();
    }
    this.working = false;
    this.ready();
  }

  private async make(jobs: Job[]) {
    const box = jobs[0].look ? PERSON : BOX;
    const [w, h] = [Math.ceil(box.w * jobs[0].size), Math.ceil(box.h * jobs[0].size)];
    const image = new Image();
    image.src = "data:image/svg+xml;charset=utf-8," + encodeURIComponent(markup(jobs));
    const rows = Math.ceil(jobs.length / ACROSS);
    [image.width, image.height] = [w * ACROSS, h * rows * 2];
    await image.decode();
    const lone = document.createElement("canvas"), alone = lone.getContext("2d")!;
    [lone.width, lone.height] = [w, h];
    jobs.forEach(({key, look, sky}, n) => {
      const picture = document.createElement("canvas");
      [picture.width, picture.height] = [w, h];
      const c = picture.getContext("2d")!, [x, y] = [-(n % ACROSS) * w, -Math.floor(n / ACROSS) * h];
      alone.clearRect(0, 0, w, h);
      alone.drawImage(image, x, y, image.width, image.height);
      c.drawImage(image, x, y - rows * h, image.width, image.height);
      rim(c, lone, w, h, jobs[0].size, sky);
      c.drawImage(lone, 0, 0);
      if (!look) return void this.made.set(key, picture);
      this.made.delete(key);
      this.people.add(key, picture, w * h * 4, performance.now());
    });
  }
}
