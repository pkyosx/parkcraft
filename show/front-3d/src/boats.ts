// The shape of a boat and the way across a pier to a seat in it.
import {PIERS} from './layout';
import {mix} from './math';
import type {V3} from './math';
import {floorAt, measure} from './nav';
import {Mesh} from './mesh';
import type {Route} from './nav';
import {buildBoat} from './scene-art';

export const BOAT = 1.2, HULLS = 3;
/** The sail is raised, so that passengers fit under it. */
export const boatMeshes = () => [['#ff7d61', '#fff4dc'], ['#6d4590', '#ffe3a8'], ['#4fb9a8', '#ffffff']].map(([hull, sail]) => { const m = buildBoat(hull, sail); for (let i = 0; i < m.n; i++) if (m.pos[i * 3 + 1] > 4.1) m.pos[i * 3 + 1] += 1.8; return m; });
/** Foam behind a boat at full speed. */
export const wakeMesh = () => { const m = new Mesh(), c: V3 = [0.86, 0.96, 1]; m.mat = 0.12; for (const s of [-1, 1]) for (let i = 0; i < 9; i++) { const a = 5 - i * 3.4, w = 1.3 + i * 0.85, r = 0.62 * (1 - i / 9); m.quad([a, 0, s * w], [a - 2.6, 0, s * (w + 0.65)], [a - 2.6, 0, s * (w + 0.65 + r)], [a, 0, s * (w + r)], c); if (i < 7) m.quad([-7.5 - i * 2.6, 0, s * 0.35 * (1 - i / 8) + 0.5 * Math.sin(i * 2.1 + s)], [-9.2 - i * 2.6, 0, 0.5 * Math.sin(i * 2.1 + s)], [-9.2 - i * 2.6, 0, 0.5 * Math.sin(i * 2.1 + s) + r], [-7.5 - i * 2.6, 0, 0.5 * Math.sin(i * 2.1 + s) + r], c); } return m; };
export type Afloat = {id: string; x: number; y: number; z: number; yaw: number; size: number; hull: number; roll: number; /** 0 at rest, 1 at full speed. */ speed: number};

/** Forward and to the side, in the units of the boat; under the sail, clear of the mast. */
const SEATS: [number, number][] = [[4.3, 0], [1.9, -1.15], [1.9, 1.15], [-0.7, -1.25], [-0.7, 1.25], [-5.5, 0]];
const LOW = 1.45;
export const seatAt = (b: {x: number; y: number; z: number; yaw: number}, n: number): {x: number; y: number; z: number} => { const [f, s] = SEATS[n % SEATS.length], a = f * BOAT, c = s * BOAT, S = Math.sin(b.yaw), C = Math.cos(b.yaw); return {x: b.x + S * a + C * c, y: b.y + LOW, z: b.z + C * a - S * c}; };

/** From a place on the pier along its middle to the edge beside the boat; the leap aboard is not part of it. */
export const gangway = (pier: number, side: number, from: [number, number]): Route => { const p = PIERS[pier], x = p.x + (side ? 10 : -10); return measure([from, [p.x, Math.max(from[1], p.z1 - 1)], [x, p.z1 + p.deep - 1.4]]); };
export const LEAP = 900;
export const leap = (a: V3, b: V3, t: number): V3 => [mix(a[0], b[0], t), mix(a[1], b[1], t) + Math.sin(Math.PI * t) * 1.8, mix(a[2], b[2], t)];
export const pierFloor = (x: number, z: number) => floorAt(x, z) + 0.05;
