import React, {useEffect, useMemo, useReducer, useRef, useState} from "react";
import {addressOf, placeOf} from "./address";
import {Art} from "./art";
import {between, cover, fit, flight, levelOf, limit, mix, overlook, seen, toScreen, zoomAt} from "./camera";
import type {Camera, Level, Steps, View} from "./camera";
import {Chatter} from "./chatter";
import {WorldFeed, keyOf} from "./feed";
import {useGestures} from "./gestures";
import type {Overlays} from "./overlay";
import {TILE, cellRect, mapRect, panorama, pointIn, unitOf} from "./map";
import type {At, Panorama, Rect, Site} from "./map";
import {islandMarks, matchBadges} from "./marks";
import {headcount} from "./counts";
import {paint} from "./paint";
import type {Drawn, Scene} from "./paint";
import {Places} from "./places";
import {poseAt} from "./residents";
import {IslandList, MiniMap} from "./places-to-go";
import {bestSpot} from "./room";
import type {Box} from "./room";
import {Sprites} from "./sprites";

const FLIGHT = 900;
const calm = matchMedia("(prefers-reduced-motion: reduce)");
export type Focus = {island?: string; zone?: number; cell?: string};
const same = (a: Focus, b: Focus) => a.island === b.island && a.zone === b.zone && a.cell === b.cell;

/** Everything that changes many times a second stays out of React. */
class Stage {
  camera: Camera | null = null;
  view: View = {w: 1, h: 1};
  park: Panorama = {w: 1920, h: 1080, wide: true, sites: []};
  focus: Focus = {};
  chosen: string | null = null;
  drawn: Drawn = {residents: 0, hidden: new Map(), spots: [], busy: [], tags: [], bubbles: []};
  /** The frame in the small map. */
  corner: HTMLElement | null = null;
  frames = 0;
  spent = 0;
  private flying: {from: Camera; to: Camera; start: number} | null = null;
  private dirty = true;
  private request = 0;
  private watched = "";
  private places = new Places(() => undefined);
  private readonly chatter = new Chatter();
  private readonly kept = new Map<string, number>();
  private readonly named = new Map<string, number>();
  private placedAt = 0;
  overlays: Overlays = () => null;
  private readonly feed: WorldFeed;
  readonly sprites = new Sprites(() => { this.dirty = true; });
  readonly art = new Art(() => { this.dirty = true; });
  constructor(private readonly canvas: HTMLCanvasElement, private readonly labels: HTMLElement, private readonly told: () => void) {
    this.feed = new WorldFeed(() => { this.arrange(); this.dirty = true; told(); });
  }
  get data() { return this.feed; }

  start() {
    const resize = new ResizeObserver(() => this.resize());
    resize.observe(this.canvas);
    this.feed.start();
    addEventListener("popstate", this.returned);
    const tick = () => { this.request = requestAnimationFrame(tick); this.frame(); };
    this.request = requestAnimationFrame(tick);
    return () => { cancelAnimationFrame(this.request); resize.disconnect(); this.feed.stop(); removeEventListener("popstate", this.returned); };
  }

  private get whole(): Rect { return {x: 0, y: 0, w: this.park.w, h: this.park.h}; }
  site(id?: string): Site | undefined { return this.park.sites.find((site) => site.id === id && site.open); }
  get steps(): Steps { return this.stepsAt(this.site(this.focus.island) ?? this.nearest(this.camera ?? cover(this.whole, this.view))); }
  private stepsAt(site?: Site): Steps {
    const park = cover(this.whole, this.view).k;
    if (!site) return {park, island: park * 3, cell: park * 9};
    const island = this.goal({island: site.id}).k;
    return {park: Math.min(park, island * 0.7), island, cell: Math.max(island * 1.25, this.goal({island: site.id, cell: this.feed.islands.find(({id}) => id === site.id)?.cells[0].id}).k)};
  }
  get level(): Level { return this.camera && this.focus.island ? levelOf(this.camera.k, this.steps) : "park"; }

  private goal({island, cell}: Focus): Camera {
    const site = this.site(island);
    if (!site) return overlook(this.park, this.view);
    const found = this.feed.islands.find(({id}) => id === island)?.cells.find(({id}) => id === cell);
    if (!found) {
      const whole = fit(mapRect(site), this.view, 0.03);
      // An island is wide: a tall screen shows one and a half cells across and lets the visitor drag it sideways.
      return this.view.w < this.view.h ? {...whole, k: this.view.w / (1.5 * TILE.w * unitOf(site))} : whole;
    }
    const r = cellRect(site, found);
    const close = fit({x: r.x - r.w * 0.06, y: r.y - r.h * 0.42, w: r.w * 1.12, h: r.h * 1.6}, this.view, 0.02);
    // On a tall screen the text of the cell takes the lower part.
    return this.view.w < this.view.h ? {...close, y: close.y + 0.14 * this.view.h / close.k} : close;
  }

