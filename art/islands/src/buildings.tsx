import React from 'react';
import {C, ISLAND_THEME, NIGHT_ISLAND_THEME, NIGHT_TENT_THEME, TENT_THEME} from './tokens';
import type {IslandTheme, TentTheme, TimeOfDay} from './tokens';
import {FitText, G, clamp01, easeOutBack, toFrame, useSvgId} from './util';
import {Disc} from './board';
import {Suit} from './cards';
import {Glow, IslandSign, LightStrings, LiveChip} from './island-base';
import type {LightString} from './island-base';

const WARM = '#ffe98f';
type BodyProps = {id: string; f: number; k: IslandTheme; L: number; sign: string; liveText: string; lights?: boolean; bushes?: boolean};

/** 城堡本體，用島的座標（底部中央在 (50, -88)）。CastleIsland 與 CastleBuilding 共用；漸層 `${id}-glow` 由外層提供 */
export const CastleBody: React.FC<BodyProps & {flagColors: [string, string]}> = ({id, f, k, L, sign, liveText, flagColors, lights = true, bushes = true}) => {
  const glow = `url(#${id}-glow)`, cx = 50, by = -88, warm = WARM, fit = {x: cx, cy: by - 166.5, width: 152, height: 60, size: 46, min: 20, lines: 2 as const, text: sign};
  const strings: LightString[] = [[[cx - 80, by - 316], [cx + 80, by - 316], 26, 5], [[-268, -196], [cx - 170, by - 316], 26, 5], [[cx + 170, by - 316], [286, -196], 26, 3]];
  return (
    <>
      {/* 城堡 */}
      {L > 0 && <ellipse cx={cx} cy={by - 170} rx={420} ry={330} fill={glow} opacity={L * 0.55} />}
      {([-125, 125] as const).map((d, i) => { const tx = cx + d, w = Math.sin(f / 7 + i) * 5; return <g key={d}>
        <path d={`M${tx} ${by - 340}V${by - 414}`} stroke={C.cream} strokeWidth={6} strokeLinecap="round" /><path d={`M${tx + 2} ${by - 412}Q${tx + 26} ${by - 418 + w} ${tx + 58} ${by - 394 + w}Q${tx + 26} ${by - 384 + w} ${tx + 2} ${by - 376}Z`} fill={flagColors[i]} />
        <rect x={tx - 45} y={by - 316} width={90} height={316} fill={k.tower} />{[-45, -11, 23].map((q) => <rect key={q} x={tx + q} y={by - 342} width={22} height={30} fill={k.tower} />)}<rect x={tx - 45} y={by - 300} width={90} height={8} fill={k.checkB} opacity={0.35} />
        <rect x={tx - 15} y={by - 262} width={30} height={64} rx={15} fill={k.windowOff} />{L > 0 && <g opacity={L}><circle cx={tx} cy={by - 230} r={62} fill={glow} /><rect x={tx - 15} y={by - 262} width={30} height={64} rx={15} fill={warm} /></g>}
        <circle cx={tx} cy={by - 118} r={34} fill={k.checkB} opacity={0.45} /><G x={tx} y={by - 118} s={0.62}><Disc cx={0} cy={0} color={i ? 'W' : 'B'} /></G>
      </g>; })}
      <rect x={cx - 85} y={by - 244} width={170} height={244} fill={k.wall} />{Array.from({length: 14}, (_, i) => <rect key={i} x={cx - 84 + (i % 7) * 24} y={by - 244 + (i > 6 ? 24 : 0)} width={24} height={24} fill={((i % 7) + (i > 6 ? 1 : 0)) % 2 ? k.checkA : k.checkB} />)}
      <path d={`M${cx - 46} ${by}V${by - 86}A46 46 0 0 1 ${cx + 46} ${by - 86}V${by}Z`} fill={k.windowOff} /><path d={`M${cx} ${by - 130}V${by}`} stroke={k.checkA} strokeWidth={4} opacity={0.5} /><circle cx={cx - 11} cy={by - 58} r={5} fill={C.gold} /><circle cx={cx + 11} cy={by - 58} r={5} fill={C.gold} />
      {L > 0 && <g opacity={L}><circle cx={cx} cy={by - 70} r={132} fill={glow} /><path d={`M${cx - 46} ${by}V${by - 86}A46 46 0 0 1 ${cx + 46} ${by - 86}V${by}Z`} fill={warm} /><path d={`M${cx - 40} ${by}H${cx + 40}L${cx + 74} ${by + 44}H${cx - 70}Z`} fill={warm} opacity={0.45} /></g>}
      <FitText {...fit} fill={k.checkA} stroke={k.checkB} sw={8} />{L > 0 && <FitText {...fit} fill="#b8fff2" stroke="#1f7a74" sw={8} o={L} />}
      {/* 燈串：平常是暗的燈泡，亮燈後閃爍 */}
      {lights && <LightStrings f={f} L={L} glow={glow} post={k.checkB} strings={strings} />}
      {L > 0 && liveText && <LiveChip x={cx} y={by - 466 + Math.sin(f / 14) * 4} text={liveText} s={easeOutBack(L)} />}
      {bushes && <g fill={k.leaf}><circle cx={-138} cy={-92} r={22} /><circle cx={-112} cy={-88} r={18} /><circle cx={222} cy={-84} r={24} /><circle cx={250} cy={-78} r={18} /></g>}
    </>
  );
};

