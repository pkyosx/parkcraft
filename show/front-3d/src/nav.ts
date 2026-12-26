// Where one can walk or sail, read from the 3D scene itself: whatever stands between knee and head height is in the way.
import {CELLS, ISLES, PATHS, PIERS, RINK, heightAt} from './layout';
import type {Scene} from './scene';
import {clamp, smooth} from './math';
import {LAND} from './ring';
/** Sea around the ring that is still on the maps, wide enough for boats. */
const ROOM = 56, low = (v: number) => Math.floor((v - ROOM) / 8) * 8;
export const WEST = low(LAND.west), NORTH = low(LAND.north), W1 = Math.ceil((LAND.east + ROOM - WEST) / 8) * 8, H1 = Math.ceil((LAND.south + ROOM - NORTH) / 8) * 8;
const S = 2, W = W1 / S, H = H1 / S, C = 8, CW = W1 / C, CH = H1 / C;
export type Route = {pts: [number, number][]; at: number[]; length: number};
export const measure = (pts: [number, number][]): Route => { const at = [0]; for (let i = 1; i < pts.length; i++) at.push(at[i - 1] + Math.hypot(pts[i][0] - pts[i - 1][0], pts[i][1] - pts[i - 1][1])); return {pts, at, length: at[at.length - 1]}; };
export const along = (r: Route, d: number): {x: number; z: number; dx: number; dz: number} => { d = clamp(d, 0, r.length); let i = 1; while (i < r.at.length - 1 && r.at[i] < d) i++; if (r.pts.length < 2) return {x: r.pts[0][0], z: r.pts[0][1], dx: 0, dz: 1}; const [a, b] = [r.pts[i - 1], r.pts[i]], l = r.at[i] - r.at[i - 1] || 1e-6, t = (d - r.at[i - 1]) / l; return {x: a[0] + (b[0] - a[0]) * t, z: a[1] + (b[1] - a[1]) * t, dx: (b[0] - a[0]) / l, dz: (b[1] - a[1]) / l}; };
const isleAt = (x: number, z: number) => { let best = -1, far = 1.25; for (let i = 0; i < ISLES.length; i++) { const q = ISLES[i], dx = (x - q.x) / q.rx, dz = (z - q.z) / q.rz; if (dx >= far || -dx >= far || dz >= far || -dz >= far) continue; const d = Math.hypot(dx, dz); if (d < far) { far = d; best = i; } } return best; };
export const shoreAt = (x: number, z: number) => { let d = 1e9; for (const q of ISLES) { const far = Math.hypot(x - q.x, z - q.z) - Math.max(q.rx, q.rz) * 1.2; if (far > 60 && far > d) continue; d = Math.min(d, (heightAt(q, x, z).rho - 1) * Math.min(q.rx, q.rz)); } return d; };
const onPier = (x: number, z: number) => PIERS.find((p) => Math.abs(x - p.x) < (Math.abs(z - p.z1) <= p.deep ? p.half : p.stem) && z > p.z0 && z < p.z1 + p.deep);
/** Height of what one stands on. */
export const floorAt = (x: number, z: number) => { const p = onPier(x, z), i = isleAt(x, z), h = i < 0 ? -9 : heightAt(ISLES[i], x, z).h; if (p) return Math.max(p.y, h); if (Math.hypot(x - RINK.x, z - RINK.z) < RINK.r) return RINK.y; return h; };

