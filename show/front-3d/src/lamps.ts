// Light of the lamps on everything around them, worked out once: vL of the shaders. It only shows at dusk and at night.
import type {Halo, PLight} from './scene-art';
const CELL = 24;
export const lampLight = (lights: PLight[], n: number, at: (i: number, out: Float32Array) => void): Uint8Array => {
  const near = new Map<number, PLight[]>(), key = (x: number, z: number) => Math.floor(x / CELL) * 4096 + Math.floor(z / CELL), v = new Float32Array(6), out = new Uint8Array(n * 4);
  for (const l of lights) for (let x = l.p[0] - l.r; x < l.p[0] + l.r + CELL; x += CELL) for (let z = l.p[2] - l.r; z < l.p[2] + l.r + CELL; z += CELL) { const k = key(x, z), list = near.get(k); if (!list) near.set(k, [l]); else if (!list.includes(l)) list.push(l); }
  for (let i = 0; i < n; i++) {
    at(i, v); let r = 0, g = 0, b = 0;
    for (const l of near.get(key(v[0], v[2])) ?? []) { const x = l.p[0] - v[0], y = l.p[1] - v[1], z = l.p[2] - v[2], q = (x * x + y * y + z * z) / (l.r * l.r); if (q >= 1) continue; const d = Math.sqrt(q) * l.r || 1, facing = Math.abs((x * v[3] + y * v[4] + z * v[5]) / d), s = (l.k * 0.26 * (1 - q) * (1 - q) * (0.35 + 0.65 * facing)) / (1 + 14 * q); r += l.c[0] * s; g += l.c[1] * s; b += l.c[2] * s; }
    out[i * 4] = Math.min(255, 127.5 * Math.sqrt(r)); out[i * 4 + 1] = Math.min(255, 127.5 * Math.sqrt(g)); out[i * 4 + 2] = Math.min(255, 127.5 * Math.sqrt(b));
  }
  return out;
};
/** p3, colour with its strength, size and twinkle: one row for each glow. */
export const haloRows = (halos: Halo[]) => new Float32Array(halos.flatMap((h) => [...h.p, ...h.c, h.k, h.r, h.tw ? Math.abs(h.tw) + 1 : 0]));
