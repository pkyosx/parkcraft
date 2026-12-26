// Turns the residents of a snapshot into poses. Knows nothing about how the snapshot was made, so real data can take the place of the simulation.
import {cellOf, placeAt, pointOf, spotAt} from './grid';
import type {Resident, Snapshot, Tile, Walk} from './grid';
import {PATHS} from './layout';
import {clamp, damp, dampAngle, hash, lin, turn} from './math';
import type {V3} from './math';
import {along, floorAt} from './nav';
import type {Nav, Route} from './nav';
import {K} from './scene-art';
import {SMALL, dressOf} from './dress';
import type {Dress, LookParts} from './dress';
import {DARK, FLOATS, HELD, PUT_ON, WORN, lookOf} from './people';

/** Where one stands before sitting down on the seat of this tile; the tile itself when it has no seat. */
export const footOf = (nav: Nav, t: Tile): [number, number] => {
  const s = spotAt(t);
  if (!s || s.kind !== 'sit') return pointOf(t, nav.snap);
  // A bench is left to the front, a stool at a table to the side or the back.
  for (const far of [2.4, 3.2, 4]) for (const turned of [0, 1.57, -1.57, 3.14]) {
    const x = s.x + Math.sin(s.yaw + turned) * far, z = s.z + Math.cos(s.yaw + turned) * far;
    if (nav.clear(x, z)) return [x, z];
  }
  return nav.snap(s.x, s.z);
};
export const routeOf = (nav: Nav, w: Pick<Walk, 'path'>): Route | null => { const a = footOf(nav, w.path[0]), b = footOf(nav, w.path[w.path.length - 1]); return nav.path(a[0], a[1], b[0], b[1]); };

