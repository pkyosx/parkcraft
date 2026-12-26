import type {Line} from "../world/residents.ts";
import {PLACE, zoneShift} from "./grid.ts";
import type {At, Grid, Kind, Land, Thing} from "./grid.ts";
import {positionOf} from "./now.ts";
import {boatAt} from "./voyage.ts";
import type {Boat} from "./voyage.ts";
import type {Resident} from "./now.ts";
import {hat, snow} from "../world/christmas.ts";
import type {Decorations} from "../world/christmas.ts";

/** `x`, `y` is the tile in the middle of the screen, `k` the width of a tile in pixels. */
export type Camera = {x: number; y: number; k: number};
export type View = {w: number; h: number};
export type Zone = {key: string; land: Land; zone: number; people: Resident[]; speech: Line[]; /** Tables with a match on: the thing, and the number that the table has in the whole park. */ playing: Map<string, number>; /** When the people have to be looked at again. */ due: number};
export type Spot = {id: string; key: string; x: number; y: number};
export type Tapped = {person: string} | {thing: Thing; land: Land; table: number} | null;
export type Look = {camera: Camera; view: View; grid: Grid; zones: Zone[]; boats: Boat[]; now: number; chosen: string | null; /** Set while the park is decorated for Christmas. */ christmas?: {pictures: Decorations; ratio: number; still: boolean} | null};

const GROUND: Record<string, string> = {木棧道: "#c99a63", 石板: "#cfc8dc", 草地: "#9ccf7a", 沙地: "#f2d796", 石頭: "#b3aebf", 雪地: "#f1f6fb", 冰面: "#bfe4f2"};
const THING: Record<Kind, [string, string]> = {table: ["#7353a6", "桌"], stall: ["#e07a4f", "攤"], seat: ["#a8743f", ""], building: ["#6d5f8d", ""], boat: ["#d9534f", "船"], nature: ["#4f9d69", ""], sign: ["#4b4470", ""], other: ["#8a7fa8", ""]};
const COLORS = ["#ff7a5c", "#5b8def", "#45c4a0", "#f2b632", "#7a5bd0", "#e0568a", "#3d9ad1", "#8bc34a", "#c0392b", "#4a6a8a"];
const DOING: Partial<Record<Resident["doing"], string>> = {sleep: "z", play: "!", fish: "~", sit: "–"};
const FONT = '"Octo Sans", "PingFang TC", "Noto Sans TC", sans-serif';
/** From here on names and speech are shown, and from here on what somebody does. */
export const NAMES = 20;
const SIGNS = 11;
/** Smaller than this, a hat would only be a red dot. */
const HATS = 8;
/** With no more people than this on the screen, their names are shown from SIGNS on. */
const FEW = 10;

export const toScreen = ({x, y, k}: Camera, {w, h}: View, [tx, ty]: At): At => [w / 2 + (tx - x) * k, h / 2 + (ty - y) * k];
export const toTile = ({x, y, k}: Camera, {w, h}: View, [px, py]: At): At => [x + (px - w / 2) / k, y + (py - h / 2) / k];

const nameOf = ({name, test}: Pick<Resident, "name" | "test">) => test ? `${name.replace(/（測試居民）$/, "")}・測試` : name;

const font = (size: number) => `700 ${size}px ${FONT}`;

function words(c: CanvasRenderingContext2D, text: string, x: number, y: number, size: number, ink: string, back?: string) {
  c.font = font(size); c.textAlign = "center"; c.textBaseline = "middle";
  if (back) { const w = c.measureText(text).width + size * 0.9; c.fillStyle = back; c.beginPath(); c.roundRect(x - w / 2, y - size * 0.75, w, size * 1.5, size * 0.5); c.fill(); }
  c.fillStyle = ink; c.fillText(text, x, y);
}

/** Who or which table is at a point of the screen. People come first, and a finger needs some room. */
export function tapped({camera, view, grid, zones}: Pick<Look, "camera" | "view" | "grid" | "zones">, spots: Spot[], [px, py]: At): Tapped {
  const near = spots.map((spot) => ({id: spot.id, far: Math.hypot(spot.x - px, spot.y - py)})).sort((a, b) => a.far - b.far)[0];
  const [x, y] = toTile(camera, view, [px, py]);
  const over = (room: number) => zones.flatMap(({land, zone, playing}) => land.things.map((thing) => ({thing, land, table: playing.get(thing.id), top: thing.at[1] + zoneShift(zone)}))).find(({thing: {at, size}, table, top}) => table !== undefined && x >= at[0] - room && x < at[0] + size[0] + room && y >= top - room && y < top + size[1] + room);
  const exact = over(0);
  if (near && near.far <= Math.max(camera.k * 0.5, exact ? 0 : 16)) return {person: near.id};
  const table = exact ?? over(8 / camera.k);
  return table ? {thing: table.thing, land: table.land, table: table.table!} : null;
}

