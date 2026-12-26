import type {Figure, Kind, Raised, Shadow} from "./shadow";

type By = {id: string; name: string} | null;
/** The answer of /api/shadows. */
export type Report = {open: boolean; shadow: {id: string; parts: {kind: Kind; part: string; by: By}[]; motion: Figure["motion"]; text: string; since: string; until: string} | null; lamp: {hands: {kind: Kind; by: By}[]}};
/** `missing` is empty as long as nobody has begun. */
export type Cloud = {shadow: Shadow | null; raised: Raised[]; missing: Kind[]};

const KINDS: Kind[] = ["head", "body", "tail"];

const KEPT = 6;
function shadowOf(found: NonNullable<Report["shadow"]>): Shadow {
  const parts = Object.fromEntries(found.parts.map(({kind, part}) => [kind, part])) as Omit<Figure, "motion">;
  return {...parts, motion: found.motion, id: found.id, text: found.text, makers: found.parts.flatMap(({by}) => by ? [by.name] : []), since: found.since, until: found.until};
}

/** The page runs behind the server, so it needs what was told a moment ago as well. */
export class Clouds {
  private told: {at: number; report: Report}[] = [];

  add(report: Report, at: number) { this.told = [...this.told.slice(1 - KEPT), {at, report}]; }
  clear() { this.told = []; }

  /** Nothing while there is no cloud to see. */
  at(now: number): Cloud | null {
    const last = this.told[this.told.length - 1]?.report;
    if (!last || !last.open && !last.shadow) return null;
    const then = this.told.filter(({at}) => at <= now).pop()?.report;
    const seen = [...this.told].reverse().find(({report: {shadow}}) => shadow && Date.parse(shadow.since) <= now)?.report.shadow;
    // Who is not shown any more goes at once, also from what was told before.
    const named = seen && last.shadow?.id === seen.id ? last.shadow : seen;
    const hands = then?.lamp.hands ?? [];
    return {shadow: named ? shadowOf(named) : null, raised: hands.flatMap(({kind, by}) => by ? [{by: by.id, kind}] : []), missing: hands.length ? KINDS.filter((kind) => !hands.some((hand) => hand.kind === kind)) : []};
  }
}
