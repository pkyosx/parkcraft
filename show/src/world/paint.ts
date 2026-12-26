import {between, meets, seen, toScreen} from "./camera";
import type {Camera, Steps, View} from "./camera";
import type {Art, Seat} from "./art";
import type {Overview} from "./feed";
import {TILE, footOf, mapRect, pointIn, unitOf} from "./map";
import type {At, Cell, Island, Panorama, Site, Sky} from "./map";
import type {Draw, Overlays} from "./overlay";
import type {Places} from "./places";
import {poseAt} from "./residents";
import type {Line, Tracked} from "./residents";
import {FADE} from "./chatter";
import type {Chatter} from "./chatter";
import type {Crowd} from "./crowds";
import {heightOf, label, noise, put, widthOf} from "./park";
import {AT_WINDOW, COTTAGE, DOOR, PANE, atWindow, behindBars, heldWords, underInquiry, unnamed} from "./captive";
import {busyWith} from "./shifts";
import {cut, nameAt, rowsOf} from "./rows";
import {bestSpot, bubbleBoxes, faceOf, firstFree, inSight, overlap, placeAt, placesAround, placesLow, placesWithin, tailOf} from "./room";
import type {Box, Place, Speaker, Try} from "./room";
import {FIGURE, STEPS, Sprites} from "./sprites";
import type {Posture} from "./sprites";
import {along, way} from "./way";
import {OCTOPUS, bathe, isBath, sunk} from "./bath";
import {buildOf, pairs, wear} from "../holiday/meet";
import type {Played, Shared} from "../holiday/meet";
import type {Cloud} from "../holiday/cloud";
import {LIGHTHOUSE, TOP, atLamp, paintCloud} from "../holiday/lamp";
import {paintBehind, paintEvents} from "./events";
import {HIGH, fishingAt, fishingSeats} from "./fishing";
import type {Fishing, FishingSeat} from "./fishing";
import {nameOf} from "./things";
import {leftAt, lies, nearAt} from "./ground";
import type {Left, LeftNow} from "./ground";
import {dealAt, dealWords} from "./deals";
import type {Deal} from "./deals";
import {bowl, hasSoup, treatAt, treatWords} from "./treats";
import type {Treat} from "./treats";
import {LANDS, OPENS, besideAt, presentAt, wrapFor} from "./presents";
import type {Present} from "./presents";
import {flying, left as lying, offered, opening, pile} from "./box";
import {MAIN} from "../main-colors";
import {clothesColor} from "../face";
import {dressed} from "./people";
import {carriedBy} from "./held";
import {heldUp, rod} from "./rod";
import type {Decorations} from "./christmas";
import {dutyOf, titled} from "./staff";
import {isOn} from "./players";
import {pressAt} from "./press";
import {insteadOf} from "./states";
import type {Thing} from "./states";
import {MOST, spellAt, summonedAt} from "./summons";
import type {Magic, Spell, Summon} from "./summons";
import {desks, examinees, wall} from "./exam-paint";
import type {Show} from "./exam";

const NOTHING: Drawn = {residents: 0, feet: new Map(), hidden: new Map(), spots: [], busy: [], tags: [], bubbles: [], firm: []};

const SEA: Record<Sky, [string, string, string]> = {day: ["#5cc5c2", "#2f7fa4", "#e8fbf4"], dusk: ["#a4617f", "#4a3370", "#ffcfae"], night: ["#27376f", "#141842", "#8fa3d8"]};
/** The sign of a match, in pixels, as `.marks > .match` in world.css has it. */
const SIGN = {w: 72, h: 36};
export type Scene = {
  camera: Camera; view: View; /** Leaves out names and what is said, for pictures that show whether everybody can be seen without. */ unnamed?: boolean; /** Shows drinks and popcorn in the hands, and lets no snow fall on a face. */ portrait?: boolean; /** Where the header ends. */ top: number; /** Buttons and texts of the page that lie over the map. */ panels: Box[]; steps: Steps; park: Panorama; islands: Map<string, Island>; overview: Overview; focus: string | null;
  people: Map<string, Tracked> | undefined; /** Those on the other islands in sight. */ others: Map<string, Crowd>; places: Places; now: number; time: number; still: boolean; chosen: string | null; art: Art; /** Set while the park is decorated for Christmas. */ christmas: Decorations | null; zone: number; overlays: Overlays; speech: Line[]; /** What lies in the zone for whoever comes next. */ ground: Left[]; /** Set while shadows are made at the lighthouse. */ cloud: Cloud | null; /** Programs that are being summoned. */ summons: Summon[]; /** Who takes the exam at the entrance. */ exams: Show | null; /** What is not as the map has it. */ things: Thing[]; magic: Magic; chatter: Chatter; /** Who has a bubble. */ talking: Set<string>; /** Where the text about two residents was put, so that it does not jump about. */ kept: Map<string, number>; /** What lights up the sky: over the whole map, but under what is said. */ lights: () => void;
};
export type Spot = {id: string; cell: string; plays: boolean; /** On the way to another cell. */ walks?: boolean; x: number; y: number; size: number; /** The side on which it carries something: 1 is the right, -1 the left. */ holds?: number; /** The name goes over the head, as the table is in front of the feet. */ over: boolean; /** It does something with somebody. */ acts: boolean; posture: Posture; /** How far it has walked, in the units of the cell art. */ gone: number; fishing?: Fishing["phase"]};
export type Drawn = {/** The island is not there yet. */ waiting?: boolean; residents: number; /** How many are drawn on each of the other islands. */ others?: Map<string, number>; /** Where everybody is in the park, also beyond the edge of the screen. */ feet: Map<string, At>; hidden: Map<string, number>; spots: Spot[]; /** Heads and names, which nothing else may cover. */ busy: Box[]; tags: (Box & {id: string; plays: boolean})[]; bubbles: (Box & {by: string; /** From the bubble to whoever speaks. */ tail?: number})[]; /** What a bubble leaves free as long as it finds a place. */ firm: (Box & {kind: string})[]};

function nearSea(c: CanvasRenderingContext2D, {camera, view, time, overview}: Scene, unit: number) {
  const [top, low, crest] = SEA[overview.sky];
  const fill = c.createLinearGradient(0, 0, 0, view.h);
  fill.addColorStop(0, top); fill.addColorStop(1, low);
  c.fillStyle = fill;
  c.fillRect(0, 0, view.w, view.h);
  // From far away there are fewer and larger waves.
  const gap = 210 * unit * 2 ** Math.max(0, Math.round(Math.log2(0.3 / unit / camera.k)));
  c.strokeStyle = crest; c.lineCap = "round"; c.lineWidth = Math.max(1.5, 5 * unit * camera.k);
  const [left, up] = [camera.x - view.w / 2 / camera.k, camera.y - view.h / 2 / camera.k];
  c.globalAlpha *= 0.4;
  c.beginPath();
  for (let row = Math.floor(up / gap); row * gap < up + view.h / camera.k + gap; row++) for (let col = Math.floor(left / gap) - 1; col * gap < left + view.w / camera.k + gap; col++) {
    const n = row * 57 + col;
    const [x, y] = toScreen(camera, view, [(col + noise(n)) * gap + Math.sin(time * 0.5 + n) * gap * 0.06, (row + noise(n + 9)) * gap]);
    const w = (0.1 + 0.12 * noise(n + 5)) * gap * camera.k;
    c.moveTo(x - w, y); c.quadraticCurveTo(x - w / 2, y - w * 0.32, x, y); c.quadraticCurveTo(x + w / 2, y - w * 0.32, x + w, y);
  }
  c.stroke();
}

