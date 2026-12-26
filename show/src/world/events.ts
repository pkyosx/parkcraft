import type {Art} from "./art";
import {toScreen} from "./camera.ts";
import type {Camera, View} from "./camera.ts";
import type {Passing} from "./fireworks.ts";
import {cellRect, mapRect, pointIn, unitOf} from "./map.ts";
import type {At, Cell, Island, Panorama, Site, Sky} from "./map.ts";
import {TALL, WIDE} from "./picture.ts";

/** Seconds that each of them is seen. The server forgets them after a minute, so this and the delay of the page must fit in it. */
export const LASTS: Record<string, number> = {shower: 40, meteor: 14, ship: 45, octopus: 42};

/** How far an event is, in seconds, while it is going on. */
export function going(passing: Passing[] | undefined, id: string, now: number, island?: string | null): number | null {
  for (const one of passing ?? []) {
    if (one.id !== id || one.island && island !== undefined && one.island !== island) continue;
    const since = (now - Date.parse(one.at)) / 1000;
    if (since >= 0 && since < LASTS[id]) return since;
  }
  return null;
}

/** Shooting stars: when, from where in the view, how long their way is. */
const STARS: [number, number, number, number][] = [[0.4, 0.78, 0.05, 0.42], [3.2, 0.42, 0.03, 0.26], [4.1, 0.95, 0.12, 0.34], [7.6, 0.6, 0.06, 0.5], [10.4, 0.3, 0.08, 0.24]];
/** The one that hangs there without motion: above the island, not in front of a face. */
const hangs = (narrow: boolean): (typeof STARS)[number] => [0, 0.66, narrow ? 0 : -0.06, 0.3];
function meteor(c: CanvasRenderingContext2D, view: View, top: number, since: number, still: boolean) {
  const unit = Math.min(view.w, view.h * 1.2);
  c.save();
  c.lineCap = "round";
  for (const [start, u, v, way] of still ? [hangs(view.w < 600)] : STARS) {
    const p = still ? 0.6 : (since - start) / 1.7;
    if (p <= 0 || p >= 1) continue;
    const at = (q: number): [number, number] => [u * view.w - q * way * unit, top + v * view.h + q * way * unit * 0.46];
    const [head, tail] = [at(p), at(Math.max(0, p - 0.42))];
    const light = c.createLinearGradient(...head, ...tail);
    light.addColorStop(0, "#fffbe8"); light.addColorStop(0.25, "rgb(255 232 170 / .85)"); light.addColorStop(1, "rgb(190 200 255 / 0)");
    c.globalAlpha = Math.min(1, p * 8, (1 - p) * 4); c.strokeStyle = light; c.lineWidth = Math.max(3.5, unit * 0.008);
    c.beginPath(); c.moveTo(...head); c.lineTo(...tail); c.stroke();
    c.fillStyle = "#fffbe8"; c.beginPath(); c.arc(...head, Math.max(4, unit * 0.009), 0, 7); c.fill();
  }
  c.restore();
}

