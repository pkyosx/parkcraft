import React from 'react';
import {GROUND_THEME, SHORE_THEME} from './tokens';
import type {GroundColors, GroundKind, ShoreTheme, TimeOfDay} from './tokens';

/** 一格地面的大小（1920 寬的畫面為準） */
export const TILE_W = 425;
export const TILE_H = 235;
/** 島的邊緣往外伸出的寬度 */
export const SHORE_WIDTH = 60;
/** 內角佔的邊長；有內角的那一端，直邊要縮短這個長度（trim） */
export const SHORE_INNER = 84;
/** 相鄰兩塊互相蓋住的寬度，縮放成非整數大小時才不會露出細縫 */
const BLEED = 0.75;
/** 上層的顏色多蓋一點，才會蓋住下層邊緣的反鋸齒 */
const OVER = 2.5;
const r1 = (n: number) => Math.round(n * 10) / 10;
/** 整數亂數：同一個種子在伺服器端與瀏覽器端結果完全相同 */
const rng = (seed: number) => { let a = Math.imul(Math.floor(seed) + 1, 0x9e3779b1) >>> 0; return () => { a = (a + 0x6d2b79f5) >>> 0; let t = Math.imul(a ^ (a >>> 15), a | 1); t ^= t + Math.imul(t ^ (t >>> 7), t | 61); return ((t ^ (t >>> 14)) >>> 0) / 4294967296; }; };

export type Side = 'n' | 'e' | 's' | 'w';
export type Corner = 'ne' | 'se' | 'sw' | 'nw';
export const SIDES: Side[] = ['n', 'e', 's', 'w'];
export const CORNERS: Corner[] = ['ne', 'se', 'sw', 'nw'];

// ── A1 地面塊 ──
const oval = (x: number, y: number, rx: number, ry: number) => `M${r1(x - rx)} ${r1(y)}a${r1(rx)} ${r1(ry)} 0 1 0 ${r1(rx * 2)} 0a${r1(rx)} ${r1(ry)} 0 1 0 ${r1(-rx * 2)} 0Z`;
/** 跨在邊界上的半個橢圓；鄰居畫另外一半，合起來是完整的 */
const half = (s: Side, p: number, along: number, deep: number) => {
  const a = r1(p - along), b = r1(p + along), l = r1(along), d = r1(deep), B = OVER;
  if (s === 'w') return `M${-B} ${a}H0A${d} ${l} 0 0 1 0 ${b}H${-B}Z`;
  if (s === 'e') return `M${TILE_W + B} ${a}H${TILE_W}A${d} ${l} 0 0 0 ${TILE_W} ${b}H${TILE_W + B}Z`;
  if (s === 'n') return `M${a} ${-B}V0A${l} ${d} 0 0 0 ${b} 0V${-B}Z`;
  return `M${a} ${TILE_H + B}V${TILE_H}A${l} ${d} 0 0 1 ${b} ${TILE_H}V${TILE_H + B}Z`;
};
/** 一列石板或木板；flatL、flatR 是跨到隔壁格的那一端 */
const slab = (x0: number, x1: number, y0: number, y1: number, r: number, flatL: boolean, flatR: boolean) => {
  const a = r1(x0), b = r1(x1);
  return `M${flatL ? -OVER : a + r} ${y0}H${flatR ? TILE_W + OVER : b - r}${flatR ? `V${y1}` : `Q${b} ${y0} ${b} ${y0 + r}V${y1 - r}Q${b} ${y1} ${b - r} ${y1}`}H${flatL ? -OVER : a + r}${flatL ? '' : `Q${a} ${y1} ${a} ${y1 - r}V${y0 + r}Q${a} ${y0} ${a + r} ${y0}`}Z`;
};
const ROWS = 5, ROW_H = TILE_H / ROWS;
type EdgeSeeds = [number, number, number, number];
type Art = {a: string; b: string; c: string; line: string; dotA: string; dotB: string};

