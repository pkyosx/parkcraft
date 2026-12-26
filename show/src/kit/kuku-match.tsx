/**
 * 九九比賽畫面的三件靜態素材：夜晚背景、數字塔、俯斜橢圓牌桌。
 * 都是 <g>，座標用 1920×1080；沒有動畫。畫面會隨點數轉紅、上方有聚光燈，所以背景少用紅色、上半部偏暗。
 */
import React from 'react';
import {rnd, useSvgId} from './util';
import type {SceneProps} from './scenes';

type Glow = {id: string; x: number; y: number; r: number; o?: number; cool?: boolean; ry?: number};
const Halo: React.FC<Glow> = ({id, x, y, r, ry = r, o = 1, cool}) => <ellipse cx={x} cy={y} rx={r} ry={ry} fill={`url(#${id}-${cool ? 'cool' : 'warm'})`} opacity={o} />;
const Radials: React.FC<{id: string}> = ({id}) => (
  <>
    <radialGradient id={`${id}-warm`}><stop offset="0" stopColor="#ffe3a0" stopOpacity=".75" /><stop offset=".4" stopColor="#ffd27a" stopOpacity=".24" /><stop offset="1" stopColor="#ffc862" stopOpacity="0" /></radialGradient>
    <radialGradient id={`${id}-cool`}><stop offset="0" stopColor="#8fc8ff" stopOpacity=".5" /><stop offset=".5" stopColor="#6f8fe0" stopOpacity=".18" /><stop offset="1" stopColor="#6f8fe0" stopOpacity="0" /></radialGradient>
  </>
);
const Linear: React.FC<{id: string; stops: [number, string, number?][]}> = ({id, stops}) => (
  <linearGradient id={id} x1="0" y1="0" x2="0" y2="1">{stops.map(([o, c, a = 1]) => <stop key={o} offset={o} stopColor={c} stopOpacity={a} />)}</linearGradient>
);

/* ── 骰子 ── */
const PIPS: Record<number, [number, number][]> = {1: [[0, 0]], 2: [[-1, -1], [1, 1]], 3: [[-1, -1], [0, 0], [1, 1]], 4: [[-1, -1], [1, -1], [-1, 1], [1, 1]], 5: [[-1, -1], [1, -1], [0, 0], [-1, 1], [1, 1]], 6: [[-1, -1], [1, -1], [-1, 0], [1, 0], [-1, 1], [1, 1]]};
type Tone = {face: string; top: string; side: string; pip: string};
const TONES: Tone[] = [
  {face: '#5d55a0', top: '#8178c4', side: '#3b356f', pip: '#d8d4ff'},
  {face: '#3f6b91', top: '#5c93b8', side: '#294764', pip: '#c8f4ec'},
  {face: '#7560a8', top: '#9b84cc', side: '#4a3a74', pip: '#f1e6ff'},
  {face: '#8d86b8', top: '#b4aedb', side: '#585285', pip: '#2b2458'},
  {face: '#3d7f86', top: '#5aa6a8', side: '#285660', pip: '#e4fff8'},
];
/** 底部中央在 (x, y)、邊長 s 的骰子。glow 讓點變成燈 */
const Cube: React.FC<{id: string; x: number; y: number; s: number; n: number; t: number; r?: number; glow?: boolean}> = ({id, x, y, s, n, t, r = 0, glow}) => {
  const k = TONES[t], d = s * 0.26, h = s * 0.2;
  return (
    <g transform={`translate(${x} ${y}) rotate(${r})`}>
      {glow && <Halo id={id} x={0} y={-s / 2} r={s * 1.05} />}
      <path d={`M${s / 2 - s * 0.14} ${-s + 2}L${s / 2 + h} ${-s - h + 4}V${-h - 4}L${s / 2 - s * 0.06} -3Z`} fill={k.side} strokeLinejoin="round" stroke={k.side} strokeWidth={3} />
      <path d={`M${-s / 2 + s * 0.12} ${-s + 3}L${-s / 2 + h + s * 0.08} ${-s - h}H${s / 2 + h - 5}L${s / 2 - s * 0.1} ${-s + 3}Z`} fill={k.top} stroke={k.top} strokeWidth={3} strokeLinejoin="round" />
      <rect x={-s / 2} y={-s} width={s} height={s} rx={s * 0.22} fill={k.face} />
      <path d={`M${-s / 2 + s * 0.12} ${-s * 0.72}Q${-s / 2 + s * 0.1} ${-s + s * 0.1} ${-s / 2 + s * 0.34} ${-s + s * 0.09}`} fill="none" stroke="#fff" strokeWidth={s * 0.045} strokeLinecap="round" opacity={0.3} />
      {PIPS[n].map(([a, b], i) => <circle key={i} cx={a * d} cy={-s / 2 + b * d} r={s * (n === 1 ? 0.16 : 0.09)} fill={glow ? '#ffd76a' : k.pip} />)}
    </g>
  );
};

