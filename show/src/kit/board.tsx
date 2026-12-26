import React from 'react';
import {BOARD_THEME, C, FPS} from './tokens';
import type {BoardTheme} from './tokens';
import {G, T, easeInOutCubic, easeOutCubic, lerp, progress, toFrame} from './util';
import type {Cells, Color, Move, Pt} from './reversi';

/** 棋盤座標 (1..8, 1..8) → 棋盤內部 800×800 單位的格子中心 */
export const cell = (x: number, y: number): Pt => [(x - 0.5) * 100, (y - 0.5) * 100];

export type DiscProps = {cx?: number; cy?: number; color: Color; /** 水平壓扁 0~1，翻面用 */ sx?: number; s?: number; o?: number; theme?: BoardTheme};
/** 棋子，半徑 40 */
export const Disc: React.FC<DiscProps> = ({cx = 0, cy = 0, color, sx = 1, s = 1, o = 1, theme = BOARD_THEME}) => {
  const d = color === 'B' ? theme.black : theme.white;
  return (
    <g transform={`translate(${cx} ${cy}) scale(${s * Math.max(0.05, sx)} ${s})`} opacity={o}>
      <ellipse cx={2} cy={8} rx={40} ry={40} fill={theme.discShadow} opacity={0.45} />
      <circle r={40} fill={d.edge} /><circle r={40} cy={-4} fill={d.face} />
      <circle r={28} cy={-4} fill="none" stroke={d.ring} strokeWidth={4} /><path d="M-22 -20Q-8 -34 12 -30" fill="none" stroke="#fff" strokeWidth={5} strokeLinecap="round" opacity={d.shineOpacity} />
    </g>
  );
};
/** 單顆棋子翻面。progress 0~1；to 是翻完的顏色 */
export const FlippingDisc: React.FC<{cx?: number; cy?: number; to: Color; progress: number; theme?: BoardTheme}> = ({cx = 0, cy = 0, to, progress: q, theme}) => {
  const p = easeInOutCubic(Math.min(1, Math.max(0, q)));
  return <Disc cx={cx} cy={cy - Math.sin(p * Math.PI) * 16} color={p < 0.5 ? (to === 'B' ? 'W' : 'B') : to} sx={Math.abs(Math.cos(p * Math.PI))} s={1 + Math.sin(p * Math.PI) * 0.12} theme={theme} />;
};

const dist = (m: Move, q: Pt) => Math.max(Math.abs(q[0] - m.x), Math.abs(q[1] - m.y));
const FLY = 9, LAND = 7;
const startOf = (m: Move, n: number) => m.starts?.[n] ?? 3 + dist(m, m.flips[n]) * 3;
const tail = (m: Move) => Math.max(LAND, ...m.flips.map((_, n) => startOf(m, n) + 9));
/** 這一手從丟出到最後一顆翻完的秒數。from 有值時多 0.3 秒飛行 */
export const moveDuration = (m: Move) => ((m.from ? FLY : 0) + tail(m)) / FPS;

