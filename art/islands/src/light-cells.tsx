/** 燈塔島：10 格場景（不含地面）與居民站位。原點在格子底部中央 */
import React from 'react';
import {C} from './tokens';
import {Palm} from './island-base';
import {GlowDot, LEAF, PaperLamp, Rock, STONE, StoneLamp, WOOD, lampLevel, pick, shade, tone} from './kit';
import {Bench, WATER} from './props';
import {Telescope} from './gate-cells';
import {Bush, Fireflies, Jetty, PIER_SEATS, bench, ground, group, lying, seaward} from './scenery';
import type {Clear, P, Seat} from './scenery';

/** 燈塔，底部中央在 (x, y)，高約 270 */
export const Lighthouse: React.FC<P & {x: number; y: number; s?: number; /** false：光束改由地面層畫（LightBeams） */ beams?: boolean; /** 光暈的直半徑 */ halo?: number}> = ({x, y, s = 1, mode, beams = true, halo}) => {
  const L = lampLevel(mode), a = tone('#fffaf0', mode), b = tone('#e4d8d2', mode), r = tone('#e8685c', mode), rd = tone('#c94f4c', mode);
  return (
    <g transform={`translate(${x} ${y}) scale(${s})`}>
      {beams && mode !== 'day' && <g opacity={mode === 'night' ? 0.42 : 0.2} fill="#fff1b8"><path d="M-14 -238L-330 -300V-196Z" /><path d="M14 -238L330 -286V-182Z" /></g>}
      <GlowDot x={0} y={-238} r={120} ry={halo} o={L} /><ellipse cy={0} rx={82} ry={14} {...shade()} /><path d="M-56 0L-34 -212H34L56 0Z" fill={a} /><path d="M16 0L12 -212H34L56 0Z" fill={b} />
      {[[-52, 4, 40], [-43, 4, 126]].map(([, , h]) => { const w0 = 56 - (h * 22) / 212, w1 = 56 - ((h + 40) * 22) / 212; return <g key={h}><path d={`M${-w0} ${-h}L${-w1} ${-h - 40}H${w1}L${w0} ${-h}Z`} fill={r} /><path d={`M${14} ${-h}L13 ${-h - 40}H${w1}L${w0} ${-h}Z`} fill={rd} /></g>; })}
      <path d="M-15 0V-26a15 15 0 0 1 30 0V0Z" fill={pick(mode, '#6d4590', '#4f2f74', '#2a1f55')} /><path d="M-8 -92V-104a8 8 0 0 1 16 0V-92Z" fill={L ? '#ffe098' : '#8fc7e0'} /><path d="M-7 -178V-190a7 7 0 0 1 14 0V-178Z" fill={L ? '#ffe098' : '#8fc7e0'} />
      <rect x={-46} y={-222} width={92} height={13} rx={5} fill={rd} /><rect x={-24} y={-256} width={48} height={36} fill={L ? '#fff1b8' : '#bfe6ee'} /><path d="M-24 -256V-220M0 -256V-220M24 -256V-220" stroke={rd} strokeWidth={5} /><path d="M-34 -254L0 -286L34 -254Z" fill={r} /><circle cy={-288} r={6} fill={tone(C.gold, mode)} />
    </g>
  );
};
const Shell: React.FC<P & {x: number; y: number; s?: number; r?: number; color: string}> = ({x, y, s = 1, r = 0, color, mode}) => <g transform={`translate(${x} ${y}) rotate(${r}) scale(${s})`}><path d="M0 9L-15 -4Q-13 -17 -5 -14Q0 -21 5 -14Q13 -17 15 -4Z" fill={tone(color, mode)} /><path d="M0 7V-13M0 7L-8 -9M0 7L8 -9" stroke={C.night} strokeWidth={1.8} opacity={0.25} /></g>;
const Crab: React.FC<P & {x: number; y: number}> = ({x, y, mode}) => <g transform={`translate(${x} ${y})`} fill={tone('#ff7d61', mode)}><path d="M-10 -2l-9 5M-10 -5l-10 0M10 -2l9 5M10 -5l10 0" stroke={tone('#ff7d61', mode)} strokeWidth={2.6} strokeLinecap="round" /><ellipse cy={-5} rx={12} ry={8} /><circle cx={-16} cy={-14} r={5} /><circle cx={16} cy={-14} r={5} /><circle cx={-4} cy={-13} r={2.6} fill={C.ink} /><circle cx={4} cy={-13} r={2.6} fill={C.ink} /></g>;
const Tufts: React.FC<P & {at: [number, number][]}> = ({at, mode}) => <path d={at.map(([x, y]) => `M${x - 7} ${y}Q${x - 6} ${y - 16} ${x - 12} ${y - 24}M${x} ${y}Q${x} ${y - 20} ${x + 3} ${y - 31}M${x + 7} ${y}Q${x + 8} ${y - 14} ${x + 15} ${y - 21}`).join('')} fill="none" stroke={pick(mode, '#7fd3a4', '#d9b27a', '#4c8f92')} strokeWidth={4} strokeLinecap="round" />;

