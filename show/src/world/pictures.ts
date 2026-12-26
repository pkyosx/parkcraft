/** Pictures are drawn once in about the size needed and then only copied. */
const WIDTHS = [128, 256, 512, 1024, 2048, 4096];
/** Darkens what is drawn so far with red, green and blue, as strongly as the fourth number says. */
export function shade(c: CanvasRenderingContext2D, [r, g, b, p]: readonly number[]) {
  c.globalCompositeOperation = "source-atop";
  c.fillStyle = `rgb(${r} ${g} ${b} / ${p})`;
  c.fillRect(0, 0, c.canvas.width, c.canvas.height);
  c.globalCompositeOperation = "source-over";
}
type Picture = {image: HTMLImageElement | null; made: Map<number, HTMLCanvasElement>};

export class Pictures {
  private readonly pictures = new Map<string, Picture>();
  private fresh = 0;
  loading = 0;
  /** Asks for another frame: with less motion there is none by itself. */
  protected readonly ready: () => void;
  constructor(ready: () => void) { this.ready = ready; }

  /** Takes over what `other` has loaded, to draw it in sizes of its own. */
  share(other: Pictures): this {
    for (const [url, {image}] of other.pictures) if (image) this.pictures.set(url, {image, made: new Map()});
    return this;
  }

  /** At most one large picture is drawn per frame, so that zooming does not stutter. */
  frame() { this.fresh = 0; }

  /** `over` is a picture of the same size that belongs on top. Both become one, so that it costs nothing more to show. */
  at(url: string, width: number, over: string | null = null): HTMLCanvasElement | null {
    const top = over ? this.load(over).image : null;
    const picture = top ? this.both(url, over!) : this.load(url);
    const size = WIDTHS.find((one) => one >= width) ?? WIDTHS[WIDTHS.length - 1];
    const {image, made} = picture;
    if (image && !made.has(size) && this.fresh > 0 && made.size) this.ready();
    else if (image && !made.has(size)) {
      this.fresh++;
      const canvas = document.createElement("canvas");
      canvas.width = size;
      canvas.height = Math.ceil(size * image.naturalHeight / image.naturalWidth);
      const c = canvas.getContext("2d")!;
      c.drawImage(image, 0, 0, canvas.width, canvas.height);
      if (top) c.drawImage(top, 0, 0, canvas.width, canvas.height);
      // One smaller or larger version is kept to show while the next is made.
      if (made.size > 1) made.delete([...made.keys()][0]);
      made.set(size, canvas);
    }
    return made.get(size) ?? [...made.values()].pop() ?? null;
  }

  private both(url: string, over: string): Picture {
    const key = `${url} ${over}`, found = this.pictures.get(key), {image} = this.load(url);
    if (found && found.image === image) return found;
    const picture: Picture = {image, made: new Map()};
    this.pictures.set(key, picture);
    return picture;
  }

  protected load(url: string): Picture {
    const found = this.pictures.get(url);
    if (found) return found;
    const image = new Image();
    const picture: Picture = {image: null, made: new Map()};
    this.pictures.set(url, picture);
    image.src = url;
    this.wait(image.decode().then(() => { picture.image = image; }));
    return picture;
  }

  /** Safari holds on to the memory of a canvas long after nothing refers to it, unless its size is taken away. */
  protected drop(which: (url: string) => boolean) {
    for (const [url, {made}] of this.pictures) if (which(url)) {
      for (const canvas of made.values()) canvas.width = canvas.height = 0;
      this.pictures.delete(url);
    }
  }

  protected wait(work: Promise<unknown>) {
    this.loading++;
    work.catch(() => {}).finally(() => { this.loading--; this.ready(); });
  }
}
