import type {Camera} from "./camera.ts";
import {TILE, mapRect} from "./map.ts";
import type {At, Cell, Island, Panorama, Site} from "./map.ts";

/** Where the islands lie: next to each other as on the grid world, and in two columns on a tall screen. Rows and columns without an open island take no room. */
const WIDE = [["lighthouse", "snow", "onsen", "football"], ["reversi", "gate", "hearts", "ninetynine"], ["market", "armies"]];
const TALL = [["snow", "lighthouse"], ["reversi", "gate"], ["hearts", "ninetynine"], ["market"], ["onsen", "football"], ["armies"]];
/** Water between two islands. */
const GAP = 260;

/** The whole park, drawn from the same art as its islands: one unit of the park is one unit of the art. */
export function archipelago(islands: (Pick<Island, "id"> & {cells: Pick<Cell, "col" | "row">[]; closed?: boolean})[], shape: number): Panorama {
  const wide = shape >= 1, rows = (wide ? WIDE : TALL).map((row) => [...row]);
  const open = islands.filter(({closed}) => !closed);
  // An island that has no place here yet goes below the others.
  const known = new Set(rows.flat());
  for (const {id} of open) if (!known.has(id)) { const last = rows[rows.length - 1]; if (last.length < rows[0].length) last.push(id); else rows.push([id]); }
  const used = rows.map((row) => row.map((id) => open.some((one) => one.id === id) ? id : null)).filter((row) => row.some(Boolean));
  const columns = rows[0].map((_, col) => col).filter((col) => used.some((row) => row[col]));
  const most = (of: (cell: Pick<Cell, "col" | "row">) => number) => Math.max(1, ...open.flatMap(({cells}) => cells.map((cell) => of(cell) + 1)));
  const [w, h] = [most(({col}) => col) * TILE.w + 130 + GAP, most(({row}) => row) * TILE.h + 230 + GAP];
  const s = 1 / 0.42;
  const sites = open.map(({id, cells}): Site => {
    const row = used.findIndex((one) => one.includes(id)), col = columns.indexOf(used[row].indexOf(id));
    const cols = Math.max(1, ...cells.map((cell) => cell.col + 1)), lines = Math.max(1, ...cells.map((cell) => cell.row + 1));
    const box = {w: cols * TILE.w + 130, h: lines * TILE.h + 230, x: 0, y: 0};
    [box.x, box.y] = [(col + 0.5) * w - box.w / 2, (row + 0.5) * h - box.h / 2];
    const x = box.x + box.w / 2;
    return {id, x, y: box.y + box.h - 80 - 70 * s, s, cols, rows: lines, open: true, box, sign: [x, box.y + box.h - 30], pictured: true};
  });
  return {w: columns.length * w, h: used.length * h, wide, sites};
}

/** The open island nearest to a point of the park. In the water halfway it stays with `here`, so that it does not go back and forth. */
export function siteAt(sites: Site[], [x, y]: At, here?: string): Site | undefined {
  const distance = (site: Site) => { const r = mapRect(site); return Math.hypot(Math.max(r.x - x, 0, x - r.x - r.w), Math.max(r.y - y, 0, y - r.y - r.h)) - (site.id === here ? GAP / 10 : 0); };
  return sites.filter(({open, pictured}) => open && pictured).sort((a, b) => distance(a) - distance(b))[0];
}

/** What an island is known for, to be seen on a screen that does not show all of it. */
const SIGHTS: Record<string, string> = {gate: "arch", football: "pitch"};
export function sightOf<C extends Pick<Cell, "id" | "things">>(island: string, cells: C[]): C | undefined {
  return cells.find(({id}) => id === SIGHTS[island]) ?? cells.find(({things}) => things.includes("比賽桌 1"));
}

/** The camera after an island opened or closed, which moves the others: over the same island as before, or null where it has to find a new place. */
export function carried(camera: Camera, before: Panorama, after: Panorama, island?: string): Camera | null {
  const placed = ({w, h, sites}: Panorama) => JSON.stringify([w, h, sites.map(({id, x, y}) => [id, x, y])]);
  if (placed(before) === placed(after)) return camera;
  const [was, is] = [before, after].map(({sites}) => sites.find(({id}) => id === island));
  return was && is ? {...camera, x: camera.x + is.x - was.x, y: camera.y + is.y - was.y} : null;
}