export function paint(c: CanvasRenderingContext2D, look: Look): Spot[] {
  const {camera, view, now, chosen, christmas} = look, {k} = camera;
  c.fillStyle = "#3b86a8"; c.fillRect(0, 0, view.w, view.h);
  const spots: Spot[] = [], late: (() => void)[] = [], names: (() => void)[] = [];
  /** Only right once everybody is in `spots`. */
  const naming = () => k >= NAMES || k >= SIGNS && spots.length <= FEW;
  const written: [number, number, number, number][] = [];
  /** Keeps the space of a text, or answers false where another one is already. */
  const room = (text: string, x: number, y: number, size: number) => {
    c.font = font(size);
    const w = c.measureText(text).width / 2 + size * 0.45, h = size * 0.75;
    if (written.some(([a, b, e, f]) => Math.abs(a - x) < e + w && Math.abs(b - y) < f + h)) return false;
    written.push([x, y, w, h]);
    return true;
  };
  for (const {key, land, zone, people, speech, playing} of look.zones) {
    const shift = zoneShift(zone);
    const screen = ([x, y]: At) => toScreen(camera, view, [x, y + shift]);
    const [left, top] = screen(land.at);
    if (left > view.w || top > view.h || left + land.size[0] * k < 0 || top + land.size[1] * k < 0) continue;
    c.globalAlpha = land.open ? 1 : 0.45;
    // Tiles are laid on whole pixels, or the sea would shine through the joints.
    const box = (x: number, y: number, w: number, h: number) => { const [a, b] = screen([x, y]), [d, e] = screen([x + w, y + h]); c.fillRect(Math.round(a), Math.round(b), Math.round(d) - Math.round(a), Math.round(e) - Math.round(b)); };
    c.fillStyle = "#8fd0d8"; for (const {at: [x, y]} of land.places) box(x - 1, y - 1, PLACE + 2, PLACE + 2);
    for (const {at: [x, y], ground} of land.places) { c.fillStyle = GROUND[ground] ?? "#b9b4c4"; box(x, y, PLACE, PLACE); }
    if (k >= SIGNS) {
      c.strokeStyle = "rgb(40 30 70 / .09)"; c.lineWidth = 1; c.beginPath();
      for (const {at: [x, y]} of land.places) for (let n = 0; n <= PLACE; n++) { const [a, b] = screen([x + n, y + n]), [d, e] = screen([x, y]); c.moveTo(a, e); c.lineTo(a, e + PLACE * k); c.moveTo(d, b); c.lineTo(d + PLACE * k, b); }
      c.stroke();
    }
    const named = (thing: Thing) => { const [x, y] = screen([thing.at[0] + thing.size[0] / 2, thing.at[1] + thing.size[1] / 2]); return [x, y] as const; };
    for (const thing of land.things) {
      const [color, sign] = THING[thing.kind], busy = thing.kind === "table" && playing.has(thing.id);
      c.fillStyle = busy ? "#ffc862" : color; box(...thing.at, ...thing.size);
      const [x, y] = named(thing);
      if (k >= NAMES) words(c, busy ? `${thing.name} 比賽中` : thing.name, x, y, Math.min(14, k * 0.5), busy ? "#231b1e" : "#fff");
      else if (k >= 7 && sign) words(c, sign, x, y, Math.min(k * 1.3, 15), busy ? "#231b1e" : "#fff");
    }
    if (christmas && land.open) for (const {id, at} of land.places) {
      const [x, y] = screen(at), size = PLACE * k;
      if (x > view.w || y > view.h || x + size < 0 || y + size < 0) continue;
      const picture = christmas.pictures.of(`grid/${id}`, size * christmas.ratio);
      if (picture) c.drawImage(picture, x, y, size, size);
    }
    if (k >= SIGNS) for (const {name, at: [x, y]} of land.places) if (name) { const [px, py] = screen([x + PLACE / 2, y + PLACE - 0.6]), size = Math.min(15, 9 + k * 0.2); room(name, px, py, size); words(c, name, px, py, size, "#fff4dc", "rgb(27 24 56 / .55)"); }
    c.globalAlpha = 1;
    const at = new Map<string, At>();
    const r = Math.max(1.6, k * 0.4);
    for (const one of people) {
      const [x, y] = screen(positionOf(one, now).map((n) => n + 0.5) as At);
      if (x < -k || y < -k || x > view.w + k || y > view.h + k) continue;
      at.set(one.id, [x, y]);
      spots.push({id: one.id, key, x, y});
      c.globalAlpha = one.asleep ? 0.55 : 1;
      c.fillStyle = COLORS[one.color % COLORS.length];
      c.beginPath(); if (one.kind === "human") c.arc(x, y, r, 0, 7); else c.roundRect(x - r, y - r, r * 2, r * 2, r * 0.45); c.fill();
      if (k >= 5) { c.lineWidth = Math.max(1, k * 0.07); c.strokeStyle = one.role === "staff" ? "#ffc862" : "#231b1e"; c.stroke(); }
      const sign = k >= SIGNS && DOING[one.doing];
      if (sign) words(c, sign, x, y, r * 1.2, "#fff");
      if (christmas && k >= HATS) hat(c, christmas.pictures, x, y, r, christmas.ratio);
      c.globalAlpha = 1;
      if (one.id === chosen) { c.lineWidth = 3; c.strokeStyle = "#fff"; c.beginPath(); c.arc(x, y, r + 5, 0, 7); c.stroke(); }
      if (k >= SIGNS || one.id === chosen) (one.id === chosen ? late : names).push(() => { if (one.id !== chosen && !naming()) return; const name = nameOf(one); if (room(name, x, y + r + 9, 11) || one.id === chosen) words(c, name, x, y + r + 9, 11, "#231b1e", "rgb(255 255 255 / .8)"); });
    }
    if (k >= NAMES) for (const line of speech) {
      const from = at.get(line.by), age = now - Date.parse(line.t);
      if (!from || age < 0 || age > 8000) continue;
      const over = christmas ? 14 + r : 14;
      const text = line.kind === "whisper" ? `（${line.text}）` : line.text;
      late.push(() => { room(text, from[0], from[1] - r - over, 13); words(c, text, from[0], from[1] - r - over, 13, "#231b1e", "#fff"); });
    }
    if (k < SIGNS && land.name) {
      const count = people.length ? ` ${people.length}` : "";
      const [x, y] = screen([land.at[0] + land.size[0] / 2, land.at[1] + land.size[1] - 4]);
      late.push(() => words(c, `${land.name}${zone > 1 ? ` ${zone} 區` : ""}${land.open ? count : " 準備中"}`, x, y, k < 2.5 ? 10 : 14, "#fff4dc", "rgb(27 24 56 / .75)"));
    }
  }
  for (const boat of look.boats) {
    const [x, y] = toScreen(camera, view, boatAt(boat, now)), w = Math.max(9, 5 * k), h = w * 0.5, r = Math.max(1.6, k * 0.36);
    if (x < -w || y < -w || x > view.w + w || y > view.h + w) continue;
    c.fillStyle = "#d9534f"; c.beginPath(); c.roundRect(x - w / 2, y - h / 2, w, h, [h * 0.2, h * 0.2, h * 0.6, h * 0.6]); c.fill();
    c.lineWidth = Math.max(1, k * 0.08); c.strokeStyle = "#fff4dc"; c.stroke();
    boat.people.slice(0, 4).forEach(({id, kind, color}, n, all) => {
      const px = x + (n - (all.length - 1) / 2) * r * 2.4;
      spots.push({id, key: "", x: px, y});
      c.fillStyle = COLORS[color % COLORS.length];
      c.beginPath(); if (kind === "human") c.arc(px, y, r, 0, 7); else c.roundRect(px - r, y - r, r * 2, r * 2, r * 0.45); c.fill();
      if (christmas && k >= HATS) hat(c, christmas.pictures, px, y, r, christmas.ratio);
      if (id === chosen) { c.lineWidth = 3; c.strokeStyle = "#fff"; c.beginPath(); c.arc(px, y, r + 5, 0, 7); c.stroke(); }
    });
    const names = boat.people.length > 2 ? `${nameOf(boat.people[0])}等 ${boat.people.length} 人` : boat.people.map(nameOf).join("、");
    const to = look.grid.islands.find(({id}) => id === boat.to.split("/")[0])?.name;
    if (k >= SIGNS || boat.people.some(({id}) => id === chosen)) late.push(() => { const text = naming() ? `${names}　往${to}` : `往${to}`; room(text, x, y + h / 2 + 11, 11); words(c, text, x, y + h / 2 + 11, 11, "#231b1e", "rgb(255 255 255 / .85)"); });
  }
  if (christmas && !christmas.still) snow(c, view, now / 1000);
  // Speech and the chosen one come first; of the other names only those are written that have room.
  late.forEach((draw) => draw());
  names.forEach((draw) => draw());
  return spots;
}
