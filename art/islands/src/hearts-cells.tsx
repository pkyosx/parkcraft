/** 傷心小棧島：10 格場景（不含地面）與居民站位。原點在格子底部中央 */
import React from 'react';
import {C} from './tokens';
import {TentBuilding} from './buildings';
import {Card, Suit} from './cards';
import {Palm} from './island-base';
import {GlowDot, LEAF, PaperLamp, Rock, StoneLamp, WOOD, lampLevel, pick, shade, tone} from './kit';
import {Bench, Ink} from './props';
import {Bush, Fireflies, Jetty, Juices, Num, PIER_SEATS, Popcorn, Stall, Tree, bench, cardTable, ground, group, tableClear, tableSeats} from './scenery';
import type {Clear, P, Seat, Table} from './scenery';

const heart = 'M0 34C-46 4 -42 -34 -16 -34Q-4 -34 0 -20Q4 -34 16 -34C42 -34 46 4 0 34Z';
const BigCard: React.FC<P & {x: number; y: number; s?: number; r?: number; card?: string}> = ({x, y, s = 1, r = 0, card, mode}) => <g transform={`translate(${x} ${y}) rotate(${r}) scale(${s})`}><Card card={card} dim={pick(mode, 0, 0.12, 0.32)} /></g>;
const Hat: React.FC<P & {x: number; y: number; color: string}> = ({x, y, color, mode}) => <g transform={`translate(${x} ${y})`}><ellipse rx={24} ry={6} fill={tone(color, mode)} /><path d="M-15 -2L-13 -30H13L15 -2Z" fill={tone(color, mode)} /><path d="M-15 -4L-14 -12H14L15 -4Z" fill={tone('#fff4dc', mode)} /></g>;

