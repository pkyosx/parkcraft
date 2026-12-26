/** 夜市島：白天冷清（燈不亮、攤子半收），傍晚燈一顆接一顆亮，夜晚整條街紅通通。場景裡不畫居民 */
import React from 'react';
import {C, ISLAND_THEME, NIGHT_ISLAND_THEME} from './tokens';
import type {GroundKind, TimeOfDay} from './tokens';
import {GroundTile} from './terrain';
import {Ground, Glow} from './island-base';
import {useSvgId} from './util';
import {GlowDot, KIT_CSS, Rock, Steam, WOOD, lampLevel, pick, shade, signBoard, tone} from './kit';
import type {SceneProps} from './kit';
import {Bench, Harbor, Ink, WATER} from './props';
import {Stool} from './kuku';

export const MARKET_CSS = '@keyframes op-light{0%,6%{opacity:.08}18%,90%{opacity:1}100%{opacity:.08}}.op-light{animation:op-light 8s ease-in-out infinite}@keyframes op-swim{50%{transform:translate(14px,-4px)}}.op-swim{animation:op-swim 3.4s ease-in-out infinite}@media(prefers-reduced-motion:reduce){.op-light,.op-swim{animation:none}}';

/** 紅燈籠：(x, y) 是吊掛點。order 是傍晚亮起的先後；不給 order 時跟著時段直接亮滅 */
export const Lantern: React.FC<{x: number; y: number; s?: number; mode: TimeOfDay; order?: number; text?: string}> = ({x, y, s = 1, mode, order, text}) => {
  const lit = mode !== 'day', climb = mode === 'dusk' && order !== undefined;
  const body = (on: boolean) => (
    <>
      <path d="M0 0V8" stroke={C.ink} strokeWidth={2} /><rect x={-10} y={7} width={20} height={6} rx={2} fill={on ? '#6a3f30' : tone('#8a7f86', mode)} />
      <ellipse cy={28} rx={19} ry={17} fill={on ? '#ff5b4d' : tone('#c9a7a7', mode)} />
      {on && <ellipse cy={28} rx={10} ry={12} fill="#ffc862" opacity={0.85} />}
      <path d="M-16 20H16M-19 28H19M-16 36H16" stroke={C.ink} strokeWidth={1} opacity={0.2} /><rect x={-9} y={43} width={18} height={6} rx={2} fill={on ? '#6a3f30' : tone('#8a7f86', mode)} />
      <path d="M0 49v9" stroke={on ? C.gold : tone('#c9a7a7', mode)} strokeWidth={3} strokeLinecap="round" />
      {text && <Ink x={0} y={34} size={16} fill={on ? '#6a1a10' : '#7a5a62'}>{text}</Ink>}
    </>
  );
  return (
    <g transform={`translate(${x} ${y}) scale(${s})`}>
      {climb ? <>{body(false)}<g className="op-light" style={{animationDelay: `${(order % 12) * 0.45}s`}}><GlowDot x={0} y={28} r={56} color="#ff9d52" />{body(true)}</g></>
        : <>{lit && <GlowDot x={0} y={28} r={56} color="#ff9d52" />}{body(lit)}</>}
    </g>
  );
};
/** 一串燈籠：兩端 (x0, y) 到 (x1, y)，中間下垂 */
const LanternString: React.FC<{x0: number; x1: number; y: number; n: number; mode: TimeOfDay; s?: number; from?: number; sag?: number}> = ({x0, x1, y, n, mode, s = 0.7, from = 0, sag = 18}) => (
  <>
    <path d={`M${x0} ${y}Q${(x0 + x1) / 2} ${y + sag * 2} ${x1} ${y}`} fill="none" stroke={C.ink} strokeWidth={2.5} opacity={0.6} />
    {Array.from({length: n}, (_, i) => { const t = (i + 0.5) / n; return <Lantern key={i} x={x0 + (x1 - x0) * t} y={y + sag * 4 * t * (1 - t)} s={s} mode={mode} order={from + i} />; })}
  </>
);
const Poles: React.FC<{xs: number[]; y0: number; y1: number; mode: TimeOfDay}> = ({xs, y0, y1, mode}) => <>{xs.map((q) => <g key={q}><ellipse cx={q} cy={y0} rx={12} ry={4} {...shade()} /><path d={`M${q} ${y0}V${y1}`} stroke={WOOD[mode].dark} strokeWidth={7} strokeLinecap="round" /></g>)}</>;
const Awning: React.FC<{x: number; y: number; n: number; a: string; b: string; mode: TimeOfDay; lit?: boolean}> = ({x, y, n, a, b, mode, lit}) => (
  <g transform={`translate(${x} ${y})`}>{Array.from({length: n}, (_, i) => <path key={i} d={`M${-n * 15 + i * 30} 0L${-n * 12 + i * 24} -36H${-n * 12 + (i + 1) * 24}L${-n * 15 + (i + 1) * 30} 0a15 12 0 0 1 -30 0Z`} fill={lit ? (i % 2 ? b : a) : tone(i % 2 ? b : a, mode)} />)}</g>
);
/** 吃的和金魚是主角：夜晚照白天的顏色畫，不跟著壓暗 */
const food = (hex: string, mode: TimeOfDay) => (mode === 'night' ? hex : tone(hex, mode));
const Bowl: React.FC<{x: number; y: number; mode: TimeOfDay; s?: number}> = ({x, y, mode, s = 1}) => <g transform={`translate(${x} ${y}) scale(${s})`}><path d="M-13 -11H13Q11 0 0 0Q-11 0 -13 -11Z" fill={food('#fffaf0', mode)} /><path d="M-13 -11H13" stroke={food('#3d7ad8', mode)} strokeWidth={3} /></g>;

