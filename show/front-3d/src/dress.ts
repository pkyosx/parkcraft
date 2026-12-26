// The look that a resident has chosen, as in the 2D page: colours of its own, and ears, hair and a hat that are put on the robot. Built in the units of the figure; the head goes from 146 to 262, its screen up to 251.
import {K} from './scene-art';
import {lin} from './math';
import type {V3} from './math';
import type {Mesh} from './mesh';
import palette from './palette.json';

export type LookParts = {kind?: string; skin?: string; hair?: string; hair_color?: string; top?: string; top_color?: string; bottom?: string; bottom_color?: string; hat?: string; glasses?: string; eyes?: string; mouth?: string};
/** Which of its colours a part has. */
/** 'hand' is its fur as it is; 'skin' is made up for the shell of the head. */
export const SLOT = {top: 0, skin: 1, hair: 2, bottom: 3, leg: 4};
export type Slot = keyof typeof SLOT;
/** How much of its colour the shell of the head takes; the rest is that of the shell. */
export const HEAD = 0.75, SHELL = lin('#e9e3ff');
type Put = (f: (m: Mesh) => void, slot?: Slot | 'hand', part?: number) => void;
/** fine is for whoever is close. */
type Piece = (put: Put, fine: boolean) => void;
const W: V3 = [1, 1, 1], HIDES = ['beanie', 'beret', 'fisher', 'pineapple', 'sailor', 'crab', 'clover'], sides = [-1, 1];
const hex = (table: Record<string, string>, id: string | undefined, other: string) => lin((id && Object.hasOwn(table, id) && table[id]) || table[other]);

const ears = (inner: string, high: number, wide: number, tip?: string, up = 0): Piece => (put, fine) => {
  const n = fine ? 10 : 5, cone = (m: Mesh, e: number, from: number, to: number, r: number, z: number, c: V3) => { const at = (t: number): V3 => [e * (52 + up * 0.4 + 16 * t), 254 + up + high * t, z]; m.tube([at(from), at((from + to) / 2), at(to)], (t) => Math.max(1.5, r * (1 - t)), c, n); };
  put((m) => { for (const e of sides) cone(m, e, 0, 1, wide, -4, W); }, 'hand');
  if (fine) put((m) => { for (const e of sides) cone(m, e, 0.02, tip ? 0.6 : 0.8, wide * 0.55, wide * 0.5, lin(inner)); });
  if (tip) put((m) => { for (const e of sides) cone(m, e, 0.6, 1.04, wide * 0.52, -4, lin(tip)); });
};
const bear = (x: number, y: number, z: number): Piece => (put, fine) => { put((m) => { for (const e of sides) m.ball(e * x, y, z, 27, W, fine ? 16 : 7, 1, 0.6); }, 'hand'); if (fine) put((m) => { for (const e of sides) m.ball(e * (x + 1), y + 1, z + 12, 15, lin('#e8b59a'), 12, 1, 0.5); }); };
/** Far away a plain box does for a round one. */
const slab = (m: Mesh, n: number, x: number, y: number, z: number, w: number, h: number, d: number, r: number, turned = 0) => { if (n > 2) m.soft(x, y, z, w, h, d, r, W, n, turned); else m.box(x, y, z, w - 4, h - 2, d - 4, W, turned); };
/** The top of the head, down to the edge of the screen in front. */
const cap = (m: Mesh, n: number) => { slab(m, n, 0, 236, -9, 168, 36, 104, 17); slab(m, n, 0, 253, 40, 150, 17, 24, 8); };
const low = (m: Mesh, n: number) => { slab(m, n, 0, 190, -34, 170, 62, 48, 18); };
const drop = (m: Mesh, n: number, to: number) => { slab(m, n, 0, to, -48, 158, 252 - to, 26, 12); for (const e of sides) slab(m, n, e * 83, Math.max(to, 118), -16, 20, 250 - Math.max(to, 118), 62, 9); };

