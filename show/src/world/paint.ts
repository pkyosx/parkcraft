import {between, toScreen} from "./camera";
import type {Camera, Steps, View} from "./camera";
import type {Art, Seat} from "./art";
import type {Overview} from "./feed";
import {TILE, footOf, pointIn, unitOf} from "./map";
import type {At, Cell, Island, Panorama, Site, Sky} from "./map";
import type {Draw, Overlays} from "./overlay";
import type {Places} from "./places";
import {poseAt} from "./residents";
import type {Line, Tracked} from "./residents";
import type {Chatter} from "./chatter";
import {label, noise, paintPark, put, smooth} from "./park";
import {bestSpot} from "./room";
import type {Box} from "./room";
import {FIGURE, STEPS, Sprites} from "./sprites";
import type {Posture} from "./sprites";
import {along, way} from "./way";

const NOTHING: Drawn = {residents: 0, hidden: new Map(), spots: [], busy: [], tags: [], bubbles: []};

/** Clouds pass in front of the camera while the picture of the park gives way to the map of an island. */
const CLOUD: Record<Sky, string> = {day: "255 255 255", dusk: "255 214 196", night: "92 98 158"};
function clouds(c: CanvasRenderingContext2D, view: View, sky: Sky, depth: number) {
  const thick = smooth(depth, 0.24, 0.48) * (1 - smooth(depth, 0.56, 0.86));
  if (thick <= 0) return;
  const size = Math.max(view.w, view.h) * 0.42;
  for (let n = 0; n < 16; n++) {
    const [u, v] = [(n % 4 + noise(n)) / 4, (Math.floor(n / 4) + noise(n + 40)) / 4];
    // Those on the left leave to the left, and so on: the camera flies through.
    const [x, y] = [u, v].map((at) => 0.5 + (at - 0.5) * (0.7 + depth * 1.1));
    const r = size * (0.7 + 0.6 * noise(n + 80));
    const puff = c.createRadialGradient(x * view.w, y * view.h, 0, x * view.w, y * view.h, r);
    puff.addColorStop(0, `rgb(${CLOUD[sky]} / ${0.62 * thick})`); puff.addColorStop(0.55, `rgb(${CLOUD[sky]} / ${0.4 * thick})`); puff.addColorStop(1, `rgb(${CLOUD[sky]} / 0)`);
    c.fillStyle = puff; c.fillRect(x * view.w - r, y * view.h - r, r * 2, r * 2);
  }
}

const SEA: Record<Sky, [string, string, string]> = {day: ["#5cc5c2", "#2f7fa4", "#e8fbf4"], dusk: ["#a4617f", "#4a3370", "#ffcfae"], night: ["#27376f", "#141842", "#8fa3d8"]};
export type Scene = {
  camera: Camera; view: View; steps: Steps; park: Panorama; islands: Map<string, Island>; overview: Overview; focus: string | null;
  people: Map<string, Tracked> | undefined; places: Places; now: number; time: number; still: boolean; chosen: string | null; art: Art; zone: number; overlays: Overlays; speech: Line[]; chatter: Chatter; /** Who has a bubble. */ talking: Set<string>; /** Where the bubble of a line was put, so that it does not jump about. */ kept: Map<string, number>;
};
export type Spot = {id: string; cell: string; plays: boolean; x: number; y: number; size: number; /** The name goes over the head, as the table is in front of the feet. */ over: boolean};
export type Drawn = {/** The island is not there yet. */ waiting?: boolean; residents: number; hidden: Map<string, number>; spots: Spot[]; /** Heads and names, which nothing else may cover. */ busy: Box[]; tags: (Box & {id: string; plays: boolean})[]; bubbles: (Box & {by: string})[]};

