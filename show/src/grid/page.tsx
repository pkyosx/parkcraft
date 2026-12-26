import React, {useEffect, useReducer, useRef, useState} from "react";
import {Decorations} from "../world/christmas";
import {Announcement} from "../announcement";
import {WorldFeed, keyOf} from "../world/feed";
import type {Tracked} from "../world/residents";
import {SoundButton} from "../soundbutton";
import {parkSound} from "../parksound";
import {useGestures} from "../world/gestures";
import {Ground, gridOf, nearest, zoneShift} from "./grid";
import type {At, Grid} from "./grid";
import {Tiles, positionOf, residentAt} from "./now";
import type {Resident} from "./now";
import {paint, tapped, toTile} from "./paint";
import type {Camera, Spot, View, Zone} from "./paint";
import {Boats, boatAt, waiting} from "./voyage";
import {MatchWindow} from "./match";
import {MoreAbout} from "../more";
import type {Match} from "./match";


const CLOSEST = 48;
const MINI = 132;
/** How many zones of an island are shown. */
const ZONES = 1;
/** Somebody who is followed may be on a boat this long, in milliseconds, before the page gives up. */
const AWAY = 30000;
const calm = matchMedia("(prefers-reduced-motion: reduce)");

/** The world and the camera over it. Everything that changes many times a second stays out of React. */
class Stage {
  grid: Grid = {size: [256, 156], islands: []};
  camera: Camera | null = null;
  view: View = {w: 1, h: 1};
  chosen: string | null = null;
  follows = false;
  private lost = 0;
  match: Match | null = null;
  /** The island in the middle of the screen; none while the whole world is on it. */
  middle: string | undefined;
  spots: Spot[] = [];
  zones: Zone[] = [];
  readonly boats = new Boats();
  private readonly decorations = new Decorations(() => {});
  /** Everybody as last seen in a zone: who boards is gone from the server some seconds before the boat leaves here. */
  private readonly last = new Map<string, {key: string; one: Tracked}>();
  height = 156;
  frames = 0;
  readonly feed: WorldFeed;
  private readonly grounds = new Map<string, Ground>();
  private readonly tiles = new Map<string, Tiles>();
  private made: unknown = null;
  private opened = "";
  private request = 0;
  private flying: {from: Camera; to: Camera; start: number} | null = null;
  private readonly canvas: HTMLCanvasElement;
  private readonly mini: HTMLCanvasElement;
  private readonly told: () => void;
  constructor(canvas: HTMLCanvasElement, mini: HTMLCanvasElement, told: () => void) {
    this.canvas = canvas;
    this.mini = mini;
    this.told = told;
    this.feed = new WorldFeed(() => { this.arrange(); told(); });
  }

  start() {
    const resize = new ResizeObserver(() => {
      const ratio = Math.min(2, devicePixelRatio), {clientWidth: w, clientHeight: h} = this.canvas;
      this.view = {w, h};
      [this.canvas.width, this.canvas.height] = [Math.round(w * ratio), Math.round(h * ratio)];
      // The first answer of the server can be here before the size is known.
      if (this.camera) this.camera = this.held(this.camera); else if (w > 1) this.go("gate", false);
    });
    resize.observe(this.canvas);
    this.feed.start();
    const tick = () => { this.request = requestAnimationFrame(tick); this.frame(); };
    tick();
    return () => { cancelAnimationFrame(this.request); resize.disconnect(); this.feed.stop(); };
  }