/** 帳篷本體，用島的座標（底部中央在 (50, -88)）。TentIsland 與 TentBuilding 共用 */
export const TentBody: React.FC<BodyProps & {q: TentTheme; flagColor: string}> = ({id, f, k, q, L, sign, liveText, flagColor, lights = true, bushes = true}) => {
  const glow = `url(#${id}-glow)`, cx = 50, by = -88, wave = Math.sin(f / 7) * 5;
  // 屋頂七條，從帳頂 (0,-376) 彎到屋簷 y=-150
  const edge = (i: number) => -182 + i * 52, roof = (i: number) => `M0 -376Q${edge(i) * 0.27} -225 ${edge(i)} -150H${edge(i + 1)}Q${edge(i + 1) * 0.27} -225 0 -376Z`, outline = 'M0 -376Q-49 -225 -182 -150H182Q49 -225 0 -376Z';
  const wall = (i: number) => `M${-140 + i * 40} -156H${-100 + i * 40}L${(-100 + i * 40) * 1.07} 0H${(-140 + i * 40) * 1.07}Z`, door = 'M-46 0V-52Q-40 -84 0 -98Q40 -84 46 -52V0Z';
  return (
    <>
      {L > 0 && <ellipse cx={cx} cy={by - 170} rx={410} ry={320} fill={glow} opacity={L * 0.55} />}
      <g transform={`translate(${cx} ${by})`}>
        {/* 小攤位 */}
        <g transform="translate(206 8)"><rect x={-42} y={-74} width={84} height={74} fill={q.wallB} /><rect x={-32} y={-52} width={64} height={28} rx={5} fill={q.dark} />{L > 0 && <rect x={-32} y={-52} width={64} height={28} rx={5} fill={WARM} opacity={L} />}<rect x={-48} y={-26} width={96} height={11} rx={5} fill="#a8714b" />{[0, 1, 2, 3].map((i) => <path key={i} d={`M${-52 + i * 26} -74L${-40 + i * 20} -104H${-20 + i * 20}L${-26 + i * 26} -74a13 11 0 0 1 -26 0Z`} fill={i % 2 ? q.cream : q.stall} />)}</g>
        {/* 旗與帳篷 */}
        <path d="M0 -372V-436" stroke={q.cream} strokeWidth={6} strokeLinecap="round" /><path d={`M2 -434Q28 ${-440 + wave} 62 ${-416 + wave}Q28 ${-406 + wave} 2 -398Z`} fill={flagColor} />
        {Array.from({length: 7}, (_, i) => <path key={i} d={wall(i)} fill={i % 2 ? q.wallB : q.wallA} />)}<path d="M-140 -156H140V-126H-140Z" fill={C.night} opacity={0.22} />
        {L > 0 && <ellipse cy={-60} rx={175} ry={112} fill={glow} opacity={L * 0.8} />}
        {Array.from({length: 7}, (_, i) => <path key={i} d={roof(i) + `M${edge(i)} -151a26 21 0 0 0 52 0Z`} fill={i % 2 ? q.red : q.cream} />)}<path d="M0 -376Q49 -225 182 -150H78Q21 -225 0 -376Z" fill={C.night} opacity={0.1} />
        {L > 0 && <path d={outline} fill="#ffd27a" opacity={L * 0.2} />}
        {(['C', 'H', 'S', 'D'] as const).map((s, i) => <Suit key={s} k={s} x={[-104, -35, 35, 104][i]} y={-191} s={25} fill={i % 2 ? q.suitRed : q.suitBlack} />)}
        <path d={door} fill={q.dark} />{L > 0 && <g opacity={L}><path d={door} fill={WARM} /><path d="M-42 0H42L78 44H-72Z" fill={WARM} opacity={0.45} /></g>}
        <path d="M0 -98Q-40 -84 -46 -52V0H-34Q-34 -56 0 -98ZM0 -98Q40 -84 46 -52V0H34Q34 -56 0 -98Z" fill={q.red} />
        <IslandSign x={0} y={-124} text={sign} f={f} L={L} bg={q.sign} border={q.red} fg={q.signText} />
      </g>
      {lights && <LightStrings f={f} L={L} glow={glow} post={q.sign} strings={[[[-268, -196], [cx - 180, by - 150], 16, 4], [[cx + 180, by - 150], [286, -196], 8, 2]]} />}
      {L > 0 && liveText && <LiveChip x={cx} y={by - 486 + Math.sin(f / 14) * 4} text={liveText} s={easeOutBack(L)} />}
      {bushes && <g fill={k.leaf}><circle cx={-150} cy={-88} r={20} /><circle cx={-126} cy={-85} r={16} /></g>}
    </>
  );
};

