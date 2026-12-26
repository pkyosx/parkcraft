/** 入口島：11 格場景（不含地面）與居民站位。原點在格子底部中央 */
import React from 'react';
import {C} from './tokens';
import {Octopus} from './characters';
import {Palm} from './island-base';
import {GlowDot, LEAF, PaperLamp, Rock, STONE, StoneLamp, WOOD, lampLevel, pick, shade, tone} from './kit';
import {useSvgId} from './util';
import {Bench, Ink, WATER} from './props';
import {ABOVE_BOARD, Bush, Jetty, Juices, PIER_SEATS, Parasol, Stall, bench, ground, group, seaward} from './scenery';
import type {Clear, P, Seat} from './scenery';

const BULBS = [C.coral, C.gold, C.mint, C.lilac];
/** 掛滿燈的大拱門，底部中央在 (x, y)，寬約 330、高約 250 */
export const Arch: React.FC<P & {x: number; y: number; s?: number; glow?: [number, number]}> = ({x, y, s = 1, glow = [230, 230], mode}) => {
  const L = lampLevel(mode), k = pick(mode, ['#8768bd', '#6d4590', '#a88ad6'], ['#6a4594', '#4f2f74', '#8f66b4'], ['#473684', '#33255f', '#6a55aa']);
  return (
    <g transform={`translate(${x} ${y}) scale(${s})`}>
      <GlowDot x={0} y={-150} r={glow[0]} ry={glow[1]} o={L * 0.7} /><ellipse cx={-130} rx={44} ry={9} {...shade()} /><ellipse cx={130} rx={44} ry={9} {...shade()} />
      <path d="M-160 0V-130A160 118 0 0 1 160 -130V0H100V-122A100 66 0 0 0 -100 -122V0Z" fill={k[0]} /><path d="M100 0V-122A100 66 0 0 0 -100 -122V0H-112V-124A112 76 0 0 1 112 -124V0Z" fill={k[1]} />
      {[-130, 130].map((a) => <g key={a}><rect x={a - 38} y={-14} width={76} height={14} rx={5} fill={k[1]} /><path d={`M${a - 24} -34V-96M${a + 8} -34V-96`} stroke={k[2]} strokeWidth={5} strokeLinecap="round" opacity={0.6} /></g>)}
      <rect x={-124} y={-222} width={248} height={70} rx={22} fill={mode === 'night' ? '#ffe9b4' : tone('#fff4dc', mode)} stroke={k[1]} strokeWidth={7} /><Ink x={0} y={-181} size={40} fill="#4b2f6e">八爪樂園</Ink><Ink x={0} y={-160} size={16} fill="#7353a6">ParkCraft</Ink>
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

/* 考場（第 0 欄第 2 列）。座位點是椅面中央，地板在它下面 14。前後兩排錯開，臉不會被桌子或別人擋住 */
export const EXAM_SEATS: [number, number][] = [[-162, -82], [-42, -82], [78, -82], [-102, -16], [18, -16], [138, -16]];
/** 考場給程式用的位置（單位同格子圖，原點在格子底部中央）。wall：告示牌，x 是中心、y 是名單底邊、w 是可寫字寬度。door：門口。pierDoor：碼頭那一格上走過來的起點 */
export const EXAM_HALL = {wall: {x: -31, y: -184, w: 164}, door: {x: 175, y: -118}, pierDoor: {x: -150, y: -70}};
const ExamDesk: React.FC<P & {x: number; y: number}> = ({x, y, mode}) => {
  const w = WOOD[mode];
  return <g transform={`translate(${x} ${y})`}><path d="M-24 -13V13M24 -13V13" stroke={w.dark} strokeWidth={6} strokeLinecap="round" /><rect x={-27} y={-14} width={54} height={9} rx={3} fill={w.mid} /><rect x={-30} y={-21} width={60} height={9} rx={4} fill={w.light} /></g>;
};
/** 只有六張桌子。要讓桌子在考生前面，就在人物之後再畫一次這一層 */
export const ExamDesks: React.FC<P> = ({mode}) => <>{EXAM_SEATS.map(([x, y]) => <ExamDesk key={`${x} ${y}`} x={x} y={y} mode={mode} />)}</>;
/* 旅人留言牆那一格：左半是看留言的居民，右半是小報攤門前的 7 個站位（第一個是主編，在門前正中） */
const WALL_SEATS: Seat[] = [[-170, -44], [-132, -6], [-50, -44], [-72, -6], [-110, -44], [-188, -6]].map(([x, y]) => ({kind: 'stand', x, y}));
export const PRESS_SEATS: Seat[] = [[122, -52], [58, -52], [186, -52], [10, -6], [72, -6], [134, -6], [196, -6]].map(([x, y]) => ({kind: 'stand', x, y, ...(x > 122 && {flip: true})}));
const SCENES: Record<string, React.FC<P>> = {
  breeze: ({mode}) => {
    const w = WOOD[mode], L = lampLevel(mode);
    return <>
      <path d="M-206 -206H206M-206 -178H206" stroke={w.mid} strokeWidth={8} strokeLinecap="round" />{[-178, -89, 0, 89, 178].map((a) => <g key={a}><rect x={a - 7} y={-224} width={14} height={72} rx={5} fill={w.dark} /><GlowDot x={a} y={-232} r={46} o={L} /><circle cx={a} cy={-230} r={8} fill={L ? '#ffe98f' : tone('#fff4dc', mode)} /></g>)}
      <Gull x={48} y={-210} mode={mode} /><Bench x={-104} y={-112} w={104} mode={mode} /><Bench x={112} y={-120} w={104} mode={mode} />
    </>;
  },
  arch: ({mode}) => <><Arch x={0} y={-92} s={0.98} glow={[228, 132]} mode={mode} /><Bush x={-190} y={-84} s={0.8} mode={mode} /><Bush x={190} y={-84} s={0.8} mode={mode} /></>,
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
    const w = WOOD[mode], notes = ['#fff8ea', '#ffe08a', '#bfe9df', '#ffc7bb', '#dccff5'], L = lampLevel(mode), cream = tone('#fff4dc', mode), mint = tone(C.mint, mode), gold = tone(C.gold, mode), inside = pick(mode, '#f6dfba', '#ffd28a', '#ffd98a');
    return <>
      <ellipse cy={-94} rx={204} ry={13} {...shade()} />
      {/* 留言牆：縮到左邊，右邊讓給小報攤 */}
      <rect x={-200} y={-222} width={238} height={128} rx={10} fill={w.mid} /><rect x={-210} y={-234} width={256} height={20} rx={8} fill={w.roof} /><path d="M-188 -96V-216" stroke={w.dark} strokeWidth={11} />
      {Array.from({length: 15}, (_, i) => { const c = i % 5, r = Math.floor(i / 5), x = -163 + c * 40 + (r % 2) * 7, y = -192 + r * 35; return <g key={i} transform={`translate(${x} ${y}) rotate(${((i * 37) % 17) - 8})`}><rect x={-15} y={-14} width={30} height={28} rx={2} fill={tone(notes[(i * 3) % 5], mode)} />{i === 6 ? <g fill="#7353a6"><circle cy={-3} r={6} /><path d="M-6 0v7M-2 1v8M2 1v8M6 0v7" stroke="#7353a6" strokeWidth={2.4} strokeLinecap="round" /></g> : <path d="M-9 -5H9M-9 1H6M-9 7H2" stroke={C.ink} strokeWidth={1.8} opacity={0.45} />}<circle cy={-13} r={2.6} fill={tone(C.coral, mode)} /></g>; })}
      <rect x={-150} y={-262} width={136} height={38} rx={12} fill={mode === 'night' ? '#ffe9b4' : '#4b2f6e'} stroke={w.light} strokeWidth={4} /><Ink x={-82} y={-235} size={24} fill={mode === 'night' ? '#4b2f6e' : '#fff4dc'}>留言牆</Ink>{L > 0 && <PaperLamp x={-190} y={-218} s={0.8} mode={mode} color={C.gold} />}
      {/* 小報攤 */}
      <GlowDot x={126} y={-150} r={96} o={L * 0.6} />
      <rect x={42} y={-224} width={166} height={130} rx={6} fill={mint} /><rect x={42} y={-108} width={166} height={14} rx={4} fill={w.dark} />
      {/* 窗口的打字機 */}
      <rect x={52} y={-194} width={74} height={56} rx={8} fill={inside} />
      <rect x={74} y={-184} width={30} height={24} fill="#fffdf6" /><path d="M79 -177H99M79 -171H95" stroke={C.ink} strokeWidth={2} opacity={0.45} />
      <path d="M62 -140L68 -164H110L116 -140Z" fill="#4b2f6e" /><path d="M72 -154h4M84 -154h4M96 -154h4M78 -146h4M90 -146h4M102 -146h4" stroke="#fff4dc" strokeWidth={4} strokeLinecap="round" /><circle cx={61} cy={-164} r={4} fill={gold} /><circle cx={117} cy={-164} r={4} fill={gold} />
      <rect x={46} y={-140} width={86} height={11} rx={4} fill={w.light} />
      {/* 門 */}
      <path d="M138 -94V-190H192V-94Z" fill={w.dark} /><path d="M144 -94V-184H186V-94Z" fill={inside} /><path d="M186 -184L200 -176V-88L186 -94Z" fill={w.light} /><circle cx={195} cy={-134} r={3.5} fill={gold} />
      {/* 棚子與招牌 */}
      <path d="M34 -212L48 -236H202L216 -212Z" fill={tone(C.coral, mode)} />
      {Array.from({length: 7}, (_, i) => <path key={i} d={`M${34 + i * 26} -212h26a13 10 0 0 1 -26 0Z`} fill={i % 2 ? tone(C.coral, mode) : cream} />)}
      <rect x={52} y={-282} width={146} height={48} rx={12} fill="#fffdf6" stroke={w.dark} strokeWidth={5} /><Ink x={125} y={-249} size={29} fill="#4b2f6e">島上小報</Ink>
      {/* 報架 */}
      <path d="M8 -84L14 -148M48 -84L42 -148" stroke={w.dark} strokeWidth={5} strokeLinecap="round" />
      {[-146, -124, -102].map((y) => <g key={y}><rect x={10} y={y} width={36} height={18} rx={2} fill={tone('#fffdf6', mode)} stroke={w.dark} strokeWidth={1.5} /><path d={`M15 ${y + 5}H41`} stroke={C.ink} strokeWidth={3.5} /><path d={`M15 ${y + 11}H27M31 ${y + 11}H41M15 ${y + 15}H27M31 ${y + 15}H41`} stroke={C.ink} strokeWidth={1.4} opacity={0.5} /></g>)}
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
  juice: ({mode}) => <><Stall x={-26} w={252} glow={[196, 170]} name="果汁吧" color={C.gold} mode={mode}><Juices colors={[C.coral, C.gold, C.mint, C.octo, '#ff9d86', C.gold, C.mint]} /></Stall>{[-120, -72, -24, 24, 72].map((a, i) => <PaperLamp key={a} x={a} y={-206} s={0.62} mode={mode} color={i % 2 ? C.mint : C.coral} />)}<Palm x={154} y={-124} s={0.62} sway={4} leaf={LEAF[mode].a} /></>,
  /* 靜靜小屋：石屋、敞開的木門、圓窗；黃昏的夕陽從圓窗進來，在地上畫一個完整的橘色圓 */
  jail: ({mode}) => {
    const s = STONE[mode], w = WOOD[mode], L = lampLevel(mode), sun = useSvgId(), frame = tone('#fff4dc', mode), glass = pick(mode, '#a9e0ea', '#ffb35c', '#ffd98a');
    return <>
      <GlowDot x={0} y={-140} r={140} o={L * 0.5} /><ellipse cy={-70} rx={138} ry={15} {...shade()} />
      <path d="M-122 -72V-196Q-122 -240 0 -244Q122 -240 122 -196V-72Z" fill={s.b} /><path d="M66 -72V-236Q122 -226 122 -196V-72Z" fill={s.a} /><path d="M-116 -110H-70M-60 -92H-30M-104 -150H-82M74 -98H112M-96 -204H-54M44 -222H84M20 -92H54" stroke={s.c} strokeWidth={4} strokeLinecap="round" opacity={0.6} />
      <circle cx={-34} cy={-156} r={44} fill={w.mid} /><circle cx={-34} cy={-156} r={35} fill={glass} /><path d="M-34 -191V-121M-69 -156H1" stroke={frame} strokeWidth={4} /><circle cx={-34} cy={-156} r={35} fill="none" stroke={frame} strokeWidth={3} />
      <path d="M38 -72V-148a33 33 0 0 1 66 0V-72Z" fill={w.mid} /><path d="M45 -72V-148a26 26 0 0 1 52 0V-72Z" fill={pick(mode, '#f3c795', '#f2b172', '#ffd98a')} />
      <path d="M102 -72V-148Q103 -178 118 -181Q136 -178 137 -150V-62Z" fill={w.light} /><path d="M113 -76V-175M125 -73V-175" stroke={w.dark} strokeWidth={2.4} strokeLinecap="round" opacity={0.55} /><circle cx={129} cy={-116} r={4} fill={tone(C.gold, mode)} />
      <rect x={36} y={-76} width={70} height={10} rx={4} fill={s.c} />
      {mode === 'dusk' && <><path d="M-69 -156L-84 -40H-4L1 -156Z" fill="#ffb35c" opacity={0.16} /><radialGradient id={sun}><stop offset="0" stopColor="#ff8a2a" stopOpacity=".6" /><stop offset=".65" stopColor="#ff8a2a" stopOpacity=".5" /><stop offset=".85" stopColor="#ff8a2a" stopOpacity=".28" /><stop offset="1" stopColor="#ff8a2a" stopOpacity="0" /></radialGradient><ellipse cx={-44} cy={-40} rx={46} ry={32} fill={`url(#${sun})`} /></>}
      <ellipse cx={72} cy={-69} rx={24} ry={5} {...shade()} /><Octopus x={72} y={-68} size={50} look={[-0.5, 0]} bodyColor={mode === 'night' ? C.octo : tone(C.octo, mode)} headphoneColor={tone(C.lilac, mode)} />
      <rect x={-72} y={-268} width={128} height={34} rx={10} fill="#4b2f6e" stroke={s.c} strokeWidth={4} /><Ink x={-8} y={-243} size={22} fill="#fff4dc">靜靜小屋</Ink>
      <Bush x={-164} y={-82} s={0.8} mode={mode} /><Rock x={174} y={-84} w={54} mode={mode} moss />
    </>;
  },
  police: ({mode}) => {
    const s = STONE[mode], w = WOOD[mode], L = lampLevel(mode), roof = tone('#4f6db8', mode), roofHi = tone('#7390d6', mode), cream = tone('#fff4dc', mode), dark = pick(mode, '#4a4560', '#3a2f4c', '#15122e'), inside = pick(mode, '#f6dfba', '#ffd28a', '#ffd98a');
    return <>
      <GlowDot x={-56} y={-130} r={130} o={L * 0.5} /><ellipse cy={-72} rx={180} ry={14} {...shade()} />
      <path d="M-162 -72V-226H162V-72Z" fill={s.b} /><path d="M118 -72V-226H162V-72Z" fill={s.a} /><path d="M-156 -96H-144M-154 -152H-140M122 -96H152M130 -190H156M18 -204H42" stroke={s.c} strokeWidth={4} strokeLinecap="round" opacity={0.6} />
      {/* 屋簷與招牌 */}
      <rect x={-182} y={-240} width={364} height={28} rx={10} fill={roof} /><path d="M-170 -233H170" stroke={roofHi} strokeWidth={6} strokeLinecap="round" /><path d="M-142 -238L-122 -268H122L142 -238Z" fill={roof} />
      <rect x={-66} y={-302} width={132} height={46} rx={12} fill="#4b2f6e" stroke={cream} strokeWidth={4} /><Ink x={0} y={-269} size={29} fill="#fff4dc">派出所</Ink>
      <path d="M104 -268V-304" stroke={dark} strokeWidth={5} strokeLinecap="round" /><path d="M90 -298H118M94 -286H114" stroke={dark} strokeWidth={4} strokeLinecap="round" /><circle cx={104} cy={-307} r={6} fill={L ? '#ff9a80' : tone('#ff7a5c', mode)} className={L ? 'op-twinkle' : undefined} />
      {/* 敞開的正門：裡面是報案櫃台 */}
      <path d="M-134 -72V-190Q-134 -200 -124 -200H12Q22 -200 22 -190V-72Z" fill={s.c} /><path d="M-124 -72V-190H12V-72Z" fill={inside} />
      <path d="M-124 -190L-108 -180V-82L-124 -72ZM12 -190L-4 -180V-82L12 -72Z" fill={w.mid} /><circle cx={-113} cy={-130} r={3.5} fill={C.gold} /><circle cx={1} cy={-130} r={3.5} fill={C.gold} />
      <rect x={-102} y={-126} width={92} height={54} fill={w.mid} /><rect x={-106} y={-132} width={100} height={12} rx={4} fill={w.light} />
      {Array.from({length: 8}, (_, i) => <path key={i} d={`M${-92 + i * 10} -133l3 -12`} stroke={tone([C.coral, C.mint, '#4f6db8', C.gold][i % 4], mode)} strokeWidth={4} strokeLinecap="round" />)}
      <rect x={-94} y={-112} width={76} height={24} rx={5} fill={mode === 'night' ? '#ffe9a8' : cream} /><Ink x={-56} y={-94} size={17} fill="#4b2f6e">報案櫃台</Ink>
      <rect x={-140} y={-76} width={168} height={10} rx={4} fill={s.c} />
      {/* 屋簷下的小燈 */}
      <GlowDot x={-56} y={-190} r={62} o={L} /><path d="M-56 -212V-198" stroke={dark} strokeWidth={3} /><path d="M-70 -188Q-70 -200 -56 -200Q-42 -200 -42 -188Z" fill={dark} /><ellipse cx={-56} cy={-183} rx={10} ry={9} fill={L ? '#fff3b0' : cream} stroke={tone(C.gold, mode)} strokeWidth={3} />
      {/* 員工門 */}
      <rect x={36} y={-182} width={74} height={110} rx={8} fill={s.c} /><rect x={42} y={-176} width={62} height={104} rx={4} fill={w.dark} /><path d="M50 -124H96V-82H50Z" fill="none" stroke={w.mid} strokeWidth={4} /><circle cx={94} cy={-130} r={4.5} fill={C.gold} />
      <rect x={38} y={-166} width={70} height={28} rx={6} fill={cream} stroke={tone(C.coral, mode)} strokeWidth={3} /><Ink x={73} y={-147} size={15} fill="#4b2f6e">只限員工</Ink><rect x={36} y={-76} width={74} height={10} rx={4} fill={s.c} />
      {/* 監控室的小窗：只有小地圖 */}
      <rect x={118} y={-174} width={38} height={46} rx={6} fill={s.c} /><rect x={122} y={-170} width={30} height={38} rx={3} fill={L ? '#8fe0e6' : '#7fc7d8'} /><path d="M126 -160q6 -7 12 0q-6 6 -12 0ZM137 -144q6 -6 11 0q-5 6 -11 0Z" fill={LEAF.day.b} /><path d="M135 -156L142 -148" stroke="#fff4dc" strokeWidth={2} strokeDasharray="3 3" /><circle cx={145} cy={-160} r={3} fill={C.coral} />
      <Bush x={-188} y={-80} s={0.7} mode={mode} /><Bush x={188} y={-80} s={0.6} mode={mode} />
    </>;
  },
  exam: ({mode}) => {
    const w = WOOD[mode], L = lampLevel(mode), cream = tone('#fff4dc', mode), sand = tone('#f0dcc0', mode), roof = tone(C.coral, mode), glass = pick(mode, '#a9e0ea', '#ffb35c', '#4a5ba8'), sea = pick(mode, '#5fc4d6', '#c9789a', '#2b3a80');
    return <>
      <GlowDot x={-31} y={-140} r={170} ry={110} o={L * 0.45} />
      {/* 地板接到牆腳（上緣藏在牆後面） */}
      <path d="M-212 -132H212V-14a22 22 0 0 1 -22 22H-190a22 22 0 0 1 -22 -22Z" fill={sand} opacity={0.6} />
      {/* 正面牆、窗、屋簷 */}
      <path d="M-212 -128V-250H212V-128Z" fill={cream} /><rect x={-212} y={-140} width={424} height={14} fill={sand} />
      {[-202, 84].map((a) => <g key={a}><path d={`M${a} -170V-208a28 28 0 0 1 56 0V-170Z`} fill={glass} /><path d={`M${a} -170V-190q14 -7 28 0t28 0V-170Z`} fill={sea} /><path d={`M${a} -170V-208a28 28 0 0 1 56 0V-170ZM${a + 28} -235V-170`} fill="none" stroke={w.mid} strokeWidth={5} strokeLinejoin="round" /><rect x={a - 4} y={-172} width={64} height={9} rx={4} fill={w.light} /></g>)}
      <path d="M-212 -128V-250M212 -128V-250" stroke={w.mid} strokeWidth={9} strokeLinecap="round" />
      {/* 正面牆上的門，畫法同小報攤的門 */}
      <path d="M148 -128V-224H202V-128Z" fill={w.dark} /><path d="M154 -128V-218H196V-128Z" fill={pick(mode, '#5b4a68', '#ffc27a', '#ffd98a')} /><path d="M196 -218L210 -210V-122L196 -128Z" fill={w.light} /><circle cx={205} cy={-168} r={3.5} fill={tone(C.gold, mode)} />
      <rect x={150} y={-128} width={50} height={8} rx={3} fill={tone(C.gold, mode)} />
      {/* 空白告示牌 */}
      <rect x={-120} y={-244} width={178} height={66} rx={10} fill={w.mid} /><rect x={-113} y={-238} width={164} height={54} rx={6} fill={tone('#e8c79a', mode)} />{[-105, 43].map((a) => <circle key={a} cx={a} cy={-231} r={4} fill={tone(C.coral, mode)} />)}
      <path d="M-222 -250L-200 -268H200L222 -250Z" fill={roof} />
      {Array.from({length: 13}, (_, i) => <path key={i} d={`M${+(-222 + i * 34.15).toFixed(2)} -250h34.15a17.07 11 0 0 1 -34.15 0Z`} fill={i % 2 ? cream : roof} />)}
      <rect x={-85} y={-304} width={108} height={44} rx={13} fill="#4b2f6e" stroke={cream} strokeWidth={4} /><Ink x={-31} y={-272} size={30} fill="#fff4dc">考場</Ink>
      {[-132, 71].map((a) => <PaperLamp key={a} x={a} y={-250} s={0.5} mode={mode} color={C.gold} />)}
      {EXAM_SEATS.map(([x, y]) => <g key={`${x} ${y}`} transform={`translate(${x} ${y})`}><ellipse cy={14} rx={28} ry={5} {...shade()} /><path d="M-18 2V13M18 2V13" stroke={w.dark} strokeWidth={6} strokeLinecap="round" /><rect x={-24} y={-3} width={48} height={9} rx={4} fill={tone(C.lilac, mode)} /></g>)}
      <ExamDesks mode={mode} />
      <Bush x={-202} y={-4} s={0.55} mode={mode} />
    </>;
  },
  pier: ({mode}) => <Jetty mode={mode} title="船班" rows={[{to: '免費搭乘　往各座島'}, {to: '海風很大　抓好帽子'}]} />,
  luggage: ({mode}) => <>
    <Palm x={-168} y={-150} s={0.6} sway={-3} leaf={LEAF[mode].a} /><ellipse cx={-28} cy={-96} rx={112} ry={14} {...shade()} />
    <Case x={-92} y={-98} w={74} h={56} color={C.coral} mode={mode} /><Case x={-10} y={-94} w={86} h={68} color={C.octo} octo mode={mode} /><Case x={60} y={-98} w={52} h={78} color={C.mint} mode={mode} /><Case x={-76} y={-160} w={62} h={42} color={C.gold} r={-4} mode={mode} /><Case x={2} y={-170} w={58} h={36} color="#7aa7e8" r={5} mode={mode} /><Bench x={148} y={-118} w={92} mode={mode} /><StoneLamp x={194} y={-136} s={0.85} mode={mode} />
  </>,
  cliff: ({mode}) => <><Rock x={-176} y={-168} w={74} mode={mode} moss /><Rock x={182} y={-178} w={60} mode={mode} moss /><path d="M-130 -202H150" stroke={WOOD[mode].mid} strokeWidth={7} strokeLinecap="round" />{[-124, -56, 12, 80, 146].map((a) => <path key={a} d={`M${a} -168V-212`} stroke={WOOD[mode].dark} strokeWidth={9} strokeLinecap="round" />)}<Telescope x={-88} y={-110} s={1.05} mode={mode} /><Bench x={76} y={-116} w={108} mode={mode} /><StoneLamp x={178} y={-96} s={0.8} mode={mode} /></>,
};
export const GATE_CELLS = Object.keys(SCENES);
export const GateCell: React.FC<{id: string; mode: P['mode']}> = ({id, mode}) => { const Scene = SCENES[id]; return <Scene mode={mode} />; };
export const GATE_SEATS: Record<string, Seat[]> = {
  breeze: [...bench(-104, -112, 104), ...bench(112, -120, 104), ...seaward([[-22, -150], [38, -146]]), ...group(0).slice(0, 6)], arch: group(2), belltower: group(1), wall: WALL_SEATS,
  plaza: [...bench(-162, -138, 82), ...bench(162, -138, 82), ...ABOVE_BOARD], juice: group(2), jail: [], exam: [],
  /* 先站兩側與中間：不擋櫃台和員工門，也不踩到下面那格的招牌 */
  police: [{kind: 'stand', x: -140, y: -14}, {kind: 'stand', x: 142, y: -14, flip: true}, {kind: 'stand', x: 20, y: -62}, {kind: 'stand', x: -198, y: -60}, {kind: 'stand', x: 196, y: -60, flip: true}, {kind: 'stand', x: -58, y: -62}, {kind: 'stand', x: 98, y: -44, flip: true}, {kind: 'stand', x: -98, y: -40}],
  pier: PIER_SEATS, luggage: [...bench(148, -118, 92), ...ground([[-150, -52], [30, -44]]), ...group(2).slice(0, 6)], cliff: [...bench(76, -116, 108), ...seaward([[-34, -146], [152, -150]]), ...group(0).slice(0, 6)],
};
export const GATE_CLEAR: Record<string, Clear[]> = {
  breeze: [[-206, -240, 412, 60]], arch: [[-130, -312, 260, 78]], belltower: [[-54, -350, 108, 200]], wall: [[-200, -262, 238, 168], [34, -284, 182, 190]], plaza: [[-106, -220, 212, 130]],
  juice: [[-110, -270, 170, 50], [-150, -200, 250, 60]], jail: [[-122, -268, 244, 190]], exam: [[-120, -306, 178, 128]], police: [[-182, -308, 364, 238]], pier: [[-176, -260, 146, 76]], luggage: [[-130, -206, 220, 110]], cliff: [[-140, -200, 110, 90]],
};