const softArt = (kind: 'grass' | 'sand', seed: number, edges: EdgeSeeds): Art => {
  const R = rng(seed * 7 + (kind === 'grass' ? 11 : 503)), at = (m: number, n: number, lo = m) => lo + R() * (n - lo - m), o: Art = {a: '', b: '', c: '', line: '', dotA: '', dotB: ''};
  // 邊界上的色塊只由該邊的種子決定，所以兩邊的鄰居畫出來一定對得上；負數代表鄰居不同，不畫
  SIDES.forEach((s, i) => { if (edges[i] < 0) return; const E = rng(edges[i] * 13 + (i % 2 ? 71 : 29) + (kind === 'grass' ? 0 : 1000)), L = i % 2 ? TILE_H : TILE_W, p = L * (0.32 + E() * 0.36), along = i % 2 ? 11 + E() * 8 : 24 + E() * 26, deep = i % 2 ? 26 + E() * 20 : 11 + E() * 8; o[E() < 0.6 ? 'a' : 'b'] += half(s, p, along, deep); });
  for (let i = 0; i < 4; i++) { const x = at(80, TILE_W), y = at(44, TILE_H), w = 22 + R() * 30; o[i % 2 ? 'b' : 'a'] += oval(x, y, w, w * 0.42) + oval(x + w * 0.6, y + 7, w * 0.6, w * 0.3); }
  if (kind === 'grass') {
    for (let i = 0; i < 9; i++) o.line += `M${r1(at(16, TILE_W) - 5)} ${r1(at(22, TILE_H))}l3.5 7l1.5 -11l1.5 11l3.5 -7`;
    for (let i = 0, n = 2 + Math.floor(R() * 4); i < n; i++) { const x = at(24, TILE_W), y = at(24, TILE_H); o.dotA += [[-4, 0], [4, 0], [0, -4], [0, 4]].map(([a, b]) => oval(x + a, y + b, 3.4, 3.4)).join(''); o.dotB += oval(x, y, 2.6, 2.6); }
  } else {
    for (let i = 0; i < 6; i++) o.line += `M${r1(at(50, TILE_W, 16))} ${r1(at(18, TILE_H))}q7 -6 14 0t14 0`;
    for (let i = 0; i < 12; i++) { const x = at(10, TILE_W), y = at(10, TILE_H); o.line += `M${r1(x)} ${r1(y)}h.1`; }
    for (let i = 0; i < 2; i++) o.dotA += oval(at(16, TILE_W), at(16, TILE_H), 4.6, 3.4);
    if (R() < 0.6) { const x = r1(at(24, TILE_W)), y = r1(at(24, TILE_H)); o.dotB = `M${x} ${y}l-8 -9q1 -5 5 -3q3 -4 6 0q4 -2 5 3Z`; }
  }
  return o;
};
const TONES = ['a', 'b', 'c'] as const;
const hardArt = (kind: 'stone' | 'wood', seed: number, edges: EdgeSeeds): Art => {
  const R = rng(seed * 7 + (kind === 'stone' ? 1201 : 2203)), o: Art = {a: '', b: '', c: '', line: '', dotA: '', dotB: ''}, stone = kind === 'stone';
  // 跨過左右邊界的那一塊：長度與顏色由邊的種子決定
  const cross = (n: number) => { const E = rng(n * 13 + (stone ? 311 : 733)); return Array.from({length: ROWS}, () => ({left: 26 + E() * 40, right: 26 + E() * 40, tone: TONES[Math.floor(E() * 3)]})); };
  const east = cross(edges[1]), west = cross(edges[3]);
  for (let r = 0; r < ROWS; r++) {
    const y0 = r1(r * ROW_H + (stone ? 2.5 : 1.5)), y1 = r1((r + 1) * ROW_H - (stone ? 2.5 : 1.5)), g = stone ? 2.5 : 1.2, rad = stone ? 8 : 2;
    if (stone) {
      const from = west[r].right, to = TILE_W - east[r].left, n = 4, cut = Array.from({length: n + 1}, (_, i) => from + ((to - from) * (i + (i && i < n ? (R() - 0.5) * 0.5 : 0))) / n);
      o[west[r].tone] += slab(0, from - g, y0, y1, rad, true, false); o[east[r].tone] += slab(to + g, TILE_W, y0, y1, rad, false, true);
      for (let i = 0; i < n; i++) o[TONES[Math.floor(R() * 3)]] += slab(cut[i] + g, cut[i + 1] - g, y0, y1, rad, false, false);
      if (R() < 0.45) o.line += `M${r1(60 + R() * 300)} ${r1(y0 + 9)}l6 7l-3 6l5 6`;
    } else {
      // 每列一個接頭：左段接左鄰、右段接右鄰
      const x = r1(90 + R() * (TILE_W - 180));
      o[west[r].tone] += slab(0, x - g, y0, y1, rad, true, false); o[east[r].tone] += slab(x + g, TILE_W, y0, y1, rad, false, true);
      o.dotA += [[-9, 13], [-9, 34], [9, 13], [9, 34]].map(([a, b]) => oval(x + a, r * ROW_H + b, 2.2, 2.2)).join('');
      for (let i = 0; i < 2; i++) { const gx = i ? x + 24 + R() * 12 : 12 + R() * 10, room = (i ? TILE_W - 12 : x - 20) - gx, l = Math.min(room, 40 + R() * 70); if (l > 14) o.line += `M${r1(gx + R() * (room - l))} ${r1(r * ROW_H + 13 + R() * 21)}h${r1(l)}`; }
    }
  }
  if (stone) for (let i = 0; i < 2; i++) { const x = 40 + R() * (TILE_W - 80), y = ROW_H * (1 + Math.floor(R() * 4)); o.dotA += oval(x, y, 9, 4) + oval(x + 9, y + 1, 6, 3); }
  return o;
};