/** A steamer that sails by, with lit windows after sunset. `x`, `y` is the middle of its waterline, `s` half its length. */
function steamer(c: CanvasRenderingContext2D, x: number, y: number, s: number, sky: Sky, time: number) {
  const lit = sky !== "day", tone = (day: string, dusk: string, night: string) => ({day, dusk, night})[sky];
  c.save();
  c.translate(x, y); c.scale(s / 100, s / 100);
  c.fillStyle = tone("#ffffff", "#ffe0d0", "#b9c3ee");
  for (let n = 0; n < 4; n++) { const p = (time * 0.16 + n / 4) % 1; c.globalAlpha = 0.5 * (1 - p); c.beginPath(); c.arc(8 - p * 62, -84 - p * 34, 7 + p * 14, 0, 7); c.fill(); }
  c.globalAlpha = 1;
  c.fillStyle = tone("#e2586a", "#b8476a", "#713a66"); c.fillRect(0, -82, 17, 30);
  c.fillStyle = tone("#fff4dc", "#efc9b8", "#8f8bbb"); c.fillRect(0, -74, 17, 7);
  c.beginPath(); c.roundRect(-52, -56, 96, 24, 5); c.fill();
  c.beginPath(); c.roundRect(-68, -36, 128, 18, 4); c.fill();
  c.fillStyle = lit ? "#ffd97a" : "#7fb6d8";
  for (let n = 0; n < 6; n++) c.fillRect(-43 + n * 14, -50, 8, 9);
  for (let n = 0; n < 8; n++) c.fillRect(-60 + n * 14.5, -31, 8, 8);
  c.fillStyle = tone("#4b3d8a", "#44306f", "#262050");
  c.beginPath(); c.moveTo(-94, -20); c.lineTo(100, -20); c.quadraticCurveTo(92, 2, 74, 4); c.lineTo(-76, 4); c.quadraticCurveTo(-90, 0, -94, -20); c.fill();
  c.fillStyle = tone("#ffc862", "#e0a060", "#a98457"); c.fillRect(-93, -15, 189, 4);
  c.strokeStyle = tone("#ffffff", "#ffe0d0", "#a5b4ea"); c.globalAlpha = 0.75; c.lineWidth = 3; c.lineCap = "round";
  c.beginPath(); c.moveTo(-98, 7); c.quadraticCurveTo(-50, 2, 0, 7); c.quadraticCurveTo(50, 12, 98, 6); c.moveTo(-122, 12); c.lineTo(-84, 12); c.stroke();
  c.restore();
}

/** A place in the water. `behind` is on the far side of the island, which covers what is lower. */
export type Water = {at: At; behind: boolean};
/** Where something tall stands before the sea behind a cell, on its left (-130) or right (130). */
const BUILT: Record<string, number[]> = {"gate/arch": [-130, 130], "reversi/garden": [-130], "reversi/castlegate": [-130, 130], "hearts/balloon": [-130]};
/** The sea on every free side of the cells by the shore, where the octopus looks out. A boat lies to the right of a pier. */
export function seaBeside(site: Site, cells: Cell[], listed: string[]): Water[] {
  const land = new Set(cells.map(({col, row}) => `${col}/${row}`));
  return cells.filter(({id}) => listed.includes(id)).flatMap((cell): Water[] => {
    const free = (right: number, down: number) => !land.has(`${cell.col + right}/${cell.row + down}`);
    const near = (x: number, y: number, behind = false): Water => ({at: pointIn(site, cell, x, y), behind});
    return [
      ...free(0, -1) ? [130, -130].filter((x) => !BUILT[`${site.id}/${cell.id}`]?.includes(x)).map((x) => near(x, -276, true)) : [],
      ...free(-1, 0) ? [near(-290, -60)] : [],
      ...free(1, 0) && cell.id !== "pier" ? [near(290, -60)] : [],
      ...free(0, 1) ? [near(0, 115)] : [],
    ];
  });
}
/** Open water near an island in the picture of the whole park, away from the names. */
export function waterNear(park: Panorama, site: Site): At {
  const {places, lanes} = park.wide ? WIDE : TALL, known = places.find(({id}) => id === site.id)?.water;
  if (known) return [known[0] * park.w, known[1] * park.h];
  const far = ([x, y]: At) => Math.hypot(x - site.x, y - site.y);
  return lanes.map(([x1, y1, x2, y2]): At => [(x1 + (x2 - x1) * 0.6) * park.w, (y1 + (y2 - y1) * 0.6) * park.h]).sort((a, b) => far(a) - far(b))[0];
}
/** Whether something of that size out of the water is in full view: beside the header, or below it on a phone, and not under the small map. */
export function inView([x, y]: At, size: number, view: View, top: number): boolean {
  const half = size * 0.6, high = y - size * 0.85;
  if (x < half || x > view.w - half || y > view.h - 8 || high < 4) return false;
  if (view.w < 600) return high >= top - 4;
  return (high >= top || x > 330 && x < view.w - 330) && !(x > view.w - 340 && y > view.h - 190);
}
/** One look out of the water, in seconds: up, stay, down, and gone until it comes up at the next place. */
const LOOK = {up: 0.7, stay: 5, down: 0.7, gone: 0.6};
/** Which place it is at, and how far out of the water, from 0 to 1. */
export function peek(since: number): {turn: number; out: number} {
  const whole = LOOK.up + LOOK.stay + LOOK.down + LOOK.gone, t = since % whole;
  const p = Math.max(0, Math.min(1, t / LOOK.up, (LOOK.up + LOOK.stay + LOOK.down - t) / LOOK.down));
  return {turn: Math.floor(since / whole), out: p * p * (3 - 2 * p)};
}
/** The octopus of the park, seen down to its cheeks. `x`, `y` is the water in front of it, `size` its width. */
function octopus(c: CanvasRenderingContext2D, art: Art, sky: Sky, x: number, y: number, size: number, out: number, time: number) {
  const picture = art.get("octopus", sky, size * c.getTransform().a);
  if (!picture || out <= 0) return;
  const u = size / 64, foot = (62 - 47 * out + Math.sin(time * 2.3) * 1.6 * out) * u;
  c.save();
  c.globalAlpha = 0.18 * out; c.fillStyle = "#1b1440";
  c.beginPath(); c.ellipse(x, y + 3 * u, 38 * u, 7 * u, 0, 0, 7); c.fill();
  c.globalAlpha = 1;
  c.save();
  c.beginPath(); c.rect(x - 60 * u, y - 90 * u, 120 * u, 92 * u); c.clip();
  c.translate(x, y + foot); c.rotate(Math.sin(time * 1.4) * 0.06 * out);
  c.drawImage(picture, -34 * u, -66 * u, 68 * u, 72 * u);
  c.restore();
  c.strokeStyle = sky === "day" ? "#e8fbf4" : sky === "dusk" ? "#ffd0b4" : "#a5b4ea"; c.lineCap = "round";
  for (const [half, low, width, strength] of [[28, 2, 3.4, 0.9], [42, 7, 2.4, 0.55]]) {
    const w = half * (1 + 0.08 * Math.sin(time * 2.7 + low)) * u;
    c.globalAlpha = strength * (0.4 + 0.6 * out); c.lineWidth = width * u;
    c.beginPath(); c.moveTo(x - w, y + low * u); c.quadraticCurveTo(x - w / 2, y + (low + 4) * u, x, y + (low + 1) * u); c.quadraticCurveTo(x + w / 2, y + (low + 4) * u, x + w, y + low * u); c.stroke();
  }
  c.restore();
}

