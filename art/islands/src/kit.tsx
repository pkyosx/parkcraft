/** 三座新島共用的零件：時段配色、光暈、白煙、燈、岩石、植物。座標和地面塊相同：原點在底部中央 */
import React from 'react';
import {C} from './tokens';
import type {TimeOfDay} from './tokens';
import {useSvgId} from './util';

export type SceneProps = {x?: number; y?: number; mode?: TimeOfDay};
/** 白天、傍晚、夜晚三個值挑一個 */
export const pick = <T,>(mode: TimeOfDay, day: T, dusk: T, night: T): T => (mode === 'day' ? day : mode === 'dusk' ? dusk : night);

export const WOOD = {
  day: {light: '#d99b68', mid: '#c2835a', dark: '#8f5f40', roof: '#7a4a63', roofHi: '#94607a', wall: '#f0c89a'},
  dusk: {light: '#b9745c', mid: '#9c5c52', dark: '#6a3f49', roof: '#5a2f55', roofHi: '#77446a', wall: '#d89a82'},
  night: {light: '#6b4e67', mid: '#56405c', dark: '#33213f', roof: '#2d1f48', roofHi: '#463262', wall: '#77658a'},
};
export const STONE = {
  day: {a: '#9b8c95', b: '#bcaeb0', c: '#776a7c'},
  dusk: {a: '#80576f', b: '#a47887', c: '#5d3d5c'},
  night: {a: '#403862', b: '#564e7c', c: '#2a2448'},
};
export const LEAF = {
  day: {a: '#3fae8c', b: '#62bf96', c: '#2f8a72'},
  dusk: {a: '#4a7f7c', b: '#669a8d', c: '#38606a'},
  night: {a: '#28606a', b: '#366e78', c: '#1c4650'},
};
/** 暖光在白天幾乎看不到，傍晚開始亮 */
/** 招牌木板：夜晚用淺色，深色字才看得清楚 */
export const signBoard = (mode: TimeOfDay) => pick(mode, WOOD.day.light, '#c99074', '#d9c8e8');
export const lampLevel = (mode: TimeOfDay) => pick(mode, 0, 0.7, 1);
export const shade = (o = 0.22) => ({fill: C.night, opacity: o});

/** ry：畫框不夠高時把光暈壓扁，讓它在框內淡到全透明，不會被切出直邊 */
export const GlowDot: React.FC<{x: number; y: number; r: number; ry?: number; o?: number; color?: string}> = ({x, y, r, ry = r, o = 1, color = '#ffd27a'}) => {
  const id = useSvgId();
  return o <= 0 ? null : (
    <g opacity={o}>
      <radialGradient id={id}><stop offset="0" stopColor={color} stopOpacity=".8" /><stop offset=".45" stopColor={color} stopOpacity=".28" /><stop offset="1" stopColor={color} stopOpacity="0" /></radialGradient>
      {ry === r ? <circle cx={x} cy={y} r={r} fill={`url(#${id})`} /> : <ellipse cx={x} cy={y} rx={r} ry={ry} fill={`url(#${id})`} />}
    </g>
  );
};

/** 白煙與水面的循環動畫。放一次即可；系統開「減少動態效果」時全部停在原位 */
export const KIT_CSS = `@keyframes op-steam{0%{transform:translateY(8px) scale(.6);opacity:0}25%{opacity:1}100%{transform:translateY(-58px) scale(1.5);opacity:0}}
.op-steam{animation:op-steam 5s ease-out infinite;transform-box:fill-box;transform-origin:center}
@keyframes op-ripple{0%,100%{transform:scale(1)}50%{transform:scale(1.08)}}.op-ripple{animation:op-ripple 3.2s ease-in-out infinite;transform-box:fill-box;transform-origin:center}
@keyframes op-twinkle{50%{opacity:.25}}.op-twinkle{animation:op-twinkle 2.6s ease-in-out infinite}
@media(prefers-reduced-motion:reduce){.op-steam,.op-ripple,.op-twinkle{animation:none}}`;

/** 一縷白煙：三團往上飄。size 是最下面那一團的半徑 */
export const Steam: React.FC<{x: number; y: number; size?: number; mode?: TimeOfDay; delay?: number; o?: number}> = ({x, y, size = 14, mode = 'day', delay = 0, o = 1}) => {
  const fill = pick(mode, '#ffffff', '#ffd9d0', '#c9d8ff'), k = size / 14;
  return (
    <g transform={`translate(${x} ${y}) scale(${k})`} fill={fill} opacity={o}>
      {[[0, 0], [9, -20], [-4, -40]].map(([a, b], i) => (
        <g key={i} transform={`translate(${a} ${b})`}>
          <g className="op-steam" style={{animationDelay: `${-(delay + i * 1.67)}s`}}>
            <g opacity={pick(mode, 0.48 - i * 0.1, 0.4 - i * 0.08, 0.28 - i * 0.05)}><path d="M-19 6a10 10 0 0 1 6 -16a14 14 0 0 1 26 -2a10 10 0 0 1 6 18a12 7 0 0 1 -19 2a12 7 0 0 1 -19 -4Z" /></g>
          </g>
        </g>
      ))}
    </g>
  );
};

