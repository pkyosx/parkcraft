import React, {useEffect, useMemo, useReducer, useRef, useState} from "react";
import {FIRST, addressOf, placeOf} from "./address";
import {timesAt} from "../parktime";
import {archipelago, carried, sightOf, siteAt} from "./archipelago";
import {FirstVisit, Menu, ToThree, Welcome} from "./front";
import type {Opened} from "./front";
import {ChatWindow, labelOf} from "../float";
import type {ChatNews} from "../float";
import {SmallWindow} from "../window";
import {PastButton, PastNews} from "./past-news";
import {Recent} from "./recent";
import {MoreAbout} from "../more";
import {HeardList} from "./heard-list";
import {FindList, FollowBar} from "./find-list";
import {Follow, boatOf, stopOf, whereIs} from "./follow";
import type {Stop} from "./follow";
import {isOn, isSoon} from "./players";
import {Schedule} from "./schedule";
import {COURT, ROOF, useCourtSigns} from "./court";
import {Decorations} from "./christmas";
import {Job} from "./job";
import {Magic} from "./summons";
import {among, follow, showOf} from "./exam";
import type {Around, Hall, Show} from "./exam";
import {pressOf} from "./press";
import {heldWords} from "./captive";
import {dutyOf, sortOf, titled, touches} from "./staff";
import {sourceOf, wordsAt} from "./words";
import {lensOf} from "./states";
import {Art} from "./art";
import {around, between, clear, fit, flight, levelOf, limit, liveliest, meets, mix, roam, seen, toScreen, zoomAt} from "./camera";
import type {Camera, Level, Steps, View} from "./camera";
import {aboveText} from "./chosen";
import {SoundButton} from "../soundbutton";
import {parkSound} from "../parksound";
import {Chatter} from "./chatter";
import {Announcement} from "../announcement";
import {WorldFeed, keyOf} from "./feed";
import {paintFireworks, showAt} from "./fireworks";
import {useGestures} from "./gestures";
import type {Known} from "./atlas";
import type {Overlays} from "./overlay";
import {TILE, cellRect, mapRect, pointIn, unitOf} from "./map";
import type {At, Panorama, Rect, Site, Sky} from "./map";
import {islandMarks} from "./marks";
import {busiestOf, headcount, livelyZones, matchToSee} from "./counts";
import {Crowds} from "./crowds";
import {matchesOf} from "./park";
import {paint} from "./paint";
import type {Drawn, Scene} from "./paint";
import {Places} from "./places";
import {fishingAt, fishingSeats} from "./fishing";
import {poseAt} from "./residents";
import type {Pose, Tracked} from "./residents";
import {IslandList, MiniMap} from "./places-to-go";
import {HANGS, bestSpot, covers} from "./room";
import type {Box} from "./room";
import {doingAt} from "./shifts";
import {BulletinBar} from "./bulletin-bar";
import {current} from "./bulletins";
import type {Named} from "./bulletins";
import {Sprites} from "./sprites";
import {CameraButton, ViewerPhoto, useViewerPhoto} from "./viewer-photo";

const FLIGHT = 900;
/** Where `.world > aside` in world.css ends on a wide screen, and a gap. */
const TOLD = 324;
/** The same width as in world.css. */
const narrow = ({w}: View) => w <= 600;
/** What the header covers at the top of a phone, in pixels: three rows. */
const HEADROOM = 184;
/** The same with a cell open: two rows. */
const CELL_HEADROOM = 96;
/** Where the text of a cell begins on a tall screen, as a share of its height; see `.world > aside` in world.css. */
const TEXT = 0.54;
/** The middle of a resident above its feet, in units of the cell art. */
const MIDDLE = 48;
const calm = matchMedia("(prefers-reduced-motion: reduce)");
export type Focus = {island?: string; zone?: number; cell?: string};
const same = (a: Focus, b: Focus) => a.island === b.island && a.zone === b.zone && a.cell === b.cell;

/** The window is not part of the map, so that it stays as it is whatever the map shows. */
let chat: ChatWindow | null = null;
let onNews: (news: ChatNews) => void = () => {};
const chatWindow = () => chat ??= new ChatWindow((news) => onNews(news));

function ChatButton() {
  const [news, setNews] = useState(() => chatWindow().news);
  useEffect(() => {
    onNews = setNews;
    setNews(chatWindow().news);
    chatWindow().allow(true);
    return () => { onNews = () => {}; chatWindow().allow(false); };
  }, []);
  const {count, dot, fresh, name} = labelOf(news);
  return <div className="islands talk"><button type="button" aria-label={name} aria-expanded={news.open} onClick={() => chatWindow().toggle()}>聊天<span>{count}</span>{fresh ? <b>{fresh}</b> : dot && <i>{dot}</i>}</button></div>;
}