/** 睡在骰子山上的小章魚，底部中央在 (x, y) */
const Napper: React.FC<{x: number; y: number; s?: number}> = ({x, y, s = 1}) => (
  <g transform={`translate(${x} ${y}) scale(${s})`}>
    {[-26, -10, 10, 26].map((q) => <ellipse key={q} cx={q} cy={-7} rx={11} ry={9} fill="#b58fc6" />)}
    <path d="M-31 -12Q-34 -54 0 -54Q34 -54 31 -12Q16 -4 0 -5Q-16 -4 -31 -12Z" fill="#cfa6d4" />
    <path d="M-18 -27q6 6 12 0M6 -27q6 6 12 0" fill="none" stroke="#2b2250" strokeWidth={3.2} strokeLinecap="round" />
    <path d="M-4 -17q4 4 8 0" fill="none" stroke="#2b2250" strokeWidth={2.6} strokeLinecap="round" />
    <path d="M-24 -46Q-4 -78 30 -62Q18 -60 20 -46Q0 -56 -24 -46Z" fill="#6fd9c8" /><circle cx={33} cy={-62} r={7} fill="#fff4dc" />
    <path d="M42 -68h11l-11 12h11M58 -88h8l-8 9h8" fill="none" stroke="#c9d8ff" strokeWidth={3} strokeLinecap="round" strokeLinejoin="round" opacity={0.8} />
  </g>
);

/* 骰子山：[x, y, 邊長, 點數, 色, 角度, 發光]，由後排（高處）往前排畫 */
type D = [number, number, number, number, number, number?, boolean?];
const MOUNTAIN: D[][] = [
  [[962, 140, 62, 1, 3, -6, true]],
  [[920, 191, 70, 3, 0, -4], [1000, 188, 68, 5, 1, 5]],
  [[872, 244, 76, 2, 1, 6], [956, 246, 80, 6, 2, -3], [1042, 241, 74, 4, 0, -7]],
  [[742, 310, 74, 4, 2, -9], [826, 303, 82, 5, 0, -3, true], [916, 307, 84, 4, 4, 4], [1008, 303, 86, 2, 0, -5], [1098, 306, 80, 3, 1, 7, true], [1180, 312, 70, 6, 2, 9]],
  [[674, 368, 80, 2, 0, -8], [766, 372, 90, 6, 1, 3], [866, 368, 92, 3, 2, -4], [964, 372, 94, 1, 3, 2], [1062, 368, 90, 5, 4, -3], [1158, 372, 90, 2, 0, 5], [1252, 370, 76, 4, 1, 8]],
  [[590, 436, 82, 5, 1, -7], [686, 440, 94, 3, 4, 4, true], [790, 436, 98, 4, 0, -3], [896, 442, 100, 5, 2, 3], [1002, 436, 98, 6, 1, -4], [1108, 442, 100, 4, 2, 3], [1214, 436, 96, 3, 0, -5, true], [1316, 440, 84, 1, 4, 7]],
  [[500, 500, 80, 3, 2, -10], [596, 508, 92, 6, 0, 3], [694, 512, 90, 4, 4, -2], [792, 510, 94, 2, 1, 4], [892, 514, 92, 3, 3, -3], [992, 510, 96, 5, 0, 2], [1092, 514, 92, 2, 4, -4], [1190, 510, 92, 6, 2, 3], [1330, 508, 94, 2, 2, -3], [1424, 500, 80, 5, 1, 10]],
];

