/** 雪人島：雪地與冰面、飄雪、10 格場景、遠景，以及溜冰與滑雪橇的角色。場景裡不畫居民 */
import React from 'react';
import {C, ISLAND_THEME, NIGHT_ISLAND_THEME} from './tokens';
import type {TimeOfDay} from './tokens';
import {TILE_H, TILE_W} from './terrain';
import {Ground, Glow} from './island-base';
import {Octopus} from './characters';
import {MiniWalker} from './mini';
import type {MiniKind} from './mini';
import {rnd, useSvgId} from './util';
import {GlowDot, KIT_CSS, Steam, WOOD, lampLevel, pick, shade, signBoard, tone} from './kit';
import type {SceneProps} from './kit';
import {Bench, Harbor, Ink} from './props';

const SNOW = {
  day: {base: '#eef4ff', a: '#e2ebfb', b: '#ffffff', shade: '#c3d1ee', line: '#cbd8f2'},
  dusk: {base: '#f2d3dc', a: '#e8c4d4', b: '#fde6e4', shade: '#c79ab8', line: '#d2a6c0'},
  night: {base: '#8d9bd0', a: '#8290c6', b: '#a3b0e0', shade: '#5f6aa4', line: '#727fb6'},
};
const ICE = {
  day: {base: '#bfe4f4', hi: '#e6f7fd', line: '#8fc4e0'},
  dusk: {base: '#d7b3cf', hi: '#f6dde2', line: '#b687ad'},
  night: {base: '#4f68a8', hi: '#7f98d2', line: '#38508c'},
};
const PINE = {day: ['#2f8a72', '#3fae8c', '#62bf96'], dusk: ['#38606a', '#4a7f7c', '#669a8d'], night: ['#1c4650', '#28606a', '#366e78']};

const SNOW_CSS = '@keyframes op-fall{0%{transform:translate(0,-30px);opacity:0}20%{opacity:1}80%{opacity:1}100%{transform:translate(10px,46px);opacity:0}}.op-fall{animation:op-fall 6s linear infinite}@keyframes op-climb{0%,8%{opacity:.12}20%,88%{opacity:1}100%{opacity:.12}}.op-climb{animation:op-climb 7s ease-in-out infinite}@media(prefers-reduced-motion:reduce){.op-fall,.op-climb{animation:none}}';

/** 飄雪：片數少，手機才順 */
export const Snowfall: React.FC<{seed?: number; n?: number; w?: number; top?: number; h?: number; mode?: TimeOfDay; r?: number}> = ({seed = 1, n = 10, w = 420, top = -250, h = 240, mode = 'day', r = 3}) => (
  <g fill={pick(mode, '#ffffff', '#fff4f2', '#e4ebff')}>
    <style>{SNOW_CSS}</style>
    {Array.from({length: n}, (_, i) => (
      <g key={i} transform={`translate(${Math.round(rnd(seed * 31 + i) * w - w / 2)} ${Math.round(top + rnd(seed * 17 + i + 9) * h)})`}>
        <circle className="op-fall" style={{animationDelay: `${-Math.round(rnd(i + seed) * 60) / 10}s`}} r={Math.round((r * (0.6 + rnd(i + 5 * seed) * 0.7)) * 10) / 10} opacity={0.95} />
      </g>
    ))}
  </g>
);

/** 雪地地面，一格 425×235，原點在底部中央 */
export const SnowTile: React.FC<{mode: TimeOfDay; seed?: number}> = ({mode, seed = 1}) => {
  const k = SNOW[mode];
  return (
    <g transform={`translate(${-TILE_W / 2} ${-TILE_H})`}>
      <rect x={-0.75} y={-0.75} width={TILE_W + 1.5} height={TILE_H + 1.5} fill={k.base} />
      {Array.from({length: 5}, (_, i) => { const x = 50 + rnd(seed * 7 + i) * 320, y = 30 + rnd(seed * 3 + i + 4) * 170, w = 24 + rnd(seed + i * 9) * 34; return <ellipse key={i} cx={x} cy={y} rx={w} ry={w * 0.36} fill={i % 2 ? k.a : k.b} />; })}
      {Array.from({length: 9}, (_, i) => <circle key={i} cx={14 + rnd(seed * 13 + i) * 396} cy={14 + rnd(seed * 11 + i + 2) * 206} r={2.2} fill={k.line} />)}
    </g>
  );
};
export const IceTile: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const k = ICE[mode];
  return (
    <g transform={`translate(${-TILE_W / 2} ${-TILE_H})`}>
      <rect x={-0.75} y={-0.75} width={TILE_W + 1.5} height={TILE_H + 1.5} fill={k.base} />
      <path d="M30 60L120 18M52 82L96 62M300 214L400 160M340 216L386 192" stroke={k.hi} strokeWidth={8} strokeLinecap="round" opacity={0.8} />
    </g>
  );
};