/* ── 十格 ── */
const LanternStreet: React.FC<{mode: TimeOfDay}> = ({mode}) => (
  <>
    <Poles xs={[-196, 0, 196]} y0={-150} y1={-254} mode={mode} />
    <LanternString x0={-196} x1={0} y={-250} n={4} mode={mode} from={0} /><LanternString x0={0} x1={196} y={-250} n={4} mode={mode} from={4} />
    <Poles xs={[-188, 188]} y0={-40} y1={-156} mode={mode} />
    <LanternString x0={-188} x1={188} y={-152} n={7} mode={mode} from={8} s={0.85} sag={14} />
    {mode === 'night' && [-120, -30, 60, 140].map((q, i) => <ellipse key={q} cx={q} cy={-34 - (i % 2) * 18} rx={44} ry={12} fill="#ff7d61" opacity={0.22} />)}
    <path d="M-150 -40h60M-20 -60h50M90 -34h60" stroke={C.night} strokeWidth={4} strokeLinecap="round" opacity={0.18} />
  </>
);
const Noodles: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const w = WOOD[mode], L = lampLevel(mode), day = mode === 'day';
  return (
    <>
      <ellipse cy={-52} rx={158} ry={16} {...shade()} />
      <GlowDot x={-10} y={-118} r={180} o={L * 0.8} />
      <path d="M-134 -196V-58M118 -196V-58" stroke={w.dark} strokeWidth={10} />
      <rect x={-130} y={-188} width={244} height={78} fill={L > 0 ? '#c98d5f' : w.mid} />
      {/* 碗疊得比人高 */}
      {Array.from({length: 9}, (_, i) => <Bowl key={i} x={-104 + (i % 2) * 3} y={-104 - i * 10} mode={mode} />)}
      {[-60, -30].map((q) => <Bowl key={q} x={q} y={-104} mode={mode} />)}
      {/* 大湯鍋；白天還沒滾 */}
      <g transform="translate(54 -104)"><path d="M-40 -44H40L34 0H-34Z" fill={tone('#8b93a8', mode)} /><ellipse cy={-44} rx={40} ry={9} fill={day ? tone('#6a7088', mode) : '#e8b060'} />{day ? <ellipse cy={-48} rx={42} ry={10} fill={tone('#a9b0c4', mode)} /> : <><Steam x={-12} y={-60} size={15} mode={mode} /><Steam x={16} y={-66} size={18} mode={mode} delay={1.8} /></>}</g>
      {/* 砧板、蔥和菜刀 */}
      <g transform="translate(-6 -106)"><rect x={-22} y={-7} width={44} height={8} rx={3} fill={w.light} />{[-12, -5, 2].map((q) => <circle key={q} cx={q} cy={-10} r={3} fill={tone('#62bf96', mode)} />)}<path d="M8 -14h16v-10h-16Z" fill={tone('#d8dce8', mode)} /><path d="M24 -19h10" stroke={w.dark} strokeWidth={4} strokeLinecap="round" /></g>
      <rect x={-146} y={-106} width={276} height={14} rx={6} fill={w.light} /><rect x={-138} y={-94} width={260} height={46} rx={6} fill={tone('#d8505a', mode)} />
      <path d="M-156 -188L-134 -226H118L140 -188Q-8 -176 -156 -188Z" fill={tone('#8a2f46', mode)} />
      <rect x={-52} y={-224} width={88} height={32} rx={8} fill={signBoard(mode)} stroke={w.dark} strokeWidth={4} /><Ink x={-8} y={-201} size={20} fill="#8a2030">麵　攤</Ink>
      <Lantern x={-156} y={-190} mode={mode} order={1} text="麵" /><Lantern x={142} y={-190} mode={mode} order={2} text="湯" />
      <Stool x={-92} y={-4} mode={mode} color={tone('#ffc862', mode)} /><Stool x={-2} y={-4} mode={mode} color={tone('#6fd9c8', mode)} /><Stool x={88} y={-4} mode={mode} color={tone('#ff7d61', mode)} />
    </>
  );
};
const Goldfish: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const w = WOOD[mode], water = WATER[mode];
  const fish = (x: number, y: number, c: string, flip: number, d: number) => <g key={`${x}${y}`} className="op-swim" style={{animationDelay: `${-d}s`}}><g transform={`translate(${x} ${y}) scale(${flip} 1)`}><ellipse rx={13} ry={7} fill={food(c, mode)} /><path d="M-11 0L-25 -9Q-20 0 -25 9Z" fill={food(c, mode)} /><circle cx={7} cy={-2} r={2} fill={C.ink} /></g></g>;
  return (
    <>
      <Poles xs={[-190, 190]} y0={-96} y1={-224} mode={mode} />
      <LanternString x0={-190} x1={190} y={-220} n={5} mode={mode} from={3} />
      <ellipse cy={-28} rx={182} ry={18} {...shade()} />
      <rect x={-172} y={-134} width={344} height={106} rx={34} fill={w.dark} /><rect x={-160} y={-126} width={320} height={82} rx={28} fill={water.mid} /><rect x={-160} y={-126} width={320} height={26} rx={13} fill={water.deep} />
      <rect x={-172} y={-48} width={344} height={20} rx={9} fill={w.light} />
      {/* 燈籠的倒影和金魚分不出來 */}
      {mode !== 'day' && [[-104, -74], [-8, -96], [92, -70]].map(([a, b], i) => <ellipse key={i} className="op-ripple" cx={a} cy={b} rx={14} ry={7} fill="#ff6a4d" opacity={0.75} />)}
      {fish(-118, -100, '#ff7d61', 1, 0)}{fish(-52, -66, '#ff5b4d', -1, 0.9)}{fish(14, -82, '#ffc862', 1, 1.7)}{fish(64, -106, '#ff7d61', -1, 2.4)}{fish(122, -80, '#fff4dc', 1, 0.5)}
      {/* 紙網 */}
      {[[-126, -48], [-90, -44]].map(([a, b], i) => <g key={a} transform={`translate(${a} ${b}) rotate(${i * 16 - 10})`}><circle r={14} fill="#fff" opacity={0.55} stroke={tone('#e2586a', mode)} strokeWidth={4} /><path d="M0 14v18" stroke={tone('#e2586a', mode)} strokeWidth={5} strokeLinecap="round" /></g>)}
      <g transform="translate(118 -22)"><path d="M-18 -18H18L13 4H-13Z" fill={tone('#7aa7e8', mode)} /><ellipse cy={-18} rx={18} ry={5} fill={water.light} /></g>
      <rect x={-52} y={-166} width={104} height={32} rx={9} fill={signBoard(mode)} stroke={w.dark} strokeWidth={4} /><Ink x={0} y={-143} size={20} fill="#8a2030">撈金魚</Ink>
    </>
  );
};
const Stage: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const w = WOOD[mode], night = mode === 'night', curtain = tone('#c9455f', mode);
  return (
    <>
      <ellipse cy={-40} rx={182} ry={18} {...shade()} />
      {night && <><path d="M-148 -214L-70 -64H30Z" fill="#fff1b8" opacity={0.28} /><path d="M148 -214L70 -64H-30Z" fill="#fff1b8" opacity={0.28} /></>}
      <rect x={-148} y={-206} width={296} height={116} fill={tone('#4b2f6e', mode)} />
      <path d="M-148 -206H-92Q-100 -150 -130 -92H-148ZM148 -206H92Q100 -150 130 -92H148Z" fill={curtain} /><path d="M-160 -214H160V-194q-20 14 -40 0t-40 0t-40 0t-40 0t-40 0t-40 0t-40 0t-40 0Z" fill={curtain} />
      <rect x={-164} y={-94} width={328} height={18} rx={6} fill={w.light} /><rect x={-154} y={-78} width={308} height={40} rx={6} fill={w.mid} />
      {[-112, -56, 0, 56, 112].map((q) => <g key={q}><GlowDot x={q} y={-58} r={20} o={lampLevel(mode)} /><circle cx={q} cy={-58} r={7} fill={lampLevel(mode) > 0 ? '#ffe39a' : tone('#cfc7b0', mode)} /></g>)}
      {/* 麥克風 */}
      <path d="M0 -94V-142" stroke={tone('#d8dce8', mode)} strokeWidth={4} /><ellipse cx={0} cy={-94} rx={16} ry={4} fill={C.ink} opacity={0.5} /><rect x={-7} y={-158} width={14} height={20} rx={7} fill={tone('#8b93a8', mode)} />
      {mode === 'dusk' && <path className="op-ripple" d="M16 -152q12 4 0 12M30 -160q20 10 0 26M-16 -152q-12 4 0 12" fill="none" stroke={C.cream} strokeWidth={3.5} strokeLinecap="round" />}
      {night && <g fill={C.gold}>{[[-62, -150], [58, -132], [40, -168]].map(([a, b], i) => <path key={i} className="op-twinkle" style={{animationDelay: `${-i * 0.6}s`}} d={`M${a} ${b}v-22l14 5v5l-9 -3v17a7 6 0 1 1 -5 -2Z`} />)}</g>}
      <Poles xs={[-190, 190]} y0={-52} y1={-246} mode={mode} />
      <path d="M-190 -240Q0 -206 190 -240" fill="none" stroke={C.ink} strokeWidth={2.5} opacity={0.6} />
      {Array.from({length: 11}, (_, i) => { const t = (i + 0.5) / 11, x = -190 + 380 * t, y = -240 + 68 * t * (1 - t) + 7, on = mode !== 'day'; return <g key={i} className={mode === 'dusk' ? 'op-light' : undefined} style={{animationDelay: `${i * 0.3}s`}}>{on && <GlowDot x={x} y={y} r={18} />}<circle cx={x} cy={y} r={6.5} fill={on ? ['#ffd24a', '#ff7d61', '#9ff3e6'][i % 3] : tone('#b9b3c8', mode)} /></g>; })}
    </>
  );
};
const Square: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const w = WOOD[mode], night = mode === 'night';
  return (
    <>
      <Poles xs={[-194, 194]} y0={-124} y1={-236} mode={mode} />
      <LanternString x0={-194} x1={194} y={-232} n={6} mode={mode} from={2} />
      <ellipse cy={-60} rx={170} ry={22} {...shade()} />
      <Bench x={-70} y={-108} w={104} mode={mode} /><Bench x={74} y={-108} w={104} mode={mode} />
      {[-138, 130].map((q) => <rect key={q} x={q} y={-80} width={10} height={44} fill={w.dark} />)}
      <rect x={-166} y={-100} width={332} height={24} rx={9} fill={w.light} /><rect x={-166} y={-82} width={332} height={9} rx={4} fill={w.dark} />
      {night ? <>{[-130, -84, -30, 24, 76, 124].map((q, i) => <g key={q}><ellipse cx={q} cy={-90 - (i % 2) * 5} rx={19} ry={7} fill="#fffaf0" /><ellipse cx={q} cy={-90 - (i % 2) * 5} rx={11} ry={4} fill="#e4ddf0" /></g>)}<path d="M-104 -96l26 -14M50 -96l22 -18" stroke="#e2b878" strokeWidth={3} strokeLinecap="round" /></>
        : mode === 'dusk' ? <><Bowl x={-110} y={-86} mode={mode} s={1.2} /><Bowl x={-20} y={-90} mode={mode} /><g transform="translate(60 -88)"><path d="M-16 -4H16L12 8H-12Z" fill={tone('#ff7d61', mode)} />{[-7, 2, 9].map((q) => <circle key={q} cx={q} cy={-7} r={5} fill={tone('#c98d5f', mode)} />)}</g><path d="M118 -90l4 -26M126 -90l8 -24" stroke={C.cream} strokeWidth={3} strokeLinecap="round" /></>
          : <path d="M-120 -92h60M40 -90h70" stroke="#fff" strokeWidth={4} strokeLinecap="round" opacity={0.75} />}
      <Bench x={-74} y={-18} w={104} mode={mode} /><Bench x={74} y={-18} w={104} mode={mode} />
    </>
  );
};
const MarketSnacks: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const w = WOOD[mode], L = lampLevel(mode);
  const cup = (x: number, c: string) => <g key={x} transform={`translate(${x} -102)`}><path d="M-13 -36H13L10 0H-10Z" fill={food('#f6dcc0', mode)} /><path d="M-13 -36H13" stroke={food(c, mode)} strokeWidth={5} /><path d="M3 -38L9 -58" stroke={food(c, mode)} strokeWidth={6} strokeLinecap="round" />{[[-5, -6], [3, -8], [-1, -14], [7, -4]].map(([a, b]) => <circle key={`${a}${b}`} cx={a} cy={b} r={3.4} fill="#4a2c28" />)}</g>;
  return (
    <>
      <GlowDot x={-86} y={-118} r={140} o={L * 0.8} /><GlowDot x={100} y={-116} r={130} o={L * 0.8} />
      <g transform="translate(-84 -44)"><ellipse cy={2} rx={100} ry={12} {...shade()} /><path d="M-82 -160V0M82 -160V0" stroke={w.dark} strokeWidth={8} /></g>
      {cup(-128, '#ff7d61')}{cup(-92, '#6fd9c8')}{cup(-56, '#b9a7e8')}
      <rect x={-174} y={-102} width={180} height={58} rx={8} fill={pick(mode, '#6a70c0', '#8188e0', '#8f9cf4')} /><rect x={-180} y={-106} width={192} height={12} rx={6} fill={w.light} />
      <rect x={-134} y={-84} width={100} height={30} rx={8} fill={signBoard(mode)} /><Ink x={-84} y={-63} size={18} fill="#4b2f6e">珍珠奶茶</Ink>
      <GlowDot x={-84} y={-186} r={118} o={L * 0.75} />
      <Awning x={-84} y={-168} n={6} a={pick(mode, '#6a70c0', '#a3a9ff', '#b4c0ff')} b={pick(mode, '#fff4dc', '#fff4dc', '#fffbea')} mode={mode} lit />
      <g transform="translate(102 -38)">
        <ellipse cy={2} rx={74} ry={12} {...shade()} />
        {[-40, 40].map((q) => <g key={q}><circle cx={q} cy={-14} r={15} fill={w.dark} /><circle cx={q} cy={-14} r={5} fill={C.gold} /></g>)}
        <rect x={-62} y={-70} width={124} height={48} rx={8} fill={tone('#e2586a', mode)} />
        <rect x={-56} y={-150} width={112} height={82} rx={8} fill={L > 0 ? '#ffe7a8' : tone('#e8fbf4', mode)} stroke={w.dark} strokeWidth={5} />
        {[[-34, -78], [-12, -80], [12, -77], [34, -82], [-22, -94], [2, -96], [26, -96]].map(([a, b]) => <circle key={`${a}${b}`} cx={a} cy={b} r={10} fill={pick(mode, '#fff1b8', '#ffd45e', '#ffc636')} />)}
        {/* 八種口味的色塊，第八種是問號 */}
        {Array.from({length: 7}, (_, i) => <circle key={i} cx={-42 + i * 12} cy={-136} r={5} fill={tone(['#ff7d61', '#ffc862', '#6fd9c8', '#b9a7e8', '#7aa7e8', '#f4b4bb', '#8fbf6a'][i], mode)} />)}<Ink x={43} y={-130} size={16} fill="#8a2030">？</Ink>
        <path d="M-68 -150Q0 -194 68 -150Z" fill={tone('#e2586a', mode)} /><rect x={-36} y={-60} width={72} height={28} rx={8} fill={signBoard(mode)} /><Ink x={0} y={-40} size={18} fill="#8a2030">爆米花</Ink>
      </g>
      <Poles xs={[10]} y0={-60} y1={-240} mode={mode} /><Lantern x={10} y={-242} mode={mode} order={4} />
    </>
  );
};
const Fortune: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const day = mode === 'day', L = lampLevel(mode), tent = tone('#6d4590', mode), trim = tone('#ffc862', mode);
  return (
    <>
      <ellipse cy={-48} rx={160} ry={18} {...shade()} />
      <GlowDot x={0} y={-110} r={180} o={L * 0.7} color="#c9a8ff" />
      <path d="M0 -262Q-52 -200 -136 -188L-146 -52H146L136 -188Q52 -200 0 -262Z" fill={tent} />
      <path d="M-136 -188q17 20 34 0t34 0t34 0t34 0t34 0t34 0t34 0t34 0" fill="none" stroke={trim} strokeWidth={6} strokeLinecap="round" />
      <circle cy={-264} r={8} fill={trim} />
      <path d="M-74 -52V-170H74V-52Z" fill="#241a48" />
      {[[-74, 1], [74, -1]].map(([q, s]) => <path key={q} d={`M${q} -174h${s * 56}q${-s * 8} 70 ${-s * 56} 122Z`} fill={tone('#a8475a', mode)} />)}
      {/* 桌上的水晶球 */}
      <path d="M-58 -50L-44 -92H44L58 -50Z" fill={tone('#4a5ab0', mode)} />{[-26, 2, 30].map((q) => <circle key={q} cx={q} cy={-68} r={3} fill={trim} />)}
      <rect x={-20} y={-100} width={40} height={11} rx={4} fill={trim} />
      {L > 0 && <GlowDot x={0} y={-122} r={60} color="#c9e4ff" />}
      <circle cy={-122} r={28} fill={day ? tone('#dfe8f4', mode) : '#a9d8ff'} /><path className="op-swim" d="M-18 -120q10 -12 20 -2t18 -4" fill="none" stroke="#fff" strokeWidth={6} strokeLinecap="round" opacity={0.8} /><circle cx={-10} cy={-134} r={6} fill="#fff" />
      {mode === 'dusk' && [-102, 100].map((q) => <g key={q}><rect x={q - 6} y={-74} width={12} height={24} rx={3} fill="#fffaf0" /><GlowDot x={q} y={-84} r={24} /><path className="op-ripple" d={`M${q} -92q7 9 0 14q-7 -5 0 -14Z`} fill={C.gold} /></g>)}
      {mode === 'night' && [[-104, -156], [98, -128], [-116, -92], [112, -172]].map(([a, b], i) => <path key={i} className="op-twinkle" style={{animationDelay: `${-i * 0.5}s`}} d={`M${a} ${b - 9}l3 6l6 3l-6 3l-3 6l-3 -6l-6 -3l6 -3Z`} fill="#fff4dc" />)}
      <rect x={-42} y={-226} width={84} height={30} rx={8} fill={signBoard(mode)} /><Ink x={0} y={-204} size={19} fill="#4b2f6e">占卜</Ink>
      <Lantern x={-166} y={-172} mode={mode} order={5} /><Lantern x={166} y={-172} mode={mode} order={6} /><Poles xs={[-166, 166]} y0={-40} y1={-176} mode={mode} />
    </>
  );
};
const MarketHarbor: React.FC<{mode: TimeOfDay}> = ({mode}) => (
  <>
    <Harbor mode={mode} rows={[{to: ''}, {to: ''}]} />
    <Poles xs={[-190, -40]} y0={-116} y1={-190} mode={mode} />
    <LanternString x0={-190} x1={-40} y={-112} n={3} mode={mode} s={0.55} from={0} sag={8} />
  </>
);
const Mystery: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const w = WOOD[mode], day = mode === 'day', night = mode === 'night', cloth = tone('#4a5ab0', mode);
  return (
    <>
      <ellipse cy={-50} rx={148} ry={18} {...shade()} />
      <GlowDot x={0} y={-112} r={150} o={night ? 0.8 : 0} color="#b9a7ff" />
      <path d="M-112 -190V-52M112 -190V-52" stroke={w.dark} strokeWidth={9} />
      <path d="M-134 -184L-110 -224H110L134 -184Q0 -172 -134 -184Z" fill={tone('#3d2f66', mode)} />
      <rect x={-124} y={-110} width={248} height={16} rx={6} fill={w.light} />
      {night ? (
        <>
          <rect x={-104} y={-184} width={208} height={74} fill="#241a48" />
          {/* 故事：一本翻開的書和飄出來的光點 */}
          <path d="M-42 -116Q-22 -130 0 -118Q22 -130 42 -116V-142Q22 -156 0 -144Q-22 -156 -42 -142Z" fill="#fff4dc" /><path d="M0 -144V-118M-32 -138h22M-32 -129h22M10 -138h22M10 -129h22" stroke="#8a78b0" strokeWidth={2.5} />
          {[[-30, -164], [8, -172], [34, -160], [-58, -148], [60, -138]].map(([a, b], i) => <g key={i} className="op-twinkle" style={{animationDelay: `${-i * 0.45}s`}}><GlowDot x={a} y={b} r={12} /><circle cx={a} cy={b} r={3.2} fill="#ffe39a" /></g>)}
          <rect x={-112} y={-94} width={224} height={42} rx={6} fill={cloth} />
        </>
      ) : (
        <>
          <path d="M-126 -112Q-110 -170 -50 -164Q0 -190 56 -164Q114 -168 126 -112L134 -54Q100 -66 66 -52Q30 -66 0 -52Q-36 -66 -70 -52Q-104 -66 -134 -54Z" fill={cloth} />
          <path d="M-60 -150q-10 40 -4 88M30 -158q10 46 2 92" fill="none" stroke={C.night} strokeWidth={5} strokeLinecap="round" opacity={0.2} />
        </>
      )}
      {day && <><g fill={tone('#ff7d61', mode)}>{[-44, -16].map((q) => <g key={q}><ellipse cx={q} cy={-40} rx={12} ry={8} /><path d={`M${q - 8} -42q8 -10 16 0`} fill="none" stroke={C.cream} strokeWidth={4} /></g>)}</g><Ink x={52} y={-176} size={22} fill={tone('#fff4dc', mode)}>z z</Ink></>}
      {mode === 'dusk' && <><path d="M60 -110q30 -4 34 -30" fill="none" stroke={tone('#f2c09a', mode)} strokeWidth={12} strokeLinecap="round" /><circle cx={94} cy={-142} r={10} fill={tone('#f2c09a', mode)} /><g transform="translate(94 -162)"><rect x={-36} y={-16} width={72} height={30} rx={7} fill={signBoard(mode)} stroke={w.dark} strokeWidth={3} /><Ink x={0} y={6} size={16} fill="#8a2030">準備中</Ink></g></>}
      {night && <><rect x={-68} y={-88} width={136} height={28} rx={8} fill={signBoard(mode)} /><Ink x={0} y={-68} size={16} fill="#4b2f6e">用故事換故事</Ink></>}
      <Lantern x={-140} y={-186} mode={mode} order={9} text="？" /><Lantern x={140} y={-186} mode={mode} order={10} text="？" />
      <Rock x={-182} y={-30} w={40} mode={mode} moss />
    </>
  );
};
const Seawall: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const sea = pick(mode, '#3fa9b3', '#6f3f79', '#16284f'), stone = pick(mode, ['#c8c0d4', '#a89cbc'], ['#b98fb0', '#8d648c'], ['#706296', '#4a3f70']), w = WATER[mode];
  return (
    <>
      {/* 熱鬧在背後 */}
      <LanternString x0={-200} x1={200} y={-252} n={7} mode={mode} s={0.45} from={5} sag={8} />
      <rect x={-212} y={-86} width={425} height={86} fill={sea} />
      {mode === 'dusk' && <><circle cx={0} cy={-58} r={30} fill="#ffe3aa" /><path d="M-40 -30h80M-28 -18h56M-16 -8h32" stroke="#ffc27a" strokeWidth={5} strokeLinecap="round" /></>}
      <path d="M-186 -50h54M60 -34h62M128 -64h40M-112 -20h36" stroke={w.light} strokeWidth={4} strokeLinecap="round" opacity={0.6} />
      {/* 堤防：可以坐也可以躺 */}
      <rect x={-212} y={-140} width={425} height={24} rx={6} fill={stone[0]} /><rect x={-212} y={-122} width={425} height={40} fill={stone[1]} />
      {[-150, -76, -2, 72, 146].map((q) => <path key={q} d={`M${q} -122V-84`} stroke={C.night} strokeWidth={3} opacity={0.25} />)}
      <Bench x={-96} y={-150} w={104} mode={mode} /><Bench x={96} y={-150} w={104} mode={mode} />
      {[[-160, -6, 58], [-92, 0, 44], [120, -4, 62], [182, 0, 42]].map(([a, b, s]) => <Rock key={a} x={a} y={b} w={s} h={s * 0.5} mode={mode} />)}
    </>
  );
};