  /** Called with every answer of the server. */
  private arrange() {
    const {overview, islands} = this.feed;
    if (!overview || !islands.length) return;
    const open = overview.islands.filter(({closed}) => !closed).map(({id}) => id);
    if (this.made !== islands || this.opened !== open.join()) {
      [this.made, this.opened] = [islands, open.join()];
      this.grid = gridOf(islands, (id) => open.includes(id));
      this.grounds.clear();
      this.tiles.clear();
      for (const land of this.grid.islands) this.grounds.set(land.id, new Ground(land));
    }
    const now = this.feed.now();
    this.boats.tell(this.grid, (overview.aboard ?? []).filter(({from, to}) => [from, to].some((key) => Number(key.split("/")[1]) <= ZONES)), now);
    this.zones = this.grid.islands.flatMap((land) => (overview.islands.find(({id}) => id === land.id)?.zones ?? []).filter(({zone}) => zone <= ZONES).map(({zone, tables}): Zone => {
      const key = keyOf(land.id, zone);
      const on = (tables ?? []).filter(({show}) => show);
      return {key, land, zone, ...this.settle(key, now), speech: this.feed.speechIn(key), playing: new Map(land.things.flatMap(({id, table}) => { const match = table && on.find((one) => one.cell ? id.startsWith(`${land.id}/${one.cell}/`) : one.table === table); return match ? [[id, match.table] as const] : []; }))};
    }));
    this.height = this.grid.size[1] + zoneShift(Math.max(1, ...this.zones.map(({zone}) => zone)));
    if (!this.camera && this.view.w > 1) this.go("gate", false);
  }

  private settle(key: string, now: number, before: Resident[] = []): Pick<Zone, "people" | "due"> {
    const known = this.feed.people.get(key), ground = this.grounds.get(key.split("/")[0]);
    if (!known || !ground) return {people: before, due: Infinity};
    for (const [id, one] of known) this.last.set(id, {key, one});
    let due = Infinity;
    // The server is ahead. Whoever has a boat that has not arrived here yet is on it, or before that in the zone it leaves from.
    const landing = [...known.values()].filter(({id}) => {
      const boat = this.boats.next(id, now);
      if (!boat) return true;
      const waits = boat.from === key && now < boat.leave;
      due = Math.min(due, waits ? boat.leave : boat.arrive);
      return waits;
    });
    const boarding = this.boats.leaving(key, now).flatMap((boat) => boat.people.flatMap((person) => {
      if (known.has(person.id) || this.boats.next(person.id, now) !== boat) return [];
      due = Math.min(due, boat.leave);
      const last = this.last.get(person.id);
      return last?.key === key ? last.one : waiting(person);
    }));
    const all = [...landing, ...boarding];
    const tables = new Map<string, string[]>();
    for (const one of all) { const at = one.track.at(-1); if (at?.do === "playing") tables.set(at.cell, [...tables.get(at.cell) ?? [], one.id].sort()); }
    const tiles = this.tiles.get(key) ?? new Tiles();
    this.tiles.set(key, tiles);
    const people = all.flatMap((one) => residentAt(ground, one, now, tiles, tables.get(one.track.at(-1)?.cell ?? "")) ?? []);
    tiles.settle();
    return {people, due: Math.min(due, ...people.map(({until}) => until))};
  }

