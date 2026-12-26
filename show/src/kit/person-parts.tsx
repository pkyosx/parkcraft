import React from 'react';
import {C} from './tokens';

/** 圓形子路徑；多個串在同一個 path 就是聯集 */
export const o = (x: number, y: number, r: number) => `M${x - r} ${y}a${r} ${r} 0 1 0 ${2 * r} 0a${r} ${r} 0 1 0 ${-2 * r} 0Z`;
const oval = (x: number, y: number, rx: number, ry: number) => `M${x - rx} ${y}a${rx} ${ry} 0 1 0 ${2 * rx} 0a${rx} ${ry} 0 1 0 ${-2 * rx} 0Z`;
/** 往夜色壓暗；拿來畫遠側的手腳與後面的頭髮，不必多疊一層 */
export const darken = (hex: string, a: number) => { const n = parseInt(hex.slice(1), 16), m = 0x17143a; return '#' + [16, 8, 0].map((q) => Math.round(((n >> q) & 255) * (1 - a) + ((m >> q) & 255) * a).toString(16).padStart(2, '0')).join(''); };
export const isDark = (hex: string) => { const n = parseInt(hex.slice(1), 16); return 0.299 * (n >> 16) + 0.587 * ((n >> 8) & 255) + 0.114 * (n & 255) < 120; };
export const shade = (d: string, a = 0.16) => <path d={d} fill={C.night} opacity={a} />;
export const light = (d: string, a = 0.28) => <path d={d} fill="#fff" opacity={a} />;
const line = (d: string, color: string, w: number, a = 1) => <path d={d} fill="none" stroke={color} strokeWidth={w} strokeLinecap="round" strokeLinejoin="round" opacity={a} />;

const INK = '#2b1d35';

// ───────── 頭（原點在頭中心） ─────────
const HEAD = 'M-75 -6C-75 -46 -42 -64 0 -64C42 -64 75 -46 75 -6C75 38 44 62 0 62C-44 62 -75 38 -75 -6Z';
export const personHead = (skin: string) => <>
  <path d={o(-73, 10, 14) + o(73, 10, 14)} fill={skin} />{shade(o(-76, 11, 6) + o(76, 11, 6), 0.14)}
  <path d={HEAD} fill={skin} />{shade('M-70 22C-58 48 -34 62 0 62C34 62 58 48 70 22C52 44 28 52 0 52C-28 52 -52 44 -70 22Z', 0.08)}
</>;
export const animalHead = (kind: string, skin: string) => <>
  <path d={HEAD} fill={skin} />
  {kind !== 'bear' && <path d="M-72 14L-88 30L-66 32L-76 46L-52 44ZM72 14L88 30L66 32L76 46L52 44Z" fill={skin} />}
  <path d={oval(0, 32, 33, 24)} fill="#fff7ea" opacity={0.9} />
</>;
export const robotHead = (skin: string) => <>
  {line('M50 -56L66 -90', '#b7b0d0', 7)}<path d={o(68, -94, 10)} fill={C.coral} />
  <path d={o(-77, 2, 15) + o(77, 2, 15)} fill={skin} />{shade(o(-80, 2, 7) + o(80, 2, 7), 0.25)}
  <rect x={-77} y={-63} width={154} height={123} rx={38} fill={skin} />
  {shade('M-77 24V22C-60 44 60 44 77 22V24C77 46 62 60 40 60H-40C-62 60 -77 46 -77 24Z', 0.1)}
  <rect x={-63} y={-42} width={126} height={87} rx={27} fill="#221c45" />
  {light('M-50 -30Q-40 -37 -22 -36Q-42 -28 -52 -16Q-55 -24 -50 -30Z', 0.18)}
</>;