/** 時間軸模式：at 是棋子落盤的秒數；翻子由近到遠依序開始 */
export type BoardEvent = Move & {at: number};
export type BoardProps = {
  x?: number; y?: number; /** 盤面（不含外框）邊長 */ size?: number; cells: Cells;
  /** 單手模式：cells 給「下這一手之前」的盤面，progress 0 = 還沒下、1 = 全部翻完 */
  move?: Move; progress?: number;
  /** 時間軸模式：多手依時間播放，允許前一手還在翻時下一手就落下 */
  events?: BoardEvent[]; time?: number;
  /** 四邊的 1~8 座標 */ ruler?: boolean; /** 立架 */ legs?: boolean; /** 壓暗 0~1 */ dim?: number; o?: number; theme?: Partial<BoardTheme>;
  /** 畫在棋子下層／上層，用 800×800 座標 */ under?: React.ReactNode; children?: React.ReactNode;
};
type St = {c: Color; ff?: number; born?: number};
export const Board: React.FC<BoardProps> = ({x = 0, y = 0, size = 800, cells, move, progress: q = 0, events, time = 0, ruler, legs, dim = 0, o = 1, theme, under, children}) => {
  const th = {...BOARD_THEME, ...theme};
  const lead = move?.from ? FLY : 0;
  const f = move ? -lead + Math.min(1, Math.max(0, q)) * (lead + tail(move)) : toFrame(time);
  const evs: (Move & {f: number})[] = move ? [{...move, f: 0}] : (events ?? []).map((e) => ({...e, f: toFrame(e.at)}));
  const st: Record<string, St> = {};
  cells.forEach((r, j) => [...r].forEach((c, i) => { if (c !== '.') st[`${i + 1},${j + 1}`] = {c: c as Color}; }));
  const fly: typeof evs = [];
  // 單手模式 progress=0 且沒有 from 時，畫面必須等於下棋之前
  for (const e of evs) {
    if (f < e.f || (move && q <= 0)) { if (e.from && f >= e.f - FLY) fly.push(e); continue; }
    st[`${e.x},${e.y}`] = {c: e.color, born: e.f};
    e.flips.forEach((p, n) => { st[p.join()] = {c: e.color, ff: e.f + startOf(e, n)}; });
  }
  return (
    <G x={x} y={y} s={size / 800} o={o}>
      {legs && <g><path d="M120 830L70 1010M680 830L730 1010" stroke={th.legs} strokeWidth={34} strokeLinecap="round" /></g>}
      <rect x={-46} y={-38} width={892} height={892} rx={52} fill={th.shadow} opacity={0.28} />
      <rect x={-46} y={-46} width={892} height={892} rx={52} fill={th.frameOuter} /><rect x={-34} y={-34} width={868} height={868} rx={42} fill={th.frameInner} />
      <rect x={-10} y={-10} width={820} height={820} rx={16} fill={th.well} />
      {Array.from({length: 64}, (_, n) => { const i = n % 8, j = (n - i) / 8; return <rect key={n} x={i * 100 + 2} y={j * 100 + 2} width={96} height={96} rx={10} fill={(i + j) % 2 ? th.cellB : th.cellA} />; })}
      {ruler && Array.from({length: 8}, (_, i) => <g key={i}><T x={i * 100 + 50} y={-14} size={24} fill={th.label}>{i + 1}</T><T x={-22} y={i * 100 + 58} size={24} fill={th.label}>{i + 1}</T></g>)}
      {under}
      {Object.entries(st).map(([key, d]) => {
        const [a, b] = key.split(',').map(Number), [cx, cy] = cell(a, b);
        if (d.ff !== undefined) return <FlippingDisc key={key} cx={cx} cy={cy} to={d.c} progress={(f - d.ff) / 9} theme={th} />;
        const s = d.born !== undefined ? lerp(1.35, 1, progress(f, d.born, LAND, easeOutCubic)) : 1;
        return <Disc key={key} cx={cx} cy={cy} color={d.c} s={s} theme={th} />;
      })}
      {dim > 0 && <rect x={-10} y={-10} width={820} height={820} rx={16} fill="#0d1030" opacity={dim} />}
      {children}
      {fly.map((e, i) => { const p = progress(f, e.f - FLY, FLY, easeInOutCubic), [cx, cy] = cell(e.x, e.y); return <Disc key={i} cx={lerp(e.from![0], cx, p)} cy={lerp(e.from![1], cy, p) - Math.sin(p * Math.PI) * 130} color={e.color} s={1.35} theme={th} />; })}
    </G>
  );
};

/** 可下位置的亮點，放進 Board 的 children */
export const LegalDots: React.FC<{moves: {x: number; y: number}[]; time?: number; color?: string}> = ({moves, time = 0, color = C.gold}) => (
  <g>{moves.map((m) => { const [cx, cy] = cell(m.x, m.y); return <g key={`${m.x},${m.y}`}><circle cx={cx} cy={cy} r={30} fill={color} opacity={0.35 + 0.2 * Math.sin(toFrame(time) / 6)} /><circle cx={cx} cy={cy} r={17} fill={color} /></g>; })}</g>
);
/** 圍住一格的金框（影片加框樣式），可標示最後一手 */
export const CellFrame: React.FC<{x: number; y: number; color?: string; o?: number}> = ({x, y, color = C.gold, o = 1}) => { const [cx, cy] = cell(x, y); return <rect x={cx - 48} y={cy - 48} width={96} height={96} rx={14} fill="none" stroke={color} strokeWidth={8} opacity={o} />; };
/** 角落鎖頭，原點在中心 */
export const Lock: React.FC<{color?: string; hole?: string}> = ({color = '#fff6dc', hole = '#8a5a20'}) => <g><path d="M-13 -4V-16A13 13 0 0 1 13 -16V-4" fill="none" stroke={color} strokeWidth={8} /><rect x={-22} y={-6} width={44} height={36} rx={9} fill={color} /><circle cy={10} r={6} fill={hole} /></g>;
/** 黑白比數條，原點在左上角，高 30，兩側數字各外突約 60 */
export const Tally: React.FC<{x?: number; y?: number; width?: number; black: number; white: number; theme?: BoardTheme}> = ({x = 0, y = 0, width = 690, black, white, theme = BOARD_THEME}) => {
  const L = Math.max(15, width * (black / Math.max(1, black + white)));
  return <g transform={`translate(${x} ${y})`}><rect width={width} height={30} rx={15} fill={theme.white.face} />{black > 0 && <path d={`M15 0H${L}V30H15A15 15 0 0 1 15 0Z`} fill={theme.black.face} stroke={theme.white.face} strokeWidth={2} />}<T x={-34} y={27} size={34}>{Math.round(black)}</T><T x={width + 36} y={27} size={34}>{Math.round(white)}</T></g>;
};
