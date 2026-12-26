/** 各島格子共用的景物、碼頭、攤子與站位。座標：原點在格子底部中央 */
import React from 'react';
import {C} from './tokens';
import type {TimeOfDay} from './tokens';
import {GlowDot, LEAF, PaperLamp, WOOD, lampLevel, pick, shade, tone} from './kit';
import {Boat} from './islands';
import {FerryBoard} from './pier';
import type {FerryRow} from './pier';
import {Ink} from './props';
import type {CardTableVariant, ReversiTableVariant} from './tables';

export type P = {mode: TimeOfDay};
export const Tree: React.FC<P & {x: number; y: number; s?: number; lamps?: boolean}> = ({x, y, s = 1, lamps, mode}) => {
  const k = LEAF[mode];
  return (
    <g transform={`translate(${x} ${y}) scale(${s})`}>
      <ellipse rx={74} ry={13} {...shade()} /><path d="M-13 0Q-6 -50 -10 -96H12Q8 -50 17 0Z" fill={WOOD[mode].dark} />
      <g fill={k.c}><circle cx={-52} cy={-118} r={44} /><circle cx={54} cy={-116} r={46} /><circle cy={-104} r={44} /></g>
      <g fill={k.a}><circle cx={-34} cy={-146} r={46} /><circle cx={36} cy={-148} r={48} /><circle cx={2} cy={-128} r={44} /></g>
      <g fill={k.b}><circle cx={-14} cy={-172} r={32} /><circle cx={34} cy={-166} r={24} /><circle cx={-50} cy={-150} r={18} /></g>
      {lamps && [[-62, -96], [-22, -84], [24, -86], [66, -94]].map(([a, b], i) => <PaperLamp key={a} x={a} y={b} s={0.8} mode={mode} color={i % 2 ? C.gold : C.coral} />)}
    </g>
  );
};
export const Bush: React.FC<P & {x: number; y: number; s?: number}> = ({x, y, s = 1, mode}) => <g transform={`translate(${x} ${y}) scale(${s})`}><ellipse rx={34} ry={7} {...shade()} /><g fill={LEAF[mode].a}><circle cx={-17} cy={-14} r={17} /><circle cx={16} cy={-13} r={16} /></g><circle cy={-22} r={18} fill={LEAF[mode].b} /></g>;
export const Lounger: React.FC<P & {x: number; y: number; color: string; flip?: boolean}> = ({x, y, color, flip, mode}) => (
  <g transform={`translate(${x} ${y}) scale(${flip ? -1 : 1} 1)`}>
    <ellipse rx={56} ry={8} {...shade()} /><path d="M-34 -2V-20M30 -2V-20" stroke={WOOD[mode].dark} strokeWidth={6} strokeLinecap="round" />
    <path d="M-40 -24H42a6 6 0 0 1 0 12H-40a6 6 0 0 1 0 -12Z" fill={tone(color, mode)} /><path d="M34 -24L62 -66" stroke={tone(color, mode)} strokeWidth={14} strokeLinecap="round" /><path d="M36 -30L58 -62" stroke={tone('#fff4dc', mode)} strokeWidth={4} strokeLinecap="round" />
  </g>
);
export const Parasol: React.FC<P & {x: number; y: number}> = ({x, y, mode}) => (
  <g transform={`translate(${x} ${y})`}><ellipse rx={62} ry={10} {...shade(0.16)} /><path d="M0 0V-150" stroke={WOOD[mode].light} strokeWidth={6} strokeLinecap="round" />
    <path d="M-78 -112Q-66 -166 0 -170Q66 -166 78 -112Q58 -122 39 -112Q20 -122 0 -112Q-20 -122 -39 -112Q-58 -122 -78 -112Z" fill={tone('#fff4dc', mode)} />
    <path d="M-39 -112Q-30 -160 0 -170Q30 -160 39 -112Q20 -122 0 -112Q-20 -122 -39 -112Z" fill={tone(C.coral, mode)} /></g>
);
export const Num: React.FC<P & {n: number; x: number; y: number}> = ({n, x, y, mode}) => <g transform={`translate(${x} ${y})`}><path d="M0 0V-46" stroke={WOOD[mode].dark} strokeWidth={6} strokeLinecap="round" /><circle cy={-58} r={20} fill={WOOD[mode].light} stroke={WOOD[mode].dark} strokeWidth={4} /><Ink x={0} y={-50} size={22} fill={pick(mode, '#4b2f6e', '#3a1f45', '#fff4dc')}>{n}</Ink></g>;