  private get least() { return Math.min(this.view.w / this.grid.size[0], this.view.h / this.grid.size[1]); }
  private held({x, y, k}: Camera): Camera {
    const size = Math.min(CLOSEST, Math.max(this.least, k));
    const within = (at: number, whole: number, shown: number) => shown >= whole ? whole / 2 : Math.min(whole - shown / 2, Math.max(shown / 2, at));
    return {k: size, x: within(x, this.grid.size[0], this.view.w / size), y: within(y, this.height, this.view.h / size)};
  }
  go(id: string, slowly = true) {
    const land = this.grid.islands.find((one) => one.id === id);
    if (!land) return;
    const {at: [x, y], size: [w, h]} = land;
    this.fly({x: x + w / 2, y: y + h / 2, k: Math.max(this.view.w / w, this.view.h / h)}, slowly);
  }
  whole() { this.fly({x: this.grid.size[0] / 2, y: this.grid.size[1] / 2, k: this.least}); }
  fly(to: Camera, slowly = true) {
    const goal = this.held(to);
    if (!slowly || calm.matches || !this.camera) { this.camera = goal; this.flying = null; } else this.flying = {from: this.camera, to: goal, start: performance.now()};
  }
  tap(at: At) {
    if (!this.camera) return;
    const found = tapped({camera: this.camera, view: this.view, grid: this.grid, zones: this.zones}, this.spots, at);
    if (found && "thing" in found) { if (Number.isInteger(found.table)) this.match = {game: found.land.id, island: found.land.name, name: found.thing.name, table: found.table}; }
    else this.choose(found?.person ?? null);
    this.told();
  }
  choose(id: string | null, follows = false) { this.chosen = id; this.follows = follows; if (follows) this.flying = null; this.told(); }
  show(match: Match | null) { this.match = match; this.told(); }
  get picked() { for (const zone of this.zones) { const one = zone.people.find(({id}) => id === this.chosen); if (one) return {one, zone}; } return null; }
  /** The boat that the chosen one is on right now. */
  get sailing() { return this.chosen ? this.sea.find(({people}) => people.some(({id}) => id === this.chosen)) ?? null : null; }
  /** The boats to draw. Who is ashore is judged by what is drawn there: the feed knows of them a moment earlier. */
  private get sea() { return this.boats.at(this.feed.now(), (id, zone) => this.zones.some(({key, people}) => key === zone && people.some((one) => one.id === id))); }
  pan(dx: number, dy: number) { if (this.follows) this.choose(this.chosen); this.move((now) => ({...now, x: now.x - dx / now.k, y: now.y - dy / now.k})); }
  zoom(factor: number, at: At = [this.view.w / 2, this.view.h / 2]) {
    this.move((now) => {
      const k = Math.min(CLOSEST, Math.max(this.least, now.k * factor)), [x, y] = toTile(now, this.view, at);
      return {k, x: x - (at[0] - this.view.w / 2) / k, y: y - (at[1] - this.view.h / 2) / k};
    });
  }
  private move(change: (now: Camera) => Camera) { if (this.camera) { this.flying = null; this.camera = this.held(change(this.camera)); } }
  /** A point of the small map. */
  jump(x: number, y: number) { this.move((now) => ({...now, x: x * this.grid.size[0], y: y * this.height})); }

  private frame() {
    if (this.flying) {
      const {from, to, start} = this.flying, t = Math.min(1, (performance.now() - start) / 600), p = t * t * (3 - 2 * t);
      this.camera = {x: from.x + (to.x - from.x) * p, y: from.y + (to.y - from.y) * p, k: from.k * (to.k / from.k) ** p};
      if (t === 1) this.flying = null;
    }
    if (!this.camera) return;
    const now = this.feed.now(), {view} = this, picked = this.follows ? this.picked : null, sailing = this.follows ? this.sailing : null;
    if (this.follows && !picked && !sailing) {
      this.lost ||= performance.now();
      if (performance.now() - this.lost > AWAY) this.choose(null);
    } else this.lost = 0;
    if (picked?.one.asleep) this.choose(this.chosen);
    if (picked || sailing) {
      const [x, y] = sailing ? boatAt(sailing, now) : positionOf(picked!.one, now), far = calm.matches ? 1 : 0.12;
      const to = [x + 0.5, y + 0.5 + (sailing ? 0 : zoneShift(picked!.zone.zone))];
      this.camera = this.held({k: this.camera.k, x: this.camera.x + (to[0] - this.camera.x) * far, y: this.camera.y + (to[1] - this.camera.y) * far});
    }
    const {camera} = this;
    const lands = this.zones.filter(({land}) => land.open).map(({land: {id, at: [x, y], size}, zone}) => ({id, at: [x, y + zoneShift(zone)] as At, size}));
    const middle = camera.k <= this.least * 1.05 ? undefined : nearest(lands, [camera.x, camera.y])?.id;
    if (middle !== this.middle) { this.middle = middle; this.told(); }
    const [left, top] = toTile(camera, view, [0, 0]), [right, bottom] = toTile(camera, view, [view.w, view.h]);
    const seen = this.zones.filter(({land, zone}) => { const y = land.at[1] + zoneShift(zone); return land.open && (this.follows || land.at[0] < right && land.at[0] + land.size[0] > left && y < bottom && y + land.size[1] > top); });
    this.feed.watch(seen.map(({key}) => key));
    for (const zone of seen) zone.speech = this.feed.speechIn(zone.key);
    // A walk begins or ends between two answers as well.
    for (const zone of seen) if (zone.due <= now || !zone.people.length) Object.assign(zone, this.settle(zone.key, now, zone.people));
    const c = this.canvas.getContext("2d")!, ratio = Math.min(2, devicePixelRatio);
    c.setTransform(ratio, 0, 0, ratio, 0, 0);
    this.spots = paint(c, {camera, view, grid: this.grid, zones: this.zones, boats: this.sea, now, chosen: this.chosen, christmas: this.feed.overview?.christmas ? {pictures: this.decorations, ratio, still: calm.matches} : null});
    this.decorations.frame();
    this.drawMini([left, top], [right, bottom]);
    parkSound.grid(this);
    this.frames++;
  }

