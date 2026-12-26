/** 溫泉島：10 格場景、整座島與遠景。每格的東西以該格底部中央為原點（一格 425×235） */
import React from 'react';
import {C, ISLAND_THEME, NIGHT_ISLAND_THEME} from './tokens';
import type {GroundKind, TimeOfDay} from './tokens';
import {GroundTile} from './terrain';
import {Ground, Glow, Palm} from './island-base';
import {Octopus} from './characters';
import {Bench, Harbor, Ink, WATER} from './props';
import {useSvgId} from './util';
import {Bamboo, GlowDot, KIT_CSS, LEAF, PaperLamp, Rock, Steam, StoneLamp, WOOD, lampLevel, pick, shade, signBoard, tone} from './kit';
import type {SceneProps} from './kit';
import {Soaker} from './soak';
import {FOOTBATH_X, SAND_MOUNDS, SOAK_SEATS} from './seats';

const Bucket: React.FC<{x: number; y: number; mode: TimeOfDay; towel?: boolean}> = ({x, y, mode, towel}) => {
  const k = WOOD[mode];
  return (
    <g transform={`translate(${x} ${y})`}>
      <ellipse rx={20} ry={5} {...shade()} />
      <path d="M-18 -28H18L14 0Q0 4 -14 0Z" fill={k.light} /><path d="M-16 -18H16M-15 -7H15" stroke={k.dark} strokeWidth={3} /><ellipse cy={-28} rx={18} ry={6} fill={k.mid} /><ellipse cy={-28} rx={13} ry={3.6} fill={k.dark} />
      {towel && <path d="M4 -34H22Q26 -34 25 -28L22 -10H11L13 -28Z" fill={pick(mode, '#fffdf6', '#ffeadd', '#d9d4f4')} />}
    </g>
  );
};
const Cedar: React.FC<{x: number; y: number; s?: number; mode: TimeOfDay}> = ({x, y, s = 1, mode}) => {
  const k = LEAF[mode];
  return (
    <g transform={`translate(${x} ${y}) scale(${s})`}>
      <ellipse rx={38} ry={8} {...shade()} />
      <rect x={-8} y={-34} width={16} height={34} rx={5} fill={WOOD[mode].dark} />
      {[[0, 48], [34, 40], [66, 32], [96, 23]].map(([up, w], i) => (
        <g key={i}>
          <path d={`M0 ${-up - 72}Q${w * 0.55} ${-up - 36} ${w} ${-up - 26}Q0 ${-up - 14} ${-w} ${-up - 26}Q${-w * 0.55} ${-up - 36} 0 ${-up - 72}Z`} fill={i % 2 ? k.a : k.c} />
          <path d={`M0 ${-up - 72}Q${-w * 0.55} ${-up - 36} ${-w} ${-up - 26}Q${-w * 0.4} ${-up - 24} 0 ${-up - 40}Z`} fill={k.b} opacity={0.7} />
        </g>
      ))}
    </g>
  );
};

