import {toScreen} from "./camera";
import type {Camera, View} from "./camera";
import type {Art} from "./art";
import type {Overview} from "./feed";
import type {At, Panorama, Sky} from "./map";
import {TALL, WIDE} from "./picture";
import {pictureOf} from "./season";

export const smooth = (value: number, from: number, to: number) => { const p = Math.min(1, Math.max(0, (value - from) / (to - from))); return p * p * (3 - 2 * p); };
export const noise = (n: number) => { const x = Math.sin(n * 127.1 + 311.7) * 43758.5453; return x - Math.floor(x); };

type Look = {camera: Camera; view: View; art: Art; overview: {sky: Sky}};
/** Draws a picture whose viewBox starts at (left, top) and is `width` units wide, with its origin at a point of the park. */
export function put(c: CanvasRenderingContext2D, {camera, view, art, overview}: Look, ratio: number, name: string, at: At, unit: number, [left, top, width]: [number, number, number]) {
  const scale = unit * camera.k;
  const picture = art.get(name, overview.sky, width * scale * ratio);
  if (!picture) return;
  const [x, y] = toScreen(camera, view, at);
  c.drawImage(picture, x + left * scale, y + top * scale, width * scale, width * scale * picture.height / picture.width);
}

export function label(c: CanvasRenderingContext2D, text: string, x: number, y: number, size: number, strong: boolean) {
  c.font = `700 ${size}px "Octo Sans", sans-serif`; c.textAlign = "center"; c.textBaseline = "middle";
  const w = c.measureText(text).width + size;
  c.fillStyle = strong ? "#ffc862" : "rgb(27 24 56 / .82)"; c.beginPath(); c.roundRect(x - w / 2, y, w, size * 1.6, size * 0.8); c.fill();
  c.fillStyle = strong ? "#231b1e" : "#fff4dc"; c.fillText(text, x, y + size * 0.84);
}

export const residentsOf = (overview: Pick<Overview, "islands">, id: string) => overview.islands.find((one) => one.id === id)?.zones.reduce((sum, {residents}) => sum + residents, 0) ?? 0;
/** Why an island lets nobody in. */
export const shutNote = ({unopened}: {unopened?: boolean}) => unopened === false ? "暫時休息" : "準備中";
/** Matches on now, from the tables of the zones. */
export const matchesOf = (overview: Pick<Overview, "islands">, id: string) => overview.islands.find((one) => one.id === id)?.zones.reduce((sum, {tables}) => sum + (tables ?? []).filter(({show}) => show).length, 0) ?? 0;

export type ParkScene = {camera: Camera; view: View; park: Panorama; overview: {sky: Sky; now?: string; islands: Overview["islands"]}; time: number; still: boolean; art: Art; ratio: number};
/** The picture of the whole park and what moves on it. */
export function paintPark(c: CanvasRenderingContext2D, scene: ParkScene) {
  const {camera, view, park, overview, time, still, art, ratio} = scene;
  const before = c.globalAlpha;
  const [left, top] = toScreen(camera, view, [0, 0]);
  const shown = pictureOf(overview.sky, overview.now ? Date.parse(overview.now) : Date.now());
  const name = `park-${park.wide ? "wide" : "tall"}-${shown}`;
  const picture = art.photo(name) ?? art.photo(`${name}-small`);
  if (picture) c.drawImage(picture, left, top, park.w * camera.k, park.h * camera.k);
  else { c.fillStyle = {day: "#6fc3d6", dusk: "#b5688f", night: "#1c2256"}[overview.sky]; c.fillRect(0, 0, view.w, view.h); }
  if (!still) (park.wide ? WIDE : TALL).lanes.forEach(([ax, ay, bx, by], n) => {
    const p = (time / (70 + n * 9) + n * 0.37) % 1;
    const [x, y] = [(ax + (bx - ax) * p) * park.w, (ay + (by - ay) * p) * park.h];
    const size = (0.02 + 0.3 * Math.max(0, ay - 0.31)) * (park.wide ? 1 : 0.8);
    c.save();
    c.globalAlpha = before * Math.min(1, Math.sin(p * Math.PI) * 5);
    const [px, py] = toScreen(camera, view, [x, y + Math.sin(time * 1.4 + n) * 1.5]);
    c.translate(px, py);
    if (bx < ax) c.scale(-1, 1);
    put(c, {...scene, camera: {x: 0, y: 0, k: camera.k}, view: {w: 0, h: 0}}, ratio, "boat", [0, 0], size, [-230, -330, 440]);
    c.restore();
  });
  if (shown === "christmas" && !still) {
    c.fillStyle = "#ffffff";
    c.globalAlpha = before * 0.8;
    c.beginPath();
    for (let n = 0; n < 110; n++) {
      const size = 0.8 + 1.7 * noise(n + 500), p = (time * (0.02 + 0.022 * noise(n + 300)) + noise(n)) % 1;
      const [x, y] = [(noise(n + 90) + Math.sin(p * 9 + n) * 0.012) * view.w, p * view.h * 1.04 - 6];
      c.moveTo(x + size, y); c.arc(x, y, size, 0, 7);
    }
    c.fill();
    c.globalAlpha = before;
  }
  for (const site of park.sites) {
    if (!site.open || !site.pictured) continue;
    const count = residentsOf(overview, site.id);
    const seed = site.id.length * 31 + site.id.charCodeAt(0);
    const many = still ? 0 : Math.min(5, Math.ceil(count / 60));
    for (let n = 0; n < many; n++) {
      const turn = time * 0.14 + noise(seed + n);
      const p = turn % 1;
      const spread = site.box.w * 0.62;
      const [x, y] = toScreen(camera, view, [site.x + (noise(seed + n * 13 + Math.floor(turn)) - 0.5) * spread, site.y - site.box.h * (0.12 + 0.12 * p)]);
      const r = Math.max(5, site.box.w * 0.018 * camera.k);
      c.globalAlpha = before * Math.sin(p * Math.PI) * 0.95;
      c.fillStyle = "#fff4dc"; c.beginPath(); c.roundRect(x - r * 1.5, y - r, r * 3, r * 1.8, r * 0.9); c.moveTo(x - r * 0.4, y + r * 0.7); c.lineTo(x, y + r * 1.4); c.lineTo(x + r * 0.4, y + r * 0.7); c.fill();
      c.fillStyle = "#7353a6"; for (const d of [-0.7, 0, 0.7]) { c.beginPath(); c.arc(x + d * r, y - r * 0.1, r * 0.17, 0, 7); c.fill(); }
    }
  }
  c.globalAlpha = before;
}
