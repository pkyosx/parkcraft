import React from 'react';
import {C} from './tokens';

/** ai AI（方形螢幕頭）、human 人類居民、avatar 化身（圓頭、背後有發條） */
export type MiniKind = 'ai' | 'human' | 'avatar';
export type MiniPose = 'stand' | 'walk' | 'sit';
export const MINI_KINDS: MiniKind[] = ['ai', 'human', 'avatar'];
export const MINI_POSES: MiniPose[] = ['stand', 'walk', 'sit'];
/** 走路每換一格前進的距離（scale=1） */
export const MINI_STEP = 9;
/** 走過的距離換算成走路的第幾格 */
export const miniFrame = (distance: number): 0 | 1 => ((Math.floor(distance / MINI_STEP) % 2 + 2) % 2) as 0 | 1;

export type MiniWalkerProps = {
  /** 腳底中央 */ x?: number; y?: number; /** 倍率；1 倍時高約 40 */ scale?: number; kind?: MiniKind; pose?: MiniPose; /** 走路的第幾格，用 miniFrame 算 */ frame?: 0 | 1; /** 面向左 */ flip?: boolean; /** 站著時也看向面對的方向 */ aside?: boolean;
  /** 人類的造型：short 短髮配短褲、bob 妹妹頭配洋裝 */ look?: 'short' | 'bob';
  /** 主色：AI 與化身的身體、人類的上衣或洋裝 */ color?: string; /** 腿與腳 */ legColor?: string;
  /** AI、化身：眼睛、外殼、螢幕 */ eyeColor?: string; shellColor?: string; screenColor?: string; /** 化身的發條與天線 */ keyColor?: string;
  /** 人類：皮膚、頭髮 */ skinColor?: string; hairColor?: string; shadow?: boolean;
};

const dot = (x: number, y: number, r: number) => `M${x - r} ${y}a${r} ${r} 0 1 1 ${r * 2} 0a${r} ${r} 0 1 1 ${-r * 2} 0Z`;
type Frame = 'stand' | 'walk0' | 'walk1' | 'sit';
/** 整個身體的高低：走路第二格抬高、坐下時降低；腿與影子會反向補回來，腳底永遠在 y=0 */
const DY: Record<Frame, number> = {stand: 0, walk0: 0, walk1: -1.5, sit: 5};
const LEGS: Record<Frame, string> = {
  stand: 'M-4 -9V-2.2h1M4 -9V-2.2h1', walk0: 'M-2 -9L-6.5 -2.6h1M2 -9L6.5 -2.4h1.4', walk1: 'M1 -8V-0.7h1.2M0 -8L-4 -4.4h.6', sit: 'M-4 -9.5L-9.5 -7.2h-.6M4 -9.5L9.5 -7.2h.6',
};
const HANDS: Record<Frame, [number, number][]> = {stand: [[-9, -12.5], [9, -12.5]], walk0: [[-9, -14.5], [9.5, -13.5]], walk1: [[-8.5, -12.5], [8.5, -12.5]], sit: [[-7.5, -12], [7.5, -12]]};
const ROBOT = 'M-3 -22H3A5.5 5.5 0 0 1 8.5 -16.5V-12A5 5 0 0 1 3.5 -7H-3.5A5 5 0 0 1 -8.5 -12V-16.5A5.5 5.5 0 0 1 -3 -22Z';
const SHIRT = 'M-3 -24H3Q7.4 -24 8.6 -19L10.4 -14.2L7 -12.4L6.4 -13.6V-8H-6.4V-13.6L-7 -12.4L-10.4 -14.2L-8.6 -19Q-7.4 -24 -3 -24Z';
const DRESS = 'M-3 -24H3Q7 -24 8.2 -19L10.2 -14.4L7 -12.6L6 -14.4L9 -6.4Q0 -3.6 -9 -6.4L-6 -14.4L-7 -12.6L-10.2 -14.4L-8.2 -19Q-7 -24 -3 -24Z';
const HAIR = {
  short: 'M-8.6 -29.6Q-10 -40.6 0 -40.6Q10 -40.6 8.6 -29.6L6.8 -30.4Q6.6 -34 3.6 -34.6Q-2 -33.4 -5.6 -35Q-6.8 -33.4 -6.8 -30.4Z',
  bob: 'M-10 -23.6V-31Q-10 -40.8 0 -40.8Q10 -40.8 10 -31V-23.6Q7 -22.4 6.4 -25V-31.4Q2.4 -31.6 -0.6 -35.2Q-2.4 -31.8 -6.4 -31.4V-25Q-7 -22.4 -10 -23.6Z',
};
const KEY = `M-7 -14.5H-11.5${dot(-13.2, -17.2, 2.4)}${dot(-13.2, -11.8, 2.4)}M0 -38V-41`;

/** 遠一點看的簡化角色，高約 40。含影子最多 7 個節點，沒有動畫與漸層，props 不變就不重畫 */
export const MiniWalker: React.FC<MiniWalkerProps> = React.memo(({x = 0, y = 0, scale: s = 1, kind = 'ai', pose = 'stand', frame = 0, flip, aside, look = 'short', color, legColor, eyeColor, shellColor, screenColor = '#27204f', keyColor = C.gold, skinColor = '#f2c09a', hairColor = '#5b3a2e', shadow = true}) => {
  const q: Frame = pose === 'walk' ? (frame ? 'walk1' : 'walk0') : pose, dy = DY[q], human = kind === 'human', ai = kind === 'ai', ex = pose === 'walk' || aside ? 1.8 : 0, hands = HANDS[q].map(([a, b]) => dot(a, b, human ? 2.2 : 2.9)).join('');
  const main = color ?? (human ? C.coral : ai ? C.lilac : C.mint), eye = eyeColor ?? (human ? C.ink : ai ? C.gold : '#9ff5e6');
  return (
    <g transform={`translate(${x} ${y + dy * s}) scale(${flip ? -s : s} ${s})`}>
      {shadow && <ellipse cy={-dy} rx={11} ry={2.6} fill="#000" opacity={0.22} />}
      {kind === 'avatar' && <path d={KEY} fill="none" stroke={keyColor} strokeWidth={2.4} strokeLinecap="round" />}
      <path d={LEGS[q]} fill="none" stroke={legColor ?? (human ? '#4a5a8c' : '#3b335c')} strokeWidth={4.4} strokeLinecap="round" strokeLinejoin="round" />
      {human ? <>
        <path d={look === 'bob' ? DRESS : SHIRT} fill={main} />
        <path d={dot(0, -30.6, 7.8) + hands} fill={skinColor} />
        <path d={HAIR[look]} fill={hairColor} />
        <path d={`M${-2.8 + ex} -30.2v1.6M${2.8 + ex} -30.2v1.6`} stroke={eye} strokeWidth={2} strokeLinecap="round" />
      </> : <>
        <path d={ROBOT + hands} fill={main} />
        {ai ? <rect x={-13} y={-38.5} width={26} height={17} rx={4.5} fill={screenColor} stroke={shellColor ?? '#e9e3ff'} strokeWidth={3} /> : <rect x={-10} y={-36} width={20} height={13} rx={6.5} fill={screenColor} stroke={shellColor ?? '#fffaf0'} strokeWidth={4.5} />}
        <path d={ai ? `M${-5 + ex} -32v4M${5 + ex} -32v4` : `M${-3.6 + ex} -30.4v1.8M${3.6 + ex} -30.4v1.8`} stroke={eye} strokeWidth={ai ? 3.2 : 3} strokeLinecap="round" />
      </>}
    </g>
  );
});
MiniWalker.displayName = 'MiniWalker';
