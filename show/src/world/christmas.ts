import {Pictures} from "./pictures.ts";

/** Asks for nothing before the first picture is wanted, so the page costs no more while the switch is off. */
export class Decorations extends Pictures {
  private names: Set<string> | null = null;
  /** Null where there is no such picture, or not yet. */
  urlOf(name: string): string | null {
    if (!this.names) {
      this.names = new Set();
      this.wait(fetch("/art/xmas/list.json").then((answer) => answer.json()).then((names: string[]) => { this.names = new Set(names); }));
    }
    return this.names.has(name) ? `/art/xmas/${name}.svg` : null;
  }
  of(name: string, width: number): HTMLCanvasElement | null {
    const url = this.urlOf(name);
    return url ? this.at(url, width) : null;
  }
}

/** A hat for a resident of the grid world, whose middle is at `x`, `y`. The middle of its brim is at 50, 68 of the picture, which is 104 wide. */
export function hat(c: CanvasRenderingContext2D, pictures: Decorations, x: number, y: number, r: number, ratio: number) {
  const wide = r * 1.9, picture = pictures.at("/art/staff/santa-hat.svg", wide * ratio);
  if (picture) c.drawImage(picture, x - wide * 50 / 104, y - r * 0.7 - wide * 68 / 104, wide, wide * 84 / 104);
}

const FLAKES = 70;
const part = (n: number) => { const x = Math.sin(n * 127.1) * 43758.5453; return x - Math.floor(x); };
/** Snow in front of everything, the same few flakes on every screen. */
export function snow(c: CanvasRenderingContext2D, {w, h}: {w: number; h: number}, seconds: number) {
  c.save(); c.fillStyle = "#fff"; c.globalAlpha = 0.8; c.beginPath();
  for (let n = 0; n < FLAKES; n++) {
    const p = (part(n) + seconds * (0.03 + 0.03 * part(n + 200))) % 1, r = 1.2 + 1.6 * part(n + 400);
    const x = part(n + 600) * w + Math.sin(p * 9 + n) * 14, y = p * (h + 12) - 6;
    c.moveTo(x + r, y); c.arc(x, y, r, 0, 7);
  }
  c.fill(); c.restore();
}
