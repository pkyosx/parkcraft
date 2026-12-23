/** 入口島：10 格場景（不含地面）與居民站位。原點在格子底部中央 */
import React from 'react';
import {C} from './tokens';
import {Palm} from './island-base';
import {GlowDot, LEAF, PaperLamp, Rock, STONE, StoneLamp, WOOD, lampLevel, pick, shade, tone} from './kit';
import {Bench, Ink, WATER} from './props';
import {Bush, Jetty, Juices, PIER_SEATS, Parasol, Stall, bench, ground, group, seaward} from './scenery';
import type {Clear, P, Seat} from './scenery';

const BULBS = [C.coral, C.gold, C.mint, C.lilac];
/** 掛滿燈的大拱門，底部中央在 (x, y)，寬約 330、高約 250 */
export const Arch: React.FC<P & {x: number; y: number; s?: number}> = ({x, y, s = 1, mode}) => {
  const L = lampLevel(mode), k = pick(mode, ['#8768bd', '#6d4590', '#a88ad6'], ['#6a4594', '#4f2f74', '#8f66b4'], ['#473684', '#33255f', '#6a55aa']);
  return (
    <g transform={`translate(${x} ${y}) scale(${s})`}>
      <GlowDot x={0} y={-150} r={230} o={L * 0.7} /><ellipse cx={-130} rx={44} ry={9} {...shade()} /><ellipse cx={130} rx={44} ry={9} {...shade()} />
      <path d="M-160 0V-130A160 118 0 0 1 160 -130V0H100V-122A100 66 0 0 0 -100 -122V0Z" fill={k[0]} /><path d="M100 0V-122A100 66 0 0 0 -100 -122V0H-112V-124A112 76 0 0 1 112 -124V0Z" fill={k[1]} />
      {[-130, 130].map((a) => <g key={a}><rect x={a - 38} y={-14} width={76} height={14} rx={5} fill={k[1]} /><path d={`M${a - 24} -34V-96M${a + 8} -34V-96`} stroke={k[2]} strokeWidth={5} strokeLinecap="round" opacity={0.6} /></g>)}
      <rect x={-124} y={-222} width={248} height={70} rx={22} fill={tone('#fff4dc', mode)} stroke={k[1]} strokeWidth={7} /><Ink x={0} y={-181} size={40} fill="#4b2f6e">八爪樂園</Ink><Ink x={0} y={-160} size={16} fill="#7353a6">ParkCraft</Ink>
      {Array.from({length: 17}, (_, i) => { const a = Math.PI * (1 - i / 16), px = Math.cos(a) * 148, py = -130 - Math.sin(a) * 106; return <g key={i}><GlowDot x={px} y={py} r={20} o={L} /><circle cx={px} cy={py} r={5.5} fill={L ? '#fff3b0' : tone(BULBS[i % 4], mode)} className={L ? 'op-twinkle' : undefined} style={{animationDelay: `${-i * 0.37}s`}} /></g>; })}
      {[-160, 160].map((a, i) => <g key={a}><path d={`M${a * 0.94} -196V-262`} stroke={k[1]} strokeWidth={6} strokeLinecap="round" /><path d={`M${a * 0.94} -262l38 12l-38 14Z`} fill={tone(i ? C.mint : C.coral, mode)} /></g>)}
    </g>
  );
};
const Gull: React.FC<P & {x: number; y: number}> = ({x, y, mode}) => <g transform={`translate(${x} ${y})`}><path d="M-3 0v-8M5 0v-8" stroke="#ffb347" strokeWidth={2.6} /><path d="M-22 -14Q-12 -8 6 -7Q18 -9 18 -20Q18 -32 8 -32Q-2 -32 -4 -22Q-12 -20 -22 -14Z" fill={tone('#ffffff', mode)} /><path d="M-22 -14Q-10 -22 4 -17Q-6 -9 -22 -14Z" fill={tone('#a9b4cc', mode)} />{mode === 'day' ? <circle cx={11} cy={-25} r={2} fill={C.ink} /> : <path d="M8 -25q3 2 6 0" stroke={C.ink} strokeWidth={1.8} fill="none" />}<path d="M17 -25l10 3l-10 3Z" fill="#ffb347" /></g>;
const Case: React.FC<P & {x: number; y: number; w: number; h: number; color: string; r?: number; octo?: boolean}> = ({x, y, w, h, color, r = 0, octo, mode}) => (
  <g transform={`translate(${x} ${y}) rotate(${r})`}><path d={`M${-w * 0.2} ${-h}v-10h${w * 0.4}v10`} fill="none" stroke={WOOD[mode].dark} strokeWidth={5} strokeLinejoin="round" /><rect x={-w / 2} y={-h} width={w} height={h} rx={9} fill={tone(color, mode)} /><path d={`M${-w * 0.28} ${-h}v${h}M${w * 0.28} ${-h}v${h}`} stroke={C.night} strokeWidth={5} opacity={0.2} /><path d={`M${-w * 0.28 - 4} ${-h * 0.5}h8M${w * 0.28 - 4} ${-h * 0.5}h8`} stroke={C.gold} strokeWidth={6} />
    {octo && <g transform={`translate(0 ${-h * 0.5})`} fill="#fff4dc"><circle cy={-3} r={9} /><path d="M-9 0v9M-3 2v10M3 2v10M9 0v9" stroke="#fff4dc" strokeWidth={4} strokeLinecap="round" /></g>}</g>
);
const Telescope: React.FC<P & {x: number; y: number; s?: number}> = ({x, y, s = 1, mode}) => <g transform={`translate(${x} ${y}) scale(${s})`}><ellipse rx={30} ry={7} {...shade()} /><path d="M0 -62L-22 0M0 -62L22 0M0 -62V-4" stroke={WOOD[mode].dark} strokeWidth={6} strokeLinecap="round" /><g transform="translate(0 -70) rotate(-20)"><rect x={-34} y={-10} width={56} height={20} rx={5} fill={tone(C.gold, mode)} /><rect x={18} y={-14} width={30} height={28} rx={6} fill={tone('#d9942f', mode)} /><rect x={-46} y={-7} width={14} height={14} rx={3} fill={C.ink} /></g></g>;
export {Telescope};

