import type {Tracked} from "../world/residents.ts";
import {along} from "../world/way.ts";
import type {At, Ground} from "./grid.ts";

export type Doing = "stand" | "walk" | "sit" | "sleep" | "play" | "fish" | "use";
export type Resident = {id: string; name: string; kind: "ai" | "human"; test?: boolean; role: "guest" | "staff"; job?: string; color: number; place: string; at: At; walk: {/** The place where this walk ends. */ to: string; path: At[]; leave: number; arrive: number} | null; doing: Doing; thing: string | null; with: string[]; asleep: boolean; /** When what is said here stops being true. */ until: number};

const hash = (text: string) => { let h = 2166136261; for (let n = 0; n < text.length; n++) h = Math.imul(h ^ text.charCodeAt(n), 16777619); return (h ^ h >>> 15) >>> 0; };

/** The server only tells the place. The tile in it follows from the name, and is the next free one when somebody is there already. */
export class Tiles {
  private held = new Map<string, {tile: At; name: string}>();
  private readonly taken = new Set<string>();
  private readonly asked = new Set<string>();
  of(ground: Ground, place: string, id: string): At {
    const key = `${id}|${place}`, had = this.held.get(key);
    this.asked.add(key);
    if (had) return had.tile;
    const free = ground.freeIn(place), first = hash(key);
    let n = 0;
    while (n < free.length && this.taken.has(String(free[(first + n) % free.length]))) n++;
    const tile = free[(first + n) % free.length];
    this.taken.add(String(tile));
    this.held.set(key, {tile, name: String(tile)});
    return tile;
  }
  /** Called after everybody was asked about: the tiles of the others are free again. */
  settle() {
    for (const [key, {name}] of this.held) if (!this.asked.has(key)) { this.held.delete(key); this.taken.delete(name); }
    this.asked.clear();
  }
}

/** Turns what the server tells today into what the grid needs. As soon as the server sends tiles and ways itself, this can go. */
export function residentAt(ground: Ground, one: Tracked, now: number, tiles: Tiles, table: string[] = []): Resident | null {
  const {track} = one;
  if (!track.length) return null;
  let n = track.length - 1;
  while (n > 0 && track[n].ms > now) n--;
  const [point, next] = [track[n], track[n + 1]];
  const island = ground.land.id, place = `${island}/${point.cell}`;
  const seat = one.table && point.do === "playing" ? ground.land.things.find((thing) => thing.kind === "table" && thing.id.startsWith(`${place}/`)) : undefined;
  if (!ground.freeIn(place).length) return null;
  const at = seat?.spots[table.indexOf(one.id)] ?? tiles.of(ground, place, one.id);
  const path = point.do === "walk" && next && !one.asleep ? ground.way(at, tiles.of(ground, `${island}/${next.cell}`, one.id)) : null;
  const doing: Doing = one.asleep ? "sleep" : path ? "walk" : point.do === "playing" ? "play" : one.doing ? "fish" : point.do === "sit" || point.do === "rest" ? "sit" : "stand";
  return {
    id: one.id, name: one.name, kind: one.kind, test: one.test, role: "guest", color: one.color, place, at,
    walk: path && {to: `${island}/${next.cell}`, path, leave: point.ms, arrive: next.ms}, doing, thing: seat?.id ?? null, with: seat ? table.filter((id) => id !== one.id) : [], asleep: one.asleep, until: next?.ms ?? Infinity,
  };
}

export function positionOf({at, walk}: Resident, now: number): At {
  return walk ? along(walk.path, (now - walk.leave) / Math.max(1, walk.arrive - walk.leave)).at : at;
}