export type Body = {one: Tracked; x: number; y: number; cell: string; row: number; posture: Posture; plays: boolean; left: boolean; gone: number; /** Set while it does something with somebody. */ act?: Played; /** Set while it fishes; the float is where the water is, for those who sit by it. */ fishing?: Fishing & {float?: At}; /** Presents that lie beside it, and one that it gives or opens. */ beside: number; /** Somebody stands where its presents would lie. */ crowded?: boolean; present?: {at: number; present: Present; other?: Body}; /** It takes something from the ground. */ takes?: boolean; /** It puts something down there. */ puts?: boolean; /** What it has just bought or sold, held up. */ deal?: {at: number; deal: Deal}; /** What it has just treated the others to, held up. */ treat?: {at: number; treat: Treat}; /** It has a bowl of soup before its chest. */ soup?: boolean; /** It does something with somebody without leaving its bath, or with somebody in one. */ meets?: boolean; /** How large its seat shows a head. */ big?: number; /** Set while it is behind the window of the cottage: how much smaller it is there. */ kept?: number};

function postureOf(doing: string, seat: Seat | null, talks: boolean): Posture {
  if (seat?.kind === "skate" || seat?.kind === "sled") return seat.kind;
  if (seat && isBath(seat.kind)) return seat.kind;
  if (doing === "playing") return seat?.view ?? "sit";
  if (doing === "rest") return "sleep";
  if (seat?.view === "back") return seat.kind === "stand" ? "away" : "awaysit";
  if (doing === "sit") return !seat || ["stand", "ground", "press", "editor"].includes(seat.kind) ? "ground" : "sit";
  return talks ? "talk" : "stand";
}

/** Where everybody is: at a place of their own, or on the way between two. */
function bodies({people, places, now, still, talking}: Scene, site: Site, cells: Map<string, Cell>, hidden: Map<string, number>): Body[] {
  const list: Body[] = [];
  const captives = [...people?.values() ?? []].filter(({held}) => held);
  for (const one of people?.values() ?? []) {
    const pose = poseAt(one, now);
    const cell = pose && cells.get(pose.cell);
    if (!pose || !cell || pose.do === "inside") continue;
    if (one.held) {
      const n = captives.indexOf(one);
      if (n >= AT_WINDOW) { hidden.set(cell.id, (hidden.get(cell.id) ?? 0) + 1); continue; }
      const place = atWindow(n, captives.length), [x, y] = pointIn(site, cell, place.x, place.y);
      list.push({one, x, y, cell: cell.id, row: cell.row, posture: "stand", plays: false, left: false, gone: 0, beside: 0, kept: place.k});
      continue;
    }
    const start = `${site.id}/${cell.id}` === COTTAGE ? DOOR : {x: 0, y: -40};
    const next = pose.to && cells.get(pose.to.cell);
    const fishing = (pose.do === "stand" || pose.do === "sit") && fishingSeats(site.id, cell.id).length ? fishingAt(one, now) : null;
    const seat = places.of(one.id, cell.id, fishing ? "fish" : pressAt(one, site.id, cell.id) ?? pose.do);
    const goal = next && places.of(one.id, next.id, pressAt(one, site.id, next.id) ?? "stand");
    const beside = one.gifts || one.present ? besideAt(one, people!.values(), now) : 0;
    if (!seat && !goal) { hidden.set(cell.id, (hidden.get(cell.id) ?? 0) + 1); continue; }
    if (fishing) {
      const spot = seat?.kind === "fish" ? seat as FishingSeat : null;
      const caught = fishing.phase === "caught";
      const [x, y] = pointIn(site, cell, seat?.x ?? 0, (seat?.y ?? -40) - (caught && spot ? spot.rise : 0));
      list.push({one, x, y, cell: cell.id, row: cell.row, posture: caught ? one.kind === "human" ? "stand" : fishing.at > HIGH + 0.3 && !still ? "self" : "cheer" : spot?.pose ?? "stand", plays: false, left: seat?.flip ?? false, gone: 0, beside, fishing: {...fishing, float: spot ? pointIn(site, cell, ...spot.float) : undefined}});
      continue;
    }
    if (!next || still) {
      const [x, y] = pointIn(site, cell, seat?.x ?? 0, seat?.y ?? -40);
      list.push({one, x, y, cell: cell.id, row: cell.row, posture: postureOf(pose.do, seat, talking.has(one.id)), plays: pose.do === "playing", left: seat?.flip ?? false, gone: 0, beside, big: seat?.scale});
      continue;
    }
    const step = along(way({...cell, x: seat?.x ?? start.x, y: seat?.y ?? start.y}, {...next, x: goal?.x ?? 0, y: goal?.y ?? -40}, places.laneOf(one.id, cell.id, next.id)), pose.to!.gone);
    const [x, y] = pointIn(site, {col: 0, row: 0}, step.at[0] - TILE.w / 2, step.at[1] - TILE.h);
    list.push({one, x, y, cell: pose.to!.gone > 0.5 ? next.id : cell.id, row: Math.min(site.rows - 1, Math.max(0, Math.ceil((step.at[1] - 4) / TILE.h) - 1)), posture: "walk", plays: false, left: step.left, gone: step.gone, beside: 0});
  }
  return list;
}

/** Something on the ground, and who puts it down or takes it if that can be seen. */
type Found = {one: Left; now: LeftNow; x: number; y: number; row: number; by?: Body; /** It lies before everybody. */ front: boolean};

