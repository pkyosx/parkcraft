/** 吹牛島：10 格場景與遠景。正面很氣派，邊緣露出紙板厚度、支架和鷹架 */
import React from 'react';
import {C, ISLAND_THEME, NIGHT_ISLAND_THEME} from './tokens';
import type {GroundKind, TimeOfDay} from './tokens';
import {GroundTile} from './terrain';
import {Ground, Glow, Palm} from './island-base';
import {useSvgId} from './util';
import {GlowDot, KIT_CSS, LEAF, PaperLamp, Rock, WOOD, lampLevel, pick, shade, tone} from './kit';
import type {SceneProps} from './kit';
import {Bench, Harbor, Ink, WATER} from './props';
import {RoundTable, Stool} from './kuku';
import {TABLE_CHAIRS} from './seats';

/** 紙板：face 漆過的正面、raw 紙板原色、edge 切口 */
const CARD = {
  day: {face: '#d9d3ee', face2: '#c6bde4', line: '#a89cd0', raw: '#d2a26c', edge: '#a8784a', gold: '#ffc862'},
  dusk: {face: '#d7a9b4', face2: '#c2929f', line: '#9c6f8a', raw: '#ab7862', edge: '#80554f', gold: '#f2a95c'},
  night: {face: '#8a80b8', face2: '#736aa4', line: '#554c86', raw: '#6b5267', edge: '#473650', gold: '#ffc862'},
};
const stripeOf = (mode: TimeOfDay) => pick(mode, ['#ff7d61', '#fff4dc'], ['#d8606a', '#efc9b8'], ['#8c3f66', '#bfb0cf']);
/** 紙板切口的波浪紋 */
const Corrugated: React.FC<{d: string; mode: TimeOfDay; w?: number}> = ({d, mode, w = 9}) => (
  <><path d={d} fill="none" stroke={CARD[mode].raw} strokeWidth={w} strokeLinejoin="round" /><path d={d} fill="none" stroke={CARD[mode].edge} strokeWidth={w * 0.5} strokeDasharray="3 4" strokeLinejoin="round" /></>
);
/** 紙板背後的木支架：底部中央在 (x, y) */
const Prop: React.FC<{x: number; y: number; h: number; flip?: boolean; mode: TimeOfDay}> = ({x, y, h, flip, mode}) => (
  <g transform={`translate(${x} ${y}) scale(${flip ? -1 : 1} 1)`} stroke={WOOD[mode].mid} strokeWidth={8} strokeLinecap="round">
    <path d={`M0 ${-h}L42 0`} fill="none" /><path d={`M3 ${-h * 0.45}H22`} />
    <rect x={30} y={-10} width={28} height={12} rx={5} fill={CARD[mode].edge} stroke="none" />
  </g>
);
/** 鷹架：左下角在 (x, y) */
const Frame: React.FC<{x: number; y: number; w: number; floors: number; mode: TimeOfDay; lamps?: boolean}> = ({x, y, w, floors, mode, lamps}) => {
  const pole = pick(mode, '#8b93a8', '#8a6f88', '#575a86'), plank = WOOD[mode].light, H = floors * 52, L = lampLevel(mode);
  return (
    <g transform={`translate(${x} ${y})`}>
      {[0, w / 2, w].map((q) => <path key={q} d={`M${q} 0V${-H - 16}`} stroke={pole} strokeWidth={6} strokeLinecap="round" />)}
      {Array.from({length: floors}, (_, i) => {
        const b = -i * 52, t = b - 52;
        return (
          <g key={i}>
            <path d={`M0 ${b - 6}L${w / 2} ${t + 6}M${w / 2} ${b - 6}L${w} ${t + 6}`} stroke={pole} strokeWidth={3} opacity={0.8} />
            <rect x={-8} y={t} width={w + 16} height={9} rx={3} fill={plank} />
            {lamps && [w * 0.25, w * 0.75].map((q) => <g key={q}><GlowDot x={q} y={t + 17} r={24} o={L} /><circle cx={q} cy={t + 15} r={5} fill={L > 0 ? '#ffd24a' : '#cfc7b0'} /></g>)}
          </g>
        );
      })}
    </g>
  );
};
const PaintCan: React.FC<{x: number; y: number; color: string; mode: TimeOfDay; spill?: boolean}> = ({x, y, color, mode, spill}) => (
  <g transform={`translate(${x} ${y})`}>
    {spill && <path d="M6 2Q34 -10 50 2Q62 12 36 12Q20 16 6 8Z" fill={color} />}
    <ellipse rx={18} ry={5} {...shade()} /><rect x={-15} y={-32} width={30} height={32} rx={5} fill={pick(mode, '#cfd3e0', '#c2a8b8', '#8a8cb0')} />
    <ellipse cy={-31} rx={15} ry={5} fill={color} /><path d="M-6 -30Q-6 -16 -3 -16Q0 -16 0 -28" fill={color} /><path d="M-15 -31Q0 -58 15 -31" fill="none" stroke={C.ink} strokeWidth={2.5} opacity={0.5} />
  </g>
);
const Sign: React.FC<{x: number; y: number; w: number; text: string; size?: number; mode: TimeOfDay; r?: number; fill?: string}> = ({x, y, w, text, size = 18, mode, r = 0, fill = '#4b2f6e'}) => (
  <g transform={`translate(${x} ${y}) rotate(${r})`}>
    <rect x={-w / 2} y={-size} width={w} height={size * 1.9} rx={7} fill={pick(mode, '#fff4dc', '#ffe0d0', '#cfc7ea')} stroke={CARD[mode].edge} strokeWidth={4} /><Ink x={0} y={size * 0.32} size={size} fill={fill}>{text}</Ink>
  </g>
);
/** 城牆正面，底部中央在 (0, 0)，寬約 340 */
const Castle: React.FC<{mode: TimeOfDay; side?: boolean}> = ({mode, side = true}) => {
  const k = CARD[mode], L = lampLevel(mode), stripe = stripeOf(mode);
  const tower = (cx: number) => (
    <g key={cx}>
      <path d={`M${cx - 34} 0V-156H${cx - 22}V-142H${cx - 8}V-156H${cx + 8}V-142H${cx + 22}V-156H${cx + 34}V0Z`} fill={k.face} />
      <path d={`M${cx - 26} -156L${cx} -206L${cx + 26} -156Z`} fill={stripe[0]} /><path d={`M${cx} -206V-226`} stroke={C.cream} strokeWidth={4} /><path d={`M${cx + 2} -226L${cx + 28} -219L${cx + 2} -212Z`} fill={k.gold} />
      <rect x={cx - 11} y={-124} width={22} height={34} rx={11} fill={L > 0 ? '#ffe39a' : '#4b2f6e'} />
      {[-34, -60].map((q) => <path key={q} d={`M${cx - 34} ${q}h68`} stroke={k.line} strokeWidth={3} />)}
    </g>
  );
  return (
    <>
      {side && <><Prop x={164} y={-4} h={118} mode={mode} /><Prop x={-164} y={-4} h={92} flip mode={mode} /></>}
      {L > 0 && <GlowDot x={0} y={-130} r={230} o={L * 0.7} />}
      <path d="M-112 0V-108H-92V-126H-66V-108H-40V-126H-14V-108H14V-126H40V-108H66V-126H92V-108H112V0Z" fill={k.face2} />
      {[-30, -62, -92].map((q, i) => <path key={q} d={`M-112 ${q}H112` + [-84, -28, 28, 84].map((a) => `M${a + (i % 2) * 22} ${q}v-30`).join('')} stroke={k.line} strokeWidth={3} fill="none" />)}
      {[-140, 140].map(tower)}
      <path d="M-44 0V-58Q-44 -96 0 -96Q44 -96 44 -58V0Z" fill={L > 0 ? '#ffd985' : '#5a3a7a'} stroke={k.gold} strokeWidth={8} />
      <path d="M0 -92V0" stroke={k.gold} strokeWidth={4} />
      <Corrugated d="M174 -154V-2" mode={mode} w={11} />
      <rect x={-92} y={-176} width={184} height={42} rx={10} fill={stripe[0]} stroke={k.gold} strokeWidth={5} /><Ink x={0} y={-147} size={26} fill="#fff8ea">已經完工</Ink>
      <path d="M-92 -162L-106 -150M92 -162L106 -150" stroke={WOOD[mode].dark} strokeWidth={5} />
    </>
  );
};
const Facade: React.FC<{mode: TimeOfDay}> = ({mode}) => (
  <>
    <ellipse cy={-56} rx={200} ry={18} {...shade()} />
    <g transform="translate(-8 -62)"><Castle mode={mode} /></g>
    <Rock x={-182} y={-22} w={44} mode={mode} />
    <path d="M-130 -34Q0 -16 130 -34" fill="none" stroke={C.ink} strokeWidth={2} opacity={0.4} />{Array.from({length: 9}, (_, i) => <path key={i} d={`M${-112 + i * 28} ${-29 + Math.sin((i / 8) * Math.PI) * 7}l18 0l-9 17Z`} fill={[C.coral, C.gold, C.mint][i % 3]} />)}
    {mode === 'dusk' && <path d="M-60 -90l12 -46l-8 -22M70 -74l-10 -30l14 -28" fill="none" stroke="#ffc862" strokeWidth={4} strokeLinecap="round" />}
  </>
);
const Backstage: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const k = CARD[mode], sky = pick(mode, '#7ab8ee', '#e8918a', '#2c3a7a');
  return (
    <>
      <ellipse cy={-52} rx={196} ry={18} {...shade()} />
      {/* 看到的是紙板的背面 */}
      <path d="M-160 -64V-206H-136V-192H-112V-206H-88V-166H-20V-182H14V-166H48V-64Z" fill={k.raw} />
      <Corrugated d="M-160 -64V-206H-136V-192H-112V-206H-88V-166H-20V-182H14V-166H48V-64" mode={mode} w={6} />
      <path d="M-160 -112H48M-60 -166V-64" stroke={k.edge} strokeWidth={6} opacity={0.7} />
      <Ink x={20} y={-150} size={14} fill={pick(mode, k.edge, k.edge, '#f0e4ee')}>↑ 這面朝上</Ink>
      <Frame x={-146} y={-56} w={132} floors={3} mode={mode} lamps />
      {[0, 1, 2].map((i) => <Sign key={i} x={-78 + i * 4} y={-118 + i * 7} w={112} text="下週完工" mode={mode} r={-6 + i * 5} />)}
      {/* 剛漆好的天空 */}
      <path d="M62 -60V-176H180V-60Z" fill={k.raw} /><path d="M66 -172H176V-116Q150 -96 132 -116Q112 -88 92 -112Q80 -100 66 -108Z" fill={sky} />
      {[[96, -150], [150, -134]].map(([a, b]) => <g key={a} fill="#fff" opacity={0.85}><ellipse cx={a} cy={b} rx={18} ry={8} /><ellipse cx={a + 8} cy={b - 6} rx={10} ry={8} /></g>)}
      <Prop x={180} y={-58} h={96} mode={mode} /><path d="M120 -60l34 -54" stroke={WOOD[mode].mid} strokeWidth={6} strokeLinecap="round" /><rect x={146} y={-130} width={22} height={20} rx={5} fill={sky} transform="rotate(32 157 -120)" />
      <PaintCan x={46} y={-30} color={sky} mode={mode} spill /><PaintCan x={-176} y={-22} color={C.coral} mode={mode} /><PaintCan x={154} y={-16} color={C.gold} mode={mode} />
    </>
  );
};
const Statue: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const bronze = pick(mode, '#4fae98', '#4a8a80', '#326a72'), hi = pick(mode, '#7fd0b8', '#74ab9c', '#4f8c90'), lo = pick(mode, '#35856f', '#356660', '#234c58');
  return (
    <>
      <ellipse cy={-40} rx={120} ry={20} {...shade()} />
      {mode === 'dusk' && <path d="M40 -44Q130 -70 188 -48Q204 -64 206 -40Q204 -18 188 -34Q130 -12 40 -36Z" fill={C.night} opacity={0.3} />}
      <rect x={-86} y={-60} width={172} height={22} rx={7} fill={pick(mode, '#b9abd0', '#97709d', '#55487c')} /><rect x={-70} y={-118} width={140} height={62} rx={8} fill={pick(mode, '#d8cee8', '#b98fb0', '#706296')} />
      <rect x={-58} y={-108} width={116} height={42} rx={6} fill="#4b2f6e" /><Ink x={0} y={-92} size={13} fill="#ffc862">釣過比島還大的魚</Ink>{mode === 'night' && <Ink x={0} y={-74} size={13} fill="#fff4dc">從不睡覺</Ink>}
      {/* 釣客章魚銅像 */}
      <path d="M-30 -118Q-34 -150 -18 -160H18Q34 -150 30 -118Z" fill={bronze} />
      {[-30, -10, 12, 32].map((q) => <circle key={q} cx={q} cy={-122} r={9} fill={bronze} />)}
      <circle cy={-190} r={36} fill={bronze} /><path d="M-28 -206Q-16 -224 8 -222" fill="none" stroke={hi} strokeWidth={8} strokeLinecap="round" />
      <path d="M-13 -190q5 -7 10 0M5 -190q5 -7 10 0M-6 -176q6 5 12 0" fill="none" stroke={lo} strokeWidth={4} strokeLinecap="round" />
      {mode === 'night' ? <g><path d="M-34 -212Q-4 -250 34 -214Q52 -208 62 -186" fill={pick(mode, '#7aa7e8', '#6a70b0', '#3d5c9c')} /><rect x={-36} y={-218} width={70} height={11} rx={5} fill="#cfc7ea" /><circle cx={63} cy={-184} r={8} fill="#cfc7ea" /></g>
        : <g><ellipse cy={-218} rx={40} ry={9} fill={lo} /><path d="M-22 -220Q-20 -244 0 -244Q20 -244 22 -220Z" fill={bronze} /></g>}
      {/* 釣竿和那一隻蝦 */}
      <path d="M26 -148Q76 -184 108 -236" fill="none" stroke={lo} strokeWidth={6} strokeLinecap="round" /><path d="M108 -236V-176" stroke={lo} strokeWidth={2} />
      <g transform="translate(108 -164)"><path d="M-2 -12Q16 -10 12 6Q9 16 -4 14Q4 8 2 2Q-2 -4 -10 -2Q-10 -10 -2 -12Z" fill="#ff9d86" /><path d="M-4 14l-8 6l2 -9ZM-8 -8q-10 -6 -14 -2" fill="#ff9d86" stroke="#ff7d61" strokeWidth={2} /><circle cx={-4} cy={-7} r={2} fill={C.ink} /></g>
      <path d="M-26 -146Q-52 -140 -46 -124" fill="none" stroke={bronze} strokeWidth={12} strokeLinecap="round" />
      <Palm x={-178} y={-138} s={0.66} sway={-2} leaf={LEAF[mode].a} />
      {[-118, 140].map((q) => <g key={q} fill={LEAF[mode].b}><circle cx={q} cy={-36} r={18} /><circle cx={q + 20} cy={-30} r={14} /></g>)}
    </>
  );
};
const BluffSignup: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const w = WOOD[mode], L = lampLevel(mode), stripe = stripeOf(mode);
  return (
    <>
      <ellipse cy={-40} rx={146} ry={20} {...shade()} />
      <Prop x={118} y={-40} h={130} mode={mode} />
      <GlowDot x={0} y={-108} r={170} o={L * 0.75} />
      <path d="M-124 -44V-186Q0 -236 124 -186V-44Z" fill={CARD[mode].face} /><Corrugated d="M124 -186V-44" mode={mode} />
      <rect x={-92} y={-178} width={184} height={84} rx={10} fill={L > 0 ? '#c98d5f' : w.dark} />
      <Sign x={0} y={-162} w={180} text={mode === 'night' ? '保證會贏' : '只剩最後一個位子'} mode={mode} fill="#b8303c" size={mode === 'night' ? 22 : 17} />
      {mode === 'night' && <rect x={-108} y={-143} width={148} height={13} rx={4} fill="#2e1438" />}
      {mode === 'night' && <Ink x={-34} y={-134} size={8} fill="#fff4dc">（保證的是有人會贏，不一定是你）</Ink>}
      <rect x={-136} y={-100} width={272} height={16} rx={7} fill={w.light} /><rect x={-124} y={-86} width={248} height={58} rx={10} fill={stripe[0]} />
      {[-92, -46, 0, 46, 92].map((q) => <path key={q} d={`M${q} -86V-28`} stroke={stripe[1]} strokeWidth={14} opacity={0.6} />)}
      <Sign x={0} y={-56} w={96} text="報名處" mode={mode} />
      {/* 眨一隻眼的櫃台人員 */}
      <g transform="translate(58 -100)"><rect x={-24} y={-40} width={48} height={40} rx={12} fill={tone('#e9e3ff', mode)} /><rect x={-18} y={-34} width={36} height={27} rx={8} fill={tone('#27204f', mode)} /><path d="M-10 -22v4M4 -20q5 -6 10 0" fill="none" stroke={C.gold} strokeWidth={3} strokeLinecap="round" /></g>
      <PaperLamp x={-154} y={-156} mode={mode} /><path d="M-154 -156V-36" stroke={w.dark} strokeWidth={6} />
    </>
  );
};
const Mask: React.FC<{x: number; y: number; color: string; mode: TimeOfDay; s?: number}> = ({x, y, color, mode, s = 1}) => (
  <g transform={`translate(${x} ${y}) scale(${s})`}>
    <path d="M-18 -16Q0 -24 18 -16Q20 8 0 20Q-20 8 -18 -16Z" fill={color} />
    <path d="M-11 -7q4 -5 8 0M3 -7q4 -5 8 0M-10 4Q0 15 10 4" fill="none" stroke={C.ink} strokeWidth={2.6} strokeLinecap="round" />
    {mode === 'dusk' && <g fill="#ff5b6b" opacity={0.55}><circle cx={-11} cy={2} r={4} /><circle cx={11} cy={2} r={4} /></g>}
  </g>
);
const seats = (mode: TimeOfDay) => pick(mode, [C.coral, C.mint, C.gold, '#7aa7e8'], ['#d8606a', '#5fae9f', '#e0a05a', '#6a70b0'], ['#8c3f66', '#3d7f92', '#9a7550', '#3d5c9c']);
const TableSet: React.FC<{mode: TimeOfDay; felt: string; y?: number; children?: React.ReactNode}> = ({mode, felt, y = -40, children}) => {
  const c = seats(mode);
  return (
    <g transform={`translate(0 ${y})`}>
      <Stool x={TABLE_CHAIRS.back[0]} y={TABLE_CHAIRS.back[1]} mode={mode} color={c[0]} /><Stool x={TABLE_CHAIRS.left[0]} y={TABLE_CHAIRS.left[1]} mode={mode} color={c[1]} /><Stool x={TABLE_CHAIRS.right[0]} y={TABLE_CHAIRS.right[1]} mode={mode} color={c[3]} />
      <RoundTable mode={mode} felt={felt} />{children}<Stool x={TABLE_CHAIRS.front[0]} y={TABLE_CHAIRS.front[1]} mode={mode} color={c[2]} />
    </g>
  );
};
const MaskTable: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const w = WOOD[mode], L = lampLevel(mode), colors = ['#fff4dc', '#ffc862', '#f4b4bb', '#9ff3e6', '#b9a7e8', '#ff9d86'];
  return (
    <>
      <path d="M-182 -52V-214M182 -52V-214" stroke={w.dark} strokeWidth={10} strokeLinecap="round" />
      <path d="M-182 -204Q0 -170 182 -204" fill="none" stroke={C.ink} strokeWidth={3} opacity={0.5} />
      {colors.map((c, i) => { const t = (i + 0.5) / 6, x = -182 + 364 * t; return <g key={c}><path d={`M${x} ${-204 + 68 * t * (1 - t)}v14`} stroke={C.ink} strokeWidth={2} opacity={0.5} /><Mask x={x} y={-170 + 68 * t * (1 - t)} color={c} mode={mode} /></g>; })}
      <TableSet mode={mode} felt={pick(mode, '#8768bd', '#73508f', '#4a3a86')}>
        {L > 0 && <GlowDot x={0} y={-72} r={90} o={L} />}
        <g transform="translate(0 -56)"><rect x={-7} y={-28} width={14} height={28} rx={4} fill="#fffdf6" /><path className="op-ripple" d="M0 -46Q9 -34 0 -30Q-9 -34 0 -46Z" fill={C.gold} /></g>
      </TableSet>
    </>
  );
};
const Parrot: React.FC<{x: number; y: number; mode: TimeOfDay}> = ({x, y, mode}) => {
  const asleep = mode === 'night';
  return (
    <g transform={`translate(${x} ${y})`}>
      <path d="M0 0V-84M-18 -84H18M-14 0H14" stroke={WOOD[mode].dark} strokeWidth={6} strokeLinecap="round" />
      <path d="M-6 -86L-20 -62L-2 -80Z" fill="#3d7ad8" /><ellipse cx={0} cy={-104} rx={15} ry={21} fill={pick(mode, '#e2445c', '#c9455f', '#8c3458')} /><path d="M-12 -112Q-22 -98 -8 -86Q0 -98 -2 -112Z" fill={pick(mode, '#3fae8c', '#4a7f7c', '#28606a')} />
      <circle cx={3} cy={-124} r={13} fill={pick(mode, '#e2445c', '#c9455f', '#8c3458')} /><path d="M13 -128Q26 -124 18 -114L12 -118Z" fill={C.gold} />
      {asleep ? <path d="M1 -126q4 4 8 0" fill="none" stroke={C.ink} strokeWidth={2.4} strokeLinecap="round" /> : <circle cx={5} cy={-126} r={3} fill={C.ink} />}
      <g transform="translate(-34 -160)"><path d="M-30 -18H30Q38 -18 38 -10V8Q38 16 30 16H18L26 28L6 16H-30Q-38 16 -38 8V-10Q-38 -18 -30 -18Z" fill="#fffdf6" /><Ink x={0} y={5} size={asleep ? 14 : 17} fill="#b8303c">{asleep ? '騙人…z' : '騙人！'}</Ink></g>
    </g>
  );
};
const TruthTable: React.FC<{mode: TimeOfDay}> = ({mode}) => (
  <>
    <TableSet mode={mode} felt={pick(mode, '#fff4dc', '#f4d3c4', '#b7aed6')}>
      <Ink x={0} y={-54} size={17} fill="#4b2f6e">這裡只說實話</Ink>
    </TableSet>
    <Parrot x={172} y={-58} mode={mode} />
    <g transform="translate(-166 -96)"><ellipse rx={24} ry={7} {...shade()} /><rect x={-18} y={-40} width={36} height={40} rx={8} fill={WOOD[mode].light} /><path d="M-18 -28H18M-18 -12H18" stroke={WOOD[mode].dark} strokeWidth={3} /><path d="M2 -44L18 -72" stroke={C.cream} strokeWidth={6} strokeLinecap="round" /></g>
    <Rock x={-172} y={-22} w={40} mode={mode} />
  </>
);
const BluffSnacks: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const w = WOOD[mode], L = lampLevel(mode), stripe = stripeOf(mode);
  const cup = (x: number, y: number, s: number, c: string) => <g transform={`translate(${x} ${y}) scale(${s})`}><path d="M-13 -40H13L9 0H-9Z" fill={c} /><path d="M-13 -40H13L12 -32H-12Z" fill="#fffdf6" opacity={0.7} /><path d="M2 -40L14 -58" stroke="#fffdf6" strokeWidth={3} strokeLinecap="round" /></g>;
  return (
    <>
      <GlowDot x={-60} y={-120} r={160} o={L * 0.8} />
      <g transform="translate(-72 -48)">
        <ellipse cy={2} rx={110} ry={14} {...shade()} />
        <path d="M-86 -150V0M86 -150V0" stroke={w.dark} strokeWidth={8} />
        <rect x={-94} y={-60} width={188} height={60} rx={8} fill={w.mid} /><rect x={-100} y={-68} width={200} height={13} rx={6} fill={w.light} />
        {cup(-44, -68, 1.5, C.gold)}{cup(2, -68, 0.42, C.coral)}{cup(26, -68, 0.42, C.mint)}{cup(50, -68, 0.42, C.lilac)}
        <Sign x={0} y={-32} w={150} text="全宇宙第一好喝" size={16} mode={mode} />
        {Array.from({length: 7}, (_, i) => <path key={i} d={`M${-105 + i * 30} -138L${-84 + i * 24} -176H${-60 + i * 24}L${-75 + i * 30} -138a15 13 0 0 1 -30 0Z`} fill={stripe[i % 2]} />)}
      </g>
      <g transform="translate(112 -38)">
        <ellipse cy={2} rx={66} ry={12} {...shade()} />
        {[-34, 34].map((q) => <circle key={q} cx={q} cy={-13} r={14} fill={w.dark} />)}<rect x={-54} y={-64} width={108} height={44} rx={8} fill={stripe[0]} />
        <rect x={-46} y={-134} width={92} height={72} rx={8} fill={pick(mode, '#e8fbf4', '#ffe3d6', '#4a4478')} stroke={w.dark} strokeWidth={5} />
        {[[-26, -72], [-6, -74], [16, -72], [30, -76], [-16, -86], [6, -88]].map(([a, b]) => <circle key={`${a}${b}`} cx={a} cy={b} r={10} fill="#fff1b8" />)}
        <path d="M-58 -134Q0 -172 58 -134Z" fill={stripe[0]} /><Sign x={0} y={-44} w={96} text="爆米花" size={17} mode={mode} />
        <Sign x={6} y={-152} w={104} text="今晚最後！" size={13} mode={mode} r={6} fill="#b8303c" />
      </g>
    </>
  );
};
const BluffHarbor: React.FC<{mode: TimeOfDay}> = ({mode}) => (
  <>
    <Harbor mode={mode} rows={[{time: '馬上', to: '吹牛島', status: mode === 'night' ? '還要很久' : '就到', tone: 'gold'}, {time: '馬上', to: '入口島', status: '就到'}]} />
    {/* 等到開始野餐 */}
    <g transform="translate(-112 -92)"><path d="M-46 8L-30 -22H46L32 8Z" fill={stripeOf(mode)[0]} /><path d="M-24 -10H38M-36 -2H34M-8 -22L-22 8M16 -22L4 8" stroke={stripeOf(mode)[1]} strokeWidth={4} opacity={0.7} /><path d="M2 -22Q4 -32 14 -32Q26 -32 28 -20Z" fill="#c98d5f" /><circle cx={-12} cy={-20} r={8} fill={C.coral} /></g>
  </>
);
const DryTable: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const paint = pick(mode, '#4db9b9', '#84477f', '#2f5290'), w = WATER[mode];
  const fish = (x: number, y: number, c: string, flip = 1, swim = false) => <g key={`${x}${y}`} className={swim ? 'op-ripple' : undefined}><g transform={`translate(${x} ${y}) scale(${flip} 1)`}><path d="M-20 0Q-4 -16 14 0Q-4 16 -20 0ZM12 0L26 -10V10Z" fill={c} /><circle cx={-10} cy={-3} r={2.6} fill={C.ink} /></g></g>;
  return (
    <>
      {/* 畫在沙上的海 */}
      <path d="M-188 -130Q-150 -200 -60 -182Q20 -214 108 -186Q200 -184 190 -108Q206 -40 118 -38Q40 -8 -52 -28Q-150 -18 -176 -62Q-204 -92 -188 -130Z" fill={paint} opacity={0.75} />
      <path d="M-150 -150q14 -10 28 0t28 0M58 -164q14 -10 28 0t28 0M-160 -66q14 -10 28 0t28 0M92 -60q14 -10 28 0t28 0" fill="none" stroke="#fff" strokeWidth={4} strokeLinecap="round" opacity={0.65} />
      {fish(-136, -110, C.coral)}{fish(144, -126, C.gold, -1, mode === 'night')}{fish(-96, -44, C.lilac, -1)}{fish(132, -76, C.mint)}
      <TableSet mode={mode} felt={pick(mode, '#2c908b', '#2a737a', '#1f4e68')} />
      {mode === 'dusk' && <path className="op-ripple" d="M-90 -26Q-45 -40 0 -28Q45 -16 90 -30" fill="none" stroke={w.light} strokeWidth={9} strokeLinecap="round" />}
      <Sign x={-168} y={-188} w={96} text="海底牌桌" size={15} mode={mode} r={-5} /><path d="M-168 -172V-146" stroke={WOOD[mode].dark} strokeWidth={6} />
      <PaintCan x={180} y={-18} color={paint} mode={mode} spill />
    </>
  );
};
const Confess: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const k = LEAF[mode], w = WOOD[mode];
  return (
    <>
      <ellipse cx={-48} cy={-56} rx={106} ry={20} {...shade()} />
      <path d="M-116 -52Q-92 -70 -90 -110L-92 -176H-8L-10 -110Q-8 -70 20 -52Q-12 -44 -50 -54Q-84 -44 -116 -52Z" fill={w.mid} />
      <path d="M-82 -168V-92M-22 -160V-108" stroke={w.dark} strokeWidth={5} strokeLinecap="round" />
      {[[-116, -188, 52], [8, -186, 50], [-70, -224, 58], [-6, -232, 40], [-128, -228, 36]].map(([a, b, r], i) => <circle key={a} cx={a} cy={b} r={r} fill={i % 2 ? k.b : k.a} />)}
      <ellipse cx={-50} cy={-120} rx={24} ry={29} fill={w.dark} /><ellipse cx={-50} cy={-118} rx={17} ry={22} fill={C.night} />
      {(mode === 'night' ? [[-56, -124], [-44, -110], [-14, -140], [-92, -98], [6, -102]] : [[-54, -116]]).map(([a, b], i) => <g key={i} className="op-twinkle" style={{animationDelay: `${-i * 0.5}s`}}>{mode !== 'day' && <GlowDot x={a} y={b} r={16} />}<circle cx={a} cy={b} r={3.6} fill={mode === 'day' ? '#fff4dc' : '#e8ff9a'} /></g>)}
      <Bench x={104} y={-34} w={104} mode={mode} />
      {mode === 'dusk' && <path d="M14 -128q22 -10 40 0t40 0" fill="none" stroke="#fff4dc" strokeWidth={4} strokeLinecap="round" opacity={0.7} />}
      <Rock x={-166} y={-28} w={48} mode={mode} moss /><Rock x={-132} y={-16} w={30} mode={mode} />
    </>
  );
};

