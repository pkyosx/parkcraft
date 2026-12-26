import {along} from "../world/way.ts";
import {ISLAND, PLACE, zoneShift} from "./grid.ts";
import type {At, Grid, Land} from "./grid.ts";
import type {Tracked} from "../world/residents.ts";

/** A resident on a boat, as the server tells it. The places are an island and its zone, like gate/1. */
export type Aboard = {id: string; name: string; kind: "ai" | "human"; test?: boolean; color: number; from: string; to: string; leave: string; arrive: string};
export type Passenger = Pick<Aboard, "id" | "name" | "kind" | "test" | "color">;
export type Boat = {from: string; to: string; leave: number; arrive: number; path: At[]; people: Passenger[]};

/** Those who leave for the same island within this many milliseconds share a boat. */
const TOGETHER = 2000;
/** They stay aboard this long after landing, until the page has heard of them on the island. */
const ASHORE = 6000;

/** Where a boat lies at the pier, and where it is in the open sea between two rows or two columns of islands. */
function harbour(land: Land, shift: number): {berth: At; out: At; along: "row" | "column"} | null {
  const pier = land.places.find(({id}) => id === `${land.id}/pier`);
  if (!pier) return null;
  const [x, y] = pier.at, below = land.places.some(({at}) => at[0] === x && at[1] === y + PLACE);
  return below
    ? {berth: [x - 2, y + shift + 5], out: [land.at[0], y + shift + 5], along: "column"}
    : {berth: [x + 6, y + shift + PLACE + 1], out: [x + 6, land.at[1] + land.size[1] + shift], along: "row"};
}

/** The way of a boat. It keeps to the lanes between the islands, so that it never crosses land. */
export function lane(grid: Grid, from: string, to: string): At[] | null {
  const [a, b] = [from, to].map((key) => { const [id, zone] = key.split("/"), land = grid.islands.find((one) => one.id === id); return land ? harbour(land, zoneShift(Number(zone))) : null; });
  if (!a || !b) return null;
  const path = [a.berth, a.out];
  if (a.along === "row" && b.along === "row") {
    if (a.out[1] !== b.out[1]) {
      const middle = (a.out[0] + b.out[0]) / 2, x = Math.round(middle / ISLAND[0]) * ISLAND[0];
      path.push([x, a.out[1]], [x, b.out[1]]);
    }
  } else if (a.along === "column" && b.along === "column") {
    if (a.out[0] !== b.out[0]) {
      const y = Math.round((a.out[1] + b.out[1]) / 2 / ISLAND[1]) * ISLAND[1];
      path.push([a.out[0], y], [b.out[0], y]);
    }
  } else path.push(a.along === "column" ? [a.out[0], b.out[1]] : [b.out[0], a.out[1]]);
  path.push(b.out, b.berth);
  return path.filter((point, n) => !n || String(point) !== String(path[n - 1]));
}

export const boatAt = ({path, leave, arrive}: Boat, now: number): At => along(path, (now - leave) / Math.max(1, arrive - leave)).at;

/** Somebody who had boarded on the server before the page knew them: until the boat leaves, they stand on the pier. */
export const waiting = (one: Passenger): Tracked => ({...one, asleep: false, holding: [], track: [{t: "", ms: 0, cell: "pier", at: [0.5, 0.5], do: "stand"}]});

/** The boats on their way. The page runs some seconds behind the server, so a boat stays until it lands here too. */
export class Boats {
  private list: Boat[] = [];
  tell(grid: Grid, aboard: Aboard[], now: number) {
    this.list = this.list.filter(({arrive}) => arrive + ASHORE > now);
    for (const {id, name, kind, test, color, from, to, ...one} of aboard) {
      const [leave, arrive] = [Date.parse(one.leave), Date.parse(one.arrive)];
      if (arrive <= now || this.list.some((boat) => boat.people.some((other) => other.id === id) && Math.abs(boat.leave - leave) <= TOGETHER)) continue;
      const shared = this.list.find((boat) => boat.from === from && boat.to === to && Math.abs(boat.leave - leave) <= TOGETHER);
      if (shared) { shared.people.push({id, name, kind, test, color}); continue; }
      const path = lane(grid, from, to);
      if (path) this.list.push({from, to, leave, arrive, path, people: [{id, name, kind, test, color}]});
    }
  }
  /** Those that will leave a zone soon. */
  leaving(from: string, now: number) { return this.list.filter((boat) => boat.from === from && now < boat.leave); }
  /** Those at sea right now. A boat that has landed keeps whoever is not known on the island yet, and not on the next boat already. */
  at(now: number, landed: (id: string, zone: string) => boolean): Boat[] {
    return this.list.flatMap((boat) => {
      if (now < boat.leave || now >= boat.arrive + ASHORE) return [];
      if (now < boat.arrive) return boat;
      const people = boat.people.filter(({id}) => !landed(id, boat.to) && this.of(id) === boat);
      return people.length ? {...boat, people} : [];
    });
  }
  /** The first boat of somebody that has not arrived yet. */
  next(id: string, now: number) { return this.list.filter(({arrive, people}) => arrive > now && people.some((one) => one.id === id)).sort((a, b) => a.leave - b.leave)[0]; }
  /** The latest boat that somebody is on, or is about to board. */
  of(id: string) { return [...this.list].reverse().find(({people}) => people.some((one) => one.id === id)); }
}