const Palm: React.FC<{x: number; y: number; s: number; flip?: boolean}> = ({x, y, s, flip}) => (
  <g transform={`translate(${x} ${y}) scale(${flip ? -s : s} ${s})`}>
    <ellipse cy={4} rx={66} ry={12} fill="#0b0a22" opacity={0.45} />
    <path d="M-6 0Q-30 -110 18 -218" fill="none" stroke="#3a2c58" strokeWidth={24} strokeLinecap="round" />
    <path d="M-14 -40h18M-20 -80h18M-19 -120h18M-12 -160h18" stroke="#514074" strokeWidth={6} strokeLinecap="round" />
    <g transform="translate(20 -220)">
      {[[-150, '#1f5560'], [-108, '#2b6b70'], [-55, '#347a7a'], [0, '#2b6b70'], [42, '#1f5560'], [-184, '#2b6b70'], [8, '#347a7a']].map(([a, c]) => <path key={a} transform={`rotate(${a})`} d="M0 0Q56 -38 128 6Q96 -2 86 14Q74 2 58 16Q44 4 24 14Q14 2 0 8Z" fill={c as string} />)}
      <circle cx={-8} cy={12} r={13} fill="#54426f" /><circle cx={14} cy={15} r={12} fill="#463764" />
    </g>
  </g>
);
const StoneLantern: React.FC<{id: string; x: number; y: number; s?: number}> = ({id, x, y, s = 1}) => (
  <g transform={`translate(${x} ${y}) scale(${s})`}>
    <ellipse rx={46} ry={11} fill="#0b0a22" opacity={0.45} /><Halo id={id} x={0} y={-62} r={120} />
    <rect x={-26} y={-16} width={52} height={17} rx={7} fill="#2c2850" /><rect x={-11} y={-46} width={22} height={32} fill="#474070" />
    <rect x={-31} y={-88} width={62} height={44} rx={10} fill="#5a5286" /><rect x={-17} y={-80} width={34} height={28} rx={8} fill="#ffe29a" />
    <path d="M-48 -86Q-20 -98 -15 -116H15Q20 -98 48 -86Z" fill="#474070" /><circle cy={-120} r={9} fill="#2c2850" />
  </g>
);
const Bush: React.FC<{x: number; y: number; s?: number}> = ({x, y, s = 1}) => (
  <g transform={`translate(${x} ${y}) scale(${s})`}>
    <ellipse rx={92} ry={14} fill="#0b0a22" opacity={0.4} />
    <circle cx={-48} cy={-22} r={32} fill="#1f4a5c" /><circle cx={42} cy={-24} r={36} fill="#1f4a5c" /><circle cx={-4} cy={-40} r={46} fill="#28606a" /><circle cx={-18} cy={-56} r={14} fill="#35747a" />
    {[[-42, -34], [22, -58], [52, -18]].map(([a, b]) => <g key={a} fill="#c9d8ff">{[[-6, 0], [6, 0], [0, -6], [0, 6]].map(([p, q]) => <circle key={`${p}${q}`} cx={a + p} cy={b + q} r={4.6} />)}<circle cx={a} cy={b} r={3.6} fill="#ffd76a" /></g>)}
  </g>
);
const Domino: React.FC<{x: number; y: number; r: number; n: number}> = ({x, y, r, n}) => (
  <g transform={`translate(${x} ${y}) rotate(${r})`}>
    <rect x={-35} y={-12} width={70} height={34} rx={8} fill="#0b0a22" opacity={0.4} /><rect x={-35} y={-18} width={70} height={34} rx={8} fill="#6a639c" />
    <path d="M0 -14V12" stroke="#d8d4ff" strokeWidth={3} strokeLinecap="round" />
    <circle cx={-18} cy={-1} r={5} fill="#d8d4ff" />{PIPS[n].map(([a, b], i) => <circle key={i} cx={18 + a * 9} cy={-1 + b * 8} r={4} fill="#d8d4ff" />)}
  </g>
);

