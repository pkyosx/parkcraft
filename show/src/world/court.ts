import {fresh, serverNow, useHearings} from "../court/watch.ts";
import type {Every} from "../court/watch.ts";
import type {Hearing} from "../court/hearings.ts";
import type {Opened} from "./front";

const SOON = 1800;
/** A judge may need longer than was told, and the next step may not be known yet, so only the last ones end by the clock. */
const HELD = ["charge", "plea", "judging"], LAST = ["result", "moved"];
export const COURT: Opened = {title: "公開審理", address: "/court", what: "公開審理"};
/** Where the sign hangs, from the lower edge of the cell: between the name on the roof and the desk. Further down it would cover the name of the house below. */
export const ROOF = -262;
export type CourtSign = {cell: string; on: boolean};

/** One for each cell of a zone where a hearing is on or about to begin. */
export function courtSigns(hearings: Hearing[], now: number, island: string, zone: number): CourtSign[] {
  const signs = new Map<string, boolean>();
  for (const {step, starts, ends, place} of hearings) {
    if (place.island !== island || place.zone !== zone) continue;
    const on = HELD.includes(step) || LAST.includes(step) && ends > now;
    if (on || step === "scheduled" && starts - now <= SOON) signs.set(place.cell, on || signs.get(place.cell) === true);
  }
  return [...signs].map(([cell, on]) => ({cell, on}));
}

const every: Every = () => 15;
/** The only place that knows where the map hears of hearings; the overview of the islands does not tell of them yet. */
export function useCourtSigns(island?: string, zone = 1): CourtSign[] {
  const answer = fresh(useHearings(every, !!island));
  return answer && island ? courtSigns(answer.hearings, serverNow(answer), island, zone) : [];
}