/** 圓潤的石頭：底部中央在 (x, y)；moss 是頂上的青苔 */
export const Rock: React.FC<{x: number; y: number; w: number; h?: number; mode?: TimeOfDay; moss?: boolean}> = ({x, y, w, h = w * 0.62, mode = 'day', moss}) => {
  const k = STONE[mode], a = w / 2;
  return (
    <g transform={`translate(${x} ${y})`}>
      <path d={`M${-a} 0C${-a * 1.08} ${-h * 0.7} ${-a * 0.55} ${-h} ${-a * 0.05} ${-h}C${a * 0.6} ${-h * 1.02} ${a * 1.06} ${-h * 0.64} ${a} 0C${a * 0.6} ${h * 0.14} ${-a * 0.6} ${h * 0.14} ${-a} 0Z`} fill={k.a} />
      <path d={`M${-a * 0.66} ${-h * 0.62}C${-a * 0.4} ${-h * 0.96} ${a * 0.2} ${-h * 0.98} ${a * 0.44} ${-h * 0.76}C${a * 0.02} ${-h * 0.64} ${-a * 0.3} ${-h * 0.56} ${-a * 0.66} ${-h * 0.62}Z`} fill={k.b} />
      <path d={`M${a * 0.98} ${-h * 0.2}C${a * 0.6} ${h * 0.08} ${-a * 0.5} ${h * 0.1} ${-a * 0.96} ${-h * 0.14}L${-a} 0C${-a * 0.6} ${h * 0.14} ${a * 0.6} ${h * 0.14} ${a} 0Z`} fill={k.c} />
      {moss && <path d={`M${-a * 0.62} ${-h * 0.82}Q${-a * 0.2} ${-h * 1.14} ${a * 0.34} ${-h * 0.92}Q${a * 0.14} ${-h * 0.7} ${-a * 0.06} ${-h * 0.82}Q${-a * 0.3} ${-h * 0.62} ${-a * 0.62} ${-h * 0.82}Z`} fill={LEAF[mode].b} />}
    </g>
  );
};

/** 竹叢：底部中央在 (x, y) */
export const Bamboo: React.FC<{x: number; y: number; h?: number; n?: number; mode?: TimeOfDay}> = ({x, y, h = 120, n = 3, mode = 'day'}) => {
  const k = LEAF[mode];
  return (
    <g transform={`translate(${x} ${y})`}>
      <ellipse rx={n * 12 + 8} ry={6} {...shade(0.2)} />
      {Array.from({length: n}, (_, i) => {
        const dx = (i - (n - 1) / 2) * 17, t = h * (1 - ((i * 37) % 23) / 100);
        return (
          <g key={i} transform={`translate(${dx} 0) rotate(${(i - (n - 1) / 2) * 3})`}>
            <rect x={-4.5} y={-t} width={9} height={t} rx={4} fill={i % 2 ? k.b : k.a} />
            {[0.28, 0.54, 0.8].map((q) => <rect key={q} x={-6} y={-t * q} width={12} height={3.4} rx={1.7} fill={k.c} />)}
            {[[-1, 0.96], [1, 0.82], [-1, 0.66]].map(([s, q]) => <path key={q} transform={`translate(0 ${-t * q}) scale(${s} 1)`} d="M2 0Q18 -14 34 -5Q18 4 2 0Z" fill={s > 0 ? k.a : k.b} />)}
          </g>
        );
      })}
    </g>
  );
};

/** 石燈籠：底部中央在 (x, y)，高約 70 */
export const StoneLamp: React.FC<{x: number; y: number; s?: number; mode?: TimeOfDay}> = ({x, y, s = 1, mode = 'day'}) => {
  const k = STONE[mode], L = lampLevel(mode);
  return (
    <g transform={`translate(${x} ${y}) scale(${s})`}>
      <ellipse rx={22} ry={5} {...shade(0.22)} />
      <GlowDot x={0} y={-42} r={62} o={L} />
      <rect x={-16} y={-10} width={32} height={10} rx={4} fill={k.c} /><rect x={-7} y={-30} width={14} height={22} fill={k.a} /><rect x={-19} y={-56} width={38} height={28} rx={6} fill={k.b} />
      <rect x={-10} y={-51} width={20} height={18} rx={5} fill={L > 0 ? '#ffe98f' : k.c} />
      <path d="M-30 -55Q-14 -62 -10 -74H10Q14 -62 30 -55Z" fill={k.a} /><circle cy={-76} r={6} fill={k.c} />
    </g>
  );
};

/** 紙燈籠：(x, y) 是吊掛點 */
export const PaperLamp: React.FC<{x: number; y: number; s?: number; mode?: TimeOfDay; color?: string}> = ({x, y, s = 1, mode = 'day', color = C.coral}) => {
  const L = lampLevel(mode);
  return (
    <g transform={`translate(${x} ${y}) scale(${s})`}>
      <GlowDot x={0} y={22} r={46} o={L} />
      <path d="M0 0V7" stroke={C.ink} strokeWidth={2} /><rect x={-9} y={6} width={18} height={6} rx={2} fill={C.ink} />
      <ellipse cy={24} rx={15} ry={14} fill={pick(mode, color, '#ff8f6a', '#ff9d72')} />
      {L > 0 && <ellipse cy={24} rx={8} ry={10} fill="#ffe9a8" opacity={0.75 * L} />}
      <path d="M-13 18H13M-15 24H15M-13 30H13" stroke={C.ink} strokeWidth={1} opacity={0.18} /><rect x={-8} y={36} width={16} height={5} rx={2} fill={C.ink} />
    </g>
  );
};

/** 角色的顏色跟著時段變暗：傍晚偏紅、夜晚偏藍紫 */
export const tone = (hex: string, mode: TimeOfDay) => {
  if (mode === 'day') return hex;
  const [to, p] = mode === 'dusk' ? [[160, 64, 106], 0.14] as const : [[29, 26, 74], 0.36] as const;
  return '#' + [1, 3, 5].map((i, j) => Math.round(parseInt(hex.slice(i, i + 2), 16) * (1 - p) + to[j] * p).toString(16).padStart(2, '0')).join('');
};
