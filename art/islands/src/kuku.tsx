/** 九九島：10 格場景與遠景。比賽桌只畫桌椅，牌和比賽畫面由網站疊上 */
import React from 'react';
import {C, ISLAND_THEME, NIGHT_ISLAND_THEME} from './tokens';
import type {GroundKind, TimeOfDay} from './tokens';
import {GroundTile} from './terrain';
import {Ground, Glow, Palm} from './island-base';
import {useSvgId} from './util';
import {GlowDot, KIT_CSS, LEAF, PaperLamp, Rock, STONE, StoneLamp, WOOD, lampLevel, pick, shade, tone} from './kit';
import type {SceneProps} from './kit';
import {Bench, Harbor, Ink, WATER} from './props';
import {REVERSE_CHAIRS, TABLE_CHAIRS} from './seats';

const PIPS: Record<number, [number, number][]> = {1: [[0, 0]], 2: [[-1, -1], [1, 1]], 3: [[-1, -1], [0, 0], [1, 1]], 4: [[-1, -1], [1, -1], [-1, 1], [1, 1]], 5: [[-1, -1], [1, -1], [0, 0], [-1, 1], [1, 1]], 6: [[-1, -1], [1, -1], [-1, 0], [1, 0], [-1, 1], [1, 1]]};
const DIE = {
  day: {face: '#fffaf0', top: '#ffffff', side: '#e4d6c4'},
  dusk: {face: '#f6d7c8', top: '#ffe8dc', side: '#cfa0a0'},
  night: {face: '#b7aed6', top: '#cfc7ea', side: '#857ab0'},
};
/** 立體骰子：底部中央在 (x, y)，邊長 s。lit 時點會發光 */
export const Die: React.FC<{x: number; y: number; s?: number; n?: number; mode: TimeOfDay; lit?: boolean; r?: number; color?: string; delay?: number}> = ({x, y, s = 40, n = 5, mode, lit, r = 0, color, delay = 0}) => {
  const k = DIE[mode], on = !!lit && mode !== 'day', d = s * 0.27, top = s * 0.2;
  return (
    <g transform={`translate(${x} ${y}) rotate(${r})`}>
      {on && <g className="op-twinkle" style={{animationDelay: `${-delay}s`}}><GlowDot x={0} y={-s / 2} r={s * 1.15} o={lampLevel(mode)} /></g>}
      <path d={`M${s / 2 - s * 0.12} ${-s + 2}L${s / 2 + top} ${-s - top + 3}V${-top - 3}L${s / 2 - s * 0.06} -2Z`} fill={k.side} />
      <path d={`M${-s / 2 + s * 0.12} ${-s + 2}L${-s / 2 + top + s * 0.08} ${-s - top}H${s / 2 + top - 4}L${s / 2 - s * 0.1} ${-s + 2}Z`} fill={k.top} />
      <rect x={-s / 2} y={-s} width={s} height={s} rx={s * 0.2} fill={color ?? k.face} />
      {PIPS[n].map(([a, b], i) => <circle key={i} cx={a * d} cy={-s / 2 + b * d} r={s * (n === 1 ? 0.17 : 0.095)} fill={on ? '#ffd24a' : n === 1 ? C.coral : '#4b2f6e'} />)}
    </g>
  );
};
const Flag: React.FC<{x: number; y: number; h?: number; color: string; mode: TimeOfDay}> = ({x, y, h = 90, color, mode}) => (
  <g transform={`translate(${x} ${y})`}>
    <ellipse rx={12} ry={4} {...shade()} /><path d={`M0 0V${-h}`} stroke={WOOD[mode].dark} strokeWidth={5} strokeLinecap="round" />
    <path d={`M2 ${-h}Q18 ${-h - 7} 40 ${-h + 9}Q18 ${-h + 14} 2 ${-h + 24}Z`} fill={color} />
  </g>
);
/** 圓牌桌：桌面中心在 (0, -52) */
export const RoundTable: React.FC<{mode: TimeOfDay; felt: string; rim?: string; rx?: number}> = ({mode, felt, rim, rx = 82}) => {
  const k = WOOD[mode], ry = rx * 0.44;
  return (
    <g>
      <ellipse cy={2} rx={rx * 0.9} ry={ry * 0.55} {...shade()} />
      <rect x={-12} y={-50} width={24} height={50} fill={k.dark} /><ellipse cy={-2} rx={34} ry={9} fill={k.dark} />
      <ellipse cy={-48} rx={rx} ry={ry} fill={k.dark} /><ellipse cy={-56} rx={rx} ry={ry} fill={rim ?? k.light} /><ellipse cy={-57} rx={rx - 12} ry={ry - 9} fill={felt} />
    </g>
  );
};
export const Stool: React.FC<{x: number; y: number; mode: TimeOfDay; color: string}> = ({x, y, mode, color}) => (
  <g transform={`translate(${x} ${y})`}>
    <ellipse rx={22} ry={6} {...shade()} />
    <path d="M-13 -2V-24M13 -2V-24" stroke={WOOD[mode].dark} strokeWidth={7} strokeLinecap="round" />
    <path d="M-15 -30V-58M15 -30V-58" stroke={WOOD[mode].dark} strokeWidth={5} strokeLinecap="round" /><rect x={-21} y={-64} width={42} height={16} rx={7} fill={color} />
    <rect x={-22} y={-34} width={44} height={14} rx={7} fill={color} /><rect x={-22} y={-25} width={44} height={5} rx={2.5} fill={C.night} opacity={0.18} />
  </g>
);
const seat = (mode: TimeOfDay, i: number) => pick(mode, [C.coral, C.mint, C.gold, '#7aa7e8'], ['#d8606a', '#5fae9f', '#e0a05a', '#6a70b0'], ['#8c3f66', '#3d7f92', '#9a7550', '#3d5c9c'])[i % 4];