function nearSea(c: CanvasRenderingContext2D, {camera, view, time, overview}: Scene, unit: number) {
  const [top, low, crest] = SEA[overview.sky];
  const fill = c.createLinearGradient(0, 0, 0, view.h);
  fill.addColorStop(0, top); fill.addColorStop(1, low);
  c.fillStyle = fill;
  c.fillRect(0, 0, view.w, view.h);
  const gap = 210 * unit;
  c.strokeStyle = crest; c.lineCap = "round"; c.lineWidth = Math.max(1.5, 5 * unit * camera.k);
  const [left, up] = [camera.x - view.w / 2 / camera.k, camera.y - view.h / 2 / camera.k];
  c.globalAlpha *= 0.4;
  c.beginPath();
  for (let row = Math.floor(up / gap); row * gap < up + view.h / camera.k + gap; row++) for (let col = Math.floor(left / gap) - 1; col * gap < left + view.w / camera.k + gap; col++) {
    const n = row * 57 + col;
    const [x, y] = toScreen(camera, view, [(col + noise(n)) * gap + Math.sin(time * 0.5 + n) * gap * 0.06, (row + noise(n + 9)) * gap]);
    const w = (22 + 26 * noise(n + 5)) * unit * camera.k;
    c.moveTo(x - w, y); c.quadraticCurveTo(x - w / 2, y - w * 0.32, x, y); c.quadraticCurveTo(x + w / 2, y - w * 0.32, x + w, y);
  }
  c.stroke();
}

type Body = {one: Tracked; x: number; y: number; cell: string; row: number; posture: Posture; plays: boolean; left: boolean; gone: number};

function postureOf(doing: string, seat: Seat | null, talks: boolean): Posture {
  if (seat?.kind === "skate" || seat?.kind === "sled") return seat.kind;
  if (doing === "playing") return seat?.view ?? "sit";
  if (doing === "rest") return "sleep";
  if (seat?.view === "back") return seat.kind === "stand" ? "away" : "awaysit";
  if (doing === "sit") return !seat || seat.kind === "stand" || seat.kind === "ground" ? "ground" : "sit";
  return talks ? "talk" : "stand";
}

/** Where everybody is: at a place of their own, or on the way between two. */
function bodies({people, places, now, still, talking}: Scene, site: Site, cells: Map<string, Cell>, hidden: Map<string, number>): Body[] {
  const list: Body[] = [];
  for (const one of people?.values() ?? []) {
    const pose = poseAt(one, now);
    const cell = pose && cells.get(pose.cell);
    if (!pose || !cell) continue;
    const next = pose.to && cells.get(pose.to.cell);
    const seat = places.of(one.id, cell.id, pose.do);
    const goal = next && places.of(one.id, next.id, "stand");
    if (!seat && !goal) { hidden.set(cell.id, (hidden.get(cell.id) ?? 0) + 1); continue; }
    if (!next || still) {
      const [x, y] = pointIn(site, cell, seat?.x ?? 0, seat?.y ?? -40);
      list.push({one, x, y, cell: cell.id, row: cell.row, posture: postureOf(pose.do, seat, talking.has(one.id)), plays: pose.do === "playing", left: seat?.flip ?? false, gone: 0});
      continue;
    }
    const step = along(way({...cell, x: seat?.x ?? 0, y: seat?.y ?? -40}, {...next, x: goal?.x ?? 0, y: goal?.y ?? -40}), pose.to!.gone);
    const [x, y] = pointIn(site, {col: 0, row: 0}, step.at[0] - TILE.w / 2, step.at[1] - TILE.h);
    list.push({one, x, y, cell: pose.to!.gone > 0.5 ? next.id : cell.id, row: Math.min(site.rows - 1, Math.max(0, Math.ceil((step.at[1] - 4) / TILE.h) - 1)), posture: "walk", plays: false, left: step.left, gone: step.gone});
  }
  places.settle();
  return list;
}

function overlay(c: CanvasRenderingContext2D, {camera, view, zone, overview, time, still}: Scene, site: Site, cell: Cell, draw?: Draw) {
  if (!draw) return;
  const [x, y] = toScreen(camera, view, pointIn(site, cell, 0, 0));
  const scale = unitOf(site) * camera.k;
  c.save();
  c.translate(x, y); c.scale(scale, scale);
  draw(c, {island: site.id, zone, cell: cell.id, sky: overview.sky, time, still});
  c.restore();
}

