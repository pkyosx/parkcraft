import type {Tracked} from "./residents";

/** What somebody has just handed over or opened, as the server tells of it. A wrapped one is not named before it is opened. */
export type Present = {do: "give" | "open"; wrapped?: boolean; item?: string; cm?: number; with: string; t: string};
/** How long both can be seen: longer than the page takes to ask again. */
export const SHOWN = 6;
/** Seconds until a present that is handed over lies there, and until one that is opened shows what is in it. */
export const LANDS = 1.2, OPENS = 1.1;

/** Paper and ribbon. No greens, sands or browns: those are what presents lie on. */
export type Wrap = readonly [paper: string, ribbon: string];
const WRAPS: Wrap[] = [["#e8405c", "#fff0c4"], ["#7a4fd8", "#ffd66b"], ["#ffd02e", "#e2405a"], ["#2f74e6", "#fff"], ["#ff5fae", "#fff"]];
const apart = (a: string, b: string) => Math.hypot(...[1, 3, 5].map((at) => parseInt(a.slice(at, at + 2), 16) - parseInt(b.slice(at, at + 2), 16)));
/** A paper that stands out against the clothes of whoever the present is for. */
export function wrapFor(clothes: string, nth: number): Wrap {
  const far = [...WRAPS].sort((a, b) => apart(b[0], clothes) - apart(a[0], clothes)).slice(0, 3);
  return far[nth % far.length];
}

/** What somebody does with a present at that moment, which is a little in the past. */
export function presentAt({present, asleep}: Pick<Tracked, "present" | "asleep">, now: number): {at: number; present: Present} | null {
  if (!present || asleep && present.do === "open") return null;
  const at = (now - Date.parse(present.t)) / 1000;
  return at >= 0 && at < SHOWN ? {at, present} : null;
}

/** How many presents lie beside somebody at that moment. The count is newer than what the page shows. */
export function besideAt(one: Pick<Tracked, "id" | "gifts" | "present">, givers: Iterable<Pick<Tracked, "present">>, now: number): number {
  const since = (present: Present) => (now - Date.parse(present.t)) / 1000;
  let count = one.gifts ?? 0;
  for (const {present} of givers) if (present?.do === "give" && present.with === one.id && since(present) < LANDS) count--;
  if (one.present?.do === "open" && since(one.present) < 0) count++;
  return Math.max(0, count);
}