  private nearest({x, y}: Camera): Site | undefined {
    const distance = (site: Site) => { const r = mapRect(site); return Math.hypot(Math.max(r.x - x, 0, x - r.x - r.w), Math.max(r.y - y, 0, y - r.y - r.h)); };
    return this.park.sites.filter(({open, pictured}) => open && pictured).sort((a, b) => distance(a) - distance(b))[0];
  }

  private resize() {
    const {clientWidth: w, clientHeight: h} = this.canvas;
    const ratio = Math.min(2, devicePixelRatio);
    this.view = {w, h};
    this.canvas.width = Math.round(w * ratio);
    this.canvas.height = Math.round(h * ratio);
    this.arrange();
    if (this.camera) { this.flying = null; this.camera = this.goal(this.focus); }
    this.dirty = true;
    this.told();
  }

  private arrange() {
    const {overview, islands} = this.feed;
    if (!overview || !islands.length) return;
    this.park = panorama(islands.map((island) => ({...island, closed: overview.islands.find(({id}) => id === island.id)?.closed})), overview.coming_soon, this.view.w / this.view.h);
    if (this.camera) return;
    this.focus = this.known(placeOf(location));
    this.camera = this.goal(this.focus);
  }

  /** The zone with the most residents, unless one was asked for. */
  private busiest(island: string) {
    const zones = this.feed.overview?.islands.find(({id}) => id === island)?.zones ?? [];
    return zones.reduce((best, zone) => zone.residents > best.residents ? zone : best, zones[0])?.zone ?? 1;
  }

  /** The part of a place that there is: an address may be old or mistyped. */
  private known({island, zone, cell}: Focus): Focus {
    if (!this.site(island)) return {};
    const zones = this.feed.overview!.islands.find(({id}) => id === island)?.zones ?? [];
    const cells = this.feed.islands.find(({id}) => id === island)!.cells;
    return {island, zone: zones.some((one) => one.zone === zone) ? zone : this.busiest(island!), ...(cells.some(({id}) => id === cell) && {cell})};
  }

  /** Another island or cell is a step that the back button returns from. */
  private note(before: Focus) {
    const step = before.island !== this.focus.island || before.cell !== this.focus.cell;
    history[step ? "pushState" : "replaceState"](null, "", addressOf(this.focus, location.search));
  }
  readonly returned = () => this.go(this.known(placeOf(location)), false);

  go(focus: Focus, noted = true) {
    if (!this.camera) return;
    const before = this.focus;
    this.leaving = focus.island ? null : this.focus.island ?? this.leaving;
    this.focus = focus.island ? {...focus, zone: focus.zone ?? (focus.island === this.focus.island ? this.focus.zone : undefined) ?? this.busiest(focus.island)} : {};
    if (noted && !same(before, this.focus)) this.note(before);
    const to = this.goal(this.focus);
    if (calm.matches) this.camera = to;
    else this.flying = {from: this.camera, to, start: performance.now()};
    this.dirty = true;
    this.told();
  }
  /** The island that is still on the screen while the camera flies back to the whole park. */
  private leaving: string | null = null;

  zoom(factor: number, at: At = [this.view.w / 2, this.view.h / 2]) {
    this.move((camera) => zoomAt(camera, this.view, at, factor), at);
  }
  pan(dx: number, dy: number) { this.move((camera) => ({...camera, x: camera.x - dx / camera.k, y: camera.y - dy / camera.k})); }

