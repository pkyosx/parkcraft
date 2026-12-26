import React from 'react';
import {C, GRADIENTS, TAG_COLORS} from './tokens';
import {G, T, easeInOutCubic, easeOutCubic, clamp01, lerp, rnd, toFrame, useSvgId} from './util';
import {Suit} from './cards';
import {Avatar, Octopus, Sweat} from './characters';
import type {Mood} from './characters';
import {Board, Disc} from './board';
import type {BoardEvent, BoardProps} from './board';
import {count} from './reversi';
import type {Cells, Color, Move} from './reversi';

type GradName = keyof typeof GRADIENTS;
/** 場景用到的漸層；id 會加上前綴 */
const Defs: React.FC<{id: string; use: GradName[]}> = ({id, use}) => (
  <defs>
    {use.map((n) => <linearGradient key={n} id={`${id}-${n}`} x1="0" y1="0" x2="0" y2="1">{GRADIENTS[n].map((s) => { const [c, o] = s.split(' '); return <stop key={o} offset={String(parseFloat(o) / 100)} stopColor={c} />; })}</linearGradient>)}
    <GlowDef id={id} />
    <radialGradient id={`${id}-spot`}><stop offset="0" stopColor="#fff3c8" stopOpacity=".38" /><stop offset="1" stopColor="#fff3c8" stopOpacity="0" /></radialGradient>
    <radialGradient id={`${id}-vig`} cx=".5" cy=".45" r=".75"><stop offset=".6" stopColor="#0b0824" stopOpacity="0" /><stop offset="1" stopColor="#0b0824" stopOpacity=".55" /></radialGradient>
  </defs>
);
const GlowDef: React.FC<{id: string}> = ({id}) => <radialGradient id={`${id}-glow`}><stop offset="0" stopColor="#ffe9b0" stopOpacity=".85" /><stop offset=".35" stopColor="#ffd27a" stopOpacity=".3" /><stop offset="1" stopColor="#ffc862" stopOpacity="0" /></radialGradient>;

export type SceneProps = {time?: number; /** 四角暗化 */ vignette?: boolean; /** 中央打光 */ spotlight?: boolean; /** 燈串 */ bulbs?: boolean; /** 漸層 id 前綴；預設自動產生不重複的 id，只有輸出靜態檔時需要指定 */ idPrefix?: string};

export const BULB_COLORS = [C.gold, C.mint, C.coral, '#f58bbf'];
export type BulbsProps = {y?: number; time?: number; /** 幾段電線，每段 7 顆燈 */ n?: number; /** 下垂程度 */ sag?: number; x0?: number; x1?: number; colors?: string[]; idPrefix?: string};
/** 燈串，可單獨疊在任何畫面上 */
export const Bulbs: React.FC<BulbsProps> = ({y = 0, time = 0, n = 4, sag = 60, x0 = -20, x1 = 1940, colors = BULB_COLORS, idPrefix}) => {
  const id = useSvgId(idPrefix), f = toFrame(time), w = (x1 - x0) / n;
  return <g>{!idPrefix && <defs><GlowDef id={id} /></defs>}{Array.from({length: n}, (_, i) => { const a = x0 + i * w; return <g key={i}><path d={`M${a} ${y}Q${a + w / 2} ${y + sag * 2} ${a + w} ${y}`} fill="none" stroke="#1b1740" strokeWidth={4} opacity={0.7} />{Array.from({length: 7}, (_, j) => { const t = (j + 0.5) / 7, bx = a + w * t, by = y + sag * 4 * t * (1 - t) + 8, on = 0.65 + 0.35 * Math.sin(f / 9 + i * 2 + j * 1.7); return <g key={j}><circle cx={bx} cy={by} r={26} fill={`url(#${id}-glow)`} opacity={on} /><circle cx={bx} cy={by} r={8} fill={colors[(i + j) % colors.length]} /></g>; })}</g>; })}</g>;
};
/** 透視地板，地平線在 y=860 */
export const Floor: React.FC<{c1: string; c2: string}> = ({c1, c2}) => <g><rect y={860} width={1920} height={220} fill={c1} /><rect y={860} width={1920} height={10} fill={c2} />{Array.from({length: 9}, (_, i) => <path key={i} d={`M${960 + (i - 4) * 150} 870L${960 + (i - 4) * 330} 1080`} stroke={c2} strokeWidth={4} opacity={0.4} />)}</g>;
const ArchWin: React.FC<{x: number; y: number; w: number; h: number; id: string}> = ({x, y, w, h, id}) => <g><path d={`M${x} ${y + h}V${y + w / 2}A${w / 2} ${w / 2} 0 0 1 ${x + w} ${y + w / 2}V${y + h}Z`} fill={`url(#${id}-dusk)`} stroke="#1b1740" strokeWidth={12} /><path d={`M${x + w / 2} ${y}V${y + h}M${x} ${y + h * 0.62}H${x + w}`} stroke="#1b1740" strokeWidth={8} /></g>;
const Light: React.FC<{id: string; spot?: [number, number, number, number]; vignette: boolean}> = ({id, spot, vignette}) => <>{spot && <ellipse cx={spot[0]} cy={spot[1]} rx={spot[2]} ry={spot[3]} fill={`url(#${id}-spot)`} />}{vignette && <rect width={1920} height={1080} fill={`url(#${id}-vig)`} />}</>;

