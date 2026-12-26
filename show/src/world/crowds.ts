import {meets, seen} from "./camera.ts";
import type {Camera, View} from "./camera";
import {busiestOf} from "./counts.ts";
import type {WorldFeed} from "./feed";
import {fishingSeats} from "./fishing.ts";
import type {Left} from "./ground";
import {mapRect} from "./map.ts";
import type {Site} from "./map";
import {pressSeats} from "./press.ts";
import {CROWD, Places, STANDING, seatsFor} from "./places.ts";
import type {Art, Seat} from "./art";
import type {Tracked} from "./residents";
import type {Thing} from "./states";
import type {Summon} from "./summons";

/** Who is on an island beside the one in focus, and what lies there. */
export type Crowd = {zone: number; people: Map<string, Tracked>; places: Places; ground: Left[]; summons: Summon[]; things: Thing[]};
/** How far beyond the edge an island that was in sight still counts, as a part of the view, so that it does not come and go. */
const EDGE = 0.05;

/** The open islands in sight, given those that were. While the camera flies it only passes the others, so none is added. */
export function inView(sites: Site[], camera: Camera, view: View, had: string[], flying: boolean): string[] {
  const sight = seen(camera, view), {x, y, w, h} = sight, wide = {x: x - w * EDGE, y: y - h * EDGE, w: w * (1 + 2 * EDGE), h: h * (1 + 2 * EDGE)};
  return sites.filter((site) => site.open && (had.includes(site.id) ? meets(mapRect(site), wide) : !flying && meets(mapRect(site), sight))).map(({id}) => id);
}

/** One zone of every island in sight, with the places of its residents, which they keep when another island comes into focus. */
export class Crowds {
  private readonly shown = new Map<string, {zone: number; places: Places}>();
  private read = "";
  private readonly feed: Pick<WorldFeed, "overview" | "islands" | "everybody" | "ground" | "summons" | "things" | "watch">;
  private readonly art: Pick<Art, "seatsOf" | "clearOf" | "smallOf">;
  private readonly seats = new Map<string, Seat[]>();
  constructor(feed: Crowds["feed"], art: Crowds["art"]) { this.feed = feed; this.art = art; }

  private seatsOf(island: string, id: string): Seat[] {
    const key = `${island}/${id}`, had = this.seats.get(key);
    if (had) return had;
    const cells = this.feed.islands.find((one) => one.id === island)?.cells ?? [], cell = cells.find((one) => one.id === id), below = cell && cells.find(({col, row}) => col === cell.col && row === cell.row + 1);
    // The places by the news stand show every face above the sign of the hall below.
    const press = pressSeats(island, id), under = below && !press.length ? this.art.clearOf(island, below.id) : [];
    // Around the boards of a pier there is water.
    const made = [...seatsFor([...this.art.seatsOf(island, id) ?? STANDING, ...press], [...this.art.clearOf(island, id), ...this.art.smallOf(island, id)], under, id === "pier" ? 0 : CROWD), ...fishingSeats(island, id)];
    this.seats.set(key, made);
    return made;
  }

  /** `focus` is the zone in focus, as `keyOf` has it; without one the whole park is shown, and nobody. */
  look(focus: string, sites: Site[], camera: Camera, view: View, flying: boolean) {
    const [main, zone] = focus.split("/");
    const near = focus ? inView(sites, camera, view, [...this.shown.keys()], flying).filter((id) => id !== main) : [];
    for (const id of this.shown.keys()) if (id !== main && !near.includes(id)) this.shown.delete(id);
    if (focus) this.show(main, Number(zone));
    for (const id of near) this.show(id, busiestOf(this.feed.overview?.islands.find((one) => one.id === id)?.zones ?? [], this.zoneOn(id)));
    const keys = this.zones;
    if (keys.join() === this.read) return;
    this.read = keys.join();
    this.feed.watch(keys);
  }

  private show(island: string, zone: number) {
    if (this.zoneOn(island) !== zone) this.shown.set(island, {zone, places: new Places((cell) => this.seatsOf(island, cell))});
  }

  /** All that are read, as `keyOf` has them. */
  get zones(): string[] { return [...this.shown].map(([id, one]) => `${id}/${one.zone}`); }
  zoneOn = (island: string): number | undefined => this.shown.get(island)?.zone;
  placesOn = (island: string): Places | undefined => this.shown.get(island)?.places;

  /** The islands beside the one in focus whose residents are known by now. */
  beside(focus: string): Map<string, Crowd> {
    return new Map([...this.shown].flatMap(([id, {zone, places}]) => {
      const key = `${id}/${zone}`, people = key === focus ? undefined : this.feed.everybody(key);
      return people ? [[id, {zone, people, places, ground: this.feed.ground.get(key) ?? [], summons: this.feed.summons.get(key) ?? [], things: this.feed.things.get(key) ?? []}] as const] : [];
    }));
  }
}
