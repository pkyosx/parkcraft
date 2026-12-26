import {isBath} from "./bath.ts";
import {TILE} from "./map.ts";
import {REAL, parkClock} from "../parktime.ts";
import type {ParkTime} from "../parktime";
import type {Rect, Sky} from "./map";
import {SIGNS} from "./signs.ts";
import type {Seat} from "./art";
import type {LookParts} from "../face";

/** Answer of /api/photos/{id}. The ids count the people of this photo and say nothing else. */
export type PhotoPerson = {id: string; name: string; color: number; look: LookParts; doing: string; holding?: string; hand?: string; post?: string; /** Where it was in the cell, from 0 to 1. Many can have the same place. */ at?: [number, number]};
export type Photo = {id: string; island: string; island_name: string; cell: string; place: string; sky: Sky; xmas?: boolean; day: string; when: string; text: string; by?: {id: string; name: string} | null; people: PhotoPerson[]};

/** The saved image, and the picture inside its border. */
export const CARD = {w: 1600, h: 1200}, PICTURE = {x: 48, y: 48, w: 1504, h: 972};

export const dateOf = ({day, when}: Pick<Photo, "day" | "when">) => [day.replaceAll("-", "."), when].filter(Boolean).join(" ");
const PARTS: [number, string][] = [[5, "深夜"], [11, "早上"], [13, "中午"], [17, "下午"], [19, "傍晚"], [24, "晚上"]];
/** What is written on a picture of the map. The date is that in Taiwan, and the part of the day that of the sky in the picture. The parts of the day are those of `partOfDay` in photos_tools.go. */
export function captionOf(at: number, park: ParkTime = REAL, island?: string, cell?: string): Pick<Photo, "place" | "day" | "when"> {
  const day = new Date(at).toLocaleDateString("sv-SE", {timeZone: "Asia/Taipei"}), hour = parkClock(at, park) / 3600000;
  return {place: island ? [island, cell].filter(Boolean).join("・") : "八爪樂園全景", day, when: PARTS.find(([until]) => hour < until)![1]};
}
/** Without the island. */
export const spotOf = ({place}: Pick<Photo, "place">) => place.split("・").pop()!;
export const fileOf = (photo: Pick<Photo, "place" | "day">) => `${["八爪樂園", spotOf(photo).replace(/[\\/:*?"<>|\p{Cc}]/gu, ""), photo.day.replaceAll("-", "")].filter(Boolean).join("-")}.png`;

/** Under the place. The server puts the configured name in for the built-in one, see site.go, so it has to stay one plain text. */
export const signature = (host: string) => `八爪樂園 ParkCraft・${host}`;

/** Half of the way between two who hold hands. */
const HOLD = 24;
/** Up to so many stand in one row with room for what each of them holds; more stand in two rows. */
const FEW = 5;
const APART = {few: 78, many: 60};
/** The only row of a few, and the front and back rows of many. */
const ONLY = -38, FRONT = -10, BACK = -76;
export const ROWS = [ONLY, FRONT, BACK];
const LOW_DOING = ["sit", "rest"], LOW = ["bench", "chair", "lounger", "ground"];

