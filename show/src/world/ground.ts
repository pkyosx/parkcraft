import {LANDS, SHOWN} from "./presents.ts";

/** Something left for whoever comes next, as the server tells of it. A wrapped one is not named before somebody takes it, and by then the server keeps it in the list for a while. */
export type Left = {id: string; cell: string; wrapped: boolean; by: string; t: string; item?: string; cm?: number; taken?: {by: string; t: string}};
/** What becomes of it at that moment, and the seconds since that began. */
export type LeftNow = {phase: "put" | "lies" | "taken"; at: number};

export function leftAt({t, taken}: Pick<Left, "t" | "taken">, now: number): LeftNow | null {
  const since = (time: string) => (now - Date.parse(time)) / 1000;
  const put = since(t), gone = taken ? since(taken.t) : -1;
  if (put < 0 || gone >= SHOWN) return null;
  if (gone >= 0) return {phase: "taken", at: gone};
  return put < SHOWN ? {phase: "put", at: put} : {phase: "lies", at: put};
}

/** Seconds for the way to a thing that is taken, and back. */
const WAY = 1.4;
/** How near somebody who takes it is to it, from 0 to 1, and whether on foot. The page runs behind, so it knows in time. */
export function nearAt({taken}: Pick<Left, "taken">, now: number, still: boolean): {near: number; walks: boolean; back: boolean} | null {
  if (!taken) return null;
  const since = (now - Date.parse(taken.t)) / 1000, back = since >= SHOWN;
  if (since >= 0 && !back) return {near: 1, walks: false, back};
  const near = back ? 1 - (since - SHOWN) / WAY : 1 + since / WAY;
  return still || near <= 0 ? null : {near, walks: true, back};
}

/** Whether it is on the ground, rather than in a hand or in the air. */
export const lies = ({phase, at}: LeftNow, still: boolean) => phase === "lies" || phase === "put" && (still || at >= LANDS);
