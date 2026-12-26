import {hash} from "./look";

/** One way to talk about an occasion, given what happened on it. */
export type Line<T> = {
  say: (told: T) => string;
  /** Takes part only when this holds; `nth` counts the occasions of this kind in the match from 1. */
  when?: (told: T, nth: number) => boolean;
  /** Goes before the others then, unless it has already been used in this round. */
  first?: boolean;
};

/**
 * What to say about the last of these occasions, all of one kind and the oldest first. Lines take turns, and
 * none comes again before every other one that fits has been used. The match decides where the turns begin,
 * so everybody hears the same line, live and in every replay.
 */
export function inTurn<T>(lines: Line<T>[], occasions: T[], match: string): string {
  const used = new Set<number>();
  let next = hash(match) % lines.length;
  let picked = next;
  occasions.forEach((told, before) => {
    const fitting = lines.map((_, n) => (next + n) % lines.length).filter((n) => lines[n].when?.(told, before + 1) ?? true);
    if (fitting.every((n) => used.has(n))) fitting.forEach((n) => used.delete(n));
    const left = fitting.filter((n) => !used.has(n));
    picked = left.find((n) => lines[n].first) ?? left[0];
    used.add(picked);
    if (!lines[picked].first) next = (picked + 1) % lines.length;
  });
  return lines[picked].say(occasions.at(-1)!);
}

/** What to say about a step. Its kind and the ones before it must follow from the steps so far alone, not from `moment`, which a recap changes. */
export function lineFor<K extends string, T>(lines: Record<K, Line<T>[]>, happened: (step: number) => K | undefined, tell: (step: number) => T, at: number, match: string): string {
  const kind = happened(at);
  if (!kind) return "";
  const steps = Array.from({length: at + 1}, (_, step) => step).filter((step) => happened(step) === kind);
  return inTurn(lines[kind], steps.map(tell), match);
}