/** 眼睛。open = 0 閉眼 */
export const eyes = (kind: string, open: number, skin: string, robot: boolean) => {
  const color = robot ? '#8ff5e6' : INK, white = !robot && isDark(skin), y = 4;
  const thin = white ? '#ffe9e0' : color;
  // 大笑時擠起來的 > <
  if (kind === 'laugh') return line(`M-39 ${y - 8}L-18 ${y + 1}L-39 ${y + 9}M39 ${y - 8}L18 ${y + 1}L39 ${y + 9}`, thin, 5.5);
  if (open < 0.3) return <>{line(`M-39 ${y + 1}Q-28 ${y + 10} -17 ${y + 1}M17 ${y + 1}Q28 ${y + 10} 39 ${y + 1}`, thin, 5)}
    {kind === 'lashes' && line(`M-38 ${y + 4}l-7 3M38 ${y + 4}l7 3`, thin, 3.5)}</>;
  if (kind === 'smiling') return line(`M-40 ${y + 5}Q-28 ${y - 11} -16 ${y + 5}M16 ${y + 5}Q28 ${y - 11} 40 ${y + 5}`, thin, 6);
  let balls: React.ReactNode;
  // 上眼瞼一律是拱形或持平：往鼻子斜下去看起來像在生氣
  // 愛睏：眼瞼半垂，往外側垂下去
  if (kind === 'sleepy') balls = <>{white && <path d="M-44 8Q-30 -2 -12 0Q-12 21 -28 21Q-41 20 -44 8ZM44 8Q30 -2 12 0Q12 21 28 21Q41 20 44 8Z" fill="#fff" />}<path d="M-39 6Q-29 0 -17 1Q-16 17 -28 17Q-38 17 -39 6ZM39 6Q29 0 17 1Q16 17 28 17Q38 17 39 6Z" fill={color} /><path d={o(-30, 8, 3) + o(26, 8, 3)} fill="#fff" />{line('M-45 9Q-31 -1 -13 0M45 9Q31 -1 13 0', thin, 4)}</>;
  else if (kind === 'sharp') balls = <>{white && <path d="M-45 2Q-30 -15 -12 1Q-18 16 -30 15Q-42 14 -45 2ZM45 2Q30 -15 12 1Q18 16 30 15Q42 14 45 2Z" fill="#fff" />}<path d="M-40 1Q-29 -11 -17 1Q-20 12 -29 12Q-38 11 -40 1ZM40 1Q29 -11 17 1Q20 12 29 12Q38 11 40 1Z" fill={color} />{line('M-15 -2Q-28 -13 -40 -4L-49 -11M15 -2Q28 -13 40 -4L49 -11', white ? INK : color, 4)}<path d={o(-31, -1, 3) + o(27, -1, 3)} fill="#fff" /></>;
  else {
    const big = kind === 'sparkle', lash = kind === 'lashes', rx = big ? 12 : lash ? 10 : 8.5, ry = big ? 15 : lash ? 13 : 11;
    balls = <>{white && <path d={oval(-28, y, rx + 4, ry + 3) + oval(28, y, rx + 4, ry + 3)} fill="#fff" />}
      <path d={oval(-28, y, rx, ry) + oval(28, y, rx, ry)} fill={color} />
      {big && !robot && <path d={oval(-28, y + 7, 8, 5) + oval(28, y + 7, 8, 5)} fill="#8d6cc9" />}
      <path d={big ? o(-32, y - 6, 5) + o(24, y - 6, 5) + o(-23, y + 6, 2.6) + o(33, y + 6, 2.6) : lash ? o(-31, y - 5, 4) + o(25, y - 5, 4) + o(-25, y + 5, 2) + o(31, y + 5, 2) : o(-31, y - 4, 3.2) + o(25, y - 4, 3.2)} fill="#fff" />
      {big && <path d="M-50 -14l3 6 6 3 -6 3 -3 6 -3 -6 -6 -3 6 -3ZM50 -14l3 6 6 3 -6 3 -3 6 -3 -6 -6 -3 6 -3Z" fill={robot ? color : '#ffc862'} />}
      {lash && line('M-36 -6Q-43 -9 -45 -16M-37 0Q-44 -1 -49 -6M36 -6Q43 -9 45 -16M37 0Q44 -1 49 -6', white ? INK : color, 3.8)}</>;
  }
  return open < 0.95 ? <g transform={`translate(0 ${y * (1 - open)}) scale(1 ${open})`}>{balls}</g> : balls;
};

export const mouth = (kind: string, skin: string, kindOfHead: 'person' | 'animal' | 'robot') => {
  const dark = kindOfHead === 'person' && isDark(skin), robot = kindOfHead === 'robot';
  const c = robot ? '#8ff5e6' : dark ? '#ffcdbd' : '#6b2b3f', inside = robot ? '#8ff5e6' : '#6b2336', y = kindOfHead === 'animal' ? 4 : 0;
  const inner = <>
    {kind === 'grin' ? <><path d="M-19 24Q0 29 19 24Q17 48 0 48Q-17 48 -19 24Z" fill={inside} stroke={dark ? c : undefined} strokeWidth={dark ? 2.5 : undefined} /><path d="M-10 43Q0 35 10 43Q0 50 -10 43Z" fill={robot ? '#221c45' : '#ff8d94'} />{!robot && <path d="M-15 27Q0 31 15 27L14 31Q0 34 -14 31Z" fill="#fff" />}</>
      : kind === 'calm' ? line('M-9 32H9', c, 4.5)
      : kind === 'talk' ? <path d={oval(0, 34, 9, 7.5)} fill={inside} stroke={dark ? c : undefined} strokeWidth={dark ? 3 : undefined} />
      : kind === 'shy' ? <>{line('M-7 31Q0 37 7 31', c, 4)}{line('M-52 18l-5 9M-44 19l-5 9M50 18l-5 9M58 19l-5 9', '#ff5f7a', 3.5, 0.85)}</>
      : kind === 'cheeky' ? <><path d="M-4 30H14V40Q14 49 5 49Q-4 49 -4 40Z" fill="#ff7f8c" />{line('M5 34V42', '#c9485f', 2)}{line('M-15 27Q0 37 17 26', c, 4.5)}</>
      : kind === 'wow' ? <path d={oval(0, 35, 9, 11)} fill={inside} stroke={dark ? c : undefined} strokeWidth={dark ? 3 : undefined} />
      : line('M-13 28Q0 41 13 28', c, 4.5)}
  </>;
  return y ? <g transform={`translate(0 ${y})`}>{inner}</g> : inner;
};

export const nose = (kind: string, skin: string) => {
  if (kind === 'person') return <path d={oval(0, 18, 6, 3.5)} fill={isDark(skin) ? '#2a0f0a' : '#b4533f'} opacity={0.3} />;
  if (kind === 'robot') return null;
  return <><path d="M-9 16Q0 12 9 16Q6 24 0 25Q-6 24 -9 16Z" fill={kind === 'cat' || kind === 'rabbit' ? '#f07f98' : '#3a2636'} />
    {kind === 'cat' && line('M-48 22L-84 16M-48 32L-82 36M48 22L84 16M48 32L82 36', isDark(skin) ? '#e8e2f5' : '#8a6a6a', 2.5, 0.8)}
    {kind === 'rabbit' && <path d="M-6 25h5.5v7h-5.5zM1 25h5.5v7H1z" fill="#fff" stroke="#d9c8c8" strokeWidth={1} opacity={0.9} />}</>;
};

