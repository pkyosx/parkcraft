import React from 'react';
import {C, FPS, ISLAND_THEME, MOTION} from './tokens';
import type {IslandMode, IslandTheme} from './tokens';
import {clamp01, easeInOutCubic, easeOutCubic, lerp, rnd, toFrame, useSvgId} from './util';
import {Glow, Grad, Ground} from './island-base';
import type {IslandProps} from './island-base';
import {CastleBody} from './buildings';
import {EmptyIsland, TentIsland} from './more-islands';
import {AI_STRIDE, AiWalker} from './walker';
import type {AiWalkerProps} from './walker';

const TAU = Math.PI * 2;
/** 海浪一次循環的秒數：time 與 time + SEA_LOOP 的畫面完全相同 */
export const SEA_LOOP = MOTION.sea.loopFrames / FPS;
/** 五層波浪：離海平面的比例、波長（都能整除 1920，所以左右也能拼接）、浪高、方向 */
const WAVES = [{at: 0.06, len: 120, amp: 4, dir: 1}, {at: 0.2, len: 160, amp: 6, dir: -1}, {at: 0.42, len: 240, amp: 9, dir: 1}, {at: 0.68, len: 320, amp: 13, dir: -1}, {at: 0.88, len: 480, amp: 18, dir: 1}];
const SEA_CSS = `${WAVES.map(({len, dir}) => `@keyframes op-wave-${len}{to{transform:translateX(${dir * len}px)}}.op-wave-${len}{animation:op-wave-${len} ${SEA_LOOP}s linear infinite}`).join('')}@keyframes op-glint{50%{transform:translateX(26px)}}.op-glint{animation:op-glint ${SEA_LOOP}s ease-in-out infinite}@media(prefers-reduced-motion:reduce){[class^=op-wave-],.op-glint{animation:none}}`;

