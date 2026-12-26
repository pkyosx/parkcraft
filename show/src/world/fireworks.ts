import type {View} from "./camera";
import type {Sky} from "./map";

/** The show that the back office starts. */
export type Fireworks = {since: string; until: string};
/** What happens in the park by itself: on one island, near some of its cells, or everywhere. */
export type Passing = {id: string; island?: string; cells?: string[]; at: string};
/** Seconds that the whole show takes, and its last part, which is all there is of the one that happens by itself. */
export const SHOW = 60, SHORT = 24;

/** How far the show is at that moment, in seconds. */
export function showAt({fireworks, passing}: {fireworks?: Fireworks | null; passing?: Passing[]}, now: number): number | null {
  const since = (at: string) => (now - Date.parse(at)) / 1000;
  if (fireworks) { const t = since(fireworks.since); if (t >= 0 && t < SHOW) return t; }
  const own = passing?.find(({id}) => id === "fireworks");
  const t = own ? since(own.at) : -1;
  return t >= 0 && t < SHORT ? SHOW - SHORT + t : null;
}

type Shape = "octopus" | "round";
type Spark = [x: number, y: number, tone: 0 | 1];
/** How far each arm reaches to the side, how low its end is, and how much it hangs. */
const ARMS: [number, number, number][] = [[0.92, -0.12, 0.2], [0.8, 0.16, 0.2], [0.56, 0.4, 0.16], [0.26, 0.6, 0.06]];
/** From -1 to 1. The octopus is a round head with two upright eyes, and eight arms. */
const octopus = (head: number, arm: number): Spark[] => [
  ...Array.from({length: head}, (_, n): Spark => { const a = n / head * Math.PI * 2; return [Math.cos(a) * 0.4, -0.38 + Math.sin(a) * 0.4, 0]; }),
  ...[-1, 1].flatMap((side) => [0, 1, 2, 3].map((n): Spark => [side * 0.14, -0.4 + n * 0.045, 1])),
  ...[-1, 1].flatMap((side) => ARMS.flatMap(([reach, low, hang], nth) => Array.from({length: arm}, (_, n): Spark => {
    const p = n / (arm - 1);
    return [side * (0.27 - nth * 0.07 + (reach - 0.27 + nth * 0.07) * p), 0.06 + low * p + hang * Math.sin(p * Math.PI), p > 0.7 ? 1 : 0];
  }))),
];
const round = (rings: [number, number, 0 | 1][]): Spark[] => rings.flatMap(([r, count, tone]) => Array.from({length: count}, (_, n): Spark => { const a = (n + r * 3) / count * Math.PI * 2; return [Math.cos(a) * r, Math.sin(a) * r, tone]; }));
/** A phone gets fewer sparks, and fewer at the same time: it has to stay smooth. */
type Kind = "phone" | "wide";
const SPARKS: Record<Kind, Record<Shape, Spark[]>> = {
  wide: {octopus: octopus(40, 14), round: round([[1, 30, 0], [0.74, 24, 1], [0.48, 16, 0], [0.22, 8, 1]])},
  phone: {octopus: octopus(36, 12), round: round([[1, 20, 0], [0.62, 13, 1], [0.28, 6, 0]])},
};

/** Where it bursts is a part of the sky, from its left and its top. */
export type Shot = {start: number; u: number; v: number; size: number; shape: Shape; tones: [string, string]};
const TONES: [string, string][] = [["#ff9cc4", "#ffe39a"], ["#7df0da", "#fff4dc"], ["#ffc44d", "#ff8f6b"], ["#b99bff", "#ffe39a"], ["#ff8585", "#fff4dc"], ["#7fc4ff", "#ffffff"]];
/** Seconds that one goes up, and that it is seen. */
export const RISE = 1.1, BLOOM = 5;
/** One after another from side to side, every third an octopus. */
const oneByOne = (count: number, every: number) => Array.from({length: count}, (_, n): Shot => ({start: n * every, u: [0.28, 0.72, 0.5, 0.16, 0.84][n % 5], v: [0.4, 0.3, 0.52, 0.28, 0.46][(n * 2) % 5], size: n % 3 ? 0.2 + n % 4 * 0.02 : 0.27, shape: n % 3 ? "round" : "octopus", tones: TONES[n % TONES.length]}));
const allAtOnce = (count: number, every: number) => Array.from({length: count}, (_, n): Shot => ({start: 44.5 + n * every, u: [0.12, 0.88, 0.34, 0.66][n % 4], v: [0.3, 0.42, 0.62][n % 3], size: 0.2, shape: "round", tones: TONES[(n * 5) % TONES.length]}));
const LAST: Shot = {start: 53, u: 0.5, v: 0.48, size: 0.5, shape: "octopus", tones: TONES[0]};
export const SHOTS: Record<Kind, Shot[]> = {
  phone: [...oneByOne(16, 2.8), ...allAtOnce(6, 1.2), LAST],
  // The largest octopus opens between two columns of others.
  wide: [...oneByOne(23, 1.9), ...allAtOnce(18, 0.42), LAST, ...[[0.12, 0.24, 0.27], [0.88, 0.24, 0.27], [0.2, 0.62, 0.24], [0.8, 0.62, 0.24], [0.06, 0.52, 0.2], [0.94, 0.52, 0.2], [0.3, 0.2, 0.17], [0.7, 0.2, 0.17]].map(([u, v, size], n): Shot => ({start: 53 + Math.floor(n / 2) * 0.25, u, v, size, shape: n < 2 ? "octopus" : "round", tones: TONES[[3, 3, 1, 1, 2, 2, 5, 5][n]]}))],
};
/** What is in the sky for those who want no motion. */
const STILL: Shot[] = [{...SHOTS.phone[1], u: 0.14, v: 0.26}, {...SHOTS.phone[2], u: 0.86, v: 0.3}, LAST];
/** The light goes down, so that the sparks can be seen by day as well. */
const DARK: Record<Sky, number> = {day: 0.66, dusk: 0.58, night: 0.5};

