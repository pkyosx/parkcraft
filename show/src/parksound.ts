import {boatAt} from "./grid/voyage.ts";
import type {Boats} from "./grid/voyage.ts";
import {ISLAND, PLACE, zoneShift} from "./grid/grid.ts";
import type {At, Grid} from "./grid/grid.ts";
import {positionOf} from "./grid/now.ts";
import type {Resident as Walker} from "./grid/now.ts";
import type {Spot as Dot, Zone} from "./grid/paint.ts";
import {sound} from "./sound.ts";
import type {Blend, Loop, Phase} from "./sound.ts";
import {between, toPark} from "./world/camera.ts";
import type {Camera, Steps, View} from "./world/camera.ts";
import type {Overview} from "./world/feed.ts";
import {TILE, cellRect} from "./world/map.ts";
import type {Island, Panorama} from "./world/map.ts";
import type {Tracked} from "./world/residents.ts";

/** The sounds of the islands, by the rules of sound/PARK.md. All distances are in places: one is as wide, or as deep, as a place. */

/** What is heard at a place. One without a line here has only the sea and the sky. */
const PLACES: Record<string, {loop: Loop; level: number}> = {
  "gate/pier": {loop: "pier", level: 1.9},
  "gate/plaza": {loop: "plaza", level: 1.6},
  "gate/breeze": {loop: "promenade", level: 1.6},
  "gate/arch": {loop: "arch", level: 1.6},
  "gate/belltower": {loop: "belltower", level: 1.6},
  "gate/wall": {loop: "notes", level: 1.6},
  "gate/juice": {loop: "juicebar", level: 1.6},
  "gate/luggage": {loop: "beach", level: 1.6},
  "gate/cliff": {loop: "cliff", level: 1.6},
  "gate/jail": {loop: "jail", level: 1.6},
  "reversi/garden": {loop: "chimes", level: 1.4},
  "reversi/pier": {loop: "pier", level: 1.9},
  "reversi/beach": {loop: "beach", level: 1.6},
  "hearts/pier": {loop: "pier", level: 1.9},
  "onsen/pier": {loop: "pier", level: 1.9},
  "onsen/bigpool": {loop: "onsen", level: 1.6},
  "onsen/source": {loop: "onsen", level: 1.6},
  "onsen/footbath": {loop: "onsen", level: 1.6},
  "onsen/sandbath": {loop: "beach", level: 1.6},
};
const SKY: Record<Phase, {loop: Loop; level: number}> = {day: {loop: "birds", level: 0.3}, dusk: {loop: "birds", level: 0.15}, night: {loop: "crickets", level: 0.5}};
/** Where more of the crickets are heard at night. */
const MEADOW = "lighthouse/meadow";
const SNOW = {sea: 0.35, sky: {loop: "snow", level: 1}} as const;
const CROWD = 1;

export type Effect = "step_wood" | "step_stone" | "step_grass" | "step_sand" | "step_rock" | "step_ice" | "snow_step" | "boat_land" | "boat_leave" | "drink" | "finished" | "sit" | "stand" | "bell";
const STEPS: Record<string, Effect> = {木棧道: "step_wood", 石板: "step_stone", 草地: "step_grass", 沙地: "step_sand", 石頭: "step_rock", 冰面: "step_ice", 雪地: "snow_step"};
const FOOT = {gain: 0.55, louder: 0.25, higher: 0.09};
const OTHER = {gain: 1, louder: 0.1, higher: 0.04};
const SOFT = {...OTHER, gain: 0.6};
/** `carries` over a whole island. */
const EFFECTS: Record<Effect, {gain: number; louder: number; higher: number; carries?: boolean}> = {
  step_wood: FOOT, step_stone: FOOT, step_grass: FOOT, step_sand: FOOT, step_rock: FOOT, step_ice: FOOT, snow_step: FOOT,
  boat_land: {...OTHER, carries: true}, boat_leave: {...OTHER, carries: true}, bell: {...OTHER, carries: true}, drink: OTHER, finished: SOFT, sit: SOFT, stand: SOFT,
};
const isStep = (effect: Effect) => effect.includes("step");