export type SeaProps = {
  /** day 白天、dusk 傍晚 */ mode?: IslandMode; time?: number; /** true 時波浪改用內建 CSS 動畫，不必每格重畫 React，此時 time 對波浪無效 */ css?: boolean;
  /** 畫面大小與海平面高度；直式手機可用 900×1050 */ w?: number; h?: number; horizon?: number;
  /** 畫在第 3 層與第 4 層波浪之間（島、船、角色） */ children?: React.ReactNode;
  sun?: boolean; clouds?: boolean; mountains?: boolean; theme?: Partial<IslandTheme>; idPrefix?: string;
};
/** 海面背景：天空、遠山與五層可無縫循環的波浪 */
export const Sea: React.FC<SeaProps> = ({mode = 'day', time = 0, css, w = 1920, h = 1080, horizon = Math.round(h * 0.47), children, sun = true, clouds = true, mountains = true, theme, idPrefix}) => {
  const id = useSvgId(idPrefix), k = {...ISLAND_THEME[mode], ...theme}, day = mode === 'day', p = (time / SEA_LOOP) % 1, sx = w * 0.3, depth = h - horizon;
  const wave = (i: number) => {
    const {at, len, amp, dir} = WAVES[i], y = horizon + depth * at, n = Math.ceil(w / len) + 2, line = `M${-len} ${y}q${len / 4} ${-amp * 2} ${len / 2} 0t${len / 2} 0` + `t${len / 2} 0`.repeat((n - 1) * 2);
    return <g key={i} {...(css ? {className: `op-wave-${len}`} : {transform: `translate(${dir * len * p} 0)`})}><path d={`${line}V${h + 20}H${-len}Z`} fill={k.waves[i]} opacity={0.82} /><path d={line} fill="none" stroke={k.crest} strokeWidth={2 + i} strokeLinecap="round" opacity={0.2 + i * 0.05} /></g>;
  };
  const clip = `${id}-frame`;
  return (
    <g clipPath={`url(#${clip})`}><defs><clipPath id={clip}><rect width={w} height={h} /></clipPath><Grad id={`${id}-sky`} name={day ? 'skyDay' : 'dusk'} /><Grad id={`${id}-sea`} name={day ? 'seaDay' : 'sea'} /><Glow id={`${id}-glow`} /></defs>
      {css && <style>{SEA_CSS}</style>}
      <rect width={w} height={horizon + 4} fill={`url(#${id}-sky)`} />
      {!day && Array.from({length: 26}, (_, i) => <circle key={i} cx={rnd(i) * w} cy={rnd(i + 70) * horizon * 0.5} r={1.5 + rnd(i) * 1.8} fill="#fff" opacity={0.3 + 0.5 * rnd(i + 40)} />)}
      {sun && <><circle cx={sx} cy={horizon - (day ? 330 : 50)} r={300} fill={`url(#${id}-glow)`} /><circle cx={sx} cy={horizon - (day ? 330 : 50)} r={day ? 74 : 112} fill={k.sun} /></>}
      {clouds && [[0.1, 0.24, 190], [0.52, 0.15, 220], [0.88, 0.36, 180]].map(([x, y, r], i) => <g key={i} opacity={day ? 0.85 : 0.3} fill={k.cloud}><ellipse cx={x * w} cy={y * horizon} rx={r} ry={20} /><ellipse cx={x * w + 50} cy={y * horizon - 20} rx={r * 0.55} ry={18} />{day && <ellipse cx={x * w - 50} cy={y * horizon - 13} rx={r * 0.36} ry={15} />}</g>)}
      {mountains && <path transform={`translate(0 ${horizon})`} d={`M0 4V-60L${w * 0.13} -130L${w * 0.23} -70L${w * 0.4} -150L${w * 0.55} -56L${w * 0.72} -124L${w * 0.86} -66L${w} -112V4Z`} fill={k.mountain} opacity={day ? 0.6 : 0.75} />}
      <rect y={horizon} width={w} height={depth} fill={`url(#${id}-sea)`} />
      {[0, 1, 2].map(wave)}
      <g className={css ? 'op-glint' : undefined} transform={css ? undefined : `translate(${13 - 13 * Math.cos(p * TAU)} 0)`}>{Array.from({length: 16}, (_, i) => <rect key={i} x={rnd(i) * w - 40} y={horizon + depth * (0.1 + 0.52 * rnd(i + 30))} width={40 + rnd(i + 5) * 110} height={5} rx={2.5} fill={k.glint} opacity={0.4} />)}</g>
      {children}{[3, 4].map(wave)}
    </g>
  );
};

/** 城堡島上的幾個定位點（島的座標）：boat 船靠岸的位置、dock 上岸點、path 走到觀戰點的路線、door 城堡門口 */
export const CASTLE_ISLAND = {boat: [-590, 8] as [number, number], dock: [-468, -32] as [number, number], path: [[-468, -32], [-330, -32], [-262, -56], [-188, -58]] as [number, number][], door: [50, -88] as [number, number]};
/** 折線上的位置；d 是走過的距離，回傳座標與總長 */
export const pathAt = (pts: [number, number][], d: number): {x: number; y: number; total: number} => {
  const seg = pts.slice(1).map((q, i) => Math.hypot(q[0] - pts[i][0], q[1] - pts[i][1])), total = seg.reduce((a, b) => a + b, 0);
  let r = Math.min(total, Math.max(0, d)), i = 0;
  while (i < seg.length - 1 && r > seg[i]) r -= seg[i++];
  const q = seg[i] ? r / seg[i] : 0;
  return {x: lerp(pts[i][0], pts[i + 1][0], q), y: lerp(pts[i][1], pts[i + 1][1], q), total};
};