/** 碼頭那一格是海：木棧橋從岸邊伸出來。side 表示只有右邊接著陸地 */
export const Jetty: React.FC<P & {title: string; rows: FerryRow[]; side?: boolean; sail?: string}> = ({mode, title, rows, side, sail = '#fff4dc'}) => {
  const w = WOOD[mode], L = lampLevel(mode), top = side ? -186 : -250, planks = [-218, -186, -154, -122, -90].filter((q) => q > top + 10);
  return (
    <>
      {[-176, -96, -16, 60].map((q) => <path key={q} d={`M${q} -70V-18`} stroke={w.dark} strokeWidth={14} strokeLinecap="round" />)}
      <path d={`M-196 ${top}H76V-58H-196Z`} fill={w.light} /><path d="M-196 -62H76V-46H-196Z" fill={w.dark} />{planks.map((q) => <path key={q} d={`M-196 ${q}H76`} stroke={w.mid} strokeWidth={4} />)}
      <path d="M70 -86H240V-64H70Z" fill={w.light} /><path d="M70 -66H240V-54H70Z" fill={w.dark} /><path d="M176 -56V-22" stroke={w.dark} strokeWidth={11} strokeLinecap="round" />
      <Boat x={146} y={-44} scale={0.4} passenger={false} lantern={L} hullColor={tone(C.coral, mode)} sailColor={tone(sail, mode)} trimColor={tone('#fff4dc', mode)} />
      <FerryBoard x={-104} y={-190} scale={0.4} w={340} maxRows={2} title={title} mode={mode === 'day' ? 'day' : 'dusk'} rows={rows} />
      <path d="M64 -64V-150" stroke={w.dark} strokeWidth={7} strokeLinecap="round" /><PaperLamp x={64} y={-150} mode={mode} />
    </>
  );
};
/** 有條紋棚子的攤子，底部中央在 (x, y) */
export const Stall: React.FC<P & {x: number; y?: number; name: string; color: string; w?: number; /** 光暈的橫、直半徑；大攤子要收在畫框內 */ glow?: [number, number]; children?: React.ReactNode}> = ({mode, x, y = -78, name, color, w = 148, glow = [w * 0.95, w * 0.95], children}) => {
  const k = WOOD[mode], h = w / 2, n = Math.max(6, Math.round(w / 25)), low = (w + 32) / n, high = (w - 8) / n;
  return (
    <g transform={`translate(${x} ${y})`}><GlowDot x={0} y={-80} r={glow[0]} ry={glow[1]} o={lampLevel(mode)} /><ellipse cy={2} rx={h + 14} ry={12} {...shade()} /><path d={`M${-h + 6} -128V0M${h - 6} -128V0`} stroke={k.dark} strokeWidth={8} />
      <rect x={-h} y={-54} width={w} height={54} rx={8} fill={k.mid} /><rect x={-h - 8} y={-64} width={w + 16} height={15} rx={7} fill={k.light} />{children}
      {Array.from({length: n}, (_, i) => <path key={i} d={`M${-h - 16 + i * low} -124L${-h + 4 + i * high} -158h${high}L${-h - 16 + (i + 1) * low} -124a${low / 2} 14 0 0 1 ${-low} 0Z`} fill={tone(i % 2 ? '#fff4dc' : color, mode)} />)}
      <rect x={-16 - name.length * 16} y={-186} width={32 + name.length * 32} height={36} rx={11} fill="#fffdf6" stroke={k.dark} strokeWidth={4} /><Ink x={0} y={-160} size={23} fill="#4b2f6e">{name}</Ink></g>
  );
};
/** 吧台上的一排果汁與一盆爆米花，放在 Stall 裡 */
export const Juices: React.FC<{colors: string[]}> = ({colors}) => <>{colors.map((c, i) => <g key={i} transform={`translate(${(i - (colors.length - 1) / 2) * 31} -64)`}><path d="M4 -30L13 -48" stroke="#fffdf6" strokeWidth={3} strokeLinecap="round" /><path d="M-11 -32H11L8 0H-8Z" fill={c} /></g>)}</>;
export const Popcorn: React.FC<P> = ({mode}) => <><rect x={-40} y={-116} width={80} height={52} rx={7} fill={pick(mode, '#e8fbf4', '#ffe3d6', '#7a6fa8')} />{Array.from({length: 13}, (_, i) => <circle key={i} cx={-31 + (i % 7) * 10.4} cy={-72 - Math.floor(i / 7) * 10} r={8} fill="#fff1b8" />)}{[[-18, -100], [6, -106], [24, -97]].map(([a, b]) => <circle key={a} cx={a} cy={b} r={5} fill="#fff1b8" />)}</>;
/** 夜裡的螢火蟲 */
export const Fireflies: React.FC<P & {at: [number, number][]}> = ({mode, at}) => mode === 'day' ? null : <>{at.map(([x, y], i) => <g key={i} opacity={mode === 'dusk' ? 0.5 : 1}><GlowDot x={x} y={y} r={20} color="#e9ff9c" /><circle cx={x} cy={y} r={2.6} fill="#f6ffc4" className="op-twinkle" style={{animationDelay: `${-i * 0.7}s`}} /></g>)}</>;