function near(c: CanvasRenderingContext2D, sprites: Sprites, scene: Scene, ratio: number, site: Site, island: Island, detail: number): Drawn {
  const {camera, view, art, time, still, chosen} = scene;
  const unit = unitOf(site);
  const hidden = new Map<string, number>();
  const cells = new Map(island.cells.map((cell) => [cell.id, cell]));
  const foot = footOf(site);
  const [w, h] = [site.cols * TILE.w, site.rows * TILE.h];
  put(c, scene, ratio, `${site.id}/ground`, foot, unit, [-w / 2 - 90, -h - 90, w + 180]);
  const all = bodies(scene, site, cells, hidden);
  const drawn: Drawn = {residents: all.length, hidden, spots: [], busy: [], tags: [], bubbles: []};
  const scale = FIGURE * unit * camera.k;
  const size = 335 * scale;
  const over = new Map(island.cells.map((cell) => [cell.id, scene.overlays(site.id, scene.zone, cell.id)]));
  const tops: Box[] = [];
  const stand = ({one, x, y, cell, posture, plays, left, gone}: Body) => {
    const [px, py] = toScreen(camera, view, [x, y]);
    if (px < -size || py < -10 || px > view.w + size || py > view.h + size) return;
    const phase = one.id.charCodeAt(one.id.length - 1);
    const bob = still || posture !== "stand" ? 0 : Math.sin(time * 2.2 + phase) * size * 0.01;
    // Skaters glide to and fro, facing where they go.
    const turn = time * 0.45 + phase;
    const glide = posture === "skate" && !still ? Math.sin(turn) * size * 0.32 : 0;
    const frame = posture === "walk" ? Math.floor(gone / (96 * FIGURE) * STEPS) % STEPS : still ? 0 : posture === "talk" ? Math.floor(time * 3 + phase) % 2 : plays ? Number(Math.floor(time / 4 + phase) % 3 === 0) : 0;
    sprites.draw(c, plays ? "avatar" : one.kind, one.color, posture, frame, px + glide, py + bob, scale, glide ? Math.cos(turn) < 0 : left, ratio);
    drawn.spots.push({id: one.id, cell, plays, x: px + glide, y: py, size, over: posture === "front"});
  };
  for (let row = 0; row < site.rows; row++) {
    const line = island.cells.filter((cell) => cell.row === row);
    for (const cell of line) {
      const at = pointIn(site, cell, 0, 0);
      if (art.has(site.id, cell.id)) { put(c, scene, ratio, `${site.id}/${cell.id}`, at, unit, [-225, -370, 450]); continue; }
      const [x, y] = toScreen(camera, view, at);
      label(c, `${cell.things.join("、")}（佔位圖）`, x, y - 150 * unit * camera.k, Math.max(8, 18 * unit * camera.k), false);
    }
    for (const cell of line) overlay(c, scene, site, cell, over.get(cell.id)?.behind);
    const tables = line.flatMap((cell) => {
      const table = art.tableOf(site.id, cell.id);
      if (!table) return [];
      const state = all.some((body) => body.plays && body.cell === cell.id) ? "playing" : "empty";
      const [left, top] = toScreen(camera, view, pointIn(site, cell, -115, table.y - 125));
      tops.push({x: left, y: top, w: 230 * unit * camera.k, h: 105 * unit * camera.k, weight: 10});
      // Those behind the table come before it, those beside it after it: they reach over its edge.
      return [{y: pointIn(site, cell, 0, table.y - 60)[1], draw: () => void put(c, scene, ratio, `table/${table.variant}-${state}`, pointIn(site, cell, 0, table.y), unit, [-130, -152, 260])}];
    });
    const figures = all.filter((body) => body.row === row).map((body) => ({y: body.y, draw: () => stand(body)}));
    [...tables, ...figures].sort((a, b) => a.y - b.y).forEach(({draw}) => draw());
    for (const cell of line) overlay(c, scene, site, cell, over.get(cell.id)?.front);
  }
  if (art.weatherOf(site.id) === "snow") snowfall(c, scene, foot, w * unit, h * unit);
  drawn.busy = [...drawn.spots.map(({x, y, size, plays}) => ({x: x - size * 0.22, y: y - size * 0.8, w: size * 0.44, h: size * 0.4, weight: plays ? 8 : 1})), ...tops];
  tags(c, scene, drawn, detail, unit);
  if (between(camera.k, scene.steps.park, scene.steps.island) > 0.95) {
    const things = island.cells.flatMap((cell) => art.clearOf(site.id, cell.id).map(([x, y, w, h]): Box => { const [left, top] = toScreen(camera, view, pointIn(site, cell, x, y)); return {x: left, y: top, w: w * unit * camera.k, h: h * unit * camera.k, weight: 2}; }));
    talk(c, scene, drawn, things);
  }
  return drawn;
}