export type GroundTileProps = {
  /** 這一格的底部中央 */ x?: number; y?: number; kind?: GroundKind; mode?: TimeOfDay;
  /** 花樣種子（整數）；不同種子的地面塊可以任意相接 */ seed?: number;
  /** 上、右、下、左四條邊的種子，預設全是 0。想讓接縫處也有變化時，相鄰兩格共用的邊給同一個數字；-1 是鄰居不同材質，邊上不放色塊 */ edges?: EdgeSeeds;
  colors?: Partial<GroundColors>;
};
/** 地面塊 425×235：正上方看的平面，四邊無縫。最多 7 個節點 */
export const GroundTile: React.FC<GroundTileProps> = React.memo(({x = 0, y = 0, kind = 'grass', mode = 'day', seed = 1, edges, colors}) => {
  const [n, e, s, w] = edges ?? [0, 0, 0, 0];
  const o = React.useMemo(() => (kind === 'grass' || kind === 'sand' ? softArt(kind, seed, [n, e, s, w]) : hardArt(kind, seed, [n, e, s, w])), [kind, seed, n, e, s, w]), k = {...GROUND_THEME[mode][kind], ...colors};
  return (
    <g transform={`translate(${x - TILE_W / 2} ${y - TILE_H})`}>
      <rect x={-BLEED} y={-BLEED} width={TILE_W + BLEED * 2} height={TILE_H + BLEED * 2} fill={k.base} />
      {TONES.map((q) => o[q] && <path key={q} d={o[q]} fill={k[q]} />)}
      {o.line && <path d={o.line} fill="none" stroke={k.line} strokeWidth={kind === 'grass' ? 2.4 : 3} strokeLinecap="round" strokeLinejoin="round" />}
      {o.dotA && <path d={o.dotA} fill={k.dotA} />}{o.dotB && <path d={o.dotB} fill={k.dotB} />}
    </g>
  );
});
GroundTile.displayName = 'GroundTile';

// ── 邊的共用幾何：t 沿著邊走（上下邊由左到右、左右邊由上到下），d 往外伸 ──
type Pt = [number, number];
const onSide = (s: Side, w: number, h: number) => (t: number, d: number): Pt => (s === 'n' ? [t - w / 2, -h - d] : s === 's' ? [t - w / 2, d] : s === 'e' ? [w / 2 + d, t - h] : [-w / 2 - d, t - h]);
const P = ([a, b]: Pt) => `${r1(a)} ${r1(b)}`;
/** 起伏的線：頭尾都回到 base，而且是平的，所以每一塊都能接上；回傳 [起點, 其餘的曲線] */
const wave = (to: (t: number, d: number) => Pt, a: number, b: number, base: number, amp: number, len: number, back = false): [string, string] => {
  const n = Math.max(1, Math.round((b - a) / len)) * 2, st = (b - a) / n; let d = '';
  const at = (i: number) => base + (i % 2 ? amp : 0), T = (i: number) => a + st * i;
  for (let q = 0; q < n; q++) { const i = back ? n - q : q, j = back ? i - 1 : i + 1, m = (T(i) + T(j)) / 2; d += `C${P(to(m, at(i)))} ${P(to(m, at(j)))} ${P(to(T(j), at(j)))}`; }
  return [P(to(back ? b : a, base)), d];
};
const SAND = 30, WET = 6, DROP = 12, SHALLOW = 16, LINE = 8, INSET = 8, ROUND = 46;

