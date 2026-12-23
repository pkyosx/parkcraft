/** 黑白棋島：10 格場景（不含地面）與居民站位。地面由 IslandMap 拼成一整片。座標和其他島相同：原點在格子底部中央 */

import React from 'react';
import {C} from './tokens';
import type {TimeOfDay} from './tokens';
import {CastleBuilding} from './buildings';
import {Palm} from './island-base';
import {GlowDot, LEAF, PaperLamp, Rock, STONE, StoneLamp, WOOD, lampLevel, pick, shade, tone} from './kit';
import {Ink} from './props';
import {Bush, Jetty, Juices, Lounger, Num, PIER_SEATS, Parasol, Popcorn, Stall, Tree, group, ground, lying, reversiTable, tableClear, tableSeats} from './scenery';
import type {Clear, P, Seat, Table} from './scenery';

const BLACK = {day: '#322b56', dusk: '#2f2148', night: '#1c1638'}, WHITE = {day: '#fff8ea', dusk: '#ffe0cc', night: '#d9d2f2'};
const Tulip: React.FC<P & {x: number; y: number; white: boolean}> = ({x, y, white, mode}) => <g transform={`translate(${x} ${y})`}><path d="M0 0V-13" stroke={LEAF[mode].c} strokeWidth={3} /><path d="M-6 -22L-3 -17L0 -23L3 -17L6 -22V-14Q0 -7 -6 -14Z" fill={(white ? WHITE : BLACK)[mode]} /></g>;
/** 立起來的大棋子 */
const Piece: React.FC<P & {x: number; y: number; s?: number; white?: boolean}> = ({x, y, s = 1, white, mode}) => (
  <g transform={`translate(${x} ${y}) scale(${s})`}>
    <ellipse rx={44} ry={8} {...shade()} /><rect x={-34} y={-18} width={68} height={18} rx={5} fill={STONE[mode].b} /><rect x={-34} y={-7} width={68} height={7} rx={3} fill={STONE[mode].c} />
    <ellipse cx={9} cy={-68} rx={47} ry={50} fill={(white ? BLACK : WHITE)[mode]} /><circle cy={-68} r={50} fill={(white ? WHITE : BLACK)[mode]} />
    <circle cy={-68} r={36} fill="none" stroke={white ? '#cdbfa6' : '#5b5088'} strokeWidth={4} opacity={0.7} /><path d="M-30 -92Q-18 -108 2 -108" fill="none" stroke="#fff" strokeWidth={6} strokeLinecap="round" opacity={white ? 0.9 : 0.35} />
  </g>
);
const SCENES: Record<string, React.FC<P>> = {
  garden: ({mode}) => (
    <>
      <Tree x={-138} y={-176} s={0.7} lamps mode={mode} />
      {Array.from({length: 12}, (_, i) => { const c = i % 4, r = Math.floor(i / 4), x = -18 + c * 58 + r * -5, y = -196 + r * 30; return <g key={i}><rect x={x - 28} y={y} width={56} height={28} rx={5} fill={(c + r) % 2 ? pick(mode, '#8a6a58', '#6d4a55', '#3a2f52') : pick(mode, '#a58069', '#835a5c', '#4a3d62')} />{[-15, 0, 15].map((d) => <Tulip key={d} x={x + d} y={y + 19} white={(c + r) % 2 === 1} mode={mode} />)}</g>; })}
      {mode === 'night' && [[10, -194], [126, -194], [68, -164], [0, -134]].map(([a, b]) => <GlowDot key={`${a}${b}`} x={a} y={b} r={28} color="#c9d8ff" o={0.7} />)}
      <Lounger x={-132} y={-82} color={C.mint} flip mode={mode} /><Lounger x={134} y={-78} color={C.gold} mode={mode} />
    </>
  ),
  castlegate: ({mode}) => <><CastleBuilding y={-92} scale={0.62} mode={mode} lit={mode === 'day' ? 0 : 1} liveText="" sign="黑白棋" /><StoneLamp x={-184} y={-60} s={0.9} mode={mode} /><StoneLamp x={184} y={-60} s={0.9} mode={mode} /></>,
  cloister: ({mode}) => {
    const k = pick(mode, ['#8768bd', '#7353a6', '#cdbbf0'], ['#5b3d86', '#492f73', '#8f73c4'], ['#3b2d70', '#2d2058', '#6a58a8']);
    return (
      <>
        <rect x={-204} y={-232} width={408} height={106} fill={k[1]} />{Array.from({length: 9}, (_, i) => <rect key={i} x={-204 + i * 47} y={-254} width={30} height={26} fill={k[0]} />)}<rect x={-208} y={-236} width={416} height={14} rx={4} fill={k[0]} />
        {[-140, -47, 47, 140].map((a, i) => <g key={a}><path d={`M${a - 32} -126V-172a32 32 0 0 1 64 0V-126Z`} fill={pick(mode, '#4b2f6e', '#2d1f55', '#1a1440')} />{mode !== 'day' && <><GlowDot x={a} y={-160} r={48} o={0.8} /><rect x={a - 3} y={-168} width={6} height={14} rx={2} fill="#fff4dc" /><circle cx={a} cy={-172} r={4} fill="#ffd24a" className="op-twinkle" style={{animationDelay: `${-i}s`}} /></>}</g>)}
        {[-150, -50, 50, 150].map((a, i) => <Piece key={a} x={a} y={-88} s={0.78} white={i % 2 === 1} mode={mode} />)}
      </>
    );
  },
  signup: ({mode}) => {
    const w = WOOD[mode], L = lampLevel(mode);
    return (
      <>
        <GlowDot x={0} y={-130} r={160} o={L * 0.7} /><ellipse cy={-62} rx={134} ry={16} {...shade()} />
        <path d="M-108 -70V-206M108 -70V-206" stroke={w.dark} strokeWidth={9} /><path d="M-134 -196L-108 -236H108L134 -196Z" fill={w.roof} />{Array.from({length: 8}, (_, i) => <path key={i} d={`M${-134 + i * 33.5} -196h33.5v9a16.7 14 0 0 1 -33.5 0Z`} fill={(i % 2 ? WHITE : BLACK)[mode]} />)}<rect x={-66} y={-262} width={132} height={44} rx={13} fill="#4b2f6e" stroke={w.light} strokeWidth={5} /><Ink x={0} y={-230} size={30} fill="#fff4dc">報名處</Ink>
        <rect x={-118} y={-122} width={236} height={62} rx={10} fill={w.mid} /><rect x={-128} y={-132} width={256} height={16} rx={7} fill={w.light} />
        
        <g transform="translate(76 -132)"><rect x={-17} y={-34} width={34} height={34} rx={8} fill="#e8fbf4" opacity={0.75} />{[[-7, -7, C.coral], [6, -8, C.gold], [-2, -17, C.mint], [8, -19, C.octo], [-9, -20, C.gold]].map(([a, b, c]) => <circle key={`${a}${b}`} cx={+a} cy={+b} r={5} fill={c as string} />)}<rect x={-19} y={-40} width={38} height={9} rx={4} fill={C.coral} /></g>
        <PaperLamp x={-82} y={-188} mode={mode} /><PaperLamp x={26} y={-188} mode={mode} color={C.gold} />
      </>
    );
  },
  lawntable: ({mode}) => <><Bush x={-182} y={-186} mode={mode} /><Bush x={186} y={-176} s={0.9} mode={mode} /><StoneLamp x={-160} y={-120} s={0.85} mode={mode} /><StoneLamp x={160} y={-120} s={0.85} mode={mode} /><Num n={1} x={0} y={-168} mode={mode} /></>,
  gardentable: ({mode}) => <><Tree x={0} y={-128} s={0.74} lamps mode={mode} /><Num n={2} x={0} y={-178} mode={mode} /><Bush x={176} y={-166} mode={mode} /></>,
  snacks: ({mode}) => <><Stall x={-100} name="果汁" color={C.mint} mode={mode}><Juices colors={[C.coral, C.gold, C.mint, C.octo]} /></Stall><Stall x={100} name="爆米花" color={C.coral} mode={mode}><Popcorn mode={mode} /></Stall></>,
  pier: ({mode}) => <Jetty mode={mode} title="船班" rows={[{time: '下一班', to: '入口島', status: '靠岸', tone: 'mint'}, {time: '再下班', to: '傷心小棧島', status: '候船'}]} />,
  seatable: ({mode}) => <><Palm x={-150} y={-168} s={0.56} sway={-3} leaf={LEAF[mode].a} /><Rock x={184} y={-150} w={62} mode={mode} /><StoneLamp x={128} y={-164} s={0.85} mode={mode} /><Num n={3} x={0} y={-168} mode={mode} /></>,
  beach: ({mode}) => <><StoneLamp x={-150} y={-160} s={0.85} mode={mode} /><Palm x={150} y={-168} s={0.6} sway={3} leaf={LEAF[mode].a} /><g transform="translate(-14 -116) scale(.68)"><Parasol x={0} y={0} mode={mode} /></g><Lounger x={-104} y={-104} color="#7aa7e8" mode={mode} /><Lounger x={72} y={-100} color={C.coral} flip mode={mode} /><g transform="translate(-184 -140)"><path d="M0 -13L4 -4L13 -3L6 3L8 12L0 7L-8 12L-6 3L-13 -3L-4 -4Z" fill={tone('#ff9d7e', mode)} /></g></>,
};
export const CASTLE_CELLS = Object.keys(SCENES);
export const CastleCell: React.FC<{id: string; mode: TimeOfDay}> = ({id, mode}) => { const Scene = SCENES[id]; return <Scene mode={mode} />; };