/** 積雪的松樹：底部中央在 (x, y) */
export const SnowPine: React.FC<{x: number; y: number; s?: number; mode: TimeOfDay; lights?: boolean}> = ({x, y, s = 1, mode, lights}) => {
  const k = PINE[mode], snow = SNOW[mode].b;
  return (
    <g transform={`translate(${x} ${y}) scale(${s})`}>
      <ellipse rx={42} ry={9} fill={SNOW[mode].shade} />
      <rect x={-8} y={-30} width={16} height={30} rx={5} fill={WOOD[mode].dark} />
      {[[0, 48], [34, 40], [68, 30]].map(([up, w], i) => (
        <g key={i}>
          <path d={`M0 ${-up - 80}Q${w * 0.6} ${-up - 34} ${w} ${-up - 24}Q0 ${-up - 12} ${-w} ${-up - 24}Q${-w * 0.6} ${-up - 34} 0 ${-up - 80}Z`} fill={k[i % 2]} />
          <path d={`M0 ${-up - 80}Q${w * 0.3} ${-up - 56} ${w * 0.46} ${-up - 46}Q${w * 0.2} ${-up - 52} ${w * 0.08} ${-up - 44}Q${-w * 0.14} ${-up - 54} ${-w * 0.46} ${-up - 46}Q${-w * 0.3} ${-up - 56} 0 ${-up - 80}Z`} fill={snow} />
        </g>
      ))}
      {lights && mode !== 'day' && [[-28, -34], [20, -40], [-14, -68], [22, -78], [0, -108]].map(([a, b], i) => <g key={i} className="op-twinkle" style={{animationDelay: `${-i * 0.5}s`}}><GlowDot x={a} y={b} r={14} /><circle cx={a} cy={b} r={3.6} fill={['#ffd24a', '#ff7d61', '#9ff3e6'][i % 3]} /></g>)}
    </g>
  );
};

/** 大聖誕樹：底部中央在 (0, 0)，高約 300。傍晚燈一圈一圈往上亮，夜晚全亮 */
export const XmasTree: React.FC<{mode: TimeOfDay; flakes?: boolean}> = ({mode}) => {
  const k = PINE[mode], snow = SNOW[mode].b, L = lampLevel(mode), dusk = mode === 'dusk';
  const tiers: [number, number][] = [[0, 118], [39, 100], [78, 82], [117, 64], [156, 44]];
  const bulb = ['#ffd24a', '#ff7d61', '#9ff3e6', '#f4b4bb', '#fff4dc'];
  return (
    <g>
      <ellipse rx={130} ry={20} fill={pick(mode, SNOW[mode].shade, '#e39a72', '#d98a58')} />
      {L > 0 && <GlowDot x={0} y={-130} r={185} o={pick(mode, 0, 0.6, 0.8)} color="#ff9f3d" />}
      <rect x={-18} y={-40} width={36} height={40} rx={6} fill={WOOD[mode].dark} />
      {tiers.map(([up, w], i) => (
        <g key={i}>
          <path d={`M0 ${-up - 108}Q${w * 0.55} ${-up - 48} ${w} ${-up - 34}Q${w * 0.5} ${-up - 20} 0 ${-up - 22}Q${-w * 0.5} ${-up - 20} ${-w} ${-up - 34}Q${-w * 0.55} ${-up - 48} 0 ${-up - 108}Z`} fill={k[i % 2 ? 1 : 0]} />
          <path d={`M${-w} ${-up - 34}Q${-w * 0.82} ${-up - 46} ${-w * 0.66} ${-up - 36}Q${-w * 0.56} ${-up - 45} ${-w * 0.42} ${-up - 34}Q${-w * 0.6} ${-up - 26} ${-w} ${-up - 34}ZM${w} ${-up - 34}Q${w * 0.82} ${-up - 46} ${w * 0.66} ${-up - 36}Q${w * 0.56} ${-up - 45} ${w * 0.42} ${-up - 34}Q${w * 0.6} ${-up - 26} ${w} ${-up - 34}Z`} fill={snow} />
        </g>
      ))}
      {/* 五圈燈 */}
      {tiers.map(([up, w], i) => {
        const n = 7 - i, y0 = -up - 46, span = w * 0.74;
        return (
          <g key={i} className={dusk ? 'op-climb' : undefined} style={dusk ? {animationDelay: `${i * 0.7}s`} : undefined}>
            <path d={`M${-span} ${y0}Q0 ${y0 + 26} ${span} ${y0 - 6}`} fill="none" stroke={C.gold} strokeWidth={2.5} opacity={0.75} />
            {Array.from({length: n}, (_, j) => {
              const t = (j + 0.5) / n, bx = -span + 2 * span * t, by = y0 - 6 * t + 52 * t * (1 - t);
              return <g key={j}>{L > 0 && <GlowDot x={bx} y={by} r={13} o={L} />}<circle cx={bx} cy={by} r={5.5} fill={L > 0 ? bulb[(i + j) % 5] : tone(bulb[(i + j) % 5], 'dusk')} /></g>;
            })}
          </g>
        );
      })}
      {/* 樹頂的星星和掛星星的小章魚 */}
      {L > 0 && <GlowDot x={0} y={-276} r={42} o={1} />}
      <path transform="translate(0 -274) scale(1.7)" d="M0 -24L7 -8L24 -7L11 5L15 22L0 12L-15 22L-11 5L-24 -7L-7 -8Z" fill={C.gold} />
      <Octopus x={0} y={-238} size={70.4} />
    </g>
  );
};
/** 禮物：亮燈時，朝樹的那一半和頂邊被照亮 */
const Gift: React.FC<{x: number; y: number; w: number; h: number; c: string; ribbon: string; mode: TimeOfDay}> = ({x, y, w, h, c, ribbon, mode}) => {
  const L = lampLevel(mode), side = x < 0 ? 1 : -1;
  const lit = `M0 ${-h}H${side * (w / 2 - 5)}q${side * 5} 0 ${side * 5} 5V-5q0 5 ${-side * 5} 5H0Z`;
  return (
    <g transform={`translate(${x} ${y})`}>
      <ellipse rx={w * 0.62} ry={6} fill={SNOW[mode].shade} />
      <rect x={-w / 2} y={-h} width={w} height={h} rx={5} fill={tone(c, mode === 'day' ? 'day' : 'dusk')} />
      {L > 0 && <g opacity={L}><path d={lit} fill={c} /><path d={lit} fill="#ffd884" opacity={0.5} /></g>}
      <rect x={-4} y={-h} width={8} height={h} fill={ribbon} />
      {L > 0 && <rect x={-w / 2 + 3} y={-h} width={w - 6} height={5} rx={2.5} fill="#fff0c0" opacity={L * 0.85} />}
      <path d={`M0 ${-h}q-16 -16 -14 -2q2 8 14 2q16 -16 14 -2q-2 8 -14 2`} fill={ribbon} />
    </g>
  );
};
/** 樹腳下照在雪地上的暖光 */
const TreeGround: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const id = useSvgId(), L = lampLevel(mode);
  return L <= 0 ? null : (
    <g opacity={L}>
      <radialGradient id={id}><stop offset="0" stopColor="#ffd078" /><stop offset=".45" stopColor="#ffac4c" stopOpacity=".92" /><stop offset=".75" stopColor="#ff9348" stopOpacity=".55" /><stop offset="1" stopColor="#ff8a50" stopOpacity="0" /></radialGradient>
      <ellipse cx={0} cy={-74} rx={212} ry={74} fill={`url(#${id})`} />
    </g>
  );
};