/** For the three views of PARK.md: close, one island, the whole park. */
const ZOOM = {sea: [0.6, 0.8, 1], place: [1, 0.3, 0], effect: [1, 0, 0], carried: [1, 1, 0], hertz: [18000, 9000, 5000]};
const MOST = {places: 3, effects: 8, onPhone: 5, alike: 2, walkers: 4, crowd: 8, inCrowd: 2};
const PAN = 0.6;
/** Seconds in which the sounds follow the camera, and in which those of another island take over. */
const FOLLOW = 0.75, CHANGE = 3;
/** The camera flies when it moves faster than this, in places a second. */
const FLIES = 6;
/** Milliseconds from one step to the next where the picture shows no feet. */
const PACE = 420;
/** What happened longer ago than this while no picture was drawn, in milliseconds, is not heard any more. */
const LATE = 8000;

type Point = {x: number; y: number};
export type Place = Point & {/** Like gate/plaza. */ id: string; ground: string};
export type Resident = Point & {id: string; walks: boolean; /** Steps since the walk began, where the picture shows feet. */ steps?: number; /** Null while that cannot be told. */ sits: boolean | null; holds: {from: number; until: number; drink: boolean}[]};
/** "now" is with this picture, null is not known. */
export type Boat = Point & {id: string; leave: number | "now" | null; arrive: number | "now" | null};
/** What one picture shows, the same for both pages. Times are in milliseconds, on the clock of the picture. */
export type Picture = {
  time: number; ear: Point; /** From the middle of the screen to its side. */ half: number; /** 0 close to a place, 1 a whole island, 2 the whole park. */ far: number; phone: boolean; sky: Phase;
  places: Place[]; /** Those on the screen. */ residents: Resident[]; boats: Boat[]; /** No page knows yet when a bell is rung. */ rings?: (Point & {at: number})[]; followed: string | null; /** The followed one is at sea. */ sails?: boolean;
};
export type Playing = Point & {key: number; sound: Effect; who: string; ends: number};
export type Memory = {time: number; ear: Point; island: string | null; /** Until when the sounds of another island take over. */ changes: number; loops: Loop[]; residents: Map<string, {steps: number; next: number; sits: boolean | null}>; meals: Map<string, {who: string; until: number}>; playing: Playing[]; count: number};
export type Mix = {blend: Blend; seconds: number; hertz: number; /** In the order in which they matter. */ effects: {key: number; sound: Effect; rate: number; gain: number; pan: number}[]; /** Keys of effects that make room. */ stops: number[]; /** Effects that may be needed soon. */ soon: Effect[]; memory: Memory};

const clamp = (value: number, least = 0, most = 1) => Math.min(most, Math.max(least, value));
const smooth = (p: number) => p * p * (3 - 2 * p);
const apart = (a: Point, b: Point) => Math.hypot(a.x - b.x, a.y - b.y);
const zoomed = ([close, island, park]: number[], far: number) => far < 1 ? close + (island - close) * far : island + (park - island) * (far - 1);
/** Everything within half a place, nothing from one and a half on. */
export const near = (distance: number) => smooth(clamp(1.5 - distance));
const carried = (distance: number) => smooth(clamp((4 - distance) / 2.5));

const islandOf = ({id}: Place) => id.split("/")[0];
const nearest = (places: Place[], at: Point) => places.reduce<Place | null>((best, one) => !best || apart(one, at) < apart(best, at) ? one : best, null);
/** 1 at the edge of an island and at sea, less further inland. */
function shore(places: Place[], ear: Point): number {
  const free = places.flatMap((place) => [-1, 0, 1].flatMap((dx) => [-1, 0, 1].map((dy) => ({x: place.x + dx, y: place.y + dy})))).filter((at) => !places.some((place) => apart(place, at) < 0.5));
  return 1 - 0.45 * clamp((Math.min(...free.map((at) => apart(at, ear))) - 1) * 2);
}