const SCENES: Record<string, React.FC<P>> = {
  breeze: ({mode}) => {
    const w = WOOD[mode], L = lampLevel(mode);
    return <>
      <path d="M-206 -206H206M-206 -178H206" stroke={w.mid} strokeWidth={8} strokeLinecap="round" />{[-200, -100, 0, 100, 200].map((a) => <g key={a}><rect x={a - 7} y={-224} width={14} height={72} rx={5} fill={w.dark} /><GlowDot x={a} y={-232} r={46} o={L} /><circle cx={a} cy={-230} r={8} fill={L ? '#ffe98f' : tone('#fff4dc', mode)} /></g>)}
      <Gull x={48} y={-210} mode={mode} /><Bench x={-104} y={-112} w={104} mode={mode} /><Bench x={112} y={-120} w={104} mode={mode} />
    </>;
  },
  arch: ({mode}) => <><Arch x={0} y={-92} s={0.98} mode={mode} /><Bush x={-190} y={-84} s={0.8} mode={mode} /><Bush x={190} y={-84} s={0.8} mode={mode} /></>,
  belltower: ({mode}) => {
    const L = lampLevel(mode), a = tone('#fff8ea', mode), b = tone('#e2d3c8', mode), roof = tone('#7353a6', mode);
    return <>
      <GlowDot x={0} y={-170} r={150} o={L * 0.5} /><ellipse cy={-88} rx={82} ry={14} {...shade()} />
      <path d="M-52 -92L-44 -252H44L52 -92Z" fill={a} /><path d="M14 -92L12 -252H44L52 -92Z" fill={b} /><rect x={-60} y={-102} width={120} height={14} rx={5} fill={b} />
      <rect x={-54} y={-262} width={108} height={14} rx={5} fill={roof} /><path d="M-38 -262V-300H38V-262Z" fill={b} /><path d="M-24 -262V-280a24 18 0 0 1 48 0V-262Z" fill={pick(mode, '#4b2f6e', '#3a1f45', '#1a1440')} /><path d="M-13 -268Q-12 -290 0 -290Q12 -290 13 -268Z" fill={tone(C.gold, mode)} /><circle cy={-266} r={4} fill="#d9942f" /><path d="M-50 -298L0 -352L50 -298Z" fill={roof} />
      <circle cy={-214} r={27} fill={L ? '#ffe9a8' : tone('#ffffff', mode)} stroke={tone(C.gold, mode)} strokeWidth={6} /><path d="M0 -214V-231M0 -214L11 -208" stroke={C.ink} strokeWidth={4} strokeLinecap="round" />
      {[-152].map((q) => <path key={q} d={`M-13 ${q + 24}V${q}a13 13 0 0 1 26 0V${q + 24}Z`} fill={L ? '#ffd98a' : tone('#8fa3d8', mode)} />)}
      <StoneLamp x={-140} y={-96} s={0.9} mode={mode} /><StoneLamp x={140} y={-96} s={0.9} mode={mode} /><Bush x={-190} y={-120} s={0.8} mode={mode} />
    </>;
  },
  wall: ({mode}) => {
    const w = WOOD[mode], notes = ['#fff8ea', '#ffe08a', '#bfe9df', '#ffc7bb', '#dccff5'], L = lampLevel(mode);
    return <>
      <ellipse cy={-94} rx={196} ry={13} {...shade()} /><rect x={-186} y={-222} width={372} height={128} rx={10} fill={w.mid} /><rect x={-196} y={-234} width={392} height={20} rx={8} fill={w.roof} /><path d="M-172 -96V-216M172 -96V-216" stroke={w.dark} strokeWidth={11} />
      {Array.from({length: 24}, (_, i) => { const c = i % 8, r = Math.floor(i / 8), x = -138 + c * 39 + (r % 2) * 7, y = -192 + r * 35; return <g key={i} transform={`translate(${x} ${y}) rotate(${((i * 37) % 17) - 8})`}><rect x={-15} y={-14} width={30} height={28} rx={2} fill={tone(notes[(i * 3) % 5], mode)} />{i === 11 ? <g fill="#7353a6"><circle cy={-3} r={6} /><path d="M-6 0v7M-2 1v8M2 1v8M6 0v7" stroke="#7353a6" strokeWidth={2.4} strokeLinecap="round" /></g> : <path d="M-9 -5H9M-9 1H6M-9 7H2" stroke={C.ink} strokeWidth={1.8} opacity={0.45} />}<circle cy={-13} r={2.6} fill={tone(C.coral, mode)} /></g>; })}
      <rect x={-68} y={-262} width={136} height={38} rx={12} fill="#4b2f6e" stroke={w.light} strokeWidth={4} /><Ink x={0} y={-235} size={24} fill="#fff4dc">留言牆</Ink>{L > 0 && [-130, 130].map((a) => <PaperLamp key={a} x={a} y={-218} s={0.8} mode={mode} color={C.gold} />)}
    </>;
  },
  plaza: ({mode}) => {
    const w = WATER[mode], s = STONE[mode], L = lampLevel(mode), drop = pick(mode, '#ffffff', '#ffe3d6', '#dbe8ff');
    return <>
      <Bench x={-162} y={-138} w={82} mode={mode} /><Bench x={162} y={-138} w={82} mode={mode} />
      <StoneLamp x={-104} y={-168} s={0.8} mode={mode} /><StoneLamp x={104} y={-168} s={0.8} mode={mode} /><GlowDot x={0} y={-120} r={150} o={L * 0.7} color="#9fd8ff" /><ellipse cy={-88} rx={112} ry={30} {...shade(0.16)} /><path d="M-106 -112V-96A106 27 0 0 0 106 -96V-112Z" fill={s.c} /><ellipse cy={-112} rx={106} ry={27} fill={s.b} /><ellipse cy={-113} rx={92} ry={21} fill={w.deep} /><ellipse cy={-111} rx={66} ry={13} fill={w.mid} />
      <path d="M-10 -112L-7 -168H7L10 -112Z" fill={s.a} /><ellipse cy={-168} rx={38} ry={10} fill={s.b} /><ellipse cy={-170} rx={31} ry={6.5} fill={w.light} />
      <g transform="translate(0 -174)" fill={tone('#a58be0', mode)}><circle cy={-20} r={17} /><path d="M-15 -14Q-20 0 -12 2M-6 -8Q-9 4 -3 4M6 -8Q9 4 3 4M15 -14Q20 0 12 2" stroke={tone('#a58be0', mode)} strokeWidth={6} strokeLinecap="round" fill="none" /><circle cx={-6} cy={-21} r={2.4} fill={C.ink} /><circle cx={6} cy={-21} r={2.4} fill={C.ink} /></g>
      <path d="M-30 -168Q-62 -178 -66 -116M30 -168Q62 -178 66 -116M-16 -200Q-48 -226 -52 -166M16 -200Q48 -226 52 -166" fill="none" stroke={drop} strokeWidth={5} strokeLinecap="round" strokeDasharray="13 8" opacity={0.85} />
      {[[-62, -122], [64, -120], [-20, -104], [26, -106]].map(([a, b], i) => <circle key={a} cx={a} cy={b} r={4} fill={drop} className="op-twinkle" style={{animationDelay: `${-i * 0.6}s`}} />)}
    </>;
  },
  juice: ({mode}) => <><Stall x={-26} w={252} name="果汁吧" color={C.gold} mode={mode}><Juices colors={[C.coral, C.gold, C.mint, C.octo, '#ff9d86', C.gold, C.mint]} /></Stall>{[-120, -72, -24, 24, 72].map((a, i) => <PaperLamp key={a} x={a} y={-206} s={0.62} mode={mode} color={i % 2 ? C.mint : C.coral} />)}<Palm x={168} y={-124} s={0.62} sway={4} leaf={LEAF[mode].a} /></>,
  jail: ({mode}) => {
    const s = STONE[mode], L = lampLevel(mode), bar = pick(mode, '#4a4560', '#3a2f4c', '#15122e');
    return <>
      <GlowDot x={0} y={-140} r={140} o={L * 0.5} /><ellipse cy={-70} rx={138} ry={15} {...shade()} />
      <path d="M-122 -72V-196Q-122 -240 0 -244Q122 -240 122 -196V-72Z" fill={s.b} /><path d="M66 -72V-236Q122 -226 122 -196V-72Z" fill={s.a} /><path d="M-116 -110H-70M-60 -92H-30M-104 -150H-82M74 -98H112M-96 -204H-54M44 -222H84M20 -92H54" stroke={s.c} strokeWidth={4} strokeLinecap="round" opacity={0.6} />
      <circle cx={-34} cy={-156} r={44} fill={s.c} /><circle cx={-34} cy={-156} r={36} fill={L ? '#ffd98a' : '#7fc7d8'} /><path d="M-54 -188V-124M-34 -194V-118M-14 -188V-124" stroke={bar} strokeWidth={7} />
      <path d="M44 -72V-146a28 28 0 0 1 56 0V-72Z" fill={bar} /><path d="M56 -74V-164M72 -74V-172M88 -74V-164" stroke={s.b} strokeWidth={5} /><rect x={-50} y={-268} width={84} height={34} rx={10} fill="#4b2f6e" stroke={s.c} strokeWidth={4} /><Ink x={-8} y={-243} size={22} fill="#fff4dc">監獄</Ink>
      <Bush x={-164} y={-82} s={0.8} mode={mode} /><Rock x={160} y={-84} w={54} mode={mode} moss />
    </>;
  },
  pier: ({mode}) => <Jetty mode={mode} title="船班" rows={[{time: '下一班', to: '黑白棋島', status: '靠岸', tone: 'mint'}, {time: '再下班', to: '燈塔島', status: '候船'}]} />,
  luggage: ({mode}) => <>
    <Palm x={-168} y={-150} s={0.6} sway={-3} leaf={LEAF[mode].a} /><ellipse cx={-28} cy={-96} rx={112} ry={14} {...shade()} />
    <Case x={-92} y={-98} w={74} h={56} color={C.coral} mode={mode} /><Case x={-10} y={-94} w={86} h={68} color={C.octo} octo mode={mode} /><Case x={60} y={-98} w={52} h={78} color={C.mint} mode={mode} /><Case x={-76} y={-160} w={62} h={42} color={C.gold} r={-4} mode={mode} /><Case x={2} y={-170} w={58} h={36} color="#7aa7e8" r={5} mode={mode} /><Bench x={148} y={-118} w={92} mode={mode} /><StoneLamp x={194} y={-136} s={0.85} mode={mode} />
  </>,
  cliff: ({mode}) => <><Rock x={-176} y={-168} w={74} mode={mode} moss /><Rock x={182} y={-178} w={60} mode={mode} moss /><path d="M-130 -202H150" stroke={WOOD[mode].mid} strokeWidth={7} strokeLinecap="round" />{[-124, -56, 12, 80, 146].map((a) => <path key={a} d={`M${a} -168V-212`} stroke={WOOD[mode].dark} strokeWidth={9} strokeLinecap="round" />)}<Telescope x={-88} y={-110} s={1.05} mode={mode} /><Bench x={76} y={-116} w={108} mode={mode} /><StoneLamp x={178} y={-96} s={0.8} mode={mode} /></>,
};
export const GATE_CELLS = Object.keys(SCENES);
export const GateCell: React.FC<{id: string; mode: P['mode']}> = ({id, mode}) => { const Scene = SCENES[id]; return <Scene mode={mode} />; };
export const GATE_SEATS: Record<string, Seat[]> = {
  breeze: [...bench(-104, -112, 104), ...bench(112, -120, 104), ...seaward([[-22, -150], [38, -146]]), ...group(0).slice(0, 6)], arch: group(2), belltower: group(1), wall: group(0),
  plaza: [...bench(-162, -138, 82), ...bench(162, -138, 82), ...group(1)], juice: group(2), jail: [],
  pier: PIER_SEATS, luggage: [...bench(148, -118, 92), ...ground([[-150, -52], [30, -44]]), ...group(2).slice(0, 6)], cliff: [...bench(76, -116, 108), ...seaward([[-34, -146], [152, -150]]), ...group(0).slice(0, 6)],
};
export const GATE_CLEAR: Record<string, Clear[]> = {
  breeze: [[-206, -240, 412, 60]], arch: [[-130, -312, 260, 78]], belltower: [[-54, -350, 108, 200]], wall: [[-190, -262, 380, 160]], plaza: [[-106, -220, 212, 130]],
  juice: [[-110, -270, 170, 50], [-150, -200, 250, 60]], jail: [[-122, -268, 244, 190]], pier: [[-176, -260, 146, 76]], luggage: [[-130, -206, 220, 110]], cliff: [[-140, -200, 110, 90]],
};