/* ── 十格的東西 ── */
const CedarPath: React.FC<{mode: TimeOfDay}> = ({mode}) => (
  <>
    <Cedar x={-160} y={-150} s={0.86} mode={mode} /><Cedar x={-86} y={-178} s={0.66} mode={mode} /><Cedar x={164} y={-158} s={0.9} mode={mode} /><Cedar x={98} y={-186} s={0.6} mode={mode} />
    <StoneLamp x={-176} y={-64} mode={mode} /><StoneLamp x={178} y={-50} mode={mode} />
    {mode === 'dusk' && [-70, 20, 110].map((q) => <path key={q} d={`M${q} -210l34 0l-60 190l-34 0Z`} fill="#ffd27a" opacity={0.09} />)}
    <Bench x={14} y={-116} mode={mode} /><Bench x={-98} y={-28} w={78} mode={mode} />
    {[[-44, -30], [62, -74], [128, -22]].map(([a, b], i) => <Steam key={i} x={a} y={b} size={8} mode={mode} delay={i * 1.3} />)}
  </>
);
const Bathhouse: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const k = WOOD[mode], L = lampLevel(mode), win = L > 0 ? '#ffe39a' : k.dark;
  return (
    <>
      <ellipse cy={-58} rx={196} ry={16} {...shade()} />
      <GlowDot x={0} y={-130} r={230} o={L * 0.85} />
      <rect x={112} y={-276} width={24} height={60} rx={4} fill={k.dark} /><rect x={107} y={-280} width={34} height={11} rx={4} fill={k.mid} /><Steam x={124} y={-290} size={17} mode={mode} />
      <rect x={-160} y={-176} width={320} height={118} fill={k.wall} />
      {Array.from({length: 15}, (_, i) => <path key={i} d={`M${-150 + i * 22} -176V-58`} stroke={k.mid} strokeWidth={2} opacity={0.55} />)}
      <rect x={-164} y={-66} width={328} height={10} rx={3} fill={k.dark} />
      {[-134, -92, 66, 108].map((q) => (
        <g key={q}><rect x={q} y={-150} width={28} height={42} rx={6} fill={win} stroke={k.dark} strokeWidth={5} /><path d={`M${q + 14} -150V-108M${q} -129H${q + 28}`} stroke={k.dark} strokeWidth={3} /></g>
      ))}
      <rect x={-52} y={-150} width={104} height={92} rx={6} fill={L > 0 ? '#ffd985' : '#4a2c3e'} />
      {/* 藍布簾：兩片，各畫在中縫兩側 */}
      <rect x={-58} y={-153} width={116} height={8} rx={4} fill={k.dark} />
      {[[-54, -1], [1, 1]].map(([q, s]) => <path key={q} d={`M${q} -147H${q + 53}V-96Q${q + 40} ${-90 + s * 3} ${q + 27} -96Q${q + 13} ${-102 - s * 2} ${q} -96Z`} fill={pick(mode, '#4a78c8', '#5a62a8', '#38539a')} />)}
      <Octopus x={0} y={-101} size={42} />
      <rect x={-13} y={-143} width={26} height={8} rx={4} fill="#fffdf6" /><path d="M6 -143V-135" stroke={C.coral} strokeWidth={2.6} />
      <path d="M-196 -172Q-150 -182 -132 -226Q0 -244 132 -226Q150 -182 196 -172Q100 -160 0 -162Q-100 -160 -196 -172Z" fill={k.roof} />
      <path d="M-132 -226Q0 -244 132 -226L128 -214Q0 -231 -128 -214Z" fill={k.roofHi} />
      {Array.from({length: 11}, (_, i) => <path key={i} d={`M${-120 + i * 24} -222Q${-134 + i * 27} -190 ${-150 + i * 30} -170`} fill="none" stroke={k.roofHi} strokeWidth={3} opacity={0.7} />)}
      <rect x={-46} y={-216} width={92} height={30} rx={8} fill={signBoard(mode)} stroke={k.dark} strokeWidth={4} /><Ink x={0} y={-194} size={21} fill={C.ink}>湯 屋</Ink>
      <PaperLamp x={-178} y={-168} mode={mode} /><PaperLamp x={178} y={-168} mode={mode} />
      <Bucket x={-182} y={-34} mode={mode} towel /><Bucket x={-156} y={-22} mode={mode} /><Bamboo x={186} y={-28} h={96} n={2} mode={mode} />
    </>
  );
};
const Source: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const w = WATER[mode], k = WOOD[mode];
  return (
    <>
      <Bamboo x={-172} y={-160} h={70} mode={mode} />
      <ellipse cx={-16} cy={-84} rx={150} ry={66} {...shade(0.2)} />
      {[[-134, -118, 70], [-76, -150, 84], [4, -158, 96], [78, -138, 74]].map(([a, b, s]) => <Rock key={a} x={a} y={b} w={s} h={s * 0.78} mode={mode} />)}
      <ellipse cx={-16} cy={-96} rx={128} ry={54} fill={w.deep} /><ellipse cx={-16} cy={-100} rx={96} ry={38} fill={w.mid} />
      <path className="op-ripple" d="M-52 -106Q-46 -140 -18 -142Q10 -140 16 -106Q-18 -92 -52 -106Z" fill={w.light} />
      {[[-48, -100, 11], [-18, -118, 14], [14, -96, 9], [-66, -82, 6], [38, -114, 7], [-4, -74, 8]].map(([a, b, r], i) => <circle key={i} className="op-ripple" style={{animationDelay: `${-i * 0.5}s`}} cx={a} cy={b} r={r} fill={w.light} stroke="#fff" strokeWidth={2} opacity={0.85} />)}
      {[[-140, -78, 52], [-106, -48, 62], [-48, -34, 58], [16, -34, 66], [80, -50, 60], [116, -82, 50]].map(([a, b, s]) => <Rock key={a} x={a} y={b} w={s} mode={mode} />)}
      <Steam x={-60} y={-128} size={16} mode={mode} /><Steam x={-10} y={-150} size={21} mode={mode} delay={2} /><Steam x={46} y={-124} size={15} mode={mode} delay={3.4} />
      <g transform="translate(150 -26)">
        <ellipse rx={38} ry={6} {...shade()} /><rect x={-4} y={-44} width={8} height={44} fill={k.dark} />
        <rect x={-48} y={-98} width={96} height={58} rx={9} fill={signBoard(mode)} stroke={k.dark} strokeWidth={5} />
        <Ink x={0} y={-73} size={20} fill="#a81830">很燙</Ink><Ink x={0} y={-51} size={15} fill={C.ink}>不要逞強</Ink>
      </g>
    </>
  );
};
const Stack: React.FC<{x: number; y: number; n: number; mode: TimeOfDay}> = ({x, y, n, mode}) => (
  <g transform={`translate(${x} ${y})`}>
    {Array.from({length: n}, (_, i) => <g key={i}><rect x={-19 + i * 0.8} y={-(i + 1) * 9} width={38 - i * 1.6} height={9.5} rx={4.5} fill={pick(mode, '#fffdf6', '#ffeadd', '#d9d4f4')} /><path d={`M${-19 + i * 0.8} ${-(i + 1) * 9 + 8.5}h${38 - i * 1.6}`} stroke={C.night} strokeWidth={1.4} opacity={0.14} /></g>)}
  </g>
);
const TowelHut: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const k = WOOD[mode], L = lampLevel(mode), white = pick(mode, '#fffdf6', '#ffeadd', '#d9d4f4');
  return (
    <>
      <ellipse cx={-12} cy={-56} rx={150} ry={14} {...shade()} />
      <GlowDot x={-12} y={-118} r={170} o={L * 0.8} />
      <rect x={-132} y={-168} width={240} height={112} fill={k.dark} /><rect x={-124} y={-160} width={224} height={96} fill={L > 0 ? '#c98d5f' : k.mid} opacity={0.9} />
      {[-128, -96, -64].map((q) => <rect key={q} x={-128} y={q} width={232} height={7} rx={3} fill={k.light} />)}
      <Stack x={-96} y={-96} n={3} mode={mode} /><Stack x={-52} y={-96} n={3} mode={mode} /><Stack x={-74} y={-123} n={1} mode={mode} />
      <Stack x={-4} y={-96} n={2} mode={mode} /><Stack x={62} y={-96} n={3} mode={mode} />
      {/* 毛巾捲成的小章魚 */}
      {[-92, -50, -8, 34, 76].map((q) => <g key={q} transform={`translate(${q} -64)`}><circle cy={-13} r={12} fill={white} />{[-10, -3, 4, 11].map((a) => <circle key={a} cx={a - 0.5} cy={-3} r={4.4} fill={white} />)}<path d="M-4 -15v.1M4 -15v.1" stroke={C.ink} strokeWidth={3.4} strokeLinecap="round" /></g>)}
      <rect x={-136} y={-62} width={248} height={9} rx={3} fill={k.light} />
      <path d="M-160 -164Q-118 -176 -100 -212H76Q94 -176 136 -164Q60 -154 -12 -156Q-90 -154 -160 -164Z" fill={k.roof} /><path d="M-100 -212H76L80 -201H-104Z" fill={k.roofHi} />
      <rect x={-58} y={-204} width={92} height={28} rx={8} fill={signBoard(mode)} stroke={k.dark} strokeWidth={4} /><Ink x={-12} y={-183} size={19} fill={C.ink}>毛巾</Ink>
      {/* 曬毛巾的架子 */}
      <path d="M128 -32V-118M196 -32V-118M120 -114H204" stroke={k.dark} strokeWidth={7} strokeLinecap="round" />
      {[132, 166].map((q, i) => <g key={q}><rect x={q} y={-116} width={28} height={i ? 52 : 64} rx={6} fill={white} /><path d={`M${q} ${i ? -78 : -66}h28`} stroke={C.coral} strokeWidth={4} /></g>)}
      <Bucket x={-180} y={-24} mode={mode} towel />
    </>
  );
};
const BigPool: React.FC<{mode: TimeOfDay; guests?: boolean}> = ({mode, guests = false}) => {
  const w = WATER[mode], k = WOOD[mode];
  return (
    <>
      {/* 竹籬笆 */}
      <g>{Array.from({length: 22}, (_, i) => <rect key={i} x={-184 + i * 17} y={-236 - (i % 3) * 3} width={14} height={54 + (i % 3) * 3} rx={6} fill={i % 2 ? k.light : k.mid} />)}<path d="M-188 -224H190M-188 -198H190" stroke={k.dark} strokeWidth={5} strokeLinecap="round" /></g>
      <Bamboo x={-184} y={-168} h={94} n={2} mode={mode} /><Bamboo x={188} y={-166} h={84} n={2} mode={mode} />
      <ellipse cy={-98} rx={204} ry={94} {...shade(0.18)} />
      {[[-170, -136, 60], [-124, -162, 66], [-66, -176, 58], [-12, -184, 52], [30, -182, 46], [76, -176, 68], [134, -158, 62], [176, -128, 52]].map(([a, b, s], i) => <Rock key={a} x={a} y={b} w={s} h={s * (i % 3 === 1 ? 0.72 : 0.56)} moss={i % 3 === 1} mode={mode} />)}
      <ellipse cy={-106} rx={180} ry={78} fill={w.deep} /><ellipse cy={-110} rx={156} ry={62} fill={w.mid} />
      <path d="M-128 -130Q-96 -158 -40 -162M58 -68Q104 -72 134 -94M-120 -76h34M52 -150h40" fill="none" stroke={w.light} strokeWidth={4} strokeLinecap="round" opacity={0.75} />
      {/* 天空的倒影 */}
      {mode === 'dusk' && <g strokeLinecap="round" fill="none"><ellipse cx={20} cy={-128} rx={96} ry={24} fill="#ffc27a" opacity={0.45} /><ellipse cx={4} cy={-98} rx={120} ry={16} fill="#8a4a8c" opacity={0.28} /><path d="M-60 -52h120M-40 -62h80M-20 -72h40M-10 -116h70M-30 -140h46" stroke="#ffd27a" strokeWidth={5} opacity={0.7} /></g>}
      {mode === 'night' && <g><ellipse cx={-10} cy={-118} rx={120} ry={30} fill="#1b2a66" opacity={0.55} /><GlowDot x={58} y={-100} r={34} color="#fff4dc" o={0.8} /><path d="M46 -106h24M40 -99h36M48 -92h20" stroke="#fff4dc" strokeWidth={4} strokeLinecap="round" opacity={0.85} />{[[-140, -92], [-90, -130], [-10, -150], [24, -112], [86, -134], [140, -96], [-52, -108], [132, -66], [8, -82]].map(([a, b], i) => <circle key={i} className="op-twinkle" style={{animationDelay: `${-i * 0.29}s`}} cx={a} cy={b} r={2.4} fill="#fff4dc" />)}</g>}
      {mode === 'night' && [[-112, -104], [-28, -62], [36, -92], [118, -108], [-70, -146], [86, -56]].map(([a, b], i) => <path key={i} className="op-twinkle" style={{animationDelay: `${-i * 0.45}s`}} d={`M${a} ${b - 6}l1.8 4.2l4.2 1.8l-4.2 1.8l-1.8 4.2l-1.8 -4.2l-4.2 -1.8l4.2 -1.8Z`} fill="#fff4dc" />)}
      {/* 竹管出水口 */}
      <g transform="translate(-150 -168)"><rect x={-22} y={-4} width={56} height={13} rx={6} fill={pick(mode, '#8fbf6a', '#8a9466', '#4a6f62')} transform="rotate(14)" /><path className="op-ripple" d="M32 12Q44 26 42 54" fill="none" stroke={w.light} strokeWidth={8} strokeLinecap="round" /><ellipse className="op-ripple" cx={42} cy={58} rx={17} ry={5} fill="none" stroke="#fff" strokeWidth={3} opacity={0.7} /></g>
      {guests && SOAK_SEATS.map((q, i) => <Soaker key={i} x={q.x} y={q.y} scale={q.scale} mode={mode} water={w.light} kind={(['human', 'avatar', 'ai', 'human', 'avatar'] as const)[i]} look={i ? 'short' : 'bob'} color={['#7aa7e8', C.mint, undefined, undefined, C.coral][i]} warm={i === 0 || i === 2 ? -1 : undefined} />)}
      {/* 小黃鴨 */}
      <g transform="translate(-44 -90)"><ellipse rx={14} ry={9} fill={tone('#ffc862', mode)} /><circle cx={8} cy={-10} r={8} fill={tone('#ffc862', mode)} /><path d="M14 -10l9 2l-9 3Z" fill={tone(C.coral, mode)} /><circle cx={10} cy={-12} r={1.8} fill={C.ink} /><path d="M-20 7Q0 13 20 7" fill="none" stroke={w.light} strokeWidth={3} strokeLinecap="round" /></g>
      {[[-180, -92, 46], [-158, -58, 60], [-112, -34, 56], [-62, -20, 50], [-6, -12, 68], [52, -18, 46], [102, -28, 64], [150, -52, 56], [182, -90, 44]].map(([a, b, s], i) => <Rock key={a} x={a} y={b} w={s} h={s * (i % 2 ? 0.5 : 0.42)} moss={i === 1 || i === 6} mode={mode} />)}
      <Steam x={-126} y={-132} size={16} mode={mode} /><Steam x={-18} y={-168} size={19} mode={mode} delay={1.2} /><Steam x={128} y={-128} size={17} mode={mode} delay={2.6} /><Steam x={62} y={-42} size={11} mode={mode} delay={3.6} />
      <Bucket x={188} y={-18} mode={mode} towel /><StoneLamp x={-188} y={-12} s={0.86} mode={mode} />
    </>
  );
};
const Footbath: React.FC<{mode: TimeOfDay; guests?: boolean}> = ({mode, guests = false}) => {
  const k = WOOD[mode], w = WATER[mode];
  const foot = (x: number, y: number, c: string, key: React.Key) => <g key={key}><path d={`M${x} ${y - 30}V${y - 6}`} stroke={c} strokeWidth={11} strokeLinecap="round" /><ellipse cx={x + 1} cy={y - 2} rx={9} ry={6} fill={c} opacity={0.75} /><ellipse className="op-ripple" cx={x} cy={y - 7} rx={15} ry={4} fill="none" stroke={w.light} strokeWidth={2.4} /></g>;
  return (
    <>
      <ellipse cy={-30} rx={200} ry={14} {...shade(0.18)} />
      {/* 長廊屋頂與柱子 */}
      {[-184, 0, 184].map((q) => <rect key={q} x={q - 6} y={-196} width={12} height={108} fill={k.dark} />)}
      <path d="M-208 -194L-186 -224H186L208 -194Q0 -186 -208 -194Z" fill={k.roof} /><rect x={-186} y={-226} width={372} height={9} rx={4} fill={k.roofHi} />
      {[-138, -46, 46, 138].map((q) => <PaperLamp key={q} x={q} y={-192} mode={mode} />)}
      <rect x={-186} y={-112} width={372} height={14} rx={6} fill={k.light} /><rect x={-186} y={-100} width={372} height={8} rx={4} fill={k.dark} />
      {/* 坐墊標出座位；客人只在預覽時畫 */}
      {FOOTBATH_X.map((q) => <rect key={q} x={q - 24} y={-116} width={48} height={11} rx={5.5} fill={pick(mode, C.coral, '#d8606a', '#8c3f66')} />)}
      {guests && ([[-92, C.lilac], [0, '#7aa7e8'], [92, C.mint]] as const).map(([q, c]) => <g key={q} transform={`translate(${q} -108)`}><rect x={-19} y={-34} width={38} height={38} rx={13} fill={tone(c, mode)} /><rect x={-20} y={-68} width={40} height={33} rx={11} fill={tone('#e9e3ff', mode)} /><rect x={-15} y={-63} width={30} height={23} rx={7} fill={tone('#27204f', mode)} /><path d="M-7 -55q3 -5 6 0M3 -55q3 -5 6 0" fill="none" stroke={C.gold} strokeWidth={2.6} strokeLinecap="round" /><rect x={-13} y={-75} width={26} height={9} rx={4.5} fill={tone('#fffdf6', mode)} /></g>)}
      <rect x={-200} y={-84} width={400} height={56} rx={20} fill={k.dark} /><rect x={-189} y={-78} width={378} height={40} rx={15} fill={w.mid} /><rect x={-189} y={-78} width={378} height={14} rx={7} fill={w.deep} />
      {guests && [-104, -80, -12, 12, 80, 104].map((q, i) => foot(q, -48, i < 2 ? '#8f78c8' : i < 4 ? '#5d88c8' : '#4ab8a8', i))}
      <rect x={-200} y={-38} width={400} height={14} rx={7} fill={k.light} />
      <path d="M104 -54h50M-20 -60h28M130 -66h36" stroke={w.light} strokeWidth={4} strokeLinecap="round" />
      <Steam x={-168} y={-72} size={11} mode={mode} /><Steam x={12} y={-74} size={13} mode={mode} delay={1.7} /><Steam x={150} y={-72} size={12} mode={mode} delay={3.1} />
      <Bucket x={-186} y={-4} mode={mode} />
    </>
  );
};
const MilkStall: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const k = WOOD[mode], L = lampLevel(mode), stripe = pick(mode, ['#7aa7e8', '#fff4dc'], ['#6a70b0', '#efc9b8'], ['#3d5c9c', '#bfb0cf']);
  const bottle = (x: number, fill: string, cap: string) => <g key={x} transform={`translate(${x} -92)`}><path d="M-9 0V-22Q-9 -28 -5 -30V-38H5V-30Q9 -28 9 -22V0Z" fill={fill} /><rect x={-6} y={-43} width={12} height={6} rx={2} fill={cap} /><rect x={-9} y={-18} width={18} height={9} fill={C.night} opacity={0.12} /><circle cx={-4} cy={-8} r={1.6} fill="#fff" /><circle cx={4} cy={-24} r={1.3} fill="#fff" /></g>;
  return (
    <>
      <ellipse cy={-36} rx={146} ry={14} {...shade()} />
      <GlowDot x={0} y={-112} r={180} o={L * 0.85} />
      <rect x={-114} y={-190} width={10} height={130} fill={k.dark} /><rect x={104} y={-190} width={10} height={130} fill={k.dark} />
      <rect x={-104} y={-168} width={208} height={76} fill={L > 0 ? '#c98d5f' : k.mid} />
      {[-88, -62, -36, -10, 16, 42].map((q) => bottle(q, '#fffdf6', '#7aa7e8'))}{bottle(68, '#5a3222', '#fff4dc')}
      <rect x={-124} y={-92} width={248} height={14} rx={6} fill={k.light} /><rect x={-118} y={-80} width={236} height={46} rx={6} fill={k.mid} />
      {[-74, -28, 18, 64].map((q) => <path key={q} d={`M${q} -78V-38`} stroke={k.dark} strokeWidth={3} opacity={0.5} />)}
      <rect x={-58} y={-74} width={116} height={32} rx={9} fill="#fffdf6" /><Ink x={0} y={-51} size={20} fill="#3d5c9c">冰牛奶</Ink>
      {Array.from({length: 8}, (_, i) => <path key={i} d={`M${-136 + i * 34} -178L${-112 + i * 28} -222H${-84 + i * 28}L${-102 + i * 34} -178a17 15 0 0 1 -34 0Z`} fill={stripe[i % 2]} />)}
      <Octopus x={0} y={-216} size={40} />
      <g transform="translate(160 -28)"><ellipse rx={24} ry={5} {...shade()} /><rect x={-20} y={-44} width={40} height={44} rx={6} fill={k.light} /><path d="M-20 -30H20M-20 -14H20" stroke={k.dark} strokeWidth={3} />{[-10, 2].map((q) => <rect key={q} x={q} y={-58} width={9} height={16} rx={3} fill="#fffdf6" />)}</g>
      <PaperLamp x={-140} y={-180} mode={mode} /><PaperLamp x={140} y={-180} mode={mode} />
    </>
  );
};
const SandBath: React.FC<{mode: TimeOfDay; guests?: boolean}> = ({mode, guests = false}) => {
  const sand = pick(mode, ['#eec27e', '#ffd99a'], ['#c9836c', '#de9a7a'], ['#665a88', '#7d719c']);
  const mound = (x: number, y: number, kind: 'ai' | 'human' | 'avatar', color?: string) => (
    <g transform={`translate(${x} ${y})`} key={x}>
      <ellipse cx={24} cy={4} rx={76} ry={16} {...shade(0.16)} />
      <path d="M-28 6C-22 -36 16 -34 34 -26C70 -20 92 -12 94 6Q34 16 -28 6Z" fill={sand[0]} /><path d="M-18 -6C-4 -30 26 -28 40 -21C66 -17 80 -10 86 -2Q36 -16 -18 -6Z" fill={sand[1]} />
      {/* 一端的白毛巾枕：客人的頭枕在這裡，沒人時看得出這堆沙可以躺 */}
      <g transform="translate(-36 1) rotate(-12)">
        <ellipse cx={2} cy={13} rx={34} ry={6} {...shade(0.18)} />
        <rect x={-33} y={-13} width={66} height={26} rx={12} fill={pick(mode, '#fffdf6', '#ffeadd', '#e6e2fa')} />
        <path d="M-21 -12V12M-13 -13V13" stroke={pick(mode, C.coral, '#d8606a', '#8c3f66')} strokeWidth={4} />
        <path d="M-30 8Q0 15 30 8" fill="none" stroke={C.night} strokeWidth={2} strokeLinecap="round" opacity={0.16} />
      </g>
      {guests && <g transform="translate(-34 -8) rotate(-12)">
        {kind === 'ai' && <><rect x={-25} y={-38} width={50} height={38} rx={11} fill={tone('#e9e3ff', mode)} /><rect x={-20} y={-33} width={40} height={28} rx={7} fill={tone('#27204f', mode)} /><path d="M-11 -18q4 -7 8 0M3 -18q4 -7 8 0" fill="none" stroke={C.gold} strokeWidth={3} strokeLinecap="round" /><rect x={-14} y={-47} width={28} height={10} rx={5} fill="#fffdf6" /></>}
        {kind === 'avatar' && <><circle cy={-21} r={23} fill={tone(color!, mode)} /><rect x={-17} y={-31} width={34} height={21} rx={10} fill={tone('#2a2440', mode)} stroke={tone('#fffaf0', mode)} strokeWidth={4} /><path d="M-10 -20q3 -6 7 0M3 -20q3 -6 7 0" fill="none" stroke="#9ff3e6" strokeWidth={3} strokeLinecap="round" /><rect x={-14} y={-50} width={28} height={10} rx={5} fill="#fffdf6" /></>}
        {kind === 'human' && <><circle cy={-20} r={21} fill={tone('#f2c09a', mode)} /><path d="M-23 -18Q-27 -46 0 -46Q27 -46 23 -18L18 -22Q17 -32 9 -34Q-6 -30 -15 -34Q-18 -30 -18 -22Z" fill={tone('#5b3a2e', mode)} /><path d="M-11 -18q4 -6 8 0M3 -18q4 -6 8 0" fill="none" stroke={C.ink} strokeWidth={2.6} strokeLinecap="round" /><path d="M-5 -8q5 4 10 0" fill="none" stroke="#c9566a" strokeWidth={2.4} strokeLinecap="round" /><rect x={-13} y={-53} width={26} height={9} rx={4.5} fill="#fffdf6" /></>}
      </g>}
    </g>
  );
  return (
    <>
      <Palm x={-188} y={-150} s={0.72} sway={-3} leaf={LEAF[mode].a} />
      <g transform="translate(122 -112)"><ellipse cy={2} rx={46} ry={8} {...shade()} /><path d="M0 0V-92" stroke={WOOD[mode].dark} strokeWidth={6} strokeLinecap="round" /><path d="M-74 -76Q-60 -126 0 -128Q60 -126 74 -76Q50 -90 37 -76Q18 -90 0 -76Q-18 -90 -37 -76Q-50 -90 -74 -76Z" fill={pick(mode, C.coral, '#d8606a', '#8c3f66')} /><path d="M-18 -82Q-14 -120 0 -128Q14 -120 18 -82Q0 -90 -18 -82Z" fill={pick(mode, '#fff4dc', '#efc9b8', '#bfb0cf')} /></g>
      {SAND_MOUNDS.map(([a, b], i) => mound(a, b, (['avatar', 'ai', 'human'] as const)[i], i ? undefined : C.mint))}
      <Bucket x={168} y={-30} mode={mode} />
      <path d="M118 -20l26 -30" stroke={WOOD[mode].mid} strokeWidth={6} strokeLinecap="round" /><path d="M106 -24Q116 -2 130 -12L124 -30Z" fill={WOOD[mode].light} />
      <Steam x={-10} y={-160} size={9} mode={mode} /><Steam x={132} y={-52} size={10} mode={mode} delay={1.8} /><Steam x={-174} y={-42} size={9} mode={mode} delay={3} />
      <StoneLamp x={188} y={-138} s={0.78} mode={mode} />
    </>
  );
};
const Pavilion: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const k = WOOD[mode], L = lampLevel(mode);
  return (
    <>
      <Bamboo x={-176} y={-120} h={130} mode={mode} /><Bamboo x={-126} y={-168} h={80} n={2} mode={mode} /><Bamboo x={152} y={-170} h={88} mode={mode} />
      <ellipse cx={-22} cy={-58} rx={112} ry={18} {...shade()} />
      <GlowDot x={-22} y={-110} r={140} o={L * 0.75} />
      <ellipse cx={-22} cy={-66} rx={100} ry={20} fill={k.mid} /><ellipse cx={-22} cy={-72} rx={100} ry={20} fill={k.light} />
      {[-104, 54].map((q) => <rect key={q} x={q} y={-168} width={10} height={92} fill={k.dark} />)}
      <Bench x={-22} y={-78} w={96} mode={mode} />
      {[-78, 28].map((q) => <rect key={q} x={q} y={-166} width={8} height={106} fill={k.mid} />)}
      <path d="M-140 -160Q-78 -172 -46 -224Q-22 -236 2 -224Q34 -172 96 -160Q38 -148 -22 -150Q-82 -148 -140 -160Z" fill={pick(mode, '#5b9a78', '#4f7f74', '#2c5660')} />
      {[-70, -22, 26].map((q, i) => <path key={q} d={`M-22 -232Q${(q - 22) / 2} -196 ${q + (i - 1) * 22} -153`} fill="none" stroke={pick(mode, '#3f7c5e', '#38606a', '#1c4650')} strokeWidth={4} />)}
      <circle cx={-22} cy={-234} r={9} fill={C.gold} />
      <PaperLamp x={-22} y={-152} s={0.8} mode={mode} color="#ffc862" />
      {/* 接水的竹筒 */}
      <g transform="translate(138 -40)">
        <ellipse cx={4} cy={2} rx={46} ry={10} {...shade()} /><Rock x={6} y={2} w={60} h={24} mode={mode} />
        <path d="M-24 -4V-44M0 -4V-44" stroke={k.dark} strokeWidth={6} strokeLinecap="round" />
        <rect x={-38} y={-49} width={76} height={13} rx={6} fill={pick(mode, '#8fbf6a', '#8a9466', '#4a6f62')} transform="rotate(-16 -12 -42)" />
        <path d="M46 -102H22" stroke={pick(mode, '#6fa24e', '#6e7850', '#35564e')} strokeWidth={10} strokeLinecap="round" /><path className="op-ripple" d="M24 -96Q20 -84 24 -68" fill="none" stroke={WATER[mode].light} strokeWidth={5} strokeLinecap="round" />
      </g>
      <Steam x={-184} y={-30} size={8} mode={mode} />
    </>
  );
};

