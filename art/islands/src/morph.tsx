import React from 'react';
import {C, FPS, MOTION} from './tokens';
import {clamp01, easeInOutCubic, useSvgId} from './util';
import {Avatar} from './characters';
import type {AiColors, AvatarProps} from './characters';
import {Glow} from './island-base';
import {AiWalker, HeadWear} from './walker';
import type {AiAccessory, AiWalkerProps} from './walker';

/** 同一個 AI 與它的化身共用的一組顏色；只給 main 就夠用 */
export type CharacterPalette = {/** 主色：身體與手臂 */ main: string; /** 眼睛 */ eye?: string; /** 頭的外殼 */ shell?: string; /** 螢幕底色 */ screen?: string; /** 手掌 */ hand?: string; /** 腳 */ foot?: string; /** 化身背後的發條 */ key?: string};
export const DEFAULT_PALETTE: Required<CharacterPalette> = {main: C.lilac, eye: C.gold, shell: '#e9e3ff', screen: '#27204f', hand: C.cream, foot: '#3b335c', key: C.gold};
/** 換成 AiWalker 的顏色 props */
export const aiColors = (p: Partial<CharacterPalette> = {}): AiColors & {footColor: string} => { const q = {...DEFAULT_PALETTE, ...p}; return {bodyColor: q.main, eyeColor: q.eye, shellColor: q.shell, screenColor: q.screen, handColor: q.hand, footColor: q.foot}; };
/** 換成 Avatar 的顏色 props */
export const avatarColors = (p: Partial<CharacterPalette> = {}): Pick<AvatarProps, 'color' | 'eyeColor' | 'shellColor' | 'screenColor' | 'handColor' | 'footColor' | 'keyColor'> => { const q = {...DEFAULT_PALETTE, ...p}; return {color: q.main, eyeColor: q.eye, shellColor: q.shell, screenColor: q.screen, handColor: q.hand, footColor: q.foot, keyColor: q.key}; };

export type AiAvatarProps = Omit<AvatarProps, 'dice'> & {palette?: Partial<CharacterPalette>; /** 化身只會戴上船長帽、草帽、耳機，其他配件不畫 */ accessories?: AiAccessory[]; accessoryColors?: AiWalkerProps['accessoryColors']};
/** 某個 AI 的化身：發條機器人，沿用同一組顏色與頭飾 */
export const AiAvatar: React.FC<AiAvatarProps> = ({palette, accessories, accessoryColors, ...p}) => <Avatar arm={15} armL={15} {...avatarColors(palette)} headExtra={<HeadWear accessories={accessories} colors={accessoryColors} />} {...p} />;

/** 變身的建議秒數 */
export const MORPH_SECONDS = MOTION.morph.frames / FPS;
export type AiMorphProps = {
  /** 腳底中央 */ x?: number; y?: number; scale?: number; time?: number; /** 0~1，約 1 秒 */ progress: number; /** avatar：AI 變成化身；ai：化身變回 AI */ to?: 'avatar' | 'ai';
  palette?: Partial<CharacterPalette>; accessories?: AiAccessory[]; accessoryColors?: AiWalkerProps['accessoryColors']; /** 只給 AI 或只給化身的其他 props */ ai?: Partial<AiWalkerProps>; avatar?: Partial<AvatarProps>; idPrefix?: string;
};
/** 變身：原地轉圈，光圈由下往上掃過，轉到側面的瞬間換成另一個樣子。變回 AI 時光圈由上往下 */
export const AiMorph: React.FC<AiMorphProps> = ({x = 0, y = 0, scale = 1, time = 0, progress, to = 'avatar', palette, accessories, accessoryColors, ai, avatar, idPrefix}) => {
  const id = useSvgId(idPrefix), p = clamp01(progress), m = to === 'avatar' ? p : 1 - p, main = palette?.main ?? DEFAULT_PALETTE.main, e = easeInOutCubic(m), on = Math.sin(Math.PI * m), moving = p > 0 && p < 1;
  // 一圈半：m=0.5 時剛好轉到側面，看不到換造型的接點
  const turn = moving ? Math.max(0.05, Math.abs(Math.cos(e * Math.PI * 3))) : 1, lift = 24 * on, ringY = -6 - 268 * e;
  const ring = (front: boolean) => [0, 1].map((i) => { const yy = ringY + (i ? 42 : 0) * on, rx = 112 - i * 16; return <path key={i} d={`M${-rx} ${yy}A${rx} ${rx * 0.24} 0 0 ${front ? 0 : 1} ${rx} ${yy}`} fill="none" stroke={i ? C.cream : C.gold} strokeWidth={i ? 7 : 11} strokeLinecap="round" opacity={Math.min(1, on * 1.6) * (front ? 1 : 0.55)} />; });
  return (
    <g transform={`translate(${x} ${y}) scale(${scale})`}>
      {moving && <><defs><Glow id={`${id}-glow`} /></defs><ellipse cy={-130} rx={165 * on + 10} ry={185 * on + 10} fill={`url(#${id}-glow)`} opacity={on * 0.9} /><ellipse rx={62 + 46 * on} ry={11 + 8 * on} fill={main} opacity={on * 0.55} />{ring(false)}</>}
      <g transform={`translate(0 ${-lift}) scale(${turn} ${1 + on * 0.04})`}>
        {m < 0.5 ? <AiWalker {...aiColors(palette)} accessories={accessories} accessoryColors={accessoryColors} time={time} {...ai} shadow={!moving} /> : <AiAvatar palette={palette} accessories={accessories} accessoryColors={accessoryColors} time={time} {...avatar} />}
      </g>
      {moving && <>{ring(true)}{Array.from({length: 8}, (_, i) => { const a = (i / 8) * Math.PI * 2 + e * 3, r = 96 + 52 * on; return <circle key={i} cx={Math.cos(a) * r} cy={-140 + Math.sin(a) * r * 0.95} r={7 * on} fill={i % 2 ? main : C.cream} />; })}</>}
    </g>
  );
};
