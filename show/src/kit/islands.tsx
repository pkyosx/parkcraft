import React from 'react';
import {C, FPS, GRADIENTS, ISLAND_THEME, MOTION} from './tokens';
import type {IslandMode, IslandTheme} from './tokens';
import {G, T, clamp01, easeInOutCubic, easeOutBack, easeOutCubic, lerp, rnd, toFrame, useSvgId} from './util';
import {Disc} from './board';
import {BULB_COLORS, Chip} from './scenes';
import {AI_STRIDE, AiWalker} from './walker';
import type {AiWalkerProps} from './walker';

const TAU = Math.PI * 2;
const Grad: React.FC<{id: string; name: keyof typeof GRADIENTS}> = ({id, name}) => <linearGradient id={id} x1="0" y1="0" x2="0" y2="1">{GRADIENTS[name].map((q) => { const [c, o] = q.split(' '); return <stop key={o} offset={String(parseFloat(o) / 100)} stopColor={c} />; })}</linearGradient>;
const Glow: React.FC<{id: string}> = ({id}) => <radialGradient id={id}><stop offset="0" stopColor="#ffe9b0" stopOpacity=".85" /><stop offset=".35" stopColor="#ffd27a" stopOpacity=".3" /><stop offset="1" stopColor="#ffc862" stopOpacity="0" /></radialGradient>;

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
  /** 亮燈程度：0 平常、1 比賽中 */ lit?: number; /** 招牌 */ sign?: string; /** 比賽中的牌子；空字串就不畫 */ liveText?: string; flagColors?: [string, string];
  /** 站在城堡前的角色（島的座標） */ children?: React.ReactNode; theme?: Partial<IslandTheme>; idPrefix?: string;
};
const Palm: React.FC<{x: number; y: number; s?: number; sway: number; leaf: string}> = ({x, y, s = 1, sway, leaf}) => <g transform={`translate(${x} ${y}) scale(${s})`}><path d="M0 0Q-6 -70 18 -138" fill="none" stroke="#a8714b" strokeWidth={17} strokeLinecap="round" /><g transform={`translate(18 -140) rotate(${sway})`}>{[-168, -130, -78, -34, 6].map((r, i) => <path key={r} transform={`rotate(${r})`} d="M0 0Q44 -34 92 6Q44 4 0 0Z" fill={leaf} stroke={leaf} strokeWidth={7} strokeLinejoin="round" opacity={i % 2 ? 1 : 0.88} />)}<circle cx={-5} cy={7} r={9} fill="#8a5a3c" /><circle cx={11} cy={9} r={9} fill="#a8714b" /></g></g>;
const lerpBulb = (a: [number, number], b: [number, number], sag: number, t: number): [number, number] => [lerp(a[0], b[0], t), lerp(a[1], b[1], t) + sag * 4 * t * (1 - t)];
/** 城堡島（黑白棋）：造型沿用影片外景的棋館，左側有碼頭 */
export const CastleIsland: React.FC<CastleIslandProps> = ({x = 0, y = 0, scale = 1, time = 0, mode = 'day', lit = 0, sign = '棋館', liveText = '比賽中', flagColors = [C.coral, C.mint], children, theme, idPrefix}) => {
  const id = useSvgId(idPrefix), k = {...ISLAND_THEME[mode], ...theme}, f = toFrame(time), L = clamp01(lit), glow = `url(#${id}-glow)`, cx = 50, by = -88, warm = '#ffe98f', foam = 1 + Math.sin(f / 22) * 0.012;
  const strings: [[number, number], [number, number], number, number][] = [[[cx - 80, by - 316], [cx + 80, by - 316], 26, 5], [[-268, -196], [cx - 170, by - 316], 26, 5], [[cx + 170, by - 316], [286, -196], 26, 3]];
  return (
    <g transform={`translate(${x} ${y}) scale(${scale})`}><defs><Glow id={`${id}-glow`} /></defs>
      {/* 島 */}
      <ellipse cx={30} cy={14} rx={418 * foam} ry={50 * foam} fill={k.foam} opacity={0.4} /><ellipse cx={30} cy={10} rx={392} ry={40} fill={k.rock} />
      <path d="M-362 8Q-356 -36 -262 -50L330 -56Q412 -40 420 8Q300 40 30 42Q-250 40 -362 8Z" fill={k.sandEdge} /><path d="M-362 0Q-352 -46 -258 -62L330 -70Q414 -50 420 0Q300 28 30 30Q-250 28 -362 0Z" fill={k.sand} />
      <path d="M-222 -60Q-190 -104 -90 -108H230Q336 -104 362 -66Q300 -36 80 -36Q-150 -36 -222 -60Z" fill={k.grassEdge} /><path d="M-222 -66Q-190 -112 -90 -116H230Q336 -112 362 -70Q300 -46 80 -46Q-150 -46 -222 -66Z" fill={k.grass} />
      <path d="M12 -90H88L118 -44Q50 -40 -14 -45Z" fill={k.sand} />
      {/* 碼頭 */}
      {[-484, -418, -352].map((q) => <path key={q} d={`M${q} -26V22`} stroke="#8a5a3c" strokeWidth={14} strokeLinecap="round" />)}<rect x={-502} y={-34} width={196} height={18} rx={7} fill="#a8714b" /><path d={[-462, -422, -382, -342].map((q) => `M${q} -34V-16`).join('')} stroke="#8a5a3c" strokeWidth={4} /><path d="M-484 -34V-64" stroke="#8a5a3c" strokeWidth={12} strokeLinecap="round" /><circle cx={-484} cy={-68} r={9} fill={C.cream} />
      <Palm x={344} y={-68} s={0.95} sway={Math.sin(f / 24) * 3} leaf={k.leaf} />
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
      <T x={cx} y={by - 150} size={46} fill={k.checkA} stroke={k.checkB} sw={8}>{sign}</T>{L > 0 && <T x={cx} y={by - 150} size={46} fill="#b8fff2" stroke="#1f7a74" sw={8} o={L}>{sign}</T>}
      {/* 燈串：平常是暗的燈泡，亮燈後閃爍 */}
      {[-268, 286].map((q) => <path key={q} d={`M${q} -64V-196`} stroke={k.checkB} strokeWidth={9} strokeLinecap="round" />)}
      {strings.map(([a, b, sag, n], i) => <g key={i}><path d={`M${a[0]} ${a[1]}Q${(a[0] + b[0]) / 2} ${(a[1] + b[1]) / 2 + sag * 2} ${b[0]} ${b[1]}`} fill="none" stroke="#1b1740" strokeWidth={4} opacity={0.7} />{Array.from({length: n}, (_, j) => { const [bx, y0] = lerpBulb(a, b, sag, (j + 0.5) / n), yy = y0 + 7; return <g key={j}><circle cx={bx} cy={yy} r={8} fill="#8f8aa8" />{L > 0 && <g opacity={L}><circle cx={bx} cy={yy} r={28} fill={glow} opacity={0.65 + 0.35 * Math.sin(f / 9 + i * 2 + j * 1.7)} /><circle cx={bx} cy={yy} r={8.5} fill={BULB_COLORS[(i + j) % 4]} /></g>}</g>; })}</g>)}
      {L > 0 && liveText && <Chip x={cx} y={by - 466 + Math.sin(f / 14) * 4} text={liveText} size={34} s={easeOutBack(L)} bg={C.gold} fg={C.ink} />}
      <g fill={k.leaf}><circle cx={-138} cy={-92} r={22} /><circle cx={-112} cy={-88} r={18} /><circle cx={222} cy={-84} r={24} /><circle cx={250} cy={-78} r={18} /></g>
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

const AI_SCALE = 0.5, HOP = MOTION.aiWalk.hopAshoreFrames / FPS, WALK = pathAt(CASTLE_ISLAND.path, 0).total / (AI_STRIDE * AI_SCALE) * MOTION.aiWalk.cycleFrames / FPS;
/** 抵達示範各段的開始秒數與總長 */
export const ARRIVAL = {hop: BOAT_SECONDS.arrive, walk: BOAT_SECONDS.arrive + HOP, watch: BOAT_SECONDS.arrive + HOP + WALK, total: BOAT_SECONDS.arrive + HOP + WALK + 2.5};
export type IslandArrivalProps = {
  /** 0~1，全長 ARRIVAL.total 秒：航行、靠岸、跳上碼頭、走到城堡前、觀戰 */ progress: number; time?: number; mode?: IslandMode; /** 城堡亮燈 0~1 */ lit?: number;
  /** wide 1920×1080；tall 900×1050（VIEWBOX.seaTall），給手機直式 */ layout?: 'wide' | 'tall'; boat?: Partial<BoatProps>; ai?: AiWalkerProps; /** 波浪用 CSS 動畫 */ cssWaves?: boolean; idPrefix?: string;
};
/** 現成的海上小島場景：船載 AI 到城堡島，AI 上岸觀戰 */
export const IslandArrival: React.FC<IslandArrivalProps> = ({progress, time = 0, mode = 'day', lit = 1, layout = 'wide', boat, ai, cssWaves, idPrefix}) => {
  const id = useSvgId(idPrefix), tall = layout === 'tall', t = clamp01(progress) * ARRIVAL.total, B = CASTLE_ISLAND.boat, BS = 0.5;
  const m = boatMotion('arrive', t / BOAT_SECONDS.arrive, [tall ? -960 : -1090, B[1] + 34], B), aboard = t < ARRIVAL.hop, bob = boatBob(time);
  let walker: React.ReactNode = null;
  if (!aboard) {
    const h = clamp01((t - ARRIVAL.hop) / HOP), q = easeInOutCubic(h), seat = [m.x + BOAT_SEAT[0] * BS, m.y + (BOAT_SEAT[1] + bob.dy) * BS], d = (t - ARRIVAL.walk) / (ARRIVAL.watch - ARRIVAL.walk), w = pathAt(CASTLE_ISLAND.path, 0), at = pathAt(CASTLE_ISLAND.path, clamp01(d) * w.total);
    const base = {...ai, time, scale: AI_SCALE};
    walker = h < 1 ? <AiWalker {...base} pose="stand" shadow={false} look={[0.8, 0]} x={lerp(seat[0], w.x, q)} y={lerp(seat[1], w.y, q) - 46 * Math.sin(Math.PI * q)} />
      : d < 1 ? <AiWalker {...base} pose="walk" step={(clamp01(d) * w.total) / (AI_STRIDE * AI_SCALE)} x={at.x} y={at.y} />
        : <AiWalker {...base} pose="watch" excited={lit * easeOutCubic(clamp01((t - ARRIVAL.watch - 0.6) / 0.4))} x={at.x} y={at.y} />;
  }
  return (
    <Sea mode={mode} time={time} css={cssWaves} idPrefix={`${id}-s`} {...(tall ? {w: 900, h: 1050, horizon: 470} : {})}>
      <CastleIsland x={tall ? 534 : 1230} y={tall ? 770 : 812} scale={tall ? 0.76 : 1.2} time={time} mode={mode} lit={lit} idPrefix={`${id}-i`}>
        <Boat lantern={mode === 'dusk' ? 1 : 0} {...boat} {...m} scale={BS} time={time} passenger={aboard && ai !== undefined ? ai : aboard ? {} : false} idPrefix={`${id}-b`} />{walker}
      </CastleIsland>
    </Sea>
  );
};
