import type {At} from "./map";
import type {Tracked} from "./residents";
import type {Posture} from "./sprites";
import {drawSoup, nameOf} from "./things.ts";

/** What somebody has just treated everybody around to, as the server tells of it. */
export type Treat = {item: string; t: string};
/** How long it can be seen: longer than the page takes to ask again. */
export const SHOWN = 6;

/** The treat that is seen at that moment, which is a little in the past. */
export function treatAt({treat, asleep}: Pick<Tracked, "treat" | "asleep">, now: number): {at: number; treat: Treat} | null {
  if (!treat || asleep) return null;
  const at = (now - Date.parse(treat.t)) / 1000;
  return at >= 0 && at < SHOWN ? {at, treat} : null;
}

export const treatWords = (name: string, {item}: Treat) => `${name}請大家吃一鍋${nameOf(item) ?? "好東西"}！`;

/** Whether somebody has soup left at that moment. */
export const hasSoup = ({holding, asleep}: Pick<Tracked, "holding" | "asleep">, now: number) =>
  !asleep && holding.some(({item, from, until}) => item === "soup" && Date.parse(from) <= now && (!until || now < Date.parse(until)));

/** Its bowl in front of the chest, with the steam below the face. The feet are at `feet`. */
export function bowl(c: CanvasRenderingContext2D, feet: At, scale: number, left: boolean, posture: Posture, time: number) {
  const [x, y] = posture === "ground" ? [left ? -40 : 40, -56] : [left ? -4 : 4, -88];
  c.save(); c.translate(feet[0] + x * scale, feet[1] + y * scale); c.scale(0.55 * scale, 0.55 * scale);
  drawSoup(c, time);
  c.restore();
}