/** 兩座燈的光束。比一格寬，畫在整座島的地面層上，才能拉長、淡到看不見。座標是整座島的（格子底部中央 + 燈的位置） */
export const LightBeams: React.FC<P> = ({mode}) => {
  if (mode === 'day') return null;
  const night = mode === 'night';
  // [名稱, 燈的 x, 燈的 y, 長度, 上緣, 下緣, 濃度]。下面那座燈離圖的上緣只有 20，所以光往下張
  const lamps: [string, number, number, number, number, number, number][] = [['base', -212.5, -775, 470, -18, 84, night ? 0.56 : 0.34], ['top', 212.5, -657, 440, -62, 56, night ? 0.44 : 0.26]];
  return <>{lamps.map(([name, x, y, len, up, down, o]) => { const id = `lighthouse-beam-${name}-${mode}`, wedge = (k: number) => [-1, 1].map((d) => `M${x} ${y}L${x + d * len} ${y + (up + down) / 2 - ((down - up) / 2) * k}V${y + (up + down) / 2 + ((down - up) / 2) * k}Z`).join('');
    return <g key={name}><radialGradient id={id} gradientUnits="userSpaceOnUse" cx={x} cy={y} r={len}><stop offset="0" stopColor="#fff1b8" stopOpacity={o} /><stop offset=".35" stopColor="#fff1b8" stopOpacity={o * 0.6} /><stop offset=".7" stopColor="#fff1b8" stopOpacity={o * 0.18} /><stop offset="1" stopColor="#fff1b8" stopOpacity="0" /></radialGradient><path d={wedge(1)} fill={`url(#${id})`} opacity={0.55} /><path d={wedge(0.55)} fill={`url(#${id})`} opacity={0.7} /></g>; })}</>;
};