/** Snow over the whole island; it hangs in the air for those who want no motion. */
function snowfall(c: CanvasRenderingContext2D, {camera, view, time, still}: Scene, foot: At, w: number, h: number) {
  const r = Math.max(1.4, w * 0.0014 * camera.k);
  c.fillStyle = "#ffffff";
  const before = c.globalAlpha;
  c.globalAlpha = before * 0.85;
  c.beginPath();
  for (let n = 0; n < 130; n++) {
    const p = ((still ? 0 : time * (0.035 + 0.03 * noise(n + 300))) + noise(n)) % 1;
    const [x, y] = toScreen(camera, view, [foot[0] + (noise(n + 90) - 0.5) * w * 1.06 + Math.sin(p * 9 + n) * w * 0.008, foot[1] - h * 1.15 + p * h * 1.2]);
    if (x < 0 || x > view.w || y < 0 || y > view.h) continue;
    const size = r * (0.6 + noise(n + 500));
    c.moveTo(x + size, y); c.arc(x, y, size, 0, 7);
  }
  c.fill();
  c.globalAlpha = before;
}

/** Names under those who are close. Players are named from further away, and nothing covers their names. */
function tags(c: CanvasRenderingContext2D, scene: Scene, drawn: Drawn, detail: number, unit: number) {
  const {camera, chosen} = scene;
  const text = Math.max(10, 10.5 * unit * camera.k);
  const before = c.globalAlpha;
  const rank = ({id, plays}: Spot) => plays ? 2 : id === chosen ? 1 : 0;
  // Those in front come first; a name that would cover another is left to the list of the cell.
  const list = [...drawn.spots].reverse().sort((a, b) => rank(b) - rank(a)).flatMap((spot) => {
    if (!spot.plays && detail <= 0.45) return [];
    const one = scene.people!.get(spot.id)!;
    const name = spot.plays && one.avatar ? one.avatar : one.name;
    c.font = `700 ${text}px "Octo Sans", sans-serif`;
    const w = c.measureText(name).width + text;
    const box = {id: spot.id, plays: spot.plays, name, x: spot.x - w / 2, y: spot.over ? spot.y - spot.size * 0.78 - text * 1.6 : spot.y + 3, w, h: text * 1.6};
    if (drawn.tags.some((other) => box.x < other.x + other.w && other.x < box.x + box.w && box.y < other.y + other.h && other.y < box.y + box.h)) return [];
    drawn.tags.push(box);
    return [box];
  });
  for (const {id, plays, name, x, y, w} of list.reverse()) {
    c.globalAlpha = before * (plays ? 1 : Math.min(1, (detail - 0.45) * 5));
    label(c, name, x + w / 2, y, text, id === chosen || plays);
  }
  c.globalAlpha = before;
  drawn.busy.push(...drawn.tags.map((box) => ({...box, weight: box.plays ? 8 : 3})));
}