/** Everything that changes many times a second stays out of React. */
class Stage {
  camera: Camera | null = null;
  view: View = {w: 1, h: 1};
  park: Panorama = {w: 1, h: 1, wide: true, sites: []};
  focus: Focus = {};
  chosen: string | null = null;
  /** For pictures without names. */
  unnamed = false;
  drawn: Drawn = {residents: 0, feet: new Map(), hidden: new Map(), spots: [], busy: [], tags: [], bubbles: [], firm: []};
  /** The frame in the small map. */
  corner: HTMLElement | null = null;
  /** Where the header ends; it takes one to three rows. */
  private top = 56;
  private lines = "";
  /** What the last frame showed. */
  scene: Scene | null = null;
  /** How far the fireworks are, in seconds. */
  show: number | null = null;
  frames = 0;
  spent = 0;
  private flying: {from: Camera; to: Camera; start: number} | null = null;
  private dirty = true;
  private request = 0;
  private watched = "";
  private places = new Places(() => undefined);
  private readonly crowds: Crowds;
  private readonly chatter = new Chatter();
  private readonly kept = new Map<string, number>();
  private readonly named = new Map<string, number>();
  private placedAt = 0;
  /** How many lines there were to read. */
  private lately = 0;
  private shadow = "";
  overlays: Overlays = () => null;
  private readonly feed: WorldFeed;
  readonly sprites = new Sprites(() => { this.dirty = true; });
  readonly art = new Art(() => { this.dirty = true; });
  private readonly decorations = new Decorations(() => { this.dirty = true; });
  private readonly magic = new Magic(() => { this.dirty = true; });
  constructor(private readonly canvas: HTMLCanvasElement, private readonly labels: HTMLElement, private readonly told: () => void) {
    this.feed = new WorldFeed(() => { this.arrange(); this.greet(); this.dirty = true; told(); });
    this.crowds = new Crowds(this.feed, this.art);
  }
  get data() { return this.feed; }
  private hall: Hall | null = null;
  exam: Show | null = null;
  /** Who can be seen in a zone. Those at the exam are not where the server has them. */
  present(key: string) { return among(this.feed.everybody(key), this.exam); }
  private beside() { return new Map([...this.crowds.beside(this.watched)].map(([id, crowd]) => [id, {...crowd, people: among(crowd.people, this.exam)!}])); }
  /** What is known of all the zones that are read. */
  private around(): Around {
    const {zones} = this.crowds, people = zones.flatMap((key) => this.feed.people.get(key) ?? []);
    return {people: people.length > 1 ? new Map(people.flatMap((one) => [...one])) : people[0], speech: zones.flatMap((key) => this.feed.speechIn(key)), ground: zones.flatMap((key) => this.feed.ground.get(key) ?? [])};
  }
  private examine() {
    const exams = this.feed.overview?.exams, [on, at] = (exams?.cell ?? "").split("/"), now = this.feed.server(), was = this.exam?.mark;
    const built = this.feed.islands.some(({id, cells}) => id === on && cells.some((cell) => cell.id === at));
    this.hall = follow(this.hall, built ? exams : undefined, this.around(), now, calm.matches);
    this.exam = this.hall && showOf(this.hall, now, calm.matches);
    if (this.exam?.mark !== was) { this.dirty = true; this.told(); }
  }

  start() {
    const resize = new ResizeObserver(() => this.resize());
    resize.observe(this.canvas);
    const header = this.labels.parentElement!.querySelector("header")!;
    const measure = new ResizeObserver(() => { this.top = header.offsetTop + header.offsetHeight; this.strips = header.querySelector("nav")!.offsetTop; header.parentElement!.style.setProperty("--top", `${this.top}px`); if (this.opens && this.camera && !this.flying) this.camera = this.aim(this.focus); this.dirty = true; });
    measure.observe(header);
    this.feed.start();
    addEventListener("popstate", this.returned);
    const tick = () => { this.request = requestAnimationFrame(tick); this.frame(); };
    this.request = requestAnimationFrame(tick);
    return () => { cancelAnimationFrame(this.request); resize.disconnect(); measure.disconnect(); this.feed.stop(); removeEventListener("popstate", this.returned); };
  }

  private get whole(): Rect { return {x: 0, y: 0, w: this.park.w, h: this.park.h}; }
  /** Shows the whole park. */
  private get overall(): Camera { return fit(this.whole, this.view, 0.01); }
  site(id?: string): Site | undefined { return this.park.sites.find((site) => site.id === id && site.open); }
  get steps(): Steps { return this.stepsAt(this.site(this.focus.island) ?? this.nearest(this.camera ?? this.overall)); }
  private stepsAt(site?: Site): Steps {
    const park = this.overall.k;
    if (!site) return {park, island: park * 3, cell: park * 9};
    const island = this.goal({island: site.id}).k;
    return {park: Math.min(park, island * 0.7), island, cell: Math.max(island * 1.25, this.goal({island: site.id, cell: this.feed.islands.find(({id}) => id === site.id)?.cells[0].id}).k)};
  }
  get level(): Level { return this.camera && this.focus.island ? levelOf(this.camera.k, this.steps) : "park"; }

  /** How far the strips along the upper edge push the rest of the header down. */
  private strips = 0;
  private get headroom() { return narrow(this.view) ? HEADROOM + this.strips : 0; }
  private goal({island, cell}: Focus): Camera {
    const site = this.site(island);
    if (!site) return this.overall;
    const found = this.feed.islands.find(({id}) => id === island)?.cells.find(({id}) => id === cell);
    if (!found) {
      const fitted = fit(mapRect(site), this.view, 0.03);
      // An island is wide: a tall screen shows one and a half cells across and lets the visitor drag it sideways.
      const k = this.view.w < this.view.h ? this.view.w / (1.5 * TILE.w * unitOf(site)) : fitted.k;
      return {...fitted, k, y: fitted.y - this.headroom / 2 / k};
    }
    const r = cellRect(site, found);
    const top = r.y - r.h * 0.42;
    const close = fit({x: r.x - r.w * 0.06, y: top, w: r.w * 1.12, h: r.h * 1.6}, this.view, 0.02);
    // On a tall screen the text of the cell takes the lower part.
    if (this.view.w >= this.view.h) return clear(close, r, this.view, TOLD);
    const above = close.y + 0.16 * this.view.h / close.k;
    return {...close, y: narrow(this.view) ? Math.min(above, top + (this.view.h / 2 - CELL_HEADROOM) / close.k) : above};
  }

