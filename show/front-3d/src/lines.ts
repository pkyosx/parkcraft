// The boats and balloons of the timetable. One boat goes to and fro between 入口島 and each other island; balloons fly between any two.
import {ISLES, PIERS, isleOf} from './layout';
import {clamp, mix, smooth} from './math';
import {along} from './nav';
import type {Nav, Route} from './nav';

export type Side = 0 | 1;
type Point = [number, number];
export const LINES = ISLES.filter((q) => q.id && q.id !== 'gate').map((q) => q.id);
const ROW = 10, HALF = 30000, CROSS = 20000;
const pierOf = (id: string) => PIERS.findIndex((p) => ISLES[p.isle].id === id);
/** Boats lie at 入口島 on the side of their own island, 0 west and 1 east, and at their island on the side of 入口島. */
export const sideOf = (line: string, at: string): Side => (ISLES[isleOf(line)].x > ISLES[isleOf('gate')].x === (at === 'gate') ? 1 : 0);
/** All boats lie at 入口島 in the same ten seconds of a minute, side by side; those to the south are the farthest out, so that no two ways cross there. */
const rowOf = (line: string) => LINES.filter((id) => sideOf(id, 'gate') === sideOf(line, 'gate')).sort((a, b) => ISLES[isleOf(a)].z - ISLES[isleOf(b)].z).indexOf(line);
/** Where the boat of a line lies; at an island without a pier, off its southern shore. */
export const berthOf = (nav: Nav, line: string, at: string): Point => {
  const pier = pierOf(at), q = ISLES[isleOf(at)]; if (pier < 0) return [q.x, q.z + q.rz * 1.1 + 22];
  const [x, z] = nav.berth(pier, sideOf(line, at)); return [x, z + (at === 'gate' ? rowOf(line) * ROW : 0)];
};
const ways = new Map<string, Route>(), turnOf = (side: Side) => (side ? 1 : -1);
/** From the island to 入口島; the way back is the same in the other direction. */
export const lineOf = (nav: Nav, line: string): Route => { let way = ways.get(line); if (!way) ways.set(line, (way = nav.sailTo(berthOf(nav, line, line), turnOf(sideOf(line, line)), berthOf(nav, line, 'gate'), turnOf(sideOf(line, 'gate'))))); return way; };
/** since is the time since the boat left the island: 20 s to 入口島, 10 s there, 20 s back, 10 s there. */
export const boatAt = (nav: Nav, line: string, since: number) => {
  const way = lineOf(nav, line), ms = ((since % (HALF * 2)) + HALF * 2) % (HALF * 2), back = ms >= HALF, t = clamp((ms % HALF) / CROSS), done = t * t * (3 - 2 * t), d = (back ? 1 - done : done) * way.length, a = along(way, d - 4), b = along(way, d + 4), p = along(way, d), k = back ? -1 : 1;
  // It backs out of the berth and turns round in open water.
  return {x: p.x, z: p.z, yaw: Math.atan2((b.x - a.x) * k, (b.z - a.z) * k) + Math.PI * (1 - smooth(0.12, 0.34, t)), speed: clamp(t * (1 - t) * 6)};
};

/** Height of the balloon over the bottom of its basket. */
export const BASKET = 10.8;
/** Balloons land on the water beside the pier; slot tells apart those that are there together. */
export const landing = (nav: Nav, id: string, slot: number): Point => { const pier = pierOf(id), q = ISLES[isleOf(id)], side = slot % 2 ? -1 : 1, off = 22 + (slot >> 1) * 34; return pier < 0 ? [q.x + side * off, q.z + q.rz * 1.1 + 22] : [PIERS[pier].x + side * off, PIERS[pier].z1]; };
const roofs = new Map<string, number>();
/** A balloon flies straight and above every roof on its way; t is 0 at the start and 1 at the end. */
export const balloonAt = (nav: Nav, from: string, to: string, t: number, slots: Point = [0, 0]) => {
  const a = landing(nav, from, slots[0]), b = landing(nav, to, slots[1]), id = [from, to, slots].join(), far = Math.hypot(b[0] - a[0], b[1] - a[1]) || 1; let roof = roofs.get(id);
  if (roof === undefined) { roof = 0; for (let i = 0; i <= 60; i++) for (const side of [-14, 0, 14]) roof = Math.max(roof, nav.topAt(mix(a[0], b[0], i / 60) - ((b[1] - a[1]) / far) * side, mix(a[1], b[1], i / 60) + ((b[0] - a[0]) / far) * side)); roofs.set(id, roof); }
  const e = smooth(0.12, 0.88, t); return {x: mix(a[0], b[0], e), y: BASKET + 0.4 + (roof + 16) * smooth(0, 0.16, t) * smooth(1, 0.84, t), z: mix(a[1], b[1], e)};
};