  private move(change: (camera: Camera) => Camera, at?: At) {
    if (!this.camera) return;
    this.flying = null;
    const wanted = change(this.camera);
    // While the whole park is in sight, the island under the pointer is the one to come close to.
    const pointed = at && !this.focus.island ? {...wanted, x: (at[0] - this.view.w / 2) / wanted.k + wanted.x, y: (at[1] - this.view.h / 2) / wanted.k + wanted.y} : wanted;
    const site = this.site(this.focus.island) ?? this.nearest(pointed);
    const steps = this.stepsAt(site);
    const least = cover(this.whole, this.view).k;
    const close = site && levelOf(wanted.k, steps) !== "park";
    // The free space shrinks from the park to the island on the way in, so that the camera does not jump.
    const area = close ? mix(this.whole, mapRect(site), between(wanted.k, Math.sqrt(steps.park * steps.island), steps.island)) : this.whole;
    this.camera = limit(wanted, area, this.view, least, steps.cell * 1.4);
    this.dirty = true;
    const focus: Focus = close ? {island: site.id, zone: site.id === this.focus.island ? this.focus.zone : this.busiest(site.id)} : {};
    if (!close && this.focus.island) this.leaving = this.focus.island;
    if (close && levelOf(this.camera.k, steps) === "cell") {
      const {x, y} = this.camera;
      const distance = (r: Rect) => Math.hypot(r.x + r.w / 2 - x, r.y + r.h / 2 - y);
      focus.cell = this.feed.islands.find(({id}) => id === site.id)!.cells.map((cell) => ({id: cell.id, d: distance(cellRect(site, cell))})).sort((a, b) => a.d - b.d)[0].id;
    }
    if (!same(focus, this.focus)) { const before = this.focus; this.focus = focus; this.note(before); this.told(); }
  }

  /** Flies to a point of the park: to the island that is there, or as close as the visitor was before. */
  visit([x, y]: At) {
    const site = [...this.park.sites].sort((a, b) => b.y - a.y).find(({box, open, pictured}) => open && pictured && x >= box.x && x <= box.x + box.w && y >= box.y && y <= box.y + box.h);
    this.go(site ? {island: site.id} : {});
  }

  out() {
    const {island, zone, cell} = this.focus;
    this.go(cell ? {island, zone} : {});
  }

  hit([x, y]: At): string | null {
    const found = this.drawn.spots.filter((spot) => Math.abs(spot.x - x) < Math.max(14, spot.size * 0.25) && y < spot.y + 22 && y > spot.y - spot.size);
    return found.length ? found[found.length - 1].id : null;
  }

  tap(at: At) {
    const level = this.level;
    const person = level === "cell" ? this.hit(at) : null;
    if (person) { this.chosen = person; this.dirty = true; this.told(); return; }
    const inside = (r: Rect) => { const [x, y] = toScreen(this.camera!, this.view, [r.x, r.y]); const k = this.camera!.k; return at[0] >= x && at[1] >= y && at[0] <= x + r.w * k && at[1] <= y + r.h * k; };
    if (level === "park") {
      const site = [...this.park.sites].sort((a, b) => b.y - a.y).find(({box, open, pictured}) => open && pictured && inside(box));
      if (site) this.go({island: site.id});
      return;
    }
    const site = this.site(this.focus.island)!;
    const cell = this.feed.islands.find(({id}) => id === site.id)!.cells.find((one) => inside(cellRect(site, one)));
    if (cell) this.go({island: site.id, zone: this.focus.zone, cell: cell.id});
  }

  /** Moves the names of the cells to where they cover neither residents and their names nor what the cell is about. */
  private nameCells(site: Site) {
    const k = this.camera!.k;
    const u = unitOf(site) * k;
    const cells = this.feed.islands.find(({id}) => id === site.id)!.cells;
    const art: Box[] = cells.flatMap((cell) => this.art.clearOf(site.id, cell.id).map(([x, y, w, h]) => { const [px, py] = toScreen(this.camera!, this.view, pointIn(site, cell, x, y)); return {x: px, y: py, w: w * u, h: h * u, weight: 2}; }));
    const avoid = [...this.drawn.busy, ...this.drawn.bubbles.map((box) => ({...box, weight: 4})), ...art];
    for (const element of this.labels.children as HTMLCollectionOf<HTMLElement>) {
      const cell = cells.find(({id}) => id === element.dataset.cell);
      if (!cell) continue;
      const [w, h] = [element.offsetWidth, element.offsetHeight];
      const [ax, ay] = toScreen(this.camera!, this.view, [Number(element.dataset.x), Number(element.dataset.y)]);
      const shifts = [0, 22, 44, 70, 100, 130, 160, 195].flatMap((down) => [0, -45, 45, -90, 90, -135, 135].map((side) => [side * u, down * u]));
      const at = bestSpot({w, h}, shifts.map(([dx, dy]) => ({x: ax + dx - w / 2, y: ay + dy, far: (Math.abs(dx) + dy) / u})), avoid, this.named.get(cell.id));
      this.named.set(cell.id, at);
      element.dataset.shift = `translate(${shifts[at][0].toFixed(1)}px, ${shifts[at][1].toFixed(1)}px)`;
    }
  }