/** The front of the body bulges: how far out it is at x and y. Its middle part is flat, its edges are round. */
const CORE = {x: 20, z: 7, low: 70, high: 116, r: 32}, over = (v: number, a: number, b: number) => v - Math.min(b, Math.max(a, v));
const bulge = (x: number, y: number) => CORE.z + Math.sqrt(Math.max(0, CORE.r ** 2 - over(x, -CORE.x, CORE.x) ** 2 - over(y, CORE.low, CORE.high) ** 2));
/** A flat shape that lies on the front of the body, or on its back; its corners go round its middle. */
const patch = (m: Mesh, pts: [number, number][], c: V3, out = 2.4, back = false) => { const e = back ? -1 : 1, n = pts.length, mid = pts.reduce((s, p) => [s[0] + p[0] / n, s[1] + p[1] / n], [0, 0]), at = ([x, y]: number[]): V3 => [x, y, e * (bulge(x, y) + out)], k = m.vert(at(mid), [0, 0, e], c); for (const p of pts) m.vert(at(p), [0, 0, e], c); for (let i = 0; i < n; i++) m.face(k, k + 1 + i, k + 1 + ((i + 1) % n)); };
/** Four petals and their middle. */
const bloom = (m: Mesh, x: number, y: number, petals: V3, back: boolean) => { patch(m, Array.from({length: 16}, (_, i) => { const a = (i / 16) * Math.PI * 2, r = 7.4 + 3 * Math.cos(4 * a); return [x + Math.cos(a) * r, y + Math.sin(a) * r]; }), petals, 2.4, back); patch(m, Array.from({length: 6}, (_, i) => [x + Math.cos(i * 1.047) * 3.6, y + Math.sin(i * 1.047) * 3.6]), lin('#ffa24c'), 3, back); };
/** A band round the body; wave lets it go up and down. */
const band = (m: Mesh, y: number, h: number, c: V3, wave = 0) => { const N = wave ? 48 : 32, k = m.n; for (let i = 0; i <= N; i++) { const a = (i / N) * Math.PI * 2, s = Math.sin(a), t = Math.cos(a), r = CORE.r + 1.6, up = wave && i % 2 ? wave : 0; for (const q of [y + up, y + up + h]) m.vert([Math.sign(Math.round(s * 1e6)) * CORE.x + s * r, q, Math.sign(Math.round(t * 1e6)) * CORE.z + t * r], [s, 0, t], c); } for (let i = 0; i < N; i++) m.face(k + i * 2, k + i * 2 + 2, k + i * 2 + 3, k + i * 2 + 1); };
const hood = (m: Mesh) => m.soft(0, 108, -47, 88, 40, 26, 12, [0.86, 0.86, 0.88], 4), NIGHT = lin('#17143a');
const lines = (m: Mesh, list: [number, number, number, number][], c: V3, r = 1.6) => { for (const [x0, y0, x1, y1] of list) m.bar([x0, y0, bulge(x0, y0) + 1], [x1, y1, bulge(x1, y1) + 1], r, c, 4); };
const FOLD: V3 = [0.5, 0.5, 0.56], collar = (m: Mesh, c: V3) => { for (const e of sides) patch(m, [[0, 121], [e * 24, 134], [e * 17, 112]], c, 3.2); };
/** What is on the clothes. second is the colour that stands out from that of the cloth. */
const clothes = (second: V3): Record<string, (put: Put) => void> => ({
  aloha: (put) => { put((m) => { for (const back of [false, true]) for (const [x, y] of [[-29, 110], [25, 117], [-5, 97], [31, 91], [-33, 86]]) bloom(m, back ? -x : x, y, second, back); }, undefined, 0); put((m) => patch(m, [[-15, 138], [0, 115], [15, 138]], W, 2.6), 'hand', 0); put((m) => collar(m, [0.8, 0.8, 0.84]), 'top', 0); },
  raincoat: (put) => { put((m) => { hood(m); collar(m, [0.8, 0.8, 0.84]); lines(m, [[0, 118, 0, 82]], FOLD); lines(m, sides.map((e) => [e * 20, 88, e * 38, 88]), FOLD); }, 'top', 0); put((m) => lines(m, [[-10, 107, 10, 107], [-10, 92, 10, 92]], lin('#6b4a3a'), 3), undefined, 0); },
  hoodie: (put) => { put((m) => { hood(m); patch(m, [[-20, 98], [20, 98], [30, 82], [-30, 82]], [0.78, 0.78, 0.82]); }, 'top', 0); put((m) => { lines(m, sides.map((e) => [e * 10, 128, e * 11, 106]), second, 2); for (const e of sides) m.ball(e * 11, 104, bulge(11, 104) + 1, 3.8, second, 6); }, undefined, 0); },
  striped: (put) => put((m) => { for (const y of [84, 98, 112]) band(m, y, 7, second); }, undefined, 0),
  sweater: (put) => { put((m) => band(m, 96, 4.5, second, 7), undefined, 0); put((m) => band(m, 80, 8, [0.72, 0.72, 0.78]), 'top', 0); },
  shirt: (put) => { put((m) => { collar(m, lin('#fffaf0')); for (const y of [108, 97, 86]) m.ball(7, y, bulge(7, y), 3.4, second, 6); }, undefined, 0); put((m) => lines(m, [[0, 118, 0, 82]], FOLD), 'top', 0); },
  jacket: (put) => { put((m) => { const k = m.n, rows = 9; for (let j = 0; j <= rows; j++) { const y = 80 + (j / rows) * 58, half = 8 + (j / rows) * 10; for (const x of [-half, 0, half]) m.vert([x, y, bulge(x, y) + 1], [0, 0, 1], second); } for (let j = 0; j < rows; j++) for (const i of [0, 1]) m.face(k + j * 3 + i, k + j * 3 + i + 1, k + j * 3 + i + 4, k + j * 3 + i + 3); }, undefined, 0); put((m) => { lines(m, sides.map((e) => [e * 18, 136, e * 8, 82]), FOLD, 2); for (const e of sides) patch(m, [[e * 17, 136], [e * 30, 122], [e * 14, 112]], [0.8, 0.8, 0.84], 3); }, 'top', 0); },
  dress: (put) => { put((m) => { band(m, 78, 8, second); collar(m, lin('#fff8ea')); }, undefined, 0); },
});
const CREAM = lin('#fff4dc'), CORAL = lin('#ff7d61'), tops = (name: string, more: string, second: V3): Record<string, Piece> => Object.fromEntries(Object.entries(clothes(second)).filter(([id]) => !name || id === name).map(([id, f]) => [`top:${id}${more}`, (put: Put, fine: boolean) => { if (fine) f(put); }]));
/** In front of the screen, round its eyes. */
const EYE = {x: 24, y: 215, z: 57}, glasses = (draw: (m: Mesh, c: V3) => void, c: string): Piece => (put, fine) => { if (fine) put((m) => { draw(m, lin(c)); for (const e of sides) m.bar([e * 45, EYE.y + 2, EYE.z], [e * 71, EYE.y + 4, 49], 2.4, lin(c), 5); }); };
const ring = (m: Mesh, pts: [number, number][], c: V3, r = 2.7) => { for (const e of sides) m.tube([...pts, pts[0], pts[1]].map(([x, y]): V3 => [e * EYE.x + x, EYE.y + y, EYE.z]), r, c, 5); };
const round = (m: Mesh, c: V3) => { ring(m, Array.from({length: 18}, (_, i) => [Math.cos(i * 0.34907) * 19.5, Math.sin(i * 0.34907) * 19.5]), c); m.bar([-5, EYE.y + 3, EYE.z], [5, EYE.y + 3, EYE.z], 2.4, c, 5); };
const square = (m: Mesh, c: V3) => { ring(m, [[-19, 14], [19, 14], [19, -17], [-19, -17]], c, 3.2); m.bar([-6, EYE.y + 5, EYE.z], [6, EYE.y + 5, EYE.z], 2.6, c, 5); };
const LENS: [number, number][] = [[-20, 13], [20, 13], [19, 0], [12, -12], [0, -16], [-12, -12], [-19, 0]];
const sun = (m: Mesh, c: V3) => { ring(m, LENS, c); m.bar([-5, EYE.y + 9, EYE.z], [5, EYE.y + 9, EYE.z], 3, c, 5); for (const e of sides) { const k = m.vert([e * EYE.x, EYE.y, EYE.z - 1], [0, 0, 1], lin('#2a2440')); for (const [x, y] of LENS) m.vert([e * EYE.x + x, EYE.y + y, EYE.z - 1], [0, 0, 1], lin('#2a2440')); for (let i = 0; i < LENS.length; i++) m.face(k, k + 1 + i, k + 1 + ((i + 1) % LENS.length)); m.bar([e * EYE.x - 10, EYE.y + 6, EYE.z], [e * EYE.x - 3, EYE.y + 3, EYE.z], 1.4, lin('#cfc8ea'), 4); } };
const tail = (pts: V3[], r: (t: number) => number, more?: (m: Mesh, n: number) => void): Piece => (put, fine) => { put((m) => m.tube(pts, r, W, fine ? 12 : 5), 'hand', 0); if (more) put((m) => more(m, fine ? 12 : 5), undefined, 0); };
const stub = (r: number, c?: string): Piece => (put, fine) => put((m) => m.ball(-40, 52, -38, r, c ? lin(c) : W, fine ? 12 : 6), c ? undefined : 'hand', 0);

