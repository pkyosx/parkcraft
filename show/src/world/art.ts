import type {Sky} from "./map";

export type Seat = {kind: string; x: number; y: number; flip?: boolean; /** Which side of a table: at the back of it, beside it or in front. */ view?: "front" | "side" | "back"};
export type Table = {game: string; variant: string; y: number};
/** Pictures are drawn once in about the size needed and then only copied. */
const WIDTHS = [128, 256, 512, 1024, 2048, 4096];
type Picture = {image: HTMLImageElement | null; made: Map<number, HTMLCanvasElement>};

export class Art {
  private cells = new Set<string>();
  private seats: Record<string, Record<string, Seat[]>> = {};
  /** Parts of the cell pictures that a name must not cover: x, y, width, height. */
  private clear: Record<string, Record<string, [number, number, number, number][]>> = {};
  private tables: Record<string, Record<string, Table>> = {};
  private weather: Record<string, string> = {};
  weatherOf = (island: string): string | undefined => this.weather[island];
  private readonly photos = new Map<string, HTMLImageElement | null>();
  private readonly pictures = new Map<string, Picture>();
  private readonly asked = new Map<string, number>();
  private readonly arrived = new Map<string, number>();
  private fresh = 0;
  loading = 0;
  constructor(private readonly ready: () => void) {
    this.wait(fetch("/art/cells.json").then((answer) => answer.json()).then(({cells, seats, clear, tables, weather}) => { this.cells = new Set(cells); this.seats = seats; this.clear = clear; this.tables = tables; this.weather = weather; }));
  }

  has = (island: string, cell: string) => this.cells.has(`${island}/${cell}`);
  seatsOf = (island: string, cell: string): Seat[] | undefined => this.seats[island]?.[cell];
  tableOf = (island: string, cell: string): Table | undefined => this.tables[island]?.[cell];
  clearOf = (island: string, cell: string) => this.clear[island]?.[cell] ?? [];
  /** At most one large picture is drawn per frame, so that zooming does not stutter. */
  frame() { this.fresh = 0; }

  get(name: string, sky: Sky, width: number): HTMLCanvasElement | null {
    const url = `/art/${name}-${sky}.svg`;
    const picture = this.load(url);
    const size = WIDTHS.find((one) => one >= width) ?? WIDTHS[WIDTHS.length - 1];
    const {image, made} = picture;
    if (image && !made.has(size) && (this.fresh < 1 || !made.size)) {
      this.fresh++;
      const canvas = document.createElement("canvas");
      canvas.width = size;
      canvas.height = Math.ceil(size * image.naturalHeight / image.naturalWidth);
      canvas.getContext("2d")!.drawImage(image, 0, 0, canvas.width, canvas.height);
      // One smaller or larger version is kept to show while the next is made.
      if (made.size > 1) made.delete([...made.keys()][0]);
      made.set(size, canvas);
    }
    return made.get(size) ?? [...made.values()].pop() ?? null;
  }

  /** Asks for the pictures of an island and answers how much of it may be seen: nothing at all until its ground and cells are there. */
  arrival(island: string, cells: string[], sky: Sky, now: number): number {
    const key = `${island}/${sky}`;
    const since = this.arrived.get(key);
    if (since !== undefined) return Math.min(1, (now - since) / 350);
    if (!this.cells.size) return 0;
    const urls = [`${island}/ground`, ...cells.filter((cell) => this.has(island, cell)).map((cell) => `${island}/${cell}`)].map((name) => `/art/${name}-${sky}.svg`);
    const asked = this.asked.get(key) ?? now;
    this.asked.set(key, asked);
    const missing = urls.filter((url) => !this.load(url).image).length;
    // A picture that never comes must not keep the island away.
    if (missing && now - asked < 6000) return 0;
    this.arrived.set(key, now);
    return 0;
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

  private load(url: string): Picture {
    const found = this.pictures.get(url);
    if (found) return found;
    const image = new Image();
    const picture: Picture = {image: null, made: new Map()};
    this.pictures.set(url, picture);
    image.src = url;
    this.wait(image.decode().then(() => { picture.image = image; }));
    return picture;
  }

  private wait(work: Promise<unknown>) {
    this.loading++;
    work.catch(() => {}).finally(() => { this.loading--; this.ready(); });
  }
}