  private frame() {
    const {overview, islands} = this.feed;
    if (!this.camera || !overview || !islands.length) return;
    const began = performance.now();
    if (this.flying) {
      const progress = (began - this.flying.start) / FLIGHT;
      this.camera = flight(this.flying.from, this.flying.to, progress);
      if (progress >= 1) { this.flying = null; this.told(); }
      this.dirty = true;
    }
    if (calm.matches && !this.dirty) return;
    const shown = this.focus.island ?? this.nearest(this.camera)?.id ?? null;
    const near = this.focus.island ?? (this.flying ? this.leaving ?? undefined : undefined);
    const key = this.focus.island ? keyOf(this.focus.island, this.focus.zone ?? 1) : near ? this.watched : "";
    if (key !== this.watched && (key || !this.flying)) {
      this.watched = key;
      this.places = new Places((cell) => this.art.seatsOf(near!, cell));
      this.feed.watch(key ? [key] : []);
    }
    const scene: Scene = {
      camera: this.camera, view: this.view, steps: this.stepsAt(this.site(near ?? shown ?? undefined)), park: this.park, islands: new Map(islands.map((island) => [island.id, island])), overview, focus: near ?? null,
      people: this.feed.people.get(this.watched), places: this.places, now: this.feed.now(), time: calm.matches ? 0 : began / 1000, still: calm.matches, chosen: this.chosen, art: this.art, zone: this.focus.zone ?? 1, overlays: this.overlays, speech: this.feed.speech.get(this.watched) ?? [], chatter: this.chatter, talking: new Set(this.drawn.bubbles.map(({by}) => by)), kept: this.kept,
    };
    this.dirty = false;
    this.drawn = paint(this.canvas.getContext("2d")!, this.sprites, Math.min(2, devicePixelRatio), scene);
    const site = this.site(this.focus.island);
    const cell = this.level === "cell" && site;
    const settle = cell && !this.flying && (began - this.placedAt > 700 || calm.matches);
    if (settle) { this.placedAt = began; this.nameCells(site); }
    for (const element of this.labels.children as HTMLCollectionOf<HTMLElement>) {
      const [x, y] = toScreen(this.camera, this.view, [Number(element.dataset.x), Number(element.dataset.y)]);
      element.style.transform = `translate(${x.toFixed(1)}px, ${y.toFixed(1)}px) ${element.dataset.shift ?? ""} translate(-50%, 0)`;
    }
    if (this.corner) {
      const r = seen(this.camera, this.view);
      const [left, top] = [Math.max(0, r.x / this.park.w), Math.max(0, r.y / this.park.h)];
      const [right, bottom] = [Math.min(1, (r.x + r.w) / this.park.w), Math.min(1, (r.y + r.h) / this.park.h)];
      Object.assign(this.corner.style, {left: `${left * 100}%`, top: `${top * 100}%`, width: `${(right - left) * 100}%`, height: `${(bottom - top) * 100}%`});
    }
    this.frames++;
    this.spent += performance.now() - began;
  }
}

const DOING: Record<string, string> = {walk: "散步中", stand: "逛逛中", sit: "坐著休息", playing: "比賽中", rest: "離線，在島上休息"};
const SKY = {day: "白天", dusk: "傍晚", night: "夜晚"};