const G = new Float32Array(W * H), PREV = new Int32Array(W * H), DONE = new Uint8Array(W * H);
const search = (w: number, h: number, cost: (i: number) => number, from: number, to: number): number[] | null => {
  const g = G.fill(1e9), prev = PREV.fill(-1), done = DONE.fill(0), heap: number[] = [], fs: number[] = [], tx = to % w, ty = (to / w) | 0;
  const push = (i: number, f: number) => { let k = heap.length; heap.push(i); fs.push(f); while (k) { const p = (k - 1) >> 1; if (fs[p] <= fs[k]) break; [heap[p], heap[k]] = [heap[k], heap[p]]; [fs[p], fs[k]] = [fs[k], fs[p]]; k = p; } };
  const pop = () => { const top = heap[0], i = heap.pop()!, f = fs.pop()!; if (heap.length) { heap[0] = i; fs[0] = f; let k = 0; for (;;) { let c = k * 2 + 1; if (c >= heap.length) break; if (c + 1 < heap.length && fs[c + 1] < fs[c]) c++; if (fs[c] >= fs[k]) break; [heap[c], heap[k]] = [heap[k], heap[c]]; [fs[c], fs[k]] = [fs[k], fs[c]]; k = c; } } return top; };
  const guess = (i: number) => { const dx = Math.abs((i % w) - tx), dy = Math.abs(((i / w) | 0) - ty); return Math.max(dx, dy) + 0.414 * Math.min(dx, dy); };
  g[from] = 0; push(from, guess(from));
  while (heap.length) { const i = pop(); if (i === to) { const out = [i]; let k = i; while (prev[k] >= 0) out.push((k = prev[k])); return out.reverse(); } if (done[i]) continue; done[i] = 1; const x = i % w, y = (i / w) | 0;
    for (let dy = -1; dy <= 1; dy++) for (let dx = -1; dx <= 1; dx++) { if (!dx && !dy) continue; const a = x + dx, b = y + dy; if (a < 0 || b < 0 || a >= w || b >= h) continue; const j = b * w + a, c = cost(j); if (!c || done[j]) continue; if (dx && dy && (!cost(y * w + a) || !cost(b * w + x))) continue; const n = g[i] + c * (dx && dy ? 1.414 : 1); if (n < g[j]) { g[j] = n; prev[j] = i; push(j, n + guess(j)); } } }
  return null;
};
const round = (pts: [number, number][], times: number): [number, number][] => { for (let n = 0; n < times; n++) { const out: [number, number][] = [pts[0]]; for (let i = 0; i + 1 < pts.length; i++) { const [a, b] = [pts[i], pts[i + 1]]; if (i) out.push([a[0] * 0.75 + b[0] * 0.25, a[1] * 0.75 + b[1] * 0.25]); if (i + 2 < pts.length) out.push([a[0] * 0.25 + b[0] * 0.75, a[1] * 0.25 + b[1] * 0.75]); } out.push(pts[pts.length - 1]); pts = out; } return pts; };

