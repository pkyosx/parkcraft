import {poseAt} from "./residents.ts";
import type {Line, Tracked} from "./residents";
import {titled} from "./staff.ts";

/** What is known of a line beside its text. It stays when the speaker leaves. */
export type Speaker = {name?: string; /** Where it was said. */ cell?: string};
export type Goal = {cell: string; /** The speaker, if it can be seen there. */ who?: string};
type People = Map<string, Tracked>;
const MOST = 20;

/** The way of a resident is only known for the last half minute, a line is listed longer. */
function saidAt(line: Line, one?: Tracked): string | undefined {
  const t = Date.parse(line.t);
  if (!one?.track.length || one.track[0].ms > t) return undefined;
  const pose = poseAt(one, t)!;
  return pose.do === "inside" ? undefined : pose.cell;
}

/** Only for the lines that are listed. */
export function remember(known: Map<string, Speaker>, lines: Line[], people: People): Map<string, Speaker> {
  return new Map(lines.map((line) => {
    const had = known.get(line.id), by = people.get(line.by);
    return [line.id, {name: by ? titled(by) : had?.name, cell: had?.cell ?? saidAt(line, by)}];
  }));
}

/** What was said aloud, the newest first. Of the same words that somebody says again and again only the newest are left. */
export function latest(lines: Line[]): Line[] {
  const after = new Map<string, string>();
  return lines.filter(({kind}) => kind === "aloud").sort((a, b) => Date.parse(b.t) - Date.parse(a.t)).filter(({by, text}) => {
    const again = after.get(by) === text;
    after.set(by, text);
    return !again;
  }).slice(0, MOST);
}

export function ago(t: string, now: number): string {
  const seconds = (now - Date.parse(t)) / 1000;
  return seconds < 10 ? "剛剛" : seconds < 60 ? `${Math.floor(seconds / 10) * 10} 秒前` : `${Math.floor(seconds / 60)} 分鐘前`;
}

/** To the speaker, or else to where it was said. */
export function goalOf(one: Tracked | undefined, cell: string | undefined, now: number): Goal | null {
  const pose = one && poseAt(one, now);
  return pose && pose.do !== "inside" ? {cell: pose.cell, who: one.id} : cell ? {cell} : null;
}

export const unseen = (lines: Pick<Line, "id">[], seen: Set<string>) => lines.some(({id}) => !seen.has(id));