/* ── 十格 ── */
const DiceLamp: React.FC<{mode: TimeOfDay}> = ({mode}) => (
  <>
    <ellipse cy={-58} rx={140} ry={20} {...shade()} />
    <Die x={-64} y={-62} s={64} n={4} mode={mode} lit delay={0} /><Die x={8} y={-58} s={70} n={6} mode={mode} lit delay={0.6} /><Die x={84} y={-66} s={58} n={3} mode={mode} lit delay={1.2} />
    <Die x={-30} y={-131} s={54} n={2} mode={mode} lit r={-4} delay={1.8} /><Die x={40} y={-132} s={52} n={5} mode={mode} lit r={5} delay={0.3} />
    <Die x={6} y={-188} s={46} n={1} mode={mode} lit r={-6} delay={0.9} />
    {[-184, 176].map((q, i) => <g key={q}><path d={`M${q} -40V-150`} stroke={WOOD[mode].dark} strokeWidth={6} strokeLinecap="round" /><Die x={q} y={-150} s={28} n={i ? 5 : 3} mode={mode} lit delay={i} /></g>)}
    <path d="M-184 -146Q-100 -112 -34 -186M176 -146Q100 -112 34 -188" fill="none" stroke={C.ink} strokeWidth={2.5} opacity={0.45} />
    {[[-156, -133], [-122, -127], [-86, -141], [80, -141], [116, -127], [150, -134]].map(([a, b], i) => <g key={a}>{mode !== 'day' && <GlowDot x={a} y={b + 6} r={22} />}<circle cx={a} cy={b + 6} r={6} fill={mode === 'day' ? seat(mode, i) : '#ffd24a'} /></g>)}
    {mode === 'night' && [[-120, -26, 3], [-20, -18, 5], [96, -30, 2], [150, -12, 1]].map(([a, b, n]) => <g key={a} fill="#ffd27a" opacity={0.55}>{PIPS[n].map(([p, q], i) => <ellipse key={i} cx={a + p * 13} cy={b + q * 6} rx={5} ry={2.6} />)}</g>)}
  </>
);
const NumberTower: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const w = WOOD[mode], L = lampLevel(mode), red = L > 0 ? '#ff5b6b' : '#d8413c';
  return (
    <>
      <ellipse cy={-50} rx={96} ry={18} {...shade()} />
      <path d="M-62 -52L-42 -214H42L62 -52Z" fill={pick(mode, '#8768bd', '#5b3d86', '#3b2d70')} /><path d="M20 -214H42L62 -52H34Z" fill={C.night} opacity={0.16} />
      {[-88, -124].map((q) => <rect key={q} x={-56 + (q === -124 ? 4 : 0)} y={q} width={112 - (q === -124 ? 8 : 0)} height={7} rx={3} fill={C.night} opacity={0.22} />)}
      <path d="M-18 -52V-80Q0 -100 18 -80V-52Z" fill={L > 0 ? '#ffd985' : w.dark} />
      <GlowDot x={0} y={-252} r={118} o={L} color="#ff6f7d" />
      <rect x={-72} y={-298} width={144} height={92} rx={22} fill={pick(mode, '#fff4dc', '#ffe0d0', '#2d1f55')} stroke={w.dark} strokeWidth={7} />
      <Ink x={0} y={-228} size={70} fill={red}>99</Ink>
      {Array.from({length: 10}, (_, i) => <circle key={i} className="op-twinkle" style={{animationDelay: `${-i * 0.26}s`}} cx={-58 + (i % 5) * 29} cy={i < 5 ? -290 : -214} r={4} fill={L > 0 ? '#ffd24a' : '#e2b878'} />)}
      <path d="M-76 -296Q0 -340 76 -296Z" fill={w.roof} /><circle cy={-326} r={8} fill={C.gold} />
      <Flag x={-132} y={-60} h={112} color={C.coral} mode={mode} /><Flag x={112} y={-54} h={128} color={C.mint} mode={mode} /><Flag x={-176} y={-24} h={74} color={C.gold} mode={mode} /><Flag x={164} y={-20} h={82} color={C.lilac} mode={mode} />
    </>
  );
};
const Steps: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const k = STONE[mode], L = lampLevel(mode), rows = 7;
  return (
    <>
      <ellipse cy={-18} rx={180} ry={16} {...shade()} />
      {Array.from({length: rows}, (_, i) => {
        const w = 300 - i * 34, y = -24 - i * 28, last = i === rows - 1;
        return (
          <g key={i} transform={`translate(${i * 9 - 24} 0)`}>
            <rect x={-w / 2} y={y - 28} width={w} height={14} rx={5} fill={k.b} /><rect x={-w / 2} y={y - 17} width={w} height={19} rx={4} fill={i % 2 ? k.a : k.c} />
            <Ink x={0} y={y - 2} size={15} fill="#fffaf0">{['1', '17', '33', '50', '66', '98', '99'][i]}</Ink>
            <g className={last ? 'op-twinkle' : undefined}>{[-w / 2 + 12, w / 2 - 12].map((q) => <g key={q}><GlowDot x={q} y={y - 26} r={20} o={L} /><circle cx={q} cy={y - 26} r={5} fill={L > 0 ? '#ffd24a' : k.c} /></g>)}</g>
          </g>
        );
      })}
      {/* 第 50 階旁留給看海的人坐的墊子 */}
      <rect x={40} y={-118} width={44} height={10} rx={5} fill={tone('#7aa7e8', mode)} />
      <Flag x={36} y={-222} h={52} color={C.coral} mode={mode} />
      <Die x={-166} y={-30} s={34} n={5} mode={mode} /><Die x={166} y={-44} s={28} n={2} mode={mode} r={8} />
    </>
  );
};
const Signup: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const k = DIE[mode], w = WOOD[mode], L = lampLevel(mode);
  return (
    <>
      <ellipse cy={-40} rx={150} ry={20} {...shade()} />
      <GlowDot x={0} y={-108} r={170} o={L * 0.75} />
      {/* 切開的大骰子：後面是斜切的頂面，前面是櫃台 */}
      <path d="M-104 -96V-190Q-104 -206 -88 -206H20Q34 -206 44 -196L104 -138V-96Z" fill={k.side} />
      <path d="M-104 -96V-176Q-104 -188 -92 -188H24L92 -120V-96Z" fill={k.face} />
      {[[-64, -164], [-24, -164], [-64, -134], [-24, -134], [16, -149]].map(([a, b]) => <circle key={`${a},${b}`} cx={a} cy={b} r={11} fill={L > 0 ? '#ffd24a' : '#4b2f6e'} />)}
      <rect x={-130} y={-104} width={260} height={18} rx={8} fill={w.light} />
      <rect x={-120} y={-88} width={240} height={60} rx={12} fill={k.face} />
      {[-96, -64, 64, 96].map((q) => <circle key={q} cx={q} cy={-58} r={9} fill={L > 0 ? '#ffd24a' : C.coral} />)}
      <rect x={-46} y={-78} width={92} height={38} rx={10} fill="#4b2f6e" /><Ink x={0} y={-52} size={22} fill="#fff4dc">報名處</Ink>
      {/* 算盤與鈴鐺 */}
      <g transform="translate(76 -104)"><rect x={-28} y={-28} width={56} height={28} rx={5} fill={w.dark} />{[-20, -12].map((b) => <path key={b} d={`M-24 ${b}H24`} stroke={w.light} strokeWidth={2} />)}{[-18, -10, 4, 14].map((a, i) => <circle key={a} cx={a} cy={i % 2 ? -20 : -12} r={4.6} fill={C.gold} />)}</g>
      <g transform="translate(-98 -104)"><path d="M-14 0Q-14 -20 0 -20Q14 -20 14 0Z" fill={C.gold} /><circle cy={-23} r={3.6} fill={C.gold} /></g>
      <PaperLamp x={-156} y={-150} mode={mode} /><PaperLamp x={156} y={-150} mode={mode} /><path d="M-156 -150V-40M156 -150V-40" stroke={w.dark} strokeWidth={6} />
    </>
  );
};
export const REVERSE_FELT: Record<TimeOfDay, string> = {day: '#33a097', dusk: '#2f7f86', night: '#245a70'};
export const CLIFF_FELT: Record<TimeOfDay, string> = {day: '#e2708a', dusk: '#b8556f', night: '#6d3a66'};
export const Arrows: React.FC = () => <>{[1, -1].map((flip) => <path key={flip} transform={`scale(${flip} 1)`} d="M24 -104Q108 -104 122 -62L134 -68L122 -38L98 -62L110 -61Q98 -90 24 -90Z" fill={flip > 0 ? '#ffc862' : C.mint} />)}<circle cy={-58} r={13} fill={C.gold} /><circle cy={-58} r={5} fill="#4b2f6e" /></>;
export const ReverseTable: React.FC<{mode: TimeOfDay; table?: boolean}> = ({mode, table = true}) => {
  const L = lampLevel(mode);
  return (
    <>
      <GlowDot x={0} y={-80} r={180} o={L * 0.8} />
      <ellipse cy={-58} rx={168} ry={66} fill="none" stroke={pick(mode, '#fff4dc', '#ffd9b8', '#c9d8ff')} strokeWidth={6} strokeDasharray="18 16" opacity={0.75} />
      {table && <>
        <Stool x={REVERSE_CHAIRS.back[0]} y={REVERSE_CHAIRS.back[1]} mode={mode} color={seat(mode, 0)} />
        <Stool x={REVERSE_CHAIRS.left[0]} y={REVERSE_CHAIRS.left[1]} mode={mode} color={seat(mode, 1)} /><Stool x={REVERSE_CHAIRS.right[0]} y={REVERSE_CHAIRS.right[1]} mode={mode} color={seat(mode, 3)} />
        <g transform="translate(0 -16)"><RoundTable mode={mode} felt={REVERSE_FELT[mode]} rx={104} /><Arrows /></g>
        <Stool x={REVERSE_CHAIRS.front[0]} y={REVERSE_CHAIRS.front[1]} mode={mode} color={seat(mode, 2)} />
      </>}
      {mode !== 'day' && [[-168, -58], [-119, -105], [0, -124], [119, -105], [168, -58], [119, -11], [-119, -11]].map(([a, b], i) => <circle key={i} className="op-twinkle" style={{animationDelay: `${-i * 0.37}s`}} cx={a} cy={b} r={6} fill="#ffd24a" />)}
    </>
  );
};
export const CliffTable: React.FC<{mode: TimeOfDay; table?: boolean}> = ({mode, table = true}) => {
  const k = STONE[mode], w = WATER[mode], sea = pick(mode, '#3fa9b3', '#6f3f79', '#16284f');
  return (
    <>
      <rect x={-212} y={-58} width={425} height={58} fill={sea} />
      <path d="M-212 -92L-150 -64L-96 -74L-30 -54L40 -70L104 -52L160 -68L213 -56V-40L-212 -46Z" fill={k.c} />
      <path d="M-212 -96L-150 -70L-96 -80L-30 -60L40 -76L104 -58L160 -74L213 -62V-52L160 -64L104 -48L40 -66L-30 -50L-96 -70L-150 -60L-212 -86Z" fill={k.b} />
      {[[-170, 56], [-60, 44], [70, 60], [176, 48]].map(([a, s], i) => <g key={a}><Rock x={a} y={-6} w={s} h={s * 0.6} mode={mode} /><path className="op-ripple" style={{animationDelay: `${-i * 0.8}s`}} d={`M${a - s * 0.7} -4Q${a - s * 0.3} -20 ${a} -8Q${a + s * 0.3} -20 ${a + s * 0.7} -4`} fill="none" stroke="#fff" strokeWidth={5} strokeLinecap="round" opacity={0.8} /></g>)}
      <path d="M-120 -26h44M8 -22h50M112 -34h30" stroke={w.light} strokeWidth={4} strokeLinecap="round" opacity={0.6} />
      {/* 兩端用岩石收邊，海面不會直直切斷，和旁邊、下面的地塊接得起來 */}
      {[-1, 1].map((q) => <g key={q}><Rock x={q * 200} y={-46} w={46} h={34} mode={mode} moss /><Rock x={q * 204} y={-22} w={40} h={30} mode={mode} /><Rock x={q * 189} y={-4} w={62} h={36} mode={mode} moss /><Rock x={q * 150} y={4} w={34} h={18} mode={mode} /></g>)}
      {/* 木欄杆 */}
      {[-188, -138, 138, 188].map((q) => <path key={q} d={`M${q} -88V-128`} stroke={WOOD[mode].dark} strokeWidth={8} strokeLinecap="round" />)}<path d="M-188 -118H-138M138 -118H188" stroke={WOOD[mode].mid} strokeWidth={7} strokeLinecap="round" />
      {table && <g transform="translate(0 -100)">
        <Stool x={TABLE_CHAIRS.back[0]} y={TABLE_CHAIRS.back[1]} mode={mode} color={seat(mode, 0)} /><Stool x={TABLE_CHAIRS.left[0]} y={TABLE_CHAIRS.left[1]} mode={mode} color={seat(mode, 1)} /><Stool x={TABLE_CHAIRS.right[0]} y={TABLE_CHAIRS.right[1]} mode={mode} color={seat(mode, 3)} />
        <RoundTable mode={mode} felt={CLIFF_FELT[mode]} />
        <Stool x={TABLE_CHAIRS.front[0]} y={TABLE_CHAIRS.front[1]} mode={mode} color={seat(mode, 2)} />
      </g>}
      <StoneLamp x={-170} y={-150} s={0.8} mode={mode} /><StoneLamp x={172} y={-150} s={0.8} mode={mode} />
    </>
  );
};
const Snacks: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const w = WOOD[mode], L = lampLevel(mode), stripe = pick(mode, ['#ff7d61', '#fff4dc'], ['#d8606a', '#efc9b8'], ['#8c3f66', '#bfb0cf']);
  const pop = (a: number, b: number, r = 9) => <g key={`${a},${b}`} fill="#fff1b8"><circle cx={a} cy={b} r={r} /><circle cx={a + r * 0.8} cy={b + 3} r={r * 0.75} /><circle cx={a - r * 0.7} cy={b + 3} r={r * 0.7} /></g>;
  return (
    <>
      <GlowDot x={-84} y={-108} r={130} o={L * 0.8} /><GlowDot x={96} y={-110} r={130} o={L * 0.8} />
      {/* 飲料攤 */}
      <g transform="translate(-92 -54)">
        <ellipse cy={2} rx={84} ry={12} {...shade()} />
        <path d="M-66 -140V0M66 -140V0" stroke={w.dark} strokeWidth={8} />
        <rect x={-72} y={-58} width={144} height={58} rx={8} fill={w.mid} /><rect x={-78} y={-66} width={156} height={13} rx={6} fill={w.light} />
        {[[-44, C.coral], [-10, C.mint], [24, C.gold]].map(([a, c]) => <g key={a} transform={`translate(${a} -66)`}><path d="M-12 -34H12L9 0H-9Z" fill={c as string} /><path d="M-12 -34H12L11.3 -27H-11.3Z" fill="#fffdf6" opacity={0.7} /><path d="M3 -34L12 -48" stroke="#fffdf6" strokeWidth={3} strokeLinecap="round" /></g>)}
        <rect x={-40} y={-44} width={80} height={28} rx={8} fill="#fffdf6" /><Ink x={0} y={-24} size={18} fill="#4b2f6e">果汁</Ink>
        {Array.from({length: 6}, (_, i) => <path key={i} d={`M${-84 + i * 28} -126L${-66 + i * 22} -160H${-44 + i * 22}L${-56 + i * 28} -126a14 13 0 0 1 -28 0Z`} fill={stripe[i % 2]} />)}
      </g>
      {/* 爆米花車 */}
      <g transform="translate(100 -40)">
        <ellipse cy={2} rx={70} ry={12} {...shade()} />
        {[-38, 38].map((q) => <g key={q}><circle cx={q} cy={-14} r={15} fill={w.dark} /><circle cx={q} cy={-14} r={5} fill={C.gold} /></g>)}
        <rect x={-58} y={-68} width={116} height={46} rx={8} fill={stripe[0]} /><rect x={-58} y={-68} width={116} height={10} fill={C.night} opacity={0.14} />
        <rect x={-52} y={-148} width={104} height={82} rx={8} fill={pick(mode, '#e8fbf4', '#ffe3d6', '#4a4478')} stroke={w.dark} strokeWidth={5} />
        {[[-30, -76], [-8, -78], [16, -75], [32, -80], [-20, -92], [4, -94], [24, -96]].map(([a, b]) => pop(a, b))}
        <g className="op-ripple">{[[-28, -122, 6], [8, -130, 7], [32, -118, 5]].map(([a, b, r]) => pop(a, b, r))}</g>
        <path d="M-64 -148Q0 -190 64 -148Z" fill={stripe[0]} /><rect x={-34} y={-58} width={68} height={28} rx={8} fill="#fffdf6" /><Ink x={0} y={-38} size={18} fill="#b8303c">爆米花</Ink>
      </g>
      {/* 招牌：兩個 9，壞了一個 */}
      <g transform="translate(2 -172)"><rect x={-36} y={-34} width={72} height={50} rx={12} fill="#2d1f55" /><Ink x={-14} y={6} size={40} fill={L > 0 ? '#ffd24a' : '#ffc862'}>9</Ink><Ink x={15} y={6} size={40} fill={L > 0 ? '#5a4a80' : '#ffc862'}>9</Ink><path d="M0 16V46" stroke={w.dark} strokeWidth={6} />{L > 0 && <GlowDot x={-14} y={-8} r={36} />}</g>
    </>
  );
};
const KukuHarbor: React.FC<{mode: TimeOfDay}> = ({mode}) => (
  <>
    <Harbor mode={mode} rows={[{to: '免費搭乘　往入口島'}, {to: '海風很大　抓好帽子'}]} />
    {[[-190, '1'], [-122, '1'], [-54, '1']].map(([q, n]) => <g key={q} transform={`translate(${q} -118)`}><circle r={13} fill="#fffdf6" stroke={WOOD[mode].dark} strokeWidth={3} /><Ink x={0} y={5} size={13} fill="#4b2f6e">{n}</Ink></g>)}
    {mode !== 'day' && [[-10, -16], [150, -20], [190, -68]].map(([a, b], i) => <g key={a} className="op-twinkle" style={{animationDelay: `${-i}s`}} fill="#ffd27a" opacity={0.6}>{PIPS[i + 3].map(([p, q], j) => <ellipse key={j} cx={a + p * 8} cy={b + q * 4} rx={3.4} ry={1.8} />)}</g>)}
  </>
);
const Domino: React.FC<{x: number; y: number; r?: number; mode: TimeOfDay; flat?: boolean; i: number}> = ({x, y, r = 0, mode, flat, i}) => {
  const face = DIE[mode].face, pip = i % 3 === 0 ? C.coral : '#4b2f6e';
  return flat ? (
    <g transform={`translate(${x} ${y}) rotate(${r})`}><rect x={-22} y={-7} width={44} height={20} rx={5} {...shade(0.18)} /><rect x={-22} y={-10} width={44} height={20} rx={5} fill={face} /><path d="M0 -8V8" stroke={pip} strokeWidth={2} /><circle cx={-11} r={3} fill={pip} /><circle cx={7} cy={-3} r={3} fill={pip} /><circle cx={15} cy={3} r={3} fill={pip} /></g>
  ) : (
    <g transform={`translate(${x} ${y}) rotate(${r})`}><ellipse rx={15} ry={5} {...shade()} /><rect x={-9} y={-46} width={24} height={46} rx={5} fill={DIE[mode].side} /><rect x={-12} y={-46} width={21} height={46} rx={5} fill={face} /><path d="M-10 -23H7" stroke={pip} strokeWidth={2} /><circle cx={-1.5} cy={-34} r={3.4} fill={pip} /><circle cx={-6} cy={-16} r={3} fill={pip} /><circle cx={3} cy={-8} r={3} fill={pip} /></g>
  );
};
const DominoBeach: React.FC<{mode: TimeOfDay}> = ({mode}) => (
  <>
    <Palm x={188} y={-150} s={0.7} sway={3} leaf={LEAF[mode].a} />
    {/* 晚上倒下的骨牌排成一條路 */}
    {mode === 'night'
      ? Array.from({length: 9}, (_, i) => <Domino key={i} i={i} flat x={-184 + i * 36} y={-160 + Math.sin(i / 1.3) * 18} r={Math.cos(i / 1.3) * 22} mode={mode} />)
      : Array.from({length: 9}, (_, i) => <Domino key={i} i={i} x={-182 + i * 30} y={-166 + Math.sin(i / 1.5) * 16} r={i > 5 ? (i - 5) * 16 : 0} mode={mode} />)}
    {mode === 'night' && <><GlowDot x={-184} y={-160} r={40} color="#c9d8ff" /><GlowDot x={104} y={-150} r={50} color="#c9d8ff" /></>}
    {/* 倒成一朵花 */}
    {Array.from({length: 7}, (_, i) => { const a = (i / 7) * Math.PI * 2; return <Domino key={i} i={i} flat x={-84 + Math.cos(a) * 46} y={-74 + Math.sin(a) * 30} r={(Math.atan2(Math.sin(a) * 30, Math.cos(a) * 46) * 180) / Math.PI} mode={mode} />; })}
    <circle cx={-84} cy={-74} r={14} fill={C.gold} />
    <Bench x={98} y={-44} w={96} mode={mode} />
    {mode === 'night' && [[-182, -170], [-92, -164], [-84, -74], [-10, -150]].map(([a, b], i) => <circle key={i} className="op-twinkle" style={{animationDelay: `${-i * 0.6}s`}} cx={a} cy={b - 20} r={3} fill="#fff4dc" />)}
  </>
);
const CalmBench: React.FC<{mode: TimeOfDay}> = ({mode}) => {
  const k = LEAF[mode], w = WOOD[mode];
  return (
    <>
      <ellipse cx={-128} cy={-92} rx={58} ry={12} {...shade()} /><path d="M-136 -92Q-124 -140 -132 -168" fill="none" stroke={w.dark} strokeWidth={18} strokeLinecap="round" />
      {[[-170, -184, 40], [-96, -188, 42], [-134, -216, 50]].map(([a, b, r]) => <circle key={a} cx={a} cy={b} r={r} fill={a === -134 ? k.b : k.a} />)}
      <g transform="translate(38 -62)">
        <ellipse rx={130} ry={14} {...shade()} />
        {[-96, 86].map((q) => <rect key={q} x={q} y={-34} width={11} height={34} rx={4} fill={w.dark} />)}
        <rect x={-114} y={-108} width={228} height={46} rx={14} fill={w.light} /><path d="M-90 -64V-34M90 -64V-34" stroke={w.dark} strokeWidth={8} />
        <rect x={-102} y={-98} width={204} height={26} rx={9} fill={pick(mode, '#fff4dc', '#ffe0d0', '#cfc7ea')} /><Ink x={0} y={-79} size={19} fill="#4b2f6e">歸零也很好</Ink>
        <rect x={-120} y={-44} width={240} height={18} rx={8} fill={w.mid} />
      </g>
      <g transform="translate(170 -36)"><ellipse rx={16} ry={5} {...shade()} /><path d="M-13 -30H13L10 0H-10Z" fill={pick(mode, C.mint, '#5fae9f', '#3d7f92')} /><path d="M-13 -30H13" stroke="#fffdf6" strokeWidth={4} /></g>
      {[[-64, -22], [-44, -30], [128, -18]].map(([a, b]) => <g key={a} transform={`translate(${a} ${b})`} fill={pick(mode, '#fff8ea', '#ffd9b8', '#c9d8ff')}>{[[-5, 0], [5, 0], [0, -5], [0, 5]].map(([p, q]) => <circle key={`${p},${q}`} cx={p} cy={q} r={4} />)}<circle r={3} fill={C.gold} /></g>)}
      <StoneLamp x={-184} y={-24} mode={mode} />
    </>
  );
};

