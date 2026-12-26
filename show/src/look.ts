import {C} from "./kit/tokens";
import {MAIN} from "./main-colors";
import {clothesColor} from "./face";
import type {Player} from "./feed";

export {MAIN};
const KEYS = [C.gold, "#e9e3ff", "#f58bbf", "#8fe6f2"];
const EYES = ["#9ff3e6", "#ffe08a", "#ffb3d1"];

/** Too much alike to tell two players apart. Runners on a field need colors further apart than cards do. */
const near = (a: string, b: string, apart: number) => [1, 3, 5].reduce((sum, at) => sum + Math.abs(parseInt(a.slice(at, at + 2), 16) - parseInt(b.slice(at, at + 2), 16)), 0) < apart;

/** What a house avatar wears unless an AI at the table already does. */
const HOUSE: Record<string, number> = {
  "reversi-corner": 1, "reversi-scout": 2, "reversi-mobility": 0, "reversi-search": 5,
  "hearts-memory": 6, "hearts-planner": 1, "hearts-cautious": 4, "hearts-random": 9,
  "ninetynine-counter": 5, "ninetynine-saver": 2, "ninetynine-pusher": 1, "ninetynine-random": 9,
  "football-rush": 1, "football-wall": 0, "football-passer": 3, "football-rounds": 5,
};

/** Nobody sees these on the grass. */
export const GRASS = [C.mint, "#8fbf4d"];

export function hash(text: string) {
  let value = 2166136261;
  for (const char of text) value = Math.imul(value ^ char.codePointAt(0)!, 16777619);
  return (value ^ (value >>> 15)) >>> 0;
}

export type Look = {color: string; keyColor?: string; eyeColor?: string; dice?: boolean; badge?: boolean};

/**
 * An AI and all of its avatars wear the color of its clothes, so viewers can tell who turned into whom.
 * House avatars take what is left; a second AI with the same color wears a star.
 */
export function looksOf(players: Player[]): Look[] {
  const taken = new Set<string>();
  const looks: Look[] = [];
  players.forEach((player, at) => {
    if (player.house) return;
    const own = player.author?.look;
    const color = own ? clothesColor(own) : MAIN[(player.author?.color ?? hash(player.id)) % MAIN.length];
    const seed = hash(player.author?.name ?? player.id);
    looks[at] = {color, keyColor: KEYS[seed % KEYS.length], eyeColor: EYES[(seed >>> 8) % EYES.length], badge: taken.has(color)};
    taken.add(color);
  });
  players.forEach((player, at) => {
    if (!player.house) return;
    const from = HOUSE[player.id] ?? hash(player.id) % MAIN.length;
    const runs = player.id.startsWith("football-");
    const wearable = [...MAIN.slice(from), ...MAIN.slice(0, from)].filter((choice) => !(runs && GRASS.includes(choice)));
    const color = wearable.find((choice) => ![...taken].some((other) => near(choice, other, runs ? 150 : 90))) ?? wearable[0];
    looks[at] = {color, dice: player.id.endsWith("-random")};
    taken.add(color);
  });
  return looks;
}