export const mark = (id: string, skin: string, hair: string, robot: boolean) => {
  const dark = robot || isDark(skin);
  switch (id) {
    case 'freckles': return <path d={[[-52, 18], [-42, 23], [-33, 17], [33, 17], [42, 23], [52, 18]].map(([x, y]) => o(x, y, 3.3)).join('')} fill={dark ? '#f0b48c' : '#94472c'} />;
    case 'blush': return <path d={oval(-47, 24, 14, 8) + oval(47, 24, 14, 8)} fill="#ff5f7a" opacity={dark ? 0.7 : 0.5} />;
    case 'mole': return <path d={o(robot ? 46 : 36, robot ? 30 : 33, 4.2)} fill={robot ? '#ffc862' : dark ? '#1a0806' : '#4a2a26'} />;
    case 'bandage': return <g transform="translate(48 29) rotate(-28)"><rect x={-19} y={-8} width={38} height={16} rx={8} fill="#f4a988" /><rect x={-7} y={-8} width={14} height={16} fill="#ffe6c4" /><path d={o(-13, 0, 1.6) + o(13, 0, 1.6)} fill="#c97a5e" /></g>;
    case 'moustache': return <g transform={robot ? 'translate(0 24)' : undefined}><path d="M0 22C8 16 22 19 27 27Q32 29 35 23Q35 36 22 34C12 34 6 29 0 28C-6 29 -12 34 -22 34Q-35 36 -35 23Q-32 29 -27 27C-22 19 -8 16 0 22Z" fill={hair} />{line('M6 23Q15 22 21 27M-6 23Q-15 22 -21 27', '#fff', 2.2, 0.35)}</g>;
    case 'beard': return <g transform={robot ? 'translate(0 20) scale(0.9 0.85)' : undefined}><path fillRule="evenodd" d={'M-72 8C-70 24 -54 28 -40 24C-24 14 24 14 40 24C54 28 70 24 72 8C82 46 62 66 44 72Q34 86 16 80Q0 94 -16 80Q-34 86 -44 72C-62 66 -82 46 -72 8Z' + oval(0, 37, 25, 17)} fill={hair} />{line('M-52 46Q-48 62 -36 70M52 46Q48 62 36 70M-14 62Q-10 74 -2 80M14 60Q14 70 9 77', '#fff', 3, 0.28)}</g>;
    default: return null;
  }
};

