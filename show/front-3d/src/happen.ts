// What happens in the park by itself, and the show of the back office: fireworks, shooting stars, a steamer, the octopus that looks out of the sea, rain in the sun. The AIs hear of the same things. As on the 2D page (events.ts, fireworks.ts there): the same times, the same show.
import {BOAT} from './boats';
import type {Afloat} from './boats';
import {CELLS, ISLES, isleOf} from './layout';
import type {Look} from './looks';
import {clamp, lin, rnd, smooth} from './math';
import type {V3} from './math';
import {Mesh} from './mesh';
import {shoreAt} from './nav';
import {K} from './scene-art';

/** id is what the park calls it; seconds since it began; island and cells where it is told of. */
export type Going = {id: string; since: number; island: string; cells: string[]};
/** Seconds that each is seen. The park forgets them after a minute, and the picture is some seconds behind. */
export const LASTS: Record<string, number> = {shower: 40, meteor: 14, ship: 45, octopus: 42, fireworks: 24, show: 60};
export type Sight = {eye: V3; f: V3; r: V3; u: V3; at: V3; dist: number; /** Of half the angle from top to bottom. */ tan: number; w: number; h: number; /** Pixels that the buttons cover at the top and at the bottom. */ top: number; bottom: number; /** The island that is looked at, or none for all of them. */ island: string; /** Whether nothing stands between the camera and that place. */ free?: (p: V3) => boolean};

