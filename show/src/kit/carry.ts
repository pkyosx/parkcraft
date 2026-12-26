import {MOTION} from './tokens.ts';

/** hw 身體半寬、top 身體上緣、hip 身體下緣、head 頭中心高度、leg 腳的間距 */
export type Build = {hw: number; top: number; hip: number; head: number; hs: number; leg: number; lw: number};
export const BUILDS: Record<string, Build> = {
  small: {hw: 44, top: -122, hip: -47, head: -176, hs: 0.95, leg: 18, lw: 21},
  regular: {hw: 50, top: -144, hip: -58, head: -202, hs: 1, leg: 20, lw: 23},
  round: {hw: 66, top: -144, hip: -54, head: -200, hs: 1.02, leg: 27, lw: 28},
  tall: {hw: 41, top: -172, hip: -82, head: -227, hs: 0.97, leg: 18, lw: 20},
};

/** 走了 u 個循環時，靠近觀眾的腳前後移動多少（dx）、身體抬高多少（bob） */
export const strideAt = (u: number): {dx: number; bob: number} => {
  const q = (((u % 1) + 1) % 1) * 2;
  return {dx: MOTION.aiWalk.stride / 4 * (q < 1 ? 2 * q - 1 : 3 - 2 * q), bob: 5 * Math.abs(Math.sin(u * Math.PI * 2))};
};
/** 坐著時上半身下移多少，讓身體下緣落在座面（-36）或地上 */
export const seatShift = ({hip}: Build, chair: boolean) => (chair ? -36 : -12) - hip;

/** 拿著東西的手離腳底中點多遠，面向右 */
export const gripAt = (b: Build, pose: 'stand' | 'walk' | 'chair' | 'ground', u = 0): [number, number] => {
  const side = -b.hw - 13;
  if (pose === 'chair' || pose === 'ground') return [side, b.hip - 26 + seatShift(b, pose === 'chair')];
  const {dx, bob} = pose === 'walk' ? strideAt(u) : {dx: 0, bob: 0};
  return [side - dx * 0.3, b.top + 66 - bob];
};
/** 手的半徑 */
export const handSize = ({lw}: Build) => (lw - 3) * 0.68;