export type KukuCellId = 'dicelamp' | 'bignumber' | 'steps' | 'signup' | 'reversetable' | 'cliffedge' | 'snacks' | 'pier' | 'domino' | 'calmbench';
export const KUKU_CELLS: {id: KukuCellId; name: string; col: number; row: number; ground: GroundKind; Things: React.FC<{mode: TimeOfDay}>}[] = [
  {id: 'dicelamp', name: '骰子燈架', col: 0, row: 0, ground: 'stone', Things: DiceLamp},
  {id: 'bignumber', name: '數字塔', col: 1, row: 0, ground: 'stone', Things: NumberTower},
  {id: 'steps', name: '九十九階', col: 2, row: 0, ground: 'stone', Things: Steps},
  {id: 'signup', name: '報名處', col: 0, row: 1, ground: 'stone', Things: Signup},
  {id: 'reversetable', name: '迴轉牌桌', col: 1, row: 1, ground: 'grass', Things: ReverseTable},
  {id: 'cliffedge', name: '崖邊牌桌', col: 2, row: 1, ground: 'stone', Things: CliffTable},
  {id: 'snacks', name: '點心攤', col: 3, row: 1, ground: 'sand', Things: Snacks},
  {id: 'pier', name: '碼頭', col: 0, row: 2, ground: 'wood', Things: KukuHarbor},
  {id: 'domino', name: '骨牌沙灘', col: 1, row: 2, ground: 'sand', Things: DominoBeach},
  {id: 'calmbench', name: '冷靜長椅', col: 2, row: 2, ground: 'grass', Things: CalmBench},
];
export const KukuCell: React.FC<SceneProps & {id: KukuCellId; ground?: boolean}> = ({x = 0, y = 0, mode = 'day', id, ground = true}) => {
  const c = KUKU_CELLS.find((q) => q.id === id)!;
  return (
    <g transform={`translate(${x} ${y})`}>
      <style>{KIT_CSS}</style>
      {ground && <GroundTile kind={c.ground} mode={mode} seed={c.col * 7 + c.row * 3 + 41} />}
      <c.Things mode={mode} />
    </g>
  );
};

