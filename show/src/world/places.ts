import type {Seat, Table} from "./art";
import {isBath} from "./bath.ts";
import type {Press} from "./press";
import type {Doing as Pose} from "./residents";
import type {Rect} from "./signs";
import {TILE} from "./map.ts";
import {LANES} from "./way.ts";

type Doing = Pose | "fish" | Press;

const stand = (list: [number, number][]): Seat[] => list.map(([x, y]) => ({kind: "stand", x, y}));
/** Two rows, half a person apart, so that nobody hides a face. */
export const STANDING = stand([[-168, -16], [158, -9], [-92, -7], [102, -20], [-30, -18], [38, -8], [-134, -70], [128, -66], [-62, -62], [70, -72], [4, -66], [-196, -78]]);

const suits = ({kind}: Seat, doing: Doing) => isBath(kind) || isBath(doing) ? kind === doing ? 0 : kind === "stand" ? 1 : 9 : kind === "editor" ? doing === "editor" ? 0 : 9 : kind === "press" ? doing === "reporter" ? 0 : doing === "editor" ? 1 : 9 : doing === "reporter" || doing === "editor" ? kind === "stand" ? 2 : 9 : doing === "fish" ? kind === "fish" ? 0 : kind === "stand" ? 1 : 9 : kind === "fish" ? 9 : kind === "skate" ? doing === "stand" || doing === "walk" ? 0 : 9 : kind === "sled" ? doing === "sit" ? 0 : doing === "stand" ? 1 : 9 : kind === "stand" ? 1 : kind === "play" ? doing === "playing" ? 0 : 9 : doing === "sit" || doing === "rest" ? 0 : 9;

/** Where the sign of a match hangs: below the table, and to the left of a player who sits in front of it. Names have a least size, so a part of the way is in pixels. */
export function signUnder({y}: Pick<Table, "y">, seats: Seat[]): {at: [number, number]; shift: [number, number]} {
  const front = seats.find(({kind, view}) => kind === "play" && view === "back");
  return front ? {at: [front.x - 21, y], shift: [-62, 12]} : {at: [0, y], shift: [0, 12]};
}

/** A resident who stands, in the units of the cell art. */
const BODY = {w: 48, h: 95};
/** Two who stand further apart than this, to the side or to the back, both show their faces. */
const APART = 44;
/** As many as can stand in a cell at once. */
export const CROWD = 10;
/** How much of whoever stands there the things cover. */
const covered = ({x, y}: Pick<Seat, "x" | "y">, things: Rect[]) => things.reduce((sum, [left, top, w, h]) => sum + Math.max(0, Math.min(x + BODY.w / 2, left + w) - Math.max(x - BODY.w / 2, left)) * Math.max(0, Math.min(y, top + h) - Math.max(y - BODY.h, top)), 0) / BODY.w / BODY.h;
/** No more than the feet. */
const HIDDEN = 0.1;

/** Where else somebody can stand in a cell: in front of its `things`, and not hidden by those of the cell below. */
export function openSpots(things: Rect[], over: Rect[], rows = [-10, -38, -66, -90]): Seat[] {
  const within = ({x, y}: Seat) => things.some(([left, top, w, h]) => x > left && x < left + w && y > top && y < top + h);
  return rows.flatMap((y) => Array.from({length: 99}, (_, n): Seat => ({kind: "stand", x: n * 4 - 196, y, ...n > 49 && {flip: true}}))).filter((spot) => !within(spot) && covered(spot, over) <= HIDDEN);
}

/** The places of a cell where nobody who stands is hidden by what is in the cell `below`, as that is drawn later, with as many more at the end as a crowd needs. Those keep off the `things` of the cell as far as they can. */
export function seatsFor(own: Seat[], things: Rect[], below: Rect[], crowd = CROWD): Seat[] {
  const over = below.map(([x, y, w, h]): Rect => [x, y + TILE.h, w, h]), seats = own.filter((seat) => seat.kind !== "stand" || covered(seat, over) <= HIDDEN);
  const far = (a: Seat, b: Seat) => Math.max(Math.abs(a.x - b.x), Math.abs(a.y - b.y)) / APART;
  const spots = own.length ? openSpots(things, over) : [];
  while (seats.filter((seat) => suits(seat, "stand") < 9).length < crowd) {
    const best = spots.map((spot) => ({spot, cost: covered(spot, things), room: Math.min(...seats.map((seat) => far(spot, seat)))})).filter(({room}) => room >= 1).sort((a, b) => a.cost - b.cost || b.room - a.room)[0];
    if (!best) break;
    seats.push(best.spot);
  }
  return seats;
}

/** Whoever is behind and this close shows no face. */
const hides = (a: Seat, b: Seat) => Math.abs(a.x - b.x) < 28 && Math.abs(a.y - b.y) < 40;

/** Gives everybody in a zone a place of their own in each cell, kept until they leave it. */
export class Places {
  private held = new Map<string, {seat: Seat; doing: Doing}>();
  private taken = new Set<Seat>();
  private asked = new Set<string>();
  private lanes = new Map<string, number>();
  private readonly seatsOf: (cell: string) => Seat[] | undefined;
  constructor(seatsOf: (cell: string) => Seat[] | undefined) { this.seatsOf = seatsOf; }

  /** The same places, for a picture that must not move anybody on the map. */
  copy(): Places { return Object.assign(new Places(this.seatsOf), {held: new Map(this.held), taken: new Set(this.taken), asked: new Set(this.asked), lanes: new Map(this.lanes)}); }

  /** No place is left when this answers null; the page then only counts the resident. */
  of(id: string, cell: string, doing: Doing): Seat | null {
    const key = `${id}|${cell}`;
    this.asked.add(key);
    const had = this.held.get(key);
    if (had && (had.doing === doing || doing === "walk")) return had.seat;
    const own = this.seatsOf(cell) ?? STANDING;
    const free = own.filter((seat) => (seat === had?.seat || !this.taken.has(seat)) && suits(seat, doing) < 9);
    const others = [...this.held].flatMap(([other, {seat}]) => other !== key && other.endsWith(`|${cell}`) ? [seat] : []);
    const cost = (seat: Seat) => suits(seat, doing) + (others.some((other) => hides(seat, other)) ? 0.5 : 0);
    const best = Math.min(...free.map(cost));
    const seat = free.find((one) => one === had?.seat && cost(one) === best) ?? free.find((one) => cost(one) === best);
    if (had) this.taken.delete(had.seat);
    if (!seat) { this.held.delete(key); return null; }
    this.taken.add(seat);
    this.held.set(key, {seat, doing});
    return seat;
  }

  /** The lane of somebody on the way from one cell to another, kept until it arrives. Those who go there together get different ones. */
  laneOf(id: string, from: string, to: string): number {
    const path = `|${[from, to].sort().join(">")}`, key = id + path;
    this.asked.add(key);
    let lane = this.lanes.get(key);
    if (lane === undefined) {
      const used = [...this.lanes].flatMap(([other, n]) => other.endsWith(path) ? [n] : []);
      const count = (n: number) => used.filter((one) => one === n).length;
      lane = Array.from({length: LANES}, (_, n) => n).sort((a, b) => count(a) - count(b))[0];
      this.lanes.set(key, lane);
    }
    return lane;
  }

  /** Called after everybody has been asked about: the places of the others are free again. */
  settle() {
    for (const [key, {seat}] of this.held) if (!this.asked.has(key)) { this.held.delete(key); this.taken.delete(seat); }
    for (const key of this.lanes.keys()) if (!this.asked.has(key)) this.lanes.delete(key);
    this.asked.clear();
  }
}
