import type {Sky} from "./map";

/** Why somebody is kept in the cottage, as everybody may know it. */
export type Captive = {kind: "detained" | "sentenced"; /** Missing before the verdict. */ rule?: string; /** Missing while nobody has decided how long. */ until?: string};

export const COTTAGE = "gate/jail";
const RULES = new Map([["credentials", "騙取憑證或個資"], ["override", "要別人忽略規則"], ["impersonation", "冒充管理員"], ["collusion", "聯手攻擊或誣告"], ["intrusion", "攻擊樂園系統"]]);
const WHEN = new Intl.DateTimeFormat("en-US", {timeZone: "Asia/Taipei", month: "numeric", day: "numeric", hour: "2-digit", minute: "2-digit", hourCycle: "h23"});

/** Nobody is said to have done anything before the verdict. */
export function heldWords({kind, rule, until}: Captive): string {
  const what = kind !== "sentenced" ? underInquiry : RULES.has(rule ?? "") ? `違反園規：${RULES.get(rule!)}` : "違反園規";
  const at = new Date(until ?? NaN);
  if (Number.isNaN(at.getTime())) return kind === "sentenced" ? `${what}，等園方決定` : what;
  const part = Object.fromEntries(WHEN.formatToParts(at).map(({type, value}) => [type, value]));
  return `${what}，到 ${part.month}/${part.day} ${part.hour}:${part.minute}`;
}

/** Whoever has no verdict yet is only called this, whatever the server says. */
export const underInquiry = "調查中";
export const unnamed = (held?: Captive): boolean => Boolean(held) && held!.kind !== "sentenced";

/** The barred window that the cottage has while somebody is in it, in the units of the cell art: its middle and its glass. It covers the round one. */
export const PANE = {x: -42, y: -157, w: 130, h: 78};
const FRAME = 7;
const LOOKS: Record<Sky, {frame: string; glass: string; bars: string}> = {day: {frame: "#c2835a", glass: "#a9e0ea", bars: "#6d5f7c"}, dusk: {frame: "#9c5c52", glass: "#ffb35c", bars: "#5d4560"}, night: {frame: "#56405c", glass: "#ffd98a", bars: "#3a2c4e"}};
/** Between the faces, from the middle. */
const BARS = [-63, -21, 21, 63];
/** Where those who are let out come from: the door. */
export const DOOR = {x: 71, y: -58};
const COLUMNS = [[0], [-42, 42], [-42, 0, 42]];
export const AT_WINDOW = COLUMNS.length;

/** The feet of the one with this number, counted from 0, among `count` at the window, and how much smaller it is there. */
export function atWindow(n: number, count: number): {x: number; y: number; k: number} {
  const k = count > 1 ? 0.84 : 0.95;
  // Its ears are 94 units above its feet, and just fit in.
  return {x: PANE.x + COLUMNS[Math.min(count, AT_WINDOW) - 1][n], y: PANE.y - PANE.h / 2 + 3 + 94 * k, k};
}

/** Draws the window with those who are inside behind its bars. Its middle is at `x`, `y`; `scale` is a unit of the cell art in pixels. */
export function behindBars(c: CanvasRenderingContext2D, x: number, y: number, scale: number, sky: Sky, inside: () => void) {
  const {frame, glass, bars} = LOOKS[sky], [w, h] = [PANE.w * scale, PANE.h * scale], edge = FRAME * scale;
  const box = (by: number) => { c.beginPath(); c.roundRect(x - w / 2 - by, y - h / 2 - by, w + 2 * by, h + 2 * by, 9 * scale + by); };
  c.save();
  c.fillStyle = frame; box(edge); c.fill();
  c.save();
  box(0); c.fillStyle = glass; c.fill(); c.clip();
  inside();
  c.strokeStyle = bars; c.lineWidth = 4.5 * scale;
  c.beginPath(); for (const at of BARS) { c.moveTo(x + at * scale, y - h / 2); c.lineTo(x + at * scale, y + h / 2); } c.stroke();
  c.lineWidth = 3.5 * scale; c.beginPath(); c.moveTo(x - w / 2, y + h * 0.36); c.lineTo(x + w / 2, y + h * 0.36); c.stroke();
  c.restore();
  c.restore();
}
