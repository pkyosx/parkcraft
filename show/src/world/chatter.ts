import type {Line} from "./residents";

const GAP = 700;
const AGAIN = 25000;
export const readingTime = (text: string) => Math.min(9000, 3500 + 130 * [...text].length);
type Said = {line: Line; from: number; until: number};

/** Takes turns with what was said lately, so that there is always somebody talking on the screen. */
export class Chatter {
  private said: Said[] = [];
  private readonly heard = new Map<string, number>();
  private last = -Infinity;

  /** `far` tells how far a speaker is from where the visitor looks; null means out of sight. */
  now(lines: Line[], time: number, most: number, far: (by: string) => number | null): Said[] {
    this.said = this.said.filter(({line, until}) => until > time && far(line.by) !== null);
    if (this.said.length < most && time - this.last >= GAP) {
      const next = lines.flatMap((line) => {
        const distance = far(line.by);
        if (distance === null || this.said.some(({line: {by, text}}) => by === line.by || text === line.text) || time - (this.heard.get(line.id) ?? -Infinity) < AGAIN) return [];
        return [{line, cost: distance + (this.heard.has(line.id) ? 1 : 0)}];
      }).sort((a, b) => a.cost - b.cost)[0]?.line;
      if (next) {
        this.said.push({line: next, from: time, until: time + readingTime(next.text)});
        this.heard.set(next.id, time);
        this.last = time;
      }
    }
    for (const [id, at] of this.heard) if (time - at > 120000) this.heard.delete(id);
    return this.said;
  }
}