const pictures = new Map<string, HTMLCanvasElement>();
/** A gradient over a large area costs far more in every frame than a small picture of it. */
function pictured(key: string, w: number, h: number, gradient: (c: CanvasRenderingContext2D) => CanvasGradient) {
  let picture = pictures.get(key);
  if (!picture) {
    picture = Object.assign(document.createElement("canvas"), {width: w, height: h});
    const c = picture.getContext("2d")!;
    c.fillStyle = gradient(c); c.fillRect(0, 0, w, h);
    pictures.set(key, picture);
  }
  return picture;
}
const glowOf = (tone: string) => pictured(tone, 64, 64, (c) => { const g = c.createRadialGradient(32, 32, 0, 32, 32, 32); g.addColorStop(0, tone); g.addColorStop(1, `${tone}00`); return g; });
const shadeOf = (low: number) => pictured(`shade ${low}`, 1, 128, (c) => { const g = c.createLinearGradient(0, 0, 0, 128); g.addColorStop(0, "#120e34"); g.addColorStop(low, "rgb(18 14 52 / .75)"); g.addColorStop(1, "rgb(18 14 52 / .3)"); return g; });

/** Fireworks in the upper part of the view, wherever the visitor looks. `top` is where the header ends. */
export function paintFireworks(c: CanvasRenderingContext2D, view: View, top: number, sky: Sky, t: number, still: boolean) {
  const high = (view.h - top) * (view.w < view.h ? 0.5 : 0.72), unit = Math.min(view.w * 0.95, high);
  const kind = view.w < 600 ? "phone" : "wide";
  c.save();
  c.globalAlpha = DARK[sky] * (still ? 1 : Math.min(1, t / 1.5, (SHOW - t) / 1.5));
  c.drawImage(shadeOf(view.w < view.h ? 0.6 : 0.75), 0, 0, view.w, view.h);
  c.lineCap = "round";
  for (const {start, u, v, size, shape, tones} of still ? STILL : SHOTS[kind]) {
    const at = still ? RISE + 1.4 : t - start;
    if (at < 0 || at > RISE + BLOOM) continue;
    const [x, y, r] = [u * view.w, top + v * high, size * unit];
    if (at < RISE) {
      const p = at / RISE, low = top + high * 1.25, height = (q: number) => low + (y - low) * (1 - (1 - q) ** 2);
      c.globalAlpha = 0.9; c.strokeStyle = tones[1]; c.lineWidth = Math.max(2, unit * 0.005);
      c.beginPath(); c.moveTo(x, height(Math.max(0, p - 0.14))); c.lineTo(x, height(p)); c.stroke();
      continue;
    }
    const p = (at - RISE) / BLOOM, open = 1 - (1 - Math.min(1, p * 4)) ** 3, fade = p < 0.55 ? 1 : 1 - (p - 0.55) / 0.45;
    c.globalAlpha = 0.3 * fade * open; c.drawImage(glowOf(tones[0]), x - r * 1.4, y - r * 1.4, r * 2.8, r * 2.8);
    c.globalAlpha = fade;
    for (const tone of [0, 1] as const) {
      c.fillStyle = c.strokeStyle = tones[tone];
      const tail = shape === "round" ? 0.5 * Math.max(0, 1 - p * 2.2) : 0;
      if (tail) {
        c.lineWidth = Math.max(1.5, r * 0.022);
        c.beginPath();
        for (const [sx, sy, own] of SPARKS[kind][shape]) if (own === tone) { c.moveTo(x + sx * r * open * (1 - tail), y + sy * r * open * (1 - tail)); c.lineTo(x + sx * r * open, y + (sy * open + p * p * 0.3) * r); }
        c.stroke();
      }
      c.beginPath();
      SPARKS[kind][shape].forEach(([sx, sy, own], n) => {
        if (own !== tone) return;
        const twinkle = still || p < 0.3 ? 1 : 0.6 + 0.4 * Math.sin(t * 11 + n * 2.4);
        const d = Math.max(1.8, r * (size > 0.4 ? 0.026 : 0.038) * (kind === "phone" && shape === "round" ? 1.25 : 1) * twinkle);
        const [px, py] = [x + sx * r * open, y + (sy * open + p * p * 0.3) * r];
        c.moveTo(px + d, py); c.arc(px, py, d, 0, 7);
      });
      c.fill();
    }
  }
  c.restore();
}