// ───────── 頭髮 ─────────
const curls = (list: number[][]) => list.map(([x, y, r]) => o(x, y, r)).join('');
const CAP = 'M-79 10C-85 -48 -48 -75 0 -75C48 -75 85 -48 79 10L68 12C68 -6 64 -20 55 -28';
const SIDES = 'M-77 -34C-83 -12 -80 6 -75 18L-66 14C-67 0 -63 -14 -54 -24L-40 -34ZM77 -34C83 -12 80 6 75 18L66 14C67 0 63 -14 54 -24L40 -34Z';
const LONGSIDES = 'M-78 -34C-90 0 -84 34 -76 52Q-62 50 -60 40C-70 14 -66 -10 -52 -34ZM78 -34C90 0 84 34 76 52Q62 50 60 40C70 14 66 -10 52 -34Z';
type Hair = {front: string; under: string; back?: string; backUnder?: string; strands: string; shine?: string};
const HAIR: Record<string, Hair> = {
  short: {front: CAP + 'C36 -16 6 -18 -14 -36C-24 -22 -42 -16 -58 -20C-66 -10 -68 0 -68 12Z', under: SIDES, strands: 'M-14 -36Q-4 -54 16 -62M-58 -20Q-54 -44 -38 -56M55 -28Q52 -46 40 -56'},
  parted: {front: 'M-79 24C-92 -40 -58 -76 -14 -76Q18 -88 52 -70C80 -56 88 -20 79 20L68 18C68 4 66 -10 58 -22C26 -10 -14 -20 -36 -54C-42 -34 -54 -24 -62 -20C-68 -6 -68 8 -68 24Z', under: SIDES + 'M-52 -34H56Q10 -10 -36 -26Z', strands: 'M-36 -54Q-36 -66 -28 -75M-28 -50Q0 -22 46 -20M-20 -60Q22 -46 58 -36M-42 -46Q-50 -32 -62 -26'},
  bob: {front: 'M-82 30C-94 -40 -56 -77 0 -77C56 -77 94 -40 82 30C82 46 64 50 56 42C70 18 68 -8 56 -26C20 -16 -22 -18 -54 -30C-66 -12 -70 18 -56 42C-64 50 -82 46 -82 30Z', under: LONGSIDES, back: 'M-86 -10Q-94 58 -60 60H60Q94 58 86 -10C80 -84 -80 -84 -86 -10Z', strands: 'M-54 -30Q-44 -56 -18 -64M-20 -24Q-14 -46 6 -62M22 -22Q28 -40 26 -56M-74 0Q-78 24 -68 38M74 0Q78 24 68 38'},
  long: {front: 'M-81 34C-92 -42 -54 -77 0 -77C54 -77 92 -42 81 34Q72 48 62 44C70 16 68 -10 52 -30C34 -22 12 -34 4 -50C-8 -30 -34 -20 -54 -24C-68 -6 -70 20 -62 44Q-72 48 -81 34Z', under: LONGSIDES, back: 'M-82 -14C-94 40 -92 90 -82 112Q-60 124 -40 114H40Q60 124 82 112C92 90 94 40 82 -14C74 -80 -74 -80 -82 -14Z', strands: 'M4 -50Q0 -66 8 -74M-2 -46Q-24 -30 -48 -30M10 -46Q24 -34 48 -32M-76 6Q-78 24 -72 38M76 6Q78 24 72 38'},
  wavy: {front: 'M-82 24C-96 -44 -56 -79 0 -79C56 -79 96 -44 82 24Q94 40 74 48Q78 32 66 26Q76 6 60 -26C34 -14 16 -30 14 -50C-4 -26 -30 -14 -54 -28Q-74 -2 -62 22Q-78 32 -68 50Q-92 44 -82 24Z', under: LONGSIDES, back: 'M-82 -16Q-102 10 -88 30Q-108 52 -90 72Q-104 102 -70 108Q-50 126 -30 108Q0 122 30 108Q50 126 70 108Q104 102 90 72Q108 52 88 30Q102 10 82 -16C74 -82 -74 -82 -82 -16Z', strands: 'M14 -50Q-6 -48 -16 -38Q-30 -36 -40 -30M20 -46Q28 -32 46 -30M-76 -6Q-88 14 -74 26M76 -6Q88 14 74 26M-84 60Q-72 76 -82 92M84 60Q72 76 82 92'},
  ponytail: {front: CAP + 'C30 -18 -4 -22 -18 -44C-26 -24 -46 -18 -60 -20C-66 -10 -68 0 -68 12Z', under: SIDES, back: 'M-52 -52C-112 -82 -140 -20 -118 28Q-106 58 -126 80Q-78 84 -74 44C-70 16 -90 -10 -50 -20Z', strands: 'M-18 -44Q-30 -62 -52 -60M-16 -46Q6 -62 30 -62M-98 -30Q-116 0 -104 34Q-100 56 -110 70'},
  twintails: {front: CAP + 'C36 -18 14 -22 2 -42C-10 -22 -38 -16 -58 -20C-66 -10 -68 0 -68 12Z', under: SIDES, back: 'M-64 -14C-118 -22 -128 40 -110 72Q-102 92 -118 104Q-72 108 -70 68Q-58 34 -56 8ZM64 -14C118 -22 128 40 110 72Q102 92 118 104Q72 108 70 68Q58 34 56 8Z', strands: 'M2 -42Q0 -62 2 -74M-98 10Q-108 46 -96 76M98 10Q108 46 96 76'},
  braid: {front: CAP + 'C30 -14 -6 -24 -12 -50C-24 -28 -44 -18 -58 -18C-66 -10 -68 0 -68 12Z', under: SIDES, back: 'M-80 -10Q-86 40 -58 52L-20 30ZM80 -10Q84 30 62 44L20 30Z', strands: 'M-12 -50Q-32 -58 -54 -44M-8 -52Q18 -62 44 -50'},
  bun: {front: CAP + 'C28 -38 -28 -38 -55 -28C-64 -18 -68 -4 -68 12Z', under: SIDES, back: o(0, -80, 29), backUnder: '', strands: 'M-44 -40Q-30 -62 -8 -70M44 -40Q30 -62 8 -70M0 -38V-64M-16 -90Q0 -102 18 -90'},
  curly: {front: curls([[-64, -26, 22], [-48, -52, 24], [-20, -62, 25], [12, -63, 25], [42, -55, 25], [64, -30, 22], [-72, 0, 14], [72, 0, 14]]), under: curls([[-72, -22, 15], [-76, 2, 15], [-70, 24, 13], [72, -22, 15], [76, 2, 15], [70, 24, 13]]), back: curls([[-74, -40, 30], [-40, -68, 32], [0, -76, 32], [40, -68, 32], [74, -40, 30], [-86, -2, 27], [86, -2, 27], [-74, 34, 25], [74, 34, 25]]), backUnder: curls([[-86, -2, 25], [86, -2, 25], [-74, 34, 27], [74, 34, 27], [-52, 48, 20], [52, 48, 20]]), strands: 'M-56 -52q10 -12 20 -2M-8 -68q12 -10 22 2M38 -50q14 -6 16 8M-74 -22q6 -12 16 -6'},
  spiky: {front: 'M-78 16L-94 -14L-74 -20L-88 -52L-56 -50L-52 -86L-24 -68L0 -100L18 -70L52 -90L52 -62L90 -58L72 -34L94 -6L76 -4L78 16L66 12C64 -8 60 -18 52 -26L40 -10L30 -34L10 -12L-2 -36L-26 -14L-32 -36L-58 -14C-66 -6 -68 4 -68 16Z', under: 'M-70 -34L-94 -14L-76 -12L-86 10L-70 6L-72 24L-60 -4L-46 -34ZM70 -34L94 -14L76 -12L86 10L70 6L72 24L60 -4L46 -34Z', strands: 'M-32 -36L-38 -58M-2 -36L-2 -66M30 -34L40 -60'},
};
const BRAID = [[-62, 34, 15], [-58, 54, 14], [-54, 72, 13], [-50, 89, 11]].map(([x, y, r]) => o(x, y, r)).join('');
export const hairParts = (style: string, color: string, covered: boolean, rim: boolean) => {
  const h = HAIR[style];
  if (!h) return {back: null, front: null};
  const backD = covered ? h.backUnder ?? h.back : h.back, frontD = covered ? h.under : h.front;
  // 淺色邊：先描邊再填色，重疊的圓之間才不會露出線
  const edge = (d: string) => rim && line(d, '#9d94c8', 5);
  const tie = style === 'ponytail' ? o(-70, -36, 10) : style === 'twintails' ? o(-72, -2, 10) + o(72, -2, 10) : '';
  return {
    back: <>{backD ? edge(backD) : null}{backD ? <path d={backD} fill={darken(color, 0.14)} /> : null}{tie && <path d={tie} fill={C.coral} />}</>,
    front: <>
      {edge(frontD)}
      <path d={frontD} fill={color} />
      {!covered && <>{line(h.strands, C.night, 3.5, 0.2)}{line('M-50 -52Q-30 -67 -4 -68M8 -68L14 -67', '#fff', 7, 0.32)}</>}
      {style === 'braid' && <>{edge(BRAID)}<path d={BRAID} fill={color} />{line('M-74 36L-60 46L-47 34M-70 56L-57 64L-45 54M-65 74L-53 81L-43 72', C.night, 3, 0.3)}<path d={o(-48, 101, 7)} fill={C.coral} /><path d="M-52 104L-56 120Q-46 124 -40 118L-44 104Z" fill={color} />{line('M-68 30Q-70 38 -66 44', '#fff', 4, 0.35)}</>}
    </>,
  };
};

