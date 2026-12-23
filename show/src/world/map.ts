import {TALL, WIDE} from "./picture.ts";

export type At = [number, number];
export type Sky = "day" | "dusk" | "night";
export type Cell = {id: string; name: string; col: number; row: number; ground: string; things: string[]; visitors: boolean; exits: Record<string, string>; text: Record<Sky, string>};
export type Island = {id: string; name: string; status: string; intro: string; cells: Cell[]};
export type Rumour = {id: string; name: string; seen_from_afar: string};
export type Rect = {x: number; y: number; w: number; h: number};
/** Where an island is in the panorama, by the middle of its waterline, and the scale at which its map is as wide as its shore. */
export type Site = {id: string; x: number; y: number; s: number; cols: number; rows: number; open: boolean; box: Rect; /** The upper middle of its name. */ sign: At; /** The picture of the park shows it. Others have no name there and are reached from the list of islands. */ pictured: boolean};
export type Panorama = {w: number; h: number; wide: boolean; sites: Site[]};

/** The size the cell art is drawn for. */
export const TILE = {w: 425, h: 235};
const MAP = 0.42;

/** Islands are where the picture has them; those it does not know get a spare place, so a new one needs nothing but its data. */
export function panorama(islands: (Pick<Island, "id"> & {cells?: Cell[]; closed?: boolean})[], rumours: Pick<Rumour, "id">[], shape: number): Panorama {
  const wide = shape >= 1;
  const {w, h, places, spare} = wide ? WIDE : TALL;
  let extra = 0;
  const sites = [...islands.map((one) => ({...one, open: !one.closed})), ...rumours.map((one) => ({...one, open: false, cells: undefined}))].map(({id, cells = [], open}): Site => {
    const known = places.find((place) => place.id === id);
    const n = known ? 0 : extra++;
    const [px, py, size] = known ? [known.x, known.y, known.shore] : spare[n] ?? [0.08 + 0.84 * (n * 0.618 % 1), 0.36 + (n % 3) * 0.012, 0.05];
    const [x, y, shore] = [px * w, py * h, size * w];
    const cols = Math.max(1, ...cells.map(({col}) => col + 1)), rows = Math.max(1, ...cells.map(({row}) => row + 1));
    const box = known ? {x: known.box[0] * w, y: known.box[1] * h, w: known.box[2] * w, h: known.box[3] * h} : {x: x - shore / 2, y: y - shore * 0.55, w: shore, h: shore * 0.62};
    return {id, x, y, s: shore / ((cols * TILE.w + 130) * MAP), cols, rows, open, box, sign: known?.sign ? [known.sign[0] * w, known.sign[1] * h] : [x, Math.min(h * 0.95, box.y + box.h + 4)], pictured: Boolean(known)};
  });
  return {w, h, wide, sites};
}

/** Park units for one unit of the cell art. */
export const unitOf = (site: Site) => site.s * MAP;
/** The middle of the lower edge of the map, where its ground picture is aligned. */
export const footOf = (site: Site): At => [site.x, site.y + 70 * site.s];

export function cellRect(site: Site, {col, row}: Pick<Cell, "col" | "row">): Rect {
  const u = unitOf(site);
  const [x, y] = footOf(site);
  return {x: x + (col - site.cols / 2) * TILE.w * u, y: y + (row - site.rows) * TILE.h * u, w: TILE.w * u, h: TILE.h * u};
}

export function mapRect(site: Site): Rect {
  const u = unitOf(site);
  const [x, y] = footOf(site);
  const [w, h] = [(site.cols * TILE.w + 130) * u, (site.rows * TILE.h + 230) * u];
  return {x: x - w / 2, y: y - h + 80 * u, w, h};
}

/** From the art of a cell, which counts from the middle of its lower edge, to the park. */
export function pointIn(site: Site, cell: Pick<Cell, "col" | "row">, x: number, y: number): At {
  const r = cellRect(site, cell);
  return [r.x + r.w / 2 + x * unitOf(site), r.y + r.h + y * unitOf(site)];
}