/** 遠景：骰子燈架與 99 塔。原點是島的水面中央 */
export const KukuIsland: React.FC<SceneProps & {scale?: number}> = ({x = 0, y = 0, scale = 1, mode = 'day'}) => {
  const id = useSvgId(), k = mode === 'night' ? NIGHT_ISLAND_THEME : ISLAND_THEME[mode], w = WOOD[mode], L = lampLevel(mode);
  return (
    <g transform={`translate(${x} ${y}) scale(${scale})`}>
      <style>{KIT_CSS}</style><defs><Glow id={`${id}-glow`} /></defs>
      {L > 0 && <ellipse cx={20} cy={-200} rx={430} ry={300} fill={`url(#${id}-glow)`} opacity={L * 0.55} />}
      <Ground f={0} k={k} />
      {/* 99 塔 */}
      <path d="M94 -86L112 -300H178L196 -86Z" fill={pick(mode, '#8768bd', '#5b3d86', '#3b2d70')} />
      <GlowDot x={145} y={-338} r={130} o={L} color="#ff6f7d" />
      <rect x={82} y={-384} width={126} height={88} rx={22} fill={pick(mode, '#fff4dc', '#ffe0d0', '#2d1f55')} stroke={w.dark} strokeWidth={8} /><Ink x={145} y={-315} size={68} fill={L > 0 ? '#ff5b6b' : '#d8413c'}>99</Ink>
      <path d="M78 -382Q145 -424 212 -382Z" fill={w.roof} /><Flag x={145} y={-404} h={40} color={C.mint} mode={mode} />
      {/* 骰子燈架 */}
      <Die x={-190} y={-84} s={76} n={4} mode={mode} lit /><Die x={-104} y={-80} s={82} n={6} mode={mode} lit delay={0.6} /><Die x={-18} y={-88} s={70} n={3} mode={mode} lit delay={1.2} />
      <Die x={-148} y={-166} s={68} n={2} mode={mode} lit r={-5} delay={1.8} /><Die x={-62} y={-166} s={66} n={5} mode={mode} lit r={5} delay={0.3} /><Die x={-106} y={-238} s={58} n={1} mode={mode} lit r={-7} delay={0.9} />
      <Flag x={-268} y={-70} h={96} color={C.coral} mode={mode} /><Flag x={250} y={-72} h={120} color={C.gold} mode={mode} />
      {[0, 1, 2, 3].map((i) => <rect key={i} x={20 + i * 9} y={-64 - i * 9} width={64 - i * 6} height={11} rx={4} fill={STONE[mode][i % 2 ? 'a' : 'b']} />)}
    </g>
  );
};