export type MarketCellId = 'lanterns' | 'noodles' | 'games' | 'stage' | 'square' | 'snacks' | 'fortune' | 'pier' | 'mystery' | 'seawall';
export const MARKET_CELLS: {id: MarketCellId; name: string; col: number; row: number; ground: GroundKind; Things: React.FC<{mode: TimeOfDay}>}[] = [
  {id: 'lanterns', name: '燈籠街', col: 0, row: 0, ground: 'stone', Things: LanternStreet},
  {id: 'noodles', name: '麵攤', col: 1, row: 0, ground: 'stone', Things: Noodles},
  {id: 'games', name: '撈金魚攤', col: 2, row: 0, ground: 'wood', Things: Goldfish},
  {id: 'stage', name: '街頭舞台', col: 0, row: 1, ground: 'wood', Things: Stage},
  {id: 'square', name: '夜市廣場', col: 1, row: 1, ground: 'stone', Things: Square},
  {id: 'snacks', name: '點心攤', col: 2, row: 1, ground: 'stone', Things: MarketSnacks},
  {id: 'fortune', name: '占卜小屋', col: 3, row: 1, ground: 'wood', Things: Fortune},
  {id: 'pier', name: '碼頭', col: 0, row: 2, ground: 'wood', Things: MarketHarbor},
  {id: 'mystery', name: '秘密攤位', col: 1, row: 2, ground: 'grass', Things: Mystery},
  {id: 'seawall', name: '看海堤防', col: 2, row: 2, ground: 'stone', Things: Seawall},
];
export const MarketCell: React.FC<SceneProps & {id: MarketCellId; ground?: boolean}> = ({x = 0, y = 0, mode = 'day', id, ground = true}) => {
  const c = MARKET_CELLS.find((q) => q.id === id)!;
  return (
    <g transform={`translate(${x} ${y})`}>
      <style>{KIT_CSS + MARKET_CSS}</style>
      {ground && <GroundTile kind={c.ground} mode={mode} seed={c.col * 7 + c.row * 3 + 127} />}
      <c.Things mode={mode} />
    </g>
  );
};

