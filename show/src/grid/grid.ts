import type {Cell} from "../world/map.ts";

export type At = [number, number];
export type Kind = "table" | "stall" | "seat" | "building" | "boat" | "nature" | "sign" | "other";
export type Thing = {id: string; kind: Kind; name: string; at: At; size: At; solid: boolean; spots: At[]; table?: number};
export type Place = {id: string; name: string; ground: string; at: At; size: At; exits: string[]};
export type Land = {id: string; name: string; at: At; size: At; open: boolean; places: Place[]; things: Thing[]};
export type Grid = {size: At; islands: Land[]};
type Source = {id: string; name: string; cells: Pick<Cell, "id" | "name" | "col" | "row" | "ground" | "things" | "exits">[]};

/** A cell of the world is this many tiles wide and high, and an island has this much sea around it. */
export const PLACE = 12;
const SEA = 8;
export const ISLAND: At = [4 * PLACE + 2 * SEA, 3 * PLACE + 2 * SEA];
const COLUMNS = 4;
/** Column and row of each island. Once visitors know the world, nothing here may move. */
const WHERE: Record<string, At> = {
  lighthouse: [0, 0], snow: [1, 0], onsen: [2, 0], football: [3, 0],
  reversi: [0, 1], gate: [1, 1], hearts: [2, 1], ninetynine: [3, 1],
  market: [0, 2], armies: [2, 2],
};

const KINDS: [RegExp, Kind, At, boolean][] = [
  [/^比賽桌/, "table", [2, 2], true],
  [/攤|櫃台/, "stall", [4, 2], true],
  [/拱門/, "building", [6, 1], false],
  [/城堡|城牆|帳篷|燈塔|湯屋|冰屋|舞台|看台|小屋|鷹架|數字塔/, "building", [5, 4], true],
  [/椅子|野餐墊|吊床|長桌/, "seat", [3, 1], false],
  [/小船/, "boat", [4, 2], true],
  [/看板|留言板|旗|布條|布簾/, "sign", [2, 1], true],
  [/樹|松|潮池|溫泉池|泉源|泡泡池|溜冰場|足湯|沙坑|沙浴/, "nature", [3, 3], false],
];
const kindOf = (name: string) => KINDS.find(([test]) => test.test(name)) ?? [null, "other", [2, 2], true] as const;

/** Things stand in the upper part of a place. The lowest rows and both sides stay free, so there is always a way through. */
function thingsOf(id: string, [x, y]: At, names: string[]): Thing[] {
  const wide = names.map((name) => kindOf(name)).filter(([, kind]) => kind !== "table" && kind !== "boat").reduce((sum, [, , [w]]) => sum + w + 1, -1);
  let next = x + Math.floor((PLACE - wide) / 2);
  return names.map((name, n) => {
    const [, kind, [w, h], solid] = kindOf(name);
    const at: At = kind === "table" ? [x + 5, y + 6] : kind === "boat" ? [x + 4, y + 9] : [next, y + 1];
    if (kind !== "table" && kind !== "boat") next += w + 1;
    const spots: At[] = kind === "table"
      ? [[at[0] - 1, at[1]], [at[0] + 2, at[1] + 1], [at[0], at[1] - 1], [at[0] + 1, at[1] + 2]]
      : Array.from({length: w}, (_, i) => [at[0] + i, solid ? at[1] + h : at[1] + h - 1]);
    return {id: `${id}/${n}`, kind, name, at, size: [w, h], solid, spots, ...(kind === "table" && {table: Number(name.replace(/\D/g, ""))})};
  });
}