/** 背面的頭髮：蓋住整個後腦勺 */
const DOME = 'M-80 6C-85 -48 -48 -75 0 -75C48 -75 85 -48 80 6';
const NAPE = DOME + 'Q78 40 50 46Q26 58 0 50Q-26 58 -50 46Q-78 40 -80 6Z';
export const backHair = (style: string, color: string, covered: boolean, rim: boolean) => {
  const h = HAIR[style];
  if (!h) return null;
  const tone = darken(color, 0.1);
  const long = style === 'long' || style === 'wavy';
  const base = style === 'bob' ? DOME + 'C92 34 86 58 62 62Q0 74 -62 62C-86 58 -92 34 -80 6Z'
    : style === 'spiky' && !covered ? 'M-78 16L-94 -14L-74 -20L-88 -52L-56 -50L-52 -86L-24 -68L0 -100L18 -70L52 -90L52 -62L90 -58L72 -34L94 -6L76 -4L78 16Q72 44 46 50L32 40L18 56L0 44L-18 56L-32 40L-46 50Q-72 44 -78 16Z'
    : style === 'curly' ? o(0, -4, 70) : NAPE;
  const under = covered ? h.backUnder ?? h.back : h.back;
  const lumps = style === 'curly' ? curls(covered ? [[-86, -2, 25], [86, -2, 25], [-74, 34, 27], [74, 34, 27], [-48, 44, 24], [48, 44, 24], [0, 46, 30]] : [[-74, -40, 30], [-40, -68, 32], [0, -76, 32], [40, -68, 32], [74, -40, 30], [-86, -2, 27], [86, -2, 27], [-74, 34, 25], [74, 34, 25], [-36, 48, 26], [36, 48, 26], [0, 54, 26]]) : null;
  const edge = (d: string) => rim && line(d, '#9d94c8', 5);
  // 先把所有外緣描完再填色，淺色邊才不會橫過頭髮
  const piece = (d: string, c = color) => <path d={d} fill={c} />;
  return <>
    {[long || style === 'twintails' ? under : null, lumps, base].map((d, i) => d && <React.Fragment key={i}>{edge(d)}</React.Fragment>)}
    {long && under && piece(under, tone)}
    {lumps && piece(lumps)}
    {piece(base)}
    {style === 'twintails' && under && <>{piece(under)}<path d={o(-72, -2, 11) + o(72, -2, 11)} fill={C.coral} />{line('M-98 14Q-108 48 -96 76M98 14Q108 48 96 76', C.night, 3.5, 0.2)}</>}
    {style === 'ponytail' && <>{piece('M-18 -30C-46 8 -40 70 -8 100Q6 82 16 92C44 62 42 8 18 -30Z', darken(color, 0.04))}{line('M-6 -16Q-22 24 -8 70M8 -14Q22 30 14 66', C.night, 3.5, 0.2)}<path d={o(0, -30, 12)} fill={C.coral} /></>}
    {style === 'braid' && <g transform="scale(-1 1)">{piece(BRAID)}{line('M-74 36L-60 46L-47 34M-70 56L-57 64L-45 54M-65 74L-53 81L-43 72', C.night, 3, 0.3)}<path d={o(-48, 101, 7)} fill={C.coral} /></g>}
    {style === 'bun' && !covered && <>{piece(o(0, -68, 33))}{line('M-26 -58Q0 -34 26 -58', C.night, 4, 0.28)}{line('M-14 -84Q4 -92 18 -78Q4 -70 -6 -76', C.night, 3.5, 0.22)}</>}
    {!covered && <>{line(style === 'parted' ? 'M22 -73Q16 -44 -10 -24M22 -73Q44 -56 56 -34M-60 -10Q-58 14 -46 30' : style === 'curly' ? 'M-52 -30q10 -12 20 -2M14 -44q12 -10 22 2M-20 8q10 -12 20 -2M30 16q10 -10 20 0' : style === 'bun' ? 'M-58 -12Q-50 16 -36 32M58 -12Q50 16 36 32' : 'M0 -74Q-30 -56 -40 -20M0 -74Q30 -56 40 -20M0 -74Q-4 -30 0 6', C.night, 3.5, 0.2)}{line('M-52 -46Q-36 -62 -14 -66', '#fff', 7, 0.3)}</>}
    {long && <>{line(style === 'long' ? 'M-44 10Q-48 60 -40 104M0 30V108M44 10Q48 60 40 104' : 'M-46 16Q-64 46 -46 66Q-30 90 -46 106M4 30Q-14 56 4 76Q20 94 6 108M48 16Q30 46 48 66Q64 90 48 106', isDark(color) ? '#fff' : C.night, 3.5, 0.18)}</>}
  </>;
};

