// What an island file hands over, and the pieces that several islands share.
import {clamp, lin, rnd} from '../math';
import type {V3} from '../math';
import type {Cell, Isle, Kind, Spot} from '../layout';
import type {Kit} from '../scene-art';
type Seat = [Kind, number, number, number, number?];
/** Same functions as in layout.ts, for one island: places are relative to its middle. */
export type Placer = {
  cell: (id: string, name: string, x: number, z: number, look: [number, number], more?: {benches?: [number, number, number][]; spots?: Seat[]; serves?: Cell['serves']}) => void;
  path: (half: number, pts: [number, number][], wood?: boolean) => void;
  line: (kind: Kind, x: number, z: number, dx: number, dz: number, n: number) => Seat[];
  ring: (kind: Kind, cx: number, cz: number, r: number, from: number, to: number, n: number, h?: number) => Seat[];
  seats: (x: number, z: number, n: number, a0: number, parasol?: string) => Seat[];
  face: (x: number, z: number, tx: number, tz: number) => number;
  /** Height of the ground, relative to the middle too. */
  ground: (x: number, z: number) => number;
};
export type Palette = Record<'plum' | 'plumD' | 'tower' | 'wall' | 'light' | 'gold' | 'cream' | 'coral' | 'mint' | 'red' | 'octo' | 'octoD' | 'suck' | 'lilac' | 'ink' | 'wood' | 'woodD' | 'leaf' | 'leafL' | 'leafD' | 'warm' | 'rock' | 'white' | 'night' | 'blue' | 'pink', V3>;
export type Mist = {/** 4 steam, 5 bubble */ kind: number; p: V3; seed: number; size: number};
export type Tools = {
  k: Kit; K: Palette; BULB: V3[]; isle: Isle; index: number; mist: Mist[]; spots: Spot[];
  thing: (f: () => void, big?: boolean, partOf?: (x: number, y: number, z: number) => number) => void;
  ghost: (f: () => void) => void; wire: Kit['string'];
  keep: (x: number, z: number, r: number) => void;
  plant: (n: number, seed: number, from: number, to: number, f: (x: number, y: number, z: number, i: number) => void, room?: number) => void;
  flowers: (n: number, seed: number) => void;
  /** Pier, planks, benches and café tables, as on the other islands. */
  basics: () => void;
  stool: (x: number, y: number, z: number, h?: number) => void;
};
export type Island = {
  isle: Isle; pier: {dx: number; length: number};
  /** Rows of places on the grid of the residents, as in MAP of grid.ts, and the tile where the island begins. */
  map: string; origin: [number, number];
  place: (p: Placer) => void; build: (t: Tools) => void;
};