  /** Set while the camera still waits to hear who is on the island. */
  private greets = false;
  /** Set until the visitor goes anywhere, unless the address asked for a place: then the first sight is that of the park. */
  private opens = false;
  /** Where the camera goes when it comes to a place. A tall screen shows only a part of an island: the one with the most AIs, or else what the island is known for. */
  private aim(focus: Focus): Camera {
    const to = this.goal(focus), site = this.site(focus.island), people = focus.island ? among(this.feed.people.get(keyOf(focus.island, focus.zone ?? 1)), this.exam) : undefined;
    this.greets = !!site && !focus.cell && this.view.w < this.view.h && !people && !this.opens;
    if (!site || focus.cell || this.view.w >= this.view.h) return to;
    const cells = this.feed.islands.find(({id}) => id === site.id)?.cells ?? [], now = this.feed.now(), sight = sightOf(site.id, cells);
    const middle = sight ? pointIn(site, sight, 0, 0)[0] : to.x, at = (x: number) => limit({...to, x}, this.roomy(site, to.k), this.view, 0, to.k);
    if (!people || this.opens) return sight ? at(middle) : to;
    const seen = [...people.values()].flatMap((one) => {
      const pose = poseAt(one, now), cell = one.kind === "ai" && !one.test && pose?.do !== "inside" && cells.find(({id}) => id === pose?.cell);
      return cell ? [{x: pointIn(site, cell, 0, 0)[0], weight: one.asleep ? 1 : 2}] : [];
    });
    const x = liveliest(seen, TILE.w * unitOf(site) * 0.3, middle) ?? (sight ? middle : null);
    return x === null ? to : at(x);
  }
  /** Turns to the AIs once the page knows where they are, unless the visitor has moved the map. */
  private greet() {
    if (!this.greets || !this.camera || !this.feed.people.has(keyOf(this.focus.island ?? "", this.focus.zone ?? 1))) return;
    const to = this.aim(this.focus);
    if (calm.matches || !this.drawn.residents) { this.flying = null; this.camera = to; } else this.flying = {from: this.camera, to, start: performance.now()};
  }

  /** The island and the sky above it that the header needs, so that landmarks can be seen below the header. */
  private roomy(site: Site, k: number): Rect {
    const r = mapRect(site);
    const more = this.headroom / k;
    return {...r, y: r.y - more, h: r.h + more};
  }

  private nearest({x, y}: Camera, here?: string): Site | undefined { return siteAt(this.park.sites, [x, y], here); }

  private resize() {
    const {clientWidth: w, clientHeight: h} = this.canvas;
    const ratio = Math.min(2, devicePixelRatio);
    this.view = {w, h};
    this.canvas.width = Math.round(w * ratio);
    this.canvas.height = Math.round(h * ratio);
    this.arrange();
    if (this.camera && !this.followed) { this.flying = null; this.camera = this.aim(this.focus); }
    this.dirty = true;
    this.told();
  }

  private arrange() {
    const {overview, islands} = this.feed;
    if (!overview || !islands.length || this.view.w <= 1) return;
    const before = this.park;
    this.park = archipelago(islands.map((island) => ({...island, closed: overview.islands.find(({id}) => id === island.id)?.closed})), this.view.w / this.view.h);
    if (this.camera) {
      const camera = carried(this.flying?.to ?? this.camera, before, this.park, this.focus.island);
      if (camera === (this.flying?.to ?? this.camera)) return;
      this.flying = null;
      if (camera) { this.camera = camera; return; }
      if (this.focus.island && !this.site(this.focus.island)) { this.chosen = null; this.focus = this.known(this.focus); history.replaceState(null, "", addressOf({...this.focus, who: this.followed?.id}, location.search)); }
      this.camera = this.aim(this.focus);
      return;
    }
    const {who, ...place} = placeOf(location);
    this.focus = this.known(place);
    this.opens = location.pathname === "/" && !new URLSearchParams(location.search).has("island") && !new URLSearchParams(location.hash.slice(1)).has("island");
    this.camera = this.aim(this.focus);
    if (who) this.follow(who, false, null);
  }

  /** The zone that is shown already, or else the one with the most residents, unless one was asked for. */
  private busiest(island: string) { return busiestOf(this.feed.overview?.islands.find(({id}) => id === island)?.zones ?? [], this.crowds.zoneOn(island)); }

  /** The part of a place that there is: an address may be old or mistyped. */
  known({island, zone, cell}: Focus): Focus {
    if (!this.site(island)) return island && island !== FIRST ? this.known({island: FIRST}) : {};
    const zones = this.feed.overview!.islands.find(({id}) => id === island)?.zones ?? [];
    const cells = this.feed.islands.find(({id}) => id === island)!.cells;
    return {island, zone: zones.some((one) => one.zone === zone) ? zone : this.busiest(island!), ...(cells.some(({id}) => id === cell) && {cell})};
  }

  /** Another island or cell is a step that the back button returns from. */
  private note(before: Focus) {
    this.write(!this.followed && !this.over && (before.island !== this.focus.island || before.cell !== this.focus.cell));
  }
  private write(step: boolean) {
    if (this.stepping) { this.owed ||= step; return; }
    history[step ? "pushState" : "replaceState"](null, "", addressOf({...this.focus, who: this.followed?.id}, location.search));
  }
  /** The step in the history that the small window has taken, so that the back button closes it and stays here. */
  private over = false;
  private stepping = false;
  /** A step made while the one of the window is being taken back, which the browser does later: written now, it would be lost. */
  private owed = false;
  private cover() { if (!this.over) { history.pushState(null, "", location.href); this.over = true; } }
  /** Takes that step back. The page in the window may have made steps of its own, which navigation knows to pass. */
  private stepBack() {
    if (!this.over) return;
    this.over = false; this.stepping = true;
    const {navigation} = window as {navigation?: {canGoBack: boolean; back(): void}};
    if (navigation?.canGoBack) navigation.back(); else history.back();
    // Without navigation, a page in the window that has moved on takes the step instead, and nothing is told here.
    setTimeout(() => { if (this.stepping) this.returned(); }, 1000);
  }
  readonly returned = () => {
    if (this.stepping || this.over) {
      const {owed} = this;
      if (!this.stepping) this.opened = null;
      this.stepping = this.over = this.owed = false;
      this.write(owed);
      if (this.opened) this.cover();
      this.told();
      return;
    }
    const {who, ...place} = placeOf(location);
    this.go(this.known(place), false);
    if (who) this.follow(who, false);
  };
  /** The page in the small window. */
  opened: Opened | null = null;
  open(page: Opened | null) {
    if (page && !this.stepping) this.cover();
    this.opened = page;
    if (!page) this.stepBack();
    this.told();
  }
  /** Where a link in the small window leads. */
  home(to: URL) {
    if (to.pathname === "/" && !to.search && !to.hash) { this.open(null); return; }
    this.opened = null;
    this.go(this.known(placeOf(to)));
    this.over = false;
  }

