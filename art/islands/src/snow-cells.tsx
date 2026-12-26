/** 雪人島接進全景地圖：場景加上雪地地面與居民站位。地面、飄雪和居民由網站另外畫 */
import React from 'react';
import {GroundTile} from './terrain';
import {FerryBoard} from './pier';
import {WOOD, signBoard} from './kit';
import {Ink} from './props';
import {IceTile, SNOW_CELLS, SnowTile} from './snow';
import {SEATS} from './seats';
import {useSvgId} from './util';
import {bench, ground, group} from './scenery';
import type {Clear, P, Seat} from './scenery';
import type {ShoreTheme, TimeOfDay} from './tokens';

export const SNOW_SHORE: Record<TimeOfDay, Partial<ShoreTheme>> = {
  day: {sand: '#eef4ff', wet: '#d3e0f6', face: '#a9bbe0'}, dusk: {sand: '#f2d3dc', wet: '#dcb2c8', face: '#a5749c'}, night: {sand: '#8d9bd0', wet: '#7380b8', face: '#4b5590'},
};
export const SNOW_GROUND: Record<TimeOfDay, Record<'base' | 'a' | 'b' | 'c' | 'line' | 'dotA' | 'dotB', string>> = {
  day: {base: '#eef4ff', a: '#e2ebfb', b: '#ffffff', c: '#ffffff', line: '#cbd8f2', dotA: '#ffffff', dotB: '#cbd8f2'},
  dusk: {base: '#f2d3dc', a: '#e8c4d4', b: '#fde6e4', c: '#fde6e4', line: '#d2a6c0', dotA: '#fde6e4', dotB: '#d2a6c0'},
  night: {base: '#8d9bd0', a: '#8290c6', b: '#a3b0e0', c: '#a3b0e0', line: '#727fb6', dotA: '#a3b0e0', dotB: '#727fb6'},
};
/** 蓋在雪地上的一格：積雪、圓角的冰池或小屋前的木板 */
export const SnowFloor: React.FC<P & {id: string}> = ({id, mode}) => {
  const c = SNOW_CELLS.find((q) => q.id === id)!;
  const clip = useSvgId(), snow = <SnowTile mode={mode} seed={c.col * 7 + c.row * 3 + 1} />;
  if (c.ground !== 'ice' && c.ground !== 'wood') return snow;
  const [top, round] = c.ground === 'ice' ? [-229, 96] : [-116, 30], edge = {x: -204, y: top, width: 408, height: -top - 5, rx: round};
  return <>{snow}<rect {...edge} fill="none" stroke={SNOW_GROUND[mode].line} strokeWidth={12} /><clipPath id={clip}><rect {...edge} /></clipPath><g clipPath={`url(#${clip})`}>{c.ground === 'ice' ? <IceTile mode={mode} /> : <GroundTile kind="wood" mode={mode} seed={3} />}</g></>;
};
export const SNOW_IDS = SNOW_CELLS.map(({id}) => id as string);
/** 和 props.tsx 的 Harbor 同一塊看板，填上船班 */
const Ferries: React.FC<P> = ({mode}) => <><path d="M-154 -204V-112M-86 -204V-112" stroke={WOOD[mode].dark} strokeWidth={10} strokeLinecap="round" /><FerryBoard x={-120} y={-196} scale={0.42} w={340} maxRows={2} title="船班" mode={mode === 'day' ? 'day' : 'dusk'} theme={mode === 'night' ? {board: '#120f2e', row: '#221d48', frame: '#3b2d70'} : undefined} rows={[{to: '免費搭乘　往入口島'}, {to: '海風很大　抓好帽子'}]} /></>;
/** 掛在棚子正面，排隊的人才擋不到 */
const CocoaSign: React.FC<P> = ({mode}) => <><rect x={-62} y={-209} width={124} height={34} rx={9} fill={signBoard(mode)} stroke={WOOD[mode].dark} strokeWidth={4} /><Ink x={0} y={-184} size={22} fill="#4b2f6e">熱可可</Ink></>;
export const SnowScene: React.FC<P & {id: string}> = ({id, mode}) => { const {Things} = SNOW_CELLS.find((q) => q.id === id)!; return <><Things mode={mode} />{id === 'pier' && <Ferries mode={mode} />}{id === 'cocoa' && <CocoaSign mode={mode} />}</>; };

const at = SEATS.snow, own = (id: string) => (at[id] ?? []) as unknown as Seat[];
const stand = (list: [number, number, boolean?][]): Seat[] => list.map(([x, y, flip]) => ({kind: 'stand', x, y, ...(flip && {flip})}));
export const SNOW_SEATS: Record<string, Seat[]> = {
  pines: [...bench(14, -116), ...bench(-60, -26, 82), ...stand([[-126, -20], [58, -34, true], [112, -14], [168, -20, true], [96, -84], [-128, -92]])],
  // 圍著大聖誕樹站一圈
  bigtree: stand([[-178, -100], [-164, -50], [-108, -10], [-38, -3], [38, -3, true], [108, -10, true], [166, -48, true], [180, -102, true]]),
  cabin: [...bench(-118, -20, 76), ...bench(78, -20, 76), ...stand([[-36, -12], [12, -16, true], [150, -16, true], [-178, -40], [182, -58, true]])],
  // 左邊兩位站高一點：下一格碼頭的船班牌會蓋住 y > -35
  snowmen: stand([[-178, -66], [-126, -66], [-6, -14], [42, -20, true], [146, -10], [186, -38, true], [6, -66]]),
  rink: [...own('rink'), ...([[-76, -106], [16, -92], [-150, -118], [38, -142]] as [number, number][]).map(([x, y], n) => ({kind: 'skate', x, y, ...(n % 2 && {flip: true})} as Seat)), ...ground([[-186, -14], [180, -10]]), ...stand([[-120, -4], [116, -4, true]])],
  cocoa: group(1),
  sledhill: [...own('sledhill'), ...stand([[-150, -8], [-104, -14, true], [-20, -10], [36, -6, true], [92, -4]]), ...ground([[-64, -14]])],
  pier: stand([[-190, -92], [-150, -86], [-112, -94, true], [-70, -88, true]]),
  igloo: [{kind: 'ground', x: 95, y: -30}, ...stand([[-172, -20], [-126, -8], [-40, -8], [16, -12, true], [166, -34, true], [186, -90, true]])],
  wishbell: [...bench(110, -36, 100), ...stand([[-160, -28], [-112, -10], [-58, -6, true], [26, -10], [178, -20, true]])],
};
export const SNOW_CLEAR: Record<string, Clear[]> = {
  pines: [[-40, -180, 110, 70]], bigtree: [[-90, -350, 180, 290]], cabin: [[-140, -250, 280, 150]], snowmen: [[-150, -230, 330, 130]], rink: [[-150, -180, 300, 120]],
  cocoa: [[-130, -260, 260, 170]], sledhill: [[-120, -270, 130, 110]], pier: [[-200, -270, 160, 90]], igloo: [[-140, -206, 256, 150]], wishbell: [[-90, -300, 180, 190]],
};