const share = (n: number) => { const x = Math.sin(n * 127.1 + 311.7) * 43758.5453; return x - Math.floor(x); };
type Area = {x: number; y: number; w: number; h: number};
/** Sunlit rain over a part of the view, with rings where it lands in the sea. */
function shower(c: CanvasRenderingContext2D, area: Area, since: number, still: boolean, close: boolean, atSea: (x: number, y: number) => boolean = () => true) {
  const strength = still ? 1 : Math.min(1, since / 3, (LASTS.shower - since) / 6);
  const time = still ? 0 : since;
  const {x, y, w, h} = area;
  c.save();
  c.beginPath(); c.rect(x, y, w, h); c.clip();
  if (close) {
    const light = c.createLinearGradient(x, y, x + w * 0.6, y + h);
    light.addColorStop(0, "rgb(255 236 160 / .3)"); light.addColorStop(1, "rgb(255 236 160 / 0)");
    c.globalAlpha = strength; c.fillStyle = light; c.fillRect(x, y, w, h);
  } else {
    c.save(); c.translate(x + w / 2, y + h / 2); c.scale(w / 2, h / 2);
    const shade = c.createRadialGradient(0, 0, 0.2, 0, 0, 1);
    shade.addColorStop(0, "rgb(70 100 170 / .42)"); shade.addColorStop(1, "rgb(70 100 170 / 0)");
    c.globalAlpha = strength; c.fillStyle = shade; c.fillRect(-1, -1, 2, 2); c.restore();
    c.globalAlpha = strength;
    for (const [tone, low] of [["#9fb2d8", 0.03], ["#dfe8f8", 0]] as const) {
      c.fillStyle = tone; c.beginPath();
      for (const [u, v, r] of [[0.24, 0.13, 0.1], [0.4, 0.09, 0.13], [0.58, 0.08, 0.14], [0.76, 0.13, 0.1]]) { c.moveTo(x + (u + r) * w, y + v * h + low * w); c.ellipse(x + u * w, y + v * h + low * w, r * w, r * w * 0.6, 0, 0, 7); }
      c.fill();
    }
  }
  const drops = Math.round((close ? 150 : 60) * Math.min(1.3, 0.5 + w * h / 1400000));
  const long = close ? Math.max(14, h * 0.032) : Math.max(5, h * 0.09);
  c.lineCap = "round"; c.strokeStyle = "#ffffff"; c.lineWidth = close ? 1.8 : 1.6; c.globalAlpha = (close ? 0.62 : 0.9) * strength;
  c.beginPath();
  for (let n = 0; n < drops; n++) {
    const p = (share(n) + time * (0.95 + share(n + 400) * 0.5)) % 1;
    const [px, py] = [x + (share(n + 90) * 1.15 - p * 0.08) * w, y + (p * 1.1 - 0.05) * h];
    c.moveTo(px, py); c.lineTo(px - long * 0.22, py + long);
  }
  c.stroke();
  if (close) {
    c.lineWidth = 1.4; c.globalAlpha = 0.5 * strength;
    c.beginPath();
    for (let n = 0; n < 110; n++) {
      const turn = time * 1.1 + share(n + 700), p = turn % 1, seed = n + Math.floor(turn) * 53;
      const [px, py, r] = [x + share(seed + 7) * w, y + (0.12 + 0.88 * share(seed + 31)) * h, 3 + p * 13];
      if (!atSea(px, py)) continue;
      c.moveTo(px + r, py); c.ellipse(px, py, r, r * 0.36, 0, 0, 7);
    }
    c.stroke();
  }
  c.restore();
}