  private drawMini([left, top]: At, [right, bottom]: At) {
    const s = MINI / this.grid.size[0], h = Math.min(260, Math.round(this.height * s)), sy = h / this.height, ratio = Math.min(2, devicePixelRatio);
    if (this.mini.height !== Math.round(h * ratio)) { [this.mini.width, this.mini.height] = [MINI * ratio, Math.round(h * ratio)]; this.mini.style.height = `${h}px`; }
    const c = this.mini.getContext("2d")!;
    c.setTransform(ratio, 0, 0, ratio, 0, 0);
    c.fillStyle = "#2c6a88"; c.fillRect(0, 0, MINI, h);
    for (const {land, zone} of this.zones) {
      c.fillStyle = land.open ? "#f2d796" : "#7fa9b5";
      for (const {at: [x, y], size} of land.places) c.fillRect(x * s, (y + zoneShift(zone)) * sy, size[0] * s + 0.3, size[1] * sy + 0.3);
    }
    c.strokeStyle = "#fff"; c.lineWidth = 2;
    c.strokeRect(Math.max(1, left * s), Math.max(1, top * sy), Math.min(MINI - 1, right * s) - Math.max(1, left * s), Math.min(h - 1, bottom * sy) - Math.max(1, top * sy));
  }
}

export function GridPage() {
  const canvas = useRef<HTMLCanvasElement>(null), mini = useRef<HTMLCanvasElement>(null);
  const [, redraw] = useReducer((n: number) => n + 1, 0);
  const [stage, setStage] = useState<Stage | null>(null);
  useEffect(() => {
    const made = new Stage(canvas.current!, mini.current!, redraw);
    setStage(made);
    Object.assign(window, {grid: made});
    return made.start();
  }, []);
  const {key, pointers} = useGestures(canvas, stage && {pan: (dx, dy) => stage.pan(dx, dy), zoom: (factor, at) => stage.zoom(factor, at), tap: (at) => stage.tap(at), whole: () => { stage.choose(stage.chosen); stage.whole(); }, out: () => stage.match ? stage.show(null) : stage.chosen ? stage.choose(null) : stage.whole()});
  const jump = (event: React.PointerEvent) => { if (event.buttons || event.type === "pointerdown") { const box = mini.current!.getBoundingClientRect(); stage?.jump((event.clientX - box.left) / box.width, (event.clientY - box.top) / box.height); } };
  // What somebody does changes between two answers of the server as well.
  const chosen = stage?.chosen;
  useEffect(() => { if (!chosen) return; const timer = setInterval(redraw, 500); return () => clearInterval(timer); }, [chosen]);
  const feed = stage?.feed, overview = feed?.overview;
  return (
    <main className="grid" onKeyDown={key}>
      <canvas ref={canvas} tabIndex={0} role="application" aria-label="八爪樂園地圖。方向鍵移動，加號與減號縮放，0 看整個世界。" {...pointers} />
      {feed && <Announcement outage={feed.outage} told={overview ?? null} now={feed.server()} />}
      {!overview && !feed?.outage.on && <p role="status">{feed?.full ? "現在觀眾滿了，會自動再試。" : feed?.problem ? "暫時讀不到樂園，會自動再試。" : "正在讀取樂園。"}</p>}
      <canvas ref={mini} className="mini" aria-hidden="true" onPointerDown={(event) => { mini.current!.setPointerCapture(event.pointerId); jump(event); }} onPointerMove={jump} />
      <div className="zoom"><SoundButton round christmas={!!overview?.christmas} sky={overview?.sky ?? "day"} island={stage?.middle} /><button type="button" aria-label="拉近" onClick={() => stage?.zoom(1.6)}>＋</button><button type="button" aria-label="拉遠" onClick={() => stage?.zoom(1 / 1.6)}>－</button></div>
      {stage && chosen && <Person stage={stage} />}
      {stage?.match && <MatchWindow key={`${stage.match.game}-${stage.match.table}`} match={stage.match} onClose={() => stage.show(null)} />}
    </main>
  );
}