/** 棋館：城堡大廳（黑白棋） */
export const CastleHall: React.FC<SceneProps> = ({time = 0, vignette = true, spotlight = true, bulbs = true, idPrefix}) => { const id = useSvgId(idPrefix); return (
  <g><Defs id={id} use={['hall', 'dusk']} /><rect width={1920} height={1080} fill={`url(#${id}-hall)`} />
    {Array.from({length: 48}, (_, i) => <rect key={i} x={(i % 24) * 80} y={i < 24 ? 0 : 34} width={80} height={34} fill={(i + (i < 24 ? 0 : 1)) % 2 ? '#1c1846' : '#7d63b4'} opacity={0.8} />)}
    <ArchWin x={60} y={200} w={190} h={400} id={id} /><ArchWin x={1670} y={200} w={190} h={400} id={id} />
    {[340, 1580].map((x) => <g key={x}><rect x={x - 26} y={68} width={52} height={800} fill="#3a2d6b" /><rect x={x - 40} y={68} width={80} height={28} fill="#7d63b4" /><rect x={x - 40} y={834} width={80} height={28} fill="#7d63b4" /></g>)}
    {bulbs && <Bulbs y={78} time={time} idPrefix={id} />}<Floor c1="#38275f" c2="#6b4c96" /><Light id={id} spot={spotlight ? [960, 480, 900, 520] : undefined} vignette={vignette} /></g>
); };
/** 帳篷頂的紅白波浪簷，高約 116 */
export const Awning: React.FC = () => <g><path d={'M0 0H1920V70' + Array.from({length: 16}, () => 'a60 46 0 0 1 -120 0').join('') + 'Z'} fill="#d84f55" />{Array.from({length: 8}, (_, i) => <path key={i} d={`M${i * 240} 0H${i * 240 + 120}V70a60 46 0 0 1 -120 0Z`} fill={C.cream} />)}</g>;
/** 牌館：馬戲團帳篷（傷心小棧） */
export const CircusTent: React.FC<SceneProps> = ({time = 0, vignette = true, spotlight = true, bulbs = true, idPrefix}) => { const id = useSvgId(idPrefix); return (
  <g><Defs id={id} use={['tent']} /><rect width={1920} height={1080} fill={`url(#${id}-tent)`} />
    {Array.from({length: 12}, (_, i) => <path key={i} d={`M960 -260L${i * 175 - 90} 880H${i * 175 + 85}Z`} fill={i % 2 ? '#a8475a' : '#7a2c4a'} opacity={0.55} />)}
    <Awning />{bulbs && <Bulbs y={128} time={time} n={3} sag={36} idPrefix={id} />}<Floor c1="#4a1c38" c2="#8a3d55" /><Light id={id} spot={spotlight ? [700, 470, 800, 480] : undefined} vignette={vignette} /></g>
); };
/** 化身工作間（工作室背景） */
export const Workshop: React.FC<SceneProps> = ({time = 0, vignette = true, spotlight = true, bulbs = true, idPrefix}) => { const id = useSvgId(idPrefix), f = toFrame(time); return (
  <g><Defs id={id} use={['lab']} /><rect width={1920} height={1080} fill={`url(#${id}-lab)`} />
    {Array.from({length: 13}, (_, i) => <path key={i} d={`M${i * 160} 0V860`} stroke="#fff" opacity={0.045} strokeWidth={3} />)}{Array.from({length: 6}, (_, i) => <path key={i} d={`M0 ${i * 160}H1920`} stroke="#fff" opacity={0.045} strokeWidth={3} />)}
    <g opacity={0.5}>{[[120, 210, 74, 1], [215, 300, 46, -1.6], [1810, 760, 82, 1], [1730, 670, 44, -1.8]].map(([x, y, r, d], i) => <g key={i} transform={`translate(${x} ${y}) rotate(${f * d * 0.7})`}>{Array.from({length: 8}, (_, j) => <rect key={j} x={-r * 0.16} y={-r * 1.22} width={r * 0.32} height={r * 0.4} rx={4} fill="#6ea3b8" transform={`rotate(${j * 45})`} />)}<circle r={r} fill="#6ea3b8" /><circle r={r * 0.45} fill="#2a506f" /></g>)}</g>
    {bulbs && <Bulbs y={-6} time={time} n={4} sag={30} idPrefix={id} />}<Floor c1="#1c3550" c2="#4e86a0" /><Light id={id} spot={spotlight ? [960, 450, 950, 520] : undefined} vignette={vignette} /></g>
); };
/** 舞台左右布幕，可單獨疊用 */
export const Curtains: React.FC = () => <g>{[[0, 1], [1920, -1]].map(([x, d]) => <g key={x} transform={`translate(${x} 0) scale(${d} 1)`}><path d="M0 0H190Q150 420 60 870H0Z" fill="#a63a5c" /><path d="M50 0Q50 400 20 870M110 0Q95 400 45 870" stroke="#7a2446" strokeWidth={14} fill="none" /></g>)}</g>;
/** 夜空舞台（裁判舞台） */
export const NightStage: React.FC<SceneProps & {curtains?: boolean}> = ({time = 0, vignette = true, spotlight = true, bulbs = true, curtains = true, idPrefix}) => { const id = useSvgId(idPrefix), f = toFrame(time); return (
  <g><Defs id={id} use={['nite']} /><rect width={1920} height={1080} fill={`url(#${id}-nite)`} />{Array.from({length: 60}, (_, i) => <circle key={i} cx={rnd(i) * 1920} cy={rnd(i + 90) * 620} r={1.5 + rnd(i + 9) * 2} fill="#fff" opacity={0.25 + 0.5 * Math.abs(Math.sin(f / 30 + i))} />)}
    <path d="M0 860V700Q300 600 520 690T1000 660T1500 690T1920 640V860Z" fill="#2a2358" />
    {curtains && <Curtains />}
    {bulbs && <Bulbs y={-4} time={time} n={5} sag={30} idPrefix={id} />}<Floor c1="#2c1f4f" c2="#7d63b4" /><Light id={id} spot={spotlight ? [960, 470, 900, 500] : undefined} vignette={vignette} /></g>
); };
/** 八爪樂園外景：摩天輪、棋館、牌館、海。棋館門口約在 (715,850)、牌館門口約在 (1500,850) */
export const ParkExterior: React.FC<{time?: number; /** 加上施工中的吊車與鷹架 */ construction?: boolean; /** 建築招牌文字 */ signs?: [string, string]; idPrefix?: string}> = ({time = 0, construction, signs = ['棋館', '牌館'], idPrefix}) => {
  const id = useSvgId(idPrefix), f = toFrame(time), glow = `url(#${id}-glow)`, wx = 330, wy = 460, R = 250;
  const cols = ['#f58bbf', C.mint, C.gold, C.coral];
  return (
    <g><Defs id={id} use={['dusk', 'sea']} /><rect width={1920} height={1080} fill={`url(#${id}-dusk)`} /><circle cx={1240} cy={650} r={120} fill="#ffe3aa" opacity={0.9} /><circle cx={1240} cy={650} r={330} fill={glow} />
      {Array.from({length: 40}, (_, i) => <circle key={i} cx={rnd(i) * 1920} cy={rnd(i + 70) * 330} r={1.5 + rnd(i) * 1.8} fill="#fff" opacity={0.3 + 0.5 * Math.abs(Math.sin(f / 25 + i))} />)}
      {[[260, 170, 210], [1530, 330, 230], [1650, 150, 190]].map(([x, y, w], i) => <g key={i} opacity={0.3} fill="#ffc4b0"><ellipse cx={x + f * 0.12} cy={y} rx={w} ry={20} /><ellipse cx={x + 60 + f * 0.12} cy={y - 20} rx={w * 0.55} ry={17} /></g>)}
      <path d="M0 850V720L240 600L430 700L760 580L1050 720L1380 590L1650 700L1920 610V850Z" fill="#6b3f77" opacity={0.75} />
      <g><path d={`M${wx} ${wy}L${wx - 130} 850M${wx} ${wy}L${wx + 130} 850`} stroke="#4b2f6e" strokeWidth={26} strokeLinecap="round" /><circle cx={wx} cy={wy} r={R} fill="none" stroke="#4b2f6e" strokeWidth={13} /><circle cx={wx} cy={wy} r={R * 0.62} fill="none" stroke="#4b2f6e" strokeWidth={6} />
        {Array.from({length: 10}, (_, i) => { const t = (i / 10) * Math.PI * 2 + f / 90, x = wx + R * Math.cos(t), y = wy + R * Math.sin(t); return <g key={i}><path d={`M${wx} ${wy}L${x} ${y}`} stroke="#4b2f6e" strokeWidth={5} /><circle cx={x} cy={y} r={34} fill={glow} /><rect x={x - 27} y={y} width={54} height={42} rx={14} fill={cols[i % 4]} /><rect x={x - 17} y={y + 9} width={34} height={15} rx={6} fill="#fff6c8" /></g>; })}<circle cx={wx} cy={wy} r={26} fill={C.gold} /></g>
      <g>{[590, 840].map((x) => <g key={x}><rect x={x - 45} y={470} width={90} height={380} fill="#5b3d86" />{[-45, -11, 23].map((d) => <rect key={d} x={x + d} y={446} width={22} height={30} fill="#5b3d86" />)}<rect x={x - 14} y={540} width={28} height={60} rx={14} fill="#ffe98f" /></g>)}<rect x={630} y={560} width={170} height={290} fill="#492f73" />{Array.from({length: 14}, (_, i) => <rect key={i} x={631 + (i % 7) * 24} y={560 + (i > 6 ? 24 : 0)} width={24} height={24} fill={(i % 7 + (i > 6 ? 1 : 0)) % 2 ? '#8f73c4' : '#2d1f55'} />)}
        <circle cx={715} cy={770} r={130} fill={glow} /><path d="M665 850V745A50 50 0 0 1 765 745V850Z" fill="#ffe98f" /><T x={715} y={660} size={48} fill="#b8fff2" stroke="#1f7a74" sw={8}>{signs[0]}</T></g>
      {/* 影片原本用文字符號 ♣♥♠♦，這裡改成向量花色，避免手機把它們顯示成表情符號 */}
      <g><path d="M1330 640Q1500 380 1670 640Z" fill={C.cream} />{[-2, -1, 0, 1, 2].map((i) => <Suit key={i} k={(['C', 'H', 'S', 'D', 'C'] as const)[i + 2]} x={1500 + i * 56} y={540 + Math.abs(i) * 24} s={32} fill={i % 2 ? '#d8413c' : '#2a2440'} />)}<rect x={1370} y={680} width={260} height={170} fill="#5a2548" /><path d="M1320 690L1380 610H1620L1680 690Z" fill="#d84f55" />{[0, 1, 2].map((i) => <path key={i} d={`M${1392 + i * 104} 690L${1412 + i * 86} 610H${1450 + i * 82}L${1444 + i * 104} 690Z`} fill={C.cream} />)}<circle cx={1500} cy={790} r={110} fill={glow} /><path d="M1460 850V770A40 40 0 0 1 1540 770V850Z" fill="#ffe98f" /><T x={1500} y={734} size={40} fill="#ffe2ea" stroke="#8a2340" sw={8}>{signs[1]}</T></g>
      {construction && <g><path d="M1180 850V300M1130 850V300" stroke={C.gold} strokeWidth={12} />{Array.from({length: 9}, (_, i) => <path key={i} d={`M1130 ${300 + i * 60}L1180 ${360 + i * 60}M1180 ${300 + i * 60}L1130 ${360 + i * 60}`} stroke={C.gold} strokeWidth={6} />)}<path d="M980 300H1500M1155 230L1000 300M1155 230L1480 300M1155 230V300" stroke={C.gold} strokeWidth={11} strokeLinecap="round" /><path d={`M1420 300V${430 + Math.sin(f / 18) * 14}`} stroke="#3a2a52" strokeWidth={5} /><rect x={1375} y={430 + Math.sin(f / 18) * 14} width={90} height={50} rx={8} fill={C.mint} />
        {[1000, 1090].map((x) => <path key={x} d={`M${x} 850V600`} stroke="#a8714b" strokeWidth={10} />)}{[620, 700, 780].map((y) => <path key={y} d={`M985 ${y}H1105`} stroke="#c98d5f" strokeWidth={12} />)}</g>}
      <rect y={846} width={1920} height={70} fill="#4a2c5e" /><rect y={846} width={1920} height={8} fill="#8a5590" /><rect y={914} width={1920} height={170} fill={`url(#${id}-sea)`} />{Array.from({length: 26}, (_, i) => <rect key={i} x={(rnd(i) * 2000 + Math.sin(f / 20 + i) * 20) - 40} y={930 + rnd(i + 30) * 140} width={40 + rnd(i + 5) * 120} height={5} rx={2} fill={i % 3 ? '#ffb98a' : '#c9a0e8'} opacity={0.4} />)}
      <Bulbs y={770} time={time} n={5} sag={28} idPrefix={id} /></g>
  );
};