/** a) 九九島夜晚背景，1920×1080：地平線約 y=330、廣場約從 y=400。手機只看得到中間三分之一。燈串預設關（網站自己畫） */
export const KukuNightScene: React.FC<SceneProps> = ({vignette = true, spotlight = true, bulbs = false, idPrefix}) => {
  const id = useSvgId(idPrefix), url = (n: string) => `url(#${id}-${n})`, land = 'M-40 540Q120 414 420 422Q700 396 960 402Q1220 396 1500 422Q1800 414 1960 540V1100H-40Z';
  return (
    <g>
      <defs>
        <Radials id={id} />
        <Linear id={`${id}-sky`} stops={[[0, '#0a0a20'], [0.55, '#17164a'], [1, '#34377c']]} />
        <Linear id={`${id}-sea`} stops={[[0, '#2b3f7e'], [1, '#142049']]} />
        <Linear id={`${id}-land`} stops={[[0, '#3a3568'], [0.3, '#2b2754'], [1, '#17153a']]} />
        <Linear id={`${id}-top`} stops={[[0, '#05051a', 0.7], [1, '#05051a', 0]]} />
        <radialGradient id={`${id}-vig`} cx=".5" cy=".5" r=".72"><stop offset=".6" stopColor="#06051a" stopOpacity="0" /><stop offset="1" stopColor="#06051a" stopOpacity=".65" /></radialGradient>
      </defs>
      {/* 天空、星星、彎月 */}
      <rect width={1920} height={380} fill={url('sky')} />
      {Array.from({length: 90}, (_, i) => <circle key={i} cx={rnd(i) * 1920} cy={rnd(i + 200) * 290} r={1 + rnd(i + 40) * 1.8} fill="#dfe6ff" opacity={0.15 + rnd(i + 80) * 0.45} />)}
      {[[392, 178], [1262, 92], [1716, 252], [668, 112]].map(([a, b]) => <path key={a} d={`M${a} ${b - 11}Q${a} ${b} ${a + 11} ${b}Q${a} ${b} ${a} ${b + 11}Q${a} ${b} ${a - 11} ${b}Q${a} ${b} ${a} ${b - 11}Z`} fill="#fff4dc" opacity={0.55} />)}
      <g transform="translate(-1250 -44)">
        <Halo id={id} x={1520} y={168} r={130} cool o={0.7} />
        <path d="M1532 118A52 52 0 1 0 1568 196A42 42 0 0 1 1532 118Z" fill="#c9c6e8" opacity={0.85} />
      </g>
      {[[250, 250, 170], [1640, 310, 210], [1190, 196, 120]].map(([a, b, w]) => <g key={a} fill="#54579c" opacity={0.28}><ellipse cx={a} cy={b} rx={w} ry={17} /><ellipse cx={a + w * 0.25} cy={b - 15} rx={w * 0.5} ry={17} /></g>)}
      <g transform="translate(0 -88)">
        {/* 遠方的島與燈塔 */}
        <path d="M0 422Q90 350 200 368Q270 318 360 372Q430 366 500 422Z" fill="#242560" />
        <path d="M1400 422Q1480 370 1560 376Q1650 312 1750 368Q1850 356 1920 388V422Z" fill="#242560" />
        <path d="M1672 424L1680 354H1698L1706 424Z" fill="#3c3d80" /><rect x={1676} y={338} width={26} height={18} rx={5} fill="#ffe29a" /><Halo id={id} x={1689} y={346} r={52} /><path d="M1672 340L1689 324L1706 340Z" fill="#3c3d80" />
        {[[150, 394], [184, 406], [318, 390], [346, 404], [1494, 400], [1528, 388], [1826, 394]].map(([a, b]) => <circle key={a} cx={a} cy={b} r={4} fill="#ffd76a" opacity={0.75} />)}
      </g>
      {/* 海與倒影 */}
      <rect y={330} width={1920} height={200} fill={url('sea')} />
      {Array.from({length: 46}, (_, i) => <rect key={i} x={rnd(i + 3) * 1900 - 20} y={340 + rnd(i + 51) * 110} width={26 + rnd(i + 17) * 80} height={4} rx={2} fill={i % 5 === 0 ? '#ffd27a' : '#9bc4f0'} opacity={0.3} />)}
      {/* 島：沙灘邊、石板地 */}
      <path d="M-40 520Q120 396 420 404Q700 376 960 382Q1220 376 1500 404Q1800 396 1960 520V1100H-40Z" fill="#80749f" />
      <clipPath id={`${id}-shore`}><path d={land} /></clipPath>
      <path d={land} fill={url('land')} />
      <g clipPath={url('shore')}>
        {[[560, 210], [720, 300], [900, 390], [1110, 480]].map(([rx, ry]) => <ellipse key={rx} cx={960} cy={810} rx={rx} ry={ry} fill="none" stroke="#554d8a" strokeWidth={4} strokeDasharray="70 14" opacity={0.45} />)}
      </g>
      {Array.from({length: 40}, (_, i) => <ellipse key={i} cx={rnd(i + 7) * 1920} cy={650 + rnd(i + 93) * 420} rx={7 + rnd(i) * 10} ry={3 + rnd(i + 1) * 4} fill="#605896" opacity={0.3} />)}
      {/* 山後的光與骰子山 */}
      <Halo id={id} x={920} y={230} r={520} ry={300} cool o={0.8} />
      <ellipse cx={920} cy={424} rx={440} ry={28} fill="#0b0a22" opacity={0.5} />
      <g transform="translate(920 425) scale(.84) translate(-960 -512)">
      {MOUNTAIN.map((row, i) => <g key={i}>{row.map(([x, y, s, n, t, r, glow]) => <Cube key={`${x}-${y}`} id={id} x={x} y={y} s={s} n={n} t={t} r={r} glow={glow} />)}</g>)}
      {/* 山頂小旗與睡覺的章魚 */}
      <path d="M968 74V22" stroke="#c9c6e8" strokeWidth={5} strokeLinecap="round" /><path d="M971 22Q990 14 1020 32Q992 38 971 48Z" fill="#6fd9c8" />
      <Napper x={758} y={222} s={0.92} />
      <path d="M730 224q28 8 56 0" stroke="#0b0a22" strokeWidth={6} strokeLinecap="round" opacity={0.25} fill="none" />
      </g>
      {/* 兩側：燈柱、燈串、椰子樹、石燈籠 */}
      {bulbs && [[190, 452], [1468, 1730]].map(([a, b]) => (
        <g key={a}>
          {[a, b].map((q) => <g key={q}><path d={`M${q} 560V236`} stroke="#3a2c58" strokeWidth={9} strokeLinecap="round" /><circle cx={q} cy={232} r={10} fill="#6a5a94" /></g>)}
          <path d={`M${a} 240Q${(a + b) / 2} 340 ${b} 240`} fill="none" stroke="#0f0d2a" strokeWidth={4} />
          {Array.from({length: 6}, (_, j) => { const t = (j + 0.5) / 6, bx = a + (b - a) * t, by = 240 + 200 * t * (1 - t) + 9; return <g key={j}><Halo id={id} x={bx} y={by} r={22} /><circle cx={bx} cy={by} r={7} fill={['#ffd76a', '#6fd9c8', '#b9a7e8'][j % 3]} /></g>; })}
        </g>
      ))}
      <Palm x={118} y={640} s={1.15} /><Palm x={1812} y={626} s={1.05} flip />
      <StoneLantern id={id} x={436} y={610} /><StoneLantern id={id} x={1486} y={610} />
      <StoneLantern id={id} x={132} y={884} s={1.25} /><StoneLantern id={id} x={1788} y={884} s={1.25} />
      {/* 前景：骨牌、骰子、花叢 */}
      {[[196, 732, -24, 3], [268, 760, -8, 5], [346, 770, 8, 2], [1574, 770, -8, 4], [1652, 760, 8, 6], [1724, 732, 24, 1]].map(([a, b, r, n]) => <Domino key={a} x={a} y={b} r={r} n={n} />)}
      <ellipse cx={318} cy={986} rx={150} ry={20} fill="#0b0a22" opacity={0.45} /><ellipse cx={1608} cy={984} rx={150} ry={20} fill="#0b0a22" opacity={0.45} />
      <Cube id={id} x={270} y={978} s={104} n={5} t={2} r={-7} /><Cube id={id} x={384} y={994} s={70} n={2} t={1} r={11} glow />
      <Cube id={id} x={1646} y={976} s={108} n={3} t={0} r={8} /><Cube id={id} x={1528} y={994} s={68} n={6} t={4} r={-12} glow />
      <Bush x={78} y={1058} s={1.5} /><Bush x={1850} y={1056} s={1.5} /><Bush x={516} y={1090} /><Bush x={1404} y={1090} />
      {Array.from({length: 16}, (_, i) => { const a = i % 2 ? 40 + rnd(i + 11) * 540 : 1340 + rnd(i + 11) * 540, b = 520 + rnd(i + 61) * 500; return <g key={i}><Halo id={id} x={a} y={b} r={16} /><circle cx={a} cy={b} r={2.6} fill="#fff1b8" /></g>; })}
      <rect width={1920} height={190} fill={url('top')} />
      {spotlight && <Halo id={id} x={960} y={720} r={620} ry={350} cool o={0.55} />}
      {vignette && <rect width={1920} height={1080} fill={url('vig')} />}
    </g>
  );
};

