import {Pictures, shade} from "./pictures.ts";
import {RIM_ROOM, rim} from "./rim.ts";
import type {Sky} from "./map";
import type {Resident} from "./residents";

export type Outfit = "junior" | "middle" | "senior";
export type Duty = {title: string; outfit: Outfit; /** What it wears and carries: pictures of web/art/staff that lie over the octopus, the last on top. */ gear?: string[]};
/** The colour tells the rank: juniors are blue, the middle is green and seniors are pink. */
const DUTIES = new Map<string, Duty>([
  ["police", {title: "警察", outfit: "junior", gear: ["badge.svg"]}], ["prosecutor", {title: "檢察官", outfit: "middle", gear: ["briefcase.svg"]}], ["judge", {title: "法官", outfit: "middle", gear: ["gavel.svg"]}],
  ["pier", {title: "碼頭接待", outfit: "junior", gear: ["flag.svg"]}], ["night", {title: "夜間管家", outfit: "junior", gear: ["lantern.svg"]}],
]);

/** Null for everybody who is not on the staff, and for a post that this page does not know. */
export const dutyOf = ({post}: Pick<Resident, "post">): Duty | null => DUTIES.get(post ?? "") ?? null;

/** What to call an AI without a post. The park gives out the ids: islander- to those who live here and guest- to AIs that signed up from outside. */
export const sortOf = (id: string): "居民" | "遊客" | "AI" => id.startsWith("islander-") ? "居民" : id.startsWith("guest-") ? "遊客" : "AI";

/** A name with the post in front, unless the name says it already. */
export function titled(one: Pick<Resident, "name" | "post">, name = one.name): string {
  const title = dutyOf(one)?.title;
  return title && !name.includes(title) ? `${title}・${name}` : name;
}

const IN_HAND = ["briefcase.svg", "gavel.svg", "gavel-senior.svg", "flag.svg", "lantern.svg"];
/** The same without what is carried in the hand; what is worn stays. */
export const emptyHanded = ({gear = [], ...duty}: Duty): Duty => ({...duty, gear: gear.filter((file) => !IN_HAND.includes(file))});
/** Where each octopus holds other things, in the pixels of its picture. */
const GRIPS: Record<Outfit, [number, number]> = {junior: [86, 88], middle: [86, 88], senior: [104, 88]};

/** What gives light, and is not darkened at night. */
const LIT = ["lantern.svg"];

/** The octopuses are up to 121 wide, so only what they carry gains by more than 128. */
const WIDTHS = [32, 64, 128, 256, 512];
/** As tall as the other residents, in the units that they are drawn in. */
const TALL = 262;
/** Pixels around the picture for its edge. `unit` is a unit of the figures in its pixels. */
const roomOf = (unit: number) => Math.ceil(RIM_ROOM * unit) + 1;

/** Whether somebody whose feet are at `x`, `y` is touched there. What the staff carry, on the side `holds`, belongs to them. */
export function touches({x, y, size, holds = 0}: {x: number; y: number; size: number; holds?: number}, [px, py]: readonly [number, number]): boolean {
  const aside = px - x;
  return py < y + 22 && py > y - size && (Math.abs(aside) < Math.max(14, size * 0.25) || aside * holds > 0 && Math.abs(aside) < size * 0.5);
}

type Size = {naturalWidth: number; naturalHeight: number};
/** The canvas for an octopus `width` wide and its gear, which is in the pixels of the octopus and may reach beyond it on the right and below. */
export function sheetOf(octopus: Size, gear: Size[], width: number): {w: number; h: number; k: number} {
  const k = width / octopus.naturalWidth;
  return {w: Math.ceil(Math.max(octopus.naturalWidth, ...gear.map((one) => one.naturalWidth)) * k), h: Math.ceil(Math.max(octopus.naturalHeight, ...gear.map((one) => one.naturalHeight)) * k), k};
}

/** The staff are octopuses, the same picture in every posture. */
export class Staff extends Pictures {
  /** Of one sky only, so that there are never more than a few. */
  private readonly tinted = new Map<string, HTMLCanvasElement>();
  private sky: Sky = "day";