// ---- the shapes that float
const steamer = () => {
  const m = new Mesh(), hull = lin('#4b3d8a'), red = lin('#e2586a');
  // Rings of the hull from the stern to the bow: along, half as wide, how high the edge is.
  const N = 14, at = (i: number) => { const t = i / N; return {x: -10 + 20.5 * t, w: 2.7 * Math.pow(Math.sin(Math.PI * Math.min(0.96, 0.24 + t * 0.74)), 0.55) * (t > 0.95 ? 0.15 : 1), top: 2.5 + 1.1 * Math.max(0, (t - 0.6) / 0.4) ** 2}; };
  for (let i = 0; i < N; i++) { const a = at(i), b = at(i + 1); for (const s of [-1, 1]) { m.quad([a.x, a.top - 0.5, s * a.w], [b.x, b.top - 0.5, s * b.w], [b.x * 0.95, -1, s * b.w * 0.72], [a.x * 0.95, -1, s * a.w * 0.72], hull); m.quad([a.x, a.top, s * a.w * 1.02], [b.x, b.top, s * b.w * 1.02], [b.x, b.top - 0.5, s * b.w * 1.02], [a.x, a.top - 0.5, s * a.w * 1.02], K.gold); } m.quad([a.x, a.top - 0.1, -a.w], [b.x, b.top - 0.1, -b.w], [b.x, b.top - 0.1, b.w], [a.x, a.top - 0.1, a.w], K.wood); }
  m.quad([at(0).x, 2.5, -at(0).w], [at(0).x, 2.5, at(0).w], [at(0).x * 0.95, -1, at(0).w * 0.72], [at(0).x * 0.95, -1, -at(0).w * 0.72], hull);
  m.soft(-1, 2.3, 0, 13, 2, 3.9, 0.35, K.white, 2); m.soft(-1.4, 4.2, 0, 9.4, 1.9, 3.1, 0.35, K.white, 2); m.soft(2, 6, 0, 2.6, 1.5, 2.6, 0.3, K.cream, 2);
  m.mat = 2.55; for (const s of [-1, 1]) { for (let i = 0; i < 8; i++) m.box(-6.4 + i * 1.55, 2.9, s * 1.96, 0.85, 0.8, 0.1, K.warm); for (let i = 0; i < 6; i++) m.box(-5.2 + i * 1.5, 4.8, s * 1.56, 0.8, 0.8, 0.1, K.warm); } m.box(3.32, 6.5, 0, 0.1, 0.7, 1.9, K.warm); m.mat = 0;
  m.lathe(-1.6, 5.9, 0, [[0.95, 0], [0.95, 1.7]], 16, red); m.lathe(-1.6, 7.6, 0, [[0.97, 0], [0.97, 0.8]], 16, K.cream); m.lathe(-1.6, 8.4, 0, [[0.95, 0], [1, 0.9], [0.7, 0.9]], 16, red);
  m.bar([7.6, 3, 0], [7.6, 7.4, 0], 0.13, K.woodD); m.tri([7.6, 7.3, 0], [7.6, 6.2, 0], [5.9, 6.75, 0], K.coral); return m.data();
};
/** Seen down to its cheeks; what is below 0 is in the water. */
const lookout = () => {
  const m = new Mesh(), R = 2.1, y = 1.15, front = (u: number, v: number) => 0.94 * Math.sqrt(Math.max(0, R * R - u * u - v * v)); m.ball(0, y, 0, R, K.octo, 28, 1, 0.94);
  for (const s of [-1, 1]) { m.ball(s * 0.82, y - 0.1, front(0.82, 0.1), 0.26, K.ink, 14, 1.35, 0.5); m.ball(s * 0.82 + 0.08, y + 0.06, front(0.82, 0.1) + 0.12, 0.085, K.white, 6); m.ball(s * 1.2, y - 0.62, front(1.2, 0.62) - 0.04, 0.24, lin('#f08a98'), 10, 0.6, 0.35); m.ball(s * 2.5, y - 0.05, 0, 0.78, K.lilac, 16, 1.2, 1); }
  m.tube(Array.from({length: 17}, (_, i): V3 => { const a = (i / 16) * Math.PI; return [-Math.cos(a) * 2.42, y + Math.sin(a) * 2.42, 0]; }), 0.24, K.lilac, 8);
  // One arm waves beside it.
  m.tube([[2.5, -1, 0.5], [3.1, 0.3, 0.6], [3.5, 1.3, 0.6], [3.35, 2.2, 0.6]], (t) => 0.5 - 0.24 * t, K.octo, 9); return m.data();
};
const rings = () => { const m = new Mesh(), c: V3 = [0.86, 0.96, 1]; m.mat = 0.12; for (const [r, w] of [[2.7, 0.3], [4, 0.2]]) m.lathe(0, 0, 0, [[r, 0], [r + w, 0.02]], 32, c); return m.data(); };
const cloud = () => { const m = new Mesh(); [[-9, 0, 0, 5], [-3, 2, 1, 6.6], [4, 1.6, -1, 6.4], [10, -0.4, 0, 4.6], [0, -1.2, 3, 5], [6, -1, 3, 4.4]].forEach(([x, y, z, r]) => m.ball(x, y, z, r, lin('#e6ecfa'), 14, 0.72)); return m.data(); };
/** In this order in the list of what floats. */
export const happenMeshes = () => [steamer(), lookout(), rings(), cloud()];

