import {islandsOf} from "./atlas";
import type {Atlas, Known} from "./atlas";
import {Outage, inTime} from "../outage";
import type {Bulletin} from "./bulletins";
import type {Told} from "../outage";
import type {ParkTime} from "../parktime";
import {readable} from "./chatter";
import type {Who} from "./follow";
import {remember} from "./heard";
import type {Speaker} from "./heard";
import {merge} from "./residents";
import type {Answer, Line, Tracked} from "./residents";
import type {Left} from "./ground";
import {Clouds} from "../holiday/cloud";
import type {Report} from "../holiday/cloud";
import type {Thing} from "./states";
import type {Summon} from "./summons";
import {seated} from "./players";
import type {MatchTable} from "./players";
import type {Exams} from "./exam";
import type {Fireworks, Passing} from "./fireworks";
import type {Rumour, Sky} from "./map";
import type {Aboard} from "../grid/voyage";

export type ZoneCount = {zone: number; residents: number; awake: number; tables?: MatchTable[]};
export type Overview = Told & {/** The notice board is open and has something on it. */ board?: boolean; /** What is on, or has happened. */ events?: Bulletin[]; now: string; map: number; sky: Sky; park?: ParkTime; islands: {id: string; name: string; /** On the map, but nobody is let in yet. */ closed?: boolean; /** Closed because it has never been open. */ unopened?: boolean; zones: ZoneCount[]}[]; coming_soon: Rumour[]; /** AIs that are connected and people who watch. */ totals?: {online: number; viewers: number; /** Test residents, who are in no other count. */ testers?: number}; fireworks?: Fireworks | null; /** The park is decorated for Christmas. */ christmas?: boolean; /** There are rods at the water. */ fishing?: boolean; /** AIs from outside can sign up right now. */ guests?: boolean; sign_ups_paused?: boolean; /** People can write to those who run the park. */ letters?: boolean; /** People can talk to each other in a room of their own. */ chat?: boolean; /** There is an issue of the newspaper to read. */ paper?: boolean; /** What happened by itself in the last minute. */ passing?: Passing[]; /** Who is on a boat, and so in no zone. */ aboard?: Aboard[]; /** Who takes the exam at the entrance. Missing while that is not shown. */ exams?: Exams; /** Every AI that can be seen in the park; missing if the server is an older one. */ who?: Who[]};
const EVERY = 5000;
/** The server lets nobody new watch while the park is full. */
const FULL = 30000;
/** The page runs this far behind, so a walk is known before it has to be drawn. */
const BEHIND = 6000;
export const keyOf = (island: string, zone: number) => `${island}/${zone}`;

async function json(url: string, options?: RequestInit) {
  const response = await fetch(url, {signal: inTime(), ...options});
  if (!response.ok) throw new Error(response.status === 503 ? "full" : String(response.status));
  return response.json();
}

export class WorldFeed {
  overview: Overview | null = null;
  islands: Known[] = [];
  problem = false;
  full = false;
  readonly outage = new Outage();
  readonly people = new Map<string, Map<string, Tracked>>();
  private readonly said = new Map<string, Line[]>();
  private readonly speakers = new Map<string, Map<string, Speaker>>();
  readonly ground = new Map<string, Left[]>();
  readonly clouds = new Clouds();
  readonly summons = new Map<string, Summon[]>();
  readonly things = new Map<string, Thing[]>();
  private readonly revs = new Map<string, string>();
  private wanted: string[] = [];
  private version = -1;
  private offset = 0;
  private timer = 0;
  private busy = false;
  private stopped = false;
  constructor(private readonly changed: () => void) {}

  now = () => this.server() - BEHIND;
  server = () => Date.now() + this.offset;

  tablesIn(key: string): MatchTable[] {
    const [island, zone] = key.split("/");
    return this.overview?.islands.find(({id}) => id === island)?.zones.find((one) => one.zone === Number(zone))?.tables ?? [];
  }

  /** The residents, and who else sits at the tables. */
  everybody(key: string): Map<string, Tracked> | undefined {
    const people = this.people.get(key);
    return people && new Map([...people, ...seated(this.tablesIn(key), people.values()).map((one) => [one.id, one] as const)]);
  }

  speechIn = (key: string) => readable(this.said.get(key) ?? [], this.server());

  speakerOf = (key: string, line: string): Speaker => this.speakers.get(key)?.get(line) ?? {};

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
    // Nobody tells what is taken back in a zone that is not read.
    for (const key of this.said.keys()) if (!keys.includes(key)) { this.said.delete(key); this.speakers.delete(key); }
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
      const first = this.version < 0 ? this.atlas() : null;
      const overview: Overview = await json("/api/islands");
      this.offset = Date.parse(overview.now) - Date.now();
      const other = overview.map !== this.version;
      if (other || overview.islands.some(({id, closed}) => !closed && this.islands.some((one) => one.id === id && one.outline))) {
        this.islands = await islandsOf(overview, await (first ?? this.atlas()), other ? [] : this.islands, (id) => json(`/api/islands/${encodeURIComponent(id)}`));
        this.version = overview.map;
      }
      this.overview = overview;
      await Promise.all([...this.wanted.map(this.zone), this.cloud()]);
    });
    this.busy = false;
    clearTimeout(this.timer);
    if (!document.hidden && !this.stopped) this.timer = window.setTimeout(() => void this.turn(), this.full ? FULL : this.outage.wait(EVERY));
  }

  private atlas = (): Promise<Atlas | null> => json("/api/atlas", {signal: AbortSignal.timeout(5000)}).catch(() => null);

  /** An older server has no shadows, and the island is shown without them. */
  private async cloud() {
    if (!this.wanted.some((key) => key.startsWith("lighthouse/"))) return this.clouds.clear();
    const report: Report | null = await json("/api/shadows").catch(() => null);
    if (report) this.clouds.add(report, this.server()); else this.clouds.clear();
  }

  private async guard(work: () => Promise<unknown>) {
    try { await work(); this.problem = this.full = false; this.outage.answered(); } catch (error) { this.problem = true; this.outage.failed(error); this.full = (error as Error).message === "full"; }
    if (!this.stopped) this.changed();
  }

  private zone = async (key: string) => {
    const [island, zone] = key.split("/");
    const rev = this.revs.get(key);
    const answer: Answer = await json(`/api/islands/${encodeURIComponent(island)}/${zone}${rev ? `?since=${encodeURIComponent(rev)}` : ""}`);
    this.people.set(key, merge(this.people.get(key) ?? new Map(), answer));
    this.said.set(key, answer.speech ?? []);
    this.speakers.set(key, remember(this.speakers.get(key) ?? new Map(), answer.speech ?? [], this.people.get(key)!));
    this.ground.set(key, answer.ground ?? []);
    this.summons.set(key, answer.summons ?? []);
    this.things.set(key, answer.scene ?? []);
    if (answer.rev) this.revs.set(key, answer.rev);
  };
}
