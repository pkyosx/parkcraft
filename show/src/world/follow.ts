import {flight} from "./camera.ts";
import {heldWords, unnamed} from "./captive.ts";
import type {Captive} from "./captive";
import type {Camera} from "./camera";
import type {Overview} from "./feed";
import type {At} from "./map";
import {DOING, poseAt} from "./residents.ts";
import type {Tracked} from "./residents";
import {dutyOf, sortOf, titled} from "./staff.ts";
import type {Aboard} from "../grid/voyage";

/** Where an AI is and what it does, as the server knows it right now. */
export type Who = {id: string; name: string; /** Missing for everybody but the test residents. */ kind?: "tester"; post?: string; /** island/zone/cell; of somebody on a boat, where that left. */ at: string; /** Missing for somebody who just stands there. */ does?: "walk" | "sit" | "sleep" | "play" | "boat"; table?: number; /** Set while it is kept in the cottage. */ held?: Captive};
export type Stop = {island: string; zone: number; cell: string};
export type Where = Stop & {/** On a boat: how much of the way between two piers is done, from 0 to 1. */ sea?: {to: Stop; gone: number}};
export type Row = {id: string; name: string; /** What it is, for who has no post. */ sort?: "測試" | ReturnType<typeof sortOf>; island: string; doing: string};
type Park = Pick<Overview, "who" | "aboard"> & {islands: Pick<Overview["islands"][number], "id" | "name">[]};

const GLIDE = 900;
/** In units of the park: what moves less than this does not move the camera. */
const SLACK = 12;
/** Whoever is further away than this from one picture to the next did not walk or sail there. */
const JUMP = 8, FASTEST = 0.5;
const SAYS = {walk: DOING.walk, sit: DOING.sit, sleep: DOING.rest, play: DOING.playing, boat: "搭船中"};
const order = new Intl.Collator("zh-Hant");
const plain = (text: string) => text.normalize("NFKC").toLowerCase().trim();

export function stopOf(at: string): Stop {
  const [island, zone, cell] = at.split("/");
  return {island, zone: Number(zone), cell: cell ?? "pier"};
}

/** Every AI whose name has `text` in it, by name. */
export function find({who = [], islands, aboard}: Park, text = ""): Row[] {
  const nameOf = (id?: string) => islands.find((one) => one.id === id)?.name;
  // Those without a verdict have no name to look for.
  return who.filter(({held}) => !unnamed(held)).map((one): Row => {
    const to = one.does === "boat" && nameOf(aboard?.find(({id}) => id === one.id)?.to.split("/")[0]);
    return {id: one.id, name: titled(one), sort: one.kind === "tester" ? "測試" : dutyOf(one) ? undefined : sortOf(one.id), island: nameOf(stopOf(one.at).island) ?? "", doing: one.held ? heldWords(one.held) : to ? `搭船去${to}` : one.does ? SAYS[one.does] : DOING.stand};
  }).filter(({name}) => plain(name).includes(plain(text))).sort((a, b) => order.compare(a.name, b.name));
}

/** The boat that somebody is on. The page runs behind the server, so one that has landed there is still at sea here. */
export const boatOf = (had: Aboard | null, id: string, aboard: Aboard[] = [], now: number): Aboard | null => had && Date.parse(had.arrive) > now ? had : aboard.find((one) => one.id === id) ?? null;

/** `seen` is the resident in the zone that is loaded. With `still` nobody is shown between two places. */
export function whereIs(one: Pick<Who, "at">, seen: Tracked | undefined, boat: Aboard | null, now: number, still = false): Where {
  const [leave, arrive] = boat ? [Date.parse(boat.leave), Date.parse(boat.arrive)] : [0, 0];
  if (boat && now < arrive) return {...stopOf(boat.from), sea: {to: stopOf(boat.to), gone: still ? 0 : Math.max(0, (now - leave) / Math.max(1, arrive - leave))}};
  const stop = stopOf(one.at), pose = seen && poseAt(seen, now);
  return pose ? {...stop, cell: pose.cell} : stop;
}

/** Keeps the camera on one AI. */
export class Follow {
  boat: Aboard | null = null;
  readonly id: string;
  k: number;
  private glide: {from: Camera; start: number} | null;
  private last: {at: At; time: number} | null = null;
  /** Without `from` it is there at once. */
  constructor(id: string, k: number, from: Camera | null, time: number) { this.id = id; this.k = k; this.glide = from && {from, start: time}; }

  /** Where the camera is going, null once it is there. */
  get goal(): Camera | null { return this.glide && this.last && {x: this.last.at[0], y: this.last.at[1], k: this.k}; }

  zoom(factor: number, least: number, most: number) { this.k = Math.min(most, Math.max(least, this.k * factor)); }

  /** The next camera, for an AI that is at `at` when the clock of the browser says `time`. */
  lead(camera: Camera, at: At, time: number, still = false): Camera {
    const {last} = this, far = last ? Math.hypot(at[0] - last.at[0], at[1] - last.at[1]) : 0;
    const jumps = last && far > SLACK + JUMP + (time - last.time) * FASTEST;
    if (last && !jumps) { const part = far > SLACK ? 1 - SLACK / far : 0; at = [last.at[0] + (at[0] - last.at[0]) * part, last.at[1] + (at[1] - last.at[1]) * part]; }
    this.last = {at, time};
    if (still) this.glide = null; else if (jumps) this.glide = {from: camera, start: time};
    const to = {x: at[0], y: at[1], k: this.k};
    if (!this.glide) return to;
    const {from, start} = this.glide, progress = (time - start) / GLIDE;
    if (progress >= 1) this.glide = null;
    return flight(from, to, progress);
  }
}
