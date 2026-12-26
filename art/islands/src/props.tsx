/** 三座新島共用的道具：字、長椅、碼頭 */
import React from 'react';
import {C, SANS} from './tokens';
import type {TimeOfDay} from './tokens';
import {Boat} from './islands';
import {FerryBoard} from './pier';
import type {FerryRow} from './pier';
import {PaperLamp, Steam, WOOD, lampLevel, pick, shade} from './kit';

export const WATER = {
  day: {deep: '#4fc4c0', mid: '#7ad8cf', light: '#c8f4ec'},
  dusk: {deep: '#c9788a', mid: '#e79a92', light: '#ffd9c4'},
  night: {deep: '#2c4f8c', mid: '#3f6aab', light: '#9bc4f0'},
};
export const Ink: React.FC<{x: number; y: number; size: number; fill: string; children: React.ReactNode}> = ({x, y, size, fill, children}) => (
  <text x={x} y={y} fontSize={size} fill={fill} fontWeight={700} textAnchor="middle" fontFamily={SANS}>{children}</text>
);
/** 長椅：底部中央在 (x, y) */
export const Bench: React.FC<{x: number; y: number; w?: number; mode: TimeOfDay}> = ({x, y, w = 92, mode}) => {
  const k = WOOD[mode];
  return (
    <g transform={`translate(${x} ${y})`}>
      <ellipse rx={w * 0.6} ry={6} {...shade()} />
      {[-w / 2 + 7, w / 2 - 15].map((q) => <rect key={q} x={q} y={-24} width={8} height={24} rx={3} fill={k.dark} />)}
      <rect x={-w / 2} y={-54} width={w} height={11} rx={5} fill={k.mid} /><rect x={-w / 2} y={-41} width={w} height={8} rx={4} fill={k.mid} />
      {[-w / 2 + 9, w / 2 - 15].map((q) => <rect key={q} x={q} y={-54} width={6} height={30} fill={k.dark} />)}
      <rect x={-w / 2 - 4} y={-28} width={w + 8} height={11} rx={5} fill={k.light} />
      <rect x={-w / 2 + 2} y={-33} width={w - 4} height={9} rx={4.5} fill={pick(mode, '#ff7d61', '#d8606a', '#8c3f66')} /><rect x={-w / 2} y={-56} width={w} height={5} rx={2.5} fill={k.dark} />
    </g>
  );
};
export const Harbor: React.FC<{mode: TimeOfDay; rows: FerryRow[]; steam?: boolean}> = ({mode, rows, steam}) => {
  const k = WOOD[mode], w = WATER[mode], L = lampLevel(mode);
  const board = pick(mode, undefined, undefined, {board: '#120f2e', row: '#221d48', frame: '#3b2d70'});
  return (
    <>
      <rect x={-212} y={-100} width={425} height={100} fill={pick(mode, '#3fa9b3', '#6f3f79', '#20376e')} />
      <path d="M-196 -70h54M40 -20h62M112 -74h40M-90 -14h36" stroke={w.light} strokeWidth={4} strokeLinecap="round" opacity={0.6} />
      {[-190, -122, -54].map((q) => <path key={q} d={`M${q} -112V-24`} stroke={k.dark} strokeWidth={13} strokeLinecap="round" />)}
      <path d="M-208 -116H-36V-86H-208Z" fill={k.light} /><path d="M-208 -90H-36V-80H-208Z" fill={k.dark} />{[-174, -140, -106, -72].map((q) => <path key={q} d={`M${q} -116V-90`} stroke={k.mid} strokeWidth={3} />)}
      <Boat x={72} y={-34} scale={0.46} passenger={false} lantern={L} hullColor={pick(mode, C.coral, '#d8606a', '#8c3f66')} sailColor={pick(mode, '#fff4dc', '#efc9b8', '#bfb0cf')} trimColor={pick(mode, '#fff4dc', '#efc9b8', '#bfb0cf')} />
      <FerryBoard x={-120} y={-196} scale={0.42} w={340} maxRows={2} title="船班" mode={mode === 'day' ? 'day' : 'dusk'} theme={board} rows={rows} />
      {/* 蒸氣把看板燻得霧霧的 */}
      {steam && <><Steam x={-168} y={-156} size={13} mode={mode} o={0.7} /><Steam x={-70} y={-170} size={15} mode={mode} delay={2.2} o={0.7} /><Steam x={180} y={-46} size={14} mode={mode} delay={3} /></>}
      <PaperLamp x={-46} y={-160} mode={mode} /><path d="M-46 -160V-116" stroke={k.dark} strokeWidth={6} />
    </>
  );
};
