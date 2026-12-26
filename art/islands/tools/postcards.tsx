// 明信片正面的圖：每座島各三個時段。城堡、帳篷與海面沿用素材包，拱門與燈塔畫在同一塊島底座上。
import React from 'react';
import {renderToStaticMarkup} from 'react-dom/server';
import {C, ISLAND_THEME, NIGHT_ISLAND_THEME, NIGHT_TENT_THEME} from '../src/tokens';
import type {IslandTheme, TimeOfDay} from '../src/tokens';
import {CastleIsland, Sea} from '../src/islands';
import {TentIsland} from '../src/more-islands';
import {BluffIsland} from '../src/bluff';
import {KukuIsland} from '../src/kuku';
import {MarketIsland} from '../src/market';
import {OnsenIsland} from '../src/onsen';
import {SnowIsland} from '../src/snow';
import {Glow, Ground} from '../src/island-base';

const W = 1600, H = 1000, HORIZON = 470;
type Part = {k: IslandTheme; sky: TimeOfDay};

const Arch: React.FC<Part> = ({k, sky}) => (
  <g><Ground f={0} k={k} /><defs><Glow id="arch-glow" /></defs>
    {sky !== 'day' && <ellipse cx={60} cy={-230} rx={330} ry={230} fill="url(#arch-glow)" />}
    <path d="M-130 -76V-280A190 190 0 0 1 250 -280V-76H172V-280A112 112 0 0 0 -52 -280V-76Z" fill={k.tower} />
    <path d="M-130 -76V-280A190 190 0 0 1 60 -470V-392A112 112 0 0 0 -52 -280V-76Z" fill={k.wall} opacity={0.5} />
    <path d="M-146 -76h110v-26h-110zM156 -76h110v-26h-110z" fill={k.wall} />
    <g>{Array.from({length: 17}, (_, i) => { const a = Math.PI * (1 + i / 16); return <circle key={i} cx={60 + 151 * Math.cos(a)} cy={-280 + 151 * Math.sin(a)} r={8} fill={sky === 'day' ? C.cream : [C.gold, C.mint, C.coral, '#f58bbf'][i % 4]} />; })}</g>
    <rect x={-118} y={-522} width={356} height={78} rx={20} fill={C.night} stroke={C.gold} strokeWidth={6} />
    <text x={60} y={-465} textAnchor="middle" fontFamily="Noto Sans TC,PingFang TC,Microsoft JhengHei,sans-serif" fontWeight={700} fontSize={50} fill={C.cream}>八爪樂園</text>
  </g>
);

const Lighthouse: React.FC<Part> = ({k, sky}) => (
  <g><Ground f={0} k={k} /><defs><Glow id="lamp-glow" /></defs>
    {sky !== 'day' && <g fill="#ffe9b0" opacity={sky === 'night' ? 0.32 : 0.18}><path d="M60 -512L-900 -760V-560Z" /><path d="M60 -512L1000 -640V-420Z" /></g>}
    <path d="M-10 -84L14 -462H106L130 -84Z" fill={sky === 'day' ? '#fff8ea' : sky === 'dusk' ? '#f0c9b4' : '#a9a3cf'} />
    <path d="M-1 -226L7 -336H113L121 -226ZM12 -420L14 -462H106L108 -420Z" fill={sky === 'day' ? C.coral : sky === 'dusk' ? '#c9566a' : '#8c3f6a'} />
    <path d="M36 -84V-128A24 24 0 0 1 84 -128V-84Z" fill={k.windowOff} />
    <rect x={-4} y={-478} width={128} height={18} rx={8} fill={k.wall} />
    <rect x={22} y={-546} width={76} height={70} rx={10} fill={sky === 'day' ? '#cfe9f5' : '#ffe98f'} /><path d="M41 -546V-476M60 -546V-476M79 -546V-476" stroke={k.wall} strokeWidth={5} />
    <path d="M10 -544Q60 -624 110 -544Z" fill={k.wall} /><circle cx={60} cy={-590} r={9} fill={C.gold} />
    {sky !== 'day' && <circle cx={60} cy={-512} r={150} fill="url(#lamp-glow)" />}
  </g>
);

// The sea of the kit knows no night of its own.
const NIGHT: [string, string][] = [['#2b2a6b', '#0f1138'], ['#8a4a8c', '#1d1c52'], ['#ee7f6c', '#2f2a68'], ['#ffc27a', '#4a4386'], ['#8b4b86', '#2c4480'], ['#2b2358', '#121a40']];

const draw = (island: string, sky: TimeOfDay) => {
  const night = sky === 'night', mode = sky === 'day' ? 'day' as const : 'dusk' as const, k = night ? NIGHT_ISLAND_THEME : ISLAND_THEME[mode], lit = sky === 'day' ? 0 : 1;
  const at = {x: 800, y: 800, scale: 1.2}, common = {...at, mode, lit, liveText: '', theme: k};
  const own = (part: React.ReactNode) => <g transform={`translate(${at.x} ${at.y}) scale(${at.scale})`}>{part}</g>;
  const shown = {
    gate: own(<Arch k={k} sky={sky} />), lighthouse: own(<Lighthouse k={k} sky={sky} />),
    reversi: <CastleIsland {...common} idPrefix="i" />, hearts: <TentIsland {...common} tentTheme={night ? NIGHT_TENT_THEME : undefined} idPrefix="i" />,
    snow: <SnowIsland {...at} mode={sky} />, onsen: <OnsenIsland {...at} mode={sky} />, ninetynine: <KukuIsland {...at} mode={sky} />,
    bluff: <BluffIsland {...at} mode={sky} />, market: <MarketIsland {...at} mode={sky} />,
  }[island]!;
  const moon = night && <g><circle cx={300} cy={-630} r={62} fill="#fff4dc" /><circle cx={330} cy={-646} r={54} fill="#17143a" opacity={0.14} /></g>;
  const svg = renderToStaticMarkup(
    <svg xmlns="http://www.w3.org/2000/svg" viewBox={`0 0 ${W} ${H}`}>
      <Sea mode={mode} w={W} h={H} horizon={HORIZON} theme={k} sun={!night} idPrefix="s"><g transform="translate(0 800)">{moon}</g>{shown}</Sea>
    </svg>,
  );
  return night ? NIGHT.reduce((text, [from, to]) => text.replaceAll(from, to), svg) : svg;
};

export const cards = () => ['gate', 'reversi', 'hearts', 'lighthouse', 'snow', 'onsen', 'ninetynine', 'bluff', 'market'].flatMap((island) => (['day', 'dusk', 'night'] as TimeOfDay[]).map((sky) => ({name: `${island}-${sky}.svg`, svg: draw(island, sky)})));
