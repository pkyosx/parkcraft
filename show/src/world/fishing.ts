import type {Seat} from "./art";
import type {At} from "./map";
import type {Tracked} from "./residents";

/** The line as the server tells of it, and what came up on it. */
export type Line = {kind: string; phase: "wait" | "bite" | "pull"; since: string; with?: string};
export type Catch = {item: string; cm?: number; t: string; with?: string};
export type Fishing = {phase: "wait" | "bite" | "caught"; /** Seconds since that began. */ at: number; caught?: Catch};
/** How long a catch is held up: longer than the page takes to ask again, so that a page without motion shows it too. */
export const SHOWN = 6;
/** After this it is held in front of the chest, and what is behind can be read again. */
export const HIGH = 3.5;

/** What somebody does with a rod at that moment, which is a little in the past. */
export function fishingAt({doing, catch: caught, asleep}: Pick<Tracked, "doing" | "catch" | "asleep">, now: number): Fishing | null {
  if (asleep) return null;
  if (caught) {
    const at = (now - Date.parse(caught.t)) / 1000;
    if (at >= 0 && at < SHOWN) return {phase: "caught", at, caught};
    if (at < 0) return {phase: "bite", at: 1};
  }
  if (doing?.kind !== "fishing") return null;
  const at = (now - Date.parse(doing.since)) / 1000;
  if (doing.phase === "wait") return at < 0 ? null : {phase: "wait", at};
  return at < 0 ? {phase: "wait", at: 0} : {phase: "bite", at};
}

export type FishingSeat = Seat & {kind: "fish"; pose: "sit" | "ground" | "awaysit"; /** Where the float lies, in the units of the cell. */ float: At; /** How much further up it stands to hold up a catch. */ rise: number};
const spot = (pose: FishingSeat["pose"], x: number, y: number, float: At, rise = 0): FishingSeat => ({kind: "fish", pose, x, y, float, rise, flip: float[0] < x});
/** Most jetties have the water in front of them, the lighthouse behind it. The first two are beside the board with the boats, so that a catch does not cover it. */
const JETTY = [spot("sit", -2, -52, [-46, 6], 18), spot("sit", 62, -52, [110, 8], 18), spot("sit", -124, -52, [-84, 4], 18)];
const SPOTS: Record<string, FishingSeat[]> = {
  "lighthouse/pier": [spot("awaysit", -12, -172, [28, -226]), spot("awaysit", 58, -172, [104, -222]), spot("ground", -172, -96, [-222, -100])],
  "snow/pier": [spot("sit", -52, -74, [-4, -20], 18), spot("sit", -112, -74, [-160, -22], 18), spot("sit", -176, -74, [-226, -20], 18)],
  "onsen/pier": [spot("sit", -52, -74, [-4, -20], 18), spot("sit", -112, -74, [-160, -22], 18), spot("sit", -176, -74, [-226, -20], 18)],
  "lighthouse/tidepool": [spot("ground", -146, -80, [-68, -128]), spot("ground", 146, -80, [66, -124]), spot("awaysit", -50, -62, [4, -128])],
  "gate/cliff": [spot("ground", 184, -58, [237, -66]), spot("ground", 184, -146, [237, -142])],
};
export const fishingSeats = (island: string, cell: string): FishingSeat[] => SPOTS[`${island}/${cell}`] ?? (cell === "pier" ? JETTY : []);
