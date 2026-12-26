/** 夜市島接進全景地圖：場景加上居民站位。地面和居民由網站另外畫 */
import React from 'react';
import {MARKET_CELLS, MARKET_CSS} from './market';
import {PIER_SEATS, bench} from './scenery';
import type {Clear, P, Seat} from './scenery';

export const MARKET_IDS = MARKET_CELLS.map(({id}) => id as string);
export const MarketScene: React.FC<P & {id: string}> = ({id, mode}) => {
  const {Things} = MARKET_CELLS.find((q) => q.id === id)!;
  return <><style>{MARKET_CSS}</style><Things mode={mode} /></>;
};

const stand = (list: [number, number, boolean?][]): Seat[] => list.map(([x, y, flip]) => ({kind: 'stand', x, y, ...(flip && {flip})}));
export const MARKET_SEATS: Record<string, Seat[]> = {
  lanterns: stand([[-128, -14], [-76, -34], [-22, -10], [34, -30, true], [88, -8, true], [142, -28, true], [-166, -78], [6, -88], [160, -92, true]]),
  // 麵攤的客人背對觀眾會看不到臉，所以坐著的人朝外
  noodles: [...[-92, -2, 88].map((x): Seat => ({kind: 'bench', x, y: -38, ...(x > 0 && {flip: true})})), ...stand([[-46, -4], [42, -6, true], [-156, -22], [150, -18, true], [-192, -74], [186, -72, true]])],
  games: stand([[-60, -6], [-8, -14], [48, -4, true], [-146, -10], [172, -12, true], [-200, -62], [202, -66, true]]),
  // 前兩位站在台上；左下角會被碼頭的船班牌蓋住
  stage: stand([[-54, -88], [56, -88, true], [-22, -22], [32, -8, true], [84, -26, true], [138, -10, true], [-188, -92], [190, -60, true]]),
  square: [...bench(-70, -108, 104), ...bench(74, -108, 104), ...bench(-74, -18, 104), ...bench(74, -18, 104), ...stand([[-190, -56], [190, -50, true], [0, -8]])],
  // 站在招牌兩旁，招牌才看得到
  snacks: stand([[-192, -14], [-158, -34], [-8, -14], [27, -6, true], [176, -10, true], [202, -44, true], [-200, -84]]),
  fortune: stand([[-60, -20], [-4, -8], [56, -18, true], [-126, -12], [122, -8, true], [-192, -64], [190, -62, true]]),
  pier: PIER_SEATS,
  mystery: stand([[-102, -12], [-146, -28], [-190, -60], [100, -18, true], [146, -6, true], [188, -48, true]]),
  seawall: [...bench(-96, -150, 104), ...bench(96, -150, 104), ...stand([[-178, -118], [0, -118], [178, -118, true]])],
};
export const MARKET_CLEAR: Record<string, Clear[]> = {
  noodles: [[-60, -232, 104, 48], [-120, -200, 34, 100]], games: [[-60, -174, 120, 48]], stage: [[-150, -214, 300, 120]], snacks: [[-138, -90, 108, 40], [62, -104, 80, 40]],
  fortune: [[-50, -234, 100, 46], [-40, -156, 80, 70]], pier: [[-200, -270, 160, 90]], mystery: [[-74, -184, 160, 126]],
  lanterns: [], square: [], seawall: [],
};
