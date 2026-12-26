import type {LookData} from "../kit/person";
import type {At, Sky} from "./map";

/** Ways to stay in the hot spring, as the server names them. */
export type Bath = "soak" | "footbath" | "sand";
const BATHS: ReadonlySet<string> = new Set<Bath>(["soak", "footbath", "sand"]);
export const isBath = (what: string | undefined): what is Bath => what !== undefined && BATHS.has(what);

/** Measures of a figure that stands: how high the top of its head and its chin are, and how large its towel is. */
export type Head = {top: number; neck: number; towel?: number; /** The hat is a part of the picture: what is seen of the head without it, up from the feet, and how much lower the towel lies to cover the rest. */ bare?: {from: number; to: number; high: number; lower: number}};
/** The staff. */
export const OCTOPUS: Head = {top: 184, neck: 66, towel: 4, bare: {from: -72, to: 108, high: 203, lower: 10}};

/** All lengths are in the units a resident is drawn in, from the seat: how much of the chin is covered. */
const SINK = {soak: 12, sand: 4};
/** Heads by themselves are drawn larger, or they are lost between the rocks. */
const LARGER = 1.2;
/** A head in the sand leans away from the body, which lies to the right. */
const LEAN = -0.35;
/** Where somebody on the bench has its feet, and where the water is. */
const FEET = 78, WATER = 92;
/** Where the name goes, below the rings and the sand. */
const LOW = {soak: 26, footbath: WATER, sand: 38};

const RINGS: Record<Sky, string> = {day: "#c8f4ec", dusk: "#ffd9c4", night: "#9bc4f0"};
const TOWEL: Record<Sky, [string, string]> = {day: ["#fffdf6", "#ff7d61"], dusk: ["#ffeadd", "#d8606a"], night: ["#d9d4f4", "#8c3f66"]};
const SAND: Record<Sky, [string, string]> = {day: ["#eec27e", "#ffd99a"], dusk: ["#c9836c", "#de9a7a"], night: ["#665a88", "#7d719c"]};

/** What `Person` gets for a bath. Whatever would show beside the head without its body is left out. */
export const bathing = (bath: Bath, look: LookData, frame: number) => bath === "footbath" ? {look, pose: "chair" as const, shadow: false, time: 1} : {
  look: {...look, top: "tee", neck: "none", back: "none", hand: "none", outfit: "none", hat: bath === "soak" ? "none" : look.hat, /* The water hides the lower half of a beard, and the rest looks like a mask. */ marks: bath === "soak" ? look.marks.filter((mark) => mark !== "beard") : look.marks},
  pose: "stand" as const, shadow: false, time: 1, eyeOpen: frame % 2,
};

const sizeOf = (bath: Bath, big: number) => bath === "footbath" ? 1 : big * LARGER;
const feetOf = (bath: Bath, {neck}: Head) => bath === "footbath" ? FEET : neck + SINK[bath];
/** How far below the seat the feet would be. */
export const sunk = (bath: Bath, head: Head, big = 1) => feetOf(bath, head) * sizeOf(bath, big);

function ring(c: CanvasRenderingContext2D, x: number, y: number, w: number, h: number, line: number, from = 0, to = Math.PI * 2) {
  c.lineWidth = line; c.beginPath(); c.ellipse(x, y, w, h, 0, from, to); c.stroke();
}

function towelOn(c: CanvasRenderingContext2D, y: number, size: number, sky: Sky) {
  const [cloth, stripe] = TOWEL[sky];
  c.save(); c.translate(2, y); c.rotate(-0.1); c.scale(size, size);
  c.fillStyle = cloth;
  c.beginPath(); c.roundRect(-23, -13, 46, 15, 7); c.roundRect(-17, -19, 34, 11, 5.5); c.fill();
  c.strokeStyle = "rgb(23 20 58 / .14)"; c.lineWidth = 1.6; c.beginPath(); c.moveTo(-22, -9); c.lineTo(22, -9); c.stroke();
  c.strokeStyle = stripe; c.lineWidth = 2.6; c.beginPath(); c.moveTo(9, -18); c.lineTo(9, 1); c.moveTo(14, -17); c.lineTo(14, 1); c.stroke();
  c.restore();
}