export const buildNav = (scene: Scene) => {
  /** One texel per unit: distance to the edge of a path, shade at the foot of things. */
  const paint = new Uint8Array(W1 * H1 * 4), solid = new Uint8Array(W1 * H1), top = new Float32Array(W * H).fill(-9), edge = new Float32Array(W1 * H1).fill(-9);
  const each = (x0: number, x1: number, z0: number, z1: number, f: (i: number, x: number, z: number) => void) => { for (let b = Math.max(0, Math.floor(z0 - NORTH)); b < Math.min(H1, z1 - NORTH); b++) for (let a = Math.max(0, Math.floor(x0 - WEST)); a < Math.min(W1, x1 - WEST); a++) f(b * W1 + a, WEST + a + 0.5, NORTH + b + 0.5); };
  for (const p of PATHS) for (let i = 0; i + 1 < p.pts.length; i++) { const [ax, az] = p.pts[i], [bx, bz] = p.pts[i + 1], dx = bx - ax, dz = bz - az, m = p.half + 9; each(Math.min(ax, bx) - m, Math.max(ax, bx) + m, Math.min(az, bz) - m, Math.max(az, bz) + m, (k, x, z) => { const t = clamp(((x - ax) * dx + (z - az) * dz) / (dx * dx + dz * dz || 1)), e = p.half - Math.hypot(x - ax - dx * t, z - az - dz * t); if (e > edge[k]) edge[k] = e; }); }
  const {m, ghosts} = scene, P = m.pos, I = m.idx; let gi = 0;
  const floor = new Float32Array(W1 * H1).fill(-99), floorOf = (a: number, b: number) => { const k = b * W1 + a; if (floor[k] === -99) floor[k] = floorAt(WEST + a + 0.5, NORTH + b + 0.5); return floor[k]; };
  const long = (p: number, q: number) => Math.abs(P[p] - P[q]) + Math.abs(P[p + 1] - P[q + 1]) + Math.abs(P[p + 2] - P[q + 2]), steps = (d: number) => Math.min(120, Math.max(1, Math.ceil(d / 0.9)));
  for (let t = 0; t < m.ni; t += 3) { while (gi < ghosts.length && t >= ghosts[gi][1]) gi++; const free = gi < ghosts.length && t >= ghosts[gi][0], i0 = I[t] * 3, i1 = I[t + 1] * 3, i2 = I[t + 2] * 3;
    // Starts at the corner opposite the longest side.
    const s0 = long(i1, i2), s1 = long(i2, i0), s2 = long(i0, i1), o = s0 >= s1 && s0 >= s2 ? 0 : s1 >= s2 ? 1 : 2, a = o === 0 ? i0 : o === 1 ? i1 : i2, b = o === 0 ? i1 : o === 1 ? i2 : i0, c = o === 0 ? i2 : o === 1 ? i0 : i1, nu = steps(long(a, b)), nv = steps(long(a, c));
    for (let i = 0; i <= nu; i++) for (let j = 0, most = Math.ceil((1 - i / nu) * nv); j <= most; j++) { const u = i / nu, v = Math.min(j / nv, 1 - u), w = 1 - u - v, x = P[a] * w + P[b] * u + P[c] * v - WEST, y = P[a + 1] * w + P[b + 1] * u + P[c + 1] * v, z = P[a + 2] * w + P[b + 2] * u + P[c + 2] * v - NORTH; if (x < 0 || z < 0 || x >= W1 || z >= H1) continue; const k = ((z / S) | 0) * W + ((x / S) | 0); if (y > top[k]) top[k] = y; if (free || y > 26) continue; const h = floorOf(x | 0, z | 0); if (y > h + 0.4 && y < h + 4.4) solid[(z | 0) * W1 + (x | 0)] = 1; } }
  for (const [x, z, r] of [[ISLES[6].x - 12, ISLES[6].z - 21, 12.5], [RINK.x, RINK.z, RINK.r]] as const) each(x - r, x + r, z - r, z + r, (k, a, b) => { if (Math.hypot(a - x, b - z) < r) solid[k] = 2; });
  /** 0 closed, 1 path, 2 off the path. */
  const walk = new Uint8Array(W * H);
  for (let b = 1; b < H - 1; b++) for (let a = 1; a < W - 1; a++) { const x = WEST + (a + 0.5) * S, z = NORTH + (b + 0.5) * S, pier = onPier(x, z); let ok = !!pier; if (!pier) { const i = isleAt(x, z); if (i < 0 || !ISLES[i].open) continue; ok = heightAt(ISLES[i], x, z).h > 1.05; } else ok = z > pier.z0 + 2 ? !!onPier(x - 0.9, z) && !!onPier(x + 0.9, z) : true; if (!ok) continue;
    for (let j = -2; j < 2 && ok; j++) for (let i = -2; i < 2; i++) if (Math.hypot(i + 0.5, j + 0.5) < 1.7 && solid[(b * S + 1 + j) * W1 + a * S + 1 + i]) { ok = false; break; }
    if (ok) walk[b * W + a] = pier || edge[(b * S + 1) * W1 + a * S + 1] > 0.3 || Math.hypot(x, z - 31) < 17 ? 1 : 2; }
  // Only what can be reached from a pier counts.
  { const seen = new Uint8Array(W * H), todo: number[] = []; for (const p of PIERS) { const k = Math.floor((p.z1 - NORTH) / S) * W + Math.floor((p.x - WEST) / S); if (walk[k]) { seen[k] = 1; todo.push(k); } } while (todo.length) { const k = todo.pop()!; for (const d of [-1, 1, -W, W]) if (walk[k + d] && !seen[k + d]) { seen[k + d] = 1; todo.push(k + d); } } for (let i = 0; i < walk.length; i++) if (!seen[i]) walk[i] = 0; }
  // Soft shade at the foot of everything that stands on the ground
  { let a = new Float32Array(W1 * H1); for (let i = 0; i < a.length; i++) a[i] = solid[i] === 1 ? 1 : 0; const R = 2; for (let pass = 0; pass < 2; pass++) { for (const [d, n, o] of [[1, H1, W1], [W1, W1, 1]] as const) { const q = new Float32Array(W1 * H1), len = d === 1 ? W1 : H1; for (let l = 0; l < n; l++) { let sum = 0; const s = l * o; for (let i = -R; i < len; i++) { if (i + R < len) sum += a[s + (i + R) * d]; if (i - R - 1 >= 0) sum -= a[s + (i - R - 1) * d]; if (i >= 0) q[s + i * d] = sum / (2 * R + 1); } } a = q; } } for (let i = 0; i < a.length; i++) { paint[i * 4] = clamp(128 + edge[i] * 14, 0, 255); paint[i * 4 + 1] = 255 - 255 * smooth(0, 1, a[i]) * 0.6; paint[i * 4 + 3] = 255; } }
  const sq = (x: number, z: number) => clamp(Math.floor((z - NORTH) / S), 0, H - 1) * W + clamp(Math.floor((x - WEST) / S), 0, W - 1), mid = (k: number): [number, number] => [WEST + ((k % W) + 0.5) * S, NORTH + (((k / W) | 0) + 0.5) * S];
  const free = (x: number, z: number): number => { const k = sq(x, z); if (walk[k]) return k; const a = k % W, b = (k / W) | 0; for (let r = 1; r < 14; r++) { let best = -1, far = 1e9; for (let j = -r; j <= r; j++) for (let i = -r; i <= r; i++) { if (Math.max(Math.abs(i), Math.abs(j)) !== r) continue; const n = (b + j) * W + a + i; if (!walk[n]) continue; const [px, pz] = mid(n), d = Math.hypot(px - x, pz - z); if (d < far) { far = d; best = n; } } if (best >= 0) return best; } return k; };
  const lineCost = (a: number, b: number) => { const [ax, az] = mid(a), [bx, bz] = mid(b), d = Math.hypot(bx - ax, bz - az), n = Math.ceil(d); let sum = 0; for (let i = 0; i <= n; i++) { const x = ax + ((bx - ax) * i) / n, z = az + ((bz - az) * i) / n, c = walk[sq(x, z)]; if (!c || !walk[sq(x + 0.7, z)] || !walk[sq(x - 0.7, z)] || !walk[sq(x, z + 0.7)] || !walk[sq(x, z - 0.7)]) return 1e9; sum += c; } return (sum / (n + 1)) * d; };
  const memo = new Map<string, Route>();
  /** A walk that stays on land, keeps to the paths where it can and goes round everything. */
  const path = (ax: number, az: number, bx: number, bz: number): Route | null => { const from = free(ax, az), to = free(bx, bz), id = `${from},${to},${bx | 0},${bz | 0}`, known = memo.get(id); if (known && Math.hypot(known.pts[0][0] - ax, known.pts[0][1] - az) < 0.3) return known;
    const cells = search(W, H, (i) => walk[i], from, to); if (!cells) return null; const sum = [0]; for (let i = 1; i < cells.length; i++) { const [a, b] = [mid(cells[i - 1]), mid(cells[i])]; sum.push(sum[i - 1] + (Math.hypot(b[0] - a[0], b[1] - a[1]) * (walk[cells[i]] + walk[cells[i - 1]])) / 2); }
    const keep = [0]; for (let i = 0; i < cells.length - 1; ) { let j = Math.min(cells.length - 1, i + 26); while (j > i + 1 && lineCost(cells[i], cells[j]) > (sum[j] - sum[i]) * 1.04 + 0.2) j--; keep.push(j); i = j; }
    const inner = keep.map((i) => mid(cells[i])); if (inner.length > 1 && Math.hypot(inner[0][0] - ax, inner[0][1] - az) < 2) inner.shift(); if (inner.length > 1 && Math.hypot(inner[inner.length - 1][0] - bx, inner[inner.length - 1][1] - bz) < 2) inner.pop();
    const route = measure(round([[ax, az], ...inner, [bx, bz]], 2)); if (memo.size > 3000) memo.clear(); memo.set(id, route); return route; };
  // ---- at sea
  const sea = new Uint8Array(CW * CH); for (let b = 0; b < CH; b++) for (let a = 0; a < CW; a++) { const x = WEST + (a + 0.5) * C, z = NORTH + (b + 0.5) * C, d = shoreAt(x, z); sea[b * CW + a] = d < 17 || PIERS.some((p) => Math.abs(x - p.x) < p.half + 13 && z > p.z0 - 4 && z < p.z1 + 13) ? 0 : d < 30 ? 2 : 1; }
  const cs = (x: number, z: number) => clamp(Math.floor((z - NORTH) / C), 0, CH - 1) * CW + clamp(Math.floor((x - WEST) / C), 0, CW - 1);
  /** Where a boat lies: side 0 to the west, 1 to the east, along the outer edge of the pier. */
  const berth = (pier: number, side: number): [number, number] => { const p = PIERS[pier]; return [p.x + (side ? 11.5 : -11.5), p.z1 + p.deep + 4.3]; };
  /** Whether a boat can go straight from a to b. */
  const open = (a: [number, number], b: [number, number]) => { const n = Math.ceil(Math.hypot(b[0] - a[0], b[1] - a[1]) / 4); for (let i = 0; i <= n; i++) if (!sea[cs(a[0] + ((b[0] - a[0]) * i) / n, a[1] + ((b[1] - a[1]) * i) / n)]) return false; return true; };
  /** From one berth to another. Each time the boat first goes clear of the pier, to the side da or db (1 east, -1 west). */
  const sailTo = ([ax, az]: [number, number], da: number, [bx, bz]: [number, number], db: number): Route => {
    const wet = (x: number, z: number): [number, number] => { for (let r = 0; r < 12; r++) for (let i = 0; i < 16; i++) { const p: [number, number] = [x + Math.sin(i * 0.3927) * r * 6, z + Math.cos(i * 0.3927) * r * 6]; if (sea[cs(...p)]) return p; } return [x, z]; };
    const A = wet(ax + da * 30, az + 14), B = wet(bx + db * 30, bz + 14), found = search(CW, CH, (i) => sea[i], cs(...A), cs(...B)); if (!found) throw new Error('no way by sea');
    const all = [A, ...found.slice(1, -1).map((k): [number, number] => [WEST + ((k % CW) + 0.5) * C, NORTH + (((k / CW) | 0) + 0.5) * C]), B], turns = [A];
    for (let i = 0; i < all.length - 1; ) { let j = all.length - 1; while (j > i + 1 && !open(all[i], all[j])) j--; turns.push(all[j]); i = j; }
    // Corners are cut only near the turn, where the water is known to be open.
    const pts = turns.flatMap((p, i): [number, number][] => { if (!i || i === turns.length - 1) return [p]; const to = (q: [number, number]): [number, number] => { const l = Math.hypot(q[0] - p[0], q[1] - p[1]) || 1, d = Math.min(14, l / 2.5); return [p[0] + ((q[0] - p[0]) * d) / l, p[1] + ((q[1] - p[1]) * d) / l]; }; return [to(turns[i - 1]), to(turns[i + 1])]; });
    return measure(round([[ax, az], [ax + da * 12, az + 1], ...pts, [bx + db * 12, bz + 1], [bx, bz]], 3));
  };
  const sail = (a: number, sa: number, b: number, sb: number): Route => sailTo(berth(a, sa), sa ? 1 : -1, berth(b, sb), sb ? 1 : -1);
  const topAt = (x: number, z: number) => { const a = Math.floor((x - WEST) / S), b = Math.floor((z - NORTH) / S); return a < 0 || b < 0 || a >= W || b >= H ? -9 : top[b * W + a]; };
  return {paint, path, sail, sailTo, berth, topAt, snap: (x: number, z: number): [number, number] => (walk[sq(x, z)] ? [x, z] : mid(free(x, z))), clear: (x: number, z: number) => walk[sq(x, z)] > 0, onLand: (x: number, z: number) => floorAt(x, z) > 0.9};
};
export type Nav = ReturnType<typeof buildNav>;
export {CELLS};