  go(focus: Focus, noted = true) {
    if (!this.camera) return;
    const before = this.focus, {followed} = this;
    this.raised = null; this.followed = null; this.parted = this.opens = false;
    this.leaving = focus.island ? null : this.focus.island ?? this.leaving;
    this.focus = focus.island ? {...focus, zone: focus.zone ?? (focus.island === this.focus.island ? this.focus.zone : undefined) ?? this.busiest(focus.island)} : {};
    if (noted && (followed || !same(before, this.focus))) this.note(before);
    const to = this.aim(this.focus);
    if (calm.matches) this.camera = to;
    else this.flying = {from: this.camera, to, start: performance.now()};
    this.dirty = true;
    this.told();
  }
  /** The island that is still on the screen while the camera flies back to the whole park. */
  private leaving: string | null = null;

  followed: Follow | null = null;
  /** Whoever was followed has left, and the visitor has not answered to that yet. */
  parted = false;
  /** Goes to an AI and stays with it. */
  follow(id: string, noted = true, from: Camera | null = this.camera) {
    const who = this.feed.overview?.who, one = who?.find((one) => one.id === id);
    if (!who || !this.camera) return;
    if (!one) { this.unfollow(true); return; }
    this.followed = new Follow(id, this.stepsAt(this.site(stopOf(one.at).island)).cell, calm.matches ? null : from, performance.now());
    this.flying = null; this.greets = this.parted = false; this.chosen = id;
    if (noted) this.write(true);
    this.track(performance.now());
    this.dirty = true;
    this.told();
  }
  /** Goes to somebody told of in a bulletin: stays with those who are awake, and shows where the others are. */
  meet({id, is, at}: Named) {
    if (is === "here") { this.follow(id); return; }
    if (!at) return;
    this.go(stopOf(at));
    this.chosen = is === "sleep" ? id : null;
    this.told();
  }
  unfollow(parted = false) {
    const to = this.followed?.goal;
    if (to) this.flying = {from: this.camera!, to, start: performance.now()};
    this.followed = null; this.parted = parted;
    this.note(this.focus);
    this.told();
  }
  /** Keeps the camera on whoever is followed. */
  private track(time: number) {
    const {overview, islands, people} = this.feed, followed = this.followed!, now = this.feed.now(), one = overview!.who?.find(({id}) => id === followed.id);
    if (!one) { this.unfollow(Boolean(overview!.who)); return; }
    const sailed = followed.boat;
    followed.boat = boatOf(sailed, one.id, overview!.aboard, now);
    if (sailed !== followed.boat) this.told();
    const {island, zone} = stopOf(one.at), loaded = keyOf(island, zone) === this.watched;
    const where = whereIs(one, loaded ? people.get(this.watched)?.get(one.id) : undefined, followed.boat, now, calm.matches), site = this.site(where.island);
    const spot = (stop: Stop): At | null => { const land = this.site(stop.island), cell = islands.find(({id}) => id === stop.island)?.cells.find(({id}) => id === stop.cell); return land && cell ? pointIn(land, cell, 0, -40) : null; };
    const from = !where.sea && loaded && this.drawn.feet.get(one.id) || spot(where), to = where.sea && spot(where.sea.to) || from;
    if (!site || !from || !to) return;
    const cell = this.exam?.island === where.island && this.exam.players.some(({one: {id}}) => id === one.id) ? this.exam.cell : where.cell;
    const level = levelOf(followed.k, this.stepsAt(site)), gone = where.sea?.gone ?? 0;
    // On a tall screen the text of the cell takes the lower part.
    const aside = level === "cell" && this.view.w < this.view.h ? (this.view.h - this.top - this.view.h * TEXT) / 2 / followed.k : 0;
    const camera = followed.lead(this.camera!, [from[0] + (to[0] - from[0]) * gone, from[1] + (to[1] - from[1]) * gone - MIDDLE * unitOf(site) + aside], time, calm.matches);
    if (camera.x !== this.camera!.x || camera.y !== this.camera!.y || camera.k !== this.camera!.k) { this.camera = camera; this.dirty = true; }
    const before = this.focus;
    this.focus = level === "park" ? {} : {island: where.island, zone: where.zone, ...(level === "cell" && {cell})};
    if (!same(before, this.focus)) { this.dirty = true; this.note(before); this.told(); }
  }

  zoom(factor: number, at: At = [this.view.w / 2, this.view.h / 2]) {
    if (this.followed) { this.followed.zoom(factor, this.overall.k, this.steps.cell * 1.4); return; }
    this.move((camera) => zoomAt(camera, this.view, at, factor), at);
  }
  pan(dx: number, dy: number, pinched = false) {
    if (this.followed && pinched) return;
    if (this.followed || this.parted) this.unfollow();
    this.move((camera) => ({...camera, x: camera.x - dx / camera.k, y: camera.y - dy / camera.k}));
  }