function heap(c: CanvasRenderingContext2D, sky: Sky) {
  const [sand, light] = SAND[sky];
  c.fillStyle = sand; c.fill(new Path2D("M-92 26C-96 4 -78 -4 -52 4C-20 6 20 -24 56 -34C84 -44 112 -30 130 -6V26Q20 44 -92 26Z"));
  c.fillStyle = light; c.fill(new Path2D("M-82 16C-82 2 -70 -2 -52 6C-20 8 20 -22 56 -32C78 -38 100 -28 114 -10C80 -22 40 -6 0 10Q-44 24 -82 16Z"));
}

type Bather = {at: At; scale: number; /** How large the seat shows a head. */ big?: number; left: boolean; sky: Sky; still: boolean; /** Seconds, a little different for everybody. */ time: number};
/** Draws somebody in a bath. `figure` puts the whole figure with its feet at a point; only what is above the water or the sand is seen of it. Answers where its name goes and how large it is, like a resident who stands. */
export function bathe(c: CanvasRenderingContext2D, bath: Bath, {at: [x, y], scale, big = 1, left, sky, still, time}: Bather, head: Head, figure: (x: number, y: number) => void): {y: number; size: number} {
  const larger = sizeOf(bath, big), {towel = 2} = head, feet = feetOf(bath, head), line = bath === "footbath" ? WATER : 0;
  const bob = still || bath !== "soak" ? 0 : Math.sin(time * 1.6) * 3, wave = still ? 1 : 1 + 0.05 * Math.sin(time * 2);
  const before = c.globalAlpha;
  c.save(); c.translate(x, y); c.scale(larger, larger);
  if (bath === "soak") { c.save(); c.scale(scale, scale); c.globalAlpha = before * 0.45; c.strokeStyle = RINGS[sky]; ring(c, 0, 6, 122 * wave, 28 * wave, 4); c.restore(); }
  c.save();
  if (bath === "sand") c.rotate(LEAN);
  c.beginPath(); c.rect(-280 * scale, -420 * scale, 560 * scale, (420 + line) * scale); c.clip();
  const {bare} = head;
  c.save();
  if (bath === "soak" && bare) { c.beginPath(); c.roundRect((left ? -bare.to : bare.from) * scale, (feet + bob - bare.high) * scale, (bare.to - bare.from) * scale, (bare.high + 40) * scale, 45 * scale); c.clip(); }
  figure(0, (feet + bob) * scale);
  c.restore();
  if (bath === "soak") { c.scale(scale, scale); towelOn(c, feet + bob - head.top + 4 + (bare?.lower ?? 0), towel, sky); }
  c.restore();
  c.scale(scale, scale);
  c.strokeStyle = c.fillStyle = RINGS[sky]; c.lineCap = "round";
  if (bath === "sand") heap(c, sky);
  else if (bath === "footbath") for (const leg of [-14, 26]) ring(c, left ? -leg : leg, line, 25 * wave, 7 * wave, 4.5);
  else {
    c.globalAlpha = before * 0.3; c.beginPath(); c.ellipse(0, 8, 84, 15, 0, 0, 7); c.fill();
    c.globalAlpha = before * 0.85; ring(c, 0, 2, 90 * wave, 17 * wave, 6, 0, Math.PI);
    c.lineWidth = 7; c.beginPath(); c.moveTo(-82, 2); c.quadraticCurveTo(-40, 12, 0, 4); c.quadraticCurveTo(40, -4, 82, 2); c.stroke();
  }
  c.restore();
  const top = feet - head.top - (bath === "soak" ? towel * 18 : 0);
  // Heads are looked for at four fifths of the size of somebody who stands.
  return {y: y + LOW[bath] * larger * scale, size: (LOW[bath] - top) / 0.8 * larger * scale};
}
