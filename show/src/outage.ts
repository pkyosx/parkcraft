export type Notice = {text: string; until: string};
/** When the park is going to be updated, and for how many minutes. */
export type Update = {at: string; takes: number};
export type Told = {notice?: Notice | null; update?: Update | null};
/** Losing an answer or two is not worth a word. */
const PATIENCE = 10000;
const TRIES = 3;
const PAUSE = 5000;

/** For every reading that repeats: a server that takes the call and then says nothing would stop the page for good. */
export const inTime = () => AbortSignal.timeout(15000);
/** Nobody answers: there is no connection, it takes too long, or what stands in front of the server says so. */
const unanswered = (error: unknown) => error instanceof TypeError || error instanceof DOMException && error.name === "TimeoutError" || error instanceof Error && ["502", "504"].includes(error.message);

/** Tells an update of the park, when the server is gone for a while, from an answer that is lost now and then. */
export class Outage {
  private since = 0;
  private tries = 0;
  private readonly clock: () => number;
  private readonly random: () => number;
  constructor(clock = Date.now, random = Math.random) { this.clock = clock; this.random = random; }

  answered() { this.since = this.tries = 0; }
  failed(error: unknown) {
    if (!unanswered(error)) return this.answered();
    this.since ||= this.clock();
    this.tries++;
  }
  get on() { return this.tries >= TRIES && this.clock() - this.since >= PATIENCE; }
  /** How long until the next try. Without the random part all viewers would be back in the same second. */
  wait = (usual: number) => this.on ? PAUSE + this.random() * PAUSE : usual;
}

const BUSY = "樂園更新中，馬上回來";

/** What the park has to say to everybody, line by line. */
export function announced(outage: Outage, {update, notice}: Told, now: number, online: boolean): string[] {
  if (outage.on) return [online ? BUSY : "你的網路斷了，連上後會自動接著更新"];
  const left = update ? Math.ceil((Date.parse(update.at) - now) / 60000) : 0;
  return [
    ...update ? [left > 0 ? `${left} 分鐘後即將進行更新，預計 ${update.takes} 分鐘完成。` : BUSY] : [],
    ...notice && Date.parse(notice.until) > now ? [notice.text] : [],
  ];
}