// ---- the show
type Spark = [x: number, y: number, tone: 0 | 1];
type Shape = 'octopus' | 'round';
/** How far each arm reaches to the side, how low its end is, and how much it hangs. */
const ARMS: [number, number, number][] = [[0.92, -0.12, 0.2], [0.8, 0.16, 0.2], [0.56, 0.4, 0.16], [0.26, 0.6, 0.06]];
const arms = (head: number, arm: number): Spark[] => [
  ...Array.from({length: head}, (_, n): Spark => { const a = (n / head) * Math.PI * 2; return [Math.cos(a) * 0.4, -0.38 + Math.sin(a) * 0.4, 0]; }),
  ...[-1, 1].flatMap((side) => [0, 1, 2, 3].map((n): Spark => [side * 0.14, -0.4 + n * 0.045, 1])),
  ...[-1, 1].flatMap((side) => ARMS.flatMap(([reach, low, hang], nth) => Array.from({length: arm}, (_, n): Spark => { const p = n / (arm - 1); return [side * (0.27 - nth * 0.07 + (reach - 0.27 + nth * 0.07) * p), 0.06 + low * p + hang * Math.sin(p * Math.PI), p > 0.7 ? 1 : 0]; }))),
];
const round = (all: [number, number, 0 | 1][]): Spark[] => all.flatMap(([r, count, tone]) => Array.from({length: count}, (_, n): Spark => { const a = ((n + r * 3) / count) * Math.PI * 2; return [Math.cos(a) * r, Math.sin(a) * r, tone]; }));
type Kind = 'phone' | 'wide';
const SPARKS: Record<Kind, Record<Shape, Spark[]>> = {wide: {octopus: arms(40, 14), round: round([[1, 30, 0], [0.74, 24, 1], [0.48, 16, 0], [0.22, 8, 1]])}, phone: {octopus: arms(36, 12), round: round([[1, 20, 0], [0.62, 13, 1], [0.28, 6, 0]])}};
export type Shot = {start: number; u: number; v: number; size: number; shape: Shape; tones: [string, string]};
const TONES: [string, string][] = [['#ff9cc4', '#ffe39a'], ['#7df0da', '#fff4dc'], ['#ffc44d', '#ff8f6b'], ['#b99bff', '#ffe39a'], ['#ff8585', '#fff4dc'], ['#7fc4ff', '#ffffff']];
const RISE = 1.1, BLOOM = 5, SHOW = 60;
const oneByOne = (count: number, every: number) => Array.from({length: count}, (_, n): Shot => ({start: n * every, u: [0.28, 0.72, 0.5, 0.16, 0.84][n % 5], v: [0.4, 0.3, 0.52, 0.28, 0.46][(n * 2) % 5], size: n % 3 ? 0.2 + (n % 4) * 0.02 : 0.27, shape: n % 3 ? 'round' : 'octopus', tones: TONES[n % TONES.length]}));
const allAtOnce = (count: number, every: number) => Array.from({length: count}, (_, n): Shot => ({start: 44.5 + n * every, u: [0.12, 0.88, 0.34, 0.66][n % 4], v: [0.3, 0.42, 0.62][n % 3], size: 0.2, shape: 'round', tones: TONES[(n * 5) % TONES.length]}));
const LAST: Shot = {start: 53, u: 0.5, v: 0.48, size: 0.5, shape: 'octopus', tones: TONES[0]};
export const SHOTS: Record<Kind, Shot[]> = {
  phone: [...oneByOne(16, 2.8), ...allAtOnce(6, 1.2), LAST],
  wide: [...oneByOne(23, 1.9), ...allAtOnce(18, 0.42), LAST, ...[[0.12, 0.24, 0.27], [0.88, 0.24, 0.27], [0.2, 0.62, 0.24], [0.8, 0.62, 0.24], [0.06, 0.52, 0.2], [0.94, 0.52, 0.2], [0.3, 0.2, 0.17], [0.7, 0.2, 0.17]].map(([u, v, size], n): Shot => ({start: 53 + Math.floor(n / 2) * 0.25, u, v, size, shape: n < 2 ? 'octopus' : 'round', tones: TONES[[3, 3, 1, 1, 2, 2, 5, 5][n]]}))],
};
const STILL: Shot[] = [{...SHOTS.phone[1], u: 0.14, v: 0.26}, {...SHOTS.phone[2], u: 0.86, v: 0.3}, LAST];
/** Shooting stars: when, from where in the view, how long their way is. */
const STARS: [number, number, number, number][] = [[0.4, 0.78, 0.05, 0.42], [3.2, 0.42, 0.03, 0.26], [4.1, 0.95, 0.12, 0.34], [7.6, 0.6, 0.06, 0.5], [10.4, 0.3, 0.08, 0.24]];
/** One look out of the water, in seconds: up, stay, down, and gone until it comes up at the next place. */
const PEEK = {up: 0.7, stay: 5, down: 0.7, gone: 0.6};
export const peek = (since: number): {turn: number; out: number} => { const whole = PEEK.up + PEEK.stay + PEEK.down + PEEK.gone, t = since % whole; return {turn: Math.floor(since / whole), out: smooth(0, 1, Math.min(t / PEEK.up, (PEEK.up + PEEK.stay + PEEK.down - t) / PEEK.down))}; };