/* ── 十格 ── */
const Pines: React.FC<{mode: TimeOfDay}> = ({mode}) => (
  <>
    <SnowPine x={-164} y={-150} s={0.9} mode={mode} lights /><SnowPine x={-90} y={-176} s={0.68} mode={mode} lights /><SnowPine x={170} y={-156} s={0.94} mode={mode} lights /><SnowPine x={102} y={-182} s={0.62} mode={mode} lights />
    <SnowPine x={-178} y={-42} s={0.78} mode={mode} lights />
    {/* 剛抖下來的雪 */}
    <g fill={SNOW[mode].b}>{[[132, -96, 7], [146, -76, 5], [128, -62, 4], [152, -52, 6]].map(([a, b, r]) => <circle key={a + b} cx={a} cy={b} r={r} />)}</g>
    <Bench x={14} y={-116} mode={mode} /><Bench x={-60} y={-26} w={82} mode={mode} />
    <path d="M60 -20q10 -22 24 -30M92 -12q10 -20 24 -28" fill="none" stroke={SNOW[mode].shade} strokeWidth={9} strokeLinecap="round" strokeDasharray="1 18" />
  </>
);
const BigTree: React.FC<{mode: TimeOfDay}> = ({mode}) => (
  <>
    <TreeGround mode={mode} />
    <g transform="translate(0 -52)"><XmasTree mode={mode} /></g>
    <Gift x={-106} y={-40} w={44} h={36} c="#ff7d61" ribbon="#fff4dc" mode={mode} /><Gift x={-58} y={-20} w={34} h={28} c="#6fd9c8" ribbon="#ffc862" mode={mode} />
    <Gift x={74} y={-24} w={50} h={32} c="#7aa7e8" ribbon="#f4b4bb" mode={mode} /><Gift x={126} y={-46} w={30} h={42} c="#b9a7e8" ribbon="#fff4dc" mode={mode} /><Gift x={4} y={-16} w={28} h={22} c="#ffc862" ribbon="#e2445c" mode={mode} />
    <SnowPine x={-184} y={-150} s={0.6} mode={mode} /><SnowPine x={186} y={-146} s={0.6} mode={mode} />
  </>
);
const Cabin: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const w = WOOD[mode], L = lampLevel(mode), snow = SNOW[mode].b;
  return (
    <>
      <ellipse cy={-52} rx={190} ry={16} {...shade()} />
      <GlowDot x={-20} y={-108} r={200} ry={122} o={L * 0.7} />
      <rect x={92} y={-270} width={28} height={70} rx={4} fill={w.dark} /><rect x={86} y={-274} width={40} height={11} rx={5} fill={snow} /><Steam x={106} y={-286} size={16} mode={mode} />
      {/* 打開的屋子：看得到暖爐 */}
      <rect x={-156} y={-178} width={300} height={122} fill={w.mid} />
      {[-154, -130, -106, -82].map((q) => <path key={q} d={`M-156 ${q}H144`} stroke={w.dark} strokeWidth={3} opacity={0.6} />)}
      <rect x={-96} y={-166} width={132} height={110} rx={10} fill={pick(mode, '#c98d5f', '#d29062', '#c98152')} />
      <g transform="translate(-30 -58)">
        <GlowDot x={0} y={-26} r={70} o={pick(mode, 0.6, 0.85, 1)} color="#ffb14a" />
        <rect x={-30} y={-52} width={60} height={50} rx={9} fill="#4a3a5e" /><rect x={-7} y={-108} width={14} height={58} fill="#4a3a5e" /><rect x={-19} y={-40} width={38} height={28} rx={7} fill="#2a2440" />
        <path className="op-ripple" d="M-12 -14Q-14 -28 -4 -34Q-3 -26 2 -38Q14 -28 12 -14Z" fill="#ff7d61" /><path d="M-5 -14Q-6 -24 1 -28Q8 -22 6 -14Z" fill={C.gold} />
      </g>
      {/* 晾著的濕襪子 */}
      <path d="M46 -146Q94 -134 138 -148" fill="none" stroke={w.dark} strokeWidth={2.5} />
      {[[54, '#ff7d61'], [76, '#6fd9c8'], [98, '#ffc862'], [120, '#7aa7e8']].map(([a, c]) => <path key={a} d={`M${a} -141h13v20l9 6q3 9 -8 9q-9 0 -14 -8Z`} fill={tone(c as string, mode)} />)}
      {/* 起霧的窗 */}
      <g transform="translate(-126 -132)"><rect x={-22} y={-22} width={44} height={44} rx={8} fill={L > 0 ? '#ffe39a' : '#bfe4f4'} stroke={w.dark} strokeWidth={5} /><ellipse cx={-6} cy={6} rx={14} ry={11} fill="#fff" opacity={0.55} /><path d="M0 -22V22M-22 0H22" stroke={w.dark} strokeWidth={3} /></g>
      <path d="M-184 -172L-24 -250Q-6 -258 12 -250L172 -172Q0 -190 -184 -172Z" fill={w.roof} />
      <path d="M-184 -172L-24 -250Q-6 -258 12 -250L172 -172Q152 -168 140 -176Q124 -164 108 -178Q84 -172 62 -190Q40 -178 22 -200Q-6 -214 -36 -198Q-60 -182 -80 -190Q-98 -166 -118 -180Q-136 -166 -150 -176Q-164 -166 -184 -172Z" fill={snow} />
      <rect x={-64} y={-204} width={104} height={30} rx={8} fill={signBoard(mode)} stroke={w.dark} strokeWidth={4} /><Ink x={-12} y={-182} size={19} fill={C.ink}>暖爐小屋</Ink>
      <Bench x={-118} y={-20} w={76} mode={mode} /><Bench x={78} y={-20} w={76} mode={mode} />
    </>
  );
};
export const Snowman: React.FC<{x: number; y: number; s?: number; scarf: string; mode: TimeOfDay; hat?: 'bucket' | 'top' | 'none'; tilt?: number}> = ({x, y, s = 1, scarf, mode, hat = 'none', tilt = 0}) => {
  const k = SNOW[mode], body = k.b;
  return (
    <g transform={`translate(${x} ${y}) scale(${s}) rotate(${tilt})`}>
      <ellipse rx={36} ry={9} fill={k.shade} />
      <circle cy={-28} r={30} fill={body} /><path d="M-30 -28A30 30 0 0 0 30 -28Q20 -6 0 -6Q-20 -6 -30 -28Z" fill={k.a} />
      <circle cy={-70} r={21} fill={body} />
      <circle cx={-7} cy={-74} r={2.8} fill={C.ink} /><circle cx={7} cy={-74} r={2.8} fill={C.ink} /><path d="M0 -69l17 4l-17 4Z" fill={tone('#ff7d61', mode)} />
      <path d="M-20 -57Q0 -46 20 -57L19 -47Q0 -38 -19 -47Z" fill={tone(scarf, mode)} /><path d="M9 -48l12 24l-10 3l-9 -23Z" fill={tone(scarf, mode)} />
      <circle cy={-34} r={3.2} fill={C.ink} /><circle cy={-22} r={3.2} fill={C.ink} />
      <path d="M-28 -36L-48 -52M28 -36L48 -50" stroke={WOOD[mode].dark} strokeWidth={4} strokeLinecap="round" />
      {hat === 'bucket' && <path d="M-15 -104H15L19 -86H-19Z" fill={tone('#7aa7e8', mode)} />}
      {hat === 'top' && <><rect x={-13} y={-112} width={26} height={24} rx={3} fill="#2a2440" /><rect x={-22} y={-92} width={44} height={7} rx={3.5} fill="#2a2440" /></>}
    </g>
  );
};
const SnowSquare: React.FC<{mode: TimeOfDay}> = ({mode}) => (
  <>
    <SnowPine x={-188} y={-156} s={0.56} mode={mode} /><SnowPine x={190} y={-160} s={0.56} mode={mode} />
    {/* 月光灑在廣場上 */}
    {mode === 'night' && <GlowDot x={0} y={-118} r={210} ry={132} color="#c4dcff" o={0.8} />}
    <Snowman x={-112} y={-108} s={0.9} scarf="#ff7d61" mode={mode} hat="bucket" /><Snowman x={-32} y={-116} scarf="#6fd9c8" mode={mode} hat="top" /><Snowman x={52} y={-112} s={0.94} scarf={mode === 'day' ? '#ffc862' : '#b9a7e8'} mode={mode} /><Snowman x={132} y={-104} s={0.86} scarf={mode === 'day' ? '#b9a7e8' : '#ffc862'} mode={mode} hat="bucket" />
    <Snowman x={-68} y={-57} s={0.74} scarf="#7aa7e8" mode={mode} tilt={mode === 'night' ? 0 : -5} /><Snowman x={90} y={-24} s={0.68} scarf="#f4b4bb" mode={mode} hat="top" />
  </>
);
const Rink: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const k = ICE[mode];
  return (
    <>
      <ellipse cy={-110} rx={196} ry={96} fill={k.hi} opacity={0.45} />
      <ellipse cy={-110} rx={196} ry={96} fill="none" stroke={SNOW[mode].b} strokeWidth={14} />
      <ellipse cy={-110} rx={196} ry={96} fill="none" stroke={tone('#ff7d61', mode)} strokeWidth={5} strokeDasharray="26 30" />
      <path d="M-130 -120a70 34 0 1 0 140 0a70 34 0 1 0 -140 0M-10 -96a54 28 0 1 0 108 0a54 28 0 1 0 -108 0" fill="none" stroke={k.line} strokeWidth={3} />
      {/* 最歪的那一條 */}
      <path d="M-148 -76q30 -40 46 -8t40 -20q14 30 48 8t46 24q30 -6 26 -36" fill="none" stroke={mode === 'dusk' ? '#8c5a86' : k.line} strokeWidth={4.5} strokeLinecap="round" />
      {mode === 'night' && [[-110, -150], [-40, -60], [30, -170], [88, -126], [140, -82], [-156, -104], [66, -48]].map(([a, b], i) => <path key={i} className="op-twinkle" style={{animationDelay: `${-i * 0.37}s`}} d={`M${a} ${b - 7}l2 5l5 2l-5 2l-2 5l-2 -5l-5 -2l5 -2Z`} fill="#fff4dc" />)}
      {mode !== 'day' && [-198, 198].map((q) => <g key={q}><path d={`M${q} -108V-156`} stroke={WOOD[mode].dark} strokeWidth={6} strokeLinecap="round" /><GlowDot x={q} y={-160} r={34} o={lampLevel(mode)} /><circle cx={q} cy={-160} r={8} fill="#ffe39a" /></g>)}
    </>
  );
};
const Cocoa: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const w = WOOD[mode], L = lampLevel(mode), snow = SNOW[mode].b, red = tone('#e2586a', mode), cream = tone('#fff4dc', mode);
  return (
    <>
      <ellipse cy={-40} rx={146} ry={16} {...shade()} />
      <GlowDot x={0} y={-112} r={180} ry={122} o={L * 0.8} />
      <path d="M-112 -190V-50M112 -190V-50" stroke={w.dark} strokeWidth={10} />
      <rect x={-126} y={-92} width={252} height={14} rx={6} fill={w.light} /><rect x={-118} y={-80} width={236} height={46} rx={7} fill={w.mid} />
      <rect x={-58} y={-74} width={116} height={32} rx={9} fill={signBoard(mode)} /><Ink x={0} y={-51} size={20} fill="#6a3f30">熱可可</Ink>
      {/* 大鍋 */}
      <g transform="translate(60 -92)"><path d="M-36 -36H36L30 0H-30Z" fill="#4a3a5e" /><ellipse cy={-36} rx={36} ry={8} fill="#8a5a3c" /><circle className="op-ripple" cx={-10} cy={-37} r={5} fill="#a8714b" /><circle className="op-ripple" style={{animationDelay: '-1.4s'}} cx={14} cy={-35} r={4} fill="#a8714b" /><Steam x={0} y={-52} size={13} mode={mode} /></g>
      {/* 杯子：棉花糖上坐著小雪人 */}
      <g transform="translate(-52 -92)"><path d="M-24 -38H24L20 0H-20Z" fill={red} /><path d="M24 -30q14 2 12 12q-2 8 -14 8" fill="none" stroke={red} strokeWidth={6} /><ellipse cy={-38} rx={24} ry={6} fill="#8a5a3c" /><rect x={-11} y={-50} width={22} height={14} rx={7} fill="#fffaf0" /><circle cy={-55} r={7} fill={snow} /><circle cy={-66} r={5} fill={snow} /><circle cx={-2} cy={-67} r={1.1} fill={C.ink} /><circle cx={2} cy={-67} r={1.1} fill={C.ink} /></g>
      {[-10, 14].map((q) => <g key={q} transform={`translate(${q} -92)`}><path d="M-9 -20H9L7 0H-7Z" fill={cream} /><ellipse cy={-20} rx={9} ry={3} fill="#8a5a3c" /></g>)}
      {Array.from({length: 8}, (_, i) => <path key={i} d={`M${-136 + i * 34} -168L${-112 + i * 28} -212H${-84 + i * 28}L${-102 + i * 34} -168a17 15 0 0 1 -34 0Z`} fill={i % 2 ? cream : red} />)}
      <path d="M-112 -212Q-86 -228 -56 -214Q-20 -230 14 -214Q52 -230 84 -214Q104 -222 112 -212Z" fill={snow} />
      <SnowPine x={-182} y={-60} s={0.62} mode={mode} lights /><SnowPine x={182} y={-56} s={0.62} mode={mode} lights />
    </>
  );
};
export const Sled: React.FC<{mode: TimeOfDay}> = ({mode}) => (
  <g>
    <path d="M-42 0H34Q52 0 52 -14" fill="none" stroke={tone('#8b93a8', mode)} strokeWidth={6} strokeLinecap="round" />
    <path d="M-28 0V-10M22 0V-10" stroke={WOOD[mode].dark} strokeWidth={5} /><rect x={-40} y={-19} width={76} height={11} rx={5} fill={tone('#e2586a', mode)} />
    <path d="M36 -15q14 -2 14 -14" fill="none" stroke={tone('#e2586a', mode)} strokeWidth={6} strokeLinecap="round" />
  </g>
);
const SledHill: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const k = SNOW[mode], L = lampLevel(mode), w = WOOD[mode];
  return (
    <>
      <path d="M-206 -20Q-170 -210 -96 -232Q-60 -238 -30 -200Q40 -96 206 -30Q60 0 -206 -20Z" fill={k.b} />
      <path d="M-84 -226Q-52 -210 -28 -180Q40 -90 196 -34Q90 -22 40 -50Q-40 -96 -84 -226Z" fill={k.a} />
      <path d="M-66 -198Q-20 -98 118 -42M-42 -200Q6 -110 140 -50" fill="none" stroke={k.line} strokeWidth={5} strokeLinecap="round" />
      {/* 上坡的腳印 */}
      <path d="M-190 -34Q-160 -170 -100 -214" fill="none" stroke={k.shade} strokeWidth={8} strokeLinecap="round" strokeDasharray="1 18" />
      <path d="M-96 -232V-274" stroke={w.dark} strokeWidth={5} /><path d="M-94 -274l30 8l-30 10Z" fill={tone('#ff7d61', mode)} />
      <g transform="translate(-86 -214) rotate(20)"><Sled mode={mode} /></g>
      <g transform="translate(160 -28)"><Sled mode={mode} /></g>
      {[[-150, -150], [20, -150], [84, -100], [180, -70]].map(([a, b], i) => <g key={i}><path d={`M${a} ${b}V${b - 34}`} stroke={w.dark} strokeWidth={6} strokeLinecap="round" />{L === 0 && <path d={`M${a + 2} ${b - 36}l22 7l-22 9Z`} fill="#e2445c" />}{L > 0 && <><GlowDot x={a} y={b - 44} r={34} o={L} color="#ffb14a" /><path className="op-ripple" style={{animationDelay: `${-i * 0.6}s`}} d={`M${a} ${b - 56}Q${a + 10} ${b - 42} ${a} ${b - 34}Q${a - 10} ${b - 42} ${a} ${b - 56}Z`} fill="#ff9d42" /></>}</g>)}
      {/* 沒跟上的帽子 */}
      {mode === 'dusk' && <g transform="translate(-6 -132) rotate(-24)"><path d="M-14 0Q-12 -20 0 -20Q12 -20 14 0Z" fill={tone('#7aa7e8', mode)} /><rect x={-17} y={-3} width={34} height={7} rx={3} fill={tone('#fff4dc', mode)} /><circle cy={-22} r={5} fill={tone('#fff4dc', mode)} /></g>}
      <SnowPine x={-176} y={-24} s={0.6} mode={mode} />
    </>
  );
};
const SnowHarbor: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const snow = SNOW[mode].b;
  return (
    <>
      <Harbor mode={mode} rows={[{to: ''}, {to: ''}]} />
      {/* 碼頭上的雪、冰柱與圍巾架 */}
      <path d="M-208 -116Q-184 -132 -160 -118Q-132 -130 -104 -118Q-72 -132 -36 -116Z" fill={snow} />
      {[-200, -176, -150, -96, -70, -46].map((q, i) => <path key={q} d={`M${q} -82l5 ${12 + (i % 3) * 6}l5 ${-12 - (i % 3) * 6}Z`} fill={pick(mode, '#dff2ff', '#f6dde8', '#b9c8f4')} />)}
      <g transform="translate(-176 -132)"><path d="M-22 16V-22M22 16V-22M-26 -20H26" stroke={WOOD[mode].dark} strokeWidth={5} strokeLinecap="round" />{['#ff7d61', '#6fd9c8', '#ffc862'].map((c, i) => <rect key={c} x={-18 + i * 13} y={-18} width={10} height={26 - i * 3} rx={4} fill={tone(c, mode)} />)}</g>
      <path d="M-20 -26h56" stroke={pick(mode, '#dff2ff', '#f6dde8', '#b9c8f4')} strokeWidth={6} strokeLinecap="round" opacity={0.8} />
    </>
  );
};
const Igloo: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const k = SNOW[mode], L = lampLevel(mode), line = k.shade, glass = pick(mode, k.b, '#ffd3a0', '#c9b7d8');
  return (
    <>
      <ellipse cy={-40} rx={168} ry={20} fill={line} />
      {L > 0 && <GlowDot x={-12} y={-112} r={200} ry={122} o={L * 0.8} color="#ffb14a" />}
      <path d="M-140 -46C-140 -160 -84 -206 -12 -206S116 -160 116 -46Z" fill={glass} />
      <path d="M-137 -84H113M-126 -122H102M-104 -156H80M-64 -188H40M-76 -46V-84M-12 -46V-84M54 -46V-84M-108 -84V-122M-44 -84V-122M22 -84V-122M82 -84V-122M-74 -122V-156M-10 -122V-156M50 -122V-156M-38 -156V-188M16 -156V-188" stroke={mode === 'day' ? line : pick(mode, line, '#e8986a', '#8a78b0')} strokeWidth={3.5} fill="none" />
      {/* 頂上的天窗 */}
      <ellipse cx={-12} cy={-196} rx={26} ry={8} fill={mode === 'night' ? '#141238' : '#5f6aa4'} />
      {mode === 'night' && <path className="op-twinkle" d="M-12 -228l3 8l8 3l-8 3l-3 8l-3 -8l-8 -3l8 -3Z" fill="#fff4dc" />}
      {/* 入口 */}
      <path d="M52 -30V-78Q52 -114 94 -114Q138 -114 138 -78V-30Z" fill={k.b} stroke={line} strokeWidth={3} />
      <path d="M70 -30V-72Q70 -94 95 -94Q120 -94 120 -72V-30Z" fill={L > 0 ? '#ffb86a' : '#5f6aa4'} />
      <SnowPine x={-182} y={-30} s={0.66} mode={mode} lights /><SnowPine x={180} y={-130} s={0.6} mode={mode} />
    </>
  );
};
const WishBell: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const w = WOOD[mode], L = lampLevel(mode), night = mode === 'night', gold = night ? '#f7bd52' : tone('#ffc862', mode), snow = SNOW[mode].b;
  return (
    <>
      <ellipse cx={-46} cy={-62} rx={104} ry={18} {...shade()} />
      <GlowDot x={-46} y={-134} r={120} o={L * 0.7} color={night ? '#ffc04d' : undefined} />
      <path d="M-116 -64V-196M24 -64V-196" stroke={w.mid} strokeWidth={14} strokeLinecap="round" />
      <path d="M-142 -192Q-46 -250 50 -192Q-46 -204 -142 -192Z" fill={w.roof} /><path d="M-142 -192Q-46 -250 50 -192Q30 -196 10 -208Q-18 -198 -46 -218Q-72 -200 -100 -208Q-118 -194 -142 -192Z" fill={snow} />
      <path d="M-46 -196V-178" stroke={w.dark} strokeWidth={5} />
      <path d="M-80 -108Q-76 -178 -46 -178Q-16 -178 -12 -108Q-46 -96 -80 -108Z" fill={gold} /><path d="M-68 -122Q-66 -164 -50 -170" fill="none" stroke="#fff4dc" strokeWidth={6} strokeLinecap="round" opacity={0.65} /><ellipse cx={-46} cy={-107} rx={34} ry={7} fill={night ? '#d8953a' : tone('#e2a94a', mode)} /><circle cx={-46} cy={-98} r={8} fill={w.dark} />
      <path d="M-46 -96Q-36 -84 -40 -70" fill="none" stroke={tone('#e2586a', mode)} strokeWidth={5} strokeLinecap="round" />
      {/* 鐘聲 */}
      <path className="op-ripple" d="M-98 -150q-12 20 0 40M6 -150q12 20 0 40" fill="none" stroke={gold} strokeWidth={4} strokeLinecap="round" />
      <Bench x={110} y={-36} w={100} mode={mode} />
      <SnowPine x={170} y={-140} s={0.66} mode={mode} lights /><SnowPine x={-182} y={-30} s={0.62} mode={mode} />
    </>
  );
};