export type BluffCellId = 'facade' | 'scaffold' | 'statue' | 'signup' | 'masktable' | 'truthtable' | 'snacks' | 'pier' | 'drytable' | 'confess';
export const BLUFF_CELLS: {id: BluffCellId; name: string; col: number; row: number; ground: GroundKind; Things: React.FC<{mode: TimeOfDay}>}[] = [
  {id: 'facade', name: '豪華大門', col: 0, row: 0, ground: 'stone', Things: Facade},
  {id: 'scaffold', name: '鷹架後台', col: 1, row: 0, ground: 'wood', Things: Backstage},
  {id: 'statue', name: '傳說銅像', col: 2, row: 0, ground: 'grass', Things: Statue},
  {id: 'signup', name: '報名處', col: 0, row: 1, ground: 'wood', Things: BluffSignup},
  {id: 'masktable', name: '面具牌桌', col: 1, row: 1, ground: 'grass', Things: MaskTable},
  {id: 'truthtable', name: '真心牌桌', col: 2, row: 1, ground: 'grass', Things: TruthTable},
  {id: 'snacks', name: '點心攤', col: 3, row: 1, ground: 'sand', Things: BluffSnacks},
  {id: 'pier', name: '碼頭', col: 0, row: 2, ground: 'wood', Things: BluffHarbor},
  {id: 'drytable', name: '海底牌桌', col: 1, row: 2, ground: 'sand', Things: DryTable},
  {id: 'confess', name: '說實話的樹洞', col: 2, row: 2, ground: 'grass', Things: Confess},
];
export const BluffCell: React.FC<SceneProps & {id: BluffCellId; ground?: boolean}> = ({x = 0, y = 0, mode = 'day', id, ground = true}) => {
  const c = BLUFF_CELLS.find((q) => q.id === id)!;
  return (
    <g transform={`translate(${x} ${y})`}>
      <style>{KIT_CSS}</style>
      {ground && <GroundTile kind={c.ground} mode={mode} seed={c.col * 7 + c.row * 3 + 83} />}
      <c.Things mode={mode} />
    </g>
  );
};