/** b) 數字塔的留白區（塔自己的座標：原點是塔底中央，往上是負的） */
export const KUKU_TOWER_NUMBER = {cx: 0, cy: -280, x: -76, y: -326, width: 152, height: 92, fontSize: 80, baseline: -251};
/** 數字塔預設擺放位置（1920×1080）：牌桌右後方，數字中心在 (1480, 140)。再往左，上方座位出局後的名次會疊到塔 */
export const KUKU_TOWER_PLACE = {x: 1480, y: 420, s: 1};
export type KukuTowerProps = SceneProps & {x?: number; y?: number; s?: number; /** 疊在塔上的內容（塔的座標），例如程式填的數字 */ children?: React.ReactNode};
/** 骰子數字塔。spotlight 控制塔後的金色光暈、bulbs 控制框上的小燈、vignette 控制腳下陰影 */
export const KukuTower: React.FC<KukuTowerProps> = ({x = KUKU_TOWER_PLACE.x, y = KUKU_TOWER_PLACE.y, s = KUKU_TOWER_PLACE.s, vignette = true, spotlight = true, bulbs = true, idPrefix, children}) => {
  const id = useSvgId(idPrefix);
  return (
    <g transform={`translate(${x} ${y}) scale(${s})`}>
      <defs><Radials id={id} /></defs>
      {vignette && <ellipse cy={0} rx={132} ry={22} fill="#0b0a22" opacity={0.35} />}
      {spotlight && <Halo id={id} x={0} y={-280} r={175} o={0.8} />}
      {/* 石階 */}
      <rect x={-98} y={-22} width={196} height={24} rx={10} fill="#3b356f" /><rect x={-98} y={-26} width={196} height={16} rx={8} fill="#6f67a8" />
      <rect x={-78} y={-44} width={156} height={22} rx={9} fill="#8a82c2" />
      {/* 塔身、圓窗與拱門 */}
      <path d="M-60 -42L-40 -220H40L60 -42Z" fill="#6b50a8" /><path d="M16 -220H40L60 -42H32Z" fill="#17143a" opacity={0.24} />
      <path d="M-55 -86H55M-48 -148H48M-44 -188H44" stroke="#4d3a86" strokeWidth={5} strokeLinecap="round" />
      <circle cy={-118} r={17} fill="#ffdc8a" /><path d="M0 -135V-101M-17 -118H17" stroke="#6b50a8" strokeWidth={4} />
      <path d="M-19 -42V-62Q0 -86 19 -62V-42Z" fill="#ffdc8a" /><path d="M0 -73V-42" stroke="#6b50a8" strokeWidth={4} />
      {/* 兩旁的小骰子 */}
      <Cube id={id} x={-86} y={-24} s={40} n={5} t={4} r={-6} /><Cube id={id} x={82} y={-24} s={34} n={2} t={3} r={8} />
      {/* 托架與數字框（中間留白給程式） */}
      <path d="M-70 -214H70L40 -192H-40Z" fill="#4d3a86" />
      <rect x={-96} y={-346} width={192} height={134} rx={32} fill="#3b2d70" />
      <rect x={-92} y={-346} width={184} height={128} rx={28} fill="#ffcf6b" />
      <rect x={-84} y={-338} width={168} height={112} rx={22} fill="#b9813f" />
      <rect x={-80} y={-332} width={160} height={104} rx={20} fill="#17143a" />
      {bulbs && [-58, -29, 0, 29, 58].flatMap((a) => [-340, -224].map((b) => <circle key={`${a},${b}`} cx={a} cy={b} r={4.2} fill="#fff6d2" />))}
      {/* 屋頂與塔尖骰子 */}
      <path d="M-108 -342Q-50 -352 -30 -378H30Q50 -352 108 -342Q56 -352 0 -352Q-56 -352 -108 -342Z" fill="#2f6f86" />
      <path d="M-30 -378H30Q38 -366 50 -356Q0 -366 -50 -356Q-38 -366 -30 -378Z" fill="#4596a4" />
      <circle cx={-108} cy={-342} r={7} fill="#ffcf6b" /><circle cx={108} cy={-342} r={7} fill="#ffcf6b" />
      <Cube id={id} x={-3} y={-376} s={28} n={1} t={3} r={-8} />
      {children}
    </g>
  );
};

