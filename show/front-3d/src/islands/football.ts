// 足球島: a sand pitch in front of a giant scallop shell, whose octopus holds up the ball.
import {frame, board, bunting, lin, octopus, oval, rnd, soccerBall} from './island';
import type {Island, Tools, V3} from './island';
const PITCH = {x: -2, z: 9, w: 46, d: 27}, STAND = {x: -1, z: -25}, ROW = {far: 45, r: 40, step: 3}, SEAT = (k: number) => 1.3 + k * 1.6, SNACK: [number, number] = [55, -3], HAMMOCKS: [number, number, number][] = [[30, 35, 0.15], [40, 28, -0.2], [47, 37, 0.5]];
const SAND = lin('#f3d59a'), SANDL = lin('#f9e2b2'), SANDD = lin('#e2b877'), SHELL = ['#ffd2cf', '#ff9f9a'].map(lin), SHELLIN = ['#fff0e6', '#ffc4bd'].map(lin), TILE = [lin('#ff8f7a'), lin('#ffe9c9')];
/** Middle of a seat in a row of the stand, relative to the island. */
const row = (k: number, a: number, back = 0): [number, number] => [STAND.x + Math.sin(a) * (ROW.r + k * ROW.step + back), STAND.z + ROW.far - Math.cos(a) * (ROW.r + k * ROW.step + back)];