/** 背面的頭：同一個輪廓，沒有臉 */
export const backHead = (kind: string, skin: string) => kind === 'robot' ? <>
  {line('M-50 -56L-66 -90', '#b7b0d0', 7)}<path d={o(-68, -94, 10)} fill={C.coral} />
  <path d={o(-77, 2, 15) + o(77, 2, 15)} fill={skin} />{shade(o(-80, 2, 7) + o(80, 2, 7), 0.25)}
  <rect x={-77} y={-63} width={154} height={123} rx={38} fill={skin} />
  {shade('M-77 24V22C-60 44 60 44 77 22V24C77 46 62 60 40 60H-40C-62 60 -77 46 -77 24Z', 0.1)}
  {line('M-22 24H22M-22 37H22', C.night, 6, 0.35)}
</> : kind === 'person' ? personHead(skin) : <>
  <path d={HEAD} fill={skin} />
  {kind !== 'bear' && <path d="M-72 14L-88 30L-66 32L-76 46L-52 44ZM72 14L88 30L66 32L76 46L52 44Z" fill={skin} />}
</>;

// ───────── 帽子與獸耳 ─────────
export const COVERING = ['beanie', 'beret', 'fisher', 'pineapple', 'sailor', 'crab', 'clover'];
/** 只別在一側的東西：從背面看要換到另一邊 */
const ONE_SIDE = ['flower', 'ribbon', 'star', 'shell'];
export const hat = (id: string, back = false): React.ReactNode => {
  if (back && ONE_SIDE.includes(id)) return <g transform="scale(-1 1)">{hat(id)}</g>;
  switch (id) {
    case 'fisher': return <><path d="M-70 -48C-68 -86 -50 -98 0 -98C50 -98 68 -86 70 -48Z" fill="#8fb37a" /><path d="M-70 -52L70 -52Q92 -44 100 -18Q56 -40 0 -40Q-56 -40 -100 -18Q-92 -44 -70 -52Z" fill="#7a9e68" />{line('M-69 -54Q0 -62 69 -54', '#5c7f50', 5)}{line('M-48 -76Q-30 -88 -8 -89', '#fff', 6, 0.3)}<g transform={back ? 'translate(-48 -66) rotate(-26)' : 'translate(48 -66) rotate(26)'}>{line('M0 8V-52', '#5d3b52', 4)}<path d="M-12 -30Q-12 -48 0 -48Q12 -48 12 -30Z" fill="#ff5b6b" /><path d="M-12 -30H12Q12 -12 0 -12Q-12 -12 -12 -30Z" fill="#fff8ea" stroke="#c9bfd8" strokeWidth={2} />{light(o(-5, -39, 3.5), 0.7)}</g></>;
    case 'shell': return <g transform="translate(54 -42) rotate(16)"><path d="M-9 20L-27 0Q-32 -15 -18 -17Q-15 -30 -3 -25Q3 -34 11 -25Q24 -28 23 -15Q35 -9 26 2L9 20Z" fill="#ff8fb1" stroke="#c94f78" strokeWidth={4} strokeLinejoin="round" />{line('M0 17L-18 -8M0 17L-7 -18M0 17L8 -19M0 17L20 -6', '#c94f78', 3)}<rect x={-13} y={15} width={26} height={11} rx={5} fill="#ffc7d8" stroke="#c94f78" strokeWidth={3} />{light(o(-12, -12, 4.5), 0.6)}</g>;
    case 'pineapple': return <><path d="M0 -92Q-12 -116 -38 -118Q-20 -108 -16 -90ZM0 -92Q12 -116 38 -118Q20 -108 16 -90ZM-6 -92Q-24 -104 -48 -96Q-24 -96 -12 -86ZM6 -92Q24 -104 48 -96Q24 -96 12 -86Z" fill="#3f9a68" stroke="#3f9a68" strokeWidth={4} strokeLinejoin="round" /><path d="M-13 -90Q-14 -118 0 -134Q14 -118 13 -90Z" fill="#62c487" /><path d="M-80 -26C-86 -76 -50 -98 0 -98C50 -98 86 -76 80 -26Q0 -46 -80 -26Z" fill="#ffcf3f" />{line('M-64 -74L-20 -40M-36 -90L24 -40M0 -96L62 -46M64 -74L20 -40M36 -90L-24 -40M0 -96L-62 -46', '#d98f1f', 3.5, 0.75)}{line('M-78 -30Q0 -50 78 -30', '#d98f1f', 5)}{line('M-56 -72Q-42 -86 -22 -90', '#fff', 6, 0.4)}</>;
    case 'sailor': return <><path d="M-66 -58Q-100 -96 -54 -102Q0 -114 54 -102Q100 -96 66 -58Z" fill="#fdfcff" stroke="#a9a3cc" strokeWidth={4} strokeLinejoin="round" /><path d="M-76 -62Q0 -82 76 -62L78 -32Q0 -54 -78 -32Z" fill="#fdfcff" stroke="#a9a3cc" strokeWidth={4} strokeLinejoin="round" />{line('M-76 -42Q0 -64 76 -42', '#40548f', 8)}{!back && <>{line('M0 -90V-64M-9 -83H9M-15 -73Q-13 -62 0 -62Q13 -62 15 -73', '#40548f', 5)}<circle cy={-95} r={5} fill="none" stroke="#40548f" strokeWidth={3.5} /></>}</>;
    case 'crab': return <>{line('M-70 -56Q-108 -58 -106 -92M70 -56Q108 -58 106 -92M-74 -42L-98 -30L-102 -16M74 -42L98 -30L102 -16', '#d23f33', 10)}<path d="M-108 -88C-138 -92 -136 -132 -110 -134L-106 -112L-96 -132C-78 -122 -82 -90 -108 -88ZM108 -88C138 -92 136 -132 110 -134L106 -112L96 -132C78 -122 82 -90 108 -88Z" fill="#ee5747" stroke="#d23f33" strokeWidth={4} strokeLinejoin="round" />{line('M-18 -90L-22 -106M18 -90L22 -106', '#d23f33', 8)}<path d={o(-23, -110, 10) + o(23, -110, 10)} fill="#fff8ea" stroke="#d23f33" strokeWidth={3} />{!back && <path d={o(-22, -110, 4.5) + o(22, -110, 4.5)} fill="#2b1d35" />}<path d="M-82 -32C-88 -78 -50 -96 0 -96C50 -96 88 -78 82 -32Q0 -52 -82 -32Z" fill="#ee5747" />{line('M-58 -68Q-44 -84 -20 -87', '#fff', 7, 0.35)}{!back && line('M-10 -66Q0 -58 10 -66', '#8a2a2a', 4)}<path d={o(-42, -60, 6) + o(42, -60, 6)} fill="#ff9d7a" /></>;
    case 'clover': return <><path d="M-70 -48C-68 -86 -50 -98 0 -98C50 -98 68 -86 70 -48Z" fill="#f3e3b3" />{line('M-60 -76Q0 -88 60 -76', '#d9bd78', 3, 0.7)}<path d="M-70 -52L70 -52Q92 -44 100 -18Q56 -40 0 -40Q-56 -40 -100 -18Q-92 -44 -70 -52Z" fill="#e3cc8c" />{line('M-69 -54Q0 -62 69 -54', '#3f9a68', 7)}{line('M-84 -36Q0 -56 84 -36', '#c9a862', 3, 0.7)}{!back && <>{line('M0 -72Q2 -58 12 -50', '#2f8a45', 5)}<path d={o(-10, -83, 11) + o(10, -83, 11) + o(-10, -64, 11) + o(10, -64, 11)} fill="#3fae5a" />{line('M-14 -86L14 -60M14 -86L-14 -60', '#2f8a45', 2.5)}{light(o(-13, -87, 3.5) + o(7, -87, 3.5), 0.5)}</>}</>;
    case 'beanie': return <><path d={o(0, -104, 18)} fill="#fff4dc" /><path d="M-79 -30C-84 -82 -46 -100 0 -100C46 -100 84 -82 79 -30Z" fill="#e8695a" /><path d="M-82 -48Q0 -66 82 -48L81 -25Q0 -44 -81 -25Z" fill="#c94f4c" />{line('M-60 -50V-32M-36 -55V-37M-12 -57V-39M12 -57V-39M36 -55V-37M60 -50V-32', '#fff', 3.5, 0.25)}{line('M-48 -76Q-30 -90 -8 -91', '#fff', 6, 0.3)}</>;
    case 'beret': return <>{line('M6 -102L12 -116', '#7d2f52', 7)}<path d="M-82 -34C-108 -82 -40 -108 14 -104C78 -102 108 -66 78 -40Q60 -30 42 -44Q-20 -60 -82 -34Z" fill="#a8406a" /><path d="M-82 -34Q-20 -62 44 -46Q62 -32 78 -40Q68 -24 46 -34Q-18 -48 -76 -26Z" fill="#7d2f52" />{line('M-64 -70Q-40 -92 -6 -94', '#fff', 7, 0.25)}</>;
    case 'flower': return <g transform="translate(56 -46)"><path d="M14 16Q40 14 44 34Q20 36 14 16Z" fill="#4fae7c" /><path d={[0, 1, 2, 3, 4].map((i) => o(Math.round(Math.sin(i * 1.2566) * 19), -Math.round(Math.cos(i * 1.2566) * 19), 16)).join('')} fill="#e6485c" />{light(o(-4, -22, 7) + o(17, -8, 6), 0.3)}<path d={o(0, 0, 11)} fill="#ffc862" /></g>;
    case 'ribbon': return <g transform="translate(44 -60) rotate(14)"><path d="M-6 6L-22 36L-8 32L-2 40L6 8ZM4 6L16 38L22 28L34 30L14 4Z" fill="#e0607f" /><path d="M0 0C-16 -26 -46 -26 -42 0C-46 26 -16 22 0 6C16 22 46 26 42 0C46 -26 16 -26 0 0Z" fill="#ff7f9d" />{shade('M-6 2L-32 -8L-32 12ZM6 2L32 -8L32 12Z', 0.16)}<rect x={-10} y={-10} width={20} height={21} rx={8} fill="#e0607f" /></g>;
    case 'leaf': return <g transform="translate(-4 -70) scale(.74)">{line('M0 4Q-2 -14 4 -28', '#3f9a68', 6)}<path d="M4 -26Q-10 -60 -44 -48Q-32 -16 4 -26ZM4 -28Q14 -54 40 -48Q34 -22 4 -28Z" fill="#62c487" />{line('M0 -29Q-16 -42 -30 -43M9 -31Q20 -42 30 -43', '#2f7d55', 2.5)}</g>;
    case 'star': return <g transform="translate(52 -34) rotate(14)">{line('M-30 8L-12 3', '#d9d4ea', 7)}<path d="M0 -24L7 -8L24 -7L11 4L15 21L0 12L-15 21L-11 4L-24 -7L-7 -8Z" fill="#ffc43d" stroke="#ffc43d" strokeWidth={5} strokeLinejoin="round" />{light(o(-5, -5, 5), 0.6)}</g>;
    default: return null;
  }
};
/** 左右對稱：把每一組「x y」的 x 反號，兩耳併在同一個 path */
const both = (d: string) => d + d.replace(/(-?[\d.]+) (-?[\d.]+)/g, (_, x, y) => `${-x} ${y}`);
/** 貓和狐狸的尖耳朵戴帽子時從帽子後面露出來，輪廓才不會疊成一團 */
export const earsBehind = (kind: string) => kind === 'cat' || kind === 'fox';
/** wide：帽子正中有圖案時，兔耳和熊耳往兩旁讓開 */
export const animalEars = (kind: string, skin: string, hatted: boolean, back = false, wide = false) => {
  const inner = kind === 'bear' ? '#e8b59a' : '#f59fae';
  const slot = hatted && !earsBehind(kind) && <path d={kind === 'rabbit' ? oval(-33, -56, 20, 5) + oval(33, -56, 20, 5) : oval(-52, -40, 24, 5) + oval(52, -40, 24, 5)} fill={C.night} opacity={0.22} />;
  const ears = kind === 'cat' ? <><path d={both('M22 -62Q48 -106 68 -112Q78 -84 72 -42Q48 -62 22 -62Z')} fill={skin} stroke={skin} strokeWidth={8} strokeLinejoin="round" />{!back && <path d={both('M40 -66Q52 -90 64 -98Q68 -80 65 -58Q54 -66 40 -66Z')} fill={inner} />}</>
    : kind === 'fox' ? <><path d={both('M18 -60Q44 -112 78 -126Q90 -86 74 -40Q48 -62 18 -60Z')} fill={skin} stroke={skin} strokeWidth={8} strokeLinejoin="round" />{!back && <path d={both('M38 -66Q52 -94 70 -108Q76 -82 68 -56Q54 -66 38 -66Z')} fill="#fff4e2" />}<path d={both('M62 -116L78 -126Q82 -112 82 -102Q72 -104 62 -116Z')} fill="#3a2636" stroke="#3a2636" strokeWidth={6} strokeLinejoin="round" /></>
    : kind === 'bear' ? <><path d={o(-60, -60, 27) + o(60, -60, 27)} fill={skin} />{back ? shade(o(-60, -60, 14) + o(60, -60, 14), 0.1) : <path d={o(-61, -62, 14) + o(61, -62, 14)} fill={inner} />}</>
    : <><path d={both('M14 -58C10 -82 28 -112 47 -108C64 -103 55 -72 46 -48Q32 -62 14 -58Z')} fill={skin} />{!back && <path d={both('M27 -66C26 -82 36 -101 45 -98C53 -95 47 -79 41 -62Q35 -68 27 -66Z')} fill={inner} />}</>;
  if (!hatted) return ears;
  const lift = kind === 'bear' ? 'translate(0 -12)' : '';
  return <g transform={earsBehind(kind) ? undefined : (lift + (wide ? (kind === 'bear' ? ' scale(1.16 1)' : ' scale(1.28 1)') : '')).trim() || undefined}>{ears}{slot}</g>;
};