export type CastleIslandProps = {
  /** 島的水面中央 */ x?: number; y?: number; scale?: number; time?: number; mode?: IslandMode;
  /** 亮燈程度：0 平常、1 比賽中 */ lit?: number; /** 招牌（遊戲名稱），過長會縮小、折兩行或截斷 */ sign?: string; /** 比賽中的牌子；空字串就不畫 */ liveText?: string; flagColors?: [string, string];
  /** 站在城堡前的角色（島的座標） */ children?: React.ReactNode; theme?: Partial<IslandTheme>; idPrefix?: string;
};
/** 城堡島（黑白棋）：造型沿用影片外景的棋館，左側有碼頭 */
export const CastleIsland: React.FC<CastleIslandProps> = ({x = 0, y = 0, scale = 1, time = 0, mode = 'day', lit = 0, sign = '黑白棋', liveText = '比賽中', flagColors = [C.coral, C.mint], children, theme, idPrefix}) => {
  const id = useSvgId(idPrefix), k = {...ISLAND_THEME[mode], ...theme}, f = toFrame(time), L = clamp01(lit), cx = 50, warm = '#ffe98f';
  return (
    <g transform={`translate(${x} ${y}) scale(${scale})`}><defs><Glow id={`${id}-glow`} /></defs>
      <Ground f={f} k={k} />
      <CastleBody id={id} f={f} k={k} L={L} sign={sign} liveText={liveText} flagColors={flagColors} />
      {L > 0 && <g opacity={L * 0.5} fill={warm}>{[0, 1, 2, 3].map((i) => <rect key={i} x={cx - 80 + i * 14 + Math.sin(f / 16 + i * 2) * 10} y={50 + i * 13} width={160 - i * 28} height={5} rx={2.5} />)}</g>}
      {children}
    </g>
  );
};

/** sail 等速航行、arrive 靠岸（先等速再減速、碰到碼頭晃一下）、leave 離開（先掉頭再加速） */
export type BoatAction = 'sail' | 'arrive' | 'leave';
export const BOAT_ACTIONS: BoatAction[] = ['sail', 'arrive', 'leave'];
/** 各動作的建議秒數 */
export const BOAT_SECONDS: Record<BoatAction, number> = {sail: MOTION.boat.arriveFrames / FPS, arrive: MOTION.boat.arriveFrames / FPS, leave: MOTION.boat.leaveFrames / FPS};
export type BoatMotion = {x: number; y: number; /** 0~1，控制水花 */ speed: number; /** 船身傾斜角度 */ tilt: number; /** 1 朝右、-1 朝左，中間值是掉頭中 */ facing: number};
/** progress 0~1 換算成船的位置與姿態，直接展開給 Boat：<Boat {...boatMotion('arrive', p, from, to)} /> */
export const boatMotion = (action: BoatAction, progress: number, from: [number, number], to: [number, number]): BoatMotion => {
  const p = clamp01(progress), s = MOTION.boat.cruiseUntil, v = 3 / (1 + 2 * s), dir = to[0] < from[0] ? -1 : 1;
  // 前段等速、後段 easeOutCubic，接點速度相同
  const glide = (q: number) => (q < s ? v * q : lerp(v * s, 1, easeOutCubic((q - s) / (1 - s)))), rate = (q: number) => (q < s ? 1 : (1 - (q - s) / (1 - s)) ** 2);
  const at = (q: number) => ({x: lerp(from[0], to[0], q), y: lerp(from[1], to[1], q)});
  if (action === 'sail') return {...at(p), speed: 1, tilt: -2, facing: dir};
  if (action === 'arrive') { const z = clamp01((p - 0.86) / 0.14), knock = z > 0 && z < 1 ? Math.sin(z * TAU * 1.5) * (1 - z) : 0; return {x: at(glide(p)).x - dir * 7 * Math.abs(knock), y: at(glide(p)).y, speed: rate(p), tilt: -2 * rate(p) + 3 * knock, facing: dir}; }
  const turn = clamp01(p / MOTION.boat.turnUntil), u = clamp01((p - MOTION.boat.turnUntil) / (1 - MOTION.boat.turnUntil));
  return {...at(1 - glide(1 - u)), speed: u > 0 ? rate(1 - u) : 0, tilt: -4 * Math.sin(Math.PI * clamp01(u * 1.6)) - 1.5 * u, facing: lerp(-dir, dir, easeInOutCubic(turn))};
};

