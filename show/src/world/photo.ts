import {Art} from "./art";
import type {Seat} from "./art";
import {isBath} from "./bath";
import {Chatter} from "./chatter";
import {Decorations} from "./christmas";
import type {Overview} from "./feed";
import {panorama, pointIn, unitOf} from "./map";
import type {Island, Rect, Sky} from "./map";
import {paint} from "./paint";
import type {Scene, Spot} from "./paint";
import {label, widthOf} from "./park";
import {FONT, fontFor, framePhoto} from "./photo-frame";
import {GROUP, PICTURE, ROWS, arrange, frameOf, lineUp, onPier, rowsFrame, signFor, spotOf} from "./photo-layout";
import type {Lineup, Photo} from "./photo-layout";
import {Places, STANDING, openSpots} from "./places";
import type {Doing, Tracked} from "./residents";
import {faceOf, overlap} from "./room";
import type {Box} from "./room";
import {nameAt} from "./rows";
import {Sprites} from "./sprites";
import {titled} from "./staff";
import {Magic} from "./summons";

/** Snow and waves as they are at this moment, the same in every picture. */
const MOMENT = 4;
/** After this long a picture that has not come is left out. */
const PATIENCE = 15000;

class Posed extends Places {
  private readonly seats: Map<string, Seat>;
  constructor(seats: Map<string, Seat>) { super(() => undefined); this.seats = seats; }
  override of(id: string) { return this.seats.get(id) ?? null; }
}

const WOOD: Record<Sky, [board: string, edge: string, text: string]> = {day: ["#b9804f", "#7c5136", "#fff8e6"], dusk: ["#a8694c", "#6b4038", "#fff0d8"], night: ["#6f5560", "#3d3049", "#ffeccb"]};
function signboard(c: CanvasRenderingContext2D, {x, y, w, h}: Rect, text: string, sky: Sky) {
  const [board, edge, ink] = WOOD[sky], tall = 30;
  c.fillStyle = "rgb(0 0 0 / .2)"; c.beginPath(); c.ellipse(x + w / 2, y + h, w * 0.45, 4, 0, 0, 7); c.fill();
  c.fillStyle = edge; for (const at of [x + 12, x + w - 17]) c.fillRect(at, y + 8, 5, h - 8);
  c.beginPath(); c.roundRect(x, y, w, tall, 6); c.fill();
  c.fillStyle = board; c.beginPath(); c.roundRect(x + 2, y + 2, w - 4, tall - 5, 4.5); c.fill();
  c.font = `700 16px ${FONT}`; c.textAlign = "center"; c.textBaseline = "middle"; c.fillStyle = ink; c.fillText(text, x + w / 2, y + tall / 2 + 0.2, w - 10);
}

/** What the back row stands on. */
function stage(c: CanvasRenderingContext2D, {steps, places}: Lineup, sky: Sky) {
  const [board, edge] = WOOD[sky], top = Math.min(...[...places.values()].map(({y}) => y)) - 6;
  for (const {x, w} of steps) {
    c.fillStyle = "rgb(0 0 0 / .2)"; c.beginPath(); c.ellipse(x + w / 2, top + 84, w * 0.54, 6, 0, 0, 7); c.fill();
    c.fillStyle = edge; c.beginPath(); c.roundRect(x, top, w, 84, 6); c.fill();
    c.fillStyle = board; c.beginPath(); c.roundRect(x - 3, top, w + 6, 16, 5); c.fill();
  }
}

/** Every name under the feet of its owner, all of the same size. */
function namesOf(c: CanvasRenderingContext2D, {places}: Lineup, names: Map<string, string>, at: (x: number, y: number) => [number, number], unit: number) {
  const room = 65 * unit, all = [...places].map(([id, place]) => ({text: names.get(id) ?? "", place})).filter(({text}) => text);
  let size = Math.min(46, 12.5 * unit);
  while (size > 26 && all.some(({text}) => widthOf(c, text, size) > room)) size = Math.max(26, size * 0.96);
  for (const {text, place} of all) {
    const chars = [...text], [x, y] = at(place.mid, place.y + 4);
    let shown = text;
    while (chars.length > 1 && widthOf(c, shown, size) > room) { chars.pop(); shown = `${chars.join("").trimEnd()}…`; }
    label(c, shown, x, y, size, false);
  }
}