export function World() {
  const [listed, setListed] = useState(false);
  const canvas = useRef<HTMLCanvasElement>(null);
  const labels = useRef<HTMLDivElement>(null);
  const [, redraw] = useReducer((n: number) => n + 1, 0);
  const [stage, setStage] = useState<Stage | null>(null);
  useEffect(() => {
    const made = new Stage(canvas.current!, labels.current!, redraw);
    setStage(made);
    Object.assign(window, {park: made});
    const stop = made.start();
    return stop;
  }, []);

  const {key, pointers} = useGestures(canvas, stage && {pan: (dx, dy) => stage.pan(dx, dy), zoom: (factor, at) => stage.zoom(factor, at), tap: (at) => stage.tap(at), whole: () => stage.go({}), out: () => stage.out()}, "aside, .zones, .islands ul");

  const feed = stage?.data;
  const overview = feed?.overview;
  const focus = stage?.focus ?? {};
  const level: Level = focus.cell ? "cell" : focus.island ? "island" : "park";
  const island = feed?.islands.find(({id}) => id === focus.island);
  const cell = island?.cells.find(({id}) => id === focus.cell);
  const total = overview?.islands.flatMap(({zones}) => zones).reduce((sum, {residents}) => sum + residents, 0) ?? 0;
  const zones = overview?.islands.find(({id}) => id === focus.island)?.zones ?? [];
  const zone = zones.find((one) => one.zone === (focus.zone ?? 1));
  const known = focus.island ? feed?.people.get(keyOf(focus.island, focus.zone ?? 1)) : undefined;
  const here = cell && known ? [...known.values()].map((one) => ({one, pose: poseAt(one, feed!.now())})).filter(({pose}) => pose?.cell === cell.id) : [];
  const picked = here.find(({one}) => one.id === stage?.chosen);
  const marks = useMemo(() => {
    if (!stage || !feed) return [];
    if (level === "park") return overview ? islandMarks(stage.park, overview).map(({open, ...mark}) => ({...mark, focus: open ? {island: mark.key} as Focus : null})) : [];
    const site = stage.site(focus.island);
    return site && island ? island.cells.map((one) => { const r = cellRect(site, one); return {key: one.id, x: r.x + r.w / 2, y: r.y + r.h * 0.02, name: one.name, note: "", focus: {island: island.id, zone: focus.zone, cell: one.id} as Focus}; }) : [];
  }, [stage, feed, stage?.park, overview, level, focus.island, focus.zone]);

  return (
    <main className={`world ${level}`} onKeyDown={key}>
      <canvas ref={canvas} tabIndex={0} role="application" aria-label="八爪樂園地圖。方向鍵移動，加號與減號縮放，Escape 退回上一層。" {...pointers} />
      <div className="marks" ref={labels}>
        {level === "park" && stage && overview && matchBadges(stage.park, overview).map(({island: id, x, y, text}) => <span key={`match-${id}`} className="match" data-x={x} data-y={y} data-shift="translate(0, -100%)">{text}</span>)}
        {marks.map((mark) => mark.focus ?
          <button key={mark.key} type="button" data-x={mark.x} data-y={mark.y} data-cell={mark.focus.cell} aria-current={mark.focus.cell === focus.cell && level === "cell" ? "location" : undefined} onClick={() => stage!.go(mark.focus!)}>{mark.name}{mark.note && <small>{mark.note}</small>}</button> :
          <span key={mark.key} data-x={mark.x} data-y={mark.y}>{mark.name}<small>{mark.note}</small></span>)}
      </div>
      <header>
        <nav aria-label="目前位置">
          <button type="button" onClick={() => stage?.go({})} disabled={level === "park"}>八爪樂園</button>
          {island && <button type="button" onClick={() => stage?.go({island: island.id, zone: focus.zone})} disabled={level === "island"}>{island.name}</button>}
          {cell && <button type="button" disabled>{cell.name}</button>}
          {overview && stage && <IslandList overview={overview} here={focus.island} onIsland={(id) => stage.go({island: id})} />}
        </nav>
        <p role="status">{overview ? `${SKY[overview.sky]} · ${headcount(overview)}` : feed?.full ? "現在觀眾滿了，請過幾分鐘再來。這一頁會自動再試。" : feed?.problem ? "暫時讀不到樂園，會自動再試。" : "正在讀取樂園。"}</p>
      </header>
      {island && !cell && zones.length > 1 && <nav className="zones" aria-label="切換區">{zones.map(({zone: n, residents}) => <button key={n} type="button" aria-pressed={n === focus.zone} onClick={() => stage!.go({...focus, zone: n})}>第 {n} 區<small>{residents} 人</small></button>)}</nav>}
      {overview && stage && <MiniMap park={stage.park} overview={overview} frame={(element) => { stage.corner = element; }} onPoint={(at) => stage.visit(at)} onIsland={(id) => stage.go({island: id})} />}
      <div className="zoom"><button type="button" aria-label="拉近" onClick={() => stage?.zoom(1.6)}>＋</button><button type="button" aria-label="拉遠" onClick={() => stage?.zoom(1 / 1.6)}>－</button></div>
      {cell && <aside aria-label={cell.name}>
        <h2>{cell.name}</h2>
        <p>{cell.text[overview?.sky ?? "day"]}</p>
        {picked && <p className="picked" role="status"><b>{picked.one.name}</b>{picked.one.kind === "human" ? "人類" : "AI"} · {DOING[picked.pose!.do]}</p>}
        {here.length > 0 && <button type="button" className="all" aria-expanded={listed} onClick={() => setListed(!listed)}>{listed ? "收起名單" : `看全部 ${here.length} 人`}</button>}
        <ul className={listed ? "listed" : undefined}>{here.map(({one, pose}) => <li key={one.id}><button type="button" aria-pressed={one.id === stage?.chosen} onClick={() => { stage!.chosen = one.id; redraw(); }}>{one.name}<small>{DOING[pose!.do]}</small></button></li>)}</ul>
      </aside>}
    </main>
  );
}