/** Where things lie when every place of a cell is taken: in front of everybody, and to the right first, as the board with the boats covers the left, and above the planks of a pier. As many as a cell can have at once. */
const FRONT: At[] = [[0, -26], [105, -26], [190, -26], [-105, -58], [-190, -92]];
/** Things on the ground take a standing place, so that nobody stands on them. Once in front they stay there. */
function found({ground, places, people, now, kept, still}: Scene, site: Site, cells: Map<string, Cell>, all: Body[]): {list: Found[]; told: Shared[]} {
  const list: Found[] = [], told: Shared[] = [];
  for (const one of ground) {
    const cell = cells.get(one.cell), seen = leftAt(one, now), coming = nearAt(one, now, still);
    if (!cell || !seen && !coming) continue;
    const key = `left ${one.id}`, seat = kept.has(key) ? null : places.of(key, cell.id, "stand");
    if (!seat && !kept.has(key)) {
      const used = ground.flatMap((other) => other.cell === one.cell ? kept.get(`left ${other.id}`) ?? [] : []);
      kept.set(key, Math.max(0, FRONT.findIndex((_, n) => !used.includes(n))));
    }
    const [x, y] = pointIn(site, cell, ...seat ? [seat.x, seat.y] as At : FRONT[kept.get(key)!]);
    const free = (who?: string) => all.find((body) => body.one.id === who && body.cell === cell.id && body.posture !== "walk" && !body.plays && !body.act && !body.fishing && !body.present);
    const taker = coming ? free(one.taken!.by) : undefined;
    if (taker) {
      const unit = unitOf(site), aside = 92 * FIGURE * unit;
      const taken = (at: number) => all.some((other) => other !== taker && Math.hypot(other.x - at, other.y - y) < aside * 0.7);
      // The lid flies to the right, so the left is the better side.
      const outside = x - aside < pointIn(site, cell, -195, 0)[0];
      const goal: At = [outside || taken(x - aside) && !taken(x + aside) ? x + aside : x - aside, y - 2 * unit];
      const {near, walks, back} = coming!, way = [goal[0] - taker.x, goal[1] - taker.y];
      const gone = (back ? 1 - near : near) * Math.hypot(way[0], way[1]) / unit;
      Object.assign(taker, {x: taker.x + way[0] * near, y: taker.y + way[1] * near, row: cell.row, posture: walks ? "walk" : "stand", gone: walks ? gone : 0, left: walks ? way[0] < 0 !== back : x < goal[0]});
    }
    if (!seen) continue;
    const who = seen.phase === "put" ? one.by : one.taken?.by, by = seen.phase === "put" ? free(who) : seen.phase === "taken" ? taker : undefined;
    list.push({one, now: seen, x, y, row: cell.row, by, front: !seat});
    if (seen.phase === "lies") continue;
    const thing = one.item && nameOf(one.item) || "一份禮物", name = people?.get(who!)?.name, giver = people?.get(one.by)?.name;
    if (by && seen.phase === "put" && seen.at < LANDS + 0.8 && by.posture === "stand") Object.assign(by, {posture: by.one.kind === "human" ? "talk" : "reach", left: x < by.x});
    if (by && seen.phase === "put" && seen.at < LANDS + 0.8) by.puts = true;
    if (by && seen.phase === "taken") {
      by.takes = true;
      if (by.posture === "stand" && by.one.kind !== "human") by.posture = seen.at < HIGH ? "cheer" : "self";
    }
    if (seen.phase === "taken" && one.wrapped && seen.at < OPENS) continue;
    told.push({row: cell.row, x: by?.x ?? x, y: by?.y ?? y, id: `${one.id}${seen.phase}`, shown: 1, text: seen.phase === "put" ? `${name ?? "有人"}把${thing}留給下一位。` : `${name ?? "有人"}撿到${giver ? `${giver}留下的` : ""}${thing}！`});
  }
  return {list, told};
}

/** Puts those side by side who pulled together, and answers what to tell about every catch. */
function catches(all: Body[], unit: number): Shared[] {
  const told: Shared[] = [];
  for (const body of all) {
    const {one, fishing} = body;
    // A helper has handed the catch over by now.
    if (!fishing?.caught) continue;
    const {item, cm, with: other, t} = fishing.caught;
    const helper = other ? all.find((two) => two.one.id === other && two.fishing?.caught && two.cell === body.cell) : undefined;
    // The one with the float has it on the line.
    const second = helper && (Boolean(helper.fishing!.float) === Boolean(fishing.float) ? helper.one.id < one.id : Boolean(helper.fishing!.float));
    if (second) continue;
    if (helper) {
      const step = 170 * FIGURE * unit * (body.left ? 1 : -1);
      const taken = all.some((two) => two !== body && two !== helper && two.row === body.row && Math.hypot(two.x - body.x - step, two.y - body.y) < Math.abs(step) * 0.7);
      const apart = taken ? -step : step;
      Object.assign(helper, {x: body.x + apart, y: body.y, fishing: {...helper.fishing!, caught: undefined}});
    }
    const long = cm ? ` ${cm} 公分的` : "";
    told.push({row: body.row, x: body.x, y: body.y, id: `${one.id}${t}`, shown: 1, text: `${one.name}${helper ? `和${helper.one.name}一起` : ""}釣到${long}${nameOf(item) ?? "奇怪的東西"}！`});
  }
  return told;
}

/** Presents are larger than life, to be seen on a phone. */
const BOX = 1.4;
/** Where presents lie: behind the back, away from the legs, or in front if somebody is there. */
function lyingAt({x, y, left, posture, crowded}: Body, size: number): At {
  const side = left ? 1 : -1, low = posture === "sit" ? 34 : 4;
  return crowded ? [x + side * 62 * size, y + (low + 34) * size] : [x + side * 108 * size, y + (low + 8) * size];
}
const wrapOf = ({one}: Body, nth: number) => wrapFor(MAIN[one.color % MAIN.length], one.id.charCodeAt(one.id.length - 1) + nth);

/** Who gives or opens a present, and what to tell about it. */
function presents(all: Body[], now: number, size: number): Shared[] {
  const told: Shared[] = [];
  const byID = new Map(all.map((body) => [body.one.id, body]));
  for (const body of all) if (body.beside || body.one.present) {
    const [x, y] = lyingAt(body, size);
    body.crowded = all.some((other) => other !== body && Math.abs(other.x - x) < 70 * size && Math.abs(other.y - y) < 60 * size);
  }
  for (const body of all) {
    const seen = body.posture === "walk" || body.plays || body.act || body.fishing ? null : presentAt(body.one, now);
    if (!seen) continue;
    const {present, at} = seen, found = byID.get(present.with);
    const other = present.do === "give" && found?.posture === "walk" ? undefined : found;
    body.present = {...seen, other};
    const thing = present.item && nameOf(present.item) || "一份禮物";
    if (present.do === "give" && !other) {
      if (body.posture === "stand") body.posture = body.one.kind === "human" ? "talk" : "reach";
      told.push({row: body.row, x: body.x, y: body.y, id: `${body.one.id}${present.t}`, shown: 1, text: `${body.one.name}送出${thing}。`});
    } else if (present.do === "give") {
      if (at < LANDS + 0.8 && body.posture === "stand") Object.assign(body, {posture: body.one.kind === "human" ? "talk" : "reach", left: other!.x < body.x});
      told.push({row: body.row, x: (body.x + other!.x) / 2, y: Math.min(body.y, other!.y), id: `${body.one.id}${present.t}`, shown: 1, text: `${body.one.name}把${thing}${other!.one.asleep ? "輕輕放在" : "送到"}${other!.one.name}身邊。`});
    } else if (at > OPENS) {
      if (body.posture === "stand" && body.one.kind !== "human") body.posture = at < HIGH ? "cheer" : "self";
      told.push({row: body.row, x: body.x, y: body.y, id: `${body.one.id}${present.t}`, shown: 1, text: `${body.one.name}打開${other ? `${other.one.name}送的` : ""}禮物，是${thing}！`});
    }
  }
  return told;
}

/** Who has just bought or sold something, and what to tell about it. */
function deals(all: Body[], now: number): Shared[] {
  const told: Shared[] = [];
  for (const body of all) {
    const seen = body.posture === "walk" || body.plays || body.act || body.fishing || body.present ? null : dealAt(body.one, now);
    if (!seen) continue;
    body.deal = seen;
    if (body.posture === "stand" && body.one.kind !== "human") body.posture = seen.at < HIGH ? "cheer" : "self";
    told.push({row: body.row, x: body.x, y: body.y, id: `${body.one.id}${seen.deal.t}`, shown: 1, text: dealWords(body.one.name, seen.deal)});
  }
  return told;
}

