/** 溫泉島接進全景地圖：場景加上居民站位與泡湯的位子。地面和居民由網站另外畫 */
import React from 'react';
import {ONSEN_CELLS} from './onsen';
import {Harbor} from './props';
import {SEATS} from './seats';
import {bench} from './scenery';
import type {Clear, P, Seat} from './scenery';

export const ONSEN_IDS = ONSEN_CELLS.map(({id}) => id as string);
export const OnsenScene: React.FC<P & {id: string}> = ({id, mode}) => {
  if (id === 'pier') return <Harbor mode={mode} steam rows={[{time: '下一班', to: '入口島', status: '靠岸', tone: 'mint'}, {time: '再下班', to: '雪人島', status: '候船'}]} />;
  const {Things} = ONSEN_CELLS.find((q) => q.id === id)!;
  return <Things mode={mode} />;
};

const own = (id: string) => (SEATS.onsen[id] as unknown as Seat[]).map((seat) => ({...seat, ...(seat.x > 0 && {flip: true})}));
const stand = (list: [number, number, boolean?][]): Seat[] => list.map(([x, y, flip]) => ({kind: 'stand', x, y, ...(flip && {flip})}));
export const ONSEN_SEATS: Record<string, Seat[]> = {
  cedar: [...bench(14, -116), ...bench(-98, -28, 78), ...stand([[-166, -20], [-36, -14], [16, -34], [64, -10, true], [116, -26, true], [160, -8, true], [98, -88, true], [-146, -96]])],
  bathhouse: stand([[-118, -22], [-66, -8], [-18, -30], [34, -10, true], [84, -28, true], [134, -8, true], [182, -26, true], [-194, -70]]),
  // 右邊留給「很燙」的牌子
  source: stand([[-150, -14], [-98, -6], [-46, -12], [8, -4, true], [64, -10, true], [-194, -62], [196, -140, true], [-190, -130]]),
  // 左邊兩位站高一點：下一格碼頭的船班牌會蓋住 y > -35
  towels: stand([[-178, -66], [-126, -66], [-34, -12], [16, -24, true], [66, -8, true], [112, -26, true], [160, -6, true], [196, -52, true]]),
  // 沒位子的人站在池子兩側，再來是池子後面，不擋住泡著的人
  bigpool: [...own('bigpool'), ...stand([[-198, -44], [200, -46, true], [-150, -6], [150, -8, true], [-112, -198], [112, -198, true], [-38, -206], [36, -206, true]])],
  // 站在兩位泡腳的人中間
  footbath: [...own('footbath'), ...stand([[-46, -6], [46, -8, true], [-142, -10], [142, -12, true], [-196, -4], [194, -6, true]])],
  milk: stand([[-150, -12], [-98, -20], [-44, -6], [12, -18, true], [66, -6, true], [120, -10, true], [190, -60, true], [-192, -66]]),
  pier: stand([[-190, -92], [-150, -86], [-112, -94, true], [-70, -88, true]]),
  // 先來的站在沙堆旁邊，最後兩個位置才會擋到埋著的人
  sandbath: [...own('sandbath'), ...stand([[150, -6, true], [190, -56, true], [-200, -10], [106, -22, true], [196, -118, true], [-196, -74], [58, -12, true], [4, -4]])],
  bamboo: [...bench(-22, -78, 96), ...stand([[-104, -12], [48, -14, true], [96, -24, true], [150, -4, true], [-156, -28], [-196, -72], [190, -60, true]])],
};
export const ONSEN_CLEAR: Record<string, Clear[]> = {
  cedar: [[-40, -180, 110, 70]], bathhouse: [[-160, -244, 320, 150]], source: [[-140, -156, 250, 110], [102, -126, 96, 62]], towels: [[-140, -214, 256, 160]], bigpool: [[-160, -186, 320, 146]],
  footbath: [[-186, -190, 372, 150]], milk: [[-140, -230, 280, 190]], pier: [[-200, -270, 160, 90]], sandbath: [[-150, -200, 290, 164]], bamboo: [[-140, -240, 236, 170]],
};