function loopsOf(now: Picture, before: Memory | null, home: Place | null, flies: boolean): Blend {
  const {ear, half, far, sky, places, residents, sails} = now;
  const snowy = !sails && home !== null && islandOf(home) === "snow";
  const sea = zoomed(ZOOM.sea, far);
  const blend: Blend = {waves: {level: sea * (snowy ? SNOW.sea : home && !sails ? shore(places.filter((one) => islandOf(one) === islandOf(home)), ear) : 1), pan: 0}};
  if (sails) return blend;
  const above = snowy ? SNOW.sky : SKY[sky], meadow = places.find(({id}) => id === MEADOW);
  blend[above.loop] = {level: sea * above.level * (above.loop === "crickets" && meadow ? 1 + 0.6 * near(apart(meadow, ear)) : 1), pan: 0};
  const crowd = residents.filter(({walks}) => walks).length > MOST.crowd ? CROWD * zoomed(ZOOM.effect, far) : 0;
  if (crowd) blend.crowd_walk = {level: crowd, pan: 0};
  const share = zoomed(ZOOM.place, far);
  const heard = places.flatMap((place) => {
    const made = PLACES[place.id];
    if (!made || !share) return [];
    const had = before?.loops.includes(made.loop) ?? false, level = made.level * share * near(apart(place, ear));
    // What is only flown over is not worth fetching. What is heard already keeps its turn over what is just as loud.
    return !level || flies && !had ? [] : [{loop: made.loop, level, pan: PAN * clamp((place.x - ear.x) / half, -1), rank: level * (had ? 1.1 : 1)}];
  }).sort((a, b) => b.rank - a.rank);
  let left = MOST.places - Number(crowd > 0);
  for (const {loop, level, pan} of heard) if (left && !blend[loop]) { blend[loop] = {level, pan}; left--; }
  return blend;
}

type Wanted = Point & {sound: Effect; who: string};
/** What has happened since the last picture. It also brings `residents` and `meals` of the memory up to date. */
function happened({time, places, residents, boats, rings, followed}: Picture, before: Memory | null, memory: Memory, first: (a: Point & {who: string}, b: Point & {who: string}) => number, random: () => number): Wanted[] {
  const found: Wanted[] = [], since = before?.time ?? Infinity;
  const isNow = (at: number | "now" | null) => at === "now" ? before !== null : at !== null && since < at && at <= time;
  const walkers = residents.filter(({walks}) => walks).map((one) => ({...one, who: one.id})).sort(first);
  const clear = new Set(walkers.slice(0, walkers.length > MOST.crowd ? MOST.inCrowd : MOST.walkers).map(({id}) => id));
  for (const one of residents) {
    const {id: who, x, y, walks, steps, sits, holds} = one, had = before?.residents.get(who);
    const next = !walks || steps !== undefined ? 0 : !had?.next ? time + random() * PACE : had.next <= time ? Math.max(had.next + PACE, time) : had.next;
    const falls = walks && had && (steps !== undefined ? Math.floor(steps) > Math.floor(had.steps) : had.next > 0 && had.next <= time);
    memory.residents.set(who, {steps: walks ? steps ?? 0 : Infinity, next, sits});
    const step = falls && clear.has(who) && STEPS[nearest(places, one)?.ground ?? ""];
    if (step) found.push({sound: step, who, x, y});
    if (had && had.sits !== null && sits !== null && had.sits !== sits) found.push({sound: sits ? "sit" : "stand", who, x, y});
    for (const {from, until, drink} of holds) {
      if (drink && isNow(from)) found.push({sound: "drink", who, x, y});
      if (until > time && until < Infinity) memory.meals.set(`${who} ${until}`, {who, until});
    }
  }
  // The server takes away what is finished a moment before the picture is that far.
  for (const [key, {who, until}] of memory.meals) if (until <= time) {
    const one = residents.find(({id}) => id === who);
    if (one && isNow(until)) found.push({sound: "finished", who, x: one.x, y: one.y});
    memory.meals.delete(key);
  }
  for (const {id, x, y, leave, arrive} of boats) {
    if (isNow(leave)) found.push({sound: "boat_leave", who: id, x, y});
    if (isNow(arrive)) found.push({sound: "boat_land", who: id, x, y});
  }
  for (const {at, x, y} of rings ?? []) if (isNow(at)) found.push({sound: "bell", who: "", x, y});
  return found.sort(first);
}