const SCENES: Record<string, React.FC<P>> = {
  base: ({mode}) => <><Lighthouse x={0} y={-84} s={0.93} mode={mode} beams={false} halo={66} /><Rock x={-112} y={-90} w={72} mode={mode} moss /><Rock x={120} y={-86} w={58} mode={mode} /><g fill={C.night} opacity={0.2}>{[[-30, -72], [-20, -64], [-8, -70], [2, -62]].map(([a, b]) => <ellipse key={a} cx={a} cy={b} rx={4} ry={3} />)}</g></>,
  top: ({mode}) => {
    const L = lampLevel(mode), r = tone('#e8685c', mode), rd = tone('#c94f4c', mode), a = tone('#fffaf0', mode);
    return <>
      <path d="M-196 -196H196" stroke={a} strokeWidth={8} strokeLinecap="round" /><path d="M-196 -168H196" stroke={a} strokeWidth={5} />{[-190, -114, -38, 38, 114, 190].map((q) => <path key={q} d={`M${q} -146V-204`} stroke={rd} strokeWidth={9} strokeLinecap="round" />)}
      <GlowDot x={0} y={-186} r={170} o={L} /><ellipse cy={-92} rx={80} ry={13} {...shade()} /><path d="M-62 -94L-54 -134H54L62 -94Z" fill={rd} /><rect x={-60} y={-142} width={120} height={12} rx={5} fill={r} />
      <rect x={-46} y={-238} width={92} height={98} rx={10} fill={L ? '#fff1b8' : '#c9ecf2'} /><circle cy={-188} r={30} fill={L ? '#ffffff' : '#fff1b8'} /><circle cy={-188} r={20} fill={L ? '#ffd27a' : '#ffe098'} /><path d="M-46 -238V-140M-16 -238V-140M16 -238V-140M46 -238V-140M-46 -188H46" stroke={rd} strokeWidth={5} opacity={0.75} /><path d="M-64 -234L0 -292L64 -234Z" fill={r} /><circle cy={-294} r={8} fill={tone(C.gold, mode)} />
      <Telescope x={-138} y={-106} mode={mode} /><Telescope x={146} y={-98} s={0.9} mode={mode} />
    </>;
  },
  pier: ({mode}) => <Jetty side mode={mode} title="船班" rows={[{to: '免費搭乘　往入口島'}, {to: '不急　慢慢來'}]} />,
  shells: ({mode}) => <>
    <Palm x={-170} y={-158} s={0.58} sway={-3} leaf={LEAF[mode].a} /><Rock x={176} y={-166} w={64} mode={mode} /><StoneLamp x={112} y={-168} s={0.85} mode={mode} />
    <path d="M-206 -92Q-110 -150 -10 -112T206 -104" fill="none" stroke={pick(mode, '#fff1d6', '#ffd3bd', '#a79bc8')} strokeWidth={42} strokeLinecap="round" opacity={0.6} />
    {Array.from({length: 17}, (_, i) => { const p = i / 16, x = -194 + p * 390, y = -106 - Math.sin(p * 6) * 16 + ((i * 37) % 22) - 10; return <Shell key={i} x={x} y={y} s={0.62 + ((i * 13) % 5) * 0.1} r={((i * 53) % 60) - 30} color={['#ffc9b0', '#fff4dc', '#ff9d86', '#dccff5'][i % 4]} mode={mode} />; })}<Shell x={34} y={-158} s={2.5} color="#ffb7a5" mode={mode} />
    {mode === 'night' && [[-150, -112], [-60, -132], [40, -170], [120, -96]].map(([a, b], i) => <g key={a} className="op-twinkle" style={{animationDelay: `${-i * 0.6}s`}}><GlowDot x={a} y={b} r={22} color="#c9d8ff" /></g>)}
  </>,
  meadow: ({mode}) => <><Tufts mode={mode} at={[[-180, -190], [-120, -204], [-54, -188], [18, -206], [84, -192], [150, -204], [194, -180], [-196, -120], [190, -112], [-24, -146], [130, -138]]} /><Bench x={-84} y={-122} w={112} mode={mode} /><Bush x={176} y={-150} s={0.8} mode={mode} /><StoneLamp x={6} y={-128} s={0.85} mode={mode} />{mode !== 'day' && [[-150, -222], [-20, -232], [104, -224]].map(([a, b], i) => <path key={a} transform={`translate(${a} ${b})`} d="M0 -9Q1 -1 9 0Q1 1 0 9Q-1 1 -9 0Q-1 -1 0 -9Z" fill="#fff6c8" className="op-twinkle" style={{animationDelay: `${-i}s`}} />)}<Fireflies mode={mode} at={[[-170, -150], [-104, -196], [20, -170], [70, -120], [140, -176], [196, -60], [-190, -50]]} /></>,
  observatory: ({mode}) => {
    const L = lampLevel(mode), a = tone('#fff4e6', mode), b = tone('#dccfd6', mode), d = tone('#7aa7e8', mode), dd = tone('#5a84c8', mode);
    return <>
      <GlowDot x={0} y={-150} r={170} o={L * 0.5} color="#c9d8ff" /><ellipse cy={-84} rx={126} ry={15} {...shade()} /><path d="M-108 -88V-170H108V-88Z" fill={a} /><path d="M50 -88V-170H108V-88Z" fill={b} />
      <path d="M-116 -166A116 112 0 0 1 116 -166Z" fill={d} /><path d="M40 -271A116 112 0 0 1 116 -166H56Q62 -226 40 -271Z" fill={dd} /><rect x={-122} y={-176} width={244} height={15} rx={6} fill={dd} />
      {mode !== 'day' ? <><path d="M-26 -168Q-32 -232 -10 -278L30 -274Q22 -228 26 -168Z" fill="#1a1440" /><g transform="translate(2 -206) rotate(-52)"><rect x={-26} y={-15} width={66} height={30} rx={7} fill={tone(C.gold, mode)} /><rect x={36} y={-20} width={44} height={40} rx={8} fill={tone('#d9942f', mode)} /></g></> : <path d="M-14 -168Q-20 -232 -4 -277M14 -168Q12 -232 14 -277" stroke={dd} strokeWidth={4} fill="none" />}
      <path d="M-20 -88V-128a20 20 0 0 1 40 0V-88Z" fill={pick(mode, '#6d4590', '#4f2f74', '#2a1f55')} />{mode === 'day' && <g>{/* 門上的小木牌：星星還在睡 */}<path d="M-13 -141L0 -150L13 -141" fill="none" stroke={WOOD[mode].dark} strokeWidth={2.5} /><rect x={-24} y={-143} width={48} height={24} rx={5} fill={WOOD[mode].light} stroke={WOOD[mode].dark} strokeWidth={3} /><path d="M-9 -139A9 9 0 1 0 -5 -123A10 10 0 0 1 -9 -139Z" fill="#fff4dc" /><path d="M0 -133h8l-8 9h8M11 -139h6l-6 6h6" fill="none" stroke="#4b2f6e" strokeWidth={2.4} strokeLinecap="round" strokeLinejoin="round" /></g>}{[-68, 68].map((q) => <circle key={q} cx={q} cy={-130} r={14} fill={L ? '#ffe098' : '#8fc7e0'} stroke={dd} strokeWidth={4} />)}
      <StoneLamp x={-164} y={-92} s={0.85} mode={mode} /><Bush x={164} y={-92} s={0.85} mode={mode} />
    </>;
  },
  tidepool: ({mode}) => {
    const w = WATER[mode], s = STONE[mode];
    return <>
      {mode === 'night' && <GlowDot x={0} y={-134} r={170} ry={148} o={0.7} color="#7fd8ff" />}<path d="M-168 -132Q-160 -190 -70 -194Q30 -210 110 -188Q180 -174 170 -126Q150 -78 30 -80Q-150 -74 -168 -132Z" fill={s.c} /><path d="M-148 -134Q-138 -178 -62 -181Q30 -194 100 -176Q158 -164 150 -130Q130 -94 26 -94Q-130 -90 -148 -134Z" fill={w.deep} /><path d="M-116 -136Q-104 -164 -44 -166Q30 -176 84 -160Q122 -150 112 -130Q92 -112 18 -112Q-96 -110 -116 -136Z" fill={w.mid} />
      <path d="M-70 -146h40M20 -130h52M-20 -120h26" stroke={w.light} strokeWidth={5} strokeLinecap="round" opacity={0.8} />{mode === 'night' && [[-90, -136], [-10, -152], [60, -146], [96, -134]].map(([a, b], i) => <circle key={a} cx={a} cy={b} r={5} fill="#b8f4ff" className="op-twinkle" style={{animationDelay: `${-i * 0.5}s`}} />)}
      <Rock x={-158} y={-146} w={74} mode={mode} moss /><Rock x={154} y={-152} w={66} mode={mode} /><Rock x={-20} y={-176} w={52} mode={mode} /><StoneLamp x={192} y={-90} s={0.8} mode={mode} /><Crab x={-112} y={-88} mode={mode} /><Crab x={92} y={-82} mode={mode} />
      <path transform="translate(34 -138)" d="M0 -13L4 -4L13 -3L6 3L8 12L0 7L-8 12L-6 3L-13 -3L-4 -4Z" fill={tone('#ff9d7e', mode)} />
    </>;
  },
  campfire: ({mode}) => {
    const w = WOOD[mode], s = STONE[mode], lit = mode !== 'day';
    return <>
      <Palm x={158} y={-166} s={0.56} sway={3} leaf={LEAF[mode].a} />{[[-118, -128, 8], [118, -124, -8], [0, -176, 0]].map(([a, b, r]) => <g key={a} transform={`translate(${a} ${b}) rotate(${r})`}><ellipse cy={2} rx={52} ry={7} {...shade()} /><rect x={-48} y={-22} width={96} height={22} rx={11} fill={w.mid} /><circle cx={38} cy={-11} r={10} fill={w.light} /><circle cx={38} cy={-11} r={5} fill={w.mid} /></g>)}
      {lit && <GlowDot x={0} y={-120} r={mode === 'night' ? 224 : 130} ry={mode === 'night' ? 134 : 130} o={mode === 'night' ? 1 : 0.7} color="#ff9d4d" />}<ellipse cy={-94} rx={54} ry={15} fill={C.night} opacity={0.3} />{[-48, -28, 0, 28, 48].map((a) => <ellipse key={a} cx={a} cy={-90 + (24 - Math.abs(a)) * 0.35} rx={13} ry={9} fill={s.b} />)}
      <path d="M-28 -92L22 -112M28 -92L-22 -112" stroke={w.dark} strokeWidth={11} strokeLinecap="round" />{lit && <g className="op-ripple"><path d="M0 -172Q34 -136 26 -112Q18 -94 0 -94Q-18 -94 -26 -112Q-32 -134 -12 -146Q-8 -156 0 -172Z" fill="#ff7d3c" /><path d="M2 -146Q20 -124 14 -108Q8 -98 0 -98Q-12 -98 -14 -110Q-14 -122 2 -146Z" fill="#ffd24a" /></g>}
    </>;
  },
  hammock: ({mode}) => {
    const a = tone(C.mint, mode), b = tone('#fff4dc', mode);
    return <>
      <Palm x={-138} y={-120} s={0.98} sway={-4} leaf={LEAF[mode].a} /><Palm x={112} y={-120} s={0.98} sway={4} leaf={LEAF[mode].a} /><ellipse cy={-88} rx={96} ry={10} {...shade(0.16)} />
      <path d="M-128 -176L-88 -148M120 -176L94 -148" stroke={b} strokeWidth={4} /><path d="M-92 -152Q0 -82 98 -152Q84 -106 2 -100Q-80 -106 -92 -152Z" fill={a} /><path d="M-70 -138Q0 -92 76 -138M-50 -128Q0 -100 56 -128" fill="none" stroke={b} strokeWidth={6} /><PaperLamp x={-116} y={-226} mode={mode} /><PaperLamp x={134} y={-226} mode={mode} color={C.gold} /><Bush x={190} y={-170} s={0.8} mode={mode} /><Bush x={-194} y={-176} s={0.8} mode={mode} />
    </>;
  },
  farbench: ({mode}) => <><Rock x={-170} y={-176} w={86} mode={mode} moss /><Rock x={164} y={-184} w={70} mode={mode} moss /><Tufts mode={mode} at={[[-96, -196], [-30, -204], [54, -200], [108, -190], [-186, -110], [190, -116]]} /><g transform="translate(62 -40)">{/* 面向海：看到的是椅背 */}<ellipse rx={86} ry={9} {...shade()} /><path d="M-64 0V-22M64 0V-22" stroke={WOOD[mode].dark} strokeWidth={10} strokeLinecap="round" /><rect x={-80} y={-30} width={160} height={12} rx={5} fill={WOOD[mode].mid} /><path d="M-70 -22V-70M70 -22V-70" stroke={WOOD[mode].dark} strokeWidth={10} strokeLinecap="round" />{[-70, -50].map((y) => <rect key={y} x={-82} y={y} width={164} height={15} rx={6} fill={WOOD[mode].light} stroke={WOOD[mode].dark} strokeWidth={2.5} />)}</g><StoneLamp x={124} y={-116} s={0.9} mode={mode} /></>,
};
export const LIGHT_CELLS = Object.keys(SCENES);
export const LightCell: React.FC<{id: string; mode: P['mode']}> = ({id, mode}) => { const Scene = SCENES[id]; return <Scene mode={mode} />; };
export const LIGHT_SEATS: Record<string, Seat[]> = {
  base: group(0), top: group(2), pier: PIER_SEATS.filter(({y}) => y > -130), shells: [...ground([[-60, -58], [120, -52]]), ...group(1)], 
  // 下一格吊床林的椰子樹長到這格來，前排只有中間看得到人
  meadow: [...bench(-84, -122, 112), ...ground([[64, -104], [152, -106], [-178, -88]]), ...([[-28, -14], [22, -20], [106, -72], [194, -76], [-112, -70]] as const).map(([x, y]) => ({kind: 'stand' as const, x, y}))],
  observatory: group(1), tidepool: group(2),
  campfire: [...bench(-118, -128, 80), ...bench(118, -124, 80), ...bench(0, -176, 80), ...seaward([[-74, -32], [0, -20], [76, -32]], 'ground'), {kind: 'stand', x: -178, y: -40}, {kind: 'stand', x: 180, y: -36, flip: true}],
  hammock: [lying(0, -104), ...ground([[-150, -58], [150, -62]]), ...group(1).slice(0, 5)], farbench: [...seaward([[26, -58], [98, -58]], 'bench'), ...seaward([[-124, -132]]), ...ground([[-120, -66]]), /* 長椅在右下，其他人站左邊和後面 */ ...([[-150, -10], [-90, -24], [-32, -12], [-46, -100], [30, -150]] as const).map(([x, y]) => ({kind: 'stand' as const, x, y}))],
};
export const LIGHT_CLEAR: Record<string, Clear[]> = {
  base: [[-60, -380, 120, 230]], top: [[-64, -300, 128, 160], [-180, -200, 80, 90]], pier: [[-176, -260, 146, 76]], shells: [[-10, -214, 90, 70]], meadow: [[-140, -180, 112, 60]],
  observatory: [[-116, -280, 232, 130]], tidepool: [[-150, -190, 300, 90]], campfire: [[-40, -180, 80, 100]], hammock: [[-92, -156, 190, 60]], farbench: [[-24, -114, 172, 76]],
};
