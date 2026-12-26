import assert from 'node:assert/strict';
import {describe, it} from 'node:test';
import {ISLES} from './layout.ts';
import {LASTS, MARK, SHOTS, createHappenings, inAir, laneFor, peek, waters} from './happen.ts';
import type {Going, Sight} from './happen.ts';
import {cross, norm} from './math.ts';
import type {V3} from './math.ts';
import {shoreAt} from './nav.ts';

const TAN = Math.tan((42 * Math.PI) / 360);
const sight = (at: V3, dist: number, pitch: number, w: number, h: number, island = '', yaw = 0): Sight => { const c = Math.cos(pitch) * dist, eye: V3 = [at[0] + Math.sin(yaw) * c, at[1] + Math.sin(pitch) * dist, at[2] + Math.cos(yaw) * c], f = norm([at[0] - eye[0], at[1] - eye[1], at[2] - eye[2]]), r = norm(cross(f, [0, 1, 0])); return {eye, f, r, u: cross(r, f), at, dist, tan: TAN, w, h, top: w < 600 ? 200 : 80, bottom: w < 600 ? 170 : 16, island}; };
const views: [string, Sight][] = [['all, wide', sight([0, 6, -120], 900, 0.74, 1280, 720)], ['all from the north, wide', sight([0, 6, -95], 973, 0.74, 1280, 720, '', Math.PI)], ['all from the north, phone', sight([0, 6, 33], 2688, 1, 390, 664, '', Math.PI)], ['all, phone', sight([0, 6, -120], 1500, 1, 390, 664)], ['gate, wide', sight([0, 6, 20], 130, 0.56, 1280, 720, 'gate')], ['gate, phone', sight([0, 6, 20], 300, 0.56, 390, 664, 'gate')], ['on the square', sight([0, 6, 31], 14, 0.12, 1280, 720, 'gate')]];
const one = (id: string, since: number, island = 'gate', cells: string[] = []): Going => ({id, since, island, cells});
const page = (s: Sight, p: V3) => { const d = [p[0] - s.eye[0], p[1] - s.eye[1], p[2] - s.eye[2]], part = (a: V3) => d[0] * a[0] + d[1] * a[1] + d[2] * a[2], z = part(s.f); return [part(s.r) / (z * s.tan * (s.w / s.h)), part(s.u) / (z * s.tan), z]; };

describe('happenings', () => {
  it('leaves the picture as it was when nothing goes on', () => { const p = createHappenings(0, false)([], views[0][1]); assert.deepEqual([p.n, p.fleet.length, p.dim], [0, 0, 1]); });
  for (const [name, s] of views) {
    it(`${name}: the point in the air is where it was asked for, above the sea`, () => { for (const u of [0.1, 0.5, 0.9]) for (const v of [0.2, 0.5, 0.7]) { const {p} = inAir(s, u, v), [x, y, z] = page(s, p); assert.ok(z > 0 && Math.abs(x - (2 * u - 1)) < 1e-6 && Math.abs(y - (1 - 2 * v)) < 1e-6); assert.ok(p[1] > 1, `${p}`); } });
    it(`${name}: the steamer never runs aground and is seen`, () => { const way = laneFor(s, 'gate'); let seen = 0; for (let k = -1; k <= 1; k += 0.05) { const x = way.x + way.dx * way.half * k, z = way.z + way.dz * way.half * k; assert.ok(shoreAt(x, z) > way.size * 2.8, `${k}: ${shoreAt(x, z)}`); const [a, b, c] = page(s, [x, way.size * 4, z]); if (c > 0 && Math.abs(a) < 1 && Math.abs(b) < 1) seen++; } if (name !== 'on the square') assert.ok(seen > 12, `${seen}`); });
    if (!s.island) it(`${name}: the steamer passes clear of the name below the island`, () => { const way = laneFor(s, 'gate'), of = page(s, [ISLES[0].x, 0, ISLES[0].z]), at = page(s, [way.x, way.size * 4, way.z]); assert.ok(Math.abs(at[1]) < 0.9 && (at[1] > of[1] || (of[1] - at[1]) * s.h / 2 >= 34), `${of} ${at}`); });
    for (const calm of [false, true]) it(`${name}: every event gives sound numbers for all of its time${calm ? ', without motion' : ''}`, () => { for (const id of Object.keys(LASTS)) { const at = createHappenings(0, calm); let most = 0; for (let t = 0; t < LASTS[id]; t += 0.5) { const p = at([one(id, t, id === 'fireworks' || id === 'show' ? '' : 'gate')], s); most = Math.max(most, p.n + p.fleet.length); for (let i = 0; i < p.n * MARK; i++) assert.ok(Number.isFinite(p.marks[i])); for (const b of p.fleet) assert.ok([b.x, b.y, b.z, b.yaw, b.size, b.roll].every(Number.isFinite)); assert.ok(p.dim > 0.3 && p.dim <= 1); } assert.ok(most > 0, id); } });
  }
  it('stays in its place while the camera moves', () => { const at = createHappenings(0, false), g = one('ship', 20), a = at([g], views[4][1]).fleet[0], b = at([g], views[6][1]).fleet[0]; assert.deepEqual([a.x, a.z], [b.x, b.z]); });
  it('shows a ship and stars only to those who look at that island, or at all of them', () => { for (const id of ['ship', 'meteor']) { const n = (s: Sight, island: string) => { const p = createHappenings(0, false)([one(id, 4.5, island)], s); return p.n + p.fleet.length; }; assert.equal(n(views[4][1], 'snow'), 0); assert.ok(n(views[4][1], 'gate') > 0); assert.ok(n(views[0][1], 'snow') > 0); } });
  it('has water for the octopus around every island', () => { for (const q of ISLES.filter((q) => q.id)) { const all = waters(q.id, []); assert.ok(all.length >= 8, `${q.id} ${all.length}`); for (const [x, z] of all) assert.ok(shoreAt(x, z) > 5); } });
  it('comes up at one place after the other', () => { assert.deepEqual([0, 1, 6.9, 7.1].map((t) => peek(t).turn), [0, 0, 0, 1]); assert.equal(peek(3).out, 1); assert.equal(peek(6.7).out, 0); });
  it('has a last octopus in both shows', () => { for (const kind of ['phone', 'wide'] as const) assert.ok(SHOTS[kind].some((q) => q.start === 53 && q.size === 0.5 && q.shape === 'octopus')); });
});
