import React from 'react';
import {C, FPS, SANS} from './tokens';

export type Ease = (x: number) => number;
export const clamp01 = (x: number) => Math.min(1, Math.max(0, x));
export const lerp = (a: number, b: number, p: number) => a + (b - a) * p;

/** 影片用的三條速度曲線（公式與原本的 Easing.* 相同） */
export const easeOutCubic: Ease = (x) => 1 - (1 - x) ** 3;
export const easeInOutCubic: Ease = (x) => (x < 0.5 ? (x * 2) ** 3 / 2 : 1 - ((1 - x) * 2) ** 3 / 2);
export const easeOutBack: Ease = (x) => { const t = 1 - x, s = 1.7; return 1 - t * t * ((s + 1) * t - s); };
/** 近似的 CSS 寫法（要完全一致請用上面的函式） */
export const CSS_EASE = {easeOutCubic: 'cubic-bezier(0.215,0.61,0.355,1)', easeInOutCubic: 'cubic-bezier(0.645,0.045,0.355,1)', easeOutBack: 'cubic-bezier(0.34,1.56,0.64,1)'};

/** 從 start 開始、歷時 duration 的 0→1 進度；單位自訂（秒或影格），三者一致即可 */
export const progress = (now: number, start: number, duration: number, ease: Ease = easeOutCubic) => ease(clamp01((now - start) / duration));

/** 秒 → 影格（30fps），元件內部的搖擺與眨眼都用影格計算 */
export const toFrame = (seconds: number) => Math.round(seconds * FPS * 1000) / 1000;
/** 固定亂數：同一個 i 永遠得到同一個值，伺服器端與瀏覽器端結果一致 */
export const rnd = (i: number) => { const x = Math.sin(i * 127.1 + 311.7) * 43758.5453; return x - Math.floor(x); };

/** 每個實例一組不重複的漸層 id，避免同頁多張 SVG 互相干擾 */
export const useSvgId = (idPrefix?: string) => { const id = React.useId(); return idPrefix ?? 'op' + id.replace(/[^\w-]/g, ''); };

export type GProps = {x?: number; y?: number; s?: number; sx?: number; sy?: number; r?: number; o?: number; children?: React.ReactNode};
/** 位移、旋轉、縮放、透明度群組 */
export const G: React.FC<GProps> = ({x = 0, y = 0, s = 1, sx, sy, r = 0, o = 1, children}) =>
  o <= 0.001 ? null : <g transform={`translate(${x} ${y}) rotate(${r}) scale(${sx ?? s} ${sy ?? s})`} opacity={o}>{children}</g>;

export type TextProps = {x: number; y: number; size?: number; fill?: string; w?: number; a?: 'start' | 'middle' | 'end'; font?: string; o?: number; stroke?: string; sw?: number; children: React.ReactNode; ls?: number};
export const T: React.FC<TextProps> = ({x, y, size = 34, fill = C.cream, w = 700, a = 'middle', font = SANS, o = 1, stroke, sw = 0, ls, children}) => (
  <text x={x} y={y} fontSize={size} fill={fill} fontWeight={w} textAnchor={a} fontFamily={font} opacity={o} stroke={stroke} strokeWidth={sw} paintOrder="stroke" strokeLinejoin="round" letterSpacing={ls} xmlSpace="preserve">{children}</text>
);