// ---- where in the world
/** The point seen there in the picture, u and v from its left and top, 0..1. It is up in the air: nearer than what is looked at, and always well above the sea. */
export const inAir = (s: Sight, u: number, v: number, nearer = 1): {p: V3; far: number} => {
  const a = (2 * u - 1) * s.tan * (s.w / s.h), b = (1 - 2 * v) * s.tan, d: V3 = [0, 1, 2].map((i) => s.f[i] + s.r[i] * a + s.u[i] * b) as V3, down = d[1] < -0.02 ? (s.eye[1] / -d[1]) * 0.62 : Infinity, far = Math.min(Math.max(s.dist * 0.95, 130), down) * nearer;
  return {p: [s.eye[0] + d[0] * far, s.eye[1] + d[1] * far, s.eye[2] + d[2] * far], far};
};
/** Between the visitor on the square and the arch. */
const OVER_SQUARE = 0.34;
/** The same, but a little to the side if a building hides it there, and before the buildings if they leave too little of the sky. wide is how much of the picture it takes to both sides; move is how far it flies to the left. */
const inOpen = (s: Sight, u: number, v: number, wide: number, move = 0) => {
  const sides = [0, 0.08, -0.08, 0.16, -0.16, 0.26, -0.26, 0.38, -0.38].map((d) => clamp(u + d, 0.07, 0.93)), seen = (q: number, k: number) => !s.free || [q, q - wide - move, q + wide].every((x) => s.free!(inAir(s, clamp(x, 0.02, 0.98), v, k).p));
  for (const k of s.dist < 60 ? [1, OVER_SQUARE] : [1]) { const at = sides.find((q) => seen(q, k)); if (at !== undefined) return {...inAir(s, at, v, k), u: at, k}; } return {...inAir(s, u, v), u, k: 1};
};
const onPage = (s: Sight, p: V3): [number, number, number] => { const d = [p[0] - s.eye[0], p[1] - s.eye[1], p[2] - s.eye[2]], part = (a: V3) => d[0] * a[0] + d[1] * a[1] + d[2] * a[2], z = part(s.f); return [part(s.r) / (z * s.tan * (s.w / s.h)), part(s.u) / (z * s.tan), z]; };
/** Whether that place is seen clear of the buttons. */
const inSight = (s: Sight, p: V3) => { const [x, y, z] = onPage(s, p); return z > 1 && Math.abs(x) < 0.86 && y > (2 * s.bottom) / s.h - 0.94 && y < 1 - (2 * s.top) / s.h - 0.06; };
export type Lane = {x: number; z: number; /** Along the way. */ dx: number; dz: number; half: number; size: number};
/** A straight way over open water past that island, from side to side of the picture if there is room, as much of it in sight as can be. */
export const laneFor = (s: Sight, island: string): Lane => {
  const flat = Math.hypot(s.f[0], s.f[2]) || 1, fx = s.f[0] / flat, fz = s.f[2] / flat, isle = isleOf(island), q = isle < 0 ? {x: s.at[0], z: s.at[2], rx: 0, rz: 0} : ISLES[isle], reach = Math.max(q.rx, q.rz); let best: Lane | null = null, most = -1e9, short = false;
  /* From the north the islands leave no long way across: then a shorter one, more aslant. */ for (const [shares, leans] of [[[1, 0.6, 0.36], [0, 0.16, -0.16, 0.34, -0.34]], [[0.6, 0.36, 0.25], [0, 0.34, -0.34, 0.55, -0.55, 0.8, -0.8, 1.1, -1.1]]]) for (let step = 0; step < 44 && (shares[0] === 1 || !best || short); step++) for (const share of shares) for (const lean of leans) {
    const ahead = (step - 22) * Math.max(7, reach * 0.09, s.dist * 0.008), x = q.x + fx * ahead, z = q.z + fz * ahead, deep = onPage(s, [x, 0, z])[2]; if (deep < 30) continue;
    const size = clamp(deep * 0.0062, 1, 7.5), half = (deep * s.tan * (s.w / s.h) * 1.12 + size * 11) * share, c = Math.cos(lean), n = Math.sin(lean), dx = s.r[0] * c + fx * n, dz = s.r[2] * c + fz * n; if (half < reach * 0.8) continue;
    // In the picture of all of them its name stands right below the island.
    if (!s.island && isle >= 0 && ahead < 0 && onPage(s, [q.x, 0, q.z])[1] - onPage(s, [x, size * 4, z])[1] < (2 * 34) / s.h) continue; let clear = true, seen = 0;
    for (let i = -12; i <= 12 && clear; i++) { const px = x + (dx * half * i) / 12, pz = z + (dz * half * i) / 12; if (shoreAt(px, pz) < size * 5) clear = false; else if (inSight(s, [px, size * 4, pz])) seen++; }
    if (!clear || !seen) continue; const worth = seen * share ** 0.5 - Math.abs(lean) * 3 - (Math.abs(ahead) / Math.max(60, reach)) * 3.5; if (worth > most) { most = worth; best = {x, z, dx, dz, half, size}; short = shares[0] < 1; }
  }
  if (best) return best;
  // No straight way there: beyond all the islands.
  const far = Math.max(620, s.dist), x = q.x + fx * far, z = q.z + fz * far, deep = Math.max(200, onPage(s, [x, 0, z])[2]); return {x, z, dx: s.r[0], dz: s.r[2], half: deep * s.tan * (s.w / s.h) * 1.12 + 60, size: 5};
};
/** Places in the sea around an island where the octopus can look out, those by the named cells first. */
export const waters = (island: string, cells: string[]): [number, number][] => {
  const isle = isleOf(island); if (isle < 0) return []; const q = ISLES[isle], named = CELLS.filter((c) => c.isle === isle && cells.includes(c.id)), from = [...named.map((c) => Math.atan2(c.z - q.z, c.x - q.x)), ...Array.from({length: 12}, (_, i) => Math.PI / 2 + (i % 2 ? -1 : 1) * Math.ceil(i / 2) * (Math.PI / 6))];
  return from.flatMap((a): [number, number][] => { for (let far = 0.6; far < 1.6; far += 0.02) { const x = q.x + Math.cos(a) * q.rx * far, z = q.z + Math.sin(a) * q.rz * far; if (shoreAt(x, z) > 5.5) return [[x, z]]; } return []; });
};