const OnsenHarbor: React.FC<{mode: TimeOfDay}> = ({mode}) => <Harbor mode={mode} steam rows={[{time: '14:30', to: '溫泉島', status: '冒煙中', tone: 'mint'}, {time: '15:10', to: '入口島', status: '準時'}]} />;

export type OnsenCellId = 'cedar' | 'bathhouse' | 'source' | 'towels' | 'bigpool' | 'footbath' | 'milk' | 'pier' | 'sandbath' | 'bamboo';
export const ONSEN_CELLS: {id: OnsenCellId; name: string; col: number; row: number; ground: GroundKind; Things: React.FC<{mode: TimeOfDay; guests?: boolean}>}[] = [
  {id: 'cedar', name: '杉木步道', col: 0, row: 0, ground: 'wood', Things: CedarPath},
  {id: 'bathhouse', name: '湯屋大門', col: 1, row: 0, ground: 'stone', Things: Bathhouse},
  {id: 'source', name: '泉源', col: 2, row: 0, ground: 'stone', Things: Source},
  {id: 'towels', name: '毛巾小屋', col: 0, row: 1, ground: 'wood', Things: TowelHut},
  {id: 'bigpool', name: '露天大池', col: 1, row: 1, ground: 'stone', Things: BigPool},
  {id: 'footbath', name: '足湯長廊', col: 2, row: 1, ground: 'wood', Things: Footbath},
  {id: 'milk', name: '牛奶攤', col: 3, row: 1, ground: 'wood', Things: MilkStall},
  {id: 'pier', name: '碼頭', col: 0, row: 2, ground: 'wood', Things: OnsenHarbor},
  {id: 'sandbath', name: '熱沙灘', col: 1, row: 2, ground: 'sand', Things: SandBath},
  {id: 'bamboo', name: '竹林涼亭', col: 2, row: 2, ground: 'grass', Things: Pavilion},
];
/** 一格場景：地面加上東西。(x, y) 是這一格的底部中央 */
export const OnsenCell: React.FC<SceneProps & {id: OnsenCellId; ground?: boolean; guests?: boolean}> = ({x = 0, y = 0, mode = 'day', id, ground = true, guests}) => {
  const c = ONSEN_CELLS.find((q) => q.id === id)!;
  return (
    <g transform={`translate(${x} ${y})`}>
      <style>{KIT_CSS}</style>
      {ground && <GroundTile kind={c.ground} mode={mode} seed={c.col * 7 + c.row * 3 + 1} />}
      <c.Things mode={mode} guests={guests} />
    </g>
  );
};