/** 站位與座位。view：坐在牌桌的哪一邊；flip：面向左；ground：直接坐在地上 */
export type Seat = {kind: 'chair' | 'lounger' | 'bench' | 'ground' | 'play' | 'stand' | 'skate' | 'sled' | 'soak' | 'footbath' | 'sand'; x: number; y: number; flip?: boolean; view?: 'side' | 'front' | 'back'; /** 只有 soak 用：人物倍率 */ scale?: number};
type Spot = [x: number, y: number];
const stand = (list: Spot[], middle = 0): Seat[] => list.map(([x, y]) => ({kind: 'stand', x, y, ...(x > middle && {flip: true})}));
/** 兩個人面對面聊天 */
const pair = (x: number, y: number): Seat[] => [{kind: 'stand', x: x - 29, y}, {kind: 'stand', x: x + 29, y: y - 5, flip: true}];
/** 幾種不同的站法，三三兩兩，不排成列。前排在後排的空隙 */
const GROUPS: Seat[][] = [
  [...pair(-128, -14), {kind: 'stand', x: 22, y: -30}, ...pair(132, -26), {kind: 'stand', x: -48, y: -64, flip: true}, {kind: 'stand', x: 72, y: -74}, {kind: 'stand', x: -190, y: -70}],
  [{kind: 'stand', x: -172, y: -34}, ...pair(-62, -10), {kind: 'stand', x: 60, y: -40, flip: true}, {kind: 'stand', x: 118, y: -12}, {kind: 'stand', x: 186, y: -52, flip: true}, {kind: 'stand', x: -122, y: -74}, {kind: 'stand', x: 8, y: -72}],
  [...pair(60, -12), {kind: 'stand', x: -36, y: -40}, {kind: 'stand', x: -106, y: -16, flip: true}, {kind: 'stand', x: -166, y: -56}, {kind: 'stand', x: 166, y: -36, flip: true}, {kind: 'stand', x: 28, y: -76}, {kind: 'stand', x: 118, y: -78, flip: true}],
];
/** 下方是碼頭的格子：船班牌會伸上來蓋住左下角，所以左邊的人站在牌子上緣之後，名牌才露得出來 */
export const ABOVE_BOARD: Seat[] = stand([[18, -24], [118, -20], [-70, -57], [68, -42], [186, -52], [-128, -62], [-14, -76], [-186, -92]], 40);
export const group = (n: number): Seat[] => GROUPS[n % GROUPS.length];
export const bench = (x: number, y: number, w = 92): Seat[] => [-1, 1].map((q) => ({kind: 'bench', x: x + (q * w) / 4, y: y - 14, ...(q > 0 && {flip: true})}));
export const lying = (x: number, y: number, flip = false): Seat => ({kind: 'lounger', x, y, flip});
export const ground = (list: Spot[], middle = 0): Seat[] => list.map(([x, y]) => ({kind: 'ground', x, y, ...(x > middle && {flip: true})}));

/** 背對觀眾：看海、看夕陽，或坐在營火的這一側 */
export const seaward = (list: Spot[], kind: 'stand' | 'bench' | 'ground' = 'stand'): Seat[] => list.map(([x, y]) => ({kind, x, y, view: 'back'}));

export type Table = {game: 'reversi' | 'cards'; variant: ReversiTableVariant | CardTableVariant | 'reverse' | 'cliff'; y: number};
export const reversiTable = (variant: ReversiTableVariant): Table => ({game: 'reversi', variant, y: -84});
export const cardTable = (variant: CardTableVariant): Table => ({game: 'cards', variant, y: -74});
/** 觀眾站在桌子兩旁看牌，桌子正前方留空，才看得到桌面 */
const WATCH: Spot[] = [[-172, -30], [168, -22], [-120, -8], [122, -4], [-198, -86], [196, -80]];
export const tableSeats = ({game, y}: Table): Seat[] => [
  ...(game === 'reversi' ? [{kind: 'play', view: 'side', x: -112, y: y - 36}, {kind: 'play', view: 'side', x: 112, y: y - 36, flip: true}] as Seat[]
    : [{kind: 'play', view: 'front', x: 0, y: y - 102}, {kind: 'play', view: 'side', x: 141, y: y - 46, flip: true}, {kind: 'play', view: 'back', x: 0, y: y + 24}, {kind: 'play', view: 'side', x: -141, y: y - 46}] as Seat[]),
  ...stand(game === 'reversi' ? [...WATCH, [-58, -6], [62, -10]] : WATCH),
];
/** 碼頭上的站位（來自黑白棋島，其他島的棧橋形狀相同） */
export const PIER_SEATS: Seat[] = [...stand([[-168, -72], [-38, -84], [26, -72], [4, -136], [54, -130]], -20), ...pair(-104, -76)];
/** 格子名稱不能蓋住的部分：[左, 上, 寬, 高] */
export type Clear = [number, number, number, number];
export const tableClear = ({game, y}: Table): Clear => (game === 'reversi' ? [-85, y - 112, 170, 90] : [-115, y - 132, 230, 110]);