/** c) 牌桌尺寸（相對桌面中心）：rx、ry 是絨布半徑，加上木邊後桌面是 1000×500 */
export const KUKU_TABLE = {x: 960, y: 520, rx: 470, ry: 226, rim: 30, depth: 34};
export type KukuCardTableProps = SceneProps & {x?: number; y?: number; s?: number; /** 桌面半徑；手機直式可改成較瘦高的橢圓 */ rx?: number; ry?: number};
/** 俯斜的橢圓牌桌。桌面保持乾淨。spotlight 控制桌面中央柔光、bulbs 控制木邊的小燈釘、vignette 控制地面陰影 */
export const KukuCardTable: React.FC<KukuCardTableProps> = ({x = KUKU_TABLE.x, y = KUKU_TABLE.y, s = 1, rx = KUKU_TABLE.rx, ry = KUKU_TABLE.ry, vignette = true, spotlight = true, bulbs = true, idPrefix}) => {
  const id = useSvgId(idPrefix), url = (n: string) => `url(#${id}-${n})`, {rim, depth} = KUKU_TABLE, X = rx + rim, Y = ry + rim * 0.8;
  const side = `M${-X} 0A${X} ${Y} 0 0 0 ${X} 0V${depth}A${X} ${Y} 0 0 1 ${-X} ${depth}Z`;
  return (
    <g transform={`translate(${x} ${y}) scale(${s})`}>
      <defs>
        <Linear id={`${id}-felt`} stops={[[0, '#245a74'], [1, '#2f7f82']]} />
        <Linear id={`${id}-wood`} stops={[[0, '#6d5182'], [1, '#a5759a']]} />
        <radialGradient id={`${id}-light`}><stop offset="0" stopColor="#d9fff4" stopOpacity=".22" /><stop offset="1" stopColor="#d9fff4" stopOpacity="0" /></radialGradient>
      </defs>
      {vignette && <><ellipse cy={depth + 30} rx={X * 1.06} ry={Y * 1.04} fill="#08071c" opacity={0.3} /><ellipse cy={depth + 16} rx={X * 1.01} ry={Y} fill="#08071c" opacity={0.35} /></>}
      {/* 桌腳 */}
      {[-rx * 0.52, rx * 0.52].map((q) => <g key={q}><rect x={q - 24} y={Y * 0.7} width={48} height={depth + 62} rx={18} fill="#3a284e" /><rect x={q - 34} y={Y * 0.7 + depth + 50} width={68} height={22} rx={11} fill="#4d3664" /></g>)}
      {/* 桌邊厚度 */}
      <path d={side} fill="#4a315f" />
      <path d={`M${-X} ${depth}A${X} ${Y} 0 0 0 ${X} ${depth}`} fill="none" stroke="#2c1d40" strokeWidth={8} />
      {[18, 38, 60, 90, 120, 142, 162].map((a) => { const t = (a * Math.PI) / 180, px = X * Math.cos(t), py = Y * Math.sin(t) + depth * 0.52; return <g key={a} transform={`translate(${px} ${py})`}><rect x={-11} y={-11} width={22} height={22} rx={6} fill="#c9c2ec" /><circle cx={-4} cy={-4} r={2.8} fill="#4a315f" /><circle cx={4} cy={4} r={2.8} fill="#4a315f" /></g>; })}
      {/* 木邊與桌面 */}
      <ellipse rx={X} ry={Y} fill={url('wood')} />
      <ellipse rx={X - 3} ry={Y - 3} fill="none" stroke="#e3b4c4" strokeWidth={3} opacity={0.45} />
      <ellipse rx={rx + 7} ry={ry + 7} fill="#33224a" />
      <ellipse rx={rx} ry={ry} fill={url('felt')} />
      {spotlight && <ellipse cy={10} rx={rx * 0.86} ry={ry * 0.86} fill={url('light')} />}
      <ellipse rx={rx - 24} ry={ry - 20} fill="none" stroke="#7fd4c4" strokeWidth={3} opacity={0.35} />
      {bulbs && Array.from({length: 16}, (_, i) => { const t = ((i + 0.5) / 16) * Math.PI * 2; return <circle key={i} cx={(rx + rim * 0.55) * Math.cos(t)} cy={(ry + rim * 0.45) * Math.sin(t)} r={5.5} fill="#ffd76a" />; })}
    </g>
  );
};
