import React from 'react';
import {C, FPS, MOTION} from './tokens';
import type {IslandMode} from './tokens';
import {clamp01, easeInOutCubic, lerp, toFrame, useSvgId} from './util';
import {Octopus} from './characters';
import type {OctopusProps} from './characters';

const S = MOTION.seaOctopus;
/** 探頭循環：依秒數回傳 0~1（浮著、沉下去、藏起來、再冒出來）。0 秒時是浮著的，減少動態效果時看得到小章魚 */
export const octopusPeek = (time: number) => {
  const f = toFrame(time) % (S.holdFrames + S.sinkFrames + S.hiddenFrames + S.riseFrames), a = f - S.holdFrames, b = a - S.sinkFrames - S.hiddenFrames;
  return easeInOutCubic(a < 0 ? 1 : b < 0 ? 1 - clamp01(a / S.sinkFrames) : clamp01(b / S.riseFrames));
};
/** 在兩點之間來回游：回傳 x 與面向，直接展開給 SeaOctopus */
export const octopusSwim = (time: number, x0: number, x1: number, seconds = S.swimFrames / FPS): {x: number; heading: number} => { const a = (time / seconds) * Math.PI * 2 + 1; return {x: lerp(x0, x1, 0.5 - 0.5 * Math.cos(a)), heading: Math.sin(a) * (x1 < x0 ? -1 : 1)}; };

export type SeaOctopusProps = Pick<OctopusProps, 'bodyColor' | 'headphoneColor' | 'eyeColor' | 'blushColor' | 'eyeOpen' | 'look'> & {
  /** 水面的位置 */ x?: number; y?: number; /** 顯示寬度 */ size?: number; time?: number; /** swim 游泳（有觸手划水與水痕）、peek 從水裡探頭 */ action?: 'swim' | 'peek';
  /** 露出水面的程度：0 完全在水裡、1 露出臉；搭配 octopusPeek */ rise?: number; /** 游的方向與力道 -1~1，負的往左 */ heading?: number; mode?: IslandMode; foamColor?: string; idPrefix?: string;
};
/** 海裡的小章魚：官方造型，水面以下遮住 */
export const SeaOctopus: React.FC<SeaOctopusProps> = ({x = 0, y = 0, size = 110, time = 0, action = 'swim', rise = 1, heading = action === 'swim' ? 1 : 0, look, mode = 'day', foamColor = mode === 'day' ? '#e8fbf4' : '#ffd0b4', bodyColor = C.octo, idPrefix, ...colors}) => {
  const id = useSvgId(idPrefix), f = toFrame(time), u = size / 64, swim = action === 'swim', up = clamp01(rise), h = Math.max(-1, Math.min(1, heading)), d = h < 0 ? -1 : 1, bob = Math.sin(f / 13) * 1.6 * up;
  // 圖形高 64、腳底在 59.5；露出時水面約在臉頰下方
  const foot = lerp(62, 15, up) + bob, ripple = (i: number) => 1 + 0.08 * Math.sin(f / 11 + i * 2);
  return (
    <g transform={`translate(${x} ${y}) scale(${u})`}>
      <defs><clipPath id={`${id}-water`}><path d="M-90 -90H90V0Q60 3 30 0T-30 0T-90 0Z" /></clipPath></defs>
      {up > 0.02 && <ellipse cy={3} rx={36 * ripple(0)} ry={6} fill={C.night} opacity={0.16 * up} />}
      <g clipPath={`url(#${id}-water)`}>
        {swim && up > 0.02 && [0, 1].map((i) => { const a = f / 9 + i * Math.PI, top = (9 + 6 * Math.sin(a)) * up; return <path key={i} d={`M${-d * (28 + i * 15)} 8Q${-d * (33 + i * 15)} ${-top * 2} ${-d * (41 + i * 15)} 8`} fill="none" stroke={bodyColor} strokeWidth={8 - i * 1.5} strokeLinecap="round" />; })}
        {up > 0.01 && <Octopus {...colors} bodyColor={bodyColor} y={foot} size={64} time={time} tilt={swim ? h * 6 : Math.sin(f / 21) * 3 * up} look={look ?? (swim ? [h, 0] : [Math.sin(f / 26), -0.2])} />}
      </g>
      <g fill="none" stroke={foamColor} strokeLinecap="round"><path d={`M${-27 * ripple(1)} 2Q-14 5 0 3T${27 * ripple(1)} 2`} strokeWidth={3.2} opacity={0.35 + 0.55 * up} /><path d={`M${-40 * ripple(2)} 7Q-34 10 -24 10M${40 * ripple(2)} 7Q34 10 24 10`} strokeWidth={2.4} opacity={0.3 + 0.3 * up} />
        {swim && <path d={`M${-d * 46} 4h${-d * (10 + 6 * Math.abs(h))}M${-d * 52} 10h${-d * (16 + 8 * Math.abs(h))}`} strokeWidth={2.6} opacity={0.6 * up * Math.abs(h)} />}</g>
    </g>
  );
};