/** 遠景。view：front 從正面看很氣派；side 繞到側面，看得出是紙板和鷹架。原點是島的水面中央 */
export const BluffIsland: React.FC<SceneProps & {scale?: number; view?: 'front' | 'side'}> = ({x = 0, y = 0, scale = 1, mode = 'day', view = 'front'}) => {
  const id = useSvgId(), k = mode === 'night' ? NIGHT_ISLAND_THEME : ISLAND_THEME[mode], c = CARD[mode], w = WOOD[mode], L = lampLevel(mode);
  return (
    <g transform={`translate(${x} ${y}) scale(${scale})`}>
      <style>{KIT_CSS}</style><defs><Glow id={`${id}-glow`} /></defs>
      {L > 0 && <ellipse cx={20} cy={-210} rx={430} ry={300} fill={`url(#${id}-glow)`} opacity={L * 0.55} />}
      <Ground f={0} k={k} />
      {view === 'front' ? (
        <g transform="translate(30 -92) scale(1.42)">
          <Castle mode={mode} side={false} />
        </g>
      ) : (
        <g transform="translate(20 -88)">
          {/* 側面：城牆只是一片薄板，後面全是支架和鷹架 */}
          <path d="M-84 0V-238H-70V-224H-58V-290L-44 -318L-34 -292V-238H-22V0Z" fill={c.face} opacity={0.96} />
          <path d="M-22 -238L-8 -232V-4L-22 0Z" fill={c.raw} /><Corrugated d="M-15 -234V-4" mode={mode} />
          <path d="M-44 -318V-340" stroke={C.cream} strokeWidth={5} /><path d="M-42 -340L-12 -332L-42 -322Z" fill={c.gold} />
          <Frame x={14} y={-2} w={150} floors={4} mode={mode} lamps />
          <path d="M-12 -190L92 -2M-12 -100L42 -2" stroke={w.mid} strokeWidth={11} strokeLinecap="round" />
          <Sign x={90} y={-134} w={130} text="下週完工" size={24} mode={mode} r={-6} />
          <PaintCan x={-128} y={6} color={C.coral} mode={mode} spill /><PaintCan x={196} y={4} color={C.gold} mode={mode} />
        </g>
      )}
      {view === 'front' && <><Flag2 x={-246} mode={mode} color={C.coral} /><Flag2 x={318} mode={mode} color={C.mint} /></>}
    </g>
  );
};
const Flag2: React.FC<{x: number; color: string; mode: TimeOfDay}> = ({x, color, mode}) => (
  <g transform={`translate(${x} -78)`}><path d="M0 0V-132" stroke={WOOD[mode].dark} strokeWidth={8} strokeLinecap="round" /><path d="M3 -132Q28 -142 58 -118Q28 -112 3 -96Z" fill={color} /></g>
);
