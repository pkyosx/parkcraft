import type {Line} from "./isle";

export type Event = {
  at: string; seat?: number; opening?: boolean; auto?: boolean; fault?: string; action?: string; card?: string;
  move?: {piece?: string; to: {x: number; y: number}}; flipped?: {x: number; y: number}[]; position: any;
};
export type Player = {id: string; name: string; version: number; house?: boolean; model?: string; effort?: string; author?: {id?: string; name: string; color?: number}; score?: number; winner?: boolean};
export type Table = {table: number; show: string; kind: string; game: {id?: string; kind: string; title: string}; players: Player[]; started_at: string; ended_at: string | null; next_at: string | null; steps?: number; later?: string[]};
type Seat = Omit<Table, "show"> & {/** Nobody plays at this table. */ show: string | null};
type Show = Pick<Table, "table" | "kind" | "game" | "players">;
export type Waiting = {game: string; seats: number; players: (Player & {since: string})[]; draws_at?: string | null; fills_at?: string | null};
type Live = {
  now: string; /** Islands that let nobody in. */ closed?: string[]; version?: string; delay_ms: number; poll_ms: number; tables: Seat[]; sign_ups_paused?: boolean; waiting?: Waiting[];
  schedule?: (Show & {show: string; starts_at: string})[]; recent?: (Show & {match: string; ended_at: string})[];
  news?: {time: string; type: string; name: string; author?: string; game: string; version?: number; from?: string; to?: string}[]; totals?: Record<string, number>;
};

const RESULT_HOLD = 8000;
const ms = (time: string | null) => time ? Date.parse(time) : 0;

/** The server has no place left for another viewer. */
class Full extends Error {
  constructor(readonly wait: number) { super("park_full"); }
}

async function json(url: string, answered?: () => void) {
  const response = await fetch(url);
  answered?.();
  if (response.status === 503 && (await response.json().catch(() => null))?.error === "park_full") throw new Full((Number(response.headers.get("Retry-After")) || 30) * 1000);
  if (!response.ok) throw new Error(String(response.status));
  return response.json();
}

/** One match being watched. */
export class Channel {
  events: Event[] = [];
  /** Missing while the server knows nothing about talking. */
  said: Line[] | null = null;
  endedAt = 0;
  nextAt = 0;
  match: string | null = null;
  gone = false;
  /** Places on the page that show this match. */
  viewers = 0;
  constructor(readonly station: Station, readonly table: Table) {}

  aired = () => this.events.filter((event) => ms(event.at) <= this.station.now()).length - 1;
  finished = () => this.endedAt > 0 && this.station.now() >= this.endedAt;
  over = () => this.finished() && this.station.now() >= (this.nextAt || this.endedAt + RESULT_HOLD);

  async read() {
    const from = this.events.length;
    const found = await json(`/api/live/${encodeURIComponent(this.table.show)}?from=${from}`);
    this.said = found.said ?? null;
    if (found.from !== this.events.length) return;
    this.events = [...this.events, ...found.events];
    this.endedAt = ms(found.ended_at);
    this.match = found.match;
  }
}

// The server only sends moves that are already on air. Everyone plays them the same
// few seconds late, so viewers stay in step and a poll never leaves a gap.
export class Station {
  /** Tables with a match; empty ones are only in `live`. */
  tables: Table[] = [];
  live: Live | null = null;
  problem = false;
  /** The problem is that there is no place left. */
  full = false;
  loaded = false;
  private offset = 0;
  /** How far the offset can be wrong: half of the round trip it came from. */
  private doubt = Infinity;
  private delay = 0;
  wait = 5000;
  private retryAt = 0;
  private channels = new Map<string, Channel>();

  now = () => Date.now() + this.offset - this.delay;

  private failed = (error: unknown) => {
    this.problem = true;
    this.full = error instanceof Full;
    this.wait = error instanceof Full ? error.wait : this.live?.poll_ms ?? 5000;
    this.retryAt = error instanceof Full ? Date.now() + error.wait : 0;
  };

  /** What to tell the viewer, or `other` when the park is not full. */
  trouble = (other: string) => this.full ? "現在觀眾滿了，請過幾分鐘再來。這一頁會自動再試。" : other;

  start() {
    const again = async () => {
      if (!document.hidden) await this.poll();
      setTimeout(again, this.wait);
    };
    again();
    document.addEventListener("visibilitychange", () => { if (!document.hidden && Date.now() >= this.retryAt) this.poll(); });
  }

  /** The table is over once its last move has been on air, which is later than the server's end. */
  playing = (table: Table) => !(table.ended_at && this.now() >= ms(table.ended_at));

  open(table: Table): Channel {
    let channel = this.channels.get(table.show);
    if (!channel) {
      channel = new Channel(this, table);
      this.channels.set(table.show, channel);
      this.follow(channel).catch(this.failed);
    }
    channel.viewers++;
    return channel;
  }

  close(channel: Channel) {
    if (--channel.viewers < 1) this.channels.delete(channel.table.show);
  }

  /** What follows a finished match: the same game, on the same table if possible. */
  after({table}: Channel): Table | undefined {
    const waiting = this.tables.filter((other) => other.show !== table.show && other.game.kind === table.game.kind && this.playing(other));
    return waiting.find((other) => other.table === table.table) ?? waiting[0];
  }

  private async follow(channel: Channel) {
    const listed = this.tables.find((table) => table.show === channel.table.show);
    if (listed) channel.nextAt = ms(listed.next_at);
    try {
      await channel.read();
    } catch (error) {
      if (listed || error instanceof Full) throw error;
      channel.gone = true;
    }
  }

  private async poll() {
    try {
      const asked = Date.now();
      let answered = asked;
      const live: Live = await json("/api/live", () => { answered = Date.now(); });
      const offset = ms(live.now) - (asked + answered) / 2;
      const doubt = Math.max(0, answered - asked) / 2;
      // A slow answer says little about the time, unless it proves that this device's clock was changed.
      if (doubt <= this.doubt || Math.abs(offset - this.offset) > doubt + this.doubt) [this.offset, this.doubt] = [offset, doubt];
      this.delay = live.delay_ms;
      this.wait = live.poll_ms;
      this.live = live;
      this.tables = live.tables.filter((table): table is Table => table.show !== null);
      await Promise.all([...this.channels.values()].map((channel) => this.follow(channel)));
      this.problem = this.full = false;
      this.loaded = true;
    } catch (error) {
      this.failed(error);
    }
  }
}