export type SnowCellId = 'pines' | 'bigtree' | 'cabin' | 'snowmen' | 'rink' | 'cocoa' | 'sledhill' | 'pier' | 'igloo' | 'wishbell';
export const SNOW_CELLS: {id: SnowCellId; name: string; col: number; row: number; ground: 'snow' | 'ice' | 'wood'; Things: React.FC<{mode: TimeOfDay}>}[] = [
  {id: 'pines', name: '雪松小徑', col: 0, row: 0, ground: 'snow', Things: Pines},
  {id: 'bigtree', name: '大聖誕樹', col: 1, row: 0, ground: 'snow', Things: BigTree},
  {id: 'cabin', name: '暖爐小屋', col: 2, row: 0, ground: 'wood', Things: Cabin},
  {id: 'snowmen', name: '雪人廣場', col: 0, row: 1, ground: 'snow', Things: SnowSquare},
  {id: 'rink', name: '結冰的湖', col: 1, row: 1, ground: 'ice', Things: Rink},
  {id: 'cocoa', name: '熱可可攤', col: 2, row: 1, ground: 'snow', Things: Cocoa},
  {id: 'sledhill', name: '雪橇坡', col: 3, row: 1, ground: 'snow', Things: SledHill},
  {id: 'pier', name: '碼頭', col: 0, row: 2, ground: 'wood', Things: SnowHarbor},
  {id: 'igloo', name: '冰屋', col: 1, row: 2, ground: 'snow', Things: Igloo},
  {id: 'wishbell', name: '許願鐘', col: 2, row: 2, ground: 'snow', Things: WishBell},
];
export const SnowCell: React.FC<SceneProps & {id: SnowCellId; ground?: boolean}> = ({x = 0, y = 0, mode = 'day', id, ground = true}) => {
  const c = SNOW_CELLS.find((q) => q.id === id)!, seed = c.col * 7 + c.row * 3 + 1, w = WOOD[mode];
  return (
    <g transform={`translate(${x} ${y})`}>
      <style>{KIT_CSS}</style>
      {ground && (c.ground === 'ice' ? <IceTile mode={mode} /> : c.ground === 'wood'
        ? <g><rect x={-TILE_W / 2} y={-TILE_H} width={TILE_W} height={TILE_H} fill={w.mid} />{[-188, -141, -94, -47].map((q) => <path key={q} d={`M${-TILE_W / 2} ${q}H${TILE_W / 2}`} stroke={w.dark} strokeWidth={3} />)}<path d="M-212 -235q40 20 80 4t90 4t100 -6t90 8t65 -10z" fill={SNOW[mode].b} /></g>
        : <SnowTile mode={mode} seed={seed} />)}
      <c.Things mode={mode} />
      <Snowfall seed={seed} mode={mode} />
    </g>
  );
};

