/** 匯出全景地圖用的圖：每座島的地面與格子、比賽桌和小船 */
import {Octopus} from '../src/characters';
import React from 'react';
import {renderToStaticMarkup} from 'react-dom/server';
import {CASTLE_CELLS, CASTLE_CLEAR, CASTLE_SEATS, CASTLE_TABLES, CastleCell} from '../src/castle-cells';
import {GATE_CELLS, GATE_CLEAR, GATE_SEATS, ExamDesks, GateCell} from '../src/gate-cells';
import {HEARTS_CELLS, HEARTS_CLEAR, HEARTS_SEATS, HEARTS_TABLES, HeartsCell} from '../src/hearts-cells';
import {KUKU_CLEAR, KUKU_IDS, KUKU_SEATS, KUKU_TABLES, KukuScene, KukuTable} from '../src/kuku-cells';
import {LIGHT_CELLS, LIGHT_CLEAR, LIGHT_SEATS, LightBeams, LightCell} from '../src/light-cells';
import {MARKET_CLEAR, MARKET_IDS, MARKET_SEATS, MarketScene} from '../src/market-cells';
import {ONSEN_CLEAR, ONSEN_IDS, ONSEN_SEATS, OnsenScene} from '../src/onsen-cells';
import {SNOW_CLEAR, SNOW_GROUND, SNOW_IDS, SNOW_SEATS, SNOW_SHORE, SnowFloor, SnowScene} from '../src/snow-cells';
import {cellAt} from '../src/island-map';
import {CARD_TABLES, HeartsTable, REVERSI_TABLES, ReversiTable} from '../src/tables';
import {IslandMap, islandSize} from '../src/island-map';
import {Boat} from '../src/islands';
import {KIT_CSS} from '../src/kit';
import type {TimeOfDay} from '../src/tokens';

const GROUND: Record<string, string> = {草地: 'g', 沙地: 's', 石板: 't', 木棧道: 'w', 石頭: 't'};
const file = (name: string, viewBox: string, node: React.ReactNode) => {
  const [, , w, h] = viewBox.split(' ');
  return {name: `${name}.svg`, svg: renderToStaticMarkup(<svg xmlns="http://www.w3.org/2000/svg" viewBox={viewBox} width={w} height={h}>{node}</svg>)
    .replace(/(id="|url\(#)op/g, `$1${name.replace(/\W/g, '-')}-`).replace(/-?\d+\.\d{3,}(e-\d+)?/g, (q) => String(+(+q).toFixed(1)))};
};
const ISLANDS = {
  gate: {cells: GATE_CELLS, Scene: GateCell}, reversi: {cells: CASTLE_CELLS, Scene: CastleCell}, hearts: {cells: HEARTS_CELLS, Scene: HeartsCell}, lighthouse: {cells: LIGHT_CELLS, Scene: LightCell}, snow: {cells: SNOW_IDS, Scene: SnowScene},
  ninetynine: {cells: KUKU_IDS, Scene: KukuScene}, onsen: {cells: ONSEN_IDS, Scene: OnsenScene}, market: {cells: MARKET_IDS, Scene: MarketScene},
};
type Cell = {id: string; col: number; row: number; ground: string};
/** 新島的碼頭自己畫了一塊方形海面，放在網站的海上會露出邊界 */
const openSea = (one: {name: string; svg: string}) => ({...one, svg: one.svg.replace('<rect x="-212" y="-100" width="425" height="100"', '<rect width="0" height="0"')});
/** 熱可可攤吧台上的招牌改掛到棚子上（snow-cells.tsx 的 CocoaSign） */
const barSign = /<rect x="-58" y="-74" width="116" height="32"[^>]*><\/rect><text x="0" y="-51"[^>]*>熱可可<\/text>/;
export const files = (world: {islands: {id: string; cells: Cell[]}[]}) => (['day', 'dusk', 'night'] as TimeOfDay[]).flatMap((m) => {
  return [
    ...world.islands.map(({id, cells}) => {
      const rows = Math.max(...cells.map((c) => c.row)) + 1, cols = Math.max(...cells.map((c) => c.col)) + 1;
      const map = Array.from({length: rows}, (_, r) => Array.from({length: cols}, (_, c) => { const one = cells.find((q) => q.row === r && q.col === c && q.id !== 'pier'); return one ? GROUND[one.ground] ?? 't' : '.'; }).join(''));
      const {width, height} = islandSize(map);
      return file(`${id}/ground-${m}`, `${-width / 2 - 90} ${-height - 90} ${width + 180} ${height + 180}`, id === 'snow' ? <IslandMap cells={map.map((row) => row.replace(/[^.]/g, 's'))} mode={m} seed={3} colors={{sand: SNOW_GROUND[m]}} shoreTheme={SNOW_SHORE[m]}>
        {cells.filter((c) => c.id !== 'pier' && SNOW_IDS.includes(c.id)).map((c) => { const [x, y] = cellAt(map, c.col, c.row); return <g key={c.id} transform={`translate(${x} ${y})`}><SnowFloor id={c.id} mode={m} /></g>; })}
      </IslandMap> : <IslandMap cells={map} mode={m} seed={3}>{id === 'lighthouse' && <LightBeams mode={m} />}</IslandMap>);
    }),
    ...Object.entries(ISLANDS).flatMap(([island, {cells, Scene}]) => cells.map((id) => { const one = openSea(file(`${island}/${id}-${m}`, '-225 -370 450 385', <><style>{KIT_CSS}</style><Scene id={id} mode={m} /></>)); return {...one, svg: one.svg.replace(barSign, '')}; })),
    ...(['empty', 'playing'] as const).flatMap((state) => [
      ...REVERSI_TABLES.map((v) => file(`table/${v}-${state}-${m}`, '-130 -152 260 172', <ReversiTable variant={v} state={state} mode={m} number={false} boxed />)),
      ...CARD_TABLES.map((v) => file(`table/${v}-${state}-${m}`, '-130 -152 260 172', <HeartsTable variant={v} state={state} mode={m} number={false} boxed />)),
      ...Object.values(KUKU_TABLES).map(({variant: v}) => file(`table/${v}-${state}-${m}`, '-130 -152 260 172', <KukuTable variant={v} state={state} mode={m} />)),
    ]),
    /* 考場的桌子單獨一層 */
    file(`gate/exam-front-${m}`, '-225 -370 450 385', <ExamDesks mode={m} />),
    file(`octopus-${m}`, '-34 -66 68 72', <Octopus look={[0, -0.2]} />),
    file(`boat-${m}`, '-230 -330 440 380', <Boat passenger={{}} lantern={m === 'day' ? 0 : 1} speed={1} />),
  ];
});
export const seats = {gate: GATE_SEATS, reversi: CASTLE_SEATS, hearts: HEARTS_SEATS, lighthouse: LIGHT_SEATS, snow: SNOW_SEATS, ninetynine: KUKU_SEATS, onsen: ONSEN_SEATS, market: MARKET_SEATS};
export const tables = {reversi: CASTLE_TABLES, hearts: HEARTS_TABLES, ninetynine: KUKU_TABLES};
/** 格子名稱不能蓋住的部分：[左, 上, 寬, 高] */
export const clear = {gate: GATE_CLEAR, reversi: CASTLE_CLEAR, hearts: HEARTS_CLEAR, lighthouse: LIGHT_CLEAR, snow: SNOW_CLEAR, ninetynine: KUKU_CLEAR, onsen: ONSEN_CLEAR, market: MARKET_CLEAR};
/** 網站在整座島上畫的天氣 */
export const weather = {snow: 'snow'};