export type BoatProps = {
  /** 水線中央 */ x?: number; y?: number; scale?: number; time?: number; /** 0 停著、1 全速：控制船尾水花與船頭浪 */ speed?: number; tilt?: number; /** 1 朝右、-1 朝左 */ facing?: number;
  hullColor?: string; trimColor?: string; sailColor?: string; flagColor?: string; foamColor?: string; /** 船頭燈 0~1 */ lantern?: number;
  /** 乘客：給 AiWalker 的 props（顏色、配件）；false 是空船 */ passenger?: AiWalkerProps | false; idPrefix?: string;
};
/** 乘客坐的位置（船的座標），上下船時用來銜接 */
export const BOAT_SEAT: [number, number] = [16, 24];
/** 船在水上起伏的位移與角度；乘客離船時用同一個值才不會跳動 */
export const boatBob = (time: number) => { const q = (toFrame(time) / MOTION.boat.bobFrames) * TAU; return {dy: Math.sin(q) * 5, r: Math.sin(q + 1) * 1.6}; };
/** 小船，坐一個 AI。船頭朝右 */
export const Boat: React.FC<BoatProps> = ({x = 0, y = 0, scale = 1, time = 0, speed = 0, tilt = 0, facing = 1, hullColor = C.coral, trimColor = C.cream, sailColor = C.cream, flagColor = C.gold, foamColor = '#fff4dc', lantern = 0, passenger = {}, idPrefix}) => {
  const id = useSvgId(idPrefix), f = toFrame(time), {dy, r} = boatBob(time), v = clamp01(speed), left = facing < 0, sx = (left ? -1 : 1) * Math.max(0.35, Math.abs(facing)), puff = 14 + v * 20 + Math.sin(f / 12) * 4;
  const hull = 'M-152 -50Q-146 6 -104 24H76Q136 8 170 -66Q118 -46 58 -46H-152Z';
  return (
    <g transform={`translate(${x} ${y}) scale(${scale * sx} ${scale})`}>
      {lantern > 0 && <defs><Glow id={`${id}-glow`} /></defs>}
      <ellipse cx={0} cy={20} rx={150} ry={15} fill={C.night} opacity={0.22} />
      {v > 0.02 && <g fill="none" stroke={foamColor} strokeLinecap="round" opacity={v}>{[0, 1, 2].map((i) => { const q = (f / 26 + i / 3) % 1; return <path key={i} d={`M${-140 - q * 130} ${14 + i * 5}h${-20 - q * 46}`} strokeWidth={7 * (1 - q) + 2} opacity={1 - q} />; })}</g>}
      <g transform={`translate(0 ${dy}) rotate(${tilt + r})`}>
        <path d="M-92 -30V-306" stroke="#a8714b" strokeWidth={12} strokeLinecap="round" /><path d={`M-90 -304Q-64 ${-316 + Math.sin(f / 6) * 5} -38 -296L-90 -278Z`} fill={flagColor} />
        <path d={`M-100 -272Q${-150 - puff} -180 -206 -88H-100Z`} fill={sailColor} /><path d={`M${-139 - puff * 0.62} -178L${-160 - puff * 0.55} -140H-100V-178Z`} fill={hullColor} opacity={0.85} />
        {passenger && <AiWalker {...passenger} x={BOAT_SEAT[0]} y={BOAT_SEAT[1]} scale={1} time={time} pose="sit" flip={false} mirrored={left} />}
        <path d={hull} fill={hullColor} /><path d="M-144 -18Q-134 14 -104 24H76Q122 12 150 -30Q104 -14 60 -14Z" fill={C.night} opacity={0.2} /><path d="M-152 -48H58Q118 -48 168 -66" fill="none" stroke={trimColor} strokeWidth={14} strokeLinecap="round" />
        <path d="M146 -62V-92" stroke="#8a5a3c" strokeWidth={8} strokeLinecap="round" /><rect x={134} y={-122} width={24} height={32} rx={9} fill="#8f8aa8" />{lantern > 0 && <g opacity={clamp01(lantern)}><circle cx={146} cy={-106} r={64} fill={`url(#${id}-glow)`} /><rect x={134} y={-122} width={24} height={32} rx={9} fill="#ffe98f" /></g>}
      </g>
      {/* 水線：遮住船底，看起來是浮在水面上 */}
      <path d={`M-136 14Q-104 ${4 + dy * 0.4} -70 13T0 13T70 13T132 10`} fill="none" stroke={foamColor} strokeWidth={7} strokeLinecap="round" opacity={0.75} />{v > 0.02 && <path d="M120 8Q150 -12 166 2" fill="none" stroke={foamColor} strokeWidth={8} strokeLinecap="round" opacity={v * 0.8} />}
    </g>
  );
};