const SCENES: Record<string, React.FC<P>> = {
  balloon: ({mode}) => {
    const L = lampLevel(mode), a = tone('#d84f55', mode), b = tone('#fff4dc', mode);
    return <>
      <GlowDot x={0} y={-230} r={170} o={L * 0.9} color="#ff9d72" /><ellipse cy={-86} rx={60} ry={11} {...shade()} />
      <path d="M0 -356C-92 -356 -108 -262 -76 -210Q-52 -174 -26 -156H26Q52 -174 76 -210C108 -262 92 -356 0 -356Z" fill={a} /><path d="M0 -356C-42 -350 -52 -262 -34 -210Q-24 -174 -12 -156H12Q24 -174 34 -210C52 -262 42 -350 0 -356Z" fill={b} />
      <g transform="translate(0 -262)"><path d={heart} fill={a} /></g><path d="M-26 -156H26L23 -146H-23Z" fill={WOOD[mode].dark} />{L > 0 && <><GlowDot x={0} y={-146} r={50} o={L} /><path d="M0 -158Q9 -146 0 -138Q-9 -146 0 -158Z" fill="#ffb347" className="op-twinkle" /></>}
      <path d="M-22 -146L-24 -122M22 -146L24 -122" stroke={WOOD[mode].dark} strokeWidth={3} /><path d="M-30 -124H30L25 -88H-25Z" fill={WOOD[mode].light} /><path d="M-29 -112H29M-27 -100H27M-12 -124L-10 -88M12 -124L10 -88" stroke={WOOD[mode].mid} strokeWidth={4} /><rect x={-33} y={-129} width={66} height={9} rx={4} fill={WOOD[mode].dark} />
      <path d="M-28 -106L-96 -78M28 -106L96 -78" stroke={WOOD[mode].dark} strokeWidth={3} /><path d="M-96 -74v-14M96 -74v-14" stroke={WOOD[mode].dark} strokeWidth={8} strokeLinecap="round" /><Bush x={-172} y={-150} mode={mode} /><Bush x={174} y={-160} s={0.9} mode={mode} />
    </>;
  },
  tentdoor: ({mode}) => <><TentBuilding y={-92} scale={0.6} mode={mode} lit={mode === 'day' ? 0 : 1} liveText="" sign="傷心小棧" /></>,
  backstage: ({mode}) => {
    const L = lampLevel(mode), w = WOOD[mode];
    return <>
      <path d="M-204 -122V-250H204V-122Z" fill={tone('#7a2c4a', mode)} />{Array.from({length: 12}, (_, i) => <path key={i} d={`M${-187 + i * 34} -250V-122`} stroke={tone('#a83a48', mode)} strokeWidth={12} opacity={0.65} />)}<rect x={-210} y={-258} width={420} height={14} rx={6} fill={tone(C.gold, mode)} />
      <BigCard x={-150} y={-158} s={0.86} r={-9} card="QS" mode={mode} /><BigCard x={-84} y={-150} s={0.86} r={6} card="AH" mode={mode} /><BigCard x={168} y={-154} s={0.8} r={9} mode={mode} />
      <GlowDot x={54} y={-160} r={120} o={L * 0.9} /><rect x={-4} y={-104} width={118} height={12} rx={5} fill={w.light} /><path d="M6 -94V-72M104 -94V-72" stroke={w.dark} strokeWidth={8} strokeLinecap="round" /><rect x={10} y={-206} width={90} height={102} rx={18} fill={w.dark} /><rect x={20} y={-196} width={70} height={86} rx={11} fill={pick(mode, '#cfeef0', '#f3c6bd', '#8d94cf')} /><path d="M32 -130L62 -186M50 -122L82 -176" stroke="#fff" strokeWidth={6} opacity={0.5} strokeLinecap="round" />
      {[[15, -190], [15, -160], [15, -130], [95, -190], [95, -160], [95, -130], [38, -201], [72, -201]].map(([a, b], i) => <circle key={i} cx={a} cy={b} r={4.6} fill={L ? '#fff3b0' : '#f6e3c6'} className={L ? 'op-twinkle' : undefined} style={{animationDelay: `${-i * 0.4}s`}} />)}
      <Hat x={16} y={-106} color={C.octo} mode={mode} /><Hat x={92} y={-106} color={C.coral} mode={mode} />
    </>;
  },
  signup: ({mode}) => {
    const L = lampLevel(mode), w = WOOD[mode], paper = pick(mode, '#fffaf0', '#ffe3d0', '#d9d2f2');
    return <>
      <GlowDot x={0} y={-140} r={170} o={L * 0.7} color={pick(mode, '#ffd27a', '#ffd27a', '#8ff0b8')} /><ellipse cy={-64} rx={138} ry={14} {...shade()} />
      <path d="M-104 -70V-214M104 -70V-214" stroke={w.dark} strokeWidth={9} /><rect x={-128} y={-226} width={256} height={18} rx={8} fill={w.roof} /><rect x={-66} y={-262} width={132} height={44} rx={13} fill="#7a2c4a" stroke={tone(C.gold, mode)} strokeWidth={5} /><Ink x={0} y={-230} size={30} fill="#fff4dc">報名處</Ink>
      <rect x={-122} y={-140} width={244} height={76} rx={14} fill={paper} stroke={w.dark} strokeWidth={5} /><rect x={-132} y={-150} width={264} height={16} rx={7} fill={w.light} />
      <Ink x={-98} y={-104} size={26} fill="#2a2440">2</Ink><Ink x={98} y={-78} size={26} fill="#2a2440">2</Ink><Suit k="C" x={-42} y={-98} s={42} fill="#2a2440" /><Suit k="C" x={42} y={-98} s={42} fill="#2a2440" />
      {Array.from({length: 9}, (_, i) => { const x = -96 + i * 24, dark = i === 7; return <g key={i}><GlowDot x={x} y={-200} r={18} o={dark ? 0 : L} color="#a6ffc8" /><circle cx={x} cy={-200} r={5} fill={L && !dark ? '#d6ffe4' : '#8f8aa8'} /></g>; })}
      <Hat x={92} y={-152} color="#2a2440" mode={mode} />
    </>;
  },
  hearttable: ({mode}) => <><Bush x={-186} y={-186} mode={mode} /><Bush x={188} y={-180} s={0.9} mode={mode} />{[-150, 150].map((a) => <g key={a}><path d={`M${a} -150V-226`} stroke={WOOD[mode].dark} strokeWidth={7} strokeLinecap="round" /><PaperLamp x={a} y={-222} mode={mode} /></g>)}<Num n={1} x={86} y={-190} mode={mode} /></>,
  spadetable: ({mode}) => <><Tree x={-164} y={-168} s={0.6} mode={mode} /><StoneLamp x={176} y={-150} s={0.9} mode={mode} /><Num n={2} x={86} y={-190} mode={mode} /></>,
  moontable: ({mode}) => <><Palm x={-168} y={-160} s={0.56} sway={-3} leaf={LEAF[mode].a} /><Rock x={186} y={-160} w={56} mode={mode} /><StoneLamp x={136} y={-168} s={0.85} mode={mode} /><Num n={3} x={86} y={-190} mode={mode} />{[[-120, -30], [150, -110], [-190, -100]].map(([a, b]) => <path key={a} transform={`translate(${a} ${b})`} d="M0 6L-10 -4Q-6 -12 0 -10Q6 -12 10 -4Z" fill={tone('#ffc9b0', mode)} />)}</>,
  snacks: ({mode}) => <><Stall x={-100} name="草莓汁" color="#d84f55" mode={mode}><Juices colors={['#e8586a', '#ff8a94', '#e8586a', '#ff8a94']} /></Stall><Stall x={100} name="爆米花" color="#7a2c4a" mode={mode}><Popcorn mode={mode} /></Stall><g transform="translate(0 -206)"><path d="M0 126V-14" stroke={WOOD[mode].dark} strokeWidth={6} /><rect x={-47} y={-34} width={94} height={26} rx={8} fill="#4a1c38" /><Ink x={0} y={-15} size={17} fill="#ffe2ea">專治傷心</Ink></g></>,
  pier: ({mode}) => <Jetty mode={mode} title="船班" sail="#ffd9dd" rows={[{time: '下一班', to: '黑白棋島', status: '靠岸', tone: 'mint'}, {time: '再下班', to: '入口島', status: '候船'}]} />,
  picnic: ({mode}) => {
    const a = tone('#d84f55', mode), b = tone('#fff4dc', mode);
    return <>
      <Tree x={150} y={-172} s={0.68} lamps mode={mode} /><Bush x={-184} y={-178} mode={mode} />
      <path d="M-122 -152H86L112 -72H-148Z" fill={b} />{[0, 1, 2, 3].map((r) => [0, 1, 2, 3, 4, 5, 6].map((c) => { if ((r + c) % 2) return null; const y0 = -152 + r * 20, y1 = y0 + 20, at = (q: number, y: number) => { const p = (y + 152) / 80; return -122 - 26 * p + (q / 7) * (208 + 52 * p); }; return <path key={`${r}${c}`} d={`M${at(c, y0)} ${y0}H${at(c + 1, y0)}L${at(c + 1, y1)} ${y1}H${at(c, y1)}Z`} fill={a} opacity={0.85} />; }))}
      {mode === 'dusk' ? <path d="M-40 -116A28 28 0 0 0 16 -116L10 -116A22 22 0 0 1 -34 -116Z" fill="#5fae6a" /> : <><path d="M-42 -120A30 30 0 0 0 18 -120Z" fill={tone('#3f9a5c', mode)} /><path d="M-36 -120A24 24 0 0 0 12 -120Z" fill={tone('#ff6f73', mode)} />{[-24, -12, 0].map((q) => <circle key={q} cx={q} cy={-111} r={2} fill={C.ink} />)}</>}
      <g transform="translate(58 -106)"><rect x={-24} y={-24} width={48} height={26} rx={6} fill={WOOD[mode].light} /><path d="M-20 -24Q0 -56 20 -24" fill="none" stroke={WOOD[mode].dark} strokeWidth={5} /><path d="M-24 -12H24" stroke={WOOD[mode].mid} strokeWidth={4} /></g><Bench x={-150} y={-140} w={78} mode={mode} />
      <Fireflies mode={mode} at={[[-170, -210], [-80, -196], [-6, -214], [60, -190], [120, -100], [-120, -60], [186, -72]]} />
    </>;
  },
};
export const HEARTS_CELLS = Object.keys(SCENES);
export const HeartsCell: React.FC<{id: string; mode: P['mode']}> = ({id, mode}) => { const Scene = SCENES[id]; return <Scene mode={mode} />; };
export const HEARTS_TABLES: Record<string, Table> = {hearttable: cardTable('heart'), spadetable: cardTable('spade'), moontable: cardTable('moon')};
export const HEARTS_SEATS: Record<string, Seat[]> = {
  ...Object.fromEntries(Object.entries(HEARTS_TABLES).map(([id, table]) => [id, tableSeats(table)])),
  balloon: [...ground([[-120, -40], [134, -58]]), ...group(2)], tentdoor: group(0), backstage: group(1), signup: group(2), snacks: group(0), pier: PIER_SEATS,
  picnic: [...ground([[-102, -110], [-70, -66], [26, -66], [96, -96]], -20), ...bench(-150, -140, 78), {kind: 'stand', x: -166, y: -26}, {kind: 'stand', x: 154, y: -20, flip: true}, {kind: 'stand', x: 98, y: -14}, {kind: 'stand', x: -30, y: -10}, {kind: 'stand', x: 190, y: -84, flip: true}],
};
export const HEARTS_CLEAR: Record<string, Clear[]> = {
  ...Object.fromEntries(Object.entries(HEARTS_TABLES).map(([id, table]) => [id, [[64, -272, 44, 44] as Clear, tableClear(table)]])),
  balloon: [[-90, -356, 180, 200]], tentdoor: [[-110, -350, 220, 240]], backstage: [[-190, -230, 380, 130]], signup: [[-66, -262, 132, 44], [-128, -150, 256, 86]],
  snacks: [[-160, -264, 120, 40], [40, -264, 120, 40], [-180, -200, 360, 70]], pier: [[-176, -260, 146, 76]], picnic: [[-60, -140, 140, 60]],
};
