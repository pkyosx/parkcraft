export type Box = {x: number; y: number; w: number; h: number; /** How much worse it is to cover this than anything else. */ weight?: number};
export const overlap = (a: Box, b: Box) => Math.max(0, Math.min(a.x + a.w, b.x + b.w) - Math.max(a.x, b.x)) * Math.max(0, Math.min(a.y + a.h, b.y + b.h) - Math.max(a.y, b.y));
export const covers = (box: Box, avoid: Box[]) => avoid.reduce((sum, other) => sum + overlap(box, other) * (other.weight ?? 1), 0);

/** The spot that covers least, and the nearest of those. `now` is kept unless another is clearly better. */
export function bestSpot({w, h}: {w: number; h: number}, spots: {x: number; y: number; far: number}[], avoid: Box[], now?: number): number {
  let best = 0;
  let least = Infinity;
  spots.forEach(({x, y, far}, n) => {
    const cost = covers({x, y, w, h}, avoid) + far * w * h * 0.002 - (n === now ? w * h * 0.12 : 0);
    if (cost < least) [best, least] = [n, cost];
  });
  return best;
}

/** Where the name of a cell may hang, from its first place to the side and down, in the units of the cell art. */
export const HANGS = [0, 22, 44, 70, 100, 130, 160, 195, 225, 250].flatMap((down) => [0, -45, 45, -90, 90, -135, 135].map((side): [number, number] => [side, down]));

/** The longest tail of a bubble, in pixels. */
export const TAIL = 40;
/** Where a bubble may be, with its tail from `root` to `tip`. */
export type Place = {x: number; y: number; root: [number, number]; tip: [number, number]};
type Size = {w: number; h: number};
export type Speaker = {x: number; y: number; size: number; /** Where the name under the feet ends. */ foot?: number};
const GAPS = [8, 17, 26, 35], ASIDE = [0, -0.07, 0.07, -0.14, 0.14, -0.21, 0.21, -0.28, 0.28, -0.35, 0.35, -0.42, 0.42];
/** How far from the corners of a bubble its tail begins. */
const CORNER = 12;

export const faceOf = ({x, y, size}: Speaker): Box => ({x: x - size * 0.2, y: y - size * 0.79, w: size * 0.4, h: size * 0.32});
/** Somebody is in sight as long as the middle of the face is. */
export function inSight(speaker: Speaker, view: Box) {
  const face = faceOf(speaker), x = face.x + face.w / 2, y = face.y + face.h / 2;
  return x >= view.x && x <= view.x + view.w && y >= view.y && y <= view.y + view.h;
}

const beside = ({x, size}: Speaker, {w, h}: Size, level: number, parts: number[]) => GAPS.flatMap((gap) => parts.flatMap((part) => [1, -1].map((side): Place => {
  const edge = x + side * size * 0.22, near = edge + side * gap;
  return {x: side > 0 ? near : near - w, y: level - h * part, root: [near, level], tip: [edge, level]};
})));

/** The places of a bubble around the head of whoever speaks, always in the same order, so that a bubble can stay with somebody who walks. */
export function placesAround(speaker: Speaker, {w, h}: Size): Place[] {
  const {x, y, size} = speaker, top = y - size * 0.82;
  const above = GAPS.flatMap((up) => ASIDE.map((aside): Place => ({x: x - w / 2 + aside * w, y: top - up - h, root: [x, top - up], tip: [x, top]})));
  return [...above, ...beside(speaker, {w, h}, y - size * 0.6, [0.5, 0.58, 0.42, 0.65, 0.35])];
}

/** The places below and beside the feet, also always in the same order. */
export function placesLow(speaker: Speaker, {w, h}: Size): Place[] {
  const {x, y, size, foot = y} = speaker;
  const below = GAPS.flatMap((down) => ASIDE.map((aside): Place => ({x: x - w / 2 + aside * w, y: foot + down, root: [x, foot + down], tip: [x, foot]})));
  return [...below, ...beside(speaker, {w, h}, y - size * 0.2, [0.5, 0.65, 0.35, 0.8, 0.2])];
}