/** 圓角名牌，中心在 (x,y)；寬度依字數估算 */
export const Chip: React.FC<{x?: number; y?: number; text: string; size?: number; bg?: string; fg?: string; s?: number; o?: number; border?: string}> = ({x, y, text, size = 34, bg = C.panel, fg = C.cream, s = 1, o = 1, border}) => {
  const w = [...text].reduce((n, c) => n + (/[ -~]/.test(c) ? 0.6 : 1), 0) * size + size * 1.3, h = size * 1.75;
  return <G x={x} y={y} s={s} o={o}><rect x={-w / 2} y={-h / 2} width={w} height={h} rx={h / 2} fill={bg} stroke={border} strokeWidth={border ? 4 : 0} /><T x={0} y={size * 0.36} size={size} fill={fg}>{text}</T></G>;
};
/** 圓角五角星 */
export const Star: React.FC<{x?: number; y?: number; r?: number; fill?: string; rot?: number}> = ({x = 0, y = 0, r = 50, fill = C.gold, rot = 0}) => (
  <path transform={`translate(${x} ${y}) rotate(${rot})`} fill={fill} stroke={fill} strokeWidth={r * 0.18} strokeLinejoin="round" d={'M' + Array.from({length: 10}, (_, i) => { const q = i % 2 ? r * 0.48 : r, t = -Math.PI / 2 + (i * Math.PI) / 5; return `${q * Math.cos(t)} ${q * Math.sin(t)}`; }).join('L') + 'Z'} />
);
/** 落子的小爆花。progress 0~1，影片裡歷時 16 影格（0.533 秒） */
export const Burst: React.FC<{x?: number; y?: number; progress: number; r?: number; color?: string; n?: number}> = ({x = 0, y = 0, progress, r = 90, color = C.gold, n = 10}) => {
  if (progress <= 0 || progress >= 1) return null;
  const p = easeOutCubic(progress);
  return <g opacity={1 - p}>{Array.from({length: n}, (_, i) => { const t = (i / n) * Math.PI * 2, q = r * (0.45 + 0.55 * p); return <circle key={i} cx={x + q * Math.cos(t)} cy={y + q * Math.sin(t)} r={7 * (1 - p) + 2} fill={i % 2 ? color : C.cream} />; })}</g>;
};
/** 轉場：一排觸手捲過 1920×1080 的畫面。progress 0~0.5 蓋滿、0.5 換場、0.5~1 揭開；影片裡全長 27 影格（0.9 秒） */
export const TentacleWipe: React.FC<{progress: number; seed?: number}> = ({progress, seed = 0}) => {
  if (progress <= 0 || progress >= 1) return null;
  const f = -13 + 27 * progress, x0 = lerp(-900, 2300, easeInOutCubic(clamp01((f - 1) / 13))), x1 = lerp(-300, 2700, easeInOutCubic(clamp01((f + 13) / 13)));
  return <g>{Array.from({length: 6}, (_, i) => { const y = i * 200 + 20, d = rnd(i + seed) * 160; return <g key={i}><rect x={x0 - d} y={y - 118} width={Math.max(0, x1 - x0)} height={236} rx={118} fill={i % 2 ? '#f4b4bb' : '#efa3ad'} />{Array.from({length: 14}, (_, j) => { const sx = x0 - d + 120 + j * 210; return sx < x1 - d - 80 ? <circle key={j} cx={sx} cy={y + 52} r={26} fill="#fbd6da" /> : null; })}</g>; })}</g>;
};