/** Gives everybody a place near the middle where the face can be seen. Those who hold hands get two side by side, and in each row the order from left to right is that of `at`. */
export function arrange(people: PhotoPerson[], all: Seat[], by?: string): Map<string, Seat> {
  const placed = new Map<string, Seat>(), used = new Set<Seat>(), seats = all.filter(({view, kind}) => view !== "back" && kind !== "play");
  const few = people.length <= FEW, side = few ? APART.few : APART.many;
  const crowded = (at: {x: number; y: number}) => [...placed.values()].reduce((sum, other) => {
    const x = Math.abs(other.x - at.x), y = Math.abs(other.y - at.y), room = few || y < 30 ? side : side / 2;
    // Of those who bathe only the head is seen, and whoever stands before it would hide all of them.
    const hides = isBath(other.kind) && x < 80 && at.y > other.y && at.y - other.y < 150;
    return sum + (hides ? 1500 : x < room && y < 90 ? 300 + 8 * (room - x) : 0);
  }, 0);
  const middle = () => few && placed.size ? [...placed.values()].reduce((sum, {x}) => sum + x, 0) / placed.size / 2 : 0;
  const level = () => [...placed.values()].find(({kind}) => kind === "stand")?.y ?? ONLY;
  const cost = (at: {x: number; y: number}) => Math.abs(at.x - middle()) + (few ? 1.5 * Math.abs(at.y - level()) : 1.5 * Math.min(Math.abs(at.y - FRONT), Math.abs(at.y - BACK))) + crowded(at);
  const best = <T,>(list: T[], of: (one: T) => number): T | undefined => list.map((one) => ({one, cost: of(one)})).sort((a, b) => a.cost - b.cost)[0]?.one;
  const free = (kinds: string[]) => seats.filter((seat) => kinds.includes(seat.kind) && !used.has(seat) && ![...placed.values()].includes(seat));
  const couples = people.flatMap((one) => { const other = people.find(({id}) => id === one.hand); return other && other !== one && (one.id < other.id || other.hand !== one.id) ? [[one, other]] : []; });

  for (const one of people.filter(({doing}) => LOW_DOING.includes(doing) || seats.some(({kind}) => kind === doing && kind !== "stand"))) {
    if (couples.flat().includes(one)) continue;
    const seat = best(free([one.doing]), cost) ?? best(free(one.doing === "rest" ? ["ground"] : LOW), (seat) => cost(seat) + 0.6 * Math.abs(seat.x - ((one.at?.[0] ?? 0.5) - 0.5) * TILE.w));
    if (seat) placed.set(one.id, seat);
  }
  for (const [one, other] of couples) {
    if (placed.has(one.id) || placed.has(other.id)) continue;
    const stand = free(["stand"]), spots = stand.flatMap((a) => stand.filter((b) => b.x > a.x && b.x - a.x < 120 && Math.abs(a.y - b.y) < 30).map((b) => ({x: (a.x + b.x) / 2, y: Math.max(a.y, b.y), of: [a, b]})));
    const at = best(spots.length ? spots : stand.map((seat) => ({...seat, of: [seat]})), (spot) => crowded({...spot, x: spot.x - HOLD}) + crowded({...spot, x: spot.x + HOLD}) + cost(spot) + Math.abs(spot.of[0].x - spot.of[spot.of.length - 1].x)) ?? {x: 0, y: -20, of: []};
    at.of.forEach((seat) => used.add(seat));
    placed.set(one.id, {kind: "stand", x: at.x - HOLD, y: at.y}); placed.set(other.id, {kind: "stand", x: at.x + HOLD, y: at.y, flip: true});
  }
  const standing: PhotoPerson[] = [];
  // Whoever took the photo comes first, and so stands in the middle. Those who sit on the ground or hold something would be hidden in the back row, and the staff are short.
  const shows = ({doing, holding, post}: PhotoPerson) => LOW_DOING.includes(doing) || Boolean(holding || post), first = (one: PhotoPerson) => one.id === by ? 2 : Number(shows(one));
  for (const one of [...people].sort((a, b) => first(b) - first(a))) {
    if (placed.has(one.id)) continue;
    const seat = best(free(["stand"]), (at) => cost(at) + (few ? 0 : shows(one) ? 3 * Math.abs(at.y - FRONT) : (one.at?.[1] ?? 0.8) < 0.8 ? 0.2 * Math.abs(at.y - BACK) : 0)) ?? {kind: "stand", x: (placed.size % 6 - 2.5) * 62, y: placed.size % 2 ? -14 : -70};
    placed.set(one.id, {...seat, flip: seat.x > 0});
    standing.push(one);
  }
  const across = (one: PhotoPerson) => one.at?.[0] ?? 0.5, deep = standing.map(({id}) => placed.get(id)!.y), half = (Math.min(...deep) + Math.max(...deep)) / 2;
  const isFront = (one: PhotoPerson) => few || placed.get(one.id)!.y >= half;
  for (const front of [true, false]) {
    const row = standing.filter((one) => isFront(one) === front), spots = row.map(({id}) => placed.get(id)!).sort((a, b) => a.x - b.x), taker = row.find(({id}) => id === by);
    const order = row.filter((one) => one !== taker).sort((a, b) => across(a) - across(b));
    // Of those with the same place, whoever took the photo stands in the middle.
    if (taker) order.splice(order.filter((one) => across(one) < across(taker)).length + Math.ceil(order.filter((one) => across(one) === across(taker)).length / 2), 0, taker);
    order.forEach((one, n) => placed.set(one.id, {...spots[n], flip: spots[n].x > 0}));
  }
  return placed;
}

