import type {At, Rect} from "./map";

/** The middle of the view in park units, and how many pixels one unit takes. */
export type Camera = {x: number; y: number; k: number};
export type View = {w: number; h: number};
export type Level = "park" | "island" | "cell";
export type Steps = Record<Level, number>;

const clamp = (value: number, least: number, most: number) => Math.min(most, Math.max(least, value));

export const fit = (rect: Rect, view: View, margin = 0.06): Camera => ({
  x: rect.x + rect.w / 2, y: rect.y + rect.h / 2, k: Math.min(view.w / rect.w, view.h / rect.h) * (1 - 2 * margin),
});

export const toScreen = ({x, y, k}: Camera, view: View, [px, py]: At): At => [(px - x) * k + view.w / 2, (py - y) * k + view.h / 2];
export const toPark = ({x, y, k}: Camera, view: View, [sx, sy]: At): At => [(sx - view.w / 2) / k + x, (sy - view.h / 2) / k + y];
export const seen = ({x, y, k}: Camera, view: View): Rect => ({x: x - view.w / 2 / k, y: y - view.h / 2 / k, w: view.w / k, h: view.h / k});
export const meets = (a: Rect, b: Rect) => a.x < b.x + b.w && b.x < a.x + a.w && a.y < b.y + b.h && b.y < a.y + a.h;

/** Fills the screen with the rectangle, cutting off what does not fit. */
export const cover = (rect: Rect, view: View): Camera => ({x: rect.x + rect.w / 2, y: rect.y + rect.h / 2, k: Math.max(view.w / rect.w, view.h / rect.h)});

/** Like `cover`; when the top and bottom are cut, more sky goes than islands. */
export function overlook(park: {w: number; h: number}, view: View): Camera {
  const camera = cover({x: 0, y: 0, w: park.w, h: park.h}, view);
  const shown = view.h / camera.k / 2;
  return {...camera, y: clamp(park.h * 0.58, shown, Math.max(shown, park.h - shown))};
}

/** Keeps the camera over `area`; one that is smaller than the screen stays in the middle. */
export function limit(camera: Camera, area: Rect, view: View, least: number, most: number): Camera {
  const k = clamp(camera.k, least, most);
  const inside = (at: number, from: number, size: number, shown: number) => shown >= size ? from + size / 2 : clamp(at, from + shown / 2, from + size - shown / 2);
  return {k, x: inside(camera.x, area.x, area.w, view.w / k), y: inside(camera.y, area.y, area.h, view.h / k)};
}

/** From one rectangle to another. */
export const mix = (a: Rect, b: Rect, p: number): Rect => ({x: a.x + (b.x - a.x) * p, y: a.y + (b.y - a.y) * p, w: a.w + (b.w - a.w) * p, h: a.h + (b.h - a.h) * p});

/** Zooms while the point under the finger or the pointer stays where it is. */
export function zoomAt(camera: Camera, view: View, at: At, factor: number, least = 0, most = Infinity): Camera {
  const k = clamp(camera.k * factor, least, most);
  const [px, py] = toPark(camera, view, at);
  return {k, x: px - (at[0] - view.w / 2) / k, y: py - (at[1] - view.h / 2) / k};
}

export const levelOf = (k: number, steps: Steps): Level => k >= Math.sqrt(steps.island * steps.cell) ? "cell" : k >= Math.sqrt(steps.park * steps.island) ? "island" : "park";

/** 0 at `from`, 1 at `to`, even in between for the eye. */
export const between = (k: number, from: number, to: number) => clamp(Math.log(k / from) / Math.log(to / from), 0, 1);

export function flight(from: Camera, to: Camera, progress: number): Camera {
  if (progress >= 1) return to;
  const p = progress < 0.5 ? 4 * progress ** 3 : 1 - (2 - 2 * progress) ** 3 / 2;
  const k = from.k * (to.k / from.k) ** p;
  // Moving in step with the scale keeps the target on a straight line across the screen.
  const q = Math.abs(to.k / from.k - 1) < 1e-3 ? p : (1 / from.k - 1 / k) / (1 / from.k - 1 / to.k);
  return {k, x: from.x + (to.x - from.x) * q, y: from.y + (to.y - from.y) * q};
}