/** 遠景：大聖誕樹與暖爐小屋。原點是島的水面中央 */
export const SnowIsland: React.FC<SceneProps & {scale?: number}> = ({x = 0, y = 0, scale = 1, mode = 'day'}) => {
  const id = useSvgId(), base = mode === 'night' ? NIGHT_ISLAND_THEME : ISLAND_THEME[mode], s = SNOW[mode], L = lampLevel(mode), w = WOOD[mode];
  const k = {...base, grass: s.b, grassEdge: s.shade, sand: s.base, sandEdge: s.shade, leaf: PINE[mode][1]};
  return (
    <g transform={`translate(${x} ${y}) scale(${scale})`}>
      <style>{KIT_CSS}</style><defs><Glow id={`${id}-glow`} /></defs>
      {L > 0 && <ellipse cx={20} cy={-230} rx={420} ry={320} fill={`url(#${id}-glow)`} opacity={L * 0.55} />}
      <Ground f={0} k={k} palm={false} />
      {/* 小屋 */}
      <g transform="translate(-170 -84)">
        <rect x={44} y={-134} width={20} height={50} fill={w.dark} /><Steam x={54} y={-148} size={14} mode={mode} />
        <rect x={-74} y={-76} width={148} height={76} fill={w.mid} />{[-54, 26].map((q) => <rect key={q} x={q} y={-56} width={28} height={28} rx={6} fill={L > 0 ? '#ffe39a' : '#bfe4f4'} stroke={w.dark} strokeWidth={4} />)}<rect x={-16} y={-46} width={32} height={46} rx={5} fill={L > 0 ? '#ffd985' : w.dark} />
        <path d="M-96 -72L0 -128L96 -72Z" fill={w.roof} /><path d="M-96 -72L0 -128L96 -72Q70 -70 52 -82Q28 -70 4 -92Q-20 -74 -44 -86Q-66 -70 -96 -72Z" fill={s.b} />
      </g>
      <g transform="translate(92 -80) scale(1.12)"><XmasTree mode={mode} /></g>
      <SnowPine x={-300} y={-60} s={0.9} mode={mode} lights /><SnowPine x={258} y={-84} s={1} mode={mode} lights /><SnowPine x={316} y={-66} s={0.75} mode={mode} lights />
      <Snowman x={-44} y={-56} s={0.62} scarf="#ff7d61" mode={mode} hat="top" />
      <Snowfall seed={9} n={28} w={760} top={-430} h={400} mode={mode} r={5} />
    </g>
  );
};