// ---- the picture of a moment
/** Numbers for one mark: from, half as wide, to, kind, colour with its strength, how much it covers what is behind. Kinds: 0 dot, 1 streak from its tail to its head, 2 glow, 3 rainbow. */
export const MARK = 13;
export type Picture = {marks: Float32Array; n: number; fleet: Afloat[]; /** The light goes down, so that the sparks can be seen by day as well: 1 as always. */ dim: number};
const rgb = (hex: string): V3 => [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255) as V3;
export const createHappenings = (first: number, calm: boolean) => {
  let marks = new Float32Array(MARK * 512), n = 0; const placed = new Map<string, unknown>(), palette = new Map<string, V3>();
  const tone = (hex: string) => { let c = palette.get(hex); if (!c) palette.set(hex, (c = rgb(hex))); return c; };
  const put = (a: V3, wide: number, b: V3, kind: number, c: V3, strength: number, covers: number) => { if (strength <= 0.004) return; if ((n + 1) * MARK > marks.length) { const more = new Float32Array(marks.length * 2); more.set(marks); marks = more; } marks.set([a[0], a[1], a[2], wide, b[0], b[1], b[2], kind, c[0], c[1], c[2], strength, covers], n++ * MARK); };
  /** What was worked out for the first picture of something stays as it is, so that it keeps its place in the world while the camera moves. */
  const once = <T>(key: string, make: () => T): T => { if (!placed.has(key)) placed.set(key, make()); return placed.get(key) as T; };
  const show = (s: Sight, t: number, key: string) => {
    const kind: Kind = s.w < 600 ? 'phone' : 'wide', high = (s.h - s.top) * (s.w < s.h ? 0.5 : 0.72), unit = Math.min(s.w * 0.95, high);
    (calm ? STILL : SHOTS[kind]).forEach(({start, u, v, size, shape, tones}, i) => {
      const since = calm ? RISE + 1.4 : t - start; if (since < 0 || since > RISE + BLOOM) return;
      const at = once(`${key} ${kind} ${i}`, () => { const {p, far} = inOpen(s, u, (s.top + v * high) / s.h, (size * unit * 0.8) / s.w); return {p, r: ((size * unit) / (s.h / 2)) * s.tan * far, right: s.r, up: s.u, px: (2 * s.tan * far) / s.h}; }), [dark, bright] = [tone(tones[0]), tone(tones[1])], {p: c, r, px} = at;
      const from = (x: number, y: number): V3 => [0, 1, 2].map((k) => c[k] + at.right[k] * x * r - at.up[k] * y * r) as V3;
      if (since < RISE) { const p = since / RISE, up = (q: number): V3 => [c[0], c[1] - r * 3.2 * (1 - q) ** 2, c[2]]; put(up(Math.max(0, p - 0.2)), Math.max(1.4 * px, unit * 0.0026 * px), up(p), 1, bright, 0.95, 0.5); return; }
      const p = (since - RISE) / BLOOM, open = 1 - (1 - Math.min(1, p * 4)) ** 3, fade = p < 0.55 ? 1 : 1 - (p - 0.55) / 0.45; put(c, r * 1.5, c, 2, dark, 0.34 * fade * open, 0.2); if (p < 0.12) put(c, r * 0.8, c, 2, [1, 1, 1], 0.8 * (1 - p / 0.12), 0);
      const tail = shape === 'round' ? 0.5 * Math.max(0, 1 - p * 2.2) : 0;
      SPARKS[kind][shape].forEach(([x, y, own], k) => {
        const twinkle = calm || p < 0.3 ? 1 : 0.6 + 0.4 * Math.sin(t * 11 + k * 2.4), wide = Math.max(1.8 * px, r * (size > 0.4 ? 0.026 : 0.038) * (kind === 'phone' && shape === 'round' ? 1.25 : 1)) * twinkle, hue = own ? bright : dark, head = from(x * open, y * open); head[1] -= p * p * 0.3 * r;
        if (tail) put(from(x * open * (1 - tail), y * open * (1 - tail)), wide * 0.55, head, 1, hue, fade * 0.8, 0.5); put(head, wide, head, 0, hue, fade, 0.6); put(head, wide * 3.2, head, 2, hue, fade * 0.3, 0);
      });
    });
  };
  const stars = (s: Sight, since: number, island: string, key: string) => {
    const isle = isleOf(island), over = !s.island && isle >= 0 ? once(`${key} over`, () => { const [x, y, z] = onPage(s, [ISLES[isle].x, 40, ISLES[isle].z]); return {u: (x + 1) / 2, v: (1 - y) / 2, k: Math.min(0.8, (ISLES[isle].rx * 7) / (z * s.tan * 2)) }; }) : null, unit = Math.min(s.w, s.h * 1.2) * (over?.k ?? 1), narrow = s.w < 600;
    (calm ? [[0, 0.66, narrow ? 0 : 0.02, 0.3] as [number, number, number, number]] : STARS).forEach(([start, u, v, way], i) => {
      const p = calm ? 0.6 : (since - start) / 1.7; if (p <= 0 || p >= 1) return;
      const line = once(`${key} ${i}`, () => { const y = over ? over.v * s.h + (v - 0.12) * unit : Math.max(s.top + 14, s.top * 0.6 + v * s.h), place = over ? over.u + ((u - 0.5) * unit) / s.w : u, open = over ? {u: place, k: 1} : inOpen(s, place, y / s.h, 0, (way * unit * 0.6) / s.w), a = inAir(s, open.u, y / s.h, open.k), b = inAir(s, open.u - (way * unit) / s.w, (y + way * unit * 0.46) / s.h, open.k), far = Math.min(a.far, b.far); return {a: a.p, b: b.p, px: (2 * s.tan * far) / s.h}; }), on = (q: number): V3 => [0, 1, 2].map((k) => line.a[k] + (line.b[k] - line.a[k]) * q) as V3, light = Math.min(1, p * 8, (1 - p) * 4), wide = Math.max(2.2, unit * 0.005) * line.px;
      put(on(Math.max(0, p - 0.46)), wide, on(p), 1, [1, 0.94, 0.74], light, 0.5); put(on(p), wide * 1.5, on(p), 0, [1, 0.99, 0.91], light, 0.8); put(on(p), wide * 9, on(p), 2, [1, 0.9, 0.66], light * 0.6, 0);
    });
  };
  const rain = (s: Sight, since: number, island: string, fleet: Afloat[]) => {
    const isle = isleOf(island); if (isle < 0) return; const q = ISLES[isle], time = calm ? 0 : since, strength = calm ? 1 : Math.min(1, since / 3, (LASTS.shower - since) / 6), away = Math.hypot(s.at[0] - q.x, s.at[2] - q.z);
    // The rainbow stands on the sea behind the island, wherever one looks from.
    const flat = Math.hypot(s.f[0], s.f[2]) || 1, bow = calm ? 1 : clamp((since - 12) / 5) * Math.min(1, (LASTS.shower - since) / 6), back = q.rz * 1.12, wide = q.rx * 0.98; put([q.x + (s.f[0] / flat) * back, -wide * 0.1, q.z + (s.f[2] / flat) * back], wide, [s.r[0], 0, s.r[2]], 3, [1, 1, 1], 0.62 * bow, 0.75);
    [[-0.62, 0.2], [-0.18, 0], [0.3, 0.12], [0.72, 0.3]].forEach(([a, b], i) => fleet.push({id: `cloud${i}`, x: q.x + a * q.rx, y: 62 + 5 * rnd(i + 3) + (calm ? 0 : Math.sin(time * 0.5 + i) * 0.7), z: q.z - q.rz * (1.02 - b), yaw: Math.PI / 2, size: ((1.15 + 0.4 * rnd(i)) * strength) / BOAT, hull: first + 3, roll: 0, speed: 0}));
    // Drops fill a box around what is looked at and come back at its other side, so that they stay where they are as the camera moves.
    const near = s.dist < q.rx * 1.6 && away < q.rx * 1.5, half = near ? clamp(s.dist * 0.85, 18, q.rx) : q.rx, mid = near ? [s.at[0], s.at[2]] : [q.x, q.z], roof = near ? clamp(s.dist * 0.7, 22, 58) : 58, floor = near ? Math.max(0, s.at[1] - 4) : 0, drops = Math.round((s.w < 600 ? 230 : 460) * (near ? 1 : 0.7)), long = near ? 1.5 + s.dist * 0.024 : 5, wrap = (a: number, m: number) => m - half + ((((a - m + half) % (2 * half)) + 2 * half) % (2 * half));
    for (let i = 0; i < drops; i++) {
      const x = wrap(rnd(i + 90) * 4000, mid[0]), z = wrap(rnd(i + 500) * 4000, mid[1]); if (Math.hypot((x - q.x) / q.rx, (z - q.z) / q.rz) > 1.12) continue;
      const p = (rnd(i) + time * (0.8 + rnd(i + 400) * 0.4)) % 1, y = floor + roof * (1 - p); put([x + long * 0.2, y + long, z], near ? 0.03 : 0.4, [x, y, z], 1, [0.93, 0.97, 1], 0.62 * strength, 0.8);
      if (p > 0.93) put([x, floor + 0.4, z], near ? 0.22 : 0.6, [x, floor + 0.4, z], 0, [1, 1, 1], 0.5 * strength * (1 - p) * 14, 0.8);
    }
  };
  const ship = (s: Sight, since: number, g: Going, key: string, fleet: Afloat[]) => {
    const way = once(key, () => laneFor(s, g.island)), /* Where its way ends in sight, it grows and shrinks. */ grown = calm ? 1 : clamp(Math.min(since, LASTS.ship - since) / 1.5), k = calm ? 0 : (since / LASTS.ship) * 2 - 1, x = way.x + way.dx * way.half * k, z = way.z + way.dz * way.half * k, yaw = Math.atan2(way.dx, way.dz), y = calm ? 0 : Math.sin(since * 1.3) * 0.14 * way.size; fleet.push({id: 'steamer', x, y, z, yaw, size: (way.size * grown) / BOAT, hull: first, roll: calm ? 0 : Math.sin(since * 0.9) * 0.02, speed: calm ? 0 : 1});
    // Smoke from its funnel, 1.6 behind the middle and 9.3 high.
    for (let i = 0; i < 7; i++) { const p = calm ? (i + 0.5) / 7 : (since * 0.16 + i / 7) % 1, back = (1.6 + p * 9) * way.size; put([x - way.dx * back, y + (9.6 + p * 5) * way.size, z - way.dz * back], (0.9 + 1.7 * p) * way.size, [x, y, z], 2, [1, 1, 1], 0.75 * (1 - p) * grown, 0.9); }
  };
  const octopus = (s: Sight, since: number, g: Going, key: string, fleet: Afloat[]) => {
    const {turn, out} = calm ? {turn: 0, out: 1} : peek(since); if (out <= 0) return;
    const at = once(`${key} ${turn}`, () => { const all = waters(g.island, g.cells), sight = all.filter(([x, z]) => inSight(s, [x, 2, z])), open = sight.filter(([x, z]) => !s.free || s.free([x, 3, z])), seen = open.length ? open : sight, from = seen.length ? seen : all; return from.length ? from[turn % from.length] : null; }); if (!at) return;
    const far = Math.hypot(at[0] - s.eye[0], s.eye[1], at[1] - s.eye[2]), size = clamp(far * 0.0115, 1, 5.5), yaw = Math.atan2(s.eye[0] - at[0], s.eye[2] - at[1]), sway = calm ? 0 : Math.sin(since * 1.4) * 0.06;
    fleet.push({id: 'lookout', x: at[0], y: (-3.6 * (1 - out) + (calm ? 0 : Math.sin(since * 2.3) * 0.1)) * size, z: at[1], yaw: yaw + Math.PI / 2, size: size / BOAT, hull: first + 1, roll: sway, speed: 0}, {id: 'rings', x: at[0], y: 0.14, z: at[1], yaw, size: (size * (0.6 + 0.4 * out) * (calm ? 1 : 1 + 0.07 * Math.sin(since * 2.7))) / BOAT, hull: first + 2, roll: 0, speed: 0});
  };
  return (going: Going[], s: Sight): Picture => {
    n = 0; const fleet: Afloat[] = []; let dim = 1; if (!going.length) { placed.clear(); return {marks, n, fleet, dim}; }
    going.forEach((g) => {
      // Whoever looks at one island sees what its residents see.
      if (s.island && g.island && g.island !== s.island && (g.id === 'ship' || g.id === 'meteor')) return;
      const key = `${g.id} ${g.island}`;
      if (g.id === 'fireworks' || g.id === 'show') { const t = g.id === 'show' ? g.since : SHOW - LASTS.fireworks + g.since; dim = Math.min(dim, 1 - 0.62 * (calm ? 1 : clamp(Math.min(g.since / 1.5, (LASTS[g.id] - g.since) / 1.5)))); show(s, t, key); }
      else if (g.id === 'meteor') { dim = Math.min(dim, 1 - 0.3 * (calm ? 1 : clamp(Math.min(g.since / 1.5, (LASTS.meteor - g.since) / 1.5)))); stars(s, g.since, g.island, key); }
      else if (g.id === 'shower') rain(s, g.since, g.island, fleet); else if (g.id === 'ship') ship(s, g.since, g, key, fleet); else if (g.id === 'octopus') octopus(s, g.since, g, key, fleet);
    });
    return {marks, n, fleet, dim};
  };
};
/** The same light, but less of it. */
export const dimmed = (look: Look, dim: number): Look => (dim === 1 ? look : {...look, grade: look.grade.map((a) => a * dim)});
