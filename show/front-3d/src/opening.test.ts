import assert from 'node:assert/strict';
import {describe, it} from 'node:test';
import {LAND, QUICK, SOON, overview, south, square, tourAt, viewFrom} from './ring.ts';
import {floorAt} from './nav.ts';

const TAN = Math.tan((42 * Math.PI) / 360);
describe('the opening', () => {
  for (const [w, h] of [[1280, 720], [390, 664], [664, 390]]) it(`${w}x${h}: begins with all islands and ends on the square, always closer`, () => {
    const to = square(w, h), from = overview(w, h, TAN, south(to.yaw)), at = (t: number) => tourAt(t, from, to, SOON, QUICK); assert.deepEqual(at(0), {...from}); assert.equal(at(SOON + QUICK), null); const near = at(SOON + QUICK - 0.001)!; for (const k of ['x', 'z', 'yaw', 'pitch', 'dist'] as const) assert.ok(Math.abs(near[k] - to[k]) < 0.05);
    let was = Infinity; for (let t = SOON; t < SOON + QUICK; t += 0.05) { const {dist} = at(t)!; assert.ok(dist <= was); was = dist; }
  });
  it('does not turn around on the way', () => { for (const [w, h] of [[1280, 720], [390, 664], [664, 390]]) { const to = square(w, h); assert.ok(Math.abs(overview(w, h, TAN, south(to.yaw)).yaw - to.yaw) < 0.3); } });
  it('sees as much from the north as from the south', () => { for (const [w, h] of [[1280, 720], [390, 664], [664, 390]]) { const a = overview(w, h, TAN), b = overview(w, h, TAN, true); assert.equal(b.yaw, Math.PI); assert.ok(b.dist < a.dist * 1.35 && a.dist < b.dist * 1.35, `${a.dist} ${b.dist}`); } });
  it('ends over the heads of those who stand there, on land', () => { for (const [w, h] of [[1280, 720], [390, 664]]) { const q = square(w, h), x = q.x + Math.sin(q.yaw) * Math.cos(q.pitch) * q.dist, z = q.z + Math.cos(q.yaw) * Math.cos(q.pitch) * q.dist, y = floorAt(q.x, q.z) + 2.5 + Math.sin(q.pitch) * q.dist; assert.ok(floorAt(x, z) > 0); assert.ok(y > floorAt(x, z) + 5.8 && y < floorAt(x, z) + 9, `${y - floorAt(x, z)}`); } });
});
describe('viewFrom', () => {
  it('gives back what was kept', () => { const q = {x: 12.5, z: -40, yaw: 1, pitch: 0.5, dist: 90}; assert.deepEqual(viewFrom(JSON.stringify(q), 2000), q); });
  it('keeps the camera over the park', () => { const q = viewFrom(JSON.stringify({x: 1e9, z: -1e9, yaw: 0, pitch: 9, dist: 1e9}), 2000)!; assert.deepEqual([q.x, q.z, q.pitch, q.dist], [LAND.east, LAND.north, 1.35, 2000]); });
  it('begins anew with anything else', () => { for (const words of [null, '', 'null', '7', '{"x":1}', '{"x":"1","z":0,"yaw":0,"pitch":0,"dist":9}', '{']) assert.equal(viewFrom(words, 2000), null); });
});