export const football: Island = {
  isle: {id: 'football', name: '足球島', x: 205, z: 262, rx: 80, rz: 60, seed: 23, h: 4, bump: 0, open: true},
  pier: {dx: -34, length: 24}, origin: [192, 0], map: 'gate lockers trophy -|signup pitch stands snacks|pier practice hammocks -',
  place: ({cell, path, line, ring, seats, face}) => {
    cell('gate', '球門拱門', -52, 0, [-52, -14]);
    cell('lockers', '更衣小屋', -31, -13, [-35, -24], {benches: [[-24, -16, -0.7]]});
    cell('trophy', '獎盃亭', 38, -11, [40, -23], {benches: [[50, -15, -0.8]]});
    cell('signup', '報名處', -44, 20, [-50, 12], {spots: line('queue', -46, 15.5, 1.1, 2.4, 3)});
    cell('pitch', '沙灘球場', PITCH.x, 14, [PITCH.x, PITCH.z], {spots: [[-5, 0.5], [5, -0.5], [-0.8, -4.6], [0.8, 4.8], [-14, 5], [13, -6], [-20.5, 0], [20.5, 0]].map(([a, b]) => ['stand', PITCH.x + a, PITCH.z + b, face(a, b, 0, 0)])});
    cell('stands', '貝殼看台', 11, -9.5, [PITCH.x, PITCH.z], {spots: [[0, 7], [1, 6], [2, 5]].flatMap(([k, n]) => Array.from({length: n}, (_, i): ['sit', number, number, number, number] => { const a = (i / (n - 1) - 0.5) * 0.78 + k * 0.03, [x, z] = row(k, a, 0.1); return ['sit', x, z, -a, SEAT(k)]; }))});
    cell('snacks', '點心攤', 48, 7, SNACK, {serves: 'popcorn', spots: [...line('queue', 53, 1.6, -0.9, 2.5, 3), ...seats(57, 13, 3, 0.6, '#ff7d61')]});
    cell('pier', '碼頭', -34, 62, [-34, 110], {spots: [['fish', -38, 60, -Math.PI / 2], ['fish', -30, 63, Math.PI / 2]]});
    cell('practice', '練習沙坑', -7, 31, [-7, 39], {spots: ring('stand', -7, 38, 6.4, 1.9, 4.4, 3)});
    cell('hammocks', '傷兵吊床', 34, 27, [40, 34], {spots: HAMMOCKS.map(([x, z, a]) => ['sit', x, z, a, 1.5])});
    path(2.6, [[-34, 47], [-33, 34], [-36, 26], [-44, 20], [-52, 8], [-52, -4]]); path(2.4, [[-52, 0], [-42, -8], [-31, -12], [-20, -10], [0, -9], [18, -9.5], [38, -11]]); path(2.4, [[-36, 26], [-24, 26.5], [-7, 27.5], [16, 27], [34, 26]]); path(2.4, [[38, -11], [36, 0], [48, 7]]); path(2.4, [[36, 0], [29, 12], [28, 24]]); path(2.2, [[-29, -8], [-30, 8], [-33, 24]]);
  },
  build: (t: Tools) => {
    const {k, K, isle, thing, ghost, keep, plant, stool} = t, {m, cards, light, halo, glow, tree, bush, palm, lamp, flag, stall} = k, X = isle.x, Z = isle.z, gy = (x: number, z: number) => k.Y(isle, X + x, Z + z), at = (x: number, y: number, z: number): V3 => [X + x, gy(x, z) + y, Z + z];
    keep(PITCH.x, PITCH.z, 19); keep(-17, 9, 18); keep(13, 9, 18); keep(STAND.x, -28, 22); keep(-20, -26, 11); keep(20, -26, 11); keep(-36, -24, 9); keep(40, -23, 10); keep(-52, -6, 11); keep(-50, 12, 7); keep(...SNACK, 8); keep(-7, 38, 11); keep(38, 33, 13); keep(-19, 41, 9); for (const x of [-20, -8, 5, 17, 27]) keep(x, 29, 8); t.basics();

    // ---- 沙灘球場
    ghost(() => { const {x, z, w, d} = PITCH, y = gy(x, z) + 0.07, nx = 16, nz = 9, W = w + 7, D = d + 7, r = 6, edge = (a: number, b: number): [number, number] => { const cx = Math.max(-W / 2 + r, Math.min(W / 2 - r, a)), cz = Math.max(-D / 2 + r, Math.min(D / 2 - r, b)), l = Math.hypot(a - cx, b - cz); return l > r ? [cx + ((a - cx) * r) / l, cz + ((b - cz) * r) / l] : [a, b]; };
      for (let i = 0; i < nx; i++) for (let j = 0; j < nz; j++) { const p = (a: number, b: number): V3 => { const [u, v] = edge((a / nx - 0.5) * W, (b / nz - 0.5) * D); return [X + x + u, y, Z + z + v]; }; m.quad(p(i, j + 1), p(i + 1, j + 1), p(i + 1, j), p(i, j), i % 4 < 2 ? SAND : SANDL); }
      const L = (a: number, b: number, lw: number, ld: number) => m.box(X + x + a, y, Z + z + b, lw, 0.07, ld, K.white), ln = 0.42; for (const e of [-1, 1]) { L(0, e * d / 2, w + ln, ln); L(e * w / 2, 0, ln, d); L(e * (w / 2 - 6.5), 0, ln, 15); for (const b of [-7.5, 7.5]) L(e * (w / 2 - 3.25), b, 6.5, ln); } L(0, 0, ln, d);
      for (let i = 0; i < 32; i++) { const a = (i / 32) * 6.283, b = ((i + 1) / 32) * 6.283, q = (s: number, r1: number): V3 => [X + x + Math.sin(s) * r1, y + 0.08, Z + z + Math.cos(s) * r1]; m.quad(q(a, 4.9), q(b, 4.9), q(b, 4.48), q(a, 4.48), K.white); }
      for (let i = 0; i < 26; i++) { const a = (rnd(i + 60) - 0.5) * (w - 6), b = (rnd(i + 90) - 0.5) * (d - 4); oval(t, X + x + a, y + 0.03, Z + z + b, 0.55, 0.38, [[1, SANDD]], 8); } });
    ghost(() => soccerBall(t, at(PITCH.x, 1.05, PITCH.z), 0.95, 0.4, K.plumD, true));
    const net = (P: (a: number, b: number, e: number) => V3, w: number, h: number, d: number, n: number) => { const R = 0.055, top = d * 0.45; for (let i = 0; i <= n; i++) { const a = (i / n - 0.5) * w; m.tube([P(a, h, 0), P(a, h, -top), P(a, 0, -d)], R, K.white, 4); } for (let j = 1; j <= 5; j++) { const b = h * (1 - j / 5.5), e = -top - (d - top) * (j / 5.5); m.bar(P(-w / 2, b, e), P(w / 2, b, e), R, K.white, 4); for (const s of [-1, 1]) m.bar(P((s * w) / 2, b, 0), P((s * w) / 2, b, e), R, K.white, 4); } m.bar(P(-w / 2, h, -top), P(w / 2, h, -top), R * 1.6, K.white, 4); for (const s of [-1, 1]) for (const u of [0.35, 0.7]) m.bar(P((s * w) / 2, 0, -d * u), P((s * w) / 2, h, -Math.min(top, d * u)), R, K.white, 4); };
    for (const s of [-1, 1]) thing(() => { const f = frame(t, PITCH.x + s * PITCH.w / 2, PITCH.z, -s * Math.PI / 2), {at: p} = f, w = 11, h = 6; m.tube([p(-w / 2, -0.4, 0), p(-w / 2, h, 0)], 0.36, s < 0 ? K.coral : K.blue, 10); m.tube([p(w / 2, -0.4, 0), p(w / 2, h, 0)], 0.36, s < 0 ? K.coral : K.blue, 10); m.bar(p(-w / 2, h, 0), p(w / 2, h, 0), 0.36, K.white, 10); for (const e of [-1, 1]) m.ball(...p(e * w / 2, h, 0), 0.5, K.gold, 10); net(p, w, h, 4.4, 11); });
    const mast = (x: number, z: number) => thing(() => { const f = frame(t, x, z, Math.atan2(PITCH.x - x, PITCH.z - z)), {at: p} = f; m.lathe(...p(0, -0.5, 0), [[1.3, 0], [1.1, 1.5], [0.42, 2.1], [0.3, 19]], 10, (_, j) => (j < 1 ? K.plumD : K.tower)); f.box(0, 18.2, 0.2, 6.4, 4.4, 0.7, K.plumD); for (let i = 0; i < 6; i++) { const q = p(-2 + (i % 3) * 2, 19.4 + Math.floor(i / 3) * 1.9, 0.7); m.mat = 0.75; m.ball(...q, 0.78, K.cream, 10, 1, 1); m.mat = 0; } halo(p(0, 20.4, 1.4), 13, K.cream, 0.8); light(p(0, 15, 8), 46, K.cream, 9); });
    const M: [number, number][] = [[-28.5, -7.5], [24.5, -7.5], [-28.5, 27], [24.5, 27]].map(([x, z]) => [x, z > 0 ? z - 1 : z]); M.forEach(([x, z]) => { mast(x, z); keep(x, z, 4); });

    // ---- 貝殼看台
    // The seats are no prop: they never fade under those who sit on them.
    // Neighbours share their edges: overlapping tops of two colours flicker.
    { const f = frame(t, STAND.x, STAND.z), A = 0.62, N = 16; for (let r = 0; r < 4; r++) { const p = (i: number, y: number, side: number) => { const a = (i / N - 0.5) * 2 * A, R = ROW.r + (r + side / 2) * ROW.step; return f.at(Math.sin(a) * R, y, ROW.far - Math.cos(a) * R); }, h = SEAT(r), low = -0.5;
      for (let i = 0; i < N; i++) { const odd = (i + r) % 2, side = TILE[odd ? 0 : 1], j = i + 1; m.quad(p(i, low, -1), p(j, low, -1), p(j, h, -1), p(i, h, -1), side); m.quad(p(i, h, -1), p(j, h, -1), p(j, h, 1), p(i, h, 1), lin(odd ? '#ffb7a4' : '#fff4dc'));
        if (r === 3) m.quad(p(j, low, 1), p(i, low, 1), p(i, h, 1), p(j, h, 1), side); if (i === 0) m.quad(p(i, low, 1), p(i, low, -1), p(i, h, -1), p(i, h, 1), side); if (j === N) m.quad(p(j, low, -1), p(j, low, 1), p(j, h, 1), p(j, h, -1), side); } } }
    // The shell, its pearl and the keeper make way one by one: a box around all of them would reach over the seats.
    {
      const {at: p} = frame(t, STAND.x, STAND.z);
      // Fan of ribs, hollow towards the pitch
      const RIBS = 11, S = 6, U = 9, base = p(0, 2.2, -9.5), P = (g: number, u: number, back: number): V3 => { const a = (g / (RIBS * S) - 0.5) * 2 * 1.5, w = Math.abs(Math.sin((g / S) * Math.PI)), r = 26.5 * u * (1 - 0.09 * (1 - w) * u) * (1 - 0.1 * Math.abs(a / 1.5) ** 3), bulge = (w - 0.4) * 1.5 * u; return [base[0] + Math.sin(a) * r * 1.08, base[1] + Math.cos(a) * r, base[2] - 7.5 * Math.sin(u * 2.2) + 9 * u * u * Math.sin(a) ** 2 + 5.5 * u ** 4 - bulge - back]; };
      thing(() => {
        for (const back of [0, 0.7]) for (let g = 0; g < RIBS * S; g++) for (let j = 0; j < U; j++) { const u0 = j / U, u1 = (j + 1) / U, c = (back ? SHELL : SHELLIN)[Math.floor(g / S) % 2], q = [P(g, u0, back), P(g + 1, u0, back), P(g + 1, u1, back), P(g, u1, back)]; m.quad(q[0], q[1], q[2], q[3], j === U - 1 || j === 4 ? SHELL[1 - (back ? 1 : 0)] : c); }
        m.tube(Array.from({length: RIBS * S + 1}, (_, g) => P(g, 1, 0.35)), 0.62, K.gold, 8); for (let i = 1; i < RIBS; i++) m.tube(Array.from({length: U}, (_, j) => P(i * S, (j + 1) / U, -0.05)), 0.16, lin('#ff8f8a'), 5);
        for (let i = 0; i < RIBS; i++) { const q = P((i + 0.5) * S, 1.035, 0.35); glow(0.8, () => m.ball(...q, 0.62, i % 2 ? K.gold : K.mint, 10)); halo(q, 5.5, i % 2 ? K.gold : K.mint, 0.5, i); }
        { const q = P((RIBS * S) / 2, 0.72, -1.4); m.box(q[0], q[1] - 3.1, q[2] + 0.3, 14.4, 6.2, 0.5, K.plumD); cards.push({tex: 'ballSign', p: [q[0], q[1], q[2] + 0.62], w: 15, h: 6.24, yaw: 0}); }
      }, true, (x) => (Math.abs(x - X - STAND.x) < 12 ? 0 : Math.sign(x - X - STAND.x)));
      thing(() => { m.lathe(base[0], base[1] - 3.2, base[2] + 1.4, [[4, 0], [3.7, 2.4], [4.1, 2.9], [4.1, 3.7], [2.9, 4.1]], 24, (_, j) => (j < 1 ? K.coral : K.gold)); m.ball(base[0], base[1] + 2.6, base[2] + 1.4, 3.6, lin('#fff6f0'), 24); m.ball(base[0] - 1.2, base[1] + 4, base[2] + 4.2, 0.7, K.white, 10); });
      thing(() => {
        const top = P((RIBS * S) / 2, 1, 0), o = octopus(t, [top[0], top[1] + 4.6, top[2] - 0.4], 5.4, 0, 'happy'), b: V3 = [top[0], top[1] + 4.6 + 5.2 + 6.6, top[2] - 0.4]; soccerBall(t, b, 7.2, 0.3);
        for (const e of [-1, 1]) { m.tube([o(e * 0.78, -0.25, 0.2), o(e * 1.5, -0.1, 0.35), o(e * 1.85, 0.7, 0.45), o(e * 1.6, 1.55, 0.6), o(e * 1.28, 2.05, 0.62)], (u) => 1.45 - 0.7 * u, K.octo, 10); const h = o(e * 1.24, 2.12, 0.62); m.ball(...h, 1.7, K.gold, 14); for (const [a, c] of [[-0.6, 1.1], [0.15, 1.5], [0.85, 1.2]]) m.ball(h[0] - e * a, h[1] + c, h[2] + 0.2, 0.62, K.gold, 8); }
        m.lathe(top[0], top[1] + 8.1, top[2] - 0.4, [[3.9, 0], [3.7, 0.9]], 20, K.coral);
        light(p(0, 14, 10), 50, K.warm, 9); for (const e of [-1, 1]) light(p(e * 16, 10, 8), 40, K.pink, 7); light([b[0], b[1], b[2] + 14], 40, K.cream, 7);
      }, true);
    }
    for (const e of [-1, 1]) thing(() => { const [x, z] = row(1, e * 0.7), q = at(x, 0, z); flag(q[0], q[1] - 0.5, q[2], 13, 5.5, e < 0 ? K.coral : K.blue); });
    t.wire([X + M[0][0], gy(...M[0]) + 17, Z + M[0][1]], [X + M[1][0], gy(...M[1]) + 17, Z + M[1][1]], 3.4, 16, 0.42);
    for (const i of [0, 1]) thing(() => bunting(t, at(M[i][0], 10, M[i][1]), at(M[i + 2][0], 10, M[i + 2][1]), 1.8, [K.coral, K.gold, K.mint, K.blue], 1.15));

    // ---- 球門拱門
    { const f = frame(t, -52, -6), {at: p} = f, w = 17, h = 12; thing(() => { for (const e of [-1, 1]) { for (let j = 0; j < 6; j++) m.bar(p((e * w) / 2, -0.5 + j * 2.1, 0), p((e * w) / 2, 1.6 + j * 2.1, 0), 0.75, j % 2 ? K.coral : K.white, 14); m.ball(...p((e * w) / 2, h + 0.1, 0), 1.25, K.gold, 14); flag(...p((e * w) / 2, h + 1, 0), 6.5, 5, e < 0 ? K.mint : K.gold); } for (let i = 0; i < 8; i++) m.bar(p(-w / 2 + (i * w) / 8, h, 0), p(-w / 2 + ((i + 1) * w) / 8, h, 0), 0.75, i % 2 ? K.coral : K.white, 14); octopus(t, p(0, h + 3.2, 0), 2.9, 0, 'open'); });
      ghost(() => { for (let i = 0; i <= 14; i++) { const a = (i / 14 - 0.5) * w; m.tube([p(a, h, 0), p(a, h - 0.9, -3), p(a, h - 3.4, -6)], 0.07, K.white, 4); } for (const [b, e] of [[h - 0.5, -1.6], [h - 0.9, -3], [h - 2.1, -4.5], [h - 3.4, -6]]) m.bar(p(-w / 2, b, e), p(w / 2, b, e), 0.07, K.white, 4); for (const e of [-1, 1]) for (let j = 1; j < 5; j++) m.bar(p((e * w) / 2, h - 0.4 - j * 0.8, 0), p((e * w) / 2, h - 3.4, -6), 0.05, K.white, 4); });
      thing(() => { for (const e of [-1, 1]) m.bar(p((e * w) / 2, -0.5, -6), p((e * w) / 2, h - 3.4, -6), 0.3, K.woodD, 8); }); for (let i = 0; i < 7; i++) { const q = p(-w / 2 + 1.2 + i * 2.43, h - 1.6 - (i % 2) * 1.2, -3.2 - (i % 2) * 1.5); glow(0.8, () => m.ball(...q, 0.34, K.warm, 8)); halo(q, 3, K.warm, 0.4, i); } light(p(0, 8, 3), 32, K.warm, 8); }

    // ---- 更衣小屋
    thing(() => { const f = frame(t, -36, -24, 0.12), {at: p, box} = f, cols = [K.coral, K.mint, K.gold, K.blue, K.pink, K.lilac]; box(0, -1, 0, 18, 1.5, 11, K.woodD, K.wood); box(0, 0.5, -4.6, 16.4, 8, 0.7, K.cream); for (const e of [-1, 1]) { box(e * 8, 0.5, -1.2, 0.7, 8, 7.4, K.cream); box(e * 8, 0.5, 4.2, 0.9, 8, 0.9, K.woodD); }
      for (let i = 0; i < 6; i++) { const a = -4.6 + i * 2; box(a, 0.5, -3.3, 1.86, 6, 1.9, cols[i]); box(a + 0.55, 3.2, -2.3, 0.2, 0.7, 0.16, K.cream); for (const h of [5, 5.45, 5.9]) box(a, h, -2.33, 1, 0.16, 0.06, K.plumD); } for (const e of [-1, 1]) for (let i = 0; i < 8; i++) { const x0 = -9.6 + i * 2.4, q = (a: number, b: number, z: number) => p(a, b, z); m.quad(q(x0, 8, e * 6.6), q(x0 + 2.4, 8, e * 6.6), q(x0 + 2.4, 11.8, 0), q(x0, 11.8, 0), i % 2 ? K.blue : K.white); m.quad(q(x0, 7.4, e * 6.65), q(x0 + 2.4, 7.4, e * 6.65), q(x0 + 2.4, 8, e * 6.6), q(x0, 8, e * 6.6), i % 2 ? K.blue : K.white); } for (const e of [-1, 1]) m.tri(p(e * 8.2, 8, 5), p(e * 8.2, 8, -5), p(e * 8.2, 11.2, 0), K.cream); m.bar(p(-9.8, 11.9, 0), p(9.8, 11.9, 0), 0.4, K.gold, 8);
      box(-4.4, 1.5, 0.2, 7, 0.4, 1.6, K.wood); for (const a of [-7.2, -1.6]) box(a, 0.5, 0.2, 0.4, 1, 1.4, K.woodD); f.sign('tactics', 11.6, 3.4, 4.4, 5.8, 4.5, 0.4, -0.2); box(11.6, 1.2, 4.4, 5.6, 4.3, 0.36, K.woodD, undefined, -0.2); for (const e of [-2.4, 2.4]) m.bar(p(11.6 + e, -0.5, 4.2 + e * 0.2), p(11.6 + e, 2, 4.2 + e * 0.2), 0.2, K.woodD, 6); for (const [a, e] of [[4.4, 1], [5.8, 1.6], [5, 2.6]]) soccerBall(t, p(a, 1.25, e), 0.75, a, K.plumD, false); light(p(0, 5, 5), 28, K.warm, 7); glow(0.7, () => m.ball(...p(0, 7.3, 3), 0.5, K.warm, 8)); halo(p(0, 7.3, 3), 5, K.warm, 0.5); });

    // ---- 獎盃亭
    thing(() => { const f = frame(t, 40, -23), {at: p} = f; for (let i = 0; i < 3; i++) m.lathe(...p(0, -0.6 + i * 0.6, 0), [[8 - i, 0], [8 - i, 0.62], [0, 0.62]], 28, i % 2 ? K.cream : K.light); for (let i = 0; i < 6; i++) { const a = ((i + 0.5) / 6) * 6.283, q = p(Math.sin(a) * 5.4, 1.2, Math.cos(a) * 5.4); m.lathe(...q, [[0.75, 0], [0.75, 0.5], [0.5, 0.7], [0.45, 10.2], [0.8, 10.8], [0.8, 11.2]], 12, K.white); } m.lathe(...p(0, 12.4, 0), [[6.7, 0], [6.7, 0.9], [6.2, 1.1]], 28, K.gold); m.lathe(...p(0, 13.4, 0), [[6.3, 0], [5.6, 2.3], [3.8, 4.3], [1.6, 5.4], [0, 5.6]], 20, (a) => (a % 4 < 2 ? K.mint : K.cream)); m.ball(...p(0, 19.6, 0), 0.95, K.gold, 12);
      const c = p(0, 1.2, 0); m.lathe(...c, [[1.9, 0], [1.7, 1.7], [0, 1.7]], 16, K.plum); m.mat = 0.12; m.lathe(c[0], c[1] + 1.7, c[2], [[1.2, 0], [1, 0.5], [0.35, 0.9], [0.4, 2.2], [1.6, 3], [2.1, 4.4], [2.2, 6], [1.95, 6], [1.7, 4.6], [0, 3.8]], 24, K.gold); for (const e of [-1, 1]) m.tube([[0, 5.6], [1.2, 5.7], [1.5, 4.6], [0.6, 3.6], [-0.3, 3.3]].map(([a, b]): V3 => [c[0] + e * (2 + a), c[1] + 1.7 + b, c[2]]), 0.26, K.gold, 8); m.mat = 0; { const q: V3 = [c[0], c[1] + 6, c[2] + 2.05]; m.ball(q[0], q[1], q[2], 0.8, K.octo, 12, 0.95, 0.5); for (const e of [-1, 1]) m.ball(q[0] + e * 0.3, q[1], q[2] + 0.4, 0.11, K.ink, 6); } light(p(0, 8, 5), 30, K.gold, 9); halo(p(0, 6, 1), 8, K.gold, 0.5); });

    // ---- 報名處、點心攤
    const counter = (x: number, z: number, yaw: number, c: V3, tex: string) => { stall(X + x, Z + z, gy(x, z), c, yaw); thing(() => { const f = frame(t, x, z, yaw); f.box(0, 6.7, -0.3, 7, 2.9, 0.36, K.woodD); f.sign(tex, 0, 8.15, -0.3, 7.2, 3.1, 0.4); }); return frame(t, x, z, yaw); };
    { const f = counter(-50, 12, 0.35, K.lilac, 'signup'), p = f.at; thing(() => { f.box(-0.8, 2, 0.6, 1.8, 0.08, 1.2, K.white); soccerBall(t, p(1.7, 2.55, 0.4), 0.6, 0, K.plumD, false); m.lathe(...p(-2.2, 2, 0.3), [[0.45, 0], [0.45, 0.7], [0, 0.7]], 10, K.gold); }); }
    { const f = counter(...SNACK, -0.5, K.red, 'snacks'), p = f.at; thing(() => { for (let i = 0; i < 12; i++) m.ball(...p(-1.8 + (i % 4) * 0.62, 2.35 + Math.floor(i / 4) * 0.34, 0.7 - (i % 2) * 0.4), 0.42, i % 3 ? lin('#fff1b8') : K.gold, 6); for (let i = 0; i < 3; i++) m.lathe(...p(1.1 + i * 0.6, 2, 0.8), [[0.22, 0], [0.3, 0.9], [0, 0.9]], 8, [K.coral, K.mint, K.blue][i]); const b = p(6.2, 0, 0.4); m.lathe(b[0], b[1] - 0.3, b[2], [[1.3, 0], [1.9, 4.4], [0, 4.4]], 12, (a) => (a % 2 ? K.white : K.red), true); for (let i = 0; i < 9; i++) m.ball(b[0] + Math.sin(i * 2.4) * 1.2 * Math.sqrt(i / 9), b[1] + 4.5 + (9 - i) * 0.12, b[2] + Math.cos(i * 2.4) * 1.2 * Math.sqrt(i / 9), 0.72, i % 3 ? lin('#fff1b8') : K.gold, 8); }); }
    t.spots.filter((s) => s.kind === 'sit' && s.h === 1.25).forEach((s) => thing(() => stool(s.x, k.Y(isle, s.x, s.z), s.z)));

    // ---- 練習沙坑
    ghost(() => { const y = gy(-7, 38) + 0.06; oval(t, X - 7, y, Z + 39, 13.5, 6.6, [[0.72, SANDL], [0.9, SAND], [1, SANDD]], 32, 0.05); for (const [a, b] of [[-13, 38.5], [-6.5, 41], [0, 37.5]]) for (const e of [-0.55, 0.55]) oval(t, X + a + e, y + 0.04, Z + b, 0.75, 0.95, [[1, SANDD]], 12); });
    thing(() => { for (let i = 0; i < 5; i++) { const q = at(-17 + i * 2.6, 0, 43 - (i % 2)); m.lathe(...q, [[0.85, 0], [0.85, 0.2], [0.55, 0.25], [0.12, 1.9], [0, 1.9]], 10, (_, j) => (j < 2 ? K.coral : j === 2 ? K.coral : K.white)); } for (const [a, b] of [[-10, 36.8], [-3.6, 39.6], [2.8, 41], [-14.6, 40]]) soccerBall(t, at(a, 0.85, b), 0.8, a, K.plumD, false); }); board(t, 7.5, 39, 'kick', 7.4, 3.2, -0.2, 1.5);

    // ---- 傷兵吊床
    HAMMOCKS.forEach(([x, z, yaw], i) => { const f = frame(t, x, z, yaw), {at: p} = f, c = [K.coral, K.mint, K.gold][i]; thing(() => { for (const e of [-1, 1]) { m.tube([p(e * 5.4, -0.6, 0), p(e * 5.7, 6.4, 0)], 0.38, K.woodD, 8); m.ball(...p(e * 5.7, 6.5, 0), 0.55, K.gold, 8); } }); ghost(() => { const n = 12, H = (u: number) => 1.2 + 3.6 * (2 * u - 1) ** 4 + 0.7 * (2 * u - 1) ** 2, S = (u: number, v: number): V3 => p((u - 0.5) * 9, H(u) + v * v * 0.7, v * 1.9 * (1 - 0.75 * Math.abs(2 * u - 1) ** 3)); for (let j = 0; j < n; j++) for (const v of [-1, -0.5, 0, 0.5]) m.quad(S(j / n, v), S((j + 1) / n, v), S((j + 1) / n, v + 0.5), S(j / n, v + 0.5), j % 2 ? K.cream : c); for (const e of [0, 1]) m.bar(S(e, 0), p((e - 0.5) * 11.3, 5.9, 0), 0.12, K.cream, 5); }); }); board(t, 25, 30.5, 'hammock', 7, 3, 0.2, 1.5);
    thing(() => { const p = at(52, 0, 29); m.box(p[0], p[1], p[2], 3, 2.1, 2, K.white, -0.4); for (const [w, h] of [[1.3, 0.42], [0.42, 1.3]]) m.box(p[0] - 0.4, p[1] + 1.05 - h / 2, p[2] + 0.95, w, h, 0.12, K.red, -0.4); });

    // ---- 其他
    board(t, -19, 42, 'ballSign', 14.5, 6, 0.06, 1.7);
    for (const [x, z] of [[-40, 28], [-42, 3], [-22, -13.5], [30, -15], [33, 5], [44, 18], [12, 32], [-27, 38]]) { lamp(X + x, gy(x, z), Z + z, 6.6); keep(x, z, 3); }
    for (const [x, z, c] of [[-21, 48.5, K.mint], [22, 45, K.coral], [58, 28, K.blue]] as [number, number, V3][]) { keep(x, z, 5); thing(() => { const p = at(x, 0, z); m.bar([p[0], p[1] - 0.6, p[2]], [p[0] + 0.7, p[1] + 7, p[2]], 0.16, K.woodD, 6); m.mat = -1; m.lathe(p[0] + 0.65, p[1] + 5.8, p[2], [[4, 0], [2.5, 1.1], [0.1, 1.8]], 12, (a) => (a % 2 ? K.white : c), true); m.mat = 0; m.box(p[0] - 1.6, p[1] + 0.05, p[2] + 0.6, 2.4, 0.16, 5, c, 0.2, K.white); }); }
    plant(120, 7100, 0.34, 0.8, (x, y, z, i) => (i % 5 < 3 ? palm(x, y - 0.3, z, 0.75 + rnd(i) * 0.4, i) : i % 5 === 3 ? tree(x, y, z, 0.8 + rnd(i) * 0.4, i) : bush(x, y, z, 0.7 + rnd(i) * 0.4, i)), 1.8); t.flowers(60, 7400);
    plant(26, 7600, 0.86, 0.95, (x, y, z, i) => (i % 3 ? m.ball(x, y, z, 0.6 + rnd(i) * 0.9, K.rock, 8, 0.6) : m.ball(x, y + 0.1, z, 0.55, [K.pink, K.cream, K.coral][i % 3], 8, 0.5)), 1);
  },
};
