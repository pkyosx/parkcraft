// The residents: robots with a square screen for a head, and the three octopuses. Built in the units of the 2D art (265 high), feet at 0, looking to +z.
import {K} from './scene-art';
import {cross, hash, lin, norm} from './math';
import type {V3} from './math';
import {Mesh} from './mesh';
import {HEAD, PIECES, SHELL, SLOT} from './dress';
import type {Slot} from './dress';
export const UNIT = 4.2 / 265, FLOATS = 40;
/** pos3 nor3 col3 | part, worn, tint, screen | uv2. Parts: 0 body, 1 head, 2 and 3 legs, 4 and 5 arms. tint is how much of the resident's own colour there is, 0..1, and twice the number of that colour in SLOT. */
const STRIDE = 15;
export const WORN = {none: 0, headphones: 1, straw: 2, captain: 3, scarf: 4, backpack: 5, police: 6}, HELD = {none: 0, juice: 11, popcorn: 12, cocoa: 13, rod: 14, noodles: 15};
export type Figure = {v: Float32Array; i: Uint32Array};
export const LOOKS = ['#8a5cf0', '#ff4a2e', '#12b8a6', '#ffb800', '#2f74ea', '#e0489f', '#27ab4c', '#8a5cf0'].map(lin);
export const lookOf = (id: string): {color: V3; worn: number} => { const h = hash(id); return {color: LOOKS[h % 8], worn: [0, 1, 0, 2, 4, 5, 3, 0, 1, 5, 0][(h >>> 5) % 11]}; };
const outward = (m: Mesh, i: number) => { const [a, b, c] = [0, 1, 2].map((k) => { const v = m.idx[i + k] * 3; return {p: m.pos.subarray(v, v + 3), n: m.nor.subarray(v, v + 3)}; }), n = cross([b.p[0] - a.p[0], b.p[1] - a.p[1], b.p[2] - a.p[2]], [c.p[0] - a.p[0], c.p[1] - a.p[1], c.p[2] - a.p[2]]); return [0, 1, 2].reduce((s, k) => s + n[k] * (a.n[k] + b.n[k] + c.n[k]), 0) >= 0; };
/** What is worn is drawn only for those who wear it, so it is no part of the figure itself. */
const BODY = (worn: number) => !worn || worn >= HELD.juice;
class Builder {
  constructor(readonly wants: (worn: number) => boolean = BODY) {}
  m = new Mesh(); parts: {from: number; part: number; worn: number; tint: number; screen: number}[] = [];
  add(part: number, f: (m: Mesh) => void, {worn = 0, tint = 0, screen = 0, slot = 'top'}: {worn?: number; tint?: number; screen?: number; slot?: Slot | 'hand'} = {}) { if (!this.wants(worn)) return; this.parts.push({from: this.m.n, part, worn, tint: tint + 2 * (slot === 'hand' ? HAND_SLOT : SLOT[slot]), screen}); f(this.m); }
  /** Cones end in triangles without a surface; those are left out. All others face outwards, which the outline needs. */
  done(): Figure { const {m} = this, at = (i: number) => [0, 1, 2].map((a) => m.pos[m.idx[i] * 3 + a].toFixed(2)).join(), faces: number[] = []; for (let i = 0; i < m.ni; i += 3) if (at(i) !== at(i + 1) && at(i + 1) !== at(i + 2) && at(i) !== at(i + 2)) faces.push(m.idx[i], ...(outward(m, i) ? [m.idx[i + 1], m.idx[i + 2]] : [m.idx[i + 2], m.idx[i + 1]])); const v = new Float32Array(m.n * STRIDE); let p = -1; for (let k = 0; k < m.n; k++) { while (p + 1 < this.parts.length && this.parts[p + 1].from <= k) p++; const q = this.parts[p], o = k * STRIDE; for (let a = 0; a < 3; a++) { v[o + a] = m.pos[k * 3 + a]; v[o + 3 + a] = m.nor[k * 3 + a]; v[o + 6 + a] = m.col[k * 3 + a]; } v[o + 9] = q.part; v[o + 10] = q.worn; v[o + 11] = q.tint; v[o + 12] = q.screen; v[o + 13] = m.pos[k * 3]; v[o + 14] = m.pos[k * 3 + 1] - 206; } return {v, i: Uint32Array.from(faces)}; }
}
const W: V3 = [1, 1, 1], shell = SHELL, foot = lin('#3b335c'), HAND_SLOT = 5;
export const DARK: V3 = [0.72, 0.72, 0.78];
const detailed = (wants?: (worn: number) => boolean): Figure => {
  const b = new Builder(wants), n = 4, s = 10;
  b.add(0, (m) => m.soft(0, 38, 0, 104, 110, 78, 32, W, n), {tint: 1});
  b.add(1, (m) => m.soft(0, 146, 0, 156, 116, 100, 22, shell, n), {tint: HEAD, slot: 'skin'});
  b.add(1, (m) => { const w = 64, h = 43, r = 13, y = 208, z = 50.6, c = lin('#27204f'), pts: [number, number][] = []; for (const [cx, cy, a0] of [[w - r, h - r, 0], [r - w, h - r, 1], [r - w, r - h, 2], [w - r, r - h, 3]]) for (let i = 0; i <= 4; i++) { const a = (a0 + i / 4) * Math.PI / 2; pts.push([cx + Math.cos(a) * r, cy + Math.sin(a) * r]); } const k = m.vert([0, y, z], [0, 0, 1], c); pts.forEach(([x, q]) => m.vert([x, y + q, z], [0, 0, 1], c)); for (let i = 0; i < pts.length; i++) m.face(k, k + 1 + i, k + 1 + ((i + 1) % pts.length)); }, {screen: 1});
  for (const i of [0, 1]) { const x = i ? 21 : -21, d = i ? 1 : -1;
    b.add(2 + i, (m) => m.tube([[x, 58, 0], [x, 14, 0]], 12, DARK, s), {tint: 1, slot: 'leg'}); b.add(2 + i, (m) => m.soft(x, 0, 6, 27, 19, 42, 9, foot, n));
    b.add(4 + i, (m) => m.tube([[d * 46, 124, 0], [d * 56, 104, 0], [d * 61, 78, 2]], 10.5, [0.86, 0.86, 0.9], s), {tint: 1}); b.add(4 + i, (m) => m.ball(d * 62, 70, 3, 15, W, 12), {tint: 1, slot: 'hand'}); }
  const w = WORN, band = (m: Mesh, c: V3) => { m.tube(Array.from({length: 13}, (_, i) => { const a = (i / 12) * Math.PI; return [Math.cos(a) * 82, 206 + Math.sin(a) * 68, 0] as V3; }), 6.5, c, 7); for (const e of [-1, 1]) m.soft(e * 86, 172, 0, 24, 56, 50, 11, c, n); };
  b.add(1, (m) => band(m, K.octo), {worn: w.headphones});
  b.add(1, (m) => { m.lathe(0, 252, 0, [[104, 0], [104, 8], [58, 12]], 22, lin('#e2b878')); m.lathe(0, 262, 0, [[57, 0], [56, 14]], 22, K.coral); m.lathe(0, 276, 0, [[56, 0], [46, 26], [0, 36]], 22, lin('#f3d08a')); }, {worn: w.straw});
  b.add(1, (m) => { m.lathe(0, 256, 0, [[60, 0], [60, 20]], 20, K.plum); m.lathe(0, 276, 0, [[60, 0], [78, 18], [70, 32], [0, 38]], 20, K.cream); m.soft(0, 252, 58, 88, 7, 44, 3, K.ink, n); m.ball(0, 292, 72, 11, K.gold, 8); }, {worn: w.captain});
  b.add(0, (m) => { m.lathe(0, 128, 0, [[52, 0], [62, 9], [58, 24], [44, 30]], 18, K.coral); m.soft(-28, 84, 42, 24, 52, 12, 5, K.coral, n); }, {worn: w.scarf});
  b.add(0, (m) => { m.soft(0, 58, -56, 74, 78, 38, 16, K.mint, n); m.soft(0, 62, -78, 48, 34, 14, 6, lin('#4fb9a8'), n); for (const e of [-1, 1]) m.soft(e * 30, 66, 37, 12, 78, 8, 3, lin('#4fb9a8'), n); }, {worn: w.backpack});
  // Held in the right hand; shaped for an arm that is raised to the front
  const cup = (id: number, c: V3, c2: V3, straw: boolean) => b.add(5, (m) => { m.tube([[62, 66, 18], [62, 60, 62]], (t) => 14 + 6 * t, c, 10); m.ball(62, 60, 60, 19, c2, 10, 0.9, 0.35); if (straw) m.bar([62, 60, 58], [66, 68, 92], 3, K.coral, 4); }, {worn: id});
  cup(HELD.juice, lin('#ffb347'), lin('#ffd982'), true); cup(HELD.cocoa, lin('#e2445c'), lin('#6b3a24'), false);
  b.add(5, (m) => { m.tube([[62, 66, 14], [62, 60, 62]], (t) => 16 + 9 * t, K.coral, 8); for (let i = 0; i < 7; i++) m.ball(62 + Math.cos(i * 2.4) * 12 * (i ? 1 : 0), 60 + Math.sin(i * 2.4) * 12 * (i ? 1 : 0), 66, 10, i % 3 ? lin('#fff1b8') : K.gold, 6); }, {worn: HELD.popcorn});
  b.add(5, (m) => { m.tube([[62, 62, 20], [62, 60, 46]], (t) => 12 + 14 * t, K.white, 10); m.ball(62, 60, 46, 24, lin('#e8b060'), 8, 1, 0.3); }, {worn: HELD.noodles});
  b.add(5, (m) => { m.tube([[62, 84, -4], [62, 10, 60], [62, -90, 150]], (t) => 5 - 3.4 * t, K.woodD, 5); m.tube([[62, -90, 150], [62, -96, 60]], 0.8, K.white, 3); }, {worn: HELD.rod});
  return b.done();
};
/** The same robot in about 300 triangles for whoever is far away: same outline and colours, so the change of figure does not show. */
const plain = (edge = 1, more = 1, wants?: (worn: number) => boolean): Figure => {
  const b = new Builder(wants), w = WORN;
  /** Box with one slanted face per edge; normals run from face to face, which shades like a round edge. */
  const chip = (m: Mesh, x: number, y: number, z: number, W: number, H: number, D: number, r: number, c: V3, open: string[] = []) => {
    const h = [W / 2, H / 2, D / 2], k = m.n, at = (ax: number, s: V3) => k + ax * 8 + (s[0] > 0 ? 1 : 0) + (s[1] > 0 ? 2 : 0) + (s[2] > 0 ? 4 : 0);
    for (let ax = 0; ax < 3; ax++) for (let i = 0; i < 8; i++) { const s = [i & 1 ? 1 : -1, i & 2 ? 1 : -1, i & 4 ? 1 : -1], p = s.map((v, a) => v * (h[a] - (a === ax ? 0 : r))), q = s.map((v, a) => (a === ax ? v : v * 0.12)); m.vert([x + p[0], y + H / 2 + p[1], z + p[2]], norm(q as V3), c); }
    const S = (ax: number, v: number, a: number, b: number): V3 => { const s: V3 = [0, 0, 0]; s[ax] = v; s[(ax + 1) % 3] = a; s[(ax + 2) % 3] = b; return s; };
    for (let ax = 0; ax < 3; ax++) for (const v of [-1, 1]) if (!open.includes('xyz'[ax] + (v > 0 ? '+' : '-'))) m.face(at(ax, S(ax, v, -1, -1)), at(ax, S(ax, v, 1, -1)), at(ax, S(ax, v, 1, 1)), at(ax, S(ax, v, -1, 1)));
    for (let ax = 0; ax < 3; ax++) { const u = (ax + 1) % 3, t = (ax + 2) % 3; for (const e of [-1, 1]) for (const f of [-1, 1]) { const s = (v: number) => S(ax, v, e, f); m.face(at(u, s(-1)), at(u, s(1)), at(t, s(1)), at(t, s(-1))); } }
    for (let i = 0; i < 8; i++) m.face(k + i, k + 8 + i, k + 16 + i);
  };
  b.add(0, (m) => chip(m, 0, 38, 0, 104, 110, 78, 25 * edge, W), {tint: 1});
  b.add(1, (m) => chip(m, 0, 146, 0, 156, 116, 100, 17 * edge, shell), {tint: HEAD, slot: 'skin'});
  b.add(1, (m) => { const w = 64, h = 43, r = 8, c = lin('#27204f'), k = m.n; for (const [x, y] of [[w - r, h], [w, h - r], [w, r - h], [w - r, -h], [r - w, -h], [-w, r - h], [-w, h - r], [r - w, h]]) m.vert([x, 208 + y, 50.6], [0, 0, 1], c); for (let i = 1; i < 7; i++) m.face(k, k + i, k + i + 1); }, {screen: 1});
  for (const i of [0, 1]) { const x = i ? 21 : -21, d = i ? 1 : -1;
    b.add(2 + i, (m) => m.tube([[x, 58, 0], [x, 14, 0]], 12, DARK, 4 * more), {tint: 1, slot: 'leg'}); b.add(2 + i, (m) => { m.box(x, 0, 6, 25, 18, 40, foot); m.quad([x - 12.5, 0, -14], [x + 12.5, 0, -14], [x + 12.5, 0, 26], [x - 12.5, 0, 26], foot); });
    b.add(4 + i, (m) => m.tube([[d * 47, 124, 0], [d * 61, 78, 2]], 11, [0.86, 0.86, 0.9], 4 * more), {tint: 1}); b.add(4 + i, (m) => m.tube([[d * 61, 84, 3], [d * 62, 70, 3], [d * 62, 56, 3]], (t) => (t === 0.5 ? 17 : 5), W, 4 * more), {tint: 1, slot: 'hand'}); }
  const cone = (m: Mesh, x: number, y: number, z: number, prof: [number, number][], c: V3) => m.lathe(x, y, z, prof, 7 * more, c);
  b.add(1, (m) => { m.tube(Array.from({length: 6}, (_, i) => { const a = (i / 5) * Math.PI; return [Math.cos(a) * 82, 206 + Math.sin(a) * 70, 0] as V3; }), 7.5, K.octo, 3 * more); for (const e of [-1, 1]) m.box(e * 86, 173, 0, 22, 54, 46, K.octo); }, {worn: w.headphones});
  b.add(1, (m) => { cone(m, 0, 254, 0, [[112, 0], [58, 8]], lin('#e2b878')); cone(m, 0, 262, 0, [[60, 0], [58, 14]], K.coral); cone(m, 0, 276, 0, [[58, 0], [46, 26], [0, 36]], lin('#f3d08a')); }, {worn: w.straw});
  b.add(1, (m) => { cone(m, 0, 256, 0, [[63, 0], [63, 20]], K.plum); cone(m, 0, 276, 0, [[63, 0], [82, 22], [0, 38]], K.cream); }, {worn: w.captain});
  b.add(0, (m) => { cone(m, 0, 128, 0, [[64, 2], [48, 28]], K.coral); }, {worn: w.scarf});
  b.add(0, (m) => m.box(0, 58, -58, 72, 76, 38, K.mint), {worn: w.backpack});
  const cup = (id: number, r0: number, r1: number, c: V3, top: V3) => b.add(5, (m) => { m.tube([[62, 66, 14], [62, 60, 62]], (t) => r0 + (r1 - r0) * t, c, 4 * more); m.quad([62 - r1, 60, 62], [62, 60 - r1, 62], [62 + r1, 60, 62], [62, 60 + r1, 66], top); }, {worn: id});
  cup(HELD.juice, 15, 22, lin('#ffb347'), lin('#ffd982')); cup(HELD.cocoa, 15, 22, lin('#e2445c'), lin('#6b3a24')); cup(HELD.popcorn, 17, 27, K.coral, lin('#fff1b8')); cup(HELD.noodles, 13, 28, K.white, lin('#e8b060'));
  b.add(5, (m) => m.tube([[62, 84, -4], [62, 10, 60], [62, -90, 150]], (t) => 5 - 3.4 * t, K.woodD, 3), {worn: HELD.rod});
  return b.done();
};
export const robot = (fine: boolean): Figure => (fine ? detailed() : plain());
/** Whatever can be put on a robot, by name: what it chose, and the hats of those who have no look of their own. */
export const PUT_ON = [...Object.keys(PIECES), ...Object.entries(WORN).filter(([, id]) => id && id !== WORN.police).map(([name]) => `worn:${name}`)];
export const piece = (name: string, fine: boolean): Figure => {
  if (name.startsWith('worn:')) { const id = WORN[name.slice(5) as keyof typeof WORN], only = (worn: number) => worn === id; return fine ? detailed(only) : plain(1, 1, only); }
  const b = new Builder(); PIECES[name]((f, slot, part = 1) => b.add(part, f, slot ? {tint: 1, slot} : {}), fine); return b.done();
};
/** The simple figure with rounder limbs and edges that touch the round ones: the outline of a robot that is close. */
export const robotShell = () => plain(0.75, 2);
/** The little octopus of the park, as in the picture of 64 by 64. */
export const octopus = (fine: boolean): Figure => {
  const b = new Builder(() => true), U = 4.1, n = fine ? 26 : 10, body = W, x = (a: number) => (a - 32) * U, y = (q: number) => (59.5 - q) * U, cy = y(30), R = 20 * U;
  b.add(0, (m) => { m.ball(0, cy, 0, R, body, n, 1, 0.94); m.lathe(0, y(56), 0, [[13 * U, 0], [14.5 * U, 13 * U]], n, body); }, {tint: 1});
  for (let i = 0; i < 8; i++) { const a = (i / 8) * 6.283 + 0.39; b.add(2 + (i % 2), (m) => m.ball(Math.sin(a) * 12.6 * U, 5 * U, Math.cos(a) * 11.6 * U, 5 * U, body, fine ? 12 : 6), {tint: 1}); }
  const front = (u: number, v: number) => 0.94 * Math.sqrt(Math.max(0, R * R - u * u - (v - cy) ** 2));
  b.add(0, (m) => { for (const a of [23.82, 40.18]) { m.ball(x(a), y(34.1), front(x(a), y(34.1)), 2.4 * U, K.ink, fine ? 12 : 6, 1.35, 0.5); m.ball(x(a) + 3, y(34.1) + 5, front(x(a), y(34.1)) + 5, 2.6, K.white, 5); } if (fine) for (const q of [21.3, 23.6, 25.9, 38.8, 41, 43.3]) m.bar([x(q), y(39.4), front(x(q), y(39.4)) + 0.5], [x(q - 0.64), y(42.6), front(x(q), y(42.6)) + 0.5], 2.4, lin('#d8667b'), 4); });
  b.add(0, (m) => { m.tube(Array.from({length: fine ? 21 : 9}, (_, i) => { const a = (i / (fine ? 20 : 8)) * Math.PI; return [-Math.cos(a) * 24.4 * U, cy + Math.sin(a) * 24.4 * U, 0] as V3; }), 2.4 * U, K.lilac, fine ? 9 : 5); for (const s of [-1, 1]) { m.soft(s * 24.4 * U, y(41.5), 0, 9 * U, 17 * U, 14 * U, 4 * U, K.lilac, fine ? 4 : 2); } });
  b.add(0, (m) => { const blue = lin('#24407c'); m.lathe(0, 196, 0, [[56, 0], [56, 18], [78, 38], [70, 52], [0, 58]], fine ? 22 : 9, blue); m.soft(0, 192, 58, 92, 8, 44, 3, K.ink, fine ? 4 : 2); m.ball(0, 222, 64, 13, K.gold, fine ? 10 : 6); }, {worn: WORN.police});
  return b.done();
};
export const FIGURE_STRIDE = STRIDE;
