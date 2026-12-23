import {merge} from "./residents";
import type {Answer, Line, Tracked} from "./residents";
import type {Island, Rumour, Sky} from "./map";

export type ZoneCount = {zone: number; residents: number; awake: number; tables?: {table: number; cell: string; /** The match that is on there now. */ show: string | null}[]};
export type Overview = {now: string; map: number; sky: Sky; islands: {id: string; name: string; /** On the map, but nobody is let in yet. */ closed?: boolean; /** Closed because it has never been open. */ unopened?: boolean; zones: ZoneCount[]}[]; coming_soon: Rumour[]; /** AIs that are connected and people who watch. */ totals?: {online: number; viewers: number}};
const EVERY = 5000;
/** The server lets nobody new watch while the park is full. */
const FULL = 30000;
/** The page runs this far behind, so a walk is known before it has to be drawn. */
const BEHIND = 6000;
export const keyOf = (island: string, zone: number) => `${island}/${zone}`;

async function json(url: string) {
  const response = await fetch(url);
  if (!response.ok) throw new Error(response.status === 503 ? "full" : String(response.status));
  return response.json();
}

export class WorldFeed {
  overview: Overview | null = null;
  islands: Island[] = [];
  problem = false;
  full = false;
  readonly people = new Map<string, Map<string, Tracked>>();
  readonly speech = new Map<string, Line[]>();
  private readonly revs = new Map<string, string>();
  private wanted: string[] = [];
  private version = -1;
  private offset = 0;
  private timer = 0;
  private busy = false;
  private stopped = false;
  constructor(private readonly changed: () => void) {}

  now = () => Date.now() + this.offset - BEHIND;

  start() {
    document.addEventListener("visibilitychange", this.wake);
    this.wake();
  }

  stop() {
    this.stopped = true;
    clearTimeout(this.timer);
    document.removeEventListener("visibilitychange", this.wake);
  }

  /** Zones in sight. A zone that comes into view is read at once, the rest at the next turn. */
  watch(keys: string[]) {
    const fresh = keys.filter((key) => !this.people.has(key) && !this.wanted.includes(key));
    this.wanted = keys;
    if (fresh.length && !document.hidden) void this.guard(() => Promise.all(fresh.map(this.zone)));
  }

  private wake = () => {
    clearTimeout(this.timer);
    if (!document.hidden && !this.stopped) void this.turn();
  };

  private async turn() {
    if (this.busy) return;
    this.busy = true;
    await this.guard(async () => {
      const overview: Overview = await json("/api/islands");
      this.offset = Date.parse(overview.now) - Date.now();
      if (overview.map !== this.version) {
        this.islands = await Promise.all(overview.islands.map(({id}) => json(`/api/islands/${encodeURIComponent(id)}`)));
        this.version = overview.map;
      }
      this.overview = overview;
      await Promise.all(this.wanted.map(this.zone));
    });
    this.busy = false;
    clearTimeout(this.timer);
    if (!document.hidden && !this.stopped) this.timer = window.setTimeout(() => void this.turn(), this.full ? FULL : EVERY);
  }

  private async guard(work: () => Promise<unknown>) {
    try { await work(); this.problem = this.full = false; } catch (error) { this.problem = true; this.full = (error as Error).message === "full"; }
    if (!this.stopped) this.changed();
  }

  private zone = async (key: string) => {
    const [island, zone] = key.split("/");
    const rev = this.revs.get(key);
    const answer: Answer = await json(`/api/islands/${encodeURIComponent(island)}/${zone}${rev ? `?since=${encodeURIComponent(rev)}` : ""}`);
    this.people.set(key, merge(this.people.get(key) ?? new Map(), answer));
    this.speech.set(key, answer.speech ?? []);
    if (answer.rev) this.revs.set(key, answer.rev);
  };
}
