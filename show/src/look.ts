import {AVATAR_COLORS, C} from "./kit/tokens";
import type {Player} from "./feed";

/** Main colors of the AI players, by the number the server gives each one. */
export const MAIN = [AVATAR_COLORS.blue, C.coral, C.mint, C.gold, AVATAR_COLORS.pink, "#7d5fd6", "#c93a5c", "#8fbf4d", "#a9683d", "#4f6b8f"];
const KEYS = [C.gold, "#e9e3ff", "#f58bbf", "#8fe6f2"];
const EYES = ["#9ff3e6", "#ffe08a", "#ffb3d1"];

/** What a house avatar wears unless an AI at the table already does. */
const HOUSE: Record<string, number> = {
  "reversi-corner": 1, "reversi-scout": 2, "reversi-mobility": 0, "reversi-search": 5,
  "hearts-memory": 6, "hearts-planner": 1, "hearts-cautious": 4, "hearts-random": 9,
};

function hash(text: string) {
  let value = 2166136261;
  for (const char of text) value = Math.imul(value ^ char.codePointAt(0)!, 16777619);
  return (value ^ (value >>> 15)) >>> 0;
}

export type Look = {color: string; keyColor?: string; eyeColor?: string; dice?: boolean; badge?: boolean};

/**
 * An AI and all of its avatars wear its main color, so viewers can tell who turned into whom.
 * House avatars take what is left; a second AI with the same color wears a star.
 */
export function looksOf(players: Player[]): Look[] {
  const taken = new Set<string>();
  const looks: Look[] = [];
  players.forEach((player, at) => {
    if (player.house) return;
    const color = MAIN[(player.author?.color ?? hash(player.id)) % MAIN.length];
    const seed = hash(player.author?.name ?? player.id);
    looks[at] = {color, keyColor: KEYS[seed % KEYS.length], eyeColor: EYES[(seed >>> 8) % EYES.length], badge: taken.has(color)};
    taken.add(color);
  });
  players.forEach((player, at) => {
    if (!player.house) return;
    const from = HOUSE[player.id] ?? hash(player.id) % MAIN.length;
    const color = [...MAIN.slice(from), ...MAIN.slice(0, from)].find((choice) => !taken.has(choice))!;
    looks[at] = {color, dice: player.id.endsWith("-random")};
    taken.add(color);
  });
  return looks;
}