/** Who has just treated everybody around, and what to tell about it. */
function treats(all: Body[], now: number): Shared[] {
  const told: Shared[] = [];
  for (const body of all) {
    const seen = body.posture === "walk" || body.plays || body.act || body.fishing || body.present || body.deal ? null : treatAt(body.one, now);
    if (!seen) continue;
    body.treat = seen;
    if (body.posture === "stand" && body.one.kind !== "human") body.posture = seen.at < HIGH ? "cheer" : "self";
    told.push({row: body.row, x: body.x, y: body.y, id: `${body.one.id}${seen.treat.t}`, shown: 1, text: treatWords(body.one.name, seen.treat)});
  }
  return told;
}

/** Gives a bowl to those who have soup and nothing else to do with their hands. */
function bowls(all: Body[], now: number) {
  for (const body of all) {
    if (!["stand", "talk", "sit", "ground"].includes(body.posture) || body.plays || body.act || body.fishing || body.present || body.deal || body.treat || body.takes || !hasSoup(body.one, now)) continue;
    body.soup = true;
    if ((body.posture === "stand" || body.posture === "talk") && body.one.kind !== "human") body.posture = "self";
  }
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

/** An island with its residents. Names and all that is said are left out when it is `beside` the one in focus. */
function near(c: CanvasRenderingContext2D, sprites: Sprites, scene: Scene, ratio: number, site: Site, island: Island, detail: number, beside = false): Drawn {
  const {camera, view, art, time, still, chosen} = scene;
  const unit = unitOf(site);
  const hidden = new Map<string, number>();
  const cells = new Map(island.cells.map((cell) => [cell.id, cell]));
  const foot = footOf(site);
  const [w, h] = [site.cols * TILE.w, site.rows * TILE.h];
  put(c, scene, ratio, `${site.id}/ground`, foot, unit, [-w / 2 - 90, -h - 90, w + 180]);
  const exam = examinees(scene, site, cells), all = [...bodies(scene, site, cells, hidden), ...exam.list];
  const shares = [...pairs(all, scene, site, unit), ...catches(all, unit), ...presents(all, scene.now, FIGURE * unit), ...deals(all, scene.now), ...treats(all, scene.now), ...scene.cloud ? atLamp(all, scene.cloud, site, cells, scene.now, still) : []];
  const {list: ground, told} = found(scene, site, cells, all);
  bowls(all, scene.now);
  const booth = scene.summons.length ? summonedAt(island.cells) : undefined;
  const spells = booth ? scene.summons.slice(0, MOST).flatMap((one) => {
    const seat = scene.places.of(`summon ${one.id}`, booth.id, "stand");
    return seat ? [{one, at: pointIn(site, booth, seat.x, seat.y), spell: spellAt(one, scene.now, still)}] : [];
  }) : [];
  scene.places.settle();
  const props = [...shares, ...told, ...exam.told];
  const lifted: Box[] = [];
  const drawn: Drawn = {residents: all.length, feet: new Map(all.map(({one, x, y}) => [one.id, [x, y]])), hidden, spots: [], busy: [], tags: [], bubbles: [], firm: []};
  const scale = FIGURE * unit * camera.k;
  const size = 335 * scale;
  const over = new Map(island.cells.map((cell) => [cell.id, scene.overlays(site.id, scene.zone, cell.id)]));
  const tops: Box[] = [];
  const shows = new Set(scene.overview.islands.find(({id}) => id === site.id)?.zones.find(({zone}) => zone === scene.zone)?.tables?.flatMap((table) => isOn(table) ? [table.cell] : []));
  const stand = (body: Body) => {
    const {one, x, y, cell, posture, plays, left, gone, act} = body;
    const [px, py] = toScreen(camera, view, [x, y]);
    if (px < -size || py < -10 || px > view.w + size || py > view.h + size) return;
    if (body.kept) return void drawn.spots.push({id: one.id, cell, plays: false, x: px, y: py, size: size * body.kept, over: false, acts: false, posture, gone: 0});
    const phase = one.id.charCodeAt(one.id.length - 1);
    const duty = dutyOf(one);
    const parts = one.kind === "ai" && !duty ? one.look : undefined;
    const item = carriedBy(body, scene.now, scene.portrait) ?? undefined;
    // An avatar takes over the color of the clothes, as at the table of the match.
    const who = {kind: plays ? "avatar" : one.kind, color: plays && parts ? clothesColor(parts) : MAIN[one.color % MAIN.length], dressed: parts && !plays ? dressed(parts, [...one.wears === "hat" ? ["hat" as const] : [], ...body.fishing || item ? ["hand" as const] : []], Boolean(item)) : undefined, item};
    const figure = (frame: number, x: number, y: number, flip: boolean) => {
      if (!duty || !sprites.drawStaff(c, duty, posture, frame, x, y, scale, flip, ratio, item)) sprites.draw(c, who, posture, frame, x, y, scale, flip, ratio);
    };
    const bob = still || posture !== "stand" ? 0 : Math.sin(time * 2.2 + phase) * size * 0.01;
    // Skaters glide to and fro, facing where they go.
    const turn = time * 0.45 + phase;
    const glide = posture === "skate" && !still ? Math.sin(turn) * size * 0.32 : 0;
    if (isBath(posture)) {
      const looks = scene.talking.has(one.id) || !still && Math.floor(time / 5 + phase) % 4 === 0;
      const spot = bathe(c, posture, {at: [px, py], scale, big: body.big, left, sky: scene.overview.sky, still, time: time + phase}, duty ? OCTOPUS : buildOf(body), (x, y) => {
        figure(looks ? 1 : 0, x, y, left);
        c.save(); c.translate(x, y); wear(c, body, scale); c.restore();
      });
      drawn.spots.push({id: one.id, cell, plays, x: px, ...spot, over: false, acts: Boolean(body.present), posture, gone});
      return;
    }
    if (act) {
      c.save(); c.translate(px, py - act.up * scale); c.rotate(act.turn); c.scale(1 + act.squash, 1 - act.squash);
      figure(act.frame, 0, 0, left);
      wear(c, body, scale);
      c.restore();
      drawn.spots.push({id: one.id, cell, plays, x: px, y: py, size, holds: duty?.gear && (left ? -1 : 1), over: false, acts: true, posture, gone});
      return;
    }
    const frame = posture === "walk" ? Math.floor(gone / (96 * FIGURE) * STEPS) % STEPS : still ? 0 : posture === "talk" ? Math.floor(time * 3 + phase) % 2 : plays ? Number(Math.floor(time / 4 + phase) % 3 === 0) : 0;
    figure(frame, px + glide, py + bob, glide ? Math.cos(turn) < 0 : left);
    c.save(); c.translate(px + glide, py + bob); wear(c, body, scale); c.restore();
    if (body.soup) bowl(c, [px, py], scale, left, posture, still ? 0 : time + phase);
    const {fishing} = body;
    const float = fishing?.float && toScreen(camera, view, fishing.float);
    if (fishing && fishing.phase !== "caught") rod(c, [px, py], scale, left, fishing, still ? 0 : time + phase, posture, float);
    if (fishing?.caught) {
      lifted.push(heldUp(c, [px, py], scale, fishing.caught, fishing.at, still, {top: scene.top, w: view.w}, float));
    }
    if (body.deal) lifted.push(heldUp(c, [px, py], scale, {item: body.deal.deal.item}, body.deal.at, still, {top: scene.top, w: view.w}));
    if (body.treat) lifted.push(heldUp(c, [px, py], scale, {item: body.treat.treat.item}, body.treat.at, still, {top: scene.top, w: view.w}));
    drawn.spots.push({id: one.id, cell, plays, x: px + glide, y: py, size, holds: duty?.gear && ((glide ? Math.cos(turn) < 0 : left) ? -1 : 1), over: posture === "front", walks: posture === "walk", acts: fishing?.phase === "caught" || Boolean(body.present) || Boolean(body.takes) || Boolean(body.deal) || Boolean(body.treat), posture, gone, fishing: fishing?.phase});
  };
  const lay = (body: Body) => {
    const {x, y, left, beside, present: seen} = body;
    const [px, py] = toScreen(camera, view, [x, y]), at = toScreen(camera, view, lyingAt(body, FIGURE * unit)), side = left ? 1 : -1;
    // One that is being opened lies nearest, so the others make room.
    if (beside) pile(c, [at[0] + (seen?.present.do === "open" ? side * 66 * BOX * scale : 0), at[1]], scale * BOX, beside, (n) => wrapOf(body, n), side);
    if (!seen) return;
    const {present, other} = seen;
    if (present.do === "give" && !other) return offered(c, [px - side * 92 * scale, py - 84 * scale], scale * BOX, present, wrapOf(body, 0));
    if (present.do === "give") return flying(c, [px - side * 80 * scale, py - 90 * scale], toScreen(camera, view, lyingAt(other!, FIGURE * unit)), scale * BOX, present, wrapOf(other!, other!.beside), seen.at, still);
    opening(c, at, scale * BOX, wrapOf(body, beside), seen.at, still);
    if ((seen.at > OPENS || still) && present.item) lifted.push(heldUp(c, [px, py + (isBath(body.posture) ? sunk(body.posture, dutyOf(body.one) ? OCTOPUS : buildOf(body), body.big) * scale : 0)], scale, {item: present.item, cm: present.cm}, seen.at - OPENS + 0.8, still, {top: scene.top, w: view.w}, at));
  };
  const resting: At[] = [];
  const leave = ({one, now: {phase, at}, x, y, by}: Found) => {
    const spot = toScreen(camera, view, [x, y]), big = scale * BOX, wrap = wrapFor("#fff8e6", [...one.id].reduce((sum, char) => sum + char.charCodeAt(0), 0));
    const hands = by && toScreen(camera, view, [by.x, by.y]);
    if (lies({phase, at}, still)) {
      lying(c, spot, big, one, wrap);
      lifted.push({x: spot[0] - 50 * big, y: spot[1] - 78 * big, w: 100 * big, h: 84 * big, weight: 5});
      resting.push(spot);
      return;
    }
    if (phase === "put") return hands && flying(c, [hands[0], hands[1] - 90 * scale], spot, big, one, wrap, at, still);
    if (one.wrapped) opening(c, spot, big, wrap, at, still);
    const after = one.wrapped ? at - OPENS : at;
    if (hands && one.item && (still || after > 0)) lifted.push(heldUp(c, hands, scale, {item: one.item, cm: one.cm}, after, still, {top: scene.top, w: view.w}, spot));
  };
  const conjure = (one: Summon, at: At, spell: Spell) => {
    const [x, y] = toScreen(camera, view, at);
    scene.magic.ground(c, spell, [x, y], scale, ratio);
    sprites.drawRising(c, {kind: "ai", color: MAIN[one.color % MAIN.length], dressed: one.look && dressed(one.look)}, spell.body, spell.whole, x, y, scale, ratio);
    scene.magic.smoke(c, spell, [x, y], scale, ratio);
  };
  /** Below the window of the cottage, while somebody is in it. */
  let under: At | null = null;
  for (let row = 0; row < site.rows; row++) {
    const line = island.cells.filter((cell) => cell.row === row);
    for (const cell of line) {
      const at = pointIn(site, cell, 0, 0);
      if (art.has(site.id, cell.id)) { place(c, scene, ratio, site, cell, at, unit); continue; }
      const [x, y] = toScreen(camera, view, at);
      label(c, `${cell.things.join("、")}（佔位圖）`, x, y - 150 * unit * camera.k, Math.max(8, 18 * unit * camera.k), false);
    }
    for (const cell of line) overlay(c, scene, site, cell, over.get(cell.id)?.behind);
    const lamp = scene.cloud && site.id === LIGHTHOUSE && line.find(({id}) => id === TOP);
    if (lamp) tops.push(...paintCloud(c, scene, scene.cloud!, site, lamp, scene.overview.sky));
    const tables = line.flatMap((cell) => {
      const table = art.tableOf(site.id, cell.id);
      if (!table) return [];
      const state = all.some((body) => body.plays && body.cell === cell.id) ? "playing" : "empty";
      const [left, top] = toScreen(camera, view, pointIn(site, cell, -115, table.y - 125));
      tops.push({x: left, y: top, w: 230 * unit * camera.k, h: 105 * unit * camera.k, weight: 10});
      if (shows.has(cell.id)) { const {at, shift} = art.signOf(site.id, cell.id), [x, y] = toScreen(camera, view, pointIn(site, cell, ...at)); tops.push({x: x + shift[0] - SIGN.w / 2, y: y + shift[1], w: SIGN.w, h: SIGN.h, weight: 10}); }
      // Those behind the table come before it, those beside it after it: they reach over its edge.
      return [{y: pointIn(site, cell, 0, table.y - 60)[1], draw: () => void put(c, scene, ratio, `table/${table.variant}-${state}`, pointIn(site, cell, 0, table.y), unit, [-130, -152, 260])}];
    });
    const magic = booth?.row === row ? spells.map(({one, at, spell}) => ({y: at[1] - 1, draw: () => conjure(one, at, spell)})) : [];
    const kept = all.filter((body) => body.row === row && body.kept), cottage = kept.length ? cells.get(kept[0].cell)! : null;
    const pane = cottage && pointIn(site, cottage, PANE.x, PANE.y + PANE.h / 2 + 10);
    if (pane) under = toScreen(camera, view, pane);
    const locked = cottage ? [{y: pointIn(site, cottage, 0, DOOR.y - 14)[1], draw: () => {
      const [x, y] = toScreen(camera, view, pointIn(site, cottage, PANE.x, PANE.y));
      behindBars(c, x, y, unit * camera.k, scene.overview.sky, () => kept.forEach(({one, x: at, y: foot, kept: smaller}, n) => {
        const [px, py] = toScreen(camera, view, [at, foot]), k = scale * smaller!, bob = still ? 0 : Math.sin(time * 1.6 + n * 2) * 3 * k, duty = dutyOf(one);
        if (!duty || !sprites.drawStaff(c, duty, "stand", 0, px, py + bob, k, false, ratio)) sprites.draw(c, {kind: one.kind, color: MAIN[one.color % MAIN.length], dressed: one.look && !duty ? dressed(one.look) : undefined}, "stand", 0, px, py + bob, k, false, ratio);
      }));
      kept.forEach(stand);
    }}] : [];
    const figures = all.filter((body) => body.row === row && !body.kept).map((body) => ({y: body.y, draw: () => stand(body)}));
    const shared = props.flatMap(({row: at, x, y, front, draw}) => at !== row || !draw ? [] : [{y: y + (front ? 1e6 : 0.01), draw: () => { const [px, py] = toScreen(camera, view, [x, y]); c.save(); c.translate(px, py); c.scale(scale, scale); draw(c); c.restore(); }}]);
    const gifts = all.filter((body) => body.row === row && (body.beside || body.present)).map((body) => ({y: body.y + 46 * FIGURE * unit, draw: () => lay(body)}));
    const things = ground.filter((one) => one.row === row).map((one) => ({y: one.y + (one.front ? 30 * unit : one.now.phase === "lies" ? 0 : 46 * FIGURE * unit), draw: () => leave(one)}));
    const fronts = exam.list.some((body) => body.row === row) ? desks(c, scene, ratio, site, cells, unit) : [];
    [...tables, ...locked, ...magic, ...fronts, ...figures, ...shared, ...gifts, ...things].sort((a, b) => a.y - b.y).forEach(({draw}) => draw());
    for (const cell of line) overlay(c, scene, site, cell, over.get(cell.id)?.front);
  }
  if (beside) return drawn;
  if (art.weatherOf(site.id) === "snow" || scene.christmas && !still) snowfall(c, scene, foot, w * unit, h * unit, scene.portrait ? drawn.spots.map(faceOf) : []);
  drawn.busy = [...drawn.spots.map(({x, y, size, plays}) => ({x: x - size * 0.22, y: y - size * 0.8, w: size * 0.44, h: size * 0.4, weight: plays ? 8 : 1})), ...tops, ...lifted];
  const boards = art.clearOf(site.id, "pier").flatMap(([x, y, w, h]): Box[] => { const pier = cells.get("pier"); if (!pier) return []; const [left, top] = toScreen(camera, view, pointIn(site, pier, x, y)); return [{x: left, y: top, w: w * unit * camera.k, h: h * unit * camera.k}]; });
  const words: Box[] = [];
  spells.forEach(({one, at, spell}, n) => {
    const [x, y] = toScreen(camera, view, at), size = Math.max(10, 10.5 * unit * camera.k), rest = n === spells.length - 1 ? scene.summons.length - spells.length : 0;
    const text = `${one.name}・${spell.says}${rest ? `（還有 ${rest} 個）` : ""}`;
    c.font = `700 ${size}px "Octo Sans", sans-serif`;
    const w = c.measureText(text).width + size, box = {x: x - w / 2, y: y - 316 * scale - size * 1.6, w, h: size * 1.6, weight: 8};
    for (const other of words) if (overlap(box, other) > 0) box.y = other.y - box.h - 2;
    words.push(box);
    label(c, text, x, box.y, size, spell.whole);
    boards.push(box); drawn.busy.push(box, {x: x - 130 * scale, y: y - 270 * scale, w: 260 * scale, h: 310 * scale, weight: 6});
  });
  const exams = wall(c, scene, site, cells, unit);
  boards.push(...exams); tops.push(...exams); drawn.busy.push(...exams);
  if (!scene.unnamed) tags(c, scene, drawn, detail, unit, boards, under);
  offers(c, scene, drawn, resting, detail, unit, scale, boards);
  above(c, scene);
  if (between(camera.k, scene.steps.park, scene.steps.island) > 0.95) {
    const boxes = (of: typeof art.clearOf, weight: number) => island.cells.flatMap((cell) => of(site.id, cell.id).map(([x, y, w, h]): Box => { const [left, top] = toScreen(camera, view, pointIn(site, cell, x, y)); return {x: left, y: top, w: w * unit * camera.k, h: h * unit * camera.k, weight}; }));
    const signs = boxes(art.lettersOf, 10), things = [...boxes(art.clearOf, 2), ...signs];
    const kinds = {head: drawn.spots.map((spot) => faceOf(spot)), board: tops, name: drawn.tags, sign: signs, held: lifted};
    drawn.firm = Object.entries(kinds).flatMap(([kind, list]) => list.map((box) => ({...box, kind})));
    // Speech finds its place around the captions, but never runs over their text.
    const write = captions(c, scene, drawn, props.filter(({text}) => text), size, things);
    if (!scene.unnamed) talk(c, scene, drawn, things);
    write();
  }
  return drawn;
}

/** Snow over the whole island; it hangs in the air for those who want no motion. */
function snowfall(c: CanvasRenderingContext2D, {camera, view, time, still}: Scene, foot: At, w: number, h: number, keep: Box[]) {
  const r = Math.max(1.4, w * 0.0014 * camera.k);
  c.fillStyle = "#ffffff";
  const before = c.globalAlpha;
  c.globalAlpha = before * 0.85;
  c.beginPath();
  for (let n = 0; n < 130; n++) {
    const p = ((still ? 0 : time * (0.035 + 0.03 * noise(n + 300))) + noise(n)) % 1;
    const [x, y] = toScreen(camera, view, [foot[0] + (noise(n + 90) - 0.5) * w * 1.06 + Math.sin(p * 9 + n) * w * 0.008, foot[1] - h * 1.15 + p * h * 1.2]);
    if (x < 0 || x > view.w || y < 0 || y > view.h || keep.some((box) => x > box.x && x < box.x + box.w && y > box.y && y < box.y + box.h)) continue;
    const size = r * (0.6 + noise(n + 500));
    c.moveTo(x + size, y); c.arc(x, y, size, 0, 7);
  }
  c.fill();
  c.globalAlpha = before;
}

/** Names under those who are close. Players and the staff are named from further away, and nothing covers the names of players. */
function tags(c: CanvasRenderingContext2D, scene: Scene, drawn: Drawn, detail: number, unit: number, boards: Box[], cottage: At | null) {
  const {camera, chosen} = scene;
  let lower = cottage?.[1] ?? 0;
  const text = Math.max(10, 10.5 * unit * camera.k);
  const before = c.globalAlpha;
  const rank = ({id, plays, walks}: Spot) => scene.people!.get(id)!.held ? 4 : plays ? 3 : id === chosen ? 2 : dutyOf(scene.people!.get(id)!) ? 1 : walks ? -1 : 0;
  const held = drawn.busy.slice(drawn.spots.length), faces = drawn.spots.map((spot) => ({id: spot.id, box: faceOf(spot)}));
  // Those in front come first, and whoever passes by comes last. A name that would cover another moves; one without any place is left to the list of the cell.
  const list = [...drawn.spots].reverse().sort((a, b) => rank(b) - rank(a) || (rank(a) === 4 ? a.x - b.x : 0)).flatMap((spot) => {
    const one = scene.people!.get(spot.id)!, early = spot.plays || Boolean(dutyOf(one) ?? one.held);
    if (!early && detail <= 0.45) return [];
    const secret = unnamed(one.held), name = secret ? underInquiry : titled(one, spot.plays && one.avatar ? one.avatar : one.name);
    const below = detail <= 0.45 || spot.plays || secret ? null : one.held ? heldWords(one.held) : isBath(spot.posture) ? null : busyWith(one, `${scene.focus}/${spot.cell}`, scene.overview.sky, Boolean(spot.walks));
    const size = {w: widthOf(c, name, text, below), h: heightOf(text, below)};
    if (one.held && cottage) {
      const box = {id: spot.id, plays: false, early, name, below, x: cottage[0] - size.w / 2, y: lower, ...size};
      lower += size.h + 3;
      drawn.tags.push(box);
      return [box];
    }
    const at = nameAt(spot, size, (box, first) => !drawn.tags.some((other) => overlap(box, other) > 0) && (spot.plays && first || !boards.some((board) => overlap(box, board) > 0)
      // Nobody's name goes over the face of somebody in front.
      && !drawn.spots.some((other) => other.y > spot.y + 2 && overlap(box, {x: other.x - other.size * 0.22, y: other.y - other.size * 0.78, w: other.size * 0.44, h: other.size * 0.34}) > box.w * box.h * 0.25)
      && (first || !held.some((other) => overlap(box, other) > 0) && !faces.some(({id, box: face}) => id !== spot.id && overlap(box, face) > face.w * face.h * 0.1))));
    if (!at) return [];
    const box = {id: spot.id, plays: spot.plays, early, name, below, ...at};
    drawn.tags.push(box);
    return [box];
  });
  for (const {id, plays, early, name, below, x, y, w} of list.reverse()) {
    c.globalAlpha = before * (early ? 1 : Math.min(1, (detail - 0.45) * 5));
    label(c, name, x + w / 2, y, text, id === chosen || plays, below);
  }
  c.globalAlpha = before;
  drawn.busy.push(...drawn.tags.map((box) => ({...box, weight: box.plays ? 8 : 3})));
}

/** Says of what lies there that anybody may have it, unless a name is in the way. */
function offers(c: CanvasRenderingContext2D, {camera}: Scene, drawn: Drawn, resting: At[], detail: number, unit: number, scale: number, boards: Box[]) {
  if (detail <= 0.45) return;
  const size = Math.max(10, 10.5 * unit * camera.k), before = c.globalAlpha, text = "給下一位";
  c.font = `700 ${size}px "Octo Sans", sans-serif`;
  const w = c.measureText(text).width + size;
  for (const [x, y] of resting) {
    const box = {x: x - w / 2, y: y + 18 * BOX * scale, w, h: size * 1.6, weight: 3};
    if ([...drawn.tags, ...boards].some((other) => overlap(box, other) > 0)) continue;
    c.globalAlpha = before * Math.min(1, (detail - 0.45) * 5);
    label(c, text, x, box.y, size, false);
    drawn.busy.push(box);
  }
  c.globalAlpha = before;
}

/** Tells what two residents do with each other, above their heads. */
function captions(c: CanvasRenderingContext2D, {camera, view, top, kept}: Scene, drawn: Drawn, props: Shared[], tall: number, things: Box[]): () => void {
  const texts: (() => void)[] = [];
  const size = Math.max(11.5, Math.min(16, view.w / 80));
  const before = c.globalAlpha;
  for (const {x: at, y: feet, text, id, shown, slim} of props) {
    const [px, py] = toScreen(camera, view, [at, feet]);
    if (px < 30 || px > view.w - 30 || py < top + 54 || py > view.h) continue;
    c.font = `700 ${size}px "Octo Sans", sans-serif`;
    // Rows of about the same length, so that no single word is left over.
    const whole = c.measureText(text).width;
    const across = whole / Math.ceil(whole / (size * (slim && view.w < 600 ? 10 : 15))) + size * 0.9;
    const rows = rowsOf(text, across, (part) => c.measureText(part).width);
    const w = Math.max(...rows.map((row) => c.measureText(row).width)) + size * 1.6;
    const h = (rows.length * 1.35 + 0.8) * size;
    const places = [0.2, 0.4, 0.65, 0.9].flatMap((up) => [0, -0.35, 0.35].map((aside) => ({x: Math.min(view.w - w - 8, Math.max(8, px - w / 2 + aside * w)), y: Math.max(top + 6, py - tall * (0.9 + up) - h), far: up * 60 + Math.abs(aside) * 70})));
    const best = bestSpot({w, h}, places, [...drawn.busy, ...things, ...drawn.bubbles.map((box) => ({...box, weight: 6}))], kept.get(id));
    kept.set(id, best);
    const {x, y} = places[best];
    texts.push(() => {
      c.globalAlpha = before * shown;
      c.fillStyle = "#231b3fd9"; c.beginPath(); c.roundRect(x, y, w, h, size); c.fill();
      c.font = `700 ${size}px "Octo Sans", sans-serif`; c.fillStyle = "#fffaf0"; c.textAlign = "center"; c.textBaseline = "alphabetic";
      rows.forEach((row, n) => c.fillText(row, x + w / 2, y + size * (1.4 + n * 1.35)));
      c.globalAlpha = before;
    });
    drawn.bubbles.push({by: "", x, y, w, h});
  }
  return () => texts.forEach((write) => write());
}

/** How much worse it is to cover this than the scenery, once a bubble has to cover something. */
const WORSE: Record<string, number> = {head: 40, board: 10, sign: 10, name: 5, held: 5};

/** Whoever speaks in sight gets a bubble. It covers nothing if it can; if not it gets shorter, then goes to the feet, and then covers the scenery and at last others, but never the face of its speaker. */
function talk(c: CanvasRenderingContext2D, scene: Scene, drawn: Drawn, things: Box[]) {
  const {view, top, panels, now, people} = scene;
  const size = Math.max(11.5, Math.min(16, view.w / 80));
  const spots = new Map(drawn.spots.map((spot) => [spot.id, spot]));
  const frame = {x: 8, y: top + 6, w: view.w - 16, h: view.h - top - 14};
  const far = (by: string) => {
    const spot = spots.get(by);
    return spot && inSight(spot, frame) && !panels.some((box) => overlap(box, faceOf(spot)) > 0) ? Math.hypot((spot.x - view.w / 2) / view.w, (spot.y - view.h / 2) / view.h) : null;
  };
  const weighed = drawn.firm.map((box) => ({...box, weight: WORSE[box.kind]}));
  const faces = weighed.filter(({kind}) => kind === "head"), scenery = [...things, ...weighed.filter(({kind}) => kind !== "head")];
  const taken: Box[] = drawn.bubbles.map((box) => ({...box, weight: 60}));
  const put = new Map<string, {title: string; rows: string[]; w: number; h: number; place: Place}>();
  const room = (line: Line, had?: number) => {
    const {name} = people!.get(line.by)!, title = line.kind === "whisper" ? `${name} 悄悄話 → ${people!.get(line.to ?? "")?.name ?? "同一格的人"}` : name;
    const pair = [line.by, line.to].flatMap((id) => { const spot = id && spots.get(id); return spot ? [{x: spot.x - spot.size * 0.2, y: spot.y - spot.size * 0.79, w: spot.size * 0.4, h: spot.size * 0.79}] : []; });
    const spot = spots.get(line.by)!, own = faceOf(spot), tag = drawn.tags.find(({id}) => id === line.by);
    const speaker: Speaker = {x: spot.x, y: spot.y, size: spot.size, foot: tag && !spot.over ? tag.y + tag.h : spot.y};
    c.font = `700 ${size}px "Octo Sans", sans-serif`;
    const measure = (part: string) => c.measureText(part).width, whole = rowsOf(line.text, size * 13, measure);
    const shapes = [whole, ...[2, 1].filter((most) => most < whole.length).map((most) => cut(whole, most, size * 13, measure))].map((rows) => ({
      rows, size: {w: Math.max(measure(title) * 0.8, ...rows.map(measure)) + size * 1.6, h: (rows.length * 1.35 + 1.1) * size + size * 0.9},
    }));
    const short = shapes.slice(-2);
    const step = (list: typeof shapes, places: (size: Try["size"]) => Place[], firm: Box[], soft: Box[]) => list.map((shape) => ({...shape, places: () => places(shape.size), firm, soft}));
    const within = (size: Try["size"]) => placesWithin(speaker, size, frame), all = [...drawn.firm, ...pair, ...taken, ...panels];
    const tries = [
      ...step(shapes, (size) => placesAround(speaker, size), all, things),
      ...step(shapes, (size) => placesLow(speaker, size), all, things),
      ...step(short, within, [own, ...faces, ...taken, ...panels], [...scenery, ...pair]),
      ...step(short, within, [own, ...taken, ...panels], [...scenery, ...pair, ...faces]),
      // Without this nobody would speak while captions are all around.
      ...put.size ? [] : step(short, within, [own], [...scenery, ...pair, ...faces, ...taken, ...panels]),
    ];
    const free = firstFree(tries, frame, had), at = free ?? had, found = at === undefined ? null : placeAt(tries, at);
    if (found && (free !== null || !overlap({...found.place, ...found.one.size}, own))) {
      const {one: {rows, size: {w, h}}, place} = found;
      put.set(line.id, {title, rows, w, h, place});
      taken.push(...bubbleBoxes(place, {w, h}));
    }
    return free;
  };
  const before = c.globalAlpha;
  for (const {line, from, until} of scene.chatter.now(scene.speech, now, far, room)) {
    const found = put.get(line.id);
    if (!found) continue;
    const {title, rows, w, h, place} = found, {x, y, root: [rx, ry], tip} = place;
    c.globalAlpha = before * (scene.still ? 1 : Math.min(1, (now - from) / FADE, (until - now) / FADE));
    c.fillStyle = line.kind === "whisper" ? "#e6dcff" : "#fff4dc";
    // The tail begins a little inside the bubble.
    const beside = ry > y + 1 && ry < y + h - 1, [ix, iy] = beside ? [Math.sign(rx - tip[0]) * 3, 0] : [0, Math.sign(ry - tip[1]) * 3], [ax, ay] = beside ? [0, size / 2] : [size / 2, 0];
    c.beginPath(); c.moveTo(rx + ix - ax, ry + iy - ay); c.lineTo(rx + ix + ax, ry + iy + ay); c.lineTo(...tip); c.fill();
    c.beginPath(); c.roundRect(x, y, w, h, size); c.fill();
    c.textAlign = "left"; c.textBaseline = "alphabetic";
    c.fillStyle = "#7353a6"; c.font = `400 ${size * 0.8}px "Octo Sans", sans-serif`; c.fillText(title, x + size * 0.8, y + size * 1.25);
    c.fillStyle = "#231b1e"; c.font = `700 ${size}px "Octo Sans", sans-serif`; rows.forEach((row, n) => c.fillText(row, x + size * 0.8, y + size * (2.55 + n * 1.35)));
    drawn.bubbles.push({by: line.by, x, y, w, h, tail: tailOf(place)});
  }
  c.globalAlpha = before;
}

/** What happens over the whole map, but under what is said. */
function above(c: CanvasRenderingContext2D, scene: Scene) {
  const {camera, view, top, park, art, now, still, overview, focus, steps} = scene, before = c.globalAlpha;
  const island = focus && between(camera.k, steps.park, steps.island) > 0.5 ? scene.islands.get(focus) ?? null : null;
  paintEvents(c, {camera, view, top, park, island, art, passing: island ? overview.passing : overview.passing?.filter(({id}) => id === "shower" || id === "meteor"), now, still, sky: overview.sky});
  c.globalAlpha = before;
  scene.lights();
}

/** A cell without its residents. It looks as usual until the picture of its state is there. */
function place(c: CanvasRenderingContext2D, scene: Scene, ratio: number, site: Site, cell: Cell, at: At, unit: number) {
  const name = `${site.id}/${cell.id}`, instead = insteadOf(scene.things, site.id, cell.id, scene.overview.sky), over = scene.christmas?.urlOf(name), box: [number, number, number] = [-225, -370, 450];
  if (!instead || !put(c, scene, ratio, instead, at, unit, box, scene.christmas?.urlOf(instead) ?? over)) put(c, scene, ratio, name, at, unit, box, over);
}

/** The land of an island as it is seen from afar, without its residents. */
function land(c: CanvasRenderingContext2D, scene: Scene, ratio: number, site: Site, island: Island) {
  const unit = unitOf(site), [w, h] = [site.cols * TILE.w, site.rows * TILE.h];
  put(c, scene, ratio, `${site.id}/ground`, footOf(site), unit, [-w / 2 - 90, -h - 90, w + 180]);
  for (const cell of [...island.cells].sort((a, b) => a.row - b.row)) if (scene.art.has(site.id, cell.id)) put(c, scene, ratio, `${site.id}/${cell.id}`, pointIn(site, cell, 0, 0), unit, [-225, -370, 450], scene.christmas?.urlOf(`${site.id}/${cell.id}`));
}

export function paint(c: CanvasRenderingContext2D, sprites: Sprites, ratio: number, scene: Scene): Drawn {
  const {camera, view, steps, park, islands, overview, focus, art} = scene;
  sprites.sky = overview.sky;
  art.frame(); scene.magic.frame();
  c.setTransform(ratio, 0, 0, ratio, 0, 0);
  c.globalAlpha = 1;
  if (park.sites.length) nearSea(c, scene, unitOf(park.sites[0]));
  // Ground, things and residents come together: nobody may stand on the sea.
  const arrived = (id: string, cells: Cell[]) => art.arrival(id, cells.map((cell) => cell.id), overview.sky, performance.now());
  const others = new Map<string, number>();
  for (const site of park.sites) {
    const island = islands.get(site.id);
    if (site.id === focus || !island || !meets(mapRect(site), seen(camera, view))) continue;
    const shown = arrived(site.id, island.cells);
    c.globalAlpha = scene.still && shown ? 1 : shown;
    if (!shown) continue;
    const crowd = scene.others.get(site.id);
    if (crowd) others.set(site.id, near(c, sprites, {...scene, ...crowd}, ratio, site, island, 0, true).spots.length);
    else land(c, scene, ratio, site, island);
  }
  c.globalAlpha = 1;
  const site = park.sites.find(({id}) => id === focus), island = site && islands.get(site.id);
  if (!site || !island) { above(c, scene); return {...NOTHING, others}; }
  paintBehind(c, {camera, view, top: scene.top, art, passing: overview.passing, now: scene.now, still: scene.still, sky: overview.sky}, site, island.cells);
  const shown = arrived(site.id, island.cells);
  if (!shown) { above(c, scene); return {...NOTHING, others, waiting: true}; }
  c.globalAlpha = scene.still ? 1 : shown;
  const drawn = near(c, sprites, scene, ratio, site, island, between(camera.k, steps.island, steps.cell));
  c.globalAlpha = 1;
  return {...drawn, others};
}