/** 遠景：一整排帳篷攤位和燈籠。原點是島的水面中央 */
export const MarketIsland: React.FC<SceneProps & {scale?: number}> = ({x = 0, y = 0, scale = 1, mode = 'day'}) => {
  const id = useSvgId(), k = mode === 'night' ? NIGHT_ISLAND_THEME : ISLAND_THEME[mode], w = WOOD[mode], L = lampLevel(mode);
  return (
    <g transform={`translate(${x} ${y}) scale(${scale})`}>
      <style>{KIT_CSS + MARKET_CSS}</style><defs><Glow id={`${id}-glow`} /></defs>
      {L > 0 && <ellipse cx={20} cy={-170} rx={460} ry={290} fill={`url(#${id}-glow)`} opacity={mode === 'night' ? 0.9 : 0.5} />}
      <Ground f={0} k={k} />
      {/* 牌樓 */}
      <path d="M-44 -96V-276M96 -96V-276" stroke={tone('#a8324a', mode)} strokeWidth={18} />
      <path d="M-92 -276Q26 -318 144 -276Q26 -290 -92 -276Z" fill={w.roof} /><rect x={-60} y={-270} width={172} height={50} rx={10} fill={signBoard(mode)} /><Ink x={26} y={-235} size={32} fill="#8a2030">夜市</Ink>
      {[[-190, '#6a70c0'], [-84, '#d8505a'], [140, '#6d4590'], [238, '#e2a94a']].map(([q, c]) => (
        <g key={q} transform={`translate(${q} -82)`}>
          <path d="M-36 -74V0M36 -74V0" stroke={w.dark} strokeWidth={6} /><rect x={-38} y={-42} width={76} height={42} rx={5} fill={mode === 'night' ? (c as string) : tone(c as string, mode)} />
          {mode === 'night' && <GlowDot x={0} y={-60} r={70} o={0.7} />}
          {L > 0 && <rect x={-32} y={-70} width={64} height={28} fill="#ffd985" opacity={0.9} />}
          <Awning x={0} y={-72} n={3} a={c as string} b="#fff4dc" mode={mode} lit={mode === 'night'} />
        </g>
      ))}
      <LanternString x0={-286} x1={-44} y={-266} n={6} mode={mode} s={0.75} from={0} sag={9} /><LanternString x0={96} x1={312} y={-266} n={6} mode={mode} s={0.75} from={6} sag={9} />
      <path d="M-286 -266V-74M312 -266V-74" stroke={w.dark} strokeWidth={8} strokeLinecap="round" />
    </g>
  );
};