/** A turned frame that stands on the ground: at(left, up, front). */
export const frame = (t: Tools, x: number, z: number, yaw = 0, s = 1, lift = 0) => {
  const {m, Y} = t.k, q = t.isle, X = q.x + x, Z = q.z + z, y = Y(q, X, Z) + lift, c = Math.cos(yaw), n = Math.sin(yaw);
  const at = (a: number, b: number, e: number): V3 => [X + (a * c + e * n) * s, y + b * s, Z + (-a * n + e * c) * s];
  const box = (a: number, b: number, e: number, w: number, h: number, d: number, col: V3, top?: V3, turn = 0) => m.box(...at(a, b, e), w * s, h * s, d * s, col, yaw + turn, top);
  /** A picture on a thin board, readable from the front and from the back. */
  const sign = (tex: string, a: number, b: number, e: number, w: number, h: number, thick = 0.4, turn = 0) => { const Q = yaw + turn; for (const side of [1, -1]) { const off = (thick / 2 + 0.06) * side, p = at(a + Math.sin(turn) * off, b, e + Math.cos(turn) * off); t.k.cards.push({tex, p, w: w * s, h: h * s, yaw: side > 0 ? Q : Q + Math.PI}); } };
  return {X, y, Z, at, box, sign, yaw, s};
};
/** Two posts and a board with a word on it. */
export const board = (t: Tools, x: number, z: number, tex: string, w: number, h: number, yaw = 0, up = 1.5) => t.thing(() => {
  const f = frame(t, x, z, yaw), {K} = t; for (const e of [-1, 1]) t.k.m.bar(f.at(e * w * 0.36, -0.6, 0), f.at(e * w * 0.36, up + h * 0.7, 0), Math.max(0.16, w * 0.022), K.woodD, 6);
  f.box(0, up + h * 0.05, 0, w * 0.96, h * 0.9, 0.5, K.woodD); f.sign(tex, 0, up + h / 2, 0, w, h, 0.5); t.k.light(f.at(0, up + h, 4), 16, K.warm, 4);
});
/** The octopus of the park. Its middle is at p; s is the radius of the head. */
export const octopus = (t: Tools, p: V3, s: number, yaw = 0, look: 'open' | 'happy' = 'open', legs = true) => {
  const {m} = t.k, {K} = t, c = Math.cos(yaw), n = Math.sin(yaw), at = (a: number, b: number, e: number): V3 => [p[0] + (a * c + e * n) * s, p[1] + b * s, p[2] + (-a * n + e * c) * s], skin = (a: number, b: number) => Math.sqrt(Math.max(0, 1 - a * a - b * b));
  m.ball(...p, s, K.octo, 30); if (legs) for (let i = 0; i < 8; i++) { const a = (i / 8) * 6.283 + 0.39; m.ball(...at(Math.sin(a) * 0.72, -0.86, Math.cos(a) * 0.72), 0.32 * s, K.octo, 12); }
  for (const e of [-1, 1]) {
    if (look === 'open') { m.ball(...at(e * 0.4, 0, skin(0.4, 0)), 0.12 * s, K.ink, 12, 1.35); m.ball(...at(e * 0.4 + 0.03, 0.06, skin(0.4, 0) + 0.1), 0.035 * s, K.white, 6); }
    else m.tube(Array.from({length: 9}, (_, i) => { const a = (i / 8) * Math.PI, u = e * 0.42 + Math.cos(a) * 0.14, v = -0.02 + Math.sin(a) * 0.11; return at(u, v, skin(u, v) + 0.01); }), 0.032 * s, K.ink, 6);
    for (const u of [0.54, 0.64, 0.74]) m.bar(at(e * u, -0.2, skin(u, 0.2) + 0.01), at(e * (u - 0.03), -0.33, skin(u - 0.03, 0.33) + 0.01), 0.026 * s, lin('#d8667b'), 5);
  }
  if (look === 'happy') m.tube(Array.from({length: 7}, (_, i) => { const a = Math.PI + (i / 6) * Math.PI, u = Math.cos(a) * 0.1, v = -0.2 + Math.sin(a) * 0.08; return at(u, v, skin(u, v) + 0.01); }), 0.026 * s, K.ink, 6);
  return at;
};
/** Flat oval on the ground or on the water, in rings: [part of the radius, colour of the ring that ends there]. */
export const oval = (t: Tools, x: number, y: number, z: number, rx: number, rz: number, rings: [number, V3][], seg = 40, wob = 0) => {
  const {m} = t.k; let r0 = 0; for (const [r1, col] of rings) { const k = m.n; for (let i = 0; i < seg; i++) { const a = (i / seg) * 6.283, w = 1 + wob * (0.6 * Math.sin(3 * a + x) + 0.4 * Math.sin(5 * a + z)); for (const r of [r0, r1]) m.vert([x + Math.sin(a) * rx * r * w, y, z + Math.cos(a) * rz * r * w], [0, 1, 0], col); } for (let i = 0; i < seg; i++) { const a = k + i * 2, b = k + ((i + 1) % seg) * 2; m.face(a, a + 1, b + 1, b); } r0 = r1; }
};
/** Stones around a pool, and the wall between them and the water. */
export const rocks = (t: Tools, x: number, z: number, rx: number, rz: number, low: number, size: number, seed: number, gap: (a: number) => boolean = () => false) => {
  const {m, Y} = t.k, q = t.isle, n = Math.round((Math.PI * (rx + rz)) / (size * 1.55)), tint = [lin('#8c7f9d'), lin('#a498b3'), lin('#776a8c')];
  { const k = m.n, N = 40; for (let i = 0; i <= N; i++) { const a = (i / N) * 6.283, X = q.x + x + Math.sin(a) * rx, Z = q.z + z + Math.cos(a) * rz; for (const h of [low, Y(q, X, Z) + 0.1]) m.vert([X, h, Z], [-Math.sin(a), 0, -Math.cos(a)], tint[2]); } for (let i = 0; i < N; i++) m.face(k + i * 2, k + i * 2 + 1, k + i * 2 + 3, k + i * 2 + 2); }
  for (let i = 0; i < n; i++) { const a = ((i + (rnd(i + seed) - 0.5) * 0.4) / n) * 6.283; if (gap(a)) continue; const s = size * (0.8 + rnd(i + seed + 40) * 0.5), X = q.x + x + Math.sin(a) * (rx + size * 0.45), Z = q.z + z + Math.cos(a) * (rz + size * 0.45); m.ball(X, Y(q, X, Z) + s * 0.12, Z, s, tint[i % 3], 8, 0.62 + rnd(i + seed + 80) * 0.2); }
};
/** Two- or four-sided roof with a hollow curve and raised corners, from a rectangle at the eaves to one at the top. */
export const roof = (t: Tools, at: (a: number, b: number, e: number) => V3, y: number, w: number, d: number, tw: number, td: number, h: number, a: V3, b: V3, under: V3, lift = 0.16) => {
  const {m} = t.k, {K} = t, N = 14, R = 4;
  const p = (side: number, u: number, v: number, drop = 0): V3 => { const W = w / 2 + (tw / 2 - w / 2) * v, D = d / 2 + (td / 2 - d / 2) * v, H = y + h * (0.55 * v + 0.45 * v * v) + lift * h * 2.2 * Math.abs(u) ** 4 * (1 - v) ** 2 - drop; return side === 0 ? at(u * W, H, D) : side === 1 ? at(W, H, -u * D) : side === 2 ? at(-u * W, H, -D) : at(-W, H, u * D); };
  for (let s = 0; s < 4; s++) { for (let i = 0; i < N; i++) { const u0 = (i / N) * 2 - 1, u1 = ((i + 1) / N) * 2 - 1; for (let j = 0; j < R; j++) m.quad(p(s, u0, j / R), p(s, u1, j / R), p(s, u1, (j + 1) / R), p(s, u0, (j + 1) / R), i % 2 ? a : b); m.quad(p(s, u0, 0, 0.5), p(s, u1, 0, 0.5), p(s, u1, 0), p(s, u0, 0), K.gold); m.quad(p(s, u1, 0, 0.5), p(s, u0, 0, 0.5), p(s, u0, 0.6, h * 0.35 + 0.5), p(s, u1, 0.6, h * 0.35 + 0.5), under); }
    m.tube(Array.from({length: 7}, (_, i) => p(s, 1, i / 6)), 0.4, b, 6); m.ball(...p(s, 1, 0), 0.75, K.gold, 8); }
};
/** Little flags on a line between two points. */
export const bunting = (t: Tools, a: V3, b: V3, sag: number, cols: V3[], size = 1) => {
  const {m} = t.k, P = (u: number): V3 => [a[0] + (b[0] - a[0]) * u, a[1] + (b[1] - a[1]) * u - sag * 4 * u * (1 - u), a[2] + (b[2] - a[2]) * u], L = Math.hypot(b[0] - a[0], b[2] - a[2]), n = Math.max(2, Math.round(L / (1.9 * size)));
  m.tube(Array.from({length: 13}, (_, i) => P(i / 12)), 0.07, t.K.cream, 4); for (let i = 0; i < n; i++) { const p = P((i + 0.12) / n), q = P((i + 0.88) / n), o = P((i + 0.5) / n); m.sway = 0.05; m.tri(p, q, [o[0], o[1] - 1.7 * size, o[2]], cols[i % cols.length]); m.sway = 0; }
};
/** Steam or bubbles over an oval. */
export const mist = (t: Tools, kind: number, n: number, x: number, y: number, z: number, rx: number, rz: number, size: number, seed: number) => { for (let i = 0; i < n; i++) { const a = rnd(i + seed) * 6.283, r = Math.sqrt(rnd(i + seed + 300)); t.mist.push({kind, p: [t.isle.x + x + Math.sin(a) * rx * r, y, t.isle.z + z + Math.cos(a) * rz * r], seed: rnd(i + seed + 600), size: size * (0.7 + 0.6 * rnd(i + seed + 900))}); } };
/** The six-sided pattern of a football, turned about y. */
export const soccerBall = (t: Tools, p: V3, r: number, yaw = 0, dark = t.K.plumD, fine = true) => {
  const {m} = t.k, g = 1.618, c = Math.cos(yaw), n = Math.sin(yaw), len = (v: V3): V3 => { const l = Math.hypot(...v); return [v[0] / l, v[1] / l, v[2] / l]; }, mid = (a: V3, b: V3, u: number): V3 => len([a[0] + (b[0] - a[0]) * u, a[1] + (b[1] - a[1]) * u, a[2] + (b[2] - a[2]) * u]);
  const tips = [-1, 1].flatMap((a) => [-g, g].flatMap((b): V3[] => [[0, a, b], [a, b, 0], [b, 0, a]])).map((v): V3 => { const [x, y, z] = len(v); return len([x * c + z * n, y * 0.96 - z * 0.28, -x * n + z * c]); }), at = (v: V3, s = 1.012): V3 => [p[0] + v[0] * r * s, p[1] + v[1] * r * s, p[2] + v[2] * r * s];
  m.ball(...p, r, t.K.white, fine ? 30 : 10);
  tips.forEach((v, i) => { const near = tips.map((w, j) => ({w, j, d: Math.hypot(v[0] - w[0], v[1] - w[1], v[2] - w[2])})).filter((q) => q.j !== i).sort((a, b) => a.d - b.d).slice(0, 5), side = len([v[1] * near[0].w[2] - v[2] * near[0].w[1], v[2] * near[0].w[0] - v[0] * near[0].w[2], v[0] * near[0].w[1] - v[1] * near[0].w[0]]), dot = (a: V3, b: V3) => a[0] * b[0] + a[1] * b[1] + a[2] * b[2];
    const round = near.map((q) => ({...q, a: Math.atan2(dot(q.w, side), dot(q.w, near[0].w) - dot(near[0].w, v) * dot(q.w, v))})).sort((a, b) => a.a - b.a).map((q) => ({j: q.j, w: q.w, e: mid(v, q.w, 0.34)}));
    round.forEach((q, k) => { const o = round[(k + 1) % 5], K = fine ? 3 : 1; for (let u = 0; u < K; u++) { const a = mid(q.e, o.e, u / K), b = mid(q.e, o.e, (u + 1) / K); if (!fine) { const s = m.n; for (const w of [v, a, b]) m.vert(at(w, 1.05), w, dark); m.face(s, s + 1, s + 2); continue; } const h = mid(v, a, 0.5), l = mid(v, b, 0.5), s = m.n; for (const w of [v, h, l, a, b]) m.vert(at(w), w, dark); m.face(s, s + 1, s + 2); m.face(s + 1, s + 3, s + 4, s + 2); } if (fine && q.j > i) m.tube([0, 0.33, 0.67, 1].map((u) => at(mid(q.e, mid(v, q.w, 0.66), u), 1.002)), r * 0.022, dark, 5); }); });
};
export const seatOn = (floor: number, high: number) => clamp(high - floor + 0.6, 0.6, 9);
export {lin, rnd};
export type {V3};
