// Colours and light for day, dusk and night, taken from the offline picture and tuned for a view from above.
import {dir, mix, norm, smooth} from './math';
import type {V3} from './math';
const L = {
  day: {haze: [0.55, 0.80, 1.0], mid: [0.13, 0.42, 0.95], zen: [0.03, 0.18, 0.72], amb0: [0.27, 0.25, 0.31], amb1: [0.32, 0.39, 0.55], fill: [0.14, 0.13, 0.13], sun: [1.24, 1.06, 0.76], rim: [0.4, 0.45, 0.5], deep: [0.012, 0.20, 0.42], teal: [0.03, 0.44, 0.60], shal: [0.22, 0.95, 0.85], crest: [1, 1, 1], foam: [1.25, 1.28, 1.25], cloud: [1.5, 1.48, 1.45], cloudLow: [0.72, 0.84, 1.05], grade: [0.82, 0.81, 0.80], warm: [1.35, 1.08, 0.57], k: [0.42, 0, 0, 1.24], m: [0.10, 0.30, 0.16, 0], light: dir(-2.35, 0.85)},
  dusk: {haze: [0.86, 0.36, 0.22], mid: [0.30, 0.13, 0.34], zen: [0.05, 0.04, 0.20], amb0: [0.10, 0.06, 0.18], amb1: [0.12, 0.09, 0.31], fill: [0.17, 0.07, 0.16], sun: [0.92, 0.23, 0.11], rim: [1.0, 0.45, 0.22], deep: [0.040, 0.075, 0.21], teal: [0.09, 0.17, 0.34], shal: [0.34, 0.42, 0.48], crest: [1, 0.62, 0.52], foam: [1.05, 0.70, 0.64], cloud: [1.25, 0.52, 0.38], cloudLow: [0.34, 0.15, 0.34], grade: [0.68, 0.50, 0.70], warm: [2.6, 1.6, 0.6], k: [0.85, 0.65, 0.9, 1.10], m: [1, 0.20, 0.22, 0], light: dir(-0.95, 0.46)},
  night: {haze: [0.035, 0.05, 0.15], mid: [0.014, 0.020, 0.085], zen: [0.004, 0.006, 0.034], amb0: [0.055, 0.050, 0.14], amb1: [0.095, 0.125, 0.33], fill: [0.070, 0.075, 0.19], sun: [0.22, 0.30, 0.58], rim: [0.2, 0.28, 0.55], deep: [0.007, 0.020, 0.075], teal: [0.014, 0.050, 0.13], shal: [0.06, 0.20, 0.28], crest: [0.20, 0.26, 0.50], foam: [0.20, 0.27, 0.50], cloud: [0.075, 0.085, 0.20], cloudLow: [0.03, 0.035, 0.10], grade: [1.08, 1.05, 1.08], warm: [3.4, 2.1, 0.7], k: [1.15, 0.55, 1, 1.12], m: [1.4, 0, 0.24, 1], light: dir(-0.55, 0.72)},
};
export type Tod = keyof typeof L;
export type Look = typeof L.day;
export const TODS: Tod[] = ['day', 'dusk', 'night'];
/** 0 day, 1 dusk, 2 night, and everything in between. */
export const lookAt = (t: number): Look => { const a = L[TODS[Math.min(2, Math.floor(t))]], b = L[TODS[Math.min(2, Math.ceil(t))]], f = t - Math.floor(t), out = {} as Record<string, number[]>; for (const k of Object.keys(a) as (keyof Look)[]) out[k] = a[k].map((v, i) => mix(v, b[k][i], f)); out.light = norm(out.light as V3); return out as unknown as Look; };
/** Height of the sun above the horizon in Taipei, in degrees. */
const sunIn = (ms: number) => {
  const D = Math.PI / 180, n = (ms - 946728e6) / 864e5, g = (357.528 + 0.9856003 * n) * D, l = (280.46 + 0.9856474 * n + 1.915 * Math.sin(g) + 0.02 * Math.sin(2 * g)) * D, e = 23.439 * D;
  const dec = Math.asin(Math.sin(e) * Math.sin(l)), hour = ((18.697374558 + 24.06570982441908 * n) * 15 + 121.56) * D - Math.atan2(Math.cos(e) * Math.sin(l), Math.cos(l)), lat = 25.04 * D;
  return Math.asin(Math.sin(lat) * Math.sin(dec) + Math.cos(lat) * Math.cos(dec) * Math.cos(hour)) / D;
};
/** The light at this moment in Taiwan, for lookAt. */
export const todAt = (ms: number) => { const h = sunIn(ms); return h > -1 ? smooth(9, 1, h) : 1 + smooth(-2, -9, h); };
