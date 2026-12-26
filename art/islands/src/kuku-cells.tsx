/** 九九島接進全景地圖：場景加上居民站位。地面、牌桌和居民由網站另外畫 */
import React from 'react';
import {Card} from './cards';
import {Arrows, CLIFF_FELT, CliffTable, KUKU_CELLS, REVERSE_FELT, ReverseTable, RoundTable} from './kuku';
import {pick} from './kit';
import {bench, ground, tableClear, tableSeats} from './scenery';
import type {Clear, P, Seat, Table} from './scenery';

export const KUKU_IDS = KUKU_CELLS.map(({id}) => id as string);
export const KukuScene: React.FC<P & {id: string}> = ({id, mode}) => {
  if (id === 'reversetable') return <g transform="translate(0 -94)"><ReverseTable mode={mode} table={false} /></g>;
  if (id === 'cliffedge') return <CliffTable mode={mode} table={false} />;
  const {Things} = KUKU_CELLS.find((q) => q.id === id)!;
  return <Things mode={mode} />;
};

/** 放大到和傷心小棧的牌桌一樣大，座位才對得上 */
export const KukuTable: React.FC<P & {variant: string; state: 'empty' | 'playing'}> = ({variant, state, mode}) => (
  <g transform="scale(1.4)">
    <RoundTable mode={mode} felt={(variant === 'reverse' ? REVERSE_FELT : CLIFF_FELT)[mode]} />
    {variant === 'reverse' && <g transform="translate(0 -57) scale(.62) translate(0 57)"><Arrows /></g>}
    {state === 'playing' && [[-13, -58, -10], [5, -55, 8], [16, -60, 18]].map(([x, y, r], i) => <g key={x} transform={`translate(${x} ${y}) rotate(${r}) scale(.17 .13)`}><Card card={['9H', '4C', 'KS'][i]} dim={pick(mode, 0, 0.12, 0.32)} /></g>)}
  </g>
);
export const KUKU_TABLES: Record<string, Table> = {
  reversetable: {game: 'cards', variant: 'reverse', y: -74},
  // 前面是海，桌子和圍觀的人都要站在崖上
  cliffedge: {game: 'cards', variant: 'cliff', y: -104},
};

const stand = (list: [number, number, boolean?][]): Seat[] => list.map(([x, y, flip]) => ({kind: 'stand', x, y, ...(flip && {flip})}));
export const KUKU_SEATS: Record<string, Seat[]> = {
  dicelamp: stand([[-140, -22], [-92, -8], [-32, -26], [26, -8, true], [86, -28, true], [140, -10, true], [-198, -84], [200, -80, true]]),
  bignumber: stand([[-138, -14], [-92, -30], [-40, -10], [18, -26, true], [72, -8, true], [126, -24, true], [-200, -72], [200, -70, true]]),
  steps: [...ground([[62, -110]]), ...stand([[-134, -8], [-78, -4], [-22, -10], [38, -4, true], [96, -10, true], [198, -74, true], [-200, -78]])],
  // 櫃台中間的招牌前面留空；左下角會被碼頭的船班牌蓋住
  signup: stand([[76, -6, true], [120, -18, true], [166, -6, true], [194, -58, true], [-190, -72], [-148, -60], [188, -116, true]]),
  reversetable: tableSeats(KUKU_TABLES.reversetable),
  cliffedge: [...tableSeats(KUKU_TABLES.cliffedge).filter(({kind}) => kind === 'play'), ...stand([[-196, -104], [194, -106, true], [-112, -212], [110, -210, true], [-198, -196], [198, -194, true]])],
  snacks: stand([[-162, -14], [-38, -8], [2, -28], [44, -4, true], [158, -10, true], [194, -42, true], [-200, -66]]),
  pier: stand([[-190, -92], [-150, -86], [-112, -94, true], [-70, -88, true]]),
  domino: [...bench(98, -44, 96), ...stand([[-194, -30], [-150, -4], [-18, -8], [40, -12, true], [28, -78, true], [188, -30, true], [168, -112, true]])],
  calmbench: [...bench(38, -78, 336), ...stand([[-150, -48], [-104, -18], [-22, -6], [34, -16], [96, -6, true], [198, -72, true]])],
};
export const KUKU_CLEAR: Record<string, Clear[]> = {
  ...Object.fromEntries(Object.entries(KUKU_TABLES).map(([id, table]) => [id, [tableClear(table)]])),
  dicelamp: [[-100, -240, 210, 180]], bignumber: [[-76, -330, 152, 124]], steps: [[-110, -230, 250, 170]], signup: [[-50, -80, 100, 42], [-104, -206, 208, 100]],
  snacks: [[-180, -220, 176, 170], [36, -230, 128, 170]], pier: [[-200, -270, 160, 90]], domino: [[-194, -214, 270, 60]], calmbench: [[-76, -172, 228, 50]],
};
