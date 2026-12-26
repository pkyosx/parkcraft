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

/** Beside a panel, less than this is taken up by the buttons of the zoom. */
const BESIDE = 150;
/** The part of the view that lies free between the header, which ends at `top`, and the panels that take the whole width at one of its ends. */
export function freeOf(view: View, top: number, panels: Rect[]): Rect {
  const across = panels.filter(({w}) => view.w - w < BESIDE).sort((a, b) => a.y - b.y), gap = 30;
  let from = top, to = view.h;
  for (const {y, h} of across) if (y - from < gap) from = Math.max(from, y + h);
  for (const {y, h} of across.reverse()) if (to - y - h < gap) to = Math.min(to, y);
  return to - from < view.h / 5 ? {x: 0, y: top, w: view.w, h: view.h - top} : {x: 0, y: from, w: view.w, h: to - from};
}

/** The part of `area` around everything in `all`, with some room; `area` itself when something reaches out of it. */
export function closeTo(all: Rect[], camera: Camera, view: View, area: Rect): Rect {
  const at = all.map((one) => ({from: toScreen(camera, view, [one.x, one.y]), to: toScreen(camera, view, [one.x + one.w, one.y + one.h])}));
  const [left, top, right, bottom] = [Math.min(...at.map(({from}) => from[0])), Math.min(...at.map(({from}) => from[1])), Math.max(...at.map(({to}) => to[0])), Math.max(...at.map(({to}) => to[1]))];
  if (!all.length || left < area.x || top < area.y || right > area.x + area.w || bottom > area.y + area.h) return area;
  const room = Math.max(right - left, bottom - top) * 0.06, x = Math.max(area.x, left - room), y = Math.max(area.y, top - room);
  return {x, y, w: Math.min(area.x + area.w, right + room) - x, h: Math.min(area.y + area.h, bottom + room) - y};
}

/** `area` with those in full who stand across its upper or lower edge with at least half of them in it. */
export function withWhole(area: Rect, people: {x: number; y: number; size: number}[], view: View): Rect {
  let [top, bottom] = [area.y, area.y + area.h];
  for (const {x, y, size} of people) {
    const head = y - size * 0.86, foot = y + size * 0.22, middle = y - size * 0.4;
    if (x < area.x || x > area.x + area.w || middle < area.y || middle > area.y + area.h) continue;
    [top, bottom] = [Math.min(top, head), Math.max(bottom, foot)];
  }
  return {...area, y: Math.max(0, top), h: Math.min(view.h, bottom) - Math.max(0, top)};
}

/** The smallest view of the proportions `shape`, width by height, with all of `area` in it at the same scale. What there is more is at both sides, or at the top; with `even` as much above as below. */
export function widen(camera: Camera, view: View, area: Rect, shape: number, even = false): {camera: Camera; view: View} {
  const w = Math.max(area.w, area.h * shape), h = w / shape, [x, y] = toPark(camera, view, [area.x + area.w / 2, even ? area.y + area.h / 2 : area.y + area.h - h / 2]);
  return {camera: {x, y, k: camera.k}, view: {w, h}};
}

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

/** For a visitor who drags the map: whatever lies in `area` can come to the middle of the screen, with sea around it. Zoomed out to the end, all of it stays in sight. */
export function roam(camera: Camera, area: Rect, view: View, least: number, most: number): Camera {
  const k = clamp(camera.k, least, most), free = between(k, least, least * 1.5);
  const inside = (at: number, from: number, size: number, shown: number) => {
    const edge = Math.min(size, shown) / 2 * (1 - free);
    return clamp(at, from + edge, from + size - edge);
  };
  return {k, x: inside(camera.x, area.x, area.w, view.w / k), y: inside(camera.y, area.y, area.h, view.h / k)};
}

/** Moves `area` out from under what covers the left side of the screen up to `left`, as far as its other side stays on the screen. */
export function clear(camera: Camera, area: Rect, view: View, left: number): Camera {
  const [x] = toScreen(camera, view, [area.x, 0]);
  return {...camera, x: camera.x - clamp(left - x, 0, Math.max(0, view.w - x - area.w * camera.k)) / camera.k};
}

/** From one rectangle to another. */
export const mix = (a: Rect, b: Rect, p: number): Rect => ({x: a.x + (b.x - a.x) * p, y: a.y + (b.y - a.y) * p, w: a.w + (b.w - a.w) * p, h: a.h + (b.h - a.h) * p});

/** Makes `area` large enough for the middle of the camera to lie in it. */
export function around(area: Rect, {x, y}: Pick<Camera, "x" | "y">): Rect {
  const left = Math.min(area.x, x), top = Math.min(area.y, y);
  return {x: left, y: top, w: Math.max(area.x + area.w, x) - left, h: Math.max(area.y + area.h, y) - top};
}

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

/** Where a camera that shows `reach` to both sides has the most to look at. Of equal places it takes the one nearest to `middle`; null when there is nothing. */
export function liveliest(seen: {x: number; weight: number}[], reach: number, middle: number): number | null {
  const worth = (x: number) => seen.reduce((sum, one) => sum + (Math.abs(one.x - x) <= reach ? one.weight : 0), 0);
  return seen.map(({x}) => ({x, worth: worth(x)})).sort((a, b) => b.worth - a.worth || Math.abs(a.x - middle) - Math.abs(b.x - middle))[0]?.x ?? null;
}

/** Moves the map as little as it takes for `box` to be on the screen between `top` and `bottom`. What is too tall for that keeps its lower part in sight. */
export function reveal(camera: Camera, view: View, box: {x: number; y: number; w: number; h: number}, top: number, bottom: number): Camera {
  const into = (from: number, to: number, least: number, most: number) => Math.max(to - most, Math.min(0, from - least));
  return {...camera, x: camera.x + into(box.x, box.x + box.w, 0, view.w) / camera.k, y: camera.y + into(box.y, box.y + box.h, top, bottom) / camera.k};
}
