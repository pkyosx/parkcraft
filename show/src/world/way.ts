import {TILE} from "./map.ts";
import type {At} from "./map.ts";

type Spot = {id?: string; col: number; row: number; x: number; y: number};
/** Between the feet of one row and the things of the next, and beside the things of a cell. */
const LANE = 3;
const SIDE = 206;
/** How far apart those are who go up or down beside a cell at the same time. */
const ASIDE = 23;
export const LANES = 3;
/** A pier is a jetty over water: its lane runs on the boards. */
const JETTY = {lane: -70, side: -178};
/** The sign of the ferry rises from the pier over the lower edge of this square. */
const SQUARE = {id: "snowmen", lane: -38};
const EDGE = TILE.w / 2;
const at = ({col, row}: {col: number; row: number}, x: number, y: number): At => [(col + 0.5) * TILE.w + x, (row + 1) * TILE.h + y];
const laneOf = ({id}: Spot) => id === "pier" ? JETTY.lane : id === SQUARE.id ? SQUARE.lane : LANE;

/** From one place to another without crossing a table: down to the lane, along it, and up again. `lane` is one of LANES beside the cell. */
export function way(from: Spot, to: Spot, lane = 0): At[] {
  const beside = SIDE - lane * ASIDE;
  const points = [at(from, from.x, from.y), at(from, from.x, laneOf(from))];
  if (from.row !== to.row) {
    const jetty = from.id === "pier" || to.id === "pier";
    const side = from.col !== to.col ? (to.col > from.col ? beside : -beside) : jetty ? JETTY.side : from.x + to.x < 0 ? -beside : beside;
    points.push(at(from, side, laneOf(from)), at({col: from.col, row: to.row}, side, laneOf(to)));
  } else if (laneOf(from) !== laneOf(to)) {
    // The gangway leads straight on to the shore; only there the lane changes.
    const edge = to.col > from.col ? EDGE : -EDGE;
    points.push(at(from, edge, laneOf(from)), at(from, edge, laneOf(to)));
  }
  points.push(at(to, to.x, laneOf(to)), at(to, to.x, to.y));
  return points;
}

export function along(points: At[], share: number): {at: At; left: boolean; gone: number} {
  const parts = points.slice(1).map(([x, y], n) => Math.hypot(x - points[n][0], y - points[n][1]));
  const gone = parts.reduce((sum, part) => sum + part, 0) * Math.min(1, Math.max(0, share));
  let rest = gone;
  let n = 0;
  while (n < parts.length - 1 && rest > parts[n]) rest -= parts[n++];
  const p = parts[n] ? rest / parts[n] : 0;
  const [[ax, ay], [bx, by]] = [points[n], points[n + 1]];
  const heading = bx - ax || points[points.length - 1][0] - ax;
  return {at: [ax + (bx - ax) * p, ay + (by - ay) * p], left: heading < 0, gone};
}
