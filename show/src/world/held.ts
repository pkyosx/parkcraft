import {BUILDS, gripAt, handSize, strideAt} from "../kit/carry.ts";
import type {At, Sky} from "./map";
import type {Body} from "./paint";
import {Pictures, shade} from "./pictures.ts";
import {RIM_ROOM, rim} from "./rim.ts";
import type {Resident} from "./residents";
import type {Posture} from "./sprites";

/** Every picture in web/art/held. What is not listed is not drawn. */
export const PICTURED = new Set(["boot", "bottle", "bream", "cookie", "corn", "eel", "flounder", "flying", "gift", "grouper", "key", "mackerel", "mochi", "moonfish", "omelet", "puffer", "rod", "sardine", "shell", "skewer", "squid", "sunfish", "tuna"]);

/** Treats have a picture as well, which only photos show. */
export const TREATS = new Set(["drinks", "cocoa", "popcorn"]);

/** The latest thing in the hands at that moment that has a picture. */
export function heldAt(holding: Resident["holding"], now: number, treats = false): string | null {
  let latest: string | null = null, since = -Infinity;
  for (const {item, from, until} of holding) {
    const t = Date.parse(from);
    if (!PICTURED.has(item) && !(treats && TREATS.has(item)) || t > now || until && Date.parse(until) <= now || !(t >= since)) continue;
    [latest, since] = [item, t];
  }
  return latest;
}

const CARRYING = new Set<Posture>(["walk", "stand", "talk", "sit", "ground", "away", "awaysit", "skate", "sled"]);
/** What somebody is seen with: nothing while the hands are needed for something else. */
export function carriedBy({one, posture, plays, act, fishing, present, takes, puts, deal}: Pick<Body, "one" | "posture" | "plays" | "act" | "fishing" | "present" | "takes" | "puts" | "deal">, now: number, treats = false): string | null {
  if (plays || act || fishing || present || takes || puts || deal || one.asleep || one.hand || !CARRYING.has(posture)) return null;
  return heldAt(one.holding, now, treats);
}

/** From behind, a thing is in front of whoever holds it, so that the body covers a part. */
export const fromBehind = (posture: Posture) => posture === "away" || posture === "awaysit";

type Hand = {at: At; r: number};
/** The near hand of those without a look, as `figure` in sprites.tsx draws them. */
const BARE: Record<"ai" | "human", Partial<Record<Posture, Hand>> & {stand: Hand}> = {
  ai: {stand: {at: [-62, -76], r: 15}, talk: {at: [-60, -96], r: 15}, sit: {at: [-34, -72], r: 15}, ground: {at: [50, -36], r: 15}, away: {at: [-60, -74], r: 14}, awaysit: {at: [-60, -74], r: 14}, skate: {at: [-42, -114], r: 18.6}, sled: {at: [-58, -75], r: 17.1}},
  human: {stand: {at: [-60, -84], r: 14.7}, sit: {at: [-50, -47], r: 14.7}, ground: {at: [-50, -47], r: 14.7}, away: {at: [-60, -74], r: 14}, awaysit: {at: [-60, -74], r: 14}, skate: {at: [-42, -114], r: 14.1}, sled: {at: [-58, -75], r: 13}},
};
const TILT = 8 * Math.PI / 180;

/** The hand that holds something, from the point between the feet of a figure that looks to the right. `build` is missing for those without a look, `step` goes from 0 to 1 while walking. */
export function handOf(kind: string, build: string | undefined, posture: Posture, step = 0): Hand {
  if (build) {
    const b = BUILDS[build], r = handSize(b);
    if (posture === "skate") {
      const [x, y] = gripAt(b, "walk", 0.25), up = y - 14;
      return {at: [x * Math.cos(TILT) - up * Math.sin(TILT), x * Math.sin(TILT) + up * Math.cos(TILT)], r};
    }
    if (posture === "sled") { const [x, y] = gripAt(b, "ground"); return {at: [x * 0.92 - 24, y * 0.92 - 44], r: r * 0.92}; }
    return {at: gripAt(b, posture === "sit" ? "chair" : posture === "ground" || posture === "awaysit" ? "ground" : posture === "walk" ? "walk" : "stand", step), r};
  }
  if (kind === "human") return posture === "walk" ? {at: step < 0.5 ? [-60, -97] : [-57, -94], r: 14.7} : BARE.human[posture] ?? BARE.human.stand;
  if (posture !== "walk") return BARE.ai[posture] ?? BARE.ai.stand;
  const {dx, bob} = strideAt(step);
  return {at: [-22 - dx * 1.15, -80 - bob - Math.abs(dx) * 0.25], r: 15};
}

const WIDTHS = [32, 64, 128, 256, 512];
/** The grip is at the origin. */
const artOf = (item: string) => item === "rod" ? [-20, -180, 130, 200] : [-50, -80, 100, 160];
/** With the room for its edge. */
const boxOf = (item: string) => { const [x, y, w, h] = artOf(item); return [x - RIM_ROOM, y - RIM_ROOM, w + 2 * RIM_ROOM, h + 2 * RIM_ROOM]; };

export class HeldPictures extends Pictures {
  /** Whether the picture is there. Asks for it the first time. */
  has = (item: string) => Boolean(this.load(`/art/held/${item}.svg`).image);
  /** Of one sky only, so that there are never more than a few. */
  private readonly tinted = new Map<string, HTMLCanvasElement>();
  private sky: Sky = "day";

  /** The hand is at `at`, on the side `side` of the body: 1 is the right, -1 the left. False until the picture is there. */
  draw(c: CanvasRenderingContext2D, item: string, at: At, scale: number, {side, sky, dim, ratio}: {side: number; sky: Sky; dim: readonly number[]; ratio: number}): boolean {
    const {image} = this.load(`/art/held/${item}.svg`), [x, y, w, h] = boxOf(item);
    if (!image) return false;
    if (sky !== this.sky) { this.tinted.clear(); this.sky = sky; }
    const size = WIDTHS.find((one) => one >= w * scale * ratio) ?? WIDTHS[WIDTHS.length - 1], key = `${item}/${size}`;
    let canvas = this.tinted.get(key);
    if (!canvas) {
      const lone = document.createElement("canvas"), unit = size / w, art = artOf(item);
      [lone.width, lone.height] = [size, Math.ceil(size * h / w)];
      const into = lone.getContext("2d")!;
      into.imageSmoothingQuality = "high";
      into.drawImage(image, RIM_ROOM * unit, RIM_ROOM * unit, art[2] * unit, art[3] * unit);
      shade(into, dim);
      canvas = document.createElement("canvas");
      [canvas.width, canvas.height] = [lone.width, lone.height];
      const whole = canvas.getContext("2d")!;
      rim(whole, lone, lone.width, lone.height, unit, sky);
      whole.drawImage(lone, 0, 0);
      this.tinted.set(key, canvas);
    }
    c.save();
    // A rod leans away from the face.
    c.translate(...at); c.scale(item === "rod" ? side * scale : scale, scale);
    c.drawImage(canvas, x, y, w, h);
    c.restore();
    return true;
  }
}
