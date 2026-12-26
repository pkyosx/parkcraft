import {ISLES, heightAt} from './layout';
import type {Look} from './looks';
import {clamp, cross, modelOf, mul, norm, ortho, persp, viewOf} from './math';
import type {M4, V3} from './math';
import {MARK, happenMeshes} from './happen';
import type {Picture} from './happen';
import {H1, NORTH, W1, WEST, floorAt, shoreAt} from './nav';
import type {Nav} from './nav';
import {MIDDLE, REACH} from './ring';
import type {Box, Chunk, Prop, Scene} from './scene';
import rects from './atlas.json';
import type {Crowd, Group} from './crowd';
import {BOAT, HULLS, boatMeshes, wakeMesh} from './boats';
import {buildBalloon} from './scene-art';
import type {Afloat} from './boats';
import {FIGURE_STRIDE, FLOATS, PUT_ON, UNIT, octopus, piece, robot, robotShell} from './people';
import {SMALL} from './dress';
import type {Figure} from './people';
import {haloRows, lampLight} from './lamps';
import {thingHalos, thingMeshes} from './things';
import type {ThingKind} from './things';
import * as S from './shaders';
export type View = {eye: V3; f: V3; r: V3; u: V3; fov: number; /** What the camera looks at and how far away that is. */ at: V3; dist: number; /** Someone is followed and has to stay in sight. */ tight: boolean; /** Where he is, who does not have to be in the middle. */ him?: V3};
const SH = 2048;
/** Among the shapes that float: the boats, the balloon, and from here on those of things.ts. */
export const THINGS = HULLS + 1, HAPPEN = THINGS + 4;
/** Residents are never drawn less than this many pixels of the page high, up to one and a half times their size. */
const LEAST = 22;
export const CONTEXT: WebGLContextAttributes = {antialias: true, alpha: false, powerPreference: 'high-performance'};
export const createRenderer = (canvas: HTMLCanvasElement, scene: Scene, nav: Nav, crowd: Crowd, signs: TexImageSource) => {
  const g = canvas.getContext('webgl2', CONTEXT);
  if (!g) return null;
  const made: (() => void)[] = [];
  /** Asking for the result waits for the compiler, so all are asked after the last one is on its way. */
  const prog = (vs: string, fs: string) => { const p = g.createProgram()!, parts = ([[g.VERTEX_SHADER, vs], [g.FRAGMENT_SHADER, fs]] as const).map(([t, s]) => { const q = g.createShader(t)!; g.shaderSource(q, s); g.compileShader(q); g.attachShader(p, q); return {q, s}; }); g.linkProgram(p); made.push(() => { if (g.getProgramParameter(p, g.LINK_STATUS)) return; for (const {q, s} of parts) if (!g.getShaderParameter(q, g.COMPILE_STATUS)) throw new Error(g.getShaderInfoLog(q) + '\n' + s.slice(-300)); throw new Error(g.getProgramInfoLog(p) ?? 'link'); }); const loc: Record<string, WebGLUniformLocation | null> = {}; return {p, at: (n: string) => (n in loc ? loc[n] : (loc[n] = g.getUniformLocation(p, n)))}; };
  type P = ReturnType<typeof prog>;
  const world = prog(S.WORLD_VS, S.WORLD_FS), worldD = prog(S.WORLD_VS, S.DEPTH_FS), ground = prog(S.GROUND_VS, S.GROUND_FS), groundD = prog(S.GROUND_VS, S.DEPTH_FS), sea = prog(S.SEA_VS, S.SEA_FS), sky = prog(S.SKY_VS, S.SKY_FS), card = prog(S.CARD_VS, S.CARD_FS), folk = prog(S.FOLK_VS, S.FOLK_FS), folkD = prog(S.FOLK_VS, S.DEPTH_FS), dot = prog(S.DOT_VS, S.DOT_FS), halo = prog(S.HALO_VS, S.HALO_FS), foot = prog(S.FOOT_VS, S.FOOT_FS), mark = prog(S.MARK_VS, S.MARK_FS);
  const buf = (kind: number, d: AllowSharedBufferSource) => { g.bindBuffer(kind, g.createBuffer()); g.bufferData(kind, d, g.STATIC_DRAW); };
  const attr = (k: number, n: number, type: number, nrm: boolean, stride: number, o: number) => { g.enableVertexAttribArray(k); g.vertexAttribPointer(k, n, type, nrm, stride, o); };
  const solidOf = (m: Scene['m']) => { const vao = g.createVertexArray()!, d = new ArrayBuffer(m.n * 32), F = new Float32Array(d), B = new Uint8Array(d); for (let i = 0; i < m.n; i++) { for (let a = 0; a < 3; a++) { F[i * 8 + a] = m.pos[i * 3 + a]; F[i * 8 + 3 + a] = m.nor[i * 3 + a]; B[i * 32 + 28 + a] = Math.sqrt(clamp(m.col[i * 3 + a])) * 255; } F[i * 8 + 6] = m.ext[i * 2 + 1]; const t = m.ext[i * 2]; B[i * 32 + 31] = t < 0 ? 255 : t >= 2 ? 100 + Math.max(1, Math.round((t - 2) * 100)) : Math.round(t * 100); }
    g.bindVertexArray(vao); buf(g.ARRAY_BUFFER, d); attr(0, 3, g.FLOAT, false, 32, 0); attr(1, 4, g.FLOAT, false, 32, 12); attr(2, 4, g.UNSIGNED_BYTE, true, 32, 28); buf(g.ELEMENT_ARRAY_BUFFER, m.idx.subarray(0, m.ni)); return vao; };
  const vWorld = solidOf(scene.m), boats = [...boatMeshes(), buildBalloon(), ...thingMeshes(), ...happenMeshes()].map((m) => ({vao: solidOf(m), n: m.ni})), wake = [wakeMesh()].map((m) => ({vao: solidOf(m), n: m.ni}))[0];
  const drawBoats = (p: P, list: Afloat[]) => { for (const b of list) { const q = boats[b.hull % boats.length]; g.uniformMatrix4fv(p.at('uM'), false, modelOf([b.x, b.y, b.z], b.yaw - Math.PI / 2, BOAT * Math.max(0.01, b.size), b.roll)); g.bindVertexArray(q.vao); g.drawElements(g.TRIANGLES, q.n, g.UNSIGNED_INT, 0); if (p === world && b.speed > 0.05) { g.uniformMatrix4fv(p.at('uM'), false, modelOf([b.x, 0.12, b.z], b.yaw - Math.PI / 2, BOAT * (0.4 + 0.6 * b.speed))); g.bindVertexArray(wake.vao); g.drawElements(g.TRIANGLES, wake.n, g.UNSIGNED_INT, 0); } } g.uniformMatrix4fv(p.at('uM'), false, I); };
  const vGround = g.createVertexArray()!, beds: Chunk[] = []; let bedPoints: Float32Array; { const v: number[] = [], ix: number[] = []; ISLES.forEach((q, id) => { const st = id ? 2.5 : 1.4, nx = Math.ceil((q.rx * 2.5) / st), nz = Math.ceil((q.rz * 2.5) / st), k = v.length / 9, i0 = ix.length; for (let b = 0; b <= nz; b++) for (let a = 0; a <= nx; a++) { const x = q.x - q.rx * 1.25 + a * st, z = q.z - q.rz * 1.25 + b * st, {h, rho} = heightAt(q, x, z), n = norm([heightAt(q, x - 0.5, z).h - heightAt(q, x + 0.5, z).h, 1, heightAt(q, x, z - 0.5).h - heightAt(q, x, z + 0.5).h]); v.push(x, h, z, ...n, 0, rho, id); } for (let b = 0; b < nz; b++) for (let a = 0; a < nx; a++) { const i = k + b * (nx + 1) + a; ix.push(i, i + 1, i + nx + 2, i, i + nx + 2, i + nx + 1); } beds.push({i0, i1: ix.length, box: [q.x - q.rx * 1.3, -10, q.z - q.rz * 1.3, q.x + q.rx * 1.3, 30, q.z + q.rz * 1.3]}); });
    g.bindVertexArray(vGround); buf(g.ARRAY_BUFFER, (bedPoints = new Float32Array(v))); attr(0, 3, g.FLOAT, false, 36, 0); attr(1, 4, g.FLOAT, false, 36, 12); attr(2, 2, g.FLOAT, false, 36, 28); buf(g.ELEMENT_ARRAY_BUFFER, new Uint32Array(ix)); }
  const vSea = g.createVertexArray()!; g.bindVertexArray(vSea); buf(g.ARRAY_BUFFER, new Float32Array([-6e3, 0, -6e3, 6e3, 0, -6e3, -6e3, 0, 6e3, 6e3, 0, 6e3])); attr(0, 3, g.FLOAT, false, 12, 0);
  const vCard = g.createVertexArray()!; { const v: number[] = [], ix: number[] = []; for (const c of scene.cards) { const [x, y, w, h] = (rects as Record<string, number[]>)[c.tex], k = v.length / 9, a = Math.cos(c.yaw), b = Math.sin(c.yaw), lie = Math.cos(c.pitch ?? 0), up: V3 = [-b * Math.sin(c.pitch ?? 0), lie, -a * Math.sin(c.pitch ?? 0)], n = cross([a, 0, -b], up); for (const [i, j] of [[-1, -1], [1, -1], [1, 1], [-1, 1]]) v.push(c.p[0] + (a * i * c.w + up[0] * j * c.h) / 2, c.p[1] + (up[1] * j * c.h) / 2, c.p[2] + (-b * i * c.w + up[2] * j * c.h) / 2, ...n, 0, (x + ((i + 1) / 2) * w) / 2048, (y + ((1 - j) / 2) * h) / 2048); ix.push(k, k + 1, k + 2, k, k + 2, k + 3); }
    g.bindVertexArray(vCard); buf(g.ARRAY_BUFFER, new Float32Array(v)); attr(0, 3, g.FLOAT, false, 36, 0); attr(1, 4, g.FLOAT, false, 36, 12); attr(2, 2, g.FLOAT, false, 36, 28); buf(g.ELEMENT_ARRAY_BUFFER, new Uint32Array(ix)); }
  /** Two shapes of the same group can share the buffer with who is where. */
  const lives = new Map<Group, WebGLBuffer>();
  const figure = (f: Figure, group: Group) => { const s = FIGURE_STRIDE * 4, shape = g.createBuffer()!, index = g.createBuffer()!; g.bindVertexArray(null); g.bindBuffer(g.ARRAY_BUFFER, shape); g.bufferData(g.ARRAY_BUFFER, f.v, g.STATIC_DRAW); g.bindBuffer(g.ELEMENT_ARRAY_BUFFER, index); g.bufferData(g.ELEMENT_ARRAY_BUFFER, f.i, g.STATIC_DRAW);
    const vao = g.createVertexArray()!, known = lives.get(group), live = known ?? g.createBuffer()!; lives.set(group, live); g.bindVertexArray(vao); g.bindBuffer(g.ELEMENT_ARRAY_BUFFER, index); g.bindBuffer(g.ARRAY_BUFFER, shape); attr(0, 3, g.FLOAT, false, s, 0); attr(1, 3, g.FLOAT, false, s, 12); attr(2, 3, g.FLOAT, false, s, 24); attr(3, 4, g.FLOAT, false, s, 36); attr(4, 2, g.FLOAT, false, s, 52); g.bindBuffer(g.ARRAY_BUFFER, live); if (!known) g.bufferData(g.ARRAY_BUFFER, group.data.byteLength, g.DYNAMIC_DRAW); for (let k = 0; k < FLOATS / 4; k++) { attr(5 + k, 4, g.FLOAT, false, FLOATS * 4, k * 16); g.vertexAttribDivisor(5 + k, 1); } return [{vao, live, group, n: f.i.length}]; };
  const {robotNear, robotFar, octoNear, octoFar} = crowd.groups, bare = new Set<Group>(PUT_ON.filter(SMALL).flatMap((name) => [crowd.worn[name].near, crowd.worn[name].far])), bodies = [...figure(robot(true), robotNear), ...figure(robot(false), robotFar), ...figure(octopus(true), octoNear), ...figure(octopus(false), octoFar)], figures = [...bodies, ...PUT_ON.flatMap((name) => [...figure(piece(name, true), crowd.worn[name].near), ...figure(piece(name, false), crowd.worn[name].far)])], shells = [...figure(robotShell(), robotNear), ...figures.filter((f) => f.group !== robotNear && !bare.has(f.group))];
  /** What casts the shadow: the simple shapes do for that. Of what is put on, only what stands out from the figure of someone close. */
  const outstanding = PUT_ON.filter((name) => !/^(bottom:short|top:|glasses:|under:short|hair:(short|parted)$|worn:scarf)/.test(name)), casts = [shells[0], ...bodies.filter((f) => f.group !== robotNear), ...outstanding.flatMap((name) => figure(piece(name, false), crowd.worn[name].near))];
  const drawFolk = (p: P, list = figures) => { g.uniform1f(p.at('uUnit'), UNIT); g.uniform4f(p.at('uFlat'), 0, 1, 0, 0); for (const f of list) if (f.group.n) { g.bindVertexArray(f.vao); g.drawElementsInstanced(g.TRIANGLES, f.n, g.UNSIGNED_INT, 0, f.group.n); } };
  const most = figures.reduce((n, f) => Math.max(n, f.group.data.length / FLOATS), 0), feet = new Float32Array(most * 4), vFeet = g.createVertexArray()!, feetLive = g.createBuffer()!; g.bindVertexArray(vFeet); g.bindBuffer(g.ARRAY_BUFFER, feetLive); g.bufferData(g.ARRAY_BUFFER, feet.byteLength, g.DYNAMIC_DRAW); attr(0, 4, g.FLOAT, false, 16, 0); g.vertexAttribDivisor(0, 1);
  /** On the ground, also below a bench; where one sits it reaches out to the feet. */
  const drawFeet = (VP: M4) => {
    let n = 0; for (const f of bodies) for (let i = 0; i < f.group.n && n < most; i++) { const d = f.group.data, o = i * FLOATS, sit = clamp(-(d[o + 5] + d[o + 6]) / 3), x = d[o] + Math.sin(d[o + 3]) * 0.6 * sit, z = d[o + 2] + Math.cos(d[o + 3]) * 0.6 * sit; feet.set([x, floorAt(d[o], d[o + 2]) + 0.2, z, (1.5 + 0.5 * sit) * d[o + 4]], n++ * 4); }
    if (!n) return; g.bindBuffer(g.ARRAY_BUFFER, feetLive); g.bufferSubData(g.ARRAY_BUFFER, 0, feet, 0, n * 4); g.useProgram(foot.p); g.uniformMatrix4fv(foot.at('uVP'), false, VP); g.bindVertexArray(vFeet); g.enable(g.BLEND); g.blendFunc(g.SRC_ALPHA, g.ONE_MINUS_SRC_ALPHA); g.depthMask(false); g.enable(g.POLYGON_OFFSET_FILL); g.polygonOffset(-2, -4); g.drawArraysInstanced(g.TRIANGLE_STRIP, 0, 4, n); g.disable(g.POLYGON_OFFSET_FILL); g.depthMask(true); g.disable(g.BLEND);
  };
  // ---- what is in the picture, and what has to make way
  const shown = scene.props.map(() => 1), signsOf = new Set(scene.props.flatMap((p) => p.cards)), fixedSigns = scene.cards.map((_, i) => i).filter((i) => !signsOf.has(i));
  const inView = (vp: M4, b: Box) => { for (let axis = 0; axis < 3; axis++) for (const s of [-1, 1]) { let out = true; for (let i = 0; i < 8 && out; i++) { const x = b[i & 1 ? 3 : 0], y = b[i & 2 ? 4 : 1], z = b[i & 4 ? 5 : 2], w = vp[3] * x + vp[7] * y + vp[11] * z + vp[15]; if (s * (vp[axis] * x + vp[4 + axis] * y + vp[8 + axis] * z + vp[12 + axis]) <= w) out = false; } if (out) return false; } return true; };
  const elements = (i0: number, i1: number) => { if (i1 > i0) g.drawElements(g.TRIANGLES, i1 - i0, g.UNSIGNED_INT, i0 * 4); };
  /** Draws the chunks in view in as few calls as possible, without the props that make way. */
  const drawChunks = (list: Chunk[], vp: M4, gaps: Prop[]) => { let from = -1, to = -1; const add = (i0: number, i1: number) => { if (i0 === to) to = i1; else { elements(from, to); from = i0; to = i1; } }; for (const c of list) { if (!inView(vp, c.box)) continue; let at = c.i0; for (const p of gaps) if (p.i0 >= c.i0 && p.i1 <= c.i1) { add(at, p.i0); at = p.i1; } add(at, c.i1); } elements(from, to); };
  /** Whether the line from a to b meets the box grown by room. */
  const crosses = (a: V3, b: V3, q: Box, room: number) => { let t0 = 0, t1 = 1; for (let i = 0; i < 3; i++) { const lo = q[i] - room, hi = q[i + 3] + room, d = b[i] - a[i]; if (Math.abs(d) < 1e-6) { if (a[i] < lo || a[i] > hi) return false; continue; } const u = (lo - a[i]) / d, v = (hi - a[i]) / d; t0 = Math.max(t0, Math.min(u, v)); t1 = Math.min(t1, Math.max(u, v)); if (t0 > t1) return false; } return true; };
  /** How much of the picture the box takes up, 0..1. */
  const fills = (vp: M4, b: Box) => { let x0 = 1, x1 = -1, y0 = 1, y1 = -1; for (let i = 0; i < 8; i++) { const x = b[i & 1 ? 3 : 0], y = b[i & 2 ? 4 : 1], z = b[i & 4 ? 5 : 2], w = vp[3] * x + vp[7] * y + vp[11] * z + vp[15]; if (w < 0.5) return 1; const p = (vp[0] * x + vp[4] * y + vp[8] * z + vp[12]) / w, q = (vp[1] * x + vp[5] * y + vp[9] * z + vp[13]) / w; x0 = Math.min(x0, p); x1 = Math.max(x1, p); y0 = Math.min(y0, q); y1 = Math.max(y1, q); } return (Math.max(0, clamp(x1, -1, 1) - clamp(x0, -1, 1)) * Math.max(0, clamp(y1, -1, 1) - clamp(y0, -1, 1))) / 4; };
  /** Whoever is followed is never hidden. Without that, only what fills the picture makes way, so that one can still look at a house. */
  const makeWay = (v: View, vp: M4, dt: number) => {
    const close = v.dist < 125, lens = Math.min(v.dist * 0.28, 7), him = v.him ?? v.at, end: V3 = [him[0] - v.f[0] * 1.3, him[1], him[2] - v.f[2] * 1.3];
    scene.props.forEach((p, i) => {
      const b = p.box, was = shown[i] < 0.9; let want = 1;
      if (close) {
        // The bench someone sits on stays.
        const seat = v.tight && b[4] - b[1] < 4 && crosses(him, him, b, 2);
        const slim = Math.min(b[3] - b[0], b[5] - b[2]), thin = slim * 0.12, more = (was ? 0.6 : 0) + (/* A post beside the middle still covers half of him. */ v.tight && slim < 3 ? 0.8 : 0);
        if (seat) want = 1; else if (crosses(v.eye, v.eye, b, lens + more)) want = 0;
        else if ((v.tight || b[4] - b[1] > 6.5) && crosses(v.eye, end, b, (p.big ? 0.8 : 0.9 - thin) + more) && (v.tight || fills(vp, b) > (crosses(v.at, v.at, b, 0) ? 0.6 : 0.2) * (was ? 0.75 : 1))) want = p.big ? 0.14 : 0;
      }
      const s = shown[i] + (want - shown[i]) * (1 - Math.exp(-9 * dt)); shown[i] = Math.abs(want - s) < 0.015 ? want : s;
    });
  };
  const drops = scene.dots.filter((q) => q.kind === 0), vDrop = g.createVertexArray()!, basin = scene.props.findIndex((p) => drops.length && crosses(drops[0].p, drops[0].p, p.box, 0.1)); g.bindVertexArray(vDrop); buf(g.ARRAY_BUFFER, new Float32Array(drops.flatMap((q) => [...q.p, q.kind, q.seed, q.size, 0]))); attr(0, 4, g.FLOAT, false, 28, 0); attr(1, 3, g.FLOAT, false, 28, 16);
  // ---- lamps
  let lampsOn = false;
  /** Takes a moment, so it waits until the first evening. */
  const lightLamps = () => { lampsOn = true; const {m} = scene, put = (n: number, at: (i: number, o: Float32Array) => void) => { buf(g.ARRAY_BUFFER, lampLight(scene.lights, n, at)); attr(3, 4, g.UNSIGNED_BYTE, true, 4, 0); }; g.bindVertexArray(vWorld); put(m.n, (i, o) => { for (let a = 0; a < 3; a++) { o[a] = m.pos[i * 3 + a]; o[a + 3] = m.nor[i * 3 + a]; } }); g.bindVertexArray(vGround); put(bedPoints.length / 9, (i, o) => { for (let a = 0; a < 6; a++) o[a] = bedPoints[i * 9 + a]; }); };
  /** How bright the lamps are where a resident stands. */
  const lampAt = (x: number, y: number, z: number) => { let sum = 0; for (const l of scene.lights) { const a = l.p[0] - x, b = l.p[1] - y, c = l.p[2] - z, q = (a * a + b * b + c * c) / (l.r * l.r); if (q < 1) sum += (l.k * 0.2 * (1 - q) * (1 - q)) / (1 + 14 * q); } return Math.min(1.2, sum); };
  const glows = haloRows([...scene.halos, ...thingHalos]), glowsNow = glows.slice(), vHalo = g.createVertexArray()!, haloLive = g.createBuffer()!; let dimmed = true, grew = '';
  g.bindVertexArray(vHalo); g.bindBuffer(g.ARRAY_BUFFER, haloLive); g.bufferData(g.ARRAY_BUFFER, glows, g.DYNAMIC_DRAW); [[3, 0], [4, 12], [2, 28]].forEach(([n, o], i) => { attr(i, n, g.FLOAT, false, 36, o); g.vertexAttribDivisor(i, 1); });
  /** The prop each glow belongs to: the smallest one around it. */
  const owner = scene.halos.map((h) => { let best = -1, least = 1e9; scene.props.forEach((p, i) => { const b = p.box, size = (b[3] - b[0]) * (b[4] - b[1]) * (b[5] - b[2]); if (size < least && crosses(h.p, h.p, b, 0.6)) { least = size; best = i; } }); return best; });
  const vMist = g.createVertexArray()!; g.bindVertexArray(vMist); buf(g.ARRAY_BUFFER, new Float32Array(scene.mist.flatMap((q) => [...q.p, q.kind, q.seed, q.size, 0]))); attr(0, 4, g.FLOAT, false, 28, 0); attr(1, 3, g.FLOAT, false, 28, 16);
  const empty = g.createVertexArray();
  const vMark = g.createVertexArray()!, markLive = g.createBuffer()!; let markRoom = 0; g.bindVertexArray(vMark); g.bindBuffer(g.ARRAY_BUFFER, markLive); [[4, 0], [4, 16], [4, 32], [1, 48]].forEach(([n, o], i) => { attr(i, n, g.FLOAT, false, MARK * 4, o); g.vertexAttribDivisor(i, 1); });
  /** Sparks, drops and the like, over everything that is behind them. */
  const drawMarks = ({marks, n}: Picture, v: View, VP: M4, tan: number) => {
    if (!n) return; g.bindBuffer(g.ARRAY_BUFFER, markLive); if (marks.byteLength > markRoom) g.bufferData(g.ARRAY_BUFFER, (markRoom = marks.byteLength), g.DYNAMIC_DRAW); g.bufferSubData(g.ARRAY_BUFFER, 0, marks, 0, n * MARK);
    g.useProgram(mark.p); g.uniformMatrix4fv(mark.at('uVP'), false, VP); g.uniform3fv(mark.at('uR'), v.r); g.uniform3fv(mark.at('uU'), v.u); g.uniform3fv(mark.at('uEye'), v.eye); g.uniform1f(mark.at('uPx'), canvas.clientHeight / (2 * tan)); g.bindVertexArray(vMark); g.enable(g.BLEND); g.blendFunc(g.ONE, g.ONE_MINUS_SRC_ALPHA); g.depthMask(false); g.drawArraysInstanced(g.TRIANGLE_STRIP, 0, 4, n); g.depthMask(true); g.disable(g.BLEND);
  };
  const tex = (wrap: number, mip: boolean, up: () => void) => { const t = g.createTexture()!; g.bindTexture(g.TEXTURE_2D, t); up(); if (mip) g.generateMipmap(g.TEXTURE_2D); g.texParameteri(g.TEXTURE_2D, g.TEXTURE_MIN_FILTER, mip ? g.LINEAR_MIPMAP_LINEAR : g.LINEAR); g.texParameteri(g.TEXTURE_2D, g.TEXTURE_MAG_FILTER, g.LINEAR); g.texParameteri(g.TEXTURE_2D, g.TEXTURE_WRAP_S, wrap); g.texParameteri(g.TEXTURE_2D, g.TEXTURE_WRAP_T, wrap); return t; };
  /** Two seamless noises in r and g; the slope of the first in b and a. */
  const noise = tex(g.REPEAT, true, () => { const N = 256; let seed = 7; const r = () => (seed = (seed * 16807) % 2147483647) / 2147483647, field = () => { const o = new Float32Array(N * N); for (const [q, am] of [[6, 0.52], [12, 0.27], [24, 0.14], [48, 0.07]]) { const L = Float32Array.from({length: q * q}, r); for (let y = 0; y < N; y++) for (let x = 0; x < N; x++) { const u = (x * q) / N, v = (y * q) / N, a = u | 0, b = v | 0, s = (t: number) => t * t * (3 - 2 * t), fu = s(u - a), fv = s(v - b), at = (i: number, j: number) => L[(j % q) * q + (i % q)]; o[y * N + x] += am * ((at(a, b) * (1 - fu) + at(a + 1, b) * fu) * (1 - fv) + (at(a, b + 1) * (1 - fu) + at(a + 1, b + 1) * fu) * fv); } } return o.map((v) => clamp((v - 0.5) * 1.75 + 0.5)); };
    const A = field(), B = field(), d = new Uint8Array(N * N * 4); for (let y = 0; y < N; y++) for (let x = 0; x < N; x++) { const i = y * N + x; d[i * 4] = A[i] * 255; d[i * 4 + 1] = B[i] * 255; d[i * 4 + 2] = clamp(0.5 + (A[y * N + ((x + 1) % N)] - A[y * N + ((x + N - 1) % N)]) * 5) * 255; d[i * 4 + 3] = clamp(0.5 + (A[((y + 1) % N) * N + x] - A[((y + N - 1) % N) * N + x]) * 5) * 255; } g.texImage2D(g.TEXTURE_2D, 0, g.RGBA8, N, N, 0, g.RGBA, g.UNSIGNED_BYTE, d); });
  const atlas = tex(g.CLAMP_TO_EDGE, true, () => { g.pixelStorei(g.UNPACK_PREMULTIPLY_ALPHA_WEBGL, true); g.texImage2D(g.TEXTURE_2D, 0, g.RGBA8, g.RGBA, g.UNSIGNED_BYTE, signs); g.pixelStorei(g.UNPACK_PREMULTIPLY_ALPHA_WEBGL, false); });
  /** Below each lamp a round patch of its light, in the blue of the ground's map: the corners of the ground are too far apart to draw one. */
  const pools = () => { const d = nav.paint; for (const [x, z, r] of scene.pools) for (let b = Math.max(0, Math.floor(z - NORTH - r)); b < Math.min(H1, z - NORTH + r); b++) for (let a = Math.max(0, Math.floor(x - WEST - r)); a < Math.min(W1, x - WEST + r); a++) { const q = clamp(1 - Math.hypot(WEST + a + 0.5 - x, NORTH + b + 0.5 - z) / r), k = (b * W1 + a) * 4 + 2; d[k] = Math.max(d[k], 255 * q * q * (3 - 2 * q)); } return d; };
  const paint = tex(g.CLAMP_TO_EDGE, false, () => g.texImage2D(g.TEXTURE_2D, 0, g.RGBA8, W1, H1, 0, g.RGBA, g.UNSIGNED_BYTE, pools()));
  const shore = tex(g.CLAMP_TO_EDGE, false, () => { const w = W1 / 4, h = H1 / 4, d = new Float32Array(w * h * 4); for (let b = 0; b < h; b++) for (let a = 0; a < w; a++) d[(b * w + a) * 4] = clamp(shoreAt(WEST + (a + 0.5) * 4, NORTH + (b + 0.5) * 4), -50, 500); g.texImage2D(g.TEXTURE_2D, 0, g.RGBA16F, w, h, 0, g.RGBA, g.FLOAT, d); });
  const shadow = () => { const t = g.createTexture()!, fb = g.createFramebuffer()!; g.bindTexture(g.TEXTURE_2D, t); g.texImage2D(g.TEXTURE_2D, 0, g.DEPTH_COMPONENT24, SH, SH, 0, g.DEPTH_COMPONENT, g.UNSIGNED_INT, null); for (const [k, v] of [[g.TEXTURE_COMPARE_MODE, g.COMPARE_REF_TO_TEXTURE], [g.TEXTURE_COMPARE_FUNC, g.LEQUAL], [g.TEXTURE_MIN_FILTER, g.LINEAR], [g.TEXTURE_MAG_FILTER, g.LINEAR], [g.TEXTURE_WRAP_S, g.CLAMP_TO_EDGE], [g.TEXTURE_WRAP_T, g.CLAMP_TO_EDGE]]) g.texParameteri(g.TEXTURE_2D, k, v); g.bindFramebuffer(g.FRAMEBUFFER, fb); g.framebufferTexture2D(g.FRAMEBUFFER, g.DEPTH_ATTACHMENT, g.TEXTURE_2D, t, 0); g.drawBuffers([g.NONE]); g.readBuffer(g.NONE); return {t, fb}; };
  for (const check of made) check();
  const far = shadow(), close = shadow(), I = new Float32Array([1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1]);
  let farDone = '', L0 = I as M4;
  const lightView = (at: V3, r: number, light: V3, deep = 500): M4 => { const f = norm([-light[0], -light[1], -light[2]]), rt = norm(cross(f, [0, 1, 0])), u = cross(rt, f), e: V3 = [at[0] + light[0] * (deep + 100), at[1] + light[1] * (deep + 100), at[2] + light[2] * (deep + 100)]; return mul(ortho(-r, r, -r, r, 100, 100 + deep * 2), viewOf(e, rt, u, f)); };
  const depth = (to: {fb: WebGLFramebuffer}, vp: M4, t: number, gone: Prop[]) => { g.bindFramebuffer(g.FRAMEBUFFER, to.fb); g.viewport(0, 0, SH, SH); g.clear(g.DEPTH_BUFFER_BIT); g.enable(g.POLYGON_OFFSET_FILL); g.polygonOffset(2, 4); g.useProgram(worldD.p); g.uniformMatrix4fv(worldD.at('uVP'), false, vp); g.uniformMatrix4fv(worldD.at('uM'), false, I); g.uniform1f(worldD.at('uT'), t); g.bindVertexArray(vWorld); drawChunks(scene.chunks, vp, gone); g.useProgram(groundD.p); g.uniformMatrix4fv(groundD.at('uVP'), false, vp); g.bindVertexArray(vGround); drawChunks(beds, vp, []); g.disable(g.POLYGON_OFFSET_FILL); };
  const draw = (v: View, look: Look, t: number, dt: number, fleet: Afloat[] = [], grown: Record<ThingKind, number> = {boat: 0, glow: 0}, events?: Picture) => {
    const W = canvas.width, H = canvas.height, tan = Math.tan((v.fov * Math.PI) / 360), VP = mul(persp(v.fov, W / H, clamp(v.dist * 0.02, 0.3, 4), 7000), viewOf(v.eye, v.r, v.u, v.f)), light = look.light as V3; makeWay(v, VP, dt); const gone = scene.props.filter((_, i) => shown[i] < 1), parted = new Set(scene.props.filter((_, i) => shown[i] < 0.5).map((p) => p.of)), unseen = scene.props.filter((p, i) => (p.big ? parted.has(p.of) : shown[i] < 0.5)), bigUnseen = unseen.filter((p) => p.big);
    g.enable(g.DEPTH_TEST); g.depthFunc(g.LEQUAL); g.disable(g.BLEND);
    // What has made way casts no shadow. The wide map is only drawn again when a building goes or the sun has moved.
    const state = light.map((a) => a.toFixed(2)).join() + bigUnseen.map((p) => p.i0).join(); if (farDone !== state) { L0 = lightView([MIDDLE[0], 0, MIDDLE[1]], REACH, light, Math.max(500, REACH + 60)); depth(far, L0, t, bigUnseen); farDone = state; }
    const evening = look.k[1] > 0.01; if (evening && !lampsOn) lightLamps();
    if (evening) for (const f of figures) for (let i = 0; i < f.group.n; i++) { const d = f.group.data, o = i * FLOATS; d[o + 21] = lampAt(d[o], d[o + 1] + 2.5, d[o + 2]); }
    const css = H / Math.max(1, canvas.clientHeight), zoom = H / (2 * tan * css);
    for (const f of figures) for (let i = 0; i < f.group.n; i++) { const d = f.group.data, o = i * FLOATS; d[o + 4] *= clamp((LEAST * Math.hypot(d[o] - v.eye[0], d[o + 1] - v.eye[1], d[o + 2] - v.eye[2])) / (265 * UNIT * zoom), 1, 1.5); }
    const L1 = lightView(v.at, clamp(v.dist * 0.75, 30, 150), light); for (const f of figures) if (f.group.n) { g.bindBuffer(g.ARRAY_BUFFER, f.live); g.bufferSubData(g.ARRAY_BUFFER, 0, f.group.data, 0, f.group.n * FLOATS); }
    depth(close, L1, t, unseen); g.useProgram(worldD.p); drawBoats(worldD, fleet); g.useProgram(folkD.p); g.uniformMatrix4fv(folkD.at('uVP'), false, L1); drawFolk(folkD, casts);
    g.bindFramebuffer(g.FRAMEBUFFER, null); g.viewport(0, 0, W, H); g.clear(g.DEPTH_BUFFER_BIT);
    const bind = (p: P, n: string, u: number, x: WebGLTexture) => { g.activeTexture(g.TEXTURE0 + u); g.bindTexture(g.TEXTURE_2D, x); g.uniform1i(p.at(n), u); };
    const use = (p: P) => { g.useProgram(p.p); g.uniformMatrix4fv(p.at('uVP'), false, VP); g.uniform1f(p.at('uT'), t); g.uniform3fv(p.at('uEye'), v.eye); for (const n of S.LOOK) g.uniform3fv(p.at('c_' + n), (look as unknown as Record<string, number[]>)[n]); g.uniform4fv(p.at('uK'), look.k); g.uniform4fv(p.at('uM2'), look.m); g.uniform4f(p.at('uHaze'), Math.max(420, v.dist), 0.0011 * Math.min(1, 520 / v.dist), W, H); bind(p, 'uN', 0, noise); bind(p, 'uSh', 1, far.t); bind(p, 'uShN', 2, close.t); g.uniformMatrix4fv(p.at('uL0'), false, L0); g.uniformMatrix4fv(p.at('uL1'), false, L1); g.uniform4f(p.at('uWorld'), WEST, NORTH, W1, H1); g.uniform1f(p.at('uA'), 1); };
    use(world); g.uniformMatrix4fv(world.at('uM'), false, I); g.bindVertexArray(vWorld); drawChunks(scene.chunks, VP, gone); drawBoats(world, fleet);
    const drawSigns = (list: number[]) => { let from = -1, to = -1; for (const i of list) { if (i === to) { to++; continue; } elements(from * 6, to * 6); from = i; to = i + 1; } elements(from * 6, to * 6); };
    use(card); bind(card, 'uAtlas', 3, atlas); g.bindVertexArray(vCard); drawSigns([...fixedSigns, ...scene.props.flatMap((p, i) => (shown[i] < 1 ? [] : p.cards))]);
    use(folk); drawFolk(folk);
    g.uniform2f(folk.at('uInk'), css, zoom); g.enable(g.CULL_FACE); g.cullFace(g.FRONT); drawFolk(folk, shells); g.disable(g.CULL_FACE); g.uniform2f(folk.at('uInk'), 0, 0);
    use(ground); bind(ground, 'uPaint', 3, paint); g.bindVertexArray(vGround); drawChunks(beds, VP, []);
    use(sea); bind(sea, 'uShore', 3, shore); g.bindVertexArray(vSea); g.drawArrays(g.TRIANGLE_STRIP, 0, 4);
    use(sky); const a = (tan * W) / H; g.uniform3f(sky.at('uR'), v.r[0] * a, v.r[1] * a, v.r[2] * a); g.uniform3f(sky.at('uU'), v.u[0] * tan, v.u[1] * tan, v.u[2] * tan); g.uniform3fv(sky.at('uF'), v.f); g.bindVertexArray(empty); g.drawArrays(g.TRIANGLES, 0, 3);
    drawFeet(VP);
    if (v.dist < 320 && shown[basin] === 1) { g.useProgram(dot.p); g.uniformMatrix4fv(dot.at('uVP'), false, VP); g.uniform1f(dot.at('uT'), t); g.uniform1f(dot.at('uPx'), H / (2 * tan)); g.uniform4fv(dot.at('uK'), look.k); g.bindVertexArray(vDrop); g.enable(g.BLEND); g.blendFunc(g.ONE, g.ONE_MINUS_SRC_ALPHA); g.depthMask(false); g.drawArrays(g.POINTS, 0, drops.length); g.depthMask(true); g.disable(g.BLEND); }
    if (look.m[0] > 0.12) {
      use(halo); g.uniform3fv(halo.at('uR'), v.r); g.uniform3fv(halo.at('uU'), v.u); g.uniform3fv(halo.at('uF'), v.f); g.bindVertexArray(vHalo);
      const now = `${grown.boat} ${grown.glow}`; if (gone.length || dimmed || now !== grew) { grew = now; thingHalos.forEach((h, i) => { const k = (owner.length + i) * 9 + 6; glowsNow[k] = glows[k] * grown[h.of]; }); owner.forEach((o, i) => { glowsNow[i * 9 + 6] = glows[i * 9 + 6] * (o < 0 ? 1 : shown[o]); }); g.bindBuffer(g.ARRAY_BUFFER, haloLive); g.bufferSubData(g.ARRAY_BUFFER, 0, glowsNow); dimmed = gone.length > 0; }
      g.enable(g.BLEND); g.blendFunc(g.ONE, g.ONE); g.depthMask(false); g.drawArraysInstanced(g.TRIANGLE_STRIP, 0, 4, owner.length + thingHalos.length); g.depthMask(true); g.disable(g.BLEND);
    }
    { g.useProgram(dot.p); g.uniformMatrix4fv(dot.at('uVP'), false, VP); g.uniform1f(dot.at('uT'), t); g.uniform1f(dot.at('uPx'), H / (2 * tan)); g.uniform4fv(dot.at('uK'), look.k); g.bindVertexArray(vMist); g.enable(g.BLEND); g.blendFunc(g.ONE, g.ONE_MINUS_SRC_ALPHA); g.depthMask(false); g.drawArrays(g.POINTS, 0, scene.mist.length); g.depthMask(true); g.disable(g.BLEND); }
    // What makes way: its depth first, so that only its front is mixed in.
    const twice = (f: () => void) => { g.colorMask(false, false, false, false); f(); g.colorMask(true, true, true, true); g.enable(g.BLEND); g.blendFunc(g.SRC_ALPHA, g.ONE_MINUS_SRC_ALPHA); f(); g.disable(g.BLEND); };
    const away = (p: Prop) => Math.hypot((p.box[0] + p.box[3]) / 2 - v.eye[0], (p.box[2] + p.box[5]) / 2 - v.eye[2]), faint = scene.props.map((p, i) => ({p, a: shown[i]})).filter((q) => q.a < 1 && q.a > 0.02 && inView(VP, q.p.box)).sort((a, b) => away(b.p) - away(a.p));
    for (const {p, a} of faint) { use(world); g.uniform1f(world.at('uA'), a); g.uniformMatrix4fv(world.at('uM'), false, I); g.bindVertexArray(vWorld); twice(() => elements(p.i0, p.i1)); if (p.cards.length) { use(card); g.uniform1f(card.at('uA'), a); bind(card, 'uAtlas', 3, atlas); g.bindVertexArray(vCard); twice(() => drawSigns(p.cards)); } }
    if (events) drawMarks(events, v, VP, tan);
  };
  return {draw, g, shown, triangles: () => figures.map((f) => [f.n / 3, f.group.n])};
};