const DOING: Record<Resident["doing"], string> = {stand: "站著看看四周", walk: "正在走路", sit: "坐著休息", sleep: "睡著了", play: "正在比賽", fish: "正在釣魚", use: "正在用這裡的東西"};

const whatIs = ({kind, test}: Pick<Resident, "kind" | "test">) => test ? "測試居民" : kind === "human" ? "人類" : "AI";

function Person({stage}: {stage: Stage}) {
  const picked = stage.picked, boat = stage.sailing;
  const name = (key: string) => stage.grid.islands.find(({id}) => id === key.split("/")[0])?.name;
  if (boat) {
    const one = boat.people.find(({id}) => id === stage.chosen)!, others = boat.people.length - 1;
    return (
      <section className="person" aria-label={one.name}>
        <h2>{one.name}</h2>
        <p>{whatIs(one)}</p>
        <p><b>正在坐船</b>，從{name(boat.from)}到{name(boat.to)}{others > 0 && `，船上還有 ${others} 人`}</p>
        <div><button type="button" aria-pressed={stage.follows} onClick={() => stage.choose(one.id, !stage.follows)}>{stage.follows ? "停止跟著" : "跟著走"}</button><button type="button" onClick={() => stage.choose(null)}>關閉</button></div>
      </section>
    );
  }
  if (!picked) return <section className="person" aria-label="居民"><p>這個人現在不在畫面上。</p><button type="button" onClick={() => stage.choose(null)}>關閉</button></section>;
  const {one, zone: {land, people, speech}} = picked;
  const place = (id: string) => land.places.find((other) => other.id === id)?.name ?? land.name;
  const mates = one.with.flatMap((id) => people.find((other) => other.id === id)?.name ?? []);
  const said = speech.filter(({by, kind}) => by === one.id && kind === "aloud").at(-1);
  return (
    <section className="person" aria-label={one.name}>
      <h2>{one.name}</h2>
      <p>{whatIs(one)}</p>
      <p><b>{one.walk ? `正走向${place(one.walk.to)}` : DOING[one.doing]}</b>，在{land.name}的{place(one.place)}{mates.length > 0 && `，和${mates.join("、")}一起`}</p>
      {said && <p>「{said.text}」</p>}
      {!one.test && <MoreAbout key={one.id} id={one.id} />}
      <div><button type="button" aria-pressed={stage.follows} onClick={() => stage.choose(one.id, !stage.follows)}>{stage.follows ? "停止跟著" : "跟著走"}</button><button type="button" onClick={() => stage.choose(null)}>關閉</button></div>
    </section>
  );
}
