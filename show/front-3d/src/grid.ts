// THE DATA CONTRACT AND ITS ADAPTER. The park is one world-wide grid of whole tiles, 256 x 156, x to the east, y to the south.
// This is the only file that knows how tiles become places in the 3D world. When the contract of the server is final,
// only this file and the feed behind `Feed` have to change.
import {CELLS, ISLES, PIERS} from './layout';
import {HIDDEN, NEW} from './islands';
import type {Cell, Spot} from './layout';

export type Tile = [number, number];
export type Walk = {/** The tiles where it turns; the last one is where it stands afterwards. */ path: Tile[]; leave: number; arrive: number};
export type Doing = 'stand' | 'walk' | 'sit' | 'sleep' | 'play' | 'fish' | 'use';
export type Resident = {id: string; name: string; kind: 'ai' | 'human'; role: 'guest' | 'staff'; in: string; place: string; at: Tile; walk: Walk | null; doing: Doing; /** What it uses, waits for or looks at. */ thing: string | null; with: string[]; asleep: boolean; /** Set while it is aboard a boat: its seat in the 3D world. */ ride?: {x: number; y: number; z: number; yaw: number; /** Still on the pier, where it can go round others. */ afoot?: boolean}};
export type Thing = {id: string; kind: 'table' | 'stall' | 'seat' | 'building' | 'boat' | 'nature' | 'sign' | 'other'; name: string; at: Tile; size: Tile; solid: boolean; spots: Tile[]};
// The three below are not in the first version of the contract; the prototype needs them.
/** A boat that lies at a pier (walk is null) or is on its way to one. */
export type Boat = {id: string; at: Tile; walk: Walk | null; from: string; to: string | null; /** Which of the two places at the pier. */ side: 0 | 1; aboard: string[]; /** Where it is in the 3D world. */ where?: {x: number; z: number; yaw: number}};
export type Match = {table: string; players: [string, string] | null; /** 64 characters: b, w or a dot. */ board: string; turn: 'b' | 'w' | null; last: number | null; moves: number; result: string | null};
export type Line = {id: string; by: string; text: string; at: number};
export type Snapshot = {now: number; residents: Resident[]; boats: Boat[]; matches: Match[]; speech: Line[]};
export interface Feed { things: Thing[]; /** The park at this moment. */ at(now: number): Snapshot }

export const PLACE = 12, MARGIN = 8;
/** Where each island begins, as in WHERE of the park's own grid.ts: four columns of 64 tiles, rows of 52. */
export const ORIGIN: Record<string, Tile> = {lighthouse: [0, 0], snow: [64, 0], onsen: [128, 0], football: [192, 0], reversi: [0, 52], gate: [64, 52], hearts: [128, 52], ninetynine: [192, 52], market: [0, 104], bluff: [64, 104], armies: [128, 104]};
/** Columns and rows of the places, as in world.json. */
const MAP: Record<string, string> = {
  gate: 'breeze arch belltower police|wall plaza juice jail|- pier luggage cliff', snow: 'pines bigtree cabin -|snowmen rink cocoa sledhill|pier igloo wishbell -',
  reversi: 'garden castlegate cloister -|signup lawntable gardentable snacks|pier seatable beach -', hearts: 'balloon tentdoor backstage -|signup hearttable spadetable snacks|pier moontable picnic -',
  lighthouse: '- base top -|pier shells meadow observatory|tidepool campfire hammock farbench', market: 'lanterns noodles games -|stage square snacks fortune|pier mystery seawall -',
  bluff: 'facade scaffold statue -|signup masktable truthtable snacks|pier drytable confess -',
  ninetynine: 'dicelamp bignumber steps -|signup reversetable cliffedge snacks|pier domino calmbench -',
};
for (const q of NEW) { ORIGIN[q.isle.id] = q.origin; MAP[q.isle.id] = q.map; }
for (const id of HIDDEN) delete MAP[id];
const corner = new Map<string, Tile>(), cells = new Map<string, Cell>();
for (const c of CELLS) cells.set(`${ISLES[c.isle].id}/${c.id}`, c);
for (const [island, rows] of Object.entries(MAP)) rows.split('|').forEach((row, y) => row.split(' ').forEach((id, x) => id !== '-' && corner.set(`${island}/${id}`, [ORIGIN[island][0] + MARGIN + x * PLACE, ORIGIN[island][1] + MARGIN + y * PLACE])));
export const cellOf = (place: string) => cells.get(place);
export const placeAt = ([x, y]: Tile): string | null => { for (const [place, [a, b]] of corner) if (x >= a && x < a + PLACE && y >= b && y < b + PLACE) return place; return null; };
export const middleOf = (place: string): Tile => { const [x, y] = corner.get(place)!; return [x + 6, y + 6]; };

