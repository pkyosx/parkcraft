import type {At} from "./map";
import {HIGH} from "./fishing";
import type {Catch, Fishing} from "./fishing";
import {depthOf, drawThing, sizeOf} from "./things";
import type {Box} from "./room";

const SPLASH = "rgb(255 255 255 / .85)";
const smooth = (p: number) => { const q = Math.min(1, Math.max(0, p)); return q * q * (3 - 2 * q); };

/** The rod in the hand and the line to the float. The feet are at `feet` and the figure is `scale` times the size it is drawn in; `float` is missing for those too far from the water. */
export function rod(c: CanvasRenderingContext2D, feet: At, scale: number, left: boolean, {phase, at}: Fishing, time: number, pose: string, float?: At) {
  const side = left ? -1 : 1;
  const point = (x: number, y: number): At => [feet[0] + side * x * scale, feet[1] + y * scale];
  const bites = phase === "bite";
  const [hx, hy] = pose === "ground" ? [64, -42] : pose === "awaysit" ? [60, -74] : [54, -74];
  const jerk = bites ? 10 * Math.sin(time * 13) : 0;
  const hand = point(hx - 14, hy + 10), bend = point(hx + 50, hy - 120), tip = float ? point(hx + 104, hy - (bites ? 92 : 142) + jerk) : point(hx + 34, hy - 190);
  c.lineCap = "round";
  if (float) {
    // It lies still, then goes under again and again.
    const dip = bites ? 9 + 7 * Math.sin(time * 9) : 2.5 * Math.sin(time * 1.9);
    const [x, y] = float, r = Math.max(2.6, 13 * scale);
    c.strokeStyle = SPLASH; c.lineWidth = Math.max(1, 4 * scale);
    for (const n of bites ? [0, 1, 2] : [0, 1]) {
      const p = ((time * (bites ? 1.1 : 0.35) + n / (bites ? 3 : 2)) % 1 + 1) % 1;
      c.save(); c.globalAlpha *= 1 - p; c.beginPath(); c.ellipse(x, y, r * (1 + p * (bites ? 4 : 2.6)), r * (0.35 + p * (bites ? 1.5 : 0.9)), 0, 0, 7); c.stroke(); c.restore();
    }
    c.strokeStyle = "rgb(255 255 255 / .8)"; c.lineWidth = Math.max(0.8, 3 * scale);
    c.beginPath(); c.moveTo(...tip); c.quadraticCurveTo((tip[0] + x) / 2, (tip[1] + y) / 2 + (bites ? 0 : 34 * scale), x, y + (dip - 12) * scale); c.stroke();
    // What is under water is cut off.
    c.save(); c.beginPath(); c.rect(x - r * 2, y - r * 6, r * 4, r * 6.4); c.clip();
    c.fillStyle = "#fffaf0"; c.beginPath(); c.arc(x, y + (dip - 4) * scale, r, 0, 7); c.fill();
    c.fillStyle = "#ff5a4d"; c.beginPath(); c.arc(x, y + (dip - 4) * scale, r, Math.PI, 0); c.fill();
    c.restore();
  }
  c.strokeStyle = "#6b4028"; c.lineWidth = Math.max(1.4, 9 * scale);
  c.beginPath(); c.moveTo(...hand); c.quadraticCurveTo(...bend, ...tip); c.stroke();
  c.strokeStyle = "#ffc862"; c.lineWidth = Math.max(2, 14 * scale);
  c.beginPath(); c.moveTo(...hand); c.lineTo(...point(hx + 4, hy - 16)); c.stroke();
  if (bites) {
    const [x, y] = point(0, -330 - 10 * Math.abs(Math.sin(at * 6)) * smooth(2 - at));
    const r = Math.max(7, 40 * scale);
    c.fillStyle = "#ffc862"; c.beginPath(); c.arc(x, y, r, 0, 7); c.fill();
    c.strokeStyle = "#2a2147"; c.lineWidth = r * 0.3;
    c.beginPath(); c.moveTo(x, y - r * 0.5); c.lineTo(x, y + r * 0.08); c.moveTo(x, y + r * 0.5); c.lineTo(x, y + r * 0.51); c.stroke();
  }
}

/** Comes out of the water in an arc, is held up over the head and then in front of the chest. Answers how far it reaches. */
export function heldUp(c: CanvasRenderingContext2D, feet: At, scale: number, {item, cm}: Pick<Catch, "item" | "cm">, at: number, still: boolean, room: {top: number; w: number}, from?: At): Box {
  const p = still || !from ? 1 : smooth(at / 0.8), low = still ? 0 : smooth((at - HIGH) / 0.5);
  const full = sizeOf(cm), size = full + (Math.min(full, 1.2) - full) * low;
  const [w, h] = [104 * size * scale, Math.max(depthOf(item) + 16, 72) * size * scale];
  const over: At = [feet[0], feet[1] - (270 + depthOf(item) * full + (108 - 270 - depthOf(item) * full) * low) * scale];
  // Under the header there is no room over the head, so it goes beside it. The caption takes a row as well.
  if (over[1] - h < room.top + 34 && low < 1) { over[0] += (w + 84 * scale) * (1 - low); over[1] = room.top + 34 + h; }
  over[0] = Math.max(w + 4, Math.min(room.w - w - 4, over[0]));
  const [x, y] = from ? [from[0] + (over[0] - from[0]) * p, from[1] + (over[1] - from[1]) * p - Math.sin(Math.PI * p) * 130 * scale] : over;
  c.save(); c.translate(x, y);
  if (p === 1 && low < 1) {
    // Bright rays, so that it stands out against any sky.
    c.save(); c.globalAlpha *= 1 - low; c.scale(1, h / w); c.rotate(still ? 0 : at * 0.5); c.fillStyle = "rgb(255 236 170 / .5)";
    c.beginPath();
    for (let n = 0; n < 10; n++) { const a = n * Math.PI / 5; c.moveTo(0, 0); c.arc(0, 0, w * 1.4, a, a + 0.32); c.closePath(); }
    c.fill();
    c.fillStyle = "rgb(255 250 235 / .92)"; c.beginPath(); c.arc(0, 0, w, 0, 7); c.fill(); c.restore();
  }
  c.rotate(still ? 0 : p < 1 ? (1 - p) * 5 : 0.08 * Math.sin(at * 7) * (1 - low));
  c.scale(size * scale, size * scale);
  drawThing(c, item);
  c.restore();
  return {x: x - w, y: y - h, w: w * 2, h: h * 2, weight: 12};
}