/** Names under the feet, or over the head of whoever stands behind somebody. They get smaller until there is a place for each. */
function plates(c: CanvasRenderingContext2D, spots: Spot[], names: Map<string, string>, view: {w: number; h: number}, unit: number) {
  const front = [...spots].sort((a, b) => b.y - a.y), faces = spots.map((spot) => ({spot, box: faceOf(spot)}));
  const bodies = spots.map((spot) => ({spot, box: {x: spot.x - spot.size * 0.24, y: spot.y - spot.size * 0.78, w: spot.size * 0.48, h: spot.size * 0.78}}));
  const least = 24;
  for (let size = Math.max(least, Math.min(46, 12.5 * unit)); ; size = Math.max(least, size * 0.94)) {
    const last = size === least, put: (Box & {text: string})[] = [];
    for (const spot of front) {
      let text = names.get(spot.id) ?? "";
      if (!text) continue;
      if (widthOf(c, text, size) > view.w * 0.2) { const chars = [...text]; while (chars.length > 1 && widthOf(c, `${chars.join("")}…`, size) > view.w * 0.2) chars.pop(); text = `${chars.join("")}…`; }
      const w = widthOf(c, text, size), h = size * 1.6, down = spot.posture === "sit" ? spot.size * 0.1 : 4;
      const at = nameAt({x: spot.x, y: spot.y + down, size: spot.size * 1.1 + down / 0.78, over: false}, {w, h}, (box) => box.x > 6 && box.y > 6 && box.x + w < view.w - 6 && box.y + h < view.h - 6
        && !put.some((other) => overlap(box, other) > 0) && !faces.some((other) => other.spot !== spot && overlap(box, other.box) > 0)
        && !bodies.some((other) => other.spot.y > spot.y + 2 && overlap(box, other.box) > w * h * 0.08));
      if (at || last) put.push({text, ...at ?? {x: spot.x - w / 2, y: spot.y + down, w, h}});
    }
    if (!last && put.length < front.length) continue;
    for (const {text, x, y, w} of put.reverse()) label(c, text, x + w / 2, y, size, false);
    return;
  }
}

