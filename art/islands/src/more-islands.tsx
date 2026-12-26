import React from 'react';
import {C, ISLAND_THEME, TENT_THEME} from './tokens';
import type {TentTheme} from './tokens';
import {clamp01, easeOutBack, toFrame, useSvgId} from './util';
import {Glow, Ground, IslandSign, LiveChip, Palm, Reflection} from './island-base';
import {TentBody} from './buildings';
import type {IslandProps} from './island-base';

export type TentIslandProps = IslandProps & {/** 帳篷配色 */ tentTheme?: Partial<TentTheme>; flagColor?: string};
/** 帳篷島（傷心小棧）：紅白條紋的馬戲團大帳篷，屋頂有四種花色 */
export const TentIsland: React.FC<TentIslandProps> = ({x = 0, y = 0, scale = 1, time = 0, mode = 'day', lit = 0, sign = '傷心小棧', liveText = '比賽中', children, theme, tentTheme, flagColor = C.gold, idPrefix}) => {
  const id = useSvgId(idPrefix), k = {...ISLAND_THEME[mode], ...theme}, q = {...TENT_THEME[mode], ...tentTheme}, f = toFrame(time), L = clamp01(lit), cx = 50;
  return (
    <g transform={`translate(${x} ${y}) scale(${scale})`}><defs><Glow id={`${id}-glow`} /></defs>
      <Ground f={f} k={k} />
      <TentBody id={id} f={f} k={k} q={q} L={L} sign={sign} liveText={liveText} flagColor={flagColor} />
      <Reflection f={f} L={L} x={cx} />{children}
    </g>
  );
};

/** 空島：給未來的新遊戲。只有預定地與招牌，填上 sign 就能先掛名字，建築可以用 children 疊上去 */
export const EmptyIsland: React.FC<IslandProps & {/** 預定地的木樁與繩子 */ plot?: boolean}> = ({x = 0, y = 0, scale = 1, time = 0, mode = 'day', lit = 0, sign = '敬請期待', liveText = '', plot = true, children, theme, idPrefix}) => {
  const id = useSvgId(idPrefix), k = {...ISLAND_THEME[mode], ...theme}, f = toFrame(time), L = clamp01(lit), glow = `url(#${id}-glow)`, day = mode === 'day', wood = day ? '#a8714b' : '#7f4b50', woodD = day ? '#8a5a3c' : '#5d3b52';
  return (
    <g transform={`translate(${x} ${y}) scale(${scale})`}><defs><Glow id={`${id}-glow`} /></defs>
      <Ground f={f} k={k} /><Palm x={262} y={-92} s={0.74} sway={Math.sin(f / 21 + 1) * 3} leaf={k.leaf} />
      <g><path d="M-92 -96Q-96 -132 -62 -134Q-34 -136 -28 -112L-20 -94Z" fill={k.rock} /><path d="M-62 -134Q-34 -136 -28 -112L-20 -94H-52Q-46 -118 -62 -134Z" fill={C.night} opacity={0.16} /></g>
      {plot && <g><path d="M-6 -88H190L222 -60H-40Z" fill={k.sand} opacity={0.75} /><path d="M-6 -102Q92 -90 190 -102M190 -102Q210 -82 222 -74M-6 -102Q-26 -82 -40 -74M-40 -74Q91 -58 222 -74" fill="none" stroke={C.cream} strokeWidth={4} strokeLinecap="round" />{[[-6, -84], [190, -84], [-40, -54], [222, -54]].map(([a, b]) => <path key={a} d={`M${a} ${b}v-24`} stroke={woodD} strokeWidth={9} strokeLinecap="round" />)}</g>}
      {L > 0 && <ellipse cx={91} cy={-196} rx={230} ry={150} fill={glow} opacity={L * 0.6} />}
      <path d="M16 -78V-206M166 -78V-206" stroke={woodD} strokeWidth={13} strokeLinecap="round" /><IslandSign x={91} y={-190} w={250} h={84} size={46} text={sign} f={f} L={L} bg={wood} border={woodD} fg={C.cream} />
      {L > 0 && liveText && <LiveChip x={91} y={-282 + Math.sin(f / 14) * 4} text={liveText} s={easeOutBack(L)} />}
      <g fill={k.leaf}><circle cx={-150} cy={-84} r={18} /><circle cx={-128} cy={-81} r={14} /><circle cx={300} cy={-76} r={18} /></g>
      <Reflection f={f} L={L} x={91} />{children}
    </g>
  );
};