/** All places around the head and the feet, moved into the view where they reach over its edge. */
export function placesWithin(speaker: Speaker, {w, h}: Size, view: Box): Place[] {
  const {x, y, size, foot = y} = speaker, top = y - size * 0.82, cheek = y - size * 0.6, chin = y - size * 0.44;
  const clamp = (value: number, least: number, most: number) => Math.max(least, Math.min(most, value));
  return [...placesAround(speaker, {w, h}), ...placesLow(speaker, {w, h})].map((place): Place => {
    const left = clamp(place.x, view.x, view.x + view.w - w), up = clamp(place.y, view.y, view.y + view.h - h);
    if (left === place.x && up === place.y) return place;
    const root = clamp(x, left + CORNER, left + w - CORNER);
    if (up + h <= top) return {x: left, y: up, root: [root, up + h], tip: [x, top]};
    if (up >= chin) return {x: left, y: up, root: [root, up], tip: [x, clamp(up - 8, chin, foot)]};
    const side = left + w / 2 < x ? -1 : 1, level = clamp(cheek, up + CORNER, up + h - CORNER);
    return {x: left, y: up, root: [side > 0 ? left : left + w, level], tip: [x + side * size * 0.22, level]};
  });
}
export const tailOf = ({root, tip}: Place) => Math.hypot(root[0] - tip[0], root[1] - tip[1]);
const tailBox = ({root, tip}: Place): Box => ({x: Math.min(root[0], tip[0]) - 2, y: Math.min(root[1], tip[1]) - 2, w: Math.abs(root[0] - tip[0]) + 4, h: Math.abs(root[1] - tip[1]) + 4});
/** What a bubble takes up, for the next ones to leave free. */
export const bubbleBoxes = (place: Place, {w, h}: {w: number; h: number}): Box[] => [{x: place.x, y: place.y, w, h}, tailBox(place)];

/** Which of the places leaves free all that is `firm`, lies in the view and covers least of what is `soft`; null when there is none. `now` is kept as long as it is free. */
export function freePlace(places: Place[], {w, h}: {w: number; h: number}, firm: Box[], soft: Box[], view: Box, now?: number): number | null {
  const free = (place: Place) => {
    const [box, tail] = bubbleBoxes(place, {w, h});
    return box.x >= view.x && box.y >= view.y && box.x + w <= view.x + view.w && box.y + h <= view.y + view.h && !firm.some((other) => overlap(box, other) > 0 || overlap(tail, other) > 20);
  };
  if (now !== undefined && places[now] && free(places[now])) return now;
  const cost = (place: Place) => covers({x: place.x, y: place.y, w, h}, soft) / (w * h) + tailOf(place) / TAIL;
  return places.flatMap((place, n) => free(place) ? [{n, cost: cost(place)}] : []).sort((a, b) => a.cost - b.cost)[0]?.n ?? null;
}

/** One way to place a bubble: how large it is, where it may be and what it leaves free. */
export type Try = {size: Size; places: () => Place[]; firm: Box[]; soft: Box[]};
/** More than there are places in one try. */
const EACH = 1000;

/** Goes through the tries until one has a free place, and answers a number for `placeAt`. `now` is kept as long as it is free; after that its own try comes first, and the bubble does not grow. */
export function firstFree(tries: Try[], view: Box, now?: number): number | null {
  const mine = now === undefined ? -1 : Math.floor(now / EACH), had = tries[mine];
  const order = tries.map((_, n) => n).filter((n) => !had || n !== mine && tries[n].size.h <= had.size.h);
  for (const n of had ? [mine, ...order] : order) {
    const {size, places, firm, soft} = tries[n];
    const at = freePlace(places(), size, firm, soft, view, n === mine ? now! % EACH : undefined);
    if (at !== null) return n * EACH + at;
  }
  return null;
}
export function placeAt<T extends Try>(tries: T[], at: number): {one: T; place: Place} | null {
  const one = tries[Math.floor(at / EACH)], place = one?.places()[at % EACH];
  return place ? {one, place} : null;
}