const planked = (x: number, z: number) => PATHS.some((p) => p.wood && p.pts.some(([bx, bz], i) => { if (!i) return false; const [ax, az] = p.pts[i - 1], dx = bx - ax, dz = bz - az, t = clamp(((x - ax) * dx + (z - az) * dz) / (dx * dx + dz * dz)); return Math.hypot(x - ax - dx * t, z - az - dz * t) < p.half; }));
const FEET = 2.7, HAND = -1.35;
type Pose = {r: Resident; x: number; y: number; z: number; yaw: number; sit: number; go: number; phase: number; side: number; head: number; held: number; heldUntil: number; used: string | null; walk: Walk | null; route: Route | null; size: number; color: V3; worn: number; /** What it has chosen to look like, and what is drawn for that. */ look: LookParts | undefined; own: number[]; pieces: string[]; /** In the big pool, where the hat comes off. */ wet: boolean; seed: number; seen: number; near: boolean; /** Height of the last seat over the floor. */ base: number; /** The last ground under its feet, for a step over the edge of a pier. */ land: number; /** How far it is from the middle of its way over the pier. */ off: [number, number] | null};
/** The staff in the colours of the 2D page; every other post is green. */
const SUIT: Record<string, string> = {'': '#ff8ea4', police: '#3d8bf2'};
export type Group = {data: Float32Array; n: number};
export const createCrowd = (nav: Nav, limit: number) => {
  const poses = new Map<string, Pose>(), group = (): Group => ({data: new Float32Array(limit * FLOATS), n: 0});
  const groups = {robotNear: group(), robotFar: group(), octoNear: group(), octoFar: group()}, worn = Object.fromEntries(PUT_ON.map((name) => [name, {near: group(), far: group()}]));
  let tick = 0;
  const born = (r: Resident): Pose => { const h = hash(r.id), {color, worn} = lookOf(r.id); return {r, x: NaN, y: 0, z: 0, yaw: 0, sit: 0, go: 0, phase: 0, side: 0, head: 0, held: 0, heldUntil: 0, used: null, walk: null, route: null, size: 0.94 + (h % 13) / 100, color: r.role === 'staff' ? lin(SUIT[(r as {post?: string | null}).post ?? ''] ?? '#46bd70') : color, worn: r.role !== 'staff' ? worn : (r as {post?: string | null}).post === 'police' ? WORN.police : WORN.none, look: undefined, own: [], pieces: [], wet: false, seed: (h % 997) / 997, seen: 0, near: false, base: 0, land: 1, off: null}; };

  /** To the right of the way a, everyone on a line of their own, and on the side with the most room. */
  const sideOf = (p: Pose, a: {x: number; z: number; dx: number; dz: number}, b: {x: number; z: number}): number => {
    const lane = 0.3 + p.seed * 1.7, near = [...poses.values()].filter((q) => q !== p && Math.abs(q.x - a.x) < 9 && Math.abs(q.z - a.z) < 9).map((q) => { const ex = q.x - a.x, ez = q.z - a.z, same = (q.r.walk || q.r.ride?.afoot) && q.yaw && Math.cos(q.yaw - p.yaw) > 0.3; return {ahead: ex * a.dx + ez * a.dz, off: -ex * a.dz + ez * a.dx, weight: same ? 0.7 : 1}; });
    let want = 0, least = 1e9;
    for (const o of [lane, 0, 1, -1, 2, -2, 3, -3, 4]) {
      let cost = Math.abs(o - lane) * 0.25 + Math.abs(o - p.side) * 0.12;
      for (const q of near) if (q.ahead > -1.6 && q.ahead < 7) { const gap = Math.abs(q.off - o); if (gap < 2.7) cost += (2.7 - gap) * q.weight * (1 - Math.max(0, q.ahead) / 10) * 3; }
      if (cost >= least || !nav.clear(a.x - a.dz * o, a.z + a.dx * o) || !nav.clear(b.x - a.dz * o, b.z + a.dx * o)) continue;
      least = cost; want = o;
    }
    return want;
  };

  const move = (p: Pose, now: number, dt: number) => {
    const {r} = p, other = r.with.length ? poses.get(r.with[0]) : undefined, /** On the first frame the other one may have no position yet. */ mate = other && other.x === other.x ? other : undefined;
    if (r.ride) {
      const q = r.ride, far = Math.hypot(p.x - q.x, p.z - q.z), fresh = !(far < 14), sit = r.doing === 'sit' ? 1 : 0, dx = Math.sin(q.yaw), dz = Math.cos(q.yaw);
      if (fresh || sit) { p.off = [0, 0]; p.side = 0; } else if (!p.off) { p.off = [p.x - q.x, p.z - q.z]; p.side = 0; }
      const [ox, oz] = p.off!, k = fresh || sit ? 1 : 1 - Math.exp(-14 * dt); p.side = q.afoot ? sideOf(p, {x: q.x, z: q.z, dx, dz}, {x: q.x + dx * 1.5, z: q.z + dz * 1.5}) : 0; if (!sit) { const u = damp(ox, -dz * p.side, 4, dt) - ox, v = damp(oz, dx * p.side, 4, dt) - oz, part = Math.min(1, (5 * dt) / (Math.hypot(u, v) || 1)); p.off = [ox + u * part, oz + v * part]; }
      p.walk = null; p.x = fresh ? q.x : p.x - ox + (q.x - p.x + ox) * k + p.off![0]; p.z = fresh ? q.z : p.z - oz + (q.z - p.z + oz) * k + p.off![1]; p.y = fresh ? q.y : damp(p.y, q.y, 18, dt); p.yaw = fresh ? q.yaw : dampAngle(p.yaw, q.yaw, 8, dt);
      p.sit = fresh ? sit : damp(p.sit, sit, 7, dt); p.go = damp(p.go, sit ? 0 : 1, 10, dt); p.phase += sit ? 0 : 6 * dt * FEET; p.head = damp(p.head, sit ? Math.sin(now / 1900 + p.seed * 50) * 0.4 : 0, 4, dt); p.base = 0; return;
    }
    p.off = null; let x: number, z: number, yaw: number, head = 0, seat = 0;
    if (r.walk) {
      if (p.walk !== r.walk) { p.walk = r.walk; p.route = routeOf(nav, r.walk); }
      const end = r.walk.path[r.walk.path.length - 1], route = p.route;
      if (!route) [x, z, yaw] = [...footOf(nav, end), p.yaw];
      else {
        const d = clamp((now - r.walk.leave) / Math.max(1, r.walk.arrive - r.walk.leave)) * route.length, a = along(route, d), b = along(route, d + 1.5);
        const calm = clamp(Math.min(d, route.length - d) / 3), want = sideOf(p, a, b) * calm;
        p.side = damp(p.side, want, 4, dt);
        x = a.x - a.dz * p.side; z = a.z + a.dx * p.side; yaw = Math.atan2(b.x - a.x || a.dx, b.z - a.z || a.dz);
      }
    } else {
      p.walk = null; p.side = 0;
      const s = spotAt(r.at), place = placeAt(r.at), c = place ? cellOf(place) : undefined;
      [x, z] = pointOf(r.at, nav.snap);
      if (r.doing === 'sit' || r.doing === 'sleep') seat = 1;
      yaw = s ? s.yaw : c ? Math.atan2(c.look[0] - x, c.look[1] - z) : p.yaw;
      if (mate && !seat && r.doing === 'stand') yaw = Math.atan2(mate.x - x, mate.z - z);
      else if (mate) head = clamp(turn(Math.atan2(mate.x - x, mate.z - z) - p.yaw), -1.1, 1.1);
      if (!mate) head = Math.sin(now / 1900 + p.seed * 50) * 0.35 * Math.sin(now / 5300 + p.seed * 90);
    }
    const spot = seat ? spotAt(r.at) : null, first = !(Math.hypot(p.x - x, p.z - z) < 14);
    if (first) { p.x = x; p.z = z; p.yaw = yaw; p.sit = seat; }
    const ox = p.x, oz = p.z;
    let nx = damp(ox, x, r.walk ? 9 : 4, dt), nz = damp(oz, z, r.walk ? 9 : 4, dt);
    const far = Math.hypot(nx - ox, nz - oz), most = 5.5 * dt; if (far > most) { nx = ox + ((nx - ox) * most) / far; nz = oz + ((nz - oz) * most) / far; }
    p.x = nx; p.z = nz;
    const moved = Math.min(far, most);
    p.phase += moved * FEET; p.go = damp(p.go, clamp(moved / Math.max(dt, 1e-3) / 2.6), 10, dt);
    p.yaw = dampAngle(p.yaw, yaw, 7, dt); p.sit = damp(p.sit, seat, 5, dt); p.head = damp(p.head, head, 4, dt);
    if (seat) p.base = spot ? Math.max(0, (spot.h ?? 1.2) - 0.6) : -0.45;
    const under = floorAt(p.x, p.z); if (under > 0.5) p.land = under;
    const floor = p.land + (planked(p.x, p.z) ? 0.17 : 0) + p.base * p.sit;
    p.y = first ? floor : damp(p.y, floor, 14, dt);
    // The data does not say what is carried: whoever leaves the head of a queue has what the stall there hands out.
    if (r.doing === 'use') p.used = r.place;
    else if (p.used && !(r.walk && spotAt(r.walk.path[r.walk.path.length - 1])?.kind === 'queue')) { p.held = HELD[cellOf(p.used)?.serves ?? 'none']; p.heldUntil = now + 75e3; p.used = null; }
    if (p.held && now > p.heldUntil) p.held = 0;
  };

  const NAMES = Object.fromEntries(Object.entries(WORN).map(([name, id]) => [id, name]));
  /** Whoever has no look, such as a player of the park, has one colour from head to foot and what its number gives it. */
  const dressed = (p: Pose) => {
    const look = (p.r as {look?: LookParts}).look, wet = p.sit > 0.5 && p.r.place.endsWith('/bigpool'); if (p.own.length && look === p.look && wet === p.wet) return; p.look = look; p.wet = wet;
    const staff = p.r.role === 'staff', d: Dress | null = look && !staff ? dressOf(wet ? {...look, hat: 'none'} : look) : null, {color, worn} = lookOf(p.r.id), over = (c: V3) => c.map((v, i) => v / DARK[i]);
    if (d) { p.color = d.top; p.worn = 0; p.pieces = d.pieces; p.own = [...d.skin, ...d.hair, ...d.bottom, ...over(d.leg), ...d.hand, d.face]; return; }
    if (!staff) { p.color = color; p.worn = worn; } p.pieces = !staff && p.worn ? [`worn:${NAMES[p.worn]}`] : []; p.own = [...p.color, ...p.color, ...p.color, ...p.color, ...K.cream, 0];
  };
  const write = (p: Pose, g: Group, now: number, talking: boolean) => {
    const {r} = p, o = g.n++ * FLOATS, d = g.data, swing = Math.sin(p.phase) * p.go, octo = r.role === 'staff', leg = octo ? 0.28 : 0.72;
    const bob = Math.abs(Math.cos(p.phase)) * 7 * p.go + (talking ? Math.abs(Math.sin(now / 170)) * 4 : Math.sin(now / 700 + p.seed * 20) * 1.2);
    const fishing = r.doing === 'fish', held = fishing ? HELD.rod : p.held;
    let left = -swing * 0.65 - p.sit * 0.55, right = swing * 0.65 - p.sit * 0.55;
    if (talking) left = -1.05 + Math.sin(now / 210) * 0.4;
    if (held) right = HAND + Math.sin(now / 900 + p.seed * 9) * 0.05;
    const mood = talking ? 3 : r.asleep ? 2 : r.with.length || (p.held && !r.walk) ? 1 : 0;
    d.set([p.x, p.y, p.z, p.yaw, p.size, swing * leg - p.sit * 1.5, -swing * leg - p.sit * 1.5, bob * (1 - p.sit * 0.7), left, right, 0.07, 0.07, p.head, r.place.endsWith('/arch') && !r.walk && !mood ? -0.3 : talking ? Math.sin(now / 260) * 0.07 : 0.03, 0.05 * p.go * (1 - p.sit), mood + p.seed * 0.99, ...p.color, p.worn, 1, 0, 0, held, ...p.own], o);
    if (!octo) for (const name of p.pieces) if (p.near || !SMALL(name)) { const q = p.near ? worn[name].near : worn[name].far; q.data.set(d.subarray(o, o + FLOATS), q.n++ * FLOATS); }
  };

  return {
    poses, groups, worn,
    update(s: Snapshot, dt: number, eye: V3, reach = 75) {
      tick++;
      const speakers = new Set(s.speech.map((l) => l.by));
      for (const r of s.residents.slice(0, limit)) { let p = poses.get(r.id); if (!p) poses.set(r.id, (p = born(r))); p.r = r; p.seen = tick; dressed(p); }
      for (const [id, p] of poses) if (p.seen !== tick) poses.delete(id);
      for (const g of Object.values(groups)) g.n = 0; for (const g of Object.values(worn)) g.near.n = g.far.n = 0;
      for (const p of poses.values()) move(p, s.now, dt);
      for (const p of poses.values()) {
        const far = Math.hypot(p.x - eye[0], p.y + 2 - eye[1], p.z - eye[2]), octo = p.r.role === 'staff';
        p.near = far < reach * (p.near ? 1.06 : 1);
        write(p, octo ? (p.near ? groups.octoNear : groups.octoFar) : p.near ? groups.robotNear : groups.robotFar, s.now, speakers.has(p.r.id));
      }
    },
  };
};
export type Crowd = ReturnType<typeof createCrowd>;