function talk(c: CanvasRenderingContext2D, scene: Scene, drawn: Drawn, things: Box[]) {
  const {view, now, people, kept} = scene;
  const size = Math.max(11.5, Math.min(16, view.w / 80));
  const spots = new Map(drawn.spots.map((spot) => [spot.id, spot]));
  const far = (by: string) => {
    const spot = spots.get(by);
    if (!spot || spot.x < 30 || spot.x > view.w - 30 || spot.y < 110 || spot.y > view.h - 10) return null;
    return Math.hypot((spot.x - view.w / 2) / view.w, (spot.y - view.h / 2) / view.h);
  };
  const before = c.globalAlpha;
  for (const {line, from, until} of scene.chatter.now(scene.speech, now, view.w < 600 ? 3 : 5, far)) {
    const spot = spots.get(line.by)!;
    c.globalAlpha = before * (scene.still ? 1 : Math.min(1, (now - from) / 250, (until - now) / 250));
    const title = line.kind === "whisper" ? `悄悄話 → ${people!.get(line.to ?? "")?.name ?? "同一格的人"}` : people!.get(line.by)!.name;
    c.font = `700 ${size}px "Octo Sans", sans-serif`;
    const rows: string[] = [""];
    for (const char of line.text) { if (c.measureText(rows[rows.length - 1] + char).width > size * 13) rows.push(""); rows[rows.length - 1] += char; }
    const w = Math.max(c.measureText(title).width * 0.8, ...rows.map((row) => c.measureText(row).width)) + size * 1.6;
    const h = (rows.length * 1.35 + 1.1) * size + size * 0.9;
    const head = spot.y - spot.size * 0.82;
    const reach = Math.max(60, spot.size);
    const places = [0.1, 0.3, 0.5, 0.75, 1, 1.3].map((part) => part * reach).flatMap((up) => [0, -0.45, 0.45, -0.9, 0.9, -1.4, 1.4].map((side) => ({
      x: Math.min(view.w - w - 8, Math.max(8, spot.x - w / 2 + side * w)), y: Math.max(62, head - h - up), far: up + Math.abs(side) * 70,
    })));
    const at = bestSpot({w, h}, places, [...drawn.busy, ...things, ...drawn.bubbles.map((box) => ({...box, weight: 6}))], kept.get(line.id));
    kept.set(line.id, at);
    const {x, y} = places[at];
    c.fillStyle = line.kind === "whisper" ? "#e6dcff" : "#fff4dc";
    const root = Math.min(x + w - size * 1.8, Math.max(x + size, spot.x - size * 0.4));
    const below = y + h / 2 < head;
    c.beginPath(); c.moveTo(root, below ? y + h - 3 : y + 3); c.lineTo(root + size, below ? y + h - 3 : y + 3); c.lineTo(spot.x, head); c.fill();
    c.beginPath(); c.roundRect(x, y, w, h, size); c.fill();
    c.textAlign = "left"; c.textBaseline = "alphabetic";
    c.fillStyle = "#7353a6"; c.font = `400 ${size * 0.8}px "Octo Sans", sans-serif`; c.fillText(title, x + size * 0.8, y + size * 1.25);
    c.fillStyle = "#231b1e"; c.font = `700 ${size}px "Octo Sans", sans-serif`; rows.forEach((row, n) => c.fillText(row, x + size * 0.8, y + size * (2.55 + n * 1.35)));
    drawn.bubbles.push({by: line.by, x, y, w, h});
  }
  c.globalAlpha = before;
}

export function paint(c: CanvasRenderingContext2D, sprites: Sprites, ratio: number, scene: Scene): Drawn {
  const {camera, view, steps, park, islands, overview, focus, time, art} = scene;
  sprites.sky = overview.sky;
  art.frame();
  c.setTransform(ratio, 0, 0, ratio, 0, 0);
  c.globalAlpha = 1;
  const site = park.sites.find(({id}) => id === focus);
  const depth = site ? between(camera.k, steps.park, steps.island) : 0;
  const close = smooth(depth, 0.46, 0.6);
  if (close < 1) paintPark(c, {camera, view, park, overview, time, still: scene.still, art, ratio});
  const island = site && islands.get(site.id);
  if (!site || !island) return NOTHING;
  if (!close) { art.arrival(site.id, island.cells.map(({id}) => id), overview.sky, performance.now()); return NOTHING; }
  c.globalAlpha = close;
  nearSea(c, scene, unitOf(site));
  // Ground, things and residents come together: nobody may stand on the sea.
  const shown = art.arrival(site.id, island.cells.map(({id}) => id), overview.sky, performance.now());
  if (!shown) { c.globalAlpha = 1; clouds(c, view, overview.sky, depth); return {...NOTHING, waiting: true}; }
  c.globalAlpha = close * (scene.still ? 1 : shown);
  const drawn = near(c, sprites, scene, ratio, site, island, between(camera.k, steps.island, steps.cell));
  c.globalAlpha = 1;
  clouds(c, view, overview.sky, depth);
  return drawn;
}
