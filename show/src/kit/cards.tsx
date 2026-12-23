import React from 'react';
import {CARD_THEME} from './tokens';
import type {CardTheme} from './tokens';
import {G, T, clamp01, easeInOutCubic, lerp} from './util';

export type SuitKey = 'S' | 'H' | 'D' | 'C';
export const RANKS = ['2', '3', '4', '5', '6', '7', '8', '9', '10', 'J', 'Q', 'K', 'A'];
export const SUITS: SuitKey[] = ['S', 'H', 'D', 'C'];
/** 牌面代號：點數 + 花色字母，例如 'QS'、'10H' */
export const DECK = SUITS.flatMap((s) => RANKS.map((r) => r + s));
export const suitOf = (c: string) => c.slice(-1) as SuitKey;
export const rankOf = (c: string) => c.slice(0, -1);

export const Suit: React.FC<{k: SuitKey; x?: number; y?: number; /** 顯示大小 */ s?: number; fill?: string}> = ({k, x = 0, y = 0, s = 28, fill}) => {
  const c = fill ?? (k === 'H' || k === 'D' ? CARD_THEME.red : CARD_THEME.black);
  const d = {
    H: 'M0 12C-6 5 -13 1 -13 -6C-13 -13 -4 -14 0 -7C4 -14 13 -13 13 -6C13 1 6 5 0 12Z', D: 'M0 -14L11 0L0 14L-11 0Z',
    S: 'M0 -14C6 -7 13 -3 13 3C13 9 5 10 2 6L5 14H-5L-2 6C-5 10 -13 9 -13 3C-13 -3 -6 -7 0 -14Z', C: '',
  }[k];
  return <g transform={`translate(${x} ${y}) scale(${s / 28})`} fill={c}>{k === 'C' ? <g><circle cx={0} cy={-7} r={6.6} /><circle cx={-7} cy={3} r={6.6} /><circle cx={7} cy={3} r={6.6} /><path d="M-2 -3H2L5 14H-5Z" /></g> : <path d={d} />}</g>;
};
export type CardProps = {/** 'QS'、'10H'…；只畫牌背時可省略 */ card?: string; /** 翻開程度：0 牌背、1 牌面，中間值是翻面過程 */ up?: number; /** 外圈光的顏色 */ glow?: string; /** 壓暗 0~1 */ dim?: number; theme?: Partial<CardTheme>};
/** 牌：原點在中心，110×156 */
export const Card: React.FC<CardProps> = ({card: c, up = c ? 1 : 0, glow, dim = 0, theme}) => {
  const th = {...CARD_THEME, ...theme};
  const face = !!c && up > 0.5, sx = Math.max(0.04, Math.abs(up * 2 - 1));
  const col = c && 'HD'.includes(suitOf(c)) ? th.red : th.black;
  return (
    <g transform={`scale(${sx} 1)`}>
      <rect x={-53} y={-74} width={110} height={156} rx={14} fill="#000" opacity={0.25} />
      {glow && <rect x={-62} y={-85} width={124} height={170} rx={20} fill={glow} opacity={0.95} />}
      <rect x={-55} y={-78} width={110} height={156} rx={14} fill={face ? th.face : th.back} stroke={face ? th.faceBorder : th.backBorder} strokeWidth={3} />
      {face ? (
        <g><T x={c.startsWith("10") ? -33 : -34} y={-38} size={c.startsWith("10") ? 31 : 40} fill={col}>{rankOf(c)}</T><Suit k={suitOf(c)} x={-34} y={-13} s={27} fill={col} /><Suit k={suitOf(c)} x={12} y={28} s={62} fill={col} /></g>
      ) : (
        <g><rect x={-44} y={-67} width={88} height={134} rx={9} fill="none" stroke={th.backDash} strokeWidth={3} strokeDasharray="7 7" /><circle r={24} fill={th.backOcto} /><circle cx={-9} cy={3} r={4} fill={th.backEye} /><circle cx={9} cy={3} r={4} fill={th.backEye} /></g>
      )}
      {dim > 0 && <rect x={-55} y={-78} width={110} height={156} rx={14} fill="#1b1033" opacity={dim} />}
    </g>
  );
};
export type CardPose = {x: number; y: number; r?: number; s?: number; up?: number; o?: number};
/** 牌從一個位置移到另一個位置（可同時翻面）；arc 是拋物線高度 */
export const MovingCard: React.FC<{card?: string; from: CardPose; to: CardPose; progress: number; arc?: number; glow?: string; dim?: number}> = ({card, from, to, progress, arc = 0, glow, dim}) => {
  const p = easeInOutCubic(clamp01(progress)), m = (k: keyof CardPose, d: number) => lerp(from[k] ?? d, to[k] ?? from[k] ?? d, p);
  return <G x={m('x', 0)} y={m('y', 0) - Math.sin(p * Math.PI) * arc} r={m('r', 0)} s={m('s', 1)} o={m('o', 1)}><Card card={card} up={m('up', card ? 1 : 0)} glow={glow} dim={dim} /></G>;
};
/** 一疊展開的牌背（別人的手牌），原點在中央 */
export const Fan: React.FC<{x?: number; y?: number; n: number; s?: number; r?: number}> = ({x, y, n, s = 0.42, r = 0}) => <G x={x} y={y} s={s} r={r}>{Array.from({length: n}, (_, i) => <G key={i} x={(i - (n - 1) / 2) * 30} y={Math.abs(i - (n - 1) / 2) * 4} r={(i - (n - 1) / 2) * 4}><Card /></G>)}</G>;
/** 傷心小棧的橢圓牌桌，原點在桌面中央，寬約 940、高約 490 */
export const CardTable: React.FC<{x?: number; y?: number; s?: number}> = ({x, y, s}) => <G x={x} y={y} s={s}><ellipse cx={0} cy={12} rx={470} ry={245} fill="#3c1530" opacity={0.55} /><ellipse rx={455} ry={235} fill="#2f7f6d" /><ellipse rx={425} ry={210} fill="none" stroke="#5db39d" strokeWidth={4} strokeDasharray="4 14" /></G>;