export type Weather = {camera: Camera; view: View; /** Where the header ends. */ top: number; park: Panorama; /** The island whose map is on the screen, or none for the whole park. */ island: Pick<Island, "id" | "cells"> | null; art: Art; passing: Passing[] | undefined; now: number; still: boolean; sky: Sky};
/** A rainbow that stands on the sea behind an island and reaches up to the header. */
function rainbow(c: CanvasRenderingContext2D, {x, y, half}: {x: number; y: number; half: number}, apex: number, since: number, still: boolean) {
  const shown = still ? 1 : Math.max(0, Math.min(1, (since - 12) / 5)) * Math.min(1, (LASTS.shower - since) / 6);
  if (shown <= 0 || y < apex + 20) return;
  const band = Math.max(4, Math.min(9, (y - apex) / 11)), low = y + (y - apex) * 0.6;
  c.save(); c.lineWidth = band + 0.5;
  ["#ff8f8f", "#ffc37a", "#fff0a0", "#a5ecb4", "#96d2ff", "#c9b4ff"].forEach((tone, n) => { c.globalAlpha = 0.72 * shown; c.strokeStyle = tone; c.beginPath(); c.ellipse(x, low, half - n * band, low - apex - (n + 0.5) * band, 0, Math.PI, Math.PI * 2); c.stroke(); });
  c.restore();
}
type Look = Pick<Weather, "camera" | "view" | "top" | "art" | "passing" | "now" | "still" | "sky">;
/** The octopus of an island, if its turn is on that side of the island. */
function lookOut(c: CanvasRenderingContext2D, {camera, view, top, art, passing, now, still, sky}: Look, site: Site, cells: Cell[], behind: boolean) {
  const one = passing?.find(({id, island}) => id === "octopus" && island === site.id), since = going(passing, "octopus", now, site.id);
  if (!one || since === null) return;
  const size = 105 * unitOf(site) * camera.k, {turn, out} = still ? {turn: 0, out: 1} : peek(since);
  const inSight = (listed: string[]) => seaBeside(site, cells, listed).map((water) => ({...water, at: toScreen(camera, view, water.at)})).filter(({at}) => inView(at, size, view, top));
  // A phone shows only a part of the island, which may be another one.
  const listed = inSight(one.cells ?? []), seen = listed.length ? listed : inSight(cells.map(({id}) => id));
  const here = seen[turn % seen.length];
  if (here?.behind === behind) octopus(c, art, sky, ...here.at, size, out, still ? 0 : since);
}
/** What is on the sea behind an island: the octopus, a rainbow at the end of the rain, and a steamer from side to side of the view. */
export function paintBehind(c: CanvasRenderingContext2D, look: Look, site: Site, cells: Cell[]) {
  const {camera, view, top, passing, now, still, sky} = look, before = c.globalAlpha;
  const rain = going(passing, "shower", now, site.id), whole = mapRect(site);
  if (rain !== null) {
    const narrow = view.w < 600;
    const [x, y] = toScreen(camera, view, [whole.x + whole.w / 2, whole.y + (narrow ? 88 : 40) * unitOf(site)]);
    // Between the two halves of a wide header there is room up to the edge.
    rainbow(c, {x, y, half: Math.min(whole.w * camera.k * 0.36, narrow ? view.w * 0.46 : Infinity)}, narrow ? top + 4 : 10, rain, still);
  }
  const ship = going(passing, "ship", now, site.id);
  if (ship !== null) {
    const s = Math.max(38, 105 * unitOf(site) * camera.k), y = Math.max(top + s * 0.9, toScreen(camera, view, [0, mapRect(site).y])[1] - s * 0.3);
    steamer(c, -s * 1.4 + (view.w + s * 2.8) * (still ? 0.5 : ship / LASTS.ship), y + (still ? 0 : Math.sin(ship * 1.3) * s * 0.02), s, sky, still ? 0 : ship);
  }
  lookOut(c, look, site, cells, true);
  c.globalAlpha = before;
}
/** What happens by itself, on top of the map. Residents hear of the same things. */
export function paintEvents(c: CanvasRenderingContext2D, look: Weather) {
  const {camera, view, top, park, island, art, passing, now, still, sky} = look;
  if (!passing?.length) return;
  c.globalAlpha = 1;
  if (island) {
    const rain = going(passing, "shower", now, island.id);
    const site = park.sites.find(({id}) => id === island.id);
    if (rain !== null && site) {
      const shore = 62 * unitOf(site) * camera.k;
      const land = island.cells.map((cell) => { const {x, y, w, h} = cellRect(site, cell), [left, high] = toScreen(camera, view, [x, y]); return {left: left - shore, high: high - shore, right: left + w * camera.k + shore, low: high + h * camera.k + shore}; });
      shower(c, {x: 0, y: 0, w: view.w, h: view.h}, rain, still, true, (x, y) => !land.some(({left, high, right, low}) => x > left && x < right && y > high && y < low));
    }
  } else for (const {id, box, pictured} of park.sites) {
    const rain = pictured ? going(passing.filter((one) => one.island), "shower", now, id) : null;
    if (rain === null) continue;
    const [x, y] = [(box.x - camera.x) * camera.k + view.w / 2, (box.y - box.h * 0.1 - camera.y) * camera.k + view.h / 2];
    shower(c, {x, y, w: box.w * camera.k, h: box.h * 1.1 * camera.k}, rain, still, false);
  }
  for (const site of park.sites) {
    if (island) { if (site.id === island.id) lookOut(c, look, site, island.cells, false); continue; }
    const since = site.pictured ? going(passing.filter(({island}) => island), "octopus", now, site.id) : null;
    if (since === null) continue;
    octopus(c, art, sky, ...toScreen(camera, view, waterNear(park, site)), Math.max(34, park.w * camera.k * (park.wide ? 0.045 : 0.1)), still ? 1 : peek(since).out, still ? 0 : since);
  }
  const ship = island ? null : going(passing, "ship", now);
  if (ship !== null) {
    const {horizon} = park.wide ? WIDE : TALL, s = park.w * camera.k * (park.wide ? 0.03 : 0.055);
    const [clear, y] = toScreen(camera, view, [horizon.clear, horizon.y]);
    c.save();
    // It passes behind everything in the picture that is nearer.
    c.beginPath(); c.rect(0, 0, view.w, view.h);
    for (const outline of horizon.front) { outline.forEach((at, n) => { const [px, py] = toScreen(camera, view, at); if (n) c.lineTo(px, py); else c.moveTo(px, py); }); c.closePath(); }
    c.clip("evenodd");
    steamer(c, still ? clear : -s * 1.4 + (view.w + s * 2.8) * ship / LASTS.ship, y + (still ? 0 : Math.sin(ship * 1.3) * s * 0.02), s, sky, still ? 0 : ship);
    c.restore();
  }
  const stars = going(passing, "meteor", now, island?.id);
  if (stars !== null) meteor(c, view, top, stars, still);
}