export function gridOf(islands: Source[], open: (id: string) => boolean = () => true): Grid {
  let spare = 0;
  const lands = islands.map(({id, name, cells}): Land => {
    // An island without a spot of its own goes below the others.
    const [col, row] = WHERE[id] ?? [spare % COLUMNS, 3 + Math.floor(spare++ / COLUMNS)];
    const at: At = [col * ISLAND[0], row * ISLAND[1]];
    const places = cells.map((cell): Place => ({id: `${id}/${cell.id}`, name: cell.name, ground: cell.ground, at: [at[0] + SEA + cell.col * PLACE, at[1] + SEA + cell.row * PLACE], size: [PLACE, PLACE], exits: Object.values(cell.exits).map((to) => `${id}/${to}`)}));
    return {id, name, at, size: ISLAND, open: open(id), places, things: places.flatMap((place, n) => thingsOf(place.id, place.at, cells[n].things))};
  });
  return {size: [COLUMNS * ISLAND[0], Math.max(3, ...lands.map(({at}) => at[1] / ISLAND[1] + 1)) * ISLAND[1]], islands: lands};
}

/** Every further zone of an island is land of its own, south of the first: who stands together can really meet. There is room for ten rows of islands before it, so that new ones move nothing. */
/** The place whose edge is nearest to a point; the first of those that hold the point itself. */
export function nearest<T extends {at: At; size: At}>(places: T[], [x, y]: At): T | undefined {
  const away = ({at, size}: T) => Math.hypot(...([x, y] as const).map((to, axis) => Math.max(at[axis] - to, 0, to - at[axis] - size[axis])));
  return places.reduce<T | undefined>((best, one) => !best || away(one) < away(best) ? one : best, undefined);
}
export const zoneShift = (zone: number) => 10 * ISLAND[1] * (zone - 1);

const within = ([x, y]: At, {at, size}: {at: At; size: At}) => x >= at[0] && y >= at[1] && x < at[0] + size[0] && y < at[1] + size[1];

/** Where one can walk on an island, and the way from one tile to another. */
export class Ground {
  readonly land: Land;
  private readonly place = new Map<number, Place>();
  private readonly ways = new Map<string, At[]>();
  private readonly free = new Map<string, At[]>();
  constructor(land: Land) {
    this.land = land;
    for (const place of land.places) {
      const spots = land.things.flatMap((thing) => thing.spots.map(String));
      const free: At[] = [];
      for (let y = place.at[1]; y < place.at[1] + PLACE; y++) for (let x = place.at[0]; x < place.at[0] + PLACE; x++) {
        if (land.things.some((thing) => thing.solid && within([x, y], thing))) continue;
        this.place.set(this.key(x, y), place);
        if (!spots.includes(String([x, y]))) free.push([x, y]);
      }
      this.free.set(place.id, free);
    }
  }

  private key = (x: number, y: number) => (y - this.land.at[1]) * this.land.size[0] + x - this.land.at[0];
  placeAt = ([x, y]: At) => this.place.get(this.key(x, y)) ?? null;
  freeIn = (place: string): At[] => this.free.get(place) ?? [];

  /** The corners of a shortest way with few turns; null when there is none. */
  way(from: At, to: At): At[] | null {
    const name = `${from}>${to}`;
    const known = this.ways.get(name);
    if (known) return known;
    const [start, goal] = [this.key(...from), this.key(...to)];
    if (!this.place.has(start) || !this.place.has(goal)) return null;
    const wide = this.land.size[0];
    const before = new Map<number, number>([[start, 0]]);
    const queue = [start];
    for (let n = 0; n < queue.length && !before.has(goal); n++) {
      const at = queue[n], here = this.place.get(at)!, straight = before.get(at)!;
      // Going on as before is tried first, which makes for fewer turns.
      for (const step of [straight, 1, -1, wide, -wide]) {
        const next = at + step, there = this.place.get(next);
        if (!step || !there || before.has(next) || there !== here && !here.exits.includes(there.id)) continue;
        before.set(next, step);
        queue.push(next);
      }
    }
    if (!before.has(goal)) return null;
    const point = (at: number): At => [at % wide + this.land.at[0], Math.floor(at / wide) + this.land.at[1]];
    const path = [to];
    for (let at = goal, last = 0; at !== start;) {
      const step = before.get(at)!;
      if (last && step !== last) path.unshift(point(at));
      last = step;
      at -= step;
    }
    path.unshift(from);
    if (this.ways.size > 4000) this.ways.clear();
    this.ways.set(name, path);
    return path;
  }
}