export type Player = {name?: string; color?: string; tag?: {bg: string; fg: string}; /** 不給就依輪到誰自動切換（輪到自己是 angry 認真臉） */ mood?: Mood; arm?: number; armL?: number; hop?: number; dice?: boolean; sweat?: boolean};
export type ReversiMatchProps = {
  /** 盤面。有 move 時請給「下這一手之前」的盤面 */ cells: Cells; move?: Move; /** 這一手的動畫進度 0~1 */ progress?: number; events?: BoardEvent[]; time?: number;
  /** 輪到誰；不給就用 move.color */ turn?: Color; black?: Player; white?: Player; /** 棋盤上方的小章魚 */ octopus?: boolean; /** 名牌下方的棋子數 */ showCount?: boolean; ruler?: boolean;
  /** 畫在棋盤上（800×800 座標） */ overlay?: React.ReactNode; boardTheme?: BoardProps['theme']; idPrefix?: string;
};
/** 棋子從兩側化身手中丟出的起點（棋盤座標），配合 ReversiMatch 的站位 */
export const THROW_FROM = {B: [-330, 520], W: [1130, 520]} as const;
/** 現成的整個黑白棋對局畫面（影片開場的構圖），放在 viewBox 0 0 1920 1080 的 svg 裡 */
export const ReversiMatch: React.FC<ReversiMatchProps> = ({cells, move, progress = 0, events, time = 0, turn, black, white, octopus = true, showCount, ruler, overlay, boardTheme, idPrefix}) => {
  const f = toFrame(time), mv: Move | undefined = move && {...move, from: move.from ?? [...THROW_FROM[move.color]]};
  const lead = 9, total = mv ? lead + Math.max(7, ...mv.flips.map((q) => 12 + 3 * Math.max(Math.abs(q[0] - mv.x), Math.abs(q[1] - mv.y)))) : 1, mf = progress * total - lead;
  const next = events?.find((e) => toFrame(e.at) > f), now = turn ?? (mv ? mv.color : next?.color ?? 'B');
  const throwing = (c: Color) => (mv ? mv.color === c && progress > 0 && mf < -1 : !!events?.some((e) => e.color === c && f >= toFrame(e.at) - 10 && f < toFrame(e.at) - 1));
  let shown = cells; // 比數在棋子落下 6 影格後更新，和影片相同
  const put = (m: Move) => { const g = shown.map((r) => [...r]); [[m.x, m.y], ...m.flips].forEach(([x, y]) => { g[y - 1][x - 1] = m.color; }); shown = g.map((r) => r.join('')); };
  if (mv) { if (mf >= 6) put(mv); } else events?.forEach((e) => { if (f >= toFrame(e.at) + 6) put(e); });
  const side = (c: Color, p: Player = {}) => {
    const b = c === 'B', x = b ? 410 : 1510, tag = p.tag ?? (b ? TAG_COLORS.coral : TAG_COLORS.mint);
    return <g key={c}>
      <Avatar x={x} y={850} scale={1.5} time={time} color={p.color ?? (b ? C.coral : C.mint)} mood={p.mood ?? (now === c ? 'angry' : 'ok')} look={b ? 1 : -1} arm={p.arm ?? (throwing(c) ? 105 : 15)} armL={p.armL} hop={p.hop} dice={p.dice} flip={!b} seed={b ? 0 : 3} />
      {p.sweat && <Sweat x={b ? 278 : 1610} y={520} time={time + (b ? 0.3 : 0)} />}
      {p.name && <Chip x={x} y={905} text={p.name} size={32} bg={tag.bg} fg={tag.fg} />}
      {showCount && <G x={x} y={990} s={0.8}><Disc cx={-50} cy={0} color={c} /><T x={50} y={24} size={74}>{count(shown, c)}</T></G>}
    </g>;
  };
  return (
    <g><CastleHall time={time} idPrefix={idPrefix} />
      {octopus && <Octopus x={960} y={150} size={150} time={time} look={[now === 'B' ? -1 : 1, 0.8]} />}
      <Board x={655} y={196} size={610} cells={cells} move={mv} progress={progress} events={events} time={time} legs ruler={ruler} theme={boardTheme}>{overlay}</Board>
      {side('B', black)}{side('W', white)}
    </g>
  );
};
