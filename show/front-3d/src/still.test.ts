import assert from 'node:assert/strict';
import {describe, it} from 'node:test';
import {frameOf, keep, roomOf, stay} from './still.ts';

type Spot = {x: number; z: number};
const TAN = Math.tan((42 * Math.PI) / 360), PHONE = roomOf(30, 0.42, TAN, 390 / 664), WIDE = roomOf(24, 0.42, TAN, 16 / 9);
const film = (path: (t: number) => Spot, until: number, {dt = 1 / 60, room = PHONE, aboard = false, yaw = 0.7} = {}) => { const s = stay(), want = {...path(0), yaw, pitch: 0.42, dist: 30}, list = [{...want}], flew: number[] = []; for (let t = dt; t <= until; t += dt) { if (keep(s, want, path(t), room, aboard, dt)) flew.push(t); list.push({...want}); } return {list, flew}; };

describe('keep', () => {
  it('stands still while somebody steps to and fro', () => { for (const room of [PHONE, WIDE]) for (const at of film((t) => ({x: 1.8 * Math.sin(t), z: 1.8 * Math.sin(t * 1.7)}), 60, {room}).list) assert.deepEqual([at.x, at.z], [0, 0]); });
  it('never turns, tilts or changes the distance', () => { for (const at of film((t) => ({x: 5 * t, z: 9 * Math.sin(t / 3)}), 60).list) assert.deepEqual([at.yaw, at.pitch, at.dist], [0.7, 0.42, 30]); });
  it('goes after somebody who walks away, softly, and stands still again beside him', () => { for (const dt of [1 / 60, 1 / 10]) { const {list} = film((t) => ({x: Math.min(35, 5 * t), z: 0}), 20, {dt}), steps = list.slice(1).map((at, n) => (at.x - list[n].x) / dt); assert.ok(steps.every((v) => v > -0.5 && v < 12)); assert.ok(steps.slice(1).every((v, n) => Math.abs(v - steps[n]) < 60 * dt)); assert.ok(Math.abs(list.at(-1)!.x - 35) < 1); assert.equal(list.at(-1)!.x, list.at(-Math.round(5 / dt))!.x); } });
  it('goes along with a boat without moving on the screen', () => { const path = (t: number) => ({x: 12 * t, z: 20 * Math.sin(t / 5)}); film(path, 20, {aboard: true}).list.forEach((at, n) => { const him = path(n / 60); assert.ok(!n || Math.hypot(at.x - him.x, at.z - him.z) < 0.25); }); });
  it('tells when somebody is on another island all of a sudden', () => assert.equal(film((t) => ({x: t < 5 ? 0 : 200, z: 0}), 10).flew.length, 1));
});

describe('frameOf', () => {
  const PIXELS = 664, unit = PIXELS / (2 * 30 * TAN);
  const seen = (top: number, bottom: number) => { const [low, room] = frameOf(30, 0.42, TAN, PIXELS, top, bottom), y = PIXELS / 2 + low * Math.cos(0.42) * unit; return {name: y - 3.2 * unit - 34, feet: y + 2.6 * unit, reach: room * Math.sin(0.42) * unit}; };
  it('keeps the name and the feet free, also at the ends of the way he may go', () => { for (const [top, bottom] of [[160, 131], [232, 131], [120, 60]]) { const s = seen(top, bottom); if (s.reach > 2.6 * Math.sin(0.42) * unit) { assert.ok(s.name - s.reach >= top - 1); assert.ok(s.feet + s.reach <= PIXELS - bottom + 1); } else assert.ok(s.name >= top - 1); } });
  it('keeps the name free when there is no room for all of him', () => assert.ok(seen(290, 200).name >= 289));
  it('is the middle when as much is covered above as he needs less below', () => { const s = seen(0, 0); assert.ok(Math.abs((s.name + s.feet) / 2 - PIXELS / 2) < 1); });
});
