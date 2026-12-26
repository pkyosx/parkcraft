// Things that are only there while the park has them in the list `scene` of a place.
import {BOAT} from './boats';
import type {Afloat} from './boats';
import {PIERS} from './layout';
import {lin, mix, rnd} from './math';
import type {V3} from './math';
import {Mesh} from './mesh';
import {K} from './scene-art';
import type {Halo} from './scene-art';

/** Glows at night only. */
const NIGHT = 2, green = lin('#3f9d5c'), WET = lin('#8fd3f5');
const rowboat = () => {
  const m = new Mesh(), N = 10, st = Array.from({length: N + 1}, (_, i) => { const t = i / N; return {x: -4.2 + 8.6 * t, w: 1.9 * Math.pow(Math.sin(Math.PI * Math.min(0.97, 0.2 + t * 0.8)), 0.62) * (t > 0.95 ? 0.3 : 1), top: 1.3 + 0.9 * Math.max(0, (t - 0.55) / 0.45) ** 2}; });
  for (let i = 0; i < N; i++) { const a = st[i], b = st[i + 1]; for (const s of [-1, 1]) { m.quad([a.x, a.top, s * a.w], [b.x, b.top, s * b.w], [b.x * 0.94, -0.7, s * b.w * 0.6], [a.x * 0.94, -0.7, s * a.w * 0.6], green); m.quad([a.x, a.top, s * a.w], [b.x, b.top, s * b.w], [b.x, 0.5, s * b.w * 0.8], [a.x, 0.5, s * a.w * 0.8], K.leafD); } m.quad([a.x, 0.5, -a.w * 0.8], [b.x, 0.5, -b.w * 0.8], [b.x, 0.5, b.w * 0.8], [a.x, 0.5, a.w * 0.8], K.wood); }
  m.quad([st[0].x, st[0].top, -st[0].w], [st[0].x, st[0].top, st[0].w], [st[0].x * 0.94, -0.7, st[0].w * 0.6], [st[0].x * 0.94, -0.7, -st[0].w * 0.6], green); for (const s of [-1, 1]) m.tube(st.map((q): V3 => [q.x, q.top + 0.06, s * q.w]), 0.17, K.cream, 6);
  for (const x of [-2, 0.8]) m.box(x, 0.95, 0, 0.8, 0.18, 2.9, K.woodD);
  m.bar([3.8, 1.9, 0], [3.8, 3.5, 0], 0.1, K.woodD); m.mat = 0.9; m.ball(3.8, 3.8, 0, 0.36, K.warm, 10); m.mat = 0; return m.data();
};
/** The cap of a captain, tilted on the post that carries it. */
const cap = () => { const m = new Mesh(); m.lathe(0, 0, 0, [[0.72, 0], [0.72, 0.3]], 18, K.plum); m.lathe(0, 0.3, 0, [[0.72, 0], [1.02, 0.28], [0.92, 0.5], [0, 0.62]], 18, K.white); m.soft(0, -0.06, 0.78, 1.15, 0.12, 0.62, 0.05, K.ink, 2); m.ball(0, 0.3, 0.86, 0.15, K.gold, 8); return m.data(); };
const drop = () => { const m = new Mesh(); m.mat = 0.12; m.ball(0, 0, 0, 0.13, WET, 8, 1.5); return m.data(); };
/** One little palm that has just put out its first leaf, on a bare island. */
const isle = () => {
  const m = new Mesh(), dim = (c: V3, k: number): V3 => [c[0] * k, c[1] * k, c[2] * k], sand = dim(lin('#ffd08a'), 0.3), grass = dim(lin('#7fd68a'), 0.22), leafy = dim(K.leafL, 0.8), at = (a: number) => 1 + 0.07 * Math.sin(3 * a + 1) + 0.04 * Math.sin(5 * a); m.mat = NIGHT + 0.02;
  const rings: [number, number][] = [[32, -1], [29, 1.4], [22, 4], [12, 6.4], [0, 7.4]]; for (let j = 0; j + 1 < rings.length; j++) for (let i = 0; i < 40; i++) { const P = (k: number, q: number): V3 => { const a = (k / 40) * Math.PI * 2; return [Math.cos(a) * rings[q][0] * at(a), rings[q][1], Math.sin(a) * rings[q][0] * 0.7 * at(a)]; }; m.quad(P(i, j + 1), P(i + 1, j + 1), P(i + 1, j), P(i, j), j > 1 ? grass : sand); }
  for (let i = 0; i < 7; i++) { const a = rnd(i + 31) * 6.28; m.ball(Math.cos(a) * 23, 3, Math.sin(a) * 15, 1 + rnd(i), dim(K.lilac, 0.3), 8, 0.7); }
  m.mat = NIGHT + 0.1; m.ball(0, 9, 0, 3.4, dim(K.wood, 0.9), 14, 0.85); m.tube([[0, 11, 0], [0.5, 16, 0], [1.6, 21, 0]], (t) => 0.95 - 0.45 * t, leafy, 8);
  const leaf = (t: number): V3 => [1.6 + 15 * t, 21 + 11 * t - 12 * t * t, 0], half = [0.6, 3.1, 3.9, 2.8, 0.1]; for (let i = 0; i < 4; i++) { const a = leaf(i / 4), b = leaf((i + 1) / 4); for (const s of [-1, 1]) m.quad(a, b, [b[0], b[1] - half[i + 1] * 0.35, s * half[i + 1]], [a[0], a[1] - half[i] * 0.35, s * half[i]], leafy); }
  m.mat = 0; return m.data();
};
export const thingMeshes = () => [rowboat(), cap(), drop(), isle()];
const {x, z0, stem, y} = PIERS[0], POST: V3 = [x - stem, y + 1.75, z0 + 23], SPOT: V3 = [x - stem - 5.6, 0.1, z0 + 22], FAR: V3 = [385, 0, 661], WIDE = 2.3;
/** What the camera looks at from the foot of the cliff, clear of the furniture and of those who sit there: over the open sea between two islands. */
export const OUT = {x: 101, z: 76, yaw: Math.atan2(83 - FAR[0], 40 - FAR[2]), pitch: 0.08, dist: 40};
/** Seconds between two drops, and how long one falls. */
const EACH = 1.4, FALL = 0.62;
export type ThingKind = 'boat' | 'glow';
const KINDS: Record<string, ThingKind> = {'gate/pier/boat/here': 'boat', 'gate/cliff/glow/here': 'glow'};
export const thingOf = (island: string, q: {id?: unknown; cell?: unknown; state?: unknown} | null): ThingKind | undefined => KINDS[`${island}/${q?.cell}/${q?.id}/${q?.state}`];
export const thingHalos: (Halo & {of: ThingKind})[] = [{of: 'boat', p: [SPOT[0], SPOT[1] + 3.9, SPOT[2] + 3.8], r: 4, c: K.warm, k: 0.75}, {of: 'glow', p: [FAR[0], 14 * WIDE, FAR[2]], r: 130, c: lin('#ffe2a6'), k: 0.3}];
/** hull is counted from the first of thingMeshes. */
export const thingsAt = (sizes: Record<ThingKind, number>, t: number, first: number): Afloat[] => {
  const one = (id: string, hull: number, p: V3, size: number, yaw = 0, roll = 0): Afloat => ({id, x: p[0], y: p[1], z: p[2], yaw: yaw + Math.PI / 2, size: size / BOAT, hull: first + hull, roll, speed: 0}), out: Afloat[] = [], n = sizes.boat;
  if (n > 0.01) { out.push(one('boat', 0, [SPOT[0], SPOT[1] + Math.sin(t * 1.1) * 0.12, SPOT[2]], n, -Math.PI / 2, Math.sin(t * 0.9) * 0.04), one('cap', 1, POST, n, -0.5, 0.28)); for (const k of [0, 0.5]) { const q = ((t / EACH + k) % 1) * EACH; if (q < FALL) out.push(one(`drop${k}`, 2, [POST[0] - 0.6 + k, mix(POST[1] - 0.05, 0.1, (q / FALL) ** 2), POST[2] + 0.75], n)); } }
  if (sizes.glow > 0.01) out.push(one('isle', 3, FAR, sizes.glow * WIDE, OUT.yaw)); return out;
};
