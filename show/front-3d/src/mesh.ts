import type {V3} from './math';
import {cross, norm} from './math';
/** Material of a vertex: 0 plain; 0..1 always glows; 2..3 glows at night only (minus 2); -1 cloth that lets light through. */
type Paint = V3 | ((a: number, j: number) => V3);
export class Mesh {
  data() { return this; }
  n = 0; ni = 0; mat = 0; sway = 0;
  pos = new Float32Array(3 << 16); nor = new Float32Array(3 << 16); col = new Float32Array(3 << 16); ext = new Float32Array(2 << 16); idx = new Uint32Array(3 << 17);
  vert(p: V3, n: V3, c: V3, sway = this.sway) {
    const k = this.n;
    if (k * 3 + 3 > this.pos.length) { const g = (a: Float32Array) => { const b = new Float32Array(a.length * 2); b.set(a); return b; }; this.pos = g(this.pos); this.nor = g(this.nor); this.col = g(this.col); this.ext = g(this.ext); }
    this.pos[k * 3] = p[0]; this.pos[k * 3 + 1] = p[1]; this.pos[k * 3 + 2] = p[2]; this.nor[k * 3] = n[0]; this.nor[k * 3 + 1] = n[1]; this.nor[k * 3 + 2] = n[2]; this.col[k * 3] = c[0]; this.col[k * 3 + 1] = c[1]; this.col[k * 3 + 2] = c[2]; this.ext[k * 2] = this.mat; this.ext[k * 2 + 1] = sway;
    return this.n++;
  }
  face(a: number, b: number, c: number, d = -1) {
    if (this.ni + 6 > this.idx.length) { const g = new Uint32Array(this.idx.length * 2); g.set(this.idx); this.idx = g; }
    const I = this.idx; I[this.ni++] = a; I[this.ni++] = b; I[this.ni++] = c; if (d >= 0) { I[this.ni++] = a; I[this.ni++] = c; I[this.ni++] = d; }
  }
  quad(a: V3, b: V3, c: V3, d: V3, col: V3, sw?: [number, number, number, number]) { const n = norm(cross([b[0] - a[0], b[1] - a[1], b[2] - a[2]], [d[0] - a[0], d[1] - a[1], d[2] - a[2]])), k = this.n; this.vert(a, n, col, sw?.[0]); this.vert(b, n, col, sw?.[1]); this.vert(c, n, col, sw?.[2]); this.vert(d, n, col, sw?.[3]); this.face(k, k + 1, k + 2, k + 3); }
  tri(a: V3, b: V3, c: V3, col: V3) { const n = norm(cross([b[0] - a[0], b[1] - a[1], b[2] - a[2]], [c[0] - a[0], c[1] - a[1], c[2] - a[2]])), k = this.n; this.vert(a, n, col); this.vert(b, n, col); this.vert(c, n, col); this.face(k, k + 1, k + 2); }
  /** (x,y,z) is the middle of the lower side. */
  box(x: number, y: number, z: number, w: number, h: number, d: number, col: V3, rot = 0, top?: V3) {
    const c = Math.cos(rot), s = Math.sin(rot), P = (a: number, b: number, e: number): V3 => [x + (a * w * c) / 2 + (e * d * s) / 2, y + b * h, z - (a * w * s) / 2 + (e * d * c) / 2];
    this.quad(P(-1, 0, 1), P(1, 0, 1), P(1, 1, 1), P(-1, 1, 1), col); this.quad(P(1, 0, -1), P(-1, 0, -1), P(-1, 1, -1), P(1, 1, -1), col);
    this.quad(P(1, 0, 1), P(1, 0, -1), P(1, 1, -1), P(1, 1, 1), col); this.quad(P(-1, 0, -1), P(-1, 0, 1), P(-1, 1, 1), P(-1, 1, -1), col); this.quad(P(-1, 1, 1), P(1, 1, 1), P(1, 1, -1), P(-1, 1, -1), top ?? col);
  }
  /** Box with round edges, turned about y. */
  soft(x: number, y: number, z: number, w: number, h: number, d: number, r: number, col: V3, n = 4, rot = 0) {
    const H = [w / 2 - r, h / 2 - r, d / 2 - r], c = Math.cos(rot), s = Math.sin(rot), N = n + 1;
    // Corners get their own steps, the flat middle only one.
    const st = Array.from({length: N + 1}, (_, i) => (i <= n / 2 ? [-1, Math.sin(((i / (n / 2)) * Math.PI) / 4 - Math.PI / 4) * Math.SQRT2] : [1, Math.sin((((i - n / 2 - 1) / (n / 2)) * Math.PI) / 4) * Math.SQRT2]));
    for (let ax = 0; ax < 3; ax++) for (const sg of [-1, 1]) { const u = (ax + 1) % 3, v = (ax + 2) % 3, k = this.n;
      for (const [sv, tv] of st) for (const [su, tu] of st) { const q: V3 = [0, 0, 0], o: V3 = [0, 0, 0]; q[ax] = sg; q[u] = tu; q[v] = tv; o[ax] = sg * H[ax]; o[u] = su * H[u]; o[v] = sv * H[v]; const e = norm(q), p: V3 = [o[0] + e[0] * r, o[1] + e[1] * r + y + h / 2, o[2] + e[2] * r]; this.vert([x + p[0] * c + p[2] * s, p[1], z - p[0] * s + p[2] * c], [e[0] * c + e[2] * s, e[1], -e[0] * s + e[2] * c], col); }
      const S = N + 1; for (let j = 0; j < N; j++) for (let i = 0; i < N; i++) { const a = k + j * S + i; if (sg > 0) this.face(a, a + 1, a + S + 1, a + S); else this.face(a, a + S, a + S + 1, a + 1); } }
  }
  /** Outline [radius, height] turned about y; a colour function gives stripes. */
  lathe(x: number, y: number, z: number, prof: [number, number][], seg: number, col: Paint, facet = false) {
    const fn = typeof col === 'function' ? col : null;
    for (let j = 0; j < prof.length - 1; j++) { const [r0, y0] = prof[j], [r1, y1] = prof[j + 1], dl = Math.hypot(r1 - r0, y1 - y0) || 1, ny = -(r1 - r0) / dl, nr = (y1 - y0) / dl;
      const at = (a: number, r: number, h: number, q: number, c: V3) => this.vert([x + Math.sin(a) * r, y + h, z + Math.cos(a) * r], [Math.sin(q) * nr, ny, Math.cos(q) * nr], c);
      if (!fn && !facet) { const k = this.n; for (let s = 0; s < seg; s++) { const a = (s / seg) * Math.PI * 2; at(a, r0, y0, a, col as V3); at(a, r1, y1, a, col as V3); } for (let s = 0; s < seg; s++) { const a = k + s * 2, b = k + ((s + 1) % seg) * 2; this.face(a, b, b + 1, a + 1); } continue; }
      for (let s = 0; s < seg; s++) { const a0 = (s / seg) * Math.PI * 2, a1 = ((s + 1) / seg) * Math.PI * 2, am = (a0 + a1) / 2, k = this.n, c = fn ? fn(s, j) : (col as V3); at(a0, r0, y0, facet ? am : a0, c); at(a1, r0, y0, facet ? am : a1, c); at(a1, r1, y1, facet ? am : a1, c); at(a0, r1, y1, facet ? am : a0, c); this.face(k, k + 1, k + 2, k + 3); } }
  }
  ball(x: number, y: number, z: number, r: number, col: V3, seg = 14, sy = 1, sz = 1) {
    const R = Math.max(4, seg >> 1), k = this.n;
    for (let j = 0; j <= R; j++) for (let s = 0; s < seg; s++) { const A = (s / seg) * Math.PI * 2, B = (j / R) * Math.PI - Math.PI / 2, n: V3 = [Math.sin(A) * Math.cos(B), Math.sin(B), Math.cos(A) * Math.cos(B)]; this.vert([x + n[0] * r, y + n[1] * r * sy, z + n[2] * r * sz], norm([n[0], n[1] / sy, n[2] / sz]), col); }
    for (let j = 0; j < R; j++) for (let s = 0; s < seg; s++) { const a = k + j * seg + s, b = k + j * seg + ((s + 1) % seg); this.face(a, b, b + seg, a + seg); }
  }
  tube(pts: V3[], r: number | ((t: number) => number), col: V3 | ((j: number) => V3), seg = 8) {
    const R = typeof r === 'function' ? r : () => r, fn = typeof col === 'function' ? col : null;
    const ring = (i: number, c: V3) => { const p = pts[i], a = pts[Math.max(0, i - 1)], b = pts[Math.min(pts.length - 1, i + 1)], t = norm([b[0] - a[0], b[1] - a[1], b[2] - a[2]]), u = norm(cross(t, Math.abs(t[1]) > 0.9 ? [0, 0, 1] : [0, 1, 0])), w = cross(t, u), q = R(i / (pts.length - 1)), k = this.n; for (let s = 0; s < seg; s++) { const A = (s / seg) * Math.PI * 2, C = Math.cos(A), S = Math.sin(A), n: V3 = [u[0] * C + w[0] * S, u[1] * C + w[1] * S, u[2] * C + w[2] * S]; this.vert([p[0] + n[0] * q, p[1] + n[1] * q, p[2] + n[2] * q], n, c); } return k; };
    const join = (a: number, b: number) => { for (let s = 0; s < seg; s++) { const t = (s + 1) % seg; this.face(a + s, a + t, b + t, b + s); } };
    if (!fn) { let a = ring(0, col as V3); for (let j = 1; j < pts.length; j++) { const b = ring(j, col as V3); join(a, b); a = b; } } else for (let j = 0; j < pts.length - 1; j++) { const a = ring(j, fn(j)), b = ring(j + 1, fn(j)); join(a, b); }
  }
  bar(a: V3, b: V3, r: number, col: V3, seg = 6) { this.tube([a, b], r, col, seg); }
}