  private get({outfit, gear = []}: Duty, width: number, sky: Sky, dim: readonly number[]) {
    const {image} = this.load(`/art/staff/${outfit}.svg`);
    const there = gear.filter((file) => this.load(`/art/staff/${file}`).image), carried = there.map((file) => this.load(`/art/staff/${file}`).image!);
    if (!image) return null;
    if (sky !== this.sky) { this.tinted.clear(); this.sky = sky; }
    const size = WIDTHS.find((one) => one >= width || one === 128 && !there.length) ?? WIDTHS[WIDTHS.length - 1], key = `${outfit}/${there}/${size}`;
    let canvas = this.tinted.get(key);
    if (!canvas) {
      const lone = document.createElement("canvas"), {w, h, k} = sheetOf(image, carried, size), unit = image.naturalHeight * k / TALL, room = roomOf(unit);
      [lone.width, lone.height] = [w + 2 * room, h + 2 * room];
      const c = lone.getContext("2d")!;
      c.imageSmoothingQuality = "high";
      const lay = (one: HTMLImageElement) => c.drawImage(one, room, room, one.naturalWidth * k, one.naturalHeight * k);
      lay(image); carried.forEach((one, n) => { if (!LIT.includes(there[n])) lay(one); });
      shade(c, dim);
      carried.forEach((one, n) => { if (LIT.includes(there[n])) lay(one); });
      canvas = document.createElement("canvas");
      [canvas.width, canvas.height] = [lone.width, lone.height];
      const whole = canvas.getContext("2d")!;
      rim(whole, lone, lone.width, lone.height, unit, sky, there.some((file) => LIT.includes(file)));
      whole.drawImage(lone, 0, 0);
      this.tinted.set(key, canvas);
    }
    return {canvas, image, size, room: roomOf(image.naturalHeight * size / image.naturalWidth / TALL)};
  }

  /** The feet are at `x`, `y`; `step` goes from 0 to 1 while walking. False until the picture is there. */
  draw(c: CanvasRenderingContext2D, duty: Duty, x: number, y: number, scale: number, {step, asleep, flip, sky, dim, ratio, inHand}: {step: number | null; asleep: boolean; flip: boolean; sky: Sky; dim: readonly number[]; ratio: number; /** Draws something else around the origin, turned like the octopus but never mirrored. */ inHand?: () => void}): boolean {
    const picture = this.get(duty, TALL * scale * ratio, sky, dim);
    if (!picture) return false;
    const {canvas, image, size, room} = picture, k = TALL / image.naturalHeight, wide = image.naturalWidth * k, turn = (step ?? 0) * Math.PI * 2;
    c.save();
    c.translate(x, y); c.scale(scale, scale);
    c.fillStyle = "rgb(0 0 0 / .34)"; c.beginPath(); c.ellipse(0, 1, 70, 10, 0, 0, 7); c.fill();
    c.save();
    c.translate(0, 6 - Math.abs(Math.sin(turn)) * 14); c.rotate(asleep ? 0.12 : Math.sin(turn) * 0.06); c.scale(flip ? -1 : 1, asleep ? 0.88 : 1);
    c.drawImage(canvas, -wide / 2 - room * wide / size, -TALL - room * wide / size, canvas.width * wide / size, canvas.height * wide / size);
    if (inHand) { const [gx, gy] = GRIPS[duty.outfit]; c.translate(gx * k - wide / 2, gy * k - TALL); if (flip) c.scale(-1, 1); inHand(); }
    c.restore();
    if (asleep) {
      c.strokeStyle = "#fff4dc"; c.lineCap = c.lineJoin = "round";
      for (const [at, up, z] of [[92, 190, 9], [116, 226, 12], [144, 268, 15]]) { c.lineWidth = z * 0.55; c.beginPath(); c.moveTo(at - z, -up - z); c.lineTo(at + z, -up - z); c.lineTo(at - z, -up + z); c.lineTo(at + z, -up + z); c.stroke(); }
    }
    c.restore();
    return true;
  }
}