/** From this many on, people line up. */
export const GROUP = 3;
/** From one to the next in a row, and half of what is left free before the sight of the place. */
const STEP = 68, ALLEY = 62;
/** Where the rows stand. The names of the back row have room over the hats of the front row. */
const NEAR = -2, HIGH = -140;
/** `mid` is the middle of the room somebody has for the name. */
export type Place = Seat & {mid: number};
/** What stands behind the feet of the back row: from `x` to `x + w`. */
export type Lineup = {places: Map<string, Place>; steps: {x: number; w: number}[]; sight: Rect | null};

/** What a place is known for, if it stands in the middle: a fire, a tree, a fountain. */
const sightOf = (things: [number, number, number, number][]): Rect | null => things.map(([x, y, w, h]) => ({x, y, w, h})).filter(({x, w}) => w <= 230 && x < -10 && x + w > 10).sort((a, b) => Math.abs(a.x + a.w / 2) - Math.abs(b.x + b.w / 2))[0] ?? null;

/** Two rows wherever people were, with everybody's face and name to be seen and the sight of the place between them. Those who hold hands stay together. */
export function lineUp(people: PhotoPerson[], things: [number, number, number, number][], by?: string): Lineup {
  const sight = sightOf(things), places = new Map<string, Place>(), steps: Lineup["steps"] = [], inner = sight ? ALLEY : STEP / 2;
  const taken = new Set<string>(), units: PhotoPerson[][] = [];
  for (const one of people) {
    if (taken.has(one.id)) continue;
    const other = people.find(({id, hand}) => id !== one.id && !taken.has(id) && (id === one.hand || hand === one.id));
    units.push(other ? [one, other] : [one]);
    for (const {id} of units.at(-1)!) taken.add(id);
  }
  const first = (unit: PhotoPerson[]) => Math.max(...unit.map(({id, doing, holding, post}) => id === by ? 3 : LOW_DOING.includes(doing) ? 2 : Number(Boolean(holding || post))));
  const front: PhotoPerson[][] = [], back: PhotoPerson[][] = [], half = Math.ceil(people.length / 2);
  for (const unit of [...units].sort((a, b) => first(b) - first(a))) (front.flat().length + unit.length <= half ? front : back).push(unit);
  const across = (unit: PhotoPerson[]) => unit.reduce((sum, {at}) => sum + (at?.[0] ?? 0.5), 0) / unit.length;
  for (const row of [front, back]) {
    const order = row.filter((unit) => !unit.some(({id}) => id === by)).sort((a, b) => across(a) - across(b)), taker = row.find((unit) => !order.includes(unit));
    if (taker) order.splice(Math.floor(order.length / 2), 0, taker);
    const count = row.flat().length, y = row === front ? NEAR : HIGH;
    // Without a sight the row is in the middle; with one it parts, and an odd one goes left in front and right behind.
    const fits = row === front ? Math.ceil(count / 2) : Math.floor(count / 2), sides: PhotoPerson[][][] = [[], []];
    for (const unit of order) sides[sight && sides[0].flat().length + unit.length > fits ? 1 : 0].push(unit);
    const left = sight ? sides[0].flat().length : count / 2;
    const mid = (n: number) => sight ? n < left ? -inner - (left - 1 - n) * STEP : inner + (n - left) * STEP : (n + 0.5 - left) * STEP;
    let n = 0;
    for (const unit of sides.flat()) for (const [index, one] of unit.entries()) {
      const at = mid(n++), pair = unit.length > 1, x = pair ? at + (index ? -1 : 1) * (STEP / 2 - HOLD) : at;
      places.set(one.id, {kind: !pair && LOW_DOING.includes(one.doing) ? "ground" : "stand", x, y, mid: at, flip: pair ? index === 1 : x > 0});
    }
    if (row === back) {
      const wide = (sight ? Math.max(left, count - left) : count) * STEP;
      for (const x of sight ? [STEP / 2 - inner - wide, inner - STEP / 2] : [-wide / 2]) steps.push({x, w: wide});
    }
  }
  return {places, steps, sight};
}

