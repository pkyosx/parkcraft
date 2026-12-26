// The whole ring of islands: how far it reaches and from where all of it can be seen.
import {ISLES, PIERS} from './layout';
import {clamp, damp, smooth} from './math';
const xs = ISLES.flatMap((q) => [q.x - q.rx * 1.12, q.x + q.rx * 1.12]), zs = [...ISLES.flatMap((q) => [q.z - q.rz * 1.12, q.z + q.rz * 1.12]), ...PIERS.map((p) => p.z1 + p.deep)];
/** Land on every side. */
export const LAND = {west: Math.min(...xs), east: Math.max(...xs), north: Math.min(...zs), south: Math.max(...zs)};
export const MIDDLE: [number, number] = [(LAND.west + LAND.east) / 2, (LAND.north + LAND.south) / 2];
/** A circle around MIDDLE with all the land in it. */
export const REACH = Math.max(...ISLES.map((q) => Math.hypot(q.x - MIDDLE[0], q.z - MIDDLE[1]) + Math.max(q.rx, q.rz) * 1.12));

type Spot = {x: number; z: number};
type Look = {x: number; z: number; yaw: number; pitch: number; dist: number};
const known = new Map<string, Look>();
/** How high the buildings reach over the sea. */
const TOP: Record<string, number> = {reversi: 148, ninetynine: 92, bluff: 72, hearts: 78, lighthouse: 72, armies: 62, gate: 62};
/** What the buttons and words cover at the top and at the bottom, in pixels. */
const edges = (w: number): [number, number] => (w < 600 ? [194, 66] : w < 1000 ? [124, 16] : [78, 16]);
/** Whether all these places, [x, z, height], are between the buttons for a camera that looks at [0, z]. */
const inside = (ends: number[][], w: number, h: number, tan: number, c: number, s: number, side: number, top: number, bottom: number, dist: number, z: number) => ends.every(([a, b, y]) => { const near = dist - (b - z) * c - y * s, up = y * c - (b - z) * s; return near > 1 && Math.abs(a) < near * tan * (w / h) * side && up < near * tan * (1 - (2 * top) / h) && -up < near * tan * (1 - (2 * bottom) / h); });
/** The nearest view from the south, or from the north if it looks back, that has all of these islands between the buttons. w and h are the size of the page; tan is that of half the angle of the camera from top to bottom. */
const around = (ids: string[], w: number, h: number, tan: number, pitch: number, side: number, back: boolean): Look => {
  const key = [ids.length, w, h, back].join(), had = known.get(key); if (had) return {...had};
  const [top, bottom] = edges(w), c = Math.cos(pitch), s = Math.sin(pitch), own = ISLES.filter((q) => ids.includes(q.id)), piers = PIERS.filter((p) => own.includes(ISLES[p.isle])), /** Seen from the north, everything lies the other way round. */ sign = back ? -1 : 1, all = own.map((q) => ({...q, x: q.x * sign, z: q.z * sign, /** Its tower leans over the shore on this side. */ lean: q.id === 'ninetynine' ? sign : 0}));
  const ends = [...all.flatMap((q) => [[q.x - q.rx * (q.lean < 0 ? 1.24 : 1.05), q.z, q.lean < 0 ? 80 : 0], [q.x + q.rx * (q.lean > 0 ? 1.24 : 1.05), q.z, q.lean > 0 ? 80 : 0], [q.x, q.z - q.rz * 0.3, TOP[q.id] ?? 45], [q.x, q.z + q.rz * 1.1, 0]]), ...piers.map((p) => [p.x * sign, (p.z1 + p.deep) * sign, 0])], middle = back ? -MIDDLE[1] : MIDDLE[1];
  const fits = (dist: number, z: number) => inside(ends, w, h, tan, c, s, side, top, bottom, dist, z);
  for (let dist = 300; dist < 9000; dist *= 1.015) {
    const at = (d: number) => Array.from({length: 301}, (_, i) => middle - 1200 + i * 8).filter((z) => fits(d, z)); if (!at(dist).length) continue;
    // The very nearest view has the ring at one end of a tall screen.
    const good = at(w < h ? (dist *= 1.05) : dist); if (good.length) { const z = good[good.length >> 1], view = {x: 0, z: back ? -z : z, yaw: back ? Math.PI : 0, pitch, dist}; known.set(key, view); return {...view}; }
  }
  return {x: 0, z: MIDDLE[1], yaw: back ? Math.PI : 0, pitch, dist: 3000};
};
/** back: from the north, for a camera that looks south, so that it does not have to turn around on its way. */
export const overview = (w: number, h: number, tan: number, back = false) => around(ISLES.filter((q) => q.id).map((q) => q.id), w, h, tan, w < h ? 1 : 0.74, 0.97, back);
/** The name over the arch, and the near edge of the square. */
const GATE = [[-29, 9, 50], [29, 9, 50], [0, 50, 2]];
/** Where the opening ends: 入口島, near enough to tell its residents apart, with the name of the park and the square between the buttons. A low screen has no room for both. */
export const arrival = (w: number, h: number, tan: number, top: number, bottom: number): Look => {
  const low: Look = {x: 6, z: 31, yaw: 0, pitch: 0.64, dist: 105}, most = w < h ? 420 : 172;
  const pitch = 0.56, c = Math.cos(pitch), s = Math.sin(pitch), key = ['gate', w, h, top, bottom].join(), had = known.get(key); if (had) return {...had};
  for (let dist = w < h ? 130 : 100; dist < most; dist += 2) { const good = Array.from({length: 121}, (_, i) => i - 40).filter((z) => inside(GATE, w, h, tan, c, s, 0.99, top, bottom, dist, z)); if (good.length) { const view = {x: 0, z: good[good.length >> 1], yaw: 0, pitch, dist}; known.set(key, view); return {...view}; } }
  return w < h ? {x: 4, z: 24, yaw: 0, pitch: 0.7, dist: 150} : low;
};
/** Goes along with somebody the camera came down to. Only what was off at the start is made up slowly: he would walk ahead of a camera that is always a little behind, near enough to leave a narrow screen. */
export const goWith = (want: Spot, cam: Spot, was: Spot | null, to: Spot, dt: number) => { for (const k of ['x', 'z'] as const) { const step = was ? to[k] - was[k] : 0; cam[k] += step; want[k] = damp(want[k] + step, to[k], 3, dt); } };
/** On the square of 入口島, under the arch, with the fountain, the pier and the sea ahead. A little over the heads of those who stand there: nobody hides the others, and nobody who comes by lifts the camera. */
export const square = (w: number, h: number): Look => ({x: -1, z: 31, yaw: 3, pitch: w < h ? 0.11 : 0.14, dist: w < h ? 34 : 27});
/** A view from an earlier visit, or null if it is not one. */
export const viewFrom = (words: string | null, farthest: number): Look | null => {
  try { const q = JSON.parse(words ?? '') as Look; if (!q || ![q.x, q.z, q.yaw, q.pitch, q.dist].every((n) => typeof n === 'number' && Number.isFinite(n))) return null; return {x: clamp(q.x, LAND.west, LAND.east), z: clamp(q.z, LAND.north, LAND.south), yaw: q.yaw % (Math.PI * 2), pitch: clamp(q.pitch, 0.06, 1.35), dist: clamp(q.dist, 9, farthest)}; } catch { return null; }
};
export const WAIT = 2, DOWN = 6.5, /** Down to the square. */ SOON = 1.2, QUICK = 4;
/** Whether a camera that is turned like this looks south. */
export const south = (yaw: number) => Math.cos(yaw) < 0;
/** The camera t seconds after the start: first the whole ring, then slowly down; null when it has arrived. */
export const tourAt = (t: number, from: Look, to: Look, wait = WAIT, down = DOWN): Look | null => {
  if (t >= wait + down) return null;
  const e = smooth(0, 1, (t - wait) / down), dist = from.dist * (to.dist / from.dist) ** e, k = (from.dist - dist) / (from.dist - to.dist);
  return {x: from.x + (to.x - from.x) * k, z: from.z + (to.z - from.z) * k, yaw: from.yaw + (to.yaw - from.yaw) * e, pitch: from.pitch + (to.pitch - from.pitch) * e, dist};
};
