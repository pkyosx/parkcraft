import type {At, Cell} from "./map";
import {Pictures} from "./pictures.ts";
import type {LookParts} from "../face";

/** A program that somebody has handed in for matches, while it is being summoned and shortly after. */
export type Summon = {id: string; name: string; color: number; /** What its author has chosen to look like. */ look?: LookParts; status: "waiting" | "casting" | "summoned" | "fizzled"; since: string};
/** Everything from 0 to 1. `body` is how clearly somebody can be seen, `smoke` how far it has gone. */
export type Spell = {light: number; body: number; flash: number; smoke: number; /** It has come, and is no longer a shadow. */ whole: boolean; says: string};

/** Seconds after which somebody who waits is shown as a faint shadow that does not get any further. */
const LONG = 180;
/** How long what came of it stands there. The words stay as long as the server tells of it. */
const STAYS = 60;
const FLASH = 1.4, SMOKE = 3.5, GONE = 0.6;
export const MOST = 3;

export function spellAt({status, since}: Pick<Summon, "status" | "since">, now: number, still: boolean): Spell {
  const at = Math.max(0, (now - Date.parse(since)) / 1000), none = {light: 0, body: 0, flash: 0, smoke: 0, whole: false};
  const breath = still ? 1 : 0.85 + 0.15 * Math.sin(at * 2.4);
  if (status === "waiting" && at > LONG) return {...none, light: 0.35 * breath, body: 0.5, says: "還在召喚"};
  if (status === "waiting") return {...none, light: breath, says: "正在召喚"};
  if (status === "casting") return {...none, light: breath, body: still ? 0.6 : 0.3 + 0.55 * (1 - Math.exp(-at / 6)), says: "慢慢成形"};
  if (status === "summoned") return {...none, light: at < STAYS ? 0.8 : 0.2, body: at < STAYS ? 1 : 0, flash: still ? at < STAYS ? 0.75 : 0 : Math.max(0, 1 - at / FLASH), whole: true, says: "召喚成功"};
  // Whoever wants no motion sees the smoke once, without the shadow that it comes from.
  return {...none, body: still ? 0 : Math.max(0, 1 - at / GONE) * 0.8, smoke: still ? at < STAYS ? 0.01 : 0 : at < SMOKE ? Math.max(0.01, at / SMOKE) : 0, says: "召喚法術失敗"};
}

/** Next to the booth where programs are handed in. */
export const summonedAt = (cells: Cell[]) => cells.find(({things}) => things.includes("報名櫃台"));

/** Where the pictures lie around the feet: left, top, width, height, in the units of a figure. They are the same at any time of day. */
const PICTURES = {"circle-dim": [-205, -110, 410, 185], "circle-lit": [-205, -110, 410, 185], flash: [-190, -390, 380, 390], smoke: [-180, -300, 360, 300]} as const;

export class Magic extends Pictures {
  /** `at` is where the feet are, `scale` the size of a figure there. */
  private put(c: CanvasRenderingContext2D, name: keyof typeof PICTURES, [x, y]: At, scale: number, ratio: number, strength: number, grown = 1) {
    const [left, top, w, h] = PICTURES[name], size = scale * grown, picture = strength > 0 && this.at(`/art/summon/${name}.svg`, w * size * ratio);
    if (!picture) return;
    c.save(); c.globalAlpha *= strength;
    c.drawImage(picture, x + left * size, y + top * size, w * size, h * size);
    c.restore();
  }
  ground(c: CanvasRenderingContext2D, {light, flash}: Spell, at: At, scale: number, ratio: number) {
    this.put(c, "circle-dim", at, scale, ratio, 1); this.put(c, "circle-lit", at, scale, ratio, light); this.put(c, "flash", at, scale, ratio, flash);
  }
  smoke(c: CanvasRenderingContext2D, {smoke}: Spell, [x, y]: At, scale: number, ratio: number) {
    if (smoke) this.put(c, "smoke", [x, y - smoke * 60 * scale], scale, ratio, 1 - smoke, 1 + smoke * 0.6);
  }
}