/** The picture of the photo without its border. */
export async function pictureOf(photo: Photo, island: Island): Promise<HTMLCanvasElement> {
  let wake = () => {};
  const ready = () => wake();
  const art = new Art(ready), sprites = new Sprites(ready, [1.5, 2, 2.5]), christmas = photo.xmas ? new Decorations(ready) : null, magic = new Magic(ready);
  const names = new Map(photo.people.map((one) => [one.id, titled(one)])), place = spotOf(photo);
  await fontFor(photo);
  const {w, h} = PICTURE, canvas = Object.assign(document.createElement("canvas"), {width: w, height: h}), c = canvas.getContext("2d")!;
  const park = panorama([island], [], w / h), [site] = park.sites, cell = island.cells.find(({id}) => id === photo.cell);
  if (!cell) throw new Error("no such cell");
  const start = performance.now(), late = () => performance.now() - start > PATIENCE;
  const turn = () => new Promise<void>((done) => { const timer = setTimeout(done, 120); wake = () => { clearTimeout(timer); setTimeout(done); }; });
  while (art.loading && !late()) await turn();

  const things = art.clearOf(island.id, cell.id);
  const own = art.seatsOf(island.id, cell.id);
  const stand = (own?.length ? own : STANDING).filter(({kind, view}) => kind === "stand" && view !== "back");
  // Around the boards of a pier there is water.
  const pier = cell.id === "pier", open = pier ? [] : openSpots(things.map(([x, y, w, h]) => [x, y, w, h - 10]), [], ROWS);
  // Whoever bathes stays in the water, and the others around it.
  const rows = photo.people.length >= GROUP && !photo.people.some(({doing}) => isBath(doing)) ? lineUp(photo.people, things, photo.by?.id) : null;
  const seats: Map<string, Seat> = rows?.places ?? arrange(photo.people, pier ? onPier(stand, photo.people.length) : [...own?.length ? own : STANDING, ...open], photo.by?.id);
  const benches = (own ?? []).filter(({kind}) => kind === "bench" || kind === "lounger").map(({x, y}): [number, number, number, number] => [x - 32, y - 50, 64, 80]);
  const sign = signFor(island.id, cell.id, place, [...seats.values()], [...things, ...benches]), frame = rows ? rowsFrame(rows) : frameOf([...seats.values()], sign.rect);
  const [x, y] = pointIn(site, cell, frame.x + frame.w / 2, frame.y + frame.h / 2), k = w / frame.w / unitOf(site);
  const partner = (id: string) => photo.people.find((one) => one.id === id)?.hand || photo.people.find(({hand}) => hand === id)?.id;
  const people = new Map(photo.people.map((one): [string, Tracked] => {
    const low = !partner(one.id) && (one.doing === "sit" || seats.get(one.id)!.kind !== "stand");
    return [one.id, {id: one.id, name: one.name, kind: "ai", color: one.color ?? 0, look: one.look ?? {}, asleep: one.doing === "rest", post: one.post, hand: partner(one.id), holding: one.holding ? [{item: one.holding, from: "2000-01-01T00:00:00Z"}] : [],
      track: [{t: "", ms: 0, cell: cell.id, at: [0.5, 0.8], do: (isBath(one.doing) && seats.get(one.id)!.kind === one.doing ? one.doing : low ? "sit" : "stand") as Doing}]}];
  }));
  // Things of the cells below would stand before the feet and the names.
  const scene: Scene = {
    camera: {x, y, k}, view: {w, h}, unnamed: true, portrait: true, top: 0, panels: [], steps: {park: k / 9, island: k / 3, cell: k}, park, islands: new Map([[island.id, {...island, cells: island.cells.filter(({row}) => row <= cell.row)}]]),
    overview: {sky: photo.sky, islands: []} as unknown as Overview, focus: island.id, people, others: new Map(), places: new Posed(seats), now: Date.parse("2026-01-01T00:00:00Z"), time: MOMENT, still: false, chosen: null, art, christmas, zone: 1,
    overlays: (_, __, id) => id !== cell.id ? null : rows ? {behind: (c) => stage(c, rows, photo.sky)} : sign.drawn ? {behind: (c) => signboard(c, sign.rect, place, photo.sky)} : null,
    speech: [], ground: [], cloud: null, summons: [], exams: null, things: [], magic, chatter: new Chatter(), talking: new Set(), kept: new Map(), lights: () => {},
  };
  // Each time something has come the whole picture is drawn again; the ground takes a moment to be there in full.
  let drawn = paint(c, sprites, 1, scene), whole = 0;
  while (!late() && whole < 5) {
    await turn();
    drawn = paint(c, sprites, 1, scene);
    whole = drawn.waiting || art.loading || sprites.busy || christmas?.loading ? 0 : whole + 1;
  }
  if (drawn.waiting) throw new Error("the island did not come");
  if (rows) namesOf(c, rows, names, (x, y) => [(x - frame.x) * w / frame.w, (y - frame.y) * w / frame.w], w / frame.w);
  else plates(c, drawn.spots, names, {w, h}, w / frame.w);
  return canvas;
}

/** The whole image as it is shared: 1600 x 1200, with the border. */
export const drawPhoto = async (photo: Photo, island: Island) => framePhoto(await pictureOf(photo, island), photo);