export const PIECES: Record<string, Piece> = {
  /** To the left as one looks at it, as on the 2D page, so that it is also seen from the front. */
  'tail:cat': tail([[-18, 48, -32], [-62, 36, -50], [-96, 54, -54], [-96, 86, -52], [-88, 106, -50], [-100, 126, -52]], (t) => 8.5 - 2 * t),
  'tail:fox': tail([[-16, 50, -32], [-48, 42, -54], [-80, 58, -64], [-94, 88, -64], [-92, 108, -62]], (t) => 7 + 52 * t * (1 - t) + 6 * t, (m, n) => m.tube([[-93, 98, -63], [-92, 112, -62], [-86, 126, -60], [-78, 134, -58]], (t) => 14.6 * (1 - t) + 1.5, lin('#fff4e2'), n)),
  'tail:rabbit': stub(19, '#fff8f0'), 'tail:bear': stub(16),
  'glasses:round': glasses(round, '#b48ae0'), 'glasses:round-dark': glasses(round, '#ffd27a'), 'glasses:square': glasses(square, '#e0566e'), 'glasses:square-dark': glasses(square, '#8fe0ff'), 'glasses:sun': glasses(sun, '#ff9d5c'),
  ...tops('', '', CREAM), ...tops('', '-cream', CORAL), ...tops('jacket', '', lin('#fff8ea')), ...tops('jacket', '-cream', lin('#7aa7e8')),
  'kind:cat': ears('#f59fae', 58, 26), 'kind:fox': ears('#fff4e2', 72, 29, '#3a2636'),
  'kind:bear': bear(62, 266, -6),
  /** The same ears where hair or a hat would cover them. */
  'over:cat': ears('#f59fae', 58, 26, undefined, 30), 'over:fox': ears('#fff4e2', 72, 29, '#3a2636', 24), 'over:bear': bear(98, 250, 4), 'curly:bear': bear(64, 292, 26),
  'kind:rabbit': (put, fine) => { const ear = (m: Mesh, z: number, r: number, h: number, c: V3) => { for (const e of sides) m.ball(e * 34, 262 + 40, z, r, c, fine ? 14 : 7, h, 0.55); }; put((m) => ear(m, -6, 18, 2.9, W), 'hand'); if (fine) put((m) => ear(m, 2, 10, 3.6, lin('#f59fae'))); },
  'kind:robot': (put, fine) => { put((m) => m.tube([[44, 256, 0], [60, 292, 0]], 4.5, lin('#b7b0d0'), fine ? 8 : 4)); put((m) => m.ball(62, 299, 0, 12, lin('#ff7d61'), fine ? 12 : 6)); put((m) => { for (const e of sides) m.ball(e * 80, 204, 0, 17, W, fine ? 12 : 6); }, 'hand'); },
  'hair:short': (put, fine) => put((m) => { cap(m, fine ? 4 : 2); low(m, fine ? 4 : 2); }, 'hair'),
  'hair:parted': (put, fine) => put((m) => { const n = fine ? 4 : 2; slab(m, n, 0, 236, -14, 168, 34, 94, 17); slab(m, n, -34, 250, 32, 96, 24, 40, 11, 0.12); slab(m, n, 46, 250, 32, 66, 20, 40, 10, -0.16); low(m, fine ? 4 : 2); }, 'hair'),
  'hair:bob': (put, fine) => put((m) => { const n = fine ? 4 : 2; cap(m, n); drop(m, n, 146); }, 'hair'),
  'hair:long': (put, fine) => put((m) => { const n = fine ? 4 : 2; cap(m, n); drop(m, n, 62); }, 'hair'),
  'hair:wavy': (put, fine) => put((m) => { const n = fine ? 4 : 2, s = fine ? 12 : 6; cap(m, n); drop(m, n, 104); for (const e of sides) for (const [y, z] of [[208, -8], [168, -14], [130, -22]]) m.ball(e * 86, y, z, 21, W, s); for (const x of [-52, -18, 18, 52]) m.ball(x, 100, -50, 21, W, s); }, 'hair'),
  'hair:ponytail': (put, fine) => { put((m) => { cap(m, fine ? 4 : 2); low(m, fine ? 4 : 2); m.tube([[0, 256, -66], [0, 224, -79], [0, 170, -90], [0, 112, -84]], (t) => 15 + 40 * t * (1 - t) - 9 * t, W, fine ? 12 : 6); }, 'hair'); put((m) => m.ball(0, 250, -62, 15, K.coral, fine ? 12 : 6)); },
  'hair:twintails': (put, fine) => { put((m) => { cap(m, fine ? 4 : 2); low(m, fine ? 4 : 2); for (const e of sides) m.tube([[e * 88, 240, -14], [e * 102, 205, -15], [e * 107, 158, -14], [e * 98, 110, -10]], (t) => 14 + 44 * t * (1 - t) - 9 * t, W, fine ? 12 : 6); }, 'hair'); put((m) => { for (const e of sides) m.ball(e * 86, 232, -14, 14, K.coral, fine ? 12 : 6); }); },
  'hair:braid': (put, fine) => { put((m) => { cap(m, fine ? 4 : 2); low(m, fine ? 4 : 2); for (let i = 0; i < 6; i++) m.ball(-84 + (i > 3 ? (i - 3) * 3 : 0), 218 - i * 23, 20 + i * 3, 16.5 - i * 0.9, W, fine ? 12 : 6, 0.9); m.ball(-76, 72, 36, 10, W, fine ? 10 : 5); }, 'hair'); put((m) => m.ball(-77, 85, 35, 9, K.coral, fine ? 10 : 5)); },
  'hair:bun': (put, fine) => { put((m) => { cap(m, fine ? 4 : 2); low(m, fine ? 4 : 2); m.ball(0, 288, -14, 32, W, fine ? 18 : 8); }, 'hair'); put((m) => m.lathe(0, 264, -14, [[25, 0], [27, 5], [24, 10]], fine ? 16 : 7, K.coral)); },
  'hair:curly': (put, fine) => put((m) => { const s = fine ? 12 : 6; slab(m, fine ? 4 : 2, 0, 232, -14, 168, 40, 92, 17); low(m, fine ? 4 : 2); for (const [x, y, z, r] of [[-68, 262, 24, 24], [-36, 272, 32, 25], [0, 275, 34, 26], [36, 272, 32, 25], [68, 262, 24, 24], [-84, 232, 0, 23], [84, 232, 0, 23], [-86, 200, -14, 21], [86, 200, -14, 21], [-52, 274, -20, 30], [0, 282, -20, 32], [52, 274, -20, 30], [-50, 236, -56, 27], [0, 240, -60, 28], [50, 236, -56, 27]]) m.ball(x, y, z, r, W, s); }, 'hair'),
  'hair:spiky': (put, fine) => put((m) => { const s = fine ? 8 : 4; cap(m, fine ? 4 : 2); low(m, fine ? 4 : 2); for (const [x, z, a, b, h] of [[-62, 14, -26, 10, 40], [-32, 24, -12, 14, 50], [0, 26, 2, 14, 56], [32, 24, 14, 14, 50], [62, 14, 28, 10, 40], [-46, -26, -18, -14, 46], [0, -30, 0, -18, 52], [46, -26, 18, -14, 46]]) m.tube([[x, 256, z], [x + a, 262 + h, z + b]], (t) => Math.max(1.5, 24 * (1 - t)), W, s); }, 'hair'),
  /** What is seen of the hair below a hat that covers the head. */
  'under:short': (put, fine) => put((m) => low(m, fine ? 4 : 2), 'hair'),
  'under:bob': (put, fine) => put((m) => drop(m, fine ? 4 : 2, 146), 'hair'), 'under:long': (put, fine) => put((m) => drop(m, fine ? 4 : 2, 62), 'hair'),
  'hat:beanie': (put, fine) => put((m) => { const n = fine ? 4 : 2, c = lin('#e8695a'); m.soft(0, 256, -2, 158, 62, 106, 30, c, n); m.soft(0, 246, -2, 168, 32, 116, 13, lin('#c94f4c'), n); if (fine) for (let x = -66; x <= 66; x += 22) for (const z of [56.6, -60.6]) m.bar([x, 252, z], [x, 272, z], 2.6, lin('#d77b79'), 4); m.ball(0, 326, -2, 20, lin('#fff4dc'), fine ? 14 : 6); }),
  'hat:beret': (put, fine) => put((m) => { const c = lin('#a8406a'), d = lin('#7d2f52'); m.lathe(0, 252, -2, [[84, 0], [84, 12]], fine ? 22 : 8, d); m.ball(-8, 276, -4, 100, c, fine ? 22 : 8, 0.26, 0.84); m.tube([[4, 296, -2], [10, 314, -2]], 4, d, 5); }),
  'hat:fisher': (put, fine) => put((m) => { const s = fine ? 22 : 8, c = lin('#8fb37a'), d = lin('#7a9e68'); m.lathe(0, 252, 0, [[112, 0], [90, 12]], s, d); m.lathe(0, 262, 0, [[90, 0], [78, 40], [0, 48]], s, c); m.lathe(0, 262, 0, [[92, 0], [90, 9]], s, lin('#5c7f50')); m.ball(62, 280, 58, 12, lin('#ff5b6b'), fine ? 12 : 6); }),
  'hat:clover': (put, fine) => put((m) => { const s = fine ? 22 : 8, q = fine ? 10 : 5, c = lin('#f3e3b3'), d = lin('#e3cc8c'), g = lin('#3fae5a'); m.lathe(0, 252, 0, [[112, 0], [90, 12]], s, d); m.lathe(0, 262, 0, [[90, 0], [78, 40], [0, 48]], s, c); m.lathe(0, 262, 0, [[92, 0], [90, 9]], s, lin('#3f9a68')); for (const x of [-10, 10]) for (const y of [279, 298]) m.ball(x, y, 87, 11, g, q, 1, 0.5); if (fine) m.bar([2, 278, 90], [12, 264, 92], 2.4, lin('#2f8a45'), 5); }),
  'hat:pineapple': (put, fine) => put((m) => { const s = fine ? 20 : 8; m.ball(0, 272, -2, 92, lin('#ffcf3f'), s, 0.42, 0.68); m.lathe(0, 250, -2, [[92, 0], [92, 8]], s, lin('#d98f1f')); for (const [x, z, h] of [[0, 0, 52], [-30, 0, 34], [30, 0, 34], [0, 24, 34], [0, -24, 34]]) m.tube([[x * 0.3, 298, z * 0.3 - 2], [x * 1.3, 298 + h, z * 1.3 - 2]], (t) => Math.max(1.5, 13 * (1 - t)), lin(x || z ? '#3f9a68' : '#62c487'), fine ? 8 : 4); }),
  'hat:sailor': (put, fine) => put((m) => { const s = fine ? 24 : 9, c = lin('#fdfcff'), b = lin('#40548f'); m.lathe(0, 252, 0, [[90, 0], [92, 10]], s, b); m.lathe(0, 262, 0, [[92, 0], [94, 16], [112, 28], [104, 44], [0, 50]], s, c); m.ball(0, 278, 95, 10, b, fine ? 10 : 5); }),
  'hat:crab': (put, fine) => put((m) => { const s = fine ? 20 : 8, c = lin('#ee5747'), d = lin('#d23f33'), q = fine ? 12 : 6; m.ball(0, 270, 0, 94, c, s, 0.36, 0.7); for (const e of sides) { m.tube([[e * 78, 268, 6], [e * 112, 278, 10], [e * 114, 304, 12]], 7, d, fine ? 8 : 4); m.ball(e * 104, 322, 12, 18, c, q, 1.15, 0.6); m.ball(e * 124, 324, 12, 13, c, q, 1.3, 0.6); m.tube([[e * 22, 294, 16], [e * 24, 312, 18]], 5, d, 5); m.ball(e * 24, 318, 18, 11, K.cream, q); m.ball(e * 24, 318, 27, 5.5, K.ink, fine ? 8 : 4); } }),
  'hat:flower': (put, fine) => put((m) => { const q = fine ? 12 : 6; for (let i = 0; i < 5; i++) { const a = i * 1.2566; m.ball(52 + Math.sin(a) * 17, 262 + Math.cos(a) * 17, 50, 12, lin('#ee5a5f'), q, 1, 0.6); } m.ball(52, 262, 56, 10, K.gold, q, 1, 0.7); }),
  'hat:ribbon': (put, fine) => put((m) => { const q = fine ? 12 : 6, c = lin('#ff7f9d'), d = lin('#e0607f'); for (const e of sides) m.ball(46 + e * 24, 270 - e * 5, 46, 22, c, q, 0.85, 0.5); m.ball(46, 270, 52, 11, d, q); for (const e of sides) m.tube([[46 + e * 4, 264, 50], [46 + e * 18, 236, 54]], 6, d, fine ? 6 : 4); }),
  'hat:leaf': (put, fine) => put((m) => { const q = fine ? 12 : 6; m.tube([[0, 262, 0], [4, 288, 0]], 4, lin('#3f9a68'), 5); m.ball(-24, 298, 0, 26, lin('#62c487'), q, 0.55, 0.7); m.ball(28, 300, 0, 22, lin('#62c487'), q, 0.55, 0.7); }),
  'hat:star': (put, fine) => put((m) => { for (let i = 0; i < 5; i++) { const a = i * 1.2566; m.tube([[52, 264, 50], [52 + Math.sin(a) * 30, 264 + Math.cos(a) * 30, 50]], (t) => Math.max(1.5, 13 * (1 - t)), K.gold, fine ? 8 : 4); } }),
  'hat:shell': (put, fine) => put((m) => { m.ball(52, 264, 48, 26, lin('#ff9fb0'), fine ? 14 : 6, 0.9, 0.5); for (const x of [-12, 0, 12]) m.tube([[52, 246, 58], [52 + x, 282, 56]], 2.5, lin('#fff0f0'), 4); }),
  /** Trousers and shorts are the lower part of the body; a skirt is wider than it. */
  'bottom:short': (put, fine) => put((m) => slab(m, fine ? 4 : 2, 0, 34, 0, 109, 46, 83, 22), 'bottom', 0),
  /** The bib of the overalls. */
  'top:overalls': (put, fine) => put((m) => { slab(m, fine ? 4 : 2, 0, 74, 31, 66, 48, 22, 8); if (fine) for (const e of sides) slab(m, 4, e * 27, 112, 27, 13, 34, 28, 5); }, 'bottom', 0),
  'bottom:skirt': (put, fine) => put((m) => m.lathe(0, 37, 0, [[76, 0], [57, 42]], fine ? 22 : 8, W), 'bottom', 0),
};