/** 遠景：從全景看到的溫泉島，原點是島的水面中央（和其他島一樣，可直接放進 <Sea>） */
export const OnsenIsland: React.FC<SceneProps & {scale?: number}> = ({x = 0, y = 0, scale = 1, mode = 'day'}) => {
  const id = useSvgId(), k = mode === 'night' ? NIGHT_ISLAND_THEME : ISLAND_THEME[mode], w = WOOD[mode], L = lampLevel(mode), wt = WATER[mode];
  const win = L > 0 ? '#ffe39a' : w.dark;
  return (
    <g transform={`translate(${x} ${y}) scale(${scale})`}>
      <style>{KIT_CSS}</style><defs><Glow id={`${id}-glow`} /></defs>
      {L > 0 && <ellipse cx={20} cy={-190} rx={440} ry={290} fill={`url(#${id}-glow)`} opacity={L * 0.6} />}
      {/* 整座島頭上那一團白煙 */}
      <Steam x={-70} y={-345} size={44} mode={mode} o={0.95} /><Steam x={60} y={-390} size={56} mode={mode} delay={1.6} /><Steam x={180} y={-330} size={40} mode={mode} delay={3.2} /><Steam x={-190} y={-270} size={30} mode={mode} delay={2.4} />
      <Ground f={0} k={k} palm={false} />
      {[[-262, -82, 0.9], [-216, -96, 1.05], [312, -90, 1], [270, -106, 0.75]].map(([a, b, s]) => <Cedar key={a} x={a} y={b} s={s} mode={mode} />)}
      {/* 湯屋 */}
      <g transform="translate(30 -96)">
        <rect x={76} y={-196} width={22} height={66} fill={w.dark} /><rect x={71} y={-200} width={32} height={10} rx={4} fill={w.mid} />
        <rect x={-126} y={-106} width={252} height={106} fill={w.wall} />
        {[-106, -70, 46, 82].map((q) => <rect key={q} x={q} y={-82} width={24} height={36} rx={5} fill={win} stroke={w.dark} strokeWidth={5} />)}
        <rect x={-32} y={-78} width={64} height={78} rx={5} fill={L > 0 ? '#ffd985' : '#4a2c3e'} />
        {[-34, 2].map((q) => <path key={q} d={`M${q} -80h32v36q-8 6 -16 0q-8 -6 -16 0Z`} fill={pick(mode, '#4a78c8', '#5a62a8', '#38539a')} />)}
        <path d="M-160 -102Q-120 -112 -104 -150H104Q120 -112 160 -102Q80 -92 0 -94Q-80 -92 -160 -102Z" fill={w.roof} />
        <path d="M-72 -148Q-48 -158 -42 -184H42Q48 -158 72 -148Z" fill={w.roof} /><rect x={-104} y={-154} width={208} height={8} rx={3} fill={w.roofHi} /><rect x={-44} y={-188} width={88} height={8} rx={3} fill={w.roofHi} />
        <circle cy={-124} r={18} fill="#fffdf6" /><path d="M-8 -120q-4 -12 8 -13q12 1 8 13M-9 -118h18" fill="none" stroke="#ff7d61" strokeWidth={4} strokeLinecap="round" />
      </g>
      {/* 兩個溫泉池 */}
      {[[-176, -62, 76], [218, -60, 68]].map(([a, b, r]) => <g key={a}><ellipse cx={a} cy={b} rx={r} ry={20} fill={wt.deep} /><ellipse cx={a} cy={b - 2} rx={r * 0.78} ry={13} fill={wt.mid} />{[-1, -0.55, 0.55, 1].map((q) => <Rock key={q} x={a + q * r} y={b + (Math.abs(q) > 0.8 ? 6 : 20)} w={30} mode={mode} />)}<Steam x={a - 14} y={b - 22} size={15} mode={mode} delay={a > 0 ? 2 : 0} /><Steam x={a + 24} y={b - 14} size={11} mode={mode} delay={a > 0 ? 3.5 : 1.4} /></g>)}
      <Steam x={140} y={-308} size={17} mode={mode} delay={0.8} />
      <PaperLamp x={-118} y={-190} s={1.1} mode={mode} /><PaperLamp x={178} y={-190} s={1.1} mode={mode} />
      <path d="M-118 -190V-72M178 -190V-72" stroke={w.dark} strokeWidth={7} />
      <Bamboo x={-312} y={-52} h={110} mode={mode} />
    </g>
  );
};