/** castle 城堡島（黑白棋）、tent 帳篷島（傷心小棧）、empty 空島（未來的新遊戲） */
export type IslandKind = 'castle' | 'tent' | 'empty';
export const ISLAND_KINDS: IslandKind[] = ['castle', 'tent', 'empty'];
/** 用名稱選島。三座島的碼頭、上岸點與觀戰路線位置相同，都可以用 CASTLE_ISLAND 的定位點 */
export const GameIsland: React.FC<IslandProps & {kind?: IslandKind}> = ({kind = 'castle', ...p}) => (kind === 'tent' ? <TentIsland {...p} /> : kind === 'empty' ? <EmptyIsland {...p} /> : <CastleIsland {...p} />);

const AI_SCALE = 0.5, HOP = MOTION.aiWalk.hopAshoreFrames / FPS, PATH_LENGTH = pathAt(CASTLE_ISLAND.path, 0).total, WALK = PATH_LENGTH / (AI_STRIDE * AI_SCALE) * MOTION.aiWalk.cycleFrames / FPS;
/** 抵達示範各段的開始秒數與總長 */
export const ARRIVAL = {hop: BOAT_SECONDS.arrive, walk: BOAT_SECONDS.arrive + HOP, watch: BOAT_SECONDS.arrive + HOP + WALK, total: BOAT_SECONDS.arrive + HOP + WALK + 2.5};
/** 離開示範各段的開始秒數與總長：先在島上停留、走回碼頭、跳上船、開船 */
export const DEPARTURE = {walk: 1.2, hop: 1.2 + WALK, sail: 1.2 + WALK + HOP, total: 1.2 + WALK + HOP + BOAT_SECONDS.leave};
export type IslandArrivalProps = {
  /** 0~1，全長 ARRIVAL.total 秒：航行、靠岸、跳上碼頭、走到城堡前、觀戰 */ progress: number; time?: number; mode?: IslandMode; /** 島上亮燈 0~1 */ lit?: number;
  /** 哪一座島 */ island?: IslandKind; /** 招牌；不給就用該島的預設名稱 */ sign?: string; liveText?: string; /** 疊在海面上的其他東西（畫面座標），例如 SeaOctopus */ children?: React.ReactNode;
  /** wide 1920×1080；tall 900×1050（VIEWBOX.seaTall），給手機直式 */ layout?: 'wide' | 'tall'; boat?: Partial<BoatProps>; ai?: AiWalkerProps; /** 波浪用 CSS 動畫 */ cssWaves?: boolean; idPrefix?: string;
};
/** 離開場景：progress 0~1，全長 DEPARTURE.total 秒。mood 是停留時的樣子 */
export type IslandDepartureProps = IslandArrivalProps & {/** 走之前的樣子：happy 贏了、sad 輸了、stand 平常 */ mood?: 'happy' | 'sad' | 'stand'};
const Trip: React.FC<IslandDepartureProps & {leaving?: boolean}> = ({leaving, mood = 'happy', progress, time = 0, mode = 'day', lit = 1, island = 'castle', sign, liveText, children, layout = 'wide', boat, ai, cssWaves, idPrefix}) => {
  const id = useSvgId(idPrefix), tall = layout === 'tall', t = clamp01(progress) * (leaving ? DEPARTURE : ARRIVAL).total, B = CASTLE_ISLAND.boat, BS = 0.5, far: [number, number] = [tall ? -960 : -1090, B[1] + 34];
  const m = leaving ? boatMotion('leave', (t - DEPARTURE.sail) / BOAT_SECONDS.leave, B, far) : boatMotion('arrive', t / BOAT_SECONDS.arrive, far, B), aboard = leaving ? t >= DEPARTURE.sail : t < ARRIVAL.hop, bob = boatBob(time);
  let walker: React.ReactNode = null;
  if (!aboard) {
    // h：在船上 0、在岸上 1；d：在碼頭 0、在觀戰點 1。離開時兩者都倒著走
    const h = clamp01(leaving ? 1 - (t - DEPARTURE.hop) / HOP : (t - ARRIVAL.hop) / HOP), q = easeInOutCubic(h), seat = [m.x + BOAT_SEAT[0] * BS, m.y + (BOAT_SEAT[1] + bob.dy) * BS];
    const walked = clamp01(leaving ? (t - DEPARTURE.walk) / WALK : (t - ARRIVAL.walk) / WALK), d = leaving ? 1 - walked : walked, w = pathAt(CASTLE_ISLAND.path, 0), at = pathAt(CASTLE_ISLAND.path, d * PATH_LENGTH);
    const base = {...ai, time, scale: AI_SCALE};
    walker = h < 1 ? <AiWalker {...base} pose="stand" flip={leaving && h > 0.5} shadow={false} look={[0.8, 0]} x={lerp(seat[0], w.x, q)} y={lerp(seat[1], w.y, q) - 46 * Math.sin(Math.PI * q)} />
      : leaving && t < DEPARTURE.walk ? <AiWalker {...base} pose={mood} emote={easeOutCubic(clamp01(Math.min(t / 0.3, (DEPARTURE.walk - t) / 0.2)))} x={at.x} y={at.y} />
      : walked < 1 ? <AiWalker {...base} pose="walk" flip={leaving} step={(walked * PATH_LENGTH) / (AI_STRIDE * AI_SCALE)} x={at.x} y={at.y} />
        : <AiWalker {...base} pose="watch" excited={lit * easeOutCubic(clamp01((t - ARRIVAL.watch - 0.6) / 0.4))} x={at.x} y={at.y} />;
  }
  return (
    <Sea mode={mode} time={time} css={cssWaves} idPrefix={`${id}-s`} {...(tall ? {w: 900, h: 1050, horizon: 470} : {})}>
      <GameIsland kind={island} {...(sign !== undefined && {sign})} {...(liveText !== undefined && {liveText})} x={tall ? 534 : 1230} y={tall ? 770 : 812} scale={tall ? 0.76 : 1.2} time={time} mode={mode} lit={lit} idPrefix={`${id}-i`}>
        <Boat lantern={mode === 'dusk' ? 1 : 0} {...boat} {...m} scale={BS} time={time} passenger={aboard && (ai ?? {})} idPrefix={`${id}-b`} />{walker}
      </GameIsland>{children}
    </Sea>
  );
};
/** 現成的海上小島場景：船載 AI 到島上，AI 上岸觀戰 */
export const IslandArrival: React.FC<IslandArrivalProps> = (p) => <Trip {...p} />;
/** 現成的離開場景：AI 走回碼頭、跳上船、船掉頭開走 */
export const IslandDeparture: React.FC<IslandDepartureProps> = (p) => <Trip {...p} leaving />;