type ShoreBase = {/** 所屬那一格的底部中央，和 GroundTile 用同一個座標 */ x?: number; y?: number; /** 格子大小 */ w?: number; h?: number; mode?: TimeOfDay; /** 秒數，浪花的粗細會慢慢變化；不給就靜止 */ time?: number; theme?: Partial<ShoreTheme>};
const foamWidth = (time: number) => r1(3.4 + 1.4 * Math.sin(time * 1.6));
const Layers: React.FC<ShoreBase & {shallow: string; line: string; face?: string; wet: string; sand: string}> = ({x = 0, y = 0, mode = 'day', time = 0, theme, shallow, line, face, wet, sand}) => {
  const k = {...SHORE_THEME[mode], ...theme};
  return <g transform={`translate(${x} ${y})`}><path d={shallow} fill={k.shallow} /><path className="op-foam" d={line} fill="none" stroke={k.foam} strokeWidth={foamWidth(time)} />{face && <path d={face} fill={k.face} />}<path d={wet} fill={k.wet} /><path d={sand} fill={k.sand} /></g>;
};

export type ShoreEdgeProps = ShoreBase & {/** 島的哪一邊靠海；只有下緣（s）看得到厚度 */ side?: Side; /** 起點、終點遇到內角時設 true，會縮短 SHORE_INNER。起點是上下邊的左端、左右邊的上端 */ trim?: [boolean, boolean]};
/** 島的直邊：(x, y) 給靠海那一格地面的位置 */
export const ShoreEdge: React.FC<ShoreEdgeProps> = React.memo(({side = 's', trim = [false, false], ...p}) => {
  const {w = TILE_W, h = TILE_H} = p, to = onSide(side, w, h), a = trim[0] ? SHORE_INNER : 0, b = (side === 'n' || side === 's' ? w : h) - (trim[1] ? SHORE_INNER : 0), z = side === 's' ? DROP : 0;
  const A = a - BLEED, B = b + BLEED, A2 = a - OVER * 2, B2 = b + OVER * 2, box = (d1: number, o: number) => `M${P(to(a - o, 0))}L${P(to(b + o, 0))}L${P(to(b + o, d1))}L${P(to(a - o, d1))}Z`;
  const [s0, s1] = wave(to, a, b, SAND + z + SHALLOW, 5, 106), [f0, f1] = wave(to, a, b, SAND + z + LINE, 4, 71), [i0, i1] = wave(to, a, b, -INSET, -5, 85);
  return <Layers {...p} shallow={`M${P(to(A, 0))}L${P(to(A, SAND + z + SHALLOW))}L${s0}${s1}L${P(to(B, SAND + z + SHALLOW))}L${P(to(B, 0))}Z`} line={`M${P(to(A, SAND + z + LINE))}L${f0}${f1}L${P(to(B, SAND + z + LINE))}`}
    face={z ? box(SAND + z, OVER) : undefined} wet={box(SAND, OVER * 1.5)} sand={`M${P(to(A2, SAND - WET))}L${P(to(A2, -INSET))}L${i0}${i1}L${P(to(B2, -INSET))}L${P(to(B2, SAND - WET))}Z`} />;
});
ShoreEdge.displayName = 'ShoreEdge';