const key = ([x, y]: Tile) => y * 256 + x, spots = new Map<number, Spot>(), tiles = new Map<Spot, Tile>();
/** One tile of a place without a seat of its own covers this much of the 3D world. */
const STEP = 1.7;
for (const [place, [a, b]] of corner) { const c = cells.get(place)!; for (const s of c.spots) { const x0 = Math.min(11, Math.max(0, Math.round(5.5 + (s.x - c.x) / 3))), y0 = Math.min(11, Math.max(0, Math.round(5.5 + (s.z - c.z) / 3))); let best: Tile = [a, b], far = 1e9; for (let y = 0; y < PLACE; y++) for (let x = 0; x < PLACE; x++) { const d = Math.hypot(x - x0, y - y0); if (d < far && !spots.has(key([a + x, b + y]))) { far = d; best = [a + x, b + y]; } } spots.set(key(best), s); tiles.set(s, best); } }
export const tileOf = (s: Spot) => tiles.get(s)!;
export const spotAt = (t: Tile) => spots.get(key(t)) ?? null;
/** On a pier: the first eight rows are the stem, where one waits at the sides and leaves the middle free, and the last four its wide head. */
const HEAD = 8;
export const inTheWay = (t: Tile): boolean => { const place = placeAt(t); if (!place?.endsWith('/pier')) return false; const [a, b] = corner.get(place)!, x = t[0] - a; return t[1] - b < HEAD && x > 3 && x < 8; };
const onPier = (c: Cell, x: number, y: number): [number, number] | null => { const p = PIERS.find((q) => q.isle === c.isle); if (!p) return null; return y < HEAD ? [p.x + (x < 4 ? -2.6 : x > 7 ? 2.6 : (x - 6) * 0.8), c.z + (y - 5.5) * STEP] : [p.x + (x - 5.5) * 2.2, p.z1 - 2.6 + (y - HEAD) * 1.5]; };
/** The 3D place of a tile: the seat that belongs to it, or a point near the middle of its place, moved to where one can stand. */
export const pointOf = (t: Tile, snap: (x: number, z: number) => [number, number]): [number, number] => {
  const s = spotAt(t); if (s) return [s.x, s.z];
  const place = placeAt(t), c = place && cells.get(place); if (!c) return [0, 31];
  const [a, b] = corner.get(place)!, wet = place.endsWith('/pier') ? onPier(c, t[0] - a, t[1] - b) : null; if (wet) return snap(...wet); return snap(c.x + (t[0] - a - 5.5) * STEP, c.z + (t[1] - b - 5.5) * STEP);
};
export const nameOf = (place: string) => { const [island, id] = place.split('/'), c = cells.get(place), q = ISLES.find((one) => one.id === island); return id && c ? `${q?.name}・${c.name}` : q?.name ?? ''; };
/** The place that an address such as /#island=hearts&cell=snacks leads to; null if it names no island of this page. */
export const placeIn = (hash: string): {island: string; cell: string | null} | null => { const q = new URLSearchParams(hash.replace(/^#/, '')), island = q.get('island'), cell = q.get('cell'); return island && ISLES.some((one) => one.id === island) ? {island, cell: cell && cellOf(`${island}/${cell}`) ? cell : null} : null; };
