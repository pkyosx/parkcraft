import type {At} from "./map";
import {LANDS, OPENS} from "./presents";
import type {Present, Wrap} from "./presents";
import {depthOf, drawThing} from "./things";

const EDGE = "#fff8e6", INK = "#2a2147";
const PARTY = ["#ffc862", "#ff7d61", "#6fd9c8", "#b59bf5", "#fff"];
const smooth = (p: number) => { const q = Math.min(1, Math.max(0, p)); return q * q * (3 - 2 * q); };

/** A present around the middle of its lower edge, about 70 wide. `lid` is how far the lid is off, from 0 to 1. The tag tells it from presents that are part of the scenery. */
function box(c: CanvasRenderingContext2D, [paper, ribbon]: Wrap, lid = 0) {
  c.fillStyle = "rgb(0 0 0 / .18)"; c.beginPath(); c.ellipse(0, 1, 42, 7, 0, 0, 7); c.fill();
  c.strokeStyle = EDGE; c.lineWidth = 9; c.lineJoin = "round";
  c.fillStyle = paper; c.beginPath(); c.roundRect(-33, -46, 66, 46, 6); c.stroke(); c.fill();
  c.fillStyle = "rgb(0 0 0 / .1)"; c.fillRect(-33, -46, 66, 9);
  c.fillStyle = ribbon; c.fillRect(-7, -46, 14, 46);
  c.save(); c.translate(lid * 62, -46 - Math.sin(Math.PI * Math.min(1, lid * 0.75)) * 74 + lid * 42); c.rotate(lid * 1.3);
  c.strokeStyle = EDGE; c.lineWidth = 9; c.beginPath(); c.roundRect(-39, -17, 78, 19, 6); c.stroke();
  c.fillStyle = paper; c.fill();
  c.fillStyle = ribbon; c.fillRect(-7, -17, 14, 19);
  c.strokeStyle = ribbon; c.lineWidth = 8; c.lineCap = c.lineJoin = "round";
  c.beginPath(); c.moveTo(0, -18); c.bezierCurveTo(-34, -46, -34, -12, 0, -18); c.bezierCurveTo(34, -46, 34, -12, 0, -18); c.stroke();
  c.restore();
  c.save(); c.translate(9, -40); c.rotate(-0.3);
  c.strokeStyle = INK; c.lineWidth = 3; c.beginPath(); c.moveTo(0, 0); c.lineTo(10, 7); c.stroke();
  c.fillStyle = "#fffdf4"; c.beginPath(); c.moveTo(6, 14); c.lineTo(14, 4); c.lineTo(40, 4); c.lineTo(40, 28); c.lineTo(14, 28); c.closePath(); c.stroke(); c.fill();
  c.fillStyle = "#e8405c"; c.beginPath(); c.arc(23, 14, 4.5, 0, 7); c.arc(31, 14, 4.5, 0, 7); c.moveTo(18.5, 16); c.lineTo(35.5, 16); c.lineTo(27, 25); c.fill();
  c.restore();
}

/** Presents on the ground: a row of up to three, and the rest on top of them. The feet are at the origin of the figure. */
export function pile(c: CanvasRenderingContext2D, [x, y]: At, scale: number, count: number, wrap: (n: number) => Wrap, side: number) {
  c.save(); c.translate(x, y); c.scale(scale, scale);
  for (let n = 0; n < Math.min(5, count); n++) { c.save(); c.translate(side * (n < 3 ? n * 62 : (n - 3) * 62 + 31), n < 3 ? (n % 2) * 6 : -62); box(c, wrap(n)); c.restore(); }
  c.restore();
}

type Content = Pick<Present, "wrapped" | "item">;
/** What is given: a box, or the thing itself if nobody wrapped it. */
function given(c: CanvasRenderingContext2D, {wrapped, item}: Content, wrap: Wrap) {
  if (wrapped || !item) return box(c, wrap);
  c.translate(0, -depthOf(item) * 0.7); c.scale(0.7, 0.7);
  drawThing(c, item);
}

/** On its way from one to the other. */
export function flying(c: CanvasRenderingContext2D, from: At, to: At, scale: number, present: Content, wrap: Wrap, at: number, still: boolean) {
  const p = still ? 1 : smooth(at / LANDS);
  if (p === 1) return;
  c.save();
  c.translate(from[0] + (to[0] - from[0]) * p, from[1] + (to[1] - from[1]) * p - Math.sin(Math.PI * p) * 150 * scale);
  c.rotate(Math.sin(Math.PI * p) * 0.25); c.scale(scale, scale);
  given(c, present, wrap);
  c.restore();
}

/** On the ground for whoever comes next, on a light patch that tells it from the scenery. */
export function left(c: CanvasRenderingContext2D, [x, y]: At, scale: number, present: Content, wrap: Wrap) {
  c.save(); c.translate(x, y); c.scale(scale, scale);
  c.fillStyle = "rgb(255 248 220 / .75)"; c.beginPath(); c.ellipse(0, 0, 64, 17, 0, 0, 7); c.fill();
  given(c, present, wrap);
  c.restore();
}

/** Held out by somebody, to nobody who can be seen. */
export function offered(c: CanvasRenderingContext2D, [x, y]: At, scale: number, present: Present, wrap: Wrap) {
  c.save(); c.translate(x, y); c.scale(scale, scale);
  given(c, present, wrap);
  c.restore();
}

/** Shakes, springs open and throws confetti. */
export function opening(c: CanvasRenderingContext2D, [x, y]: At, scale: number, wrap: Wrap, at: number, still: boolean) {
  const shakes = !still && at < OPENS - 0.3, lid = still ? 1 : smooth((at - OPENS + 0.3) / 0.6);
  c.save(); c.translate(x, y); c.scale(scale, scale);
  if (shakes) { c.translate(Math.sin(at * 42) * 5, -Math.abs(Math.sin(at * 9)) * 10); c.rotate(Math.sin(at * 34) * 0.09); }
  box(c, wrap, lid);
  c.restore();
  const gone = still ? 0.6 : at - OPENS + 0.2;
  if (gone <= 0 || gone > 2.4) return;
  c.save(); c.translate(x, y - 50 * scale); c.scale(scale, scale); c.globalAlpha *= Math.min(1, (2.4 - gone) * 1.6);
  for (let n = 0; n < 26; n++) {
    const a = -Math.PI / 2 + ((n * 0.618) % 1 - 0.5) * 2.3, fast = 190 + (n * 47) % 150;
    c.save(); c.translate(Math.cos(a) * fast * gone, Math.sin(a) * fast * 1.35 * gone + 190 * gone * gone); c.rotate(n + gone * (n % 2 ? 7 : -6));
    c.fillStyle = PARTY[n % PARTY.length]; c.fillRect(-8, -5, 16, 10); c.restore();
  }
  c.restore();
}