export const CASTLE_TABLES: Record<string, Table> = {lawntable: reversiTable('lawn'), gardentable: reversiTable('shade'), seatable: reversiTable('sea')};
const seated = Object.fromEntries(Object.entries(CASTLE_TABLES).map(([id, table]) => [id, tableSeats(table)]));
export const CASTLE_SEATS: Record<string, Seat[]> = {
  ...seated,
  garden: [lying(-128, -106), lying(130, -102, true), ...group(0)],
  castlegate: group(1), cloister: group(2), signup: group(0), snacks: group(1),
  pier: PIER_SEATS,
  beach: [lying(-108, -128), lying(76, -124, true), ...ground([[-34, -40], [150, -50], [-178, -44]]), ...group(2).slice(0, 5)],
};
export const CASTLE_CLEAR: Record<string, Clear[]> = {
  garden: [[-46, -200, 232, 92]], castlegate: [[-108, -350, 216, 258]], cloister: [[-190, -166, 380, 80]], signup: [[-66, -262, 132, 44], [-128, -160, 256, 90]],
  lawntable: [[-22, -250, 44, 44], tableClear(CASTLE_TABLES.lawntable)], gardentable: [[-90, -290, 180, 100], tableClear(CASTLE_TABLES.gardentable)], seatable: [[-22, -250, 44, 44], tableClear(CASTLE_TABLES.seatable)],
  snacks: [[-150, -264, 100, 40], [50, -264, 100, 40], [-180, -200, 360, 70]], pier: [[-176, -260, 146, 76]], beach: [[-68, -236, 108, 44]],
};