/** What to hear at a picture, from it and what is remembered of the one before; null begins anew, without anything that happened earlier. `lasts` tells the seconds of an effect, or nothing while its file is not there. */
export function listen(now: Picture, before: Memory | null, lasts: (effect: Effect) => number | undefined, random: () => number = Math.random): Mix {
  const {ear, half, far, phone, places, followed, rings, sails} = now;
  if (before && now.time - before.time > LATE) before = null;
  // The clock of the server is set anew with every answer and may go back a little; nothing is to be heard twice.
  const time = Math.max(now.time, before?.time ?? -Infinity);
  now = {...now, time};
  const home = far > 1.5 ? null : nearest(places, ear), island = home && islandOf(home);
  const moved = before ? apart(ear, before.ear) : 0, flies = before !== null && moved * 1000 / Math.max(16, time - before.time) > FLIES;
  const changes = before && (moved > 1 || flies || island !== before.island) ? time + CHANGE * 1000 : before?.changes ?? 0;
  const blend = loopsOf(now, before, home, flies);

  const memory: Memory = {time, ear, island, changes, loops: Object.keys(blend) as Loop[], residents: new Map(), meals: new Map(before?.meals), playing: before?.playing.filter(({ends}) => ends > time) ?? [], count: before?.count ?? 0};
  const rank = (one: Point & {who: string}) => one.who === followed ? -1 : apart(one, ear);
  const effects: Mix["effects"] = [], stops: number[] = [];
  for (const {sound: effect, who, x, y} of happened(now, before, memory, (a, b) => rank(a) - rank(b), random)) {
    const {gain, louder, higher, carries} = EFFECTS[effect], seconds = lasts(effect);
    const level = gain * zoomed(carries ? ZOOM.carried : ZOOM.effect, far) * (carries ? carried : near)(apart({x, y}, ear));
    if (!seconds || level < 0.02) continue;
    const others = () => {
      const alike = memory.playing.filter((one) => one.sound === effect), steps = memory.playing.filter((one) => isStep(one.sound));
      if (alike.length >= MOST.alike) return alike;
      if (isStep(effect) && !steps.some((one) => one.who === who) && new Set(steps.map((one) => one.who)).size >= MOST.walkers) return steps;
      return memory.playing.length >= (phone ? MOST.onPhone : MOST.effects) ? memory.playing : null;
    };
    let full = others();
    while (full && who === followed) {
      const last = full.reduce((most, one) => rank(one) > rank(most) ? one : most);
      memory.playing = memory.playing.filter((one) => one !== last);
      stops.push(last.key);
      full = others();
    }
    if (full) continue;
    const vary = (by: number) => 1 + by * (random() * 2 - 1), rate = vary(higher), key = ++memory.count;
    memory.playing.push({key, sound: effect, who, x, y, ends: time + seconds * 1000 / rate});
    effects.push({key, sound: effect, rate, gain: level * vary(louder), pan: PAN * clamp((x - ear.x) / half, -1)});
  }

  const soon = new Set<Effect>();
  if (!flies && far < 1 && !sails) for (const place of places) if (apart(place, ear) < 1.5) for (const effect of [STEPS[place.ground], "sit", "stand", "drink", "finished"] as Effect[]) if (effect) soon.add(effect);
  if (!flies && far < 2 && places.some((place) => place.id.endsWith("/pier") && apart(place, ear) < (phone ? 1.5 : 4))) soon.add("boat_land").add("boat_leave");
  if (!flies && far < 2 && rings) soon.add("bell");
  return {blend, seconds: time < changes ? CHANGE : FOLLOW, hertz: zoomed(ZOOM.hertz, far), effects, stops, soon: [...soon], memory};
}

/** Milliseconds between two changes of the loops; steps are looked at with every picture. */
const EVERY = 100;
/** Milliseconds after which a silent loop is given up, and after which a missing file is asked for again. */
const UNUSED = 20000, AGAIN = 60000;

/** Plays what `listen` finds, with the engine of the match page. */
class ParkSound {
  private memory: Memory | null = null;
  private readonly files = new Map<Effect, AudioBuffer | null>();
  private readonly playing = new Map<number, () => void>();
  private readonly used = new Map<Loop, number>();
  private mixed = {at: -Infinity, as: ""};
  private readonly strait = new Strait();

  constructor() {
    const forget = () => { this.memory = null; };
    document.addEventListener("visibilitychange", forget);
    addEventListener("pagehide", forget);
  }

  /** Called with every picture of the island page. */
  world(stage: WorldStage) { this.hear(() => ofWorld(stage, this.strait)); }
  /** Called with every picture of the grid world. */
  grid(stage: GridStage) { this.hear(() => ofGrid(stage)); }

  hear(look: () => Picture | null) {
    const view = sound.state() === "on" ? look() : null;
    if (!view) { this.memory = null; return; }
    const {blend, seconds, hertz, effects, stops, soon, memory} = listen(view, this.memory, (effect) => this.files.get(effect)?.duration);
    this.memory = memory;
    for (const key of stops) this.playing.get(key)?.();
    for (const {key, sound: effect, ...note} of effects) this.playing.set(key, sound.strike(this.files.get(effect)!, note));
    for (const key of this.playing.keys()) if (!memory.playing.some((one) => one.key === key)) this.playing.delete(key);
    soon.forEach((effect) => this.fetch(effect));
    this.mix(blend, seconds, hertz);
  }