/** 估算文字寬度，單位是字級（中文字 1、英數依字形），略為高估以免溢出 */
export const textWidth = (s: string) => [...s].reduce((n, c) => n + (/[ .,:;'!|iIjl()]/.test(c) ? 0.38 : /[MWmw@%&]/.test(c) ? 0.98 : /[A-Z0-9]/.test(c) ? 0.7 : /[!-~]/.test(c) ? 0.63 : 1), 0) * 1.03;
export type FitOptions = {/** 可用寬度 */ width: number; /** 可用高度，多行時限制字級 */ height?: number; /** 最大字級 */ size: number; /** 最小字級，仍放不下就以「…」截斷 */ min?: number; /** 最多幾行，1 或 2 */ lines?: 1 | 2};
/** 讓任意長度的文字放進固定範圍：先縮小、再折成兩行、最後以「…」截斷 */
export const fitText = (text: string, {width, height = Infinity, size, min = size * 0.55, lines = 1}: FitOptions): {size: number; lines: string[]} => {
  const s = text.trim().replace(/\s+/g, ' '), c = [...s], low = Math.min(min, height / (lines * 1.12)), one = Math.min(size, height / 1.12, width / Math.max(0.01, textWidth(s)));
  let best = {size: one, lines: [s]};
  if (lines === 2 && one < size * 0.8 && c.length > 1) {
    const cuts = c.map((_, i) => i).slice(1), word = (q: string) => /[!-~]/.test(q), soft = cuts.filter((i) => !word(c[i]) || !word(c[i - 1]));
    for (const i of soft.length ? soft : cuts) { const a = c.slice(0, i).join('').trim(), b = c.slice(i).join('').trim(), z = Math.min(size, height / 2.24, width / Math.max(textWidth(a), textWidth(b), 0.01)); if (z > best.size + 0.01) best = {size: z, lines: [a, b]}; }
  }
  if (best.size >= low) return best;
  const out: string[] = []; let rest = c;
  for (let i = 0; i < lines && rest.length; i++) {
    const last = i === lines - 1; let n = rest.length;
    while (n > 0 && textWidth(rest.slice(0, n).join('') + (last && n < rest.length ? '…' : '')) * low > width) n--;
    out.push(rest.slice(0, n).join('').trim() + (last && n < rest.length ? '…' : '')); rest = rest.slice(n);
  }
  return {size: low, lines: out};
};
/** 不會溢出的文字：cy 是整塊文字的垂直中心 */
export const FitText: React.FC<Omit<TextProps, 'y' | 'size' | 'children'> & FitOptions & {cy: number; text: string}> = ({text, cy, width, height, size, min, lines, ...rest}) => {
  const q = fitText(text, {width, height, size, min, lines});
  return <>{q.lines.map((l, i) => <T key={i} {...rest} size={q.size} y={cy + q.size * 0.36 + (i - (q.lines.length - 1) / 2) * q.size * 1.12}>{l}</T>)}</>;
};

/** 獨立使用時的 <svg> 外框。label 有值時當成有意義的圖，否則對讀屏軟體隱藏 */
export const Frame: React.FC<React.SVGProps<SVGSVGElement> & {viewBox: string; label?: string}> = ({label, children, ...rest}) => (
  <svg xmlns="http://www.w3.org/2000/svg" {...(label ? {role: 'img', 'aria-label': label} : {'aria-hidden': true})} {...rest}>{children}</svg>
);
/** 各元件以預設位置（x=0, y=0, s=1）單獨顯示時的建議 viewBox */
export const VIEWBOX = {scene: '0 0 1920 1080', avatar: '-130 -300 260 320', octopus: '-34 -66 68 72', board: '-60 -60 920 930', boardWithLegs: '-60 -60 920 1100', card: '-64 -87 128 174', disc: '-52 -52 104 104', aiDesk: '-180 -265 360 285', aiLounge: '-225 -270 440 300', aiHead: '-88 -72 176 136', aiWalker: '-150 -335 300 355', aiTalk: '-230 -500 460 520', boat: '-230 -330 440 380', castleIsland: '-540 -620 1020 720', island: '-540 -620 1020 720', morph: '-170 -385 340 415', seaOctopus: '-120 -110 240 150', seaTall: '0 0 900 1050', building: '-330 -590 660 650', mini: '-20 -45 40 50', seated: '-42 -100 84 106', table: '-100 -122 200 130', cardTable: '-130 -142 260 150', reversiSet: '-165 -160 330 172', cardSet: '-190 -212 380 246'};