export type BuildingProps = {
  /** 建築底部中央，也就是門口碰到地面的位置 */ x?: number; y?: number; scale?: number; time?: number; /** day 白天、dusk 傍晚、night 夜晚 */ mode?: TimeOfDay;
  /** 亮燈程度：0 平常、1 比賽中 */ lit?: number; /** 招牌（遊戲名稱） */ sign?: string; /** 比賽中的牌子；空字串就不畫 */ liveText?: string;
  /** 兩側的燈串與燈柱 */ lights?: boolean; /** 牆腳的樹叢 */ bushes?: boolean; /** 地面上的影子 */ shadow?: boolean; theme?: Partial<IslandTheme>; idPrefix?: string;
};
const Stand: React.FC<{p: BuildingProps; id: string; w: number; children: React.ReactNode}> = ({p: {x = 0, y = 0, scale = 1, shadow = true}, id, w, children}) => (
  <g transform={`translate(${x} ${y}) scale(${scale})`}><defs><Glow id={`${id}-glow`} /></defs>
    {shadow && <path d={`M${-w} -14H${w}L${w + 26} 4Q${w + 26} 14 ${w + 8} 14H${-w - 8}Q${-w - 26} 14 ${-w - 26} 4Z`} fill={C.night} opacity={0.2} />}
    <g transform="translate(-50 88)">{children}</g></g>
);
/** 城堡（黑白棋），沒有島，可以放在任何地面上。寬約 340（含燈柱 554）、高約 415 */
export const CastleBuilding: React.FC<BuildingProps & {flagColors?: [string, string]}> = ({flagColors = [C.coral, C.mint], ...p}) => {
  const {mode = 'day', time = 0, lit = 0, sign = '黑白棋', liveText = '比賽中', lights, bushes, theme} = p, id = useSvgId(p.idPrefix), k = {...(mode === 'night' ? NIGHT_ISLAND_THEME : ISLAND_THEME[mode]), ...theme};
  return <Stand p={p} id={id} w={168}><CastleBody {...{id, k, sign, liveText, flagColors, lights, bushes}} f={toFrame(time)} L={clamp01(lit)} /></Stand>;
};
/** 帳篷（傷心小棧），沒有島，可以放在任何地面上。寬約 440（含攤位，燈柱 554）、高約 440 */
export const TentBuilding: React.FC<BuildingProps & {flagColor?: string; /** 帳篷配色 */ tentTheme?: Partial<TentTheme>}> = ({flagColor = C.gold, tentTheme, ...p}) => {
  const {mode = 'day', time = 0, lit = 0, sign = '傷心小棧', liveText = '比賽中', lights, bushes, theme} = p, id = useSvgId(p.idPrefix), night = mode === 'night', k = {...(night ? NIGHT_ISLAND_THEME : ISLAND_THEME[mode]), ...theme}, q = {...(night ? NIGHT_TENT_THEME : TENT_THEME[mode]), ...tentTheme};
  return <Stand p={p} id={id} w={150}><TentBody {...{id, k, q, sign, liveText, flagColor, lights, bushes}} f={toFrame(time)} L={clamp01(lit)} /></Stand>;
};