/** On the boards of a pier nobody can step aside, so a few stand in one even row and many in two. The back row looks through the gaps. */
export function onPier(places: Seat[], count: number): Seat[] {
  const left = Math.min(...places.map(({x}) => x)) - 25, right = Math.max(...places.map(({x}) => x)) + 45, near = Math.max(...places.map(({y}) => y));
  const front = count > FEW ? Math.ceil(count / 2) : count, step = Math.min(APART.few, Math.max(48, (right - left) / (count > FEW ? front - 0.5 : Math.max(1, front - 1)))), start = (left + right - (front - 1) * step) / 2;
  return Array.from({length: count}, (_, n) => ({kind: "stand", x: start + (n < front ? n : n - front + 0.5) * step, y: n < front ? near : near - 62}));
}

/** Whoever has a place there, with the hat and the name. */
export const figureRect = ({x, y}: Pick<Seat, "x" | "y">): Rect => ({x: x - 46, y: y - 118, w: 92, h: 142});
const cover = (a: Rect, b: Rect) => Math.max(0, Math.min(a.x + a.w, b.x + b.w) - Math.max(a.x, b.x)) * Math.max(0, Math.min(a.y + a.h, b.y + b.h) - Math.max(a.y, b.y));

/** The board with the name of the place: the lettering that the cell has, or one of our own that covers nobody. */
export function signFor(island: string, cell: string, text: string, seats: Seat[], things: [number, number, number, number][]): {rect: Rect; drawn: boolean} {
  const own = SIGNS[island]?.[cell]?.[0];
  if (own) return {rect: {x: own[0], y: own[1], w: own[2], h: own[3]}, drawn: false};
  const w = [...text].length * 16 + 22, h = 64, people = seats.map(figureRect);
  const spots = [-70, -100, -130, -160, -190].flatMap((y) => Array.from({length: 17}, (_, n): Rect => ({x: (n - 8) * 22 - w / 2, y: y - h, w, h}))).filter(({x}) => Math.abs(x + w / 2) + w / 2 < TILE.w / 2);
  const middle = seats.reduce((sum, {x}) => sum + x, 0) / Math.max(1, seats.length);
  const cost = (at: Rect) => people.reduce((sum, one) => sum + cover(at, one), 0) * 6 + things.reduce((sum, [x, y, w, h]) => sum + cover(at, {x, y, w, h}), 0) * 3 + Math.abs(at.x + w / 2 - middle) * 8 + Math.abs(at.y + h + 70) * 6;
  return {rect: spots.reduce((a, b) => cost(b) < cost(a) ? b : a), drawn: true};
}

/** The least that is shown, so that a lone visitor still stands somewhere. */
const LEAST = 330;
/** What the camera shows of people in rows: all of them, and as much as fits of a tall sight. */
export const rowsFrame = ({places, sight}: Lineup) => frameOf([...places.values()], sight ? {...sight, y: Math.max(sight.y, -300), h: 1} : {x: 0, y: HIGH, w: 0, h: 0});

/** What the camera shows, in the units of the cell art: everybody and the sign, and more of the sky than of the ground. */
export function frameOf(seats: Seat[], sign: Rect, shape = PICTURE.w / PICTURE.h): Rect {
  const all = [...seats.map(figureRect), sign];
  const [left, top, right, bottom] = [Math.min(...all.map(({x}) => x)) - 12, Math.min(...all.map(({y}) => y)) - 14, Math.max(...all.map(({x, w}) => x + w)) + 12, Math.max(...all.map(({y, h}) => y + h)) + 6];
  const w = Math.max(LEAST, right - left, (bottom - top) * shape), h = w / shape;
  return {x: (left + right - w) / 2, y: top - (h - bottom + top) * 0.65, w, h};
}
