import React from 'react';
import {C, GRADIENTS} from './tokens';
import type {IslandMode, IslandTheme} from './tokens';
import {FitText, clamp01, fitText, lerp} from './util';
import {BULB_COLORS, Chip} from './scenes';

/** 每座島共用的 props；原點是島的水面中央 */
export type IslandProps = {
  x?: number; y?: number; scale?: number; time?: number; mode?: IslandMode; /** 亮燈程度：0 平常、1 比賽中 */ lit?: number;
  /** 招牌（遊戲名稱）：太長會自動縮小、折成兩行，最後以「…」截斷 */ sign?: string; /** 比賽中的牌子；空字串就不畫 */ liveText?: string;
  /** 站在島上的角色（島的座標） */ children?: React.ReactNode; theme?: Partial<IslandTheme>; idPrefix?: string;
};
export const Grad: React.FC<{id: string; name: keyof typeof GRADIENTS}> = ({id, name}) => <linearGradient id={id} x1="0" y1="0" x2="0" y2="1">{GRADIENTS[name].map((q) => { const [c, o] = q.split(' '); return <stop key={o} offset={String(parseFloat(o) / 100)} stopColor={c} />; })}</linearGradient>;
export const Glow: React.FC<{id: string}> = ({id}) => <radialGradient id={id}><stop offset="0" stopColor="#ffe9b0" stopOpacity=".85" /><stop offset=".35" stopColor="#ffd27a" stopOpacity=".3" /><stop offset="1" stopColor="#ffc862" stopOpacity="0" /></radialGradient>;

export const Palm: React.FC<{x: number; y: number; s?: number; sway: number; leaf: string}> = ({x, y, s = 1, sway, leaf}) => <g transform={`translate(${x} ${y}) scale(${s})`}><path d="M0 0Q-6 -70 18 -138" fill="none" stroke="#a8714b" strokeWidth={17} strokeLinecap="round" /><g transform={`translate(18 -140) rotate(${sway})`}>{[-168, -130, -78, -34, 6].map((r, i) => <path key={r} transform={`rotate(${r})`} d="M0 0Q44 -34 92 6Q44 4 0 0Z" fill={leaf} stroke={leaf} strokeWidth={7} strokeLinejoin="round" opacity={i % 2 ? 1 : 0.88} />)}<circle cx={-5} cy={7} r={9} fill="#8a5a3c" /><circle cx={11} cy={9} r={9} fill="#a8714b" /></g></g>;
export type LightString = [[number, number], [number, number], number, number];
const lerpBulb = (a: [number, number], b: [number, number], sag: number, t: number): [number, number] => [lerp(a[0], b[0], t), lerp(a[1], b[1], t) + sag * 4 * t * (1 - t)];