/** 以某個頂點為原點：u 往右或往左、v 往下或往上，都是往海的方向為正 */
const quad = (ox: number, oy: number, c: Corner) => { const e = c[1] === 'e' ? 1 : -1, s = c[0] === 's' ? 1 : -1; return (u: number, v: number) => `${r1(ox + e * u)} ${r1(oy + s * v)}`; };
export type ShoreCornerProps = ShoreBase & {
  /** outer 外角（島往外凸）、inner 內角（島往內凹） */ type?: 'outer' | 'inner';
  /** 外角：這一格地面的哪個角。內角：海那一格的哪個角，例如 nw 是上面與左邊都是陸地 */ corner?: Corner;
};
/** 島的轉角。外角的 (x, y) 給陸地那一格的位置，內角的 (x, y) 給海那一格的位置 */
export const ShoreCorner: React.FC<ShoreCornerProps> = React.memo(({type = 'outer', corner = 'se', ...p}) => {
  const {w = TILE_W, h = TILE_H} = p, ox = corner[1] === 'e' ? w / 2 : -w / 2, oy = corner[0] === 's' ? 0 : -h, b = BLEED;
  if (type === 'outer') {
    const q = quad(ox, oy, corner), z = corner[0] === 's' ? DROP : 0, cw = (corner === 'se' || corner === 'nw') ? 1 : 0;
    const arc = (r: number, drop: number, o = b) => `${q(r, -o)}L${q(r, drop)}A${r} ${r} 0 0 ${cw} ${q(0, r + drop)}L${q(-o, r + drop)}`, pie = (r: number, drop: number, o = b) => `M${q(-o, -o)}L${arc(r, drop, o)}Z`;
    return <Layers {...p} shallow={pie(SAND + SHALLOW, z)} line={`M${arc(SAND + LINE, z)}`} face={z ? pie(SAND, z, OVER) : undefined} wet={pie(SAND, 0, OVER * 1.5)}
      sand={`${pie(SAND - WET, 0, OVER * 2)}M${q(b, b)}L${q(-ROUND - INSET, b)}L${q(-ROUND - INSET, -INSET)}A${ROUND} ${ROUND} 0 0 ${1 - cw} ${q(-INSET, -ROUND - INSET)}L${q(b, -ROUND - INSET)}Z`} />;
  }
  // 內角：往海的方向和外角相反，所以把方向反過來
  const flip = {ne: 'sw', se: 'nw', sw: 'ne', nw: 'se'} as const, q = quad(ox, oy, flip[corner]), z = corner[0] === 'n' ? DROP : 0, E = SHORE_INNER + OVER * 2;
  const bend = (d: number, r: number, drop: number, E = SHORE_INNER + b) => `${q(E, d + drop)}L${q(d + r, d + drop)}Q${q(d, d + drop)} ${q(d, d + drop + r)}L${q(d, E)}`, fill = (d: number, r: number, drop: number, o = b) => `M${q(0, 0)}L${q(SHORE_INNER + o, 0)}L${bend(d, r, drop, SHORE_INNER + o)}L${q(0, SHORE_INNER + o)}Z`;
  return <Layers {...p} shallow={fill(SAND + SHALLOW, 24, z)} line={`M${bend(SAND + LINE, 30, z)}`} face={z ? fill(SAND, 36, z, OVER) : undefined} wet={fill(SAND, 36, 0, OVER * 1.5)}
    sand={`M${q(E, -INSET)}L${q(16, -INSET)}Q${q(-INSET, -INSET)} ${q(-INSET, 16)}L${q(-INSET, E)}L${q(SAND - WET, E)}L${q(SAND - WET, SAND - WET + 40)}Q${q(SAND - WET, SAND - WET)} ${q(SAND - WET + 40, SAND - WET)}L${q(E, SAND - WET)}Z`} />;
});
ShoreCorner.displayName = 'ShoreCorner';

/** 兩種地面相鄰時，誰蓋在誰上面：草蓋住沙，沙蓋住石板與木棧板 */
export const GROUND_ORDER: Record<GroundKind, number> = {grass: 3, sand: 2, stone: 1, wood: 0};
export type GroundSeamProps = {/** kind 那一格的底部中央 */ x?: number; y?: number; w?: number; h?: number; /** 往外蓋的地面；石板會畫成一條收邊 */ kind?: GroundKind; /** 鄰居在哪一邊 */ side?: Side; seed?: number; mode?: TimeOfDay; colors?: Partial<GroundColors>};
/** 不同材質之間的收邊：草與沙是起伏的邊線，石板是一條邊石 */
export const GroundSeam: React.FC<GroundSeamProps> = React.memo(({x = 0, y = 0, w = TILE_W, h = TILE_H, kind = 'grass', side = 's', seed = 1, mode = 'day', colors}) => {
  const k = {...GROUND_THEME[mode][kind], ...colors}, to = onSide(side, w, h), L = side === 'n' || side === 's' ? w : h, R = rng(seed * 31 + 17), grass = kind === 'grass', soft = grass || kind === 'sand';
  const n = Math.round(L / (grass ? 24 : 61)), st = L / n; let d = `M${P(to(0, -2))}L${P(to(0, soft ? 3 : 7))}`;
  if (soft) for (let i = 0; i < n; i++) { const deep = grass ? 12 + R() * 8 : 8 + R() * 12; d += `C${P(to(st * (i + (grass ? 0.05 : 0.35)), deep))} ${P(to(st * (i + (grass ? 0.95 : 0.65)), deep))} ${P(to(st * (i + 1), 3))}`; }
  else d += `L${P(to(L, 7))}`;
  return <path transform={`translate(${x} ${y})`} d={`${d}L${P(to(L, -2))}Z`} fill={soft ? k.base : k.c} />;
});
GroundSeam.displayName = 'GroundSeam';