/** Only seen from near, and nothing that stands out from the figure: far away it is left out, and it gets no outline. */
export const SMALL = (name: string) => /^(glasses:|top:)/.test(name) && name !== 'top:overalls';
const EYES = ['round', 'sparkle', 'sleepy', 'smiling', 'sharp', 'lashes'], MOUTHS = ['smile', 'grin', 'calm', 'shy', 'cheeky', 'wow'], DARK_SKIN = ['cocoa', 'espresso', 'ink'];
/** Above 0, and tells the screen which face to show. */
const faceOf = (look: LookParts) => 1 + Math.max(0, EYES.indexOf(look.eyes ?? '')) + 8 * Math.max(0, MOUTHS.indexOf(look.mouth ?? ''));

export type Dress = {/** For the screen: eyes and mouth. */ face: number; top: V3; skin: V3; hair: V3; bottom: V3; leg: V3; hand: V3; pieces: string[]};
/** What is not among the parts of the park is left out. */
export const dressOf = (look: LookParts): Dress => {
  const top = hex(palette.top, look.top_color, 'mint'), fur = hex(palette.skin, look.skin, 'peach'), skirt = look.top !== 'overalls' && (look.bottom === 'skirt' || look.top === 'dress'), bottom = look.top === 'dress' ? top : hex(palette.bottom, look.bottom_color, 'navy');
  const has = (kind: string, id: string | undefined) => (id && id !== 'none' && Object.hasOwn(PIECES, `${kind}:${id}`) ? [`${kind}:${id}`] : []), hidden = HIDES.includes(look.hat ?? ''), hair = look.hair ?? 'short';
  const locks = !hidden ? has('hair', hair) : hair === 'none' || hair === 'curly' ? [] : has('under', hair === 'wavy' || hair === 'long' ? 'long' : hair === 'bob' ? 'bob' : 'short');
  const over = hidden ? has('over', look.kind) : hair === 'curly' ? has('curly', look.kind) : [], animal = over.length ? over : has('kind', look.kind);
  // The shell keeps a quarter of its own colour, so what is multiplied with it has to make up for that.
  const skin = fur.map((c, i) => (c / SHELL[i] - (1 - HEAD)) / HEAD) as V3;
  const dark = DARK_SKIN.includes(look.skin ?? ''), cloth = has('top', `${look.top}${look.top_color === 'cream' && look.top !== 'overalls' ? '-cream' : ''}`), specs = has('glasses', `${look.glasses}${dark && look.glasses !== 'sun' ? '-dark' : ''}`);
  return {face: faceOf(look), top, skin, hair: hex(palette.hair, look.hair_color, 'brown'), bottom, leg: !skirt && (look.bottom === 'trousers' || look.top === 'overalls') ? bottom : fur, hand: fur, pieces: [...animal, ...locks, ...has('hat', look.hat), ...cloth, ...specs, ...has('tail', look.kind), skirt ? 'bottom:skirt' : 'bottom:short']};
};