  private move(change: (camera: Camera) => Camera, at?: At) {
    if (!this.camera) return;
    const scaled = at || this.flying;
    this.opens = false;
    this.flying = null;
    this.greets = false;
    const wanted = change(this.camera);
    // While the whole park is in sight, the island under the pointer is the one to come close to.
    const pointed = at && !this.focus.island ? {...wanted, x: (at[0] - this.view.w / 2) / wanted.k + wanted.x, y: (at[1] - this.view.h / 2) / wanted.k + wanted.y} : wanted;
    // Only dragging leads to another island, and it never changes the level.
    const site = at && this.site(this.focus.island) || this.nearest(pointed, this.focus.island);
    const steps = this.stepsAt(site);
    const least = this.overall.k;
    const level: Level = scaled ? levelOf(Math.min(wanted.k, steps.cell * 1.4), steps) : this.focus.cell ? "cell" : this.focus.island ? "island" : "park";
    const close = site && level !== "park";
    // The free space shrinks from the park to the island on the way in, so that the camera does not jump.
    const area = close && at ? around(mix(this.whole, this.roomy(site, wanted.k), between(wanted.k, Math.sqrt(steps.park * steps.island), steps.island)), this.camera) : this.whole;
    this.camera = roam(wanted, area, this.view, least, Math.max(steps.cell * 1.4, this.camera.k));
    this.dirty = true;
    const focus: Focus = close ? {island: site.id, zone: site.id === this.focus.island ? this.focus.zone : this.busiest(site.id)} : {};
    if (!close && this.focus.island) this.leaving = this.focus.island;
    if (close && level === "cell") {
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
    const found = this.drawn.spots.filter((spot) => touches(spot, [x, y]));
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
    if (cell && !(this.followed && cell.id === this.focus.cell)) this.go({island: site.id, zone: this.focus.zone, cell: cell.id});
  }

  /** Moves the names of the cells to where they cover neither residents and their names nor what the cell is about, least of all those who do something together. */
  private nameCells(site: Site) {
    const k = this.camera!.k;
    const u = unitOf(site) * k;
    const cells = this.feed.islands.find(({id}) => id === site.id)!.cells;
    const art: Box[] = cells.flatMap((cell) => [this.art.clearOf(site.id, cell.id), this.art.smallOf(site.id, cell.id)].flatMap((all, small) => all.map(([x, y, w, h]) => { const [px, py] = toScreen(this.camera!, this.view, pointIn(site, cell, x, y)); return {x: px, y: py, w: w * u, h: h * u, weight: small ? 8 : 2}; })));
    const things = this.feed.things.get(this.watched) ?? [], sky = this.feed.overview!.sky;
    for (const cell of cells) {
      const lens = lensOf(things, site.id, cell.id, sky);
      if (!lens) continue;
      const [x, y] = toScreen(this.camera!, this.view, pointIn(site, cell, lens[0], lens[1]));
      art.push({x, y, w: lens[2] * u, h: lens[3] * u, weight: 8});
    }
    const figures: Box[] = this.drawn.spots.map(({x, y, size, acts}) => ({x: x - size * 0.2, y: y - size * 0.8, w: size * 0.4, h: size * 0.8, weight: acts ? 8 : 2}));
    const above: Box[] = [{x: 0, y: 0, w: this.view.w, h: this.top, weight: 3}, ...this.drawn.bubbles.map((box) => ({...box, weight: box.by ? 4 : 60}))];
    const players: Box[] = this.drawn.tags.filter(({plays}) => plays).map(({x, y, w, h}) => ({x, y, w, h, weight: 60}));
    const avoid: Box[] = [...this.drawn.busy, ...players, ...figures, ...above, ...art];
    const told = this.labels.parentElement!.querySelector<HTMLElement>("aside");
    if (told) avoid.push({x: told.offsetLeft, y: told.offsetTop, w: told.offsetWidth, h: told.offsetHeight, weight: 3});
    for (const sign of this.labels.querySelectorAll<HTMLElement>("[data-court]")) {
      const [x, y] = toScreen(this.camera!, this.view, [Number(sign.dataset.x), Number(sign.dataset.y)]);
      avoid.push({x: x - sign.offsetWidth / 2, y: y + sign.offsetTop, w: sign.offsetWidth, h: sign.offsetHeight, weight: 60});
    }
    for (const element of this.labels.children as HTMLCollectionOf<HTMLElement>) {
      const cell = cells.find(({id}) => id === element.dataset.cell);
      if (!cell) continue;
      const [w, h] = [element.offsetWidth, element.offsetHeight];
      const [ax, ay] = toScreen(this.camera!, this.view, [Number(element.dataset.x), Number(element.dataset.y)]);
      const shifts = HANGS.map(([side, down]) => [side * u, down * u]);
      const at = bestSpot({w, h}, shifts.map(([dx, dy]) => ({x: ax + dx - w / 2, y: ay + dy, far: (Math.abs(dx) + dy) / u})), avoid, this.named.get(cell.id));
      this.named.set(cell.id, at);
      const box = {x: ax + shifts[at][0] - w / 2, y: ay + shifts[at][1], w, h, weight: 4};
      avoid.push(box);
      // Other cells do without their names where those would hide somebody or what is told.
      element.classList.toggle("crowded", cell.id !== this.focus.cell && covers(box, [...above, ...figures]) > w * h * 0.3);
      element.dataset.shift = `translate(${shifts[at][0].toFixed(1)}px, ${shifts[at][1].toFixed(1)}px)`;
    }
  }

  /** Who was brought out from under the text already. After that the map is the visitor's. */
  private raised: string | null = null;
  private raise() {
    if (!this.camera || this.flying || this.raised === this.chosen) return;
    this.raised = this.chosen;
    const to = this.chosen && this.level === "cell" && narrow(this.view) ? aboveText(this.drawn, this.chosen, this.focus.cell ?? "", this.camera, this.view, this.top) : null;
    if (!to) return;
    if (calm.matches) this.camera = to; else this.flying = {from: this.camera, to, start: performance.now()};
    this.dirty = true;
  }

  private panels: Rect[] = [];
  private measuredAt = 0;
  /** What lies over the map. Most of it does not move with the camera, so it is not measured for every picture. */
  private covered(now: number): Rect[] {
    if (now - this.measuredAt < 400) return this.panels;
    this.measuredAt = now;
    this.panels = [...this.labels.parentElement!.querySelectorAll(".marks > .match, .heard h2 button, .heard ul, .zones button, .follow, .first, .minimap, .zoom, .zoom button, .past, .board, .finder > button, .world > aside, .world > .match")].map((one) => one.getBoundingClientRect()).filter(({width}) => width).map(({x, y, width: w, height: h}) => ({x, y, w, h}));
    return this.panels;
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
    if (this.followed) this.track(began); else this.raise();
    const speech = this.feed.speechIn(this.watched);
    if (speech.length !== this.lately) { this.lately = speech.length; this.dirty = true; this.told(); }
    const cloud = this.feed.clouds.at(this.feed.now()), shadow = cloud?.shadow?.id ?? "";
    if (shadow !== this.shadow) { this.shadow = shadow; this.dirty = true; }
    this.examine();
    if (calm.matches && !this.dirty) return;
    const shown = this.focus.island ?? this.nearest(this.camera)?.id ?? null;
    const near = this.focus.island ?? (this.flying ? this.leaving ?? undefined : undefined);
    const key = this.focus.island ? keyOf(this.focus.island, this.focus.zone ?? 1) : near ? this.watched : "";
    if (key || !this.flying) this.watched = key;
    this.crowds.look(this.watched, this.park.sites, this.camera, this.view, !!this.flying);
    this.places = this.crowds.placesOn(this.watched.split("/")[0]) ?? this.places;
    const c = this.canvas.getContext("2d")!;
    this.show = showAt(overview, this.feed.now());
    const sight = seen(this.camera, this.view), sky = this.art.turn(overview.sky, this.park.sites.flatMap((site): [string, string[]][] => {
      const island = meets(mapRect(site), sight) && islands.find(({id}) => id === site.id);
      return island ? [[site.id, island.cells.map(({id}) => id)]] : [];
    }), began);
    const scene: Scene = this.scene = {
      camera: this.camera, view: this.view, top: this.top, panels: this.covered(began), steps: this.stepsAt(this.site(near ?? shown ?? undefined)), park: this.park, islands: new Map(islands.map((island) => [island.id, island])), overview: {...overview, sky}, focus: near ?? null,
      people: this.present(this.watched), others: this.beside(), places: this.places, now: this.feed.now(), time: calm.matches ? 0 : began / 1000, still: calm.matches, unnamed: this.unnamed, chosen: this.chosen, art: this.art, christmas: overview.christmas ? this.decorations : null, zone: this.focus.zone ?? 1, overlays: this.overlays, speech: speech.filter(({by}) => !this.exam?.hidden.has(by)), ground: this.feed.ground.get(this.watched) ?? [], cloud, summons: this.feed.summons.get(this.watched) ?? [], exams: this.exam, things: this.feed.things.get(this.watched) ?? [], magic: this.magic, chatter: this.chatter, lights: () => { if (this.show !== null) paintFireworks(c, this.view, this.top, overview.sky, this.show, calm.matches); }, talking: new Set(this.drawn.bubbles.map(({by}) => by)), kept: this.kept,
    };
    this.dirty = false;
    const waited = this.drawn.waiting;
    this.drawn = paint(c, this.sprites, Math.min(2, devicePixelRatio), scene);
    // Where the signs of the matches hang comes with the pictures.
    if (waited && !this.drawn.waiting) this.told();
    const site = this.site(this.focus.island);
    const cell = this.level === "cell" && site;
    // The list beside the map says the same as the map.
    const lines = cell ? this.drawn.spots.map(({id, fishing}) => fishing ? id + fishing : "").join("") : "";
    if (lines !== this.lines) { this.lines = lines; this.told(); }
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
    parkSound.world(this);
    this.frames++;
    this.spent += performance.now() - began;
  }
}

const FISHING = {wait: "釣魚中", bite: "魚上鉤了", caught: "釣到了！"};
const doingNow = (one: Tracked, doing: Pose["do"], now: number, waterside: boolean, place: string, sky: Sky) => { if (one.held) return heldWords(one.held); const fishing = waterside && doing !== "walk" && doing !== "playing" && fishingAt(one, now); return fishing ? FISHING[fishing.phase] : doingAt(one, doing, place, sky); };
const SKY = {day: "白天", dusk: "傍晚", night: "夜晚"};

const matchPage = (island: Known, cell: Known["cells"][number], table: number): Opened => ({title: `${island.name}　${cell.name}`, address: `/${island.id}?table=${table}&here`});

export function World() {
  const [listed, setListed] = useState(false);
  const canvas = useRef<HTMLCanvasElement>(null);
  const labels = useRef<HTMLDivElement>(null);
  const [, redraw] = useReducer((n: number) => n + 1, 0);
  const [stage, setStage] = useState<Stage | null>(null);
  // Before the map reads the address.
  useState(chatWindow);
  useEffect(() => {
    const made = new Stage(canvas.current!, labels.current!, redraw);
    setStage(made);
    Object.assign(window, {park: made});
    const stop = made.start();
    return stop;
  }, []);

  const {key, pointers} = useGestures(canvas, stage && {pan: (dx, dy, pinched) => stage.pan(dx, dy, pinched), zoom: (factor, at) => stage.zoom(factor, at), tap: (at) => stage.tap(at), whole: () => stage.go({}), out: () => stage.out()}, "aside, .zones, .islands ul, .invite, .heard");

  const feed = stage?.data;
  const overview = feed?.overview;
  const focus = stage?.focus ?? {};
  const level: Level = focus.cell ? "cell" : focus.island ? "island" : "park";
  const island = feed?.islands.find(({id}) => id === focus.island);
  const cell = island?.cells.find(({id}) => id === focus.cell);
  const total = overview?.islands.flatMap(({zones}) => zones).reduce((sum, {residents}) => sum + residents, 0) ?? 0;
  const zones = overview?.islands.find(({id}) => id === focus.island)?.zones ?? [];
  const lively = livelyZones(zones, focus.zone);
  const zone = zones.find((one) => one.zone === (focus.zone ?? 1));
  const known = focus.island ? stage?.present(keyOf(focus.island, focus.zone ?? 1)) : undefined;
  const here = cell && known ? [...known.values()].map((one) => ({one, pose: poseAt(one, feed!.now())})).filter(({pose}) => pose?.cell === cell.id) : [];
  const waterside = Boolean(focus.island && cell && fishingSeats(focus.island, cell.id).length);
  const opened = stage?.opened;
  const followed = overview?.who?.find(({id}) => id === stage?.followed?.id);
  const {take, said} = useViewerPhoto(canvas, {scene: () => stage!.scene!, people: () => stage!.drawn.spots, now: () => feed!.server(), place: [island?.name, cell?.name], onShot: (shot) => stage!.open({title: "拍好的照片", address: null, shot, from: opened?.shot ? opened.from : opened ?? undefined})});
  const changed = island && feed?.things.get(keyOf(island.id, focus.zone ?? 1));
  const words = overview && island && cell ? wordsAt(island, cell, overview, changed) : [];
  const picked = here.find(({one}) => one.id === stage?.chosen);
  const matches = island && level !== "park" ? (zone?.tables ?? []).filter((one) => isOn(one) || isSoon(one, feed!.server())).flatMap((one) => { const {table} = one, found = island.cells.find(({id}) => id === one.cell); return found ? [{table, cell: found, page: matchPage(island, found, table), on: isOn(one)}] : []; }) : [];
  const court = useCourtSigns(level === "park" ? undefined : island?.id, focus.zone);
  const match = overview ? matchToSee(overview, focus) : undefined, venue = feed?.islands.find(({id}) => id === match?.island), board = venue?.cells.find(({id}) => id === match?.cell);
  const toMatch = match && venue && board && (() => { stage!.go({island: match.island, zone: match.zone}); stage!.open(matchPage(venue, board, match.table)); });
  const marks = useMemo(() => {
    if (!stage || !feed) return [];
    if (level === "park") return overview ? islandMarks(stage.park, overview).map(({open, ...mark}) => ({...mark, focus: open ? {island: mark.key} as Focus : null})) : [];
    const site = stage.site(focus.island);
    return site && island ? island.cells.map((one) => { const r = cellRect(site, one); return {key: one.id, x: r.x + r.w / 2, y: r.y + r.h * 0.02, name: one.name, note: "", focus: {island: island.id, zone: focus.zone, cell: one.id} as Focus}; }) : [];
  }, [stage, feed, stage?.park, overview, level, focus.island, focus.zone]);

  return (
    <main className={`world ${level}`} onKeyDown={key}>
      <canvas ref={canvas} tabIndex={0} role="application" aria-label="八爪樂園地圖。方向鍵移動，加號與減號縮放，Escape 退回上一層。" {...pointers} />
      <div className="marks" ref={labels} {...pointers}>
        {matches.map(({table, cell: at, page, on}) => { const sign = stage!.art.signOf(island!.id, at.id), [x, y] = pointIn(stage!.site(island!.id)!, at, ...sign.at), place = {"data-x": x, "data-y": y, "data-shift": `translate(${sign.shift[0]}px, ${sign.shift[1]}px)`}; return !on ? <span key={`table-${table}`} className="match soon" {...place}>下一場快開始</span> : <button key={`table-${table}`} type="button" className="match" {...place} aria-label={`看${page.title}的比賽`} onClick={() => stage!.open(page)}>比賽中</button>; })}
        {island && court.map(({cell: id, on}) => { const at = island.cells.find((one) => one.id === id), site = stage!.site(island.id); if (!at || !site) return null; const [x, y] = pointIn(site, at, 0, ROOF); return <button key={`court-${id}`} type="button" className={`match${on ? "" : " soon"}`} data-court data-x={x} data-y={y} aria-label={`${at.name}${on ? "開庭中" : "即將開庭"}，看公開審理`} onClick={() => stage!.open(COURT)}>{on ? "開庭中" : "即將開庭"}</button>; })}
        {marks.map((mark) => mark.focus ?
          <button key={mark.key} type="button" data-x={mark.x} data-y={mark.y} data-cell={mark.focus.cell} aria-current={mark.focus.cell === focus.cell && level === "cell" ? "location" : undefined} onClick={() => stage!.go(mark.focus!)}>{mark.name}{mark.note && <small>{mark.note}</small>}{level === "park" && matchesOf(overview!, mark.key) > 0 && <em>比賽中</em>}</button> :
          <span key={mark.key} data-x={mark.x} data-y={mark.y}>{mark.name}<small>{mark.note}</small></span>)}
      </div>
      <header>
        <nav aria-label="目前位置">
          <button type="button" onClick={() => stage?.go({})} disabled={level === "park"}>八爪樂園</button>
          {island && <button type="button" onClick={() => stage?.go({island: island.id, zone: focus.zone})} disabled={level === "island"}>{island.name}</button>}
          {cell && <button type="button" disabled>{cell.name}</button>}
          {overview && stage && <IslandList overview={overview} here={focus.island} onIsland={(id) => stage.go({island: id})} />}
          {overview?.who && stage && <FindList overview={overview} onFollow={(id) => stage.follow(id)} />}
          {stage && <Menu letters={overview?.letters} paper={overview?.paper} onOpen={(page) => stage.open(page)} onPhoto={overview && narrow(stage.view) ? take : undefined} />}
          <ToThree />
          {overview?.chat && stage && <ChatButton />}
          {overview?.board && stage && !opened && <button type="button" className="board" onClick={() => stage.open({title: "公告欄", address: "/board", what: "公告欄"})}>公告欄</button>}
        </nav>
        {overview && <FirstVisit onMatch={toMatch} />}
        <div className="count">
          <p role="status">{overview ? `${[SKY[overview.sky], overview.park && timesAt(feed!.server(), overview.park, narrow(stage!.view))].filter(Boolean).join("・")}・${headcount(overview, focus.island, narrow(stage!.view))}`.split(/(?<=・)/).map((part) => <span key={part}>{part}</span>) : feed?.full ? "現在觀眾滿了，請過幾分鐘再來。這一頁會自動再試。" : feed?.problem ? "暫時讀不到樂園，會自動再試。" : "正在讀取樂園。"}</p>
          {overview && <p>這些是大家的 AI，正在這裡放假</p>}
        </div>
        {overview && <Welcome {...overview} />}
        {feed && <Announcement outage={feed.outage} told={overview ?? null} now={feed.server()} />}
        {overview && stage && !feed!.outage.on && <BulletinBar list={current(overview.events, feed!.server())} everybody={overview.who} now={feed!.server()} onGo={(place) => stage.go(place)} onWho={(who) => stage.meet(who)} />}
      </header>
      {island && !cell && lively.length > 1 && <nav className="zones" aria-label="切換區">{lively.map(({zone: n, residents}) => <button key={n} type="button" aria-pressed={n === focus.zone} onClick={() => stage!.go({...focus, zone: n})}>第 {n} 區<small>{residents} 人</small></button>)}</nav>}
      {island && feed && <HeardList feed={feed} people={known} island={island} zone={focus.zone ?? 1} onGo={({cell: to, who}) => { stage!.chosen = who ?? null; stage!.go({island: island.id, zone: focus.zone, cell: to}); }} />}
      {stage && !opened && <PastButton onOpen={() => stage.open({title: "歷史廣播", address: null, past: true})} />}
      {stage && (followed || stage.parted) && <FollowBar name={followed?.name} bound={stage.followed?.boat ? overview?.islands.find(({id}) => id === stage.followed!.boat!.to.split("/")[0])?.name : undefined} onStop={() => stage.unfollow()} />}
      {overview && stage && <MiniMap park={stage.park} overview={overview} frame={(element) => { stage.corner = element; }} onPoint={(at) => stage.visit(at)} onIsland={(id) => stage.go({island: id})} onMatch={narrow(stage.view) && matches.some(({on}) => on) ? undefined : toMatch} />}
      <div className="zoom"><SoundButton round christmas={!!overview?.christmas} sky={overview?.sky ?? "day"} island={stage?.focus.island} />{overview && !narrow(stage!.view) && <CameraButton onTake={take} />}<button type="button" aria-label="拉近" onClick={() => stage?.zoom(1.6)}>＋</button><button type="button" aria-label="拉遠" onClick={() => stage?.zoom(1 / 1.6)}>－</button></div>
      {cell && <aside aria-label={cell.name}>
        <h2>{cell.name}</h2>
        {words.slice(0, 3).map((line) => <p key={line}>{line}</p>)}
        {matches.filter(({cell: at}) => at === cell).map(({table, page}) => <button key={table} type="button" className="look" onClick={() => stage!.open(page)}>看這裡的比賽</button>)}
        {picked && <p className="picked" role="status"><b>{picked.one.name}</b>{picked.one.player === "house" ? "樂園選手" : picked.one.player ? "參賽的程式" : picked.one.test ? "測試居民" : picked.one.kind === "human" ? "人類" : dutyOf(picked.one)?.title ?? pressOf(picked.one) ?? sortOf(picked.one.id)} · {doingNow(picked.one, picked.pose!.do, feed!.now(), waterside, `${island!.id}/${cell.id}`, overview!.sky)}</p>}
        {picked && dutyOf(picked.one) && <Job post={picked.one.post!} />}
        {picked && !picked.one.test && <MoreAbout key={picked.one.id} id={picked.one.id} />}
        {here.length > 0 && <button type="button" className="all" aria-expanded={listed} onClick={() => setListed(!listed)}>{listed ? "收起名單" : `看全部 ${here.length} 人`}</button>}
        <ul className={listed ? "listed" : undefined}>{here.map(({one, pose}) => <li key={one.id}><button type="button" aria-pressed={one.id === stage?.chosen} onClick={() => { stage!.chosen = one.id; redraw(); }}>{titled(one)}<small>{doingNow(one, pose!.do, feed!.now(), waterside, `${island!.id}/${cell.id}`, overview!.sky)}</small></button></li>)}</ul>
        {words.slice(3).map((line) => <p key={line}>{line}</p>)}
        <p className="source">{sourceOf(cell.id, changed)}</p>
      </aside>}
      <p className="said" role="status">{said}</p>
      {opened && <SmallWindow key={opened.address ?? opened.title} title={opened.title} address={opened.address} what={opened.what} onClose={() => stage!.open(opened.from ?? null)} onHome={(to) => stage!.home(to)}>
        {opened.shot ? <ViewerPhoto shot={opened.shot} onClose={() => stage!.open(opened.from ?? null)} /> : opened.coming ? <Schedule /> : opened.past ? <PastNews everybody={overview?.who} now={feed!.server()} onGo={(place) => { stage!.open(null); stage!.go(place); }} onWho={(who) => { stage!.open(null); stage!.meet(who); }} onOpen={(page) => stage!.open({...page, from: opened})} /> : <Recent onOpen={(page) => stage!.open({...page, from: opened})} />}
      </SmallWindow>}
    </main>
  );
}
