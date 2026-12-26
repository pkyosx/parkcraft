import {toScreen} from "./camera";
import {HALL, SAYS, lettering, placeOf} from "./exam";
import {TILE, pointIn} from "./map";
import type {Cell, Site} from "./map";
import type {Body, Scene} from "./paint";
import {put} from "./park";
import type {Box} from "./room";
import type {Shared} from "../holiday/meet";

type Cells = Map<string, Cell>;
/** How high the board is, and how far a desk reaches up and down from the middle of its seat. */
const BOARD = 54, DESK = 24;
const hallOf = ({people, exams}: Scene, site: Site, cells: Cells) => people && exams?.island === site.id ? cells.get(exams.cell) : undefined;

/** Those at the exam, to be drawn like residents, and what to tell about them. */
export function examinees(scene: Scene, site: Site, cells: Cells): {list: Body[]; told: Shared[]} {
  const hall = hallOf(scene, site, cells), list: Body[] = [], told: Shared[] = [];
  if (!hall) return {list, told};
  for (const player of scene.exams!.players) {
    const {one: {id, state}, act: {phase}} = player, {at, left, gone} = placeOf(player, hall, cells.get("pier") ?? hall);
    const [x, y] = pointIn(site, {col: 0, row: 0}, at[0] - TILE.w / 2, at[1] - TILE.h);
    const posture = phase === "writes" ? "write" : phase === "told" ? state === "passed" ? "cheer" : "stand" : "walk";
    const frame = scene.still ? 0 : Math.floor(scene.time * 2.5 + id.charCodeAt(id.length - 1)) % 2;
    list.push({one: scene.people!.get(id)!, x, y, cell: hall.id, row: hall.row, posture, plays: false, left, gone, beside: 0, ...phase === "writes" && {act: {posture, frame, left, turn: 0, up: 0, squash: 0, hat: false, blanket: false}}});
    if (phase === "told" && state !== "sitting") told.push({row: hall.row, x, y, id: `exam ${id} ${state}`, shown: 1, text: SAYS[state]});
  }
  return {list, told};
}

/** The desks, a second time, so that they are before those who sit at them. Whoever walks past a row is before that row. */
export function desks(c: CanvasRenderingContext2D, scene: Scene, ratio: number, site: Site, cells: Cells, unit: number): {y: number; draw: () => void}[] {
  const hall = hallOf(scene, site, cells);
  if (!hall) return [];
  const {camera, view} = scene, scale = unit * camera.k, [x, y] = toScreen(camera, view, pointIn(site, hall, 0, 0));
  return [...new Set(HALL.seats.map((seat) => seat.y))].map((row) => ({y: pointIn(site, hall, 0, row)[1] + 0.01, draw: () => {
    c.save(); c.beginPath(); c.rect(x - TILE.w / 2 * scale, y + (row - DESK) * scale, TILE.w * scale, 2 * DESK * scale); c.clip();
    put(c, scene, ratio, `${site.id}/${hall.id}-front`, pointIn(site, hall, 0, 0), unit, [-225, -370, 450]);
    c.restore();
  }}));
}

/** Writes on the board as soon as it is large enough to be read. Answers what no name may cover. */
export function wall(c: CanvasRenderingContext2D, scene: Scene, site: Site, cells: Cells, unit: number): Box[] {
  const hall = hallOf(scene, site, cells);
  if (!hall) return [];
  const {camera, view, overview} = scene, scale = unit * camera.k, size = Math.max(10, 10.5 * scale), wide = HALL.wall.w * scale, high = BOARD * scale;
  c.font = `700 ${size}px "Octo Sans", sans-serif`;
  const measure = (text: string) => c.measureText(text).width, rows = lettering(scene.exams!, wide - size * 0.6, measure), step = Math.min(size * 1.4, high / rows.length);
  if (!rows.length || step < size || rows.some((row) => measure(row) > wide)) return [];
  const [x, y] = toScreen(camera, view, pointIn(site, hall, HALL.wall.x, HALL.wall.y));
  c.fillStyle = overview.sky === "night" ? "#fff4dc" : "#3a2350"; c.textAlign = "center"; c.textBaseline = "middle";
  rows.forEach((row, n) => c.fillText(row, x, y - high / 2 + (n - (rows.length - 1) / 2) * step));
  return [{x: x - wide / 2, y: y - high, w: wide, h: high, weight: 8}];
}