/** 島的地面與左側碼頭 */
export const Ground: React.FC<{f: number; k: IslandTheme; /** 右側的棕櫚樹 */ palm?: boolean}> = ({f, k, palm = true}) => {
  const foam = 1 + Math.sin(f / 22) * 0.012;
  return (
    <>
      <ellipse cx={30} cy={14} rx={418 * foam} ry={50 * foam} fill={k.foam} opacity={0.4} /><ellipse cx={30} cy={10} rx={392} ry={40} fill={k.rock} />
      <path d="M-362 8Q-356 -36 -262 -50L330 -56Q412 -40 420 8Q300 40 30 42Q-250 40 -362 8Z" fill={k.sandEdge} /><path d="M-362 0Q-352 -46 -258 -62L330 -70Q414 -50 420 0Q300 28 30 30Q-250 28 -362 0Z" fill={k.sand} />
      <path d="M-222 -60Q-190 -104 -90 -108H230Q336 -104 362 -66Q300 -36 80 -36Q-150 -36 -222 -60Z" fill={k.grassEdge} /><path d="M-222 -66Q-190 -112 -90 -116H230Q336 -112 362 -70Q300 -46 80 -46Q-150 -46 -222 -66Z" fill={k.grass} />
      <path d="M12 -90H88L118 -44Q50 -40 -14 -45Z" fill={k.sand} />
      {/* 碼頭 */}
      {[-484, -418, -352].map((q) => <path key={q} d={`M${q} -26V22`} stroke="#8a5a3c" strokeWidth={14} strokeLinecap="round" />)}<rect x={-502} y={-34} width={196} height={18} rx={7} fill="#a8714b" /><path d={[-462, -422, -382, -342].map((q) => `M${q} -34V-16`).join('')} stroke="#8a5a3c" strokeWidth={4} /><path d="M-484 -34V-64" stroke="#8a5a3c" strokeWidth={12} strokeLinecap="round" /><circle cx={-484} cy={-68} r={9} fill={C.cream} />
      {palm && <Palm x={344} y={-68} s={0.95} sway={Math.sin(f / 24) * 3} leaf={k.leaf} />}
    </>
  );
};
/** 燈串：平常是暗的燈泡，亮燈後閃爍 */
export const LightStrings: React.FC<{f: number; L: number; glow: string; post: string; strings: LightString[]}> = ({f, L, glow, post, strings}) => (
  <>
    {[-268, 286].map((q) => <path key={q} d={`M${q} -64V-196`} stroke={post} strokeWidth={9} strokeLinecap="round" />)}
      {strings.map(([a, b, sag, n], i) => <g key={i}><path d={`M${a[0]} ${a[1]}Q${(a[0] + b[0]) / 2} ${(a[1] + b[1]) / 2 + sag * 2} ${b[0]} ${b[1]}`} fill="none" stroke="#1b1740" strokeWidth={4} opacity={0.7} />{Array.from({length: n}, (_, j) => { const [bx, y0] = lerpBulb(a, b, sag, (j + 0.5) / n), yy = y0 + 7; return <g key={j}><circle cx={bx} cy={yy} r={8} fill="#8f8aa8" />{L > 0 && <g opacity={L}><circle cx={bx} cy={yy} r={28} fill={glow} opacity={0.65 + 0.35 * Math.sin(f / 9 + i * 2 + j * 1.7)} /><circle cx={bx} cy={yy} r={8.5} fill={BULB_COLORS[(i + j) % 4]} /></g>}</g>; })}</g>)}
  </>
);
/** 比賽中的牌子；過長時截斷 */
export const LiveChip: React.FC<{x: number; y: number; text: string; s: number}> = ({x, y, text, s}) => { const q = fitText(text, {width: 420, size: 34, min: 24}); return <Chip x={x} y={y} text={q.lines[0]} size={q.size} s={s} bg={C.gold} fg={C.ink} />; };
/** 島的招牌木板：四周有燈泡，亮燈時兩組交替閃爍。中心在 (x, y) */
export const IslandSign: React.FC<{x: number; y: number; w?: number; h?: number; text: string; f: number; L: number; size?: number; bg: string; border: string; fg: string; litFg?: string}> = ({x, y, w = 236, h = 66, text, f, L, size = 42, bg, border, fg, litFg = '#fff6c8'}) => {
  const n = Math.round(w / 26), dots = Array.from({length: n * 2}, (_, i) => [-w / 2 + (w / n) * ((i % n) + 0.5), i < n ? -h / 2 : h / 2]), fit = {x: 0, cy: 0, width: w - 26, height: h - 16, size, min: 19, lines: 2 as const, text};
  return <g transform={`translate(${x} ${y})`}><rect x={-w / 2} y={-h / 2 + 6} width={w} height={h} rx={16} fill={C.night} opacity={0.28} /><rect x={-w / 2} y={-h / 2} width={w} height={h} rx={16} fill={bg} stroke={border} strokeWidth={7} />
    <FitText {...fit} fill={fg} />{L > 0 && <FitText {...fit} fill={litFg} o={clamp01(L)} />}
    {dots.map(([a, b], i) => <circle key={i} cx={a} cy={b} r={4} fill="#8f8aa8" />)}{L > 0 && [0, 1].map((j) => <g key={j} fill="#ffe98f" opacity={L * (0.62 + 0.38 * Math.sin(f / 7 + j * Math.PI))}>{dots.map(([a, b], i) => ((i + (i < n ? 0 : 1)) % 2 === j ? <circle key={i} cx={a} cy={b} r={4.6} /> : null))}</g>)}</g>;
};
/** 水面上的燈光倒影 */
export const Reflection: React.FC<{f: number; L: number; x: number}> = ({f, L, x}) => (L > 0 ? <g opacity={L * 0.5} fill="#ffe98f">{[0, 1, 2, 3].map((i) => <rect key={i} x={x - 80 + i * 14 + Math.sin(f / 16 + i * 2) * 10} y={50 + i * 13} width={160 - i * 28} height={5} rx={2.5} />)}</g> : null);
