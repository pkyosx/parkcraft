/** 泡溫泉：只露出頭，頭上放毛巾，水面蓋住臉的下緣。AI、人類、化身通用 */
import React from 'react';
import {C} from './tokens';
import type {TimeOfDay} from './tokens';
import {AiHead, Avatar} from './characters';
import {MiniWalker} from './mini';
import {useSvgId} from './util';
import {GlowDot, lampLevel, pick, tone} from './kit';

export type SoakerKind = 'ai' | 'human' | 'avatar';
export type SoakerProps = {
  /** 水面和臉相交的位置 */ x?: number; y?: number; /** 倍率；1 倍時頭寬約 66 */ scale?: number; kind?: SoakerKind; mode?: TimeOfDay;
  color?: string; look?: 'short' | 'bob'; hairColor?: string; skinColor?: string; towel?: string; /** 閉眼微笑 */ relaxed?: boolean;
  /** 水色 */ water?: string; /** 靠燈的那一側留暖光：-1 左、1 右 */ warm?: -1 | 1;
};
/** 頭往下沉多少 */
const SINK = 9;

const Towel: React.FC<{y: number; color: string; stripe: string}> = ({y, color, stripe}) => (
  <g transform={`translate(2 ${y}) rotate(-6)`}>
    <rect x={-23} y={-13} width={46} height={15} rx={7} fill={color} />
    <rect x={-17} y={-19} width={34} height={11} rx={5.5} fill={color} />
    <path d="M-23 -5H23" stroke={C.night} strokeWidth={1.6} opacity={0.14} /><path d="M9 -19V2M14 -18V2" stroke={stripe} strokeWidth={2.6} opacity={0.85} />
  </g>
);

export const Soaker: React.FC<SoakerProps> = ({x = 0, y = 0, scale = 1, kind = 'ai', mode = 'day', color, look = 'short', hairColor = '#5b3a2e', skinColor = '#f2c09a', towel = '#fffdf6', relaxed = true, water, warm}) => {
  const id = useSvgId(), t = (c: string) => tone(c, mode), w = water ?? pick(mode, '#bdf0e8', '#ffd0c2', '#8fb4ee');
  const skin = t(skinColor);
  const head = (
    <g transform={`translate(0 ${SINK})`}>
      {kind === 'ai' && <g transform="translate(0 -20) scale(.43)"><AiHead mood={relaxed ? 'happy' : 'ok'} eyeOpen={1} shellColor={t(color ?? '#e9e3ff')} screenColor={t('#27204f')} labelColor={t('#fff4dc')} /></g>}
      {/* Avatar 的頭中心在腳底上方 172 */}
      {kind === 'avatar' && <Avatar y={-24 + 172 * 0.45} scale={0.45} color={t(color ?? C.coral)} shellColor={t('#fffaf0')} screenColor={t('#2a2440')} keyColor="none" mood={relaxed ? 'happy' : 'ok'} wind={0} />}
      {kind === 'human' && <>
        {/* MiniWalker 沒有閉眼，把眼睛塗成膚色再另外畫 */}
        <MiniWalker y={-24 + 30.6 * 4} scale={4} kind="human" look={look} color={t(color ?? '#ff7d61')} hairColor={t(hairColor)} skinColor={skin} eyeColor={relaxed ? skin : C.ink} shadow={false} />
        {relaxed && <><path d="M-16 -21Q-11 -28 -6 -21M6 -21Q11 -28 16 -21M-6 -13Q0 -7 6 -13" fill="none" stroke={t(C.ink)} strokeWidth={3} strokeLinecap="round" /><g fill={t('#ff9d86')} opacity={0.75}><ellipse cx={-19} cy={-14} rx={6} ry={3.6} /><ellipse cx={19} cy={-14} rx={6} ry={3.6} /></g></>}
      </>}
      <Towel y={kind === 'human' ? -60 : kind === 'ai' ? -46 : -50} color={t(towel)} stripe={t(C.coral)} />
    </g>
  );
  return (
    <g transform={`translate(${x} ${y}) scale(${scale})`}>
      <ellipse className="op-ripple" cy={2} rx={62} ry={15} fill="none" stroke={w} strokeWidth={2} opacity={0.4} />
      <clipPath id={`${id}a`}><path d="M-80 -140H80V0Q40 7 0 2Q-40 -3 -80 3Z" /></clipPath>
      <clipPath id={`${id}b`}><path d="M-80 3Q-40 -3 0 2Q40 7 80 0V30H-80Z" /></clipPath>
      <g clipPath={`url(#${id}a)`}>{head}</g>
      {/* 水面下的部分淡淡透出來 */}
      <g clipPath={`url(#${id}b)`} opacity={0.3}>{head}</g>
      {warm && lampLevel(mode) > 0 && <GlowDot x={warm * 26} y={-18} r={34} o={lampLevel(mode) * 0.55} />}
      <ellipse cy={7} rx={40} ry={8} fill={w} opacity={0.22} />
      <ellipse className="op-ripple" cy={3} rx={45} ry={9} fill="none" stroke={w} strokeWidth={3} opacity={0.8} />
      <path d="M-40 2Q-20 9 0 4Q20 0 40 4" fill="none" stroke={w} strokeWidth={4} strokeLinecap="round" />
    </g>
  );
};
