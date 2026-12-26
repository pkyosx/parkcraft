import type {Sky} from "./map";

/** Whoever stands on the map has a light edge with a thin dark one around it. The ground may have the colour of a figure, but never of both. */
/** At night the light one is blue and less bright, so that nobody looks like a sticker. */
export const LIGHT: Record<Sky, string> = {day: "#fff8e6", dusk: "#fff8e6", night: "#b4c8ff"}, DARK = "#1f1838";
/** In the units that figures are drawn in, about 262 for one who stands. */
const WIDE = {light: 3.6, dark: 2.2};
/** What a picture needs around a figure for its edge. */
export const RIM_ROOM = WIDE.light + WIDE.dark + 1;
const TURNS = 16;

/** How far both reach from the figure in the pixels of its picture. Far away they stay wide enough to be seen. */
export const reachAt = (size: number) => { const light = Math.max(0.8, WIDE.light * size); return {light, dark: light + Math.max(0.6, WIDE.dark * size)}; };

let shape: HTMLCanvasElement | undefined;
/** Draws the edge of `figure`, which has to be drawn on top. Nothing in it should be faint, or its edge gets thin; what shines around something that `glows` is left out. */
export function rim(to: CanvasRenderingContext2D, figure: CanvasImageSource, w: number, h: number, size: number, sky: Sky, glows = false) {
  shape ??= document.createElement("canvas");
  if (shape.width < w || shape.height < h) [shape.width, shape.height] = [Math.max(shape.width, w), Math.max(shape.height, h)];
  const c = shape.getContext("2d")!, reach = reachAt(size);
  c.globalCompositeOperation = "source-over"; c.clearRect(0, 0, shape.width, shape.height);
  c.drawImage(figure, 0, 0);
  // Each time what is faint gets fainter, and what is solid stays.
  if (glows) for (let n = 0; n < 4; n++) { c.globalCompositeOperation = "destination-in"; c.drawImage(shape, 0, 0); }
  c.globalCompositeOperation = "source-in";
  for (const [color, far] of [[DARK, reach.dark], [LIGHT[sky], reach.light]] as const) {
    c.fillStyle = color; c.fillRect(0, 0, w, h);
    for (let n = 0; n < TURNS; n++) to.drawImage(shape, 0, 0, w, h, Math.cos(n * 2 * Math.PI / TURNS) * far, Math.sin(n * 2 * Math.PI / TURNS) * far, w, h);
  }
}