  private mix(blend: Blend, seconds: number, hertz: number) {
    const now = performance.now();
    if (now - this.mixed.at < EVERY) return;
    const as = JSON.stringify([blend, seconds, hertz], (_, value) => typeof value === "number" ? Math.round(value * 100) : value);
    this.mixed.at = now;
    for (const loop of Object.keys(blend) as Loop[]) this.used.set(loop, now);
    for (const [loop, at] of this.used) if (now - at > UNUSED) { sound.drop(loop); this.used.delete(loop); }
    if (as === this.mixed.as) return;
    this.mixed.as = as;
    sound.blend(blend, seconds);
    sound.muffle(hertz, seconds);
  }

  private async fetch(effect: Effect) {
    if (this.files.has(effect)) return;
    this.files.set(effect, null);
    const buffer = await sound.file(effect);
    if (buffer) this.files.set(effect, buffer);
    else setTimeout(() => this.files.delete(effect), AGAIN);
  }
}

/** The island page does not draw boats: somebody who comes from one is suddenly there, and somebody who boards is gone. */
export class Strait {
  private people: ReadonlyMap<string, unknown> | undefined;
  private key = "";
  private coming = new Map<string, string>();
  /** Boats that leave or land with this picture. */
  look(key: string, people: ReadonlyMap<string, unknown> | undefined, aboard: Overview["aboard"], pier: Point | undefined): Boat[] {
    const known = key === this.key ? this.people : undefined;
    if (key !== this.key) this.coming = new Map();
    [this.key, this.people] = [key, people];
    for (const {id, from, to} of aboard ?? []) if (to === key && !people?.has(id)) this.coming.set(id, from);
    if (!known || !people || known === people || !pier) return [];
    const boats = new Map<string, Boat>();
    for (const {id, from, to} of aboard ?? []) if (from === key && known.has(id) && !people.has(id)) boats.set(`to ${to}`, {id: `to ${to}`, ...pier, leave: "now", arrive: null});
    for (const [id, from] of this.coming) if (people.has(id)) { this.coming.delete(id); boats.set(`from ${from}`, {id: `from ${from}`, ...pier, leave: null, arrive: "now"}); }
    return [...boats.values()];
  }
}

const holdsOf = (one?: Pick<Tracked, "holding">): Resident["holds"] => (one?.holding ?? []).map(({item, from, until}) => ({from: Date.parse(from), until: until ? Date.parse(until) : Infinity, drink: item === "drinks"}));
const isPhone = ({w, h}: View) => Math.min(w, h) <= 600;
const made = new WeakMap<object, Place[]>();
/** Places stay the same as long as what they are made from. */
function once(from: object, make: () => Place[]): Place[] {
  const found = made.get(from) ?? make();
  made.set(from, found);
  return found;
}

type Feed = {now: () => number; overview: Overview | null; people: Map<string, Map<string, Tracked>>};
export type WorldStage = {camera: Camera | null; view: View; steps: Steps; park: Panorama; focus: {island?: string; zone?: number}; chosen: string | null; drawn: {spots: {id: string; x: number; y: number; posture: string; gone: number; fishing?: string; acts: boolean}[]}; data: Feed & {islands: Island[]}};
const SEATED = ["sit", "ground", "awaysit", "front", "side", "back", "sled"], UPRIGHT = ["walk", "stand", "talk", "away"];
/** Two steps in the 96 units that a figure walks in one cycle, at the size it has on the map; see STEPS and FIGURE in world/sprites.tsx. */
const STRIDE = 96 * 0.36 / 2;
/** Those who walk along the lane below a cell are still on its ground. */
const LANE = 4 / TILE.h;

