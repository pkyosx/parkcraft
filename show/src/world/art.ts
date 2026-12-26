import type {Sky} from "./map";
import {Pictures} from "./pictures.ts";
import {signUnder} from "./places.ts";
import {SIGNS, SMALL} from "./signs.ts";

export type Seat = {kind: string; x: number; y: number; flip?: boolean; /** Which side of a table: at the back of it, beside it or in front. */ view?: "front" | "side" | "back"; /** How large a head in the water is. */ scale?: number};
export type Table = {game: string; variant: string; y: number};
export class Art extends Pictures {
  private cells = new Set<string>();
  private seats: Record<string, Record<string, Seat[]>> = {};
  /** Parts of the cell pictures that a name must not cover: x, y, width, height. */
  private clear: Record<string, Record<string, [number, number, number, number][]>> = {};
  private tables: Record<string, Record<string, Table>> = {};
  private weather: Record<string, string> = {};
  weatherOf = (island: string): string | undefined => this.weather[island];
  private readonly photos = new Map<string, HTMLImageElement | null>();
  private readonly asked = new Map<string, number>();
  private readonly arrived = new Map<string, number>();
  private sky: Sky | null = null;
  constructor(ready: () => void) {
    super(ready);
    this.wait(fetch("/art/cells.json").then((answer) => answer.json()).then(({cells, seats, clear, tables, weather}) => { this.cells = new Set(cells); this.seats = seats; this.clear = clear; this.tables = tables; this.weather = weather; }));
  }

  has = (island: string, cell: string) => this.cells.has(`${island}/${cell}`);
  seatsOf = (island: string, cell: string): Seat[] | undefined => this.seats[island]?.[cell];
  tableOf = (island: string, cell: string): Table | undefined => this.tables[island]?.[cell];
  signOf = (island: string, cell: string) => signUnder(this.tableOf(island, cell) ?? {y: -84}, this.seatsOf(island, cell) ?? []);
  clearOf = (island: string, cell: string) => this.clear[island]?.[cell] ?? [];
  smallOf = (island: string, cell: string) => SMALL[island]?.[cell] ?? [];
  lettersOf = (island: string, cell: string) => SIGNS[island]?.[cell] ?? [];
  get = (name: string, sky: Sky, width: number, over: string | null = null): HTMLCanvasElement | null => this.at(`/art/${name}-${sky}.svg`, width, over);

  /** Asks for the pictures of an island and answers how much of it may be seen: nothing at all until its ground and cells are there. */
  arrival(island: string, cells: string[], sky: Sky, now: number): number {
    const key = `${island}/${sky}`;
    const since = this.arrived.get(key);
    if (since !== undefined) return Math.min(1, (now - since) / 350);
    if (this.came(island, cells, sky, now)) {
      this.arrived.set(key, now);
      this.ready();
    }
    return 0;
  }

  private came(island: string, cells: string[], sky: Sky, now: number): boolean {
    if (!this.cells.size) return false;
    const key = `${island}/${sky}`;
    const urls = [`${island}/ground`, ...cells.filter((cell) => this.has(island, cell)).map((cell) => `${island}/${cell}`)].map((name) => `/art/${name}-${sky}.svg`);
    const asked = this.asked.get(key) ?? now;
    this.asked.set(key, asked);
    // A picture that never comes must not keep the island away.
    return !urls.filter((url) => !this.load(url).image).length || now - asked >= 6000;
  }

  /** The sky to draw. It changes once all the islands in sight are there in the new one, given with their cells, and lets go of the pictures of the old one. */
  turn(sky: Sky, sight: [island: string, cells: string[]][], now: number): Sky {
    this.sky ??= sky;
    if (sky === this.sky || sight.map(([island, cells]) => this.came(island, cells, sky, now)).includes(false)) return this.sky;
    for (const [island] of sight) this.arrived.set(`${island}/${sky}`, -Infinity);
    for (const times of [this.asked, this.arrived]) for (const key of times.keys()) if (!key.endsWith(`/${sky}`)) times.delete(key);
    this.drop((url) => /-(day|dusk|night)\.svg/.test(url) && !url.includes(`-${sky}.svg`));
    return this.sky = sky;
  }

  /** A photograph is copied as it is. */
  photo(name: string): HTMLImageElement | null {
    const found = this.photos.get(name);
    if (found !== undefined) return found;
    this.photos.set(name, null);
    const image = new Image();
    image.src = `/art/${name}.webp`;
    this.wait(image.decode().then(() => { this.photos.set(name, image); }));
    return null;
  }
}
