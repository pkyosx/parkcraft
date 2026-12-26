// The camera while somebody is followed. It stands still as long as he is in the middle of the picture. Once he walks out of there it goes after him, brings him back to the middle and stands still again. It never turns by itself.
import {clamp} from './math';

type Spot = {x: number; z: number};
export type Stay = {/** On its way to him. */ going: boolean; vx: number; vz: number; /** Where he was a frame ago. */ was: Spot | null};
export const stay = (): Stay => ({going: false, vx: 0, vz: 0, was: null});

/** How far he may go to the sides, and towards the camera or away from it, in units of the park. `tan` is that of half the angle the picture shows from top to bottom. */
export const roomOf = (dist: number, pitch: number, tan: number, shape: number): [number, number] => { const high = dist * tan; return [Math.min(high * shape * 0.42, high * 0.62), Math.min((high * 0.34) / Math.max(0.3, Math.sin(pitch)), dist * 0.24)]; };

/** Where he stands on an upright phone, when `top` and `bottom` pixels are covered: how far below the middle of the picture, and how far he may go towards the camera or away from it, both in units of the park. `high` is the height in pixels. His name is above him, and goes first when there is no room for all of him. */
export const frameOf = (dist: number, pitch: number, tan: number, high: number, top: number, bottom: number): [number, number] => {
  const unit = high / (2 * dist * tan), up = 3.2 * unit + 34, spare = (high - top - bottom - up - 2.6 * unit) / 2;
  return [clamp(top + up + Math.max(0, spare) - high / 2, -0.2 * high, 0.25 * high) / unit / Math.max(0.3, Math.cos(pitch)), Math.max(2.5, spare / unit / Math.max(0.3, Math.sin(pitch)))];
};

/** Further than this from one frame to the next he did not walk or sail. */
const JUMP = 14;
/** How fast the camera goes after him; it starts and stops softly. */
const PULL = 3;
/** Moves `want`. True when he is somewhere else all of a sudden, and the camera has to fly there. */
export const keep = (s: Stay, want: Spot & {yaw: number}, him: Spot, room: [number, number], aboard: boolean, dt: number): boolean => {
  const {was} = s, mx = was ? him.x - was.x : 0, mz = was ? him.z - was.z : 0; s.was = {x: him.x, z: him.z};
  if (Math.hypot(mx, mz) > JUMP) { Object.assign(s, {going: false, vx: 0, vz: 0}); return true; }
  // A boat takes the camera along.
  if (aboard) { want.x += mx; want.z += mz; }
  const dx = want.x - him.x, dz = want.z - him.z, sin = Math.sin(want.yaw), cos = Math.cos(want.yaw), far = Math.hypot((dx * cos - dz * sin) / room[0], (dx * sin + dz * cos) / room[1]);
  if (!s.going && far <= 1) return false;
  s.going = true; const e = Math.exp(-PULL * dt), tx = (s.vx + PULL * dx) * dt, tz = (s.vz + PULL * dz) * dt;
  want.x = him.x + (dx + tx) * e; want.z = him.z + (dz + tz) * e; s.vx = (s.vx - PULL * tx) * e; s.vz = (s.vz - PULL * tz) * e;
  if (far < 0.12 && Math.hypot(s.vx, s.vz) < 0.4) Object.assign(s, {going: false, vx: 0, vz: 0});
  return false;
};
/** Seconds for the way there. */
export const wayTo = (from: Spot, to: Spot) => clamp(Math.hypot(to.x - from.x, to.z - from.z) / 70, 0, 2.6);