export function ofWorld({camera, view, steps, park, focus, chosen, drawn, data}: WorldStage, strait: Strait): Picture | null {
  const {overview, islands} = data;
  if (!camera || !overview || !park.sites.length) return null;
  const far = camera.k >= steps.island ? 1 - between(camera.k, steps.island, steps.cell) : 2 - between(camera.k, steps.park, steps.island), time = data.now();
  const places = once(park, () => park.sites.flatMap((site) => (islands.find(({id}) => id === site.id)?.cells ?? []).map((cell) => { const r = cellRect(site, cell); return {id: `${site.id}/${cell.id}`, ground: cell.ground, x: (r.x + r.w / 2) / r.w, y: (r.y + r.h / 2) / r.h}; })));
  const key = focus.island ? `${focus.island}/${focus.zone ?? 1}` : "", people = data.people.get(key);
  const residents = far >= 1 ? [] : drawn.spots.filter(({x, y}) => x >= 0 && y >= 0 && x <= view.w && y <= view.h).map(({id, x, y, posture, gone, fishing, acts}): Resident => {
    const [px, py] = toPark(camera, view, [x, y]);
    return {id, x: px / TILE.w, y: py / TILE.h - LANE, walks: posture === "walk", steps: gone / STRIDE, sits: fishing || acts ? null : SEATED.includes(posture) ? true : UPRIGHT.includes(posture) ? false : null, holds: holdsOf(people?.get(id))};
  });
  // On a tall screen the text of a place covers the lower part, and the place is in the middle of the rest.
  const lower = view.w < view.h ? 0.14 * view.h / camera.k * (1 - Math.min(1, far)) : 0;
  return {
    time, ear: {x: camera.x / TILE.w, y: (camera.y - lower) / TILE.h}, half: view.w / 2 / camera.k / TILE.w, far, phone: isPhone(view), sky: overview.sky,
    places, residents, boats: strait.look(key, people, overview.aboard, places.find(({id}) => id === `${focus.island}/pier`)), followed: chosen,
  };
}

type Sailing = Parameters<typeof boatAt>[0];
export type GridStage = {camera: Camera | null; view: View; grid: Grid; zones: Zone[]; spots: Dot[]; boats: Pick<Boats, "at">; chosen: string | null; follows: boolean; picked: {one: Walker; zone: Zone} | null; sailing: Sailing | null; feed: Feed};

export function ofGrid(stage: GridStage): Picture | null {
  const {camera, view, grid, zones, spots, feed, chosen, follows} = stage, {overview} = feed;
  if (!camera || !overview || !zones.length) return null;
  const time = feed.now(), {k} = camera;
  const at = ([x, y]: At, shift = 0): Point => ({x: (x + 0.5) / PLACE, y: (y + 0.5 + shift) / PLACE});
  const park = Math.min(view.w / grid.size[0], view.h / grid.size[1]), island = Math.min(view.w / ISLAND[0], view.h / ISLAND[1]);
  const close = Math.max(island * 1.3, Math.min(48, Math.max(view.w, view.h) / (2 * PLACE)));
  const far = k >= island ? 1 - between(k, island, close) : 2 - between(k, park, island);
  const places = once(zones, () => zones.filter(({land}) => land.open).flatMap(({land, zone}) => land.places.map(({id, ground, at: [x, y]}) => ({id, ground, x: x / PLACE + 0.5, y: (y + zoneShift(zone)) / PLACE + 0.5}))));
  const seen = new Set(far >= 1 ? [] : spots.map(({id}) => id));
  const residents = !seen.size ? [] : zones.flatMap(({key, zone, people}) => people.filter(({id}) => seen.has(id)).map((one): Resident => ({
    id: one.id, ...at(positionOf(one, time), zoneShift(zone)), walks: one.walk !== null && time >= one.walk.leave && time < one.walk.arrive,
    sits: one.doing === "sit" ? true : ["stand", "walk", "use"].includes(one.doing) ? false : null, holds: holdsOf(feed.people.get(key)?.get(one.id)),
  })));
  const boats = stage.boats.at(time, () => false).map((boat) => ({id: `${boat.from}>${boat.to} ${boat.leave}`, ...at(boatAt(boat, time)), leave: boat.leave, arrive: boat.arrive}));
  const sailing = follows ? stage.sailing : null, picked = follows ? stage.picked : null;
  const ear = sailing ? at(boatAt(sailing, time)) : picked ? at(positionOf(picked.one, time), zoneShift(picked.zone.zone)) : {x: camera.x / PLACE, y: camera.y / PLACE};
  return {time, ear, half: view.w / 2 / k / PLACE, far, phone: isPhone(view), sky: overview.sky, places, residents, boats, followed: chosen, sails: sailing !== null && time < sailing.arrive};
}

export const parkSound = new ParkSound();