export const ear = (id: string) => id === 'redpen' ? <g transform="translate(64 -58) rotate(-12)">
  <path d="M-36 -11L-64 0L-36 11Z" fill="#ffe3b8" stroke="#fff8ea" strokeWidth={5} strokeLinejoin="round" /><path d="M-54 -4L-64 0L-54 4Z" fill="#c9202f" stroke="#c9202f" strokeWidth={3} strokeLinejoin="round" />
  <rect x={-37} y={-11} width={88} height={22} rx={4} fill="#e5303f" stroke="#fff8ea" strokeWidth={5} /><rect x={-37} y={-11} width={88} height={22} rx={4} fill="#e5303f" />{light('M-34 -8H36V-3H-34Z', 0.45)}<rect x={36} y={-11} width={8} height={22} fill="#ffc862" />
</g> : null;

export const glasses = (id: string, skin: string, robot: boolean) => {
  const rim = robot || isDark(skin) ? '#ffd27a' : '#5a3d6e';
  if (id === 'round') return <><path d={o(-28, 4, 20) + o(28, 4, 20)} fill="#fff" opacity={0.14} />{line(o(-28, 4, 20) + o(28, 4, 20) + 'M-8 2Q0 -5 8 2M-48 2L-70 -2M48 2L70 -2', rim, 4.5)}{line('M-40 -5L-33 -11M16 -5L23 -11', '#fff', 3.5, 0.8)}</>;
  if (id === 'square') return <>{line('M-51 -12H-9V20H-51ZM9 -12H51V20H9ZM-9 -3H9M-51 -5L-72 -8M51 -5L72 -8', robot || isDark(skin) ? '#8fe0ff' : '#c0445c', 5.5)}{line('M-44 -4L-37 -9M16 -4L23 -9', '#fff', 3.5, 0.8)}</>;
  if (id === 'sun') return <><path d="M-55 -12H-6Q-6 24 -30 24Q-54 24 -55 -12ZM6 -12H55Q54 24 30 24Q6 24 6 -12Z" fill="#2a2440" stroke="#ff9d5c" strokeWidth={4} strokeLinejoin="round" />{line('M-8 -8Q0 -13 8 -8M-55 -8L-72 -10M55 -8L72 -10', '#ff9d5c', 5)}{line('M-45 -4L-35 -6M-43 6L-25 -7M17 -4L27 -6M19 6L37 -7', '#fff', 3.5, 0.55)}</>;
  return null;
};
