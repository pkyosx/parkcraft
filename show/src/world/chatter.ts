import type {Line} from "./residents";

const GAP = 700;
export const readingTime = (text: string) => Math.min(13000, 6000 + 150 * [...text].length);
/** How long the server lets anybody read what was said. */
const LASTS = 60000;
/** `now` is the time on the server. Without an answer of the server nothing stays longer either. */
export const readable = (lines: Line[], now: number) => lines.filter(({t}) => now - Date.parse(t) < LASTS);
/** How long a line stays when there is no room for it any more, and how soon to look again when nobody has room. */
const PATIENCE = 600, LOOK = 200;
/** How long a line takes to come and to go. */
export const FADE = 250;
/** Waiting this long counts as much as being a whole view nearer to the middle. */
const WAIT = 10000;
type Said = {line: Line; from: number; until: number; /** Its place, as `room` has it. */ at: number; /** Since when there is no room. */ stuck: number | null};

/** Takes turns with what was said lately. Every line is shown once, unless it was cut off before half of it could be read. */
export class Chatter {
  private said: Said[] = [];
  private readonly heard = new Map<string, number>();
  /** Since when somebody has something to say and no bubble. */
  private readonly since = new Map<string, number>();
  private last = -Infinity;

  /** `far` tells how far a speaker is from where the visitor looks; null means out of sight. `room` finds a place for a line, given the one it has, or null; it is asked in the order in which the lines take their places. */
  now(lines: Line[], time: number, far: (by: string) => number | null, room: (line: Line, at?: number) => number | null): Said[] {
    const waiting = lines.filter(({id, by}) => !this.heard.has(id) && far(by) !== null);
    // A line that is not listed any more has been taken back.
    this.keep(time, ({line}) => far(line.by) !== null && lines.some(({id}) => id === line.id));
    // While nobody else has anything to say, the last line stays.
    if (!waiting.length && this.said.length) {
      const last = this.said.reduce((a, b) => b.until > a.until ? b : a);
      last.until = Math.max(last.until, time + FADE);
    }
    this.said = this.said.filter(({until}) => until > time);
    this.keep(time, (one) => {
      const at = room(one.line, one.at);
      one.stuck = at === null ? one.stuck ?? time : null;
      one.at = at ?? one.at;
      return one.stuck === null || time - one.stuck < PATIENCE;
    });
    const silent = waiting.filter(({by}) => !this.said.some(({line}) => line.by === by));
    for (const by of this.since.keys()) if (!silent.some((line) => line.by === by)) this.since.delete(by);
    for (const {by} of silent) if (!this.since.has(by)) this.since.set(by, time);
    if (time - this.last >= GAP) {
      const next = silent.filter(({text}) => !this.said.some(({line}) => line.text === text))
        .map((line) => ({line, cost: far(line.by)! - (time - this.since.get(line.by)!) / WAIT})).sort((a, b) => a.cost - b.cost);
      this.last = time - GAP + LOOK;
      for (const {line} of next) {
        const at = room(line);
        if (at === null) continue;
        this.said.push({line, from: time, until: time + readingTime(line.text), at, stuck: null});
        this.heard.set(line.id, time);
        this.last = time;
        break;
      }
    }
    for (const [id, at] of this.heard) if (time - at > 2 * LASTS) this.heard.delete(id);
    return this.said;
  }

  /** What is said now, without whispers. */
  aloud() { return this.said.filter(({line}) => line.kind === "aloud").map((one) => ({...one})); }

  private keep(time: number, stays: (one: Said) => boolean) {
    this.said = this.said.filter((one) => {
      if (stays(one)) return true;
      if (time - one.from < readingTime(one.line.text) / 2) this.heard.delete(one.line.id);
      return false;
    });
  }
}