/** 溜冰的居民：腳底在 (x, y)，1 倍時高約 90。AI、人類、化身通用 */
export const Skater: React.FC<{x?: number; y?: number; kind?: MiniKind; mode?: TimeOfDay; color?: string; flip?: boolean}> = ({x = 0, y = 0, kind = 'ai', mode = 'day', color, flip}) => (
  <g transform={`translate(${x} ${y}) scale(${flip ? -1 : 1} 1)`}>
    <style>{'@keyframes op-skate{50%{transform:translate(14px,0) rotate(5deg)}}.op-skate{animation:op-skate 2.4s ease-in-out infinite}@media(prefers-reduced-motion:reduce){.op-skate{animation:none}}'}</style>
    <ellipse rx={28} ry={6} fill="#000" opacity={0.16} />
    <path d="M-50 4q18 6 34 0M-44 -6q12 4 22 0" fill="none" stroke="#fff" strokeWidth={3} strokeLinecap="round" opacity={0.8} />
    <g className="op-skate">
      <g transform="rotate(9)"><MiniWalker y={-6} scale={2.3} kind={kind} pose="walk" frame={0} color={color && tone(color, mode)} skinColor={tone('#f2c09a', mode)} hairColor={tone('#5b3a2e', mode)} shadow={false} /></g>
      <path d="M-28 -3h24M6 -5h24" stroke={tone('#8b93a8', mode)} strokeWidth={4} strokeLinecap="round" />
      <path d="M-14 -46q-18 -4 -30 6" fill="none" stroke={tone('#ff7d61', mode)} strokeWidth={8} strokeLinecap="round" />
    </g>
  </g>
);
/** 坐雪橇的居民：雪橇底在 (x, y) */
export const Sledder: React.FC<{x?: number; y?: number; kind?: MiniKind; mode?: TimeOfDay; color?: string; r?: number}> = ({x = 0, y = 0, kind = 'ai', mode = 'day', color, r = 0}) => (
  <g transform={`translate(${x} ${y}) rotate(${r})`}>
    <MiniWalker x={-6} y={-12} scale={2.1} kind={kind} pose="sit" color={color && tone(color, mode)} skinColor={tone('#f2c09a', mode)} hairColor={tone('#5b3a2e', mode)} shadow={false} />
    <Sled mode={mode} />
    <path d="M-52 -6h-22M-50 -20h-16M-54 8h-14" stroke="#fff" strokeWidth={3.5} strokeLinecap="round" opacity={0.85} />
  </g>
);
