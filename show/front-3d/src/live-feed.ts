// The residents of the public park as a `Feed`. Takes the place of sim.ts: the exports `createSim` and `wordsFor` are the same.
// Everything the park answers is untrusted text. It leaves this file as plain strings and only ever goes into textContent.
import {LEAP, gangway, leap, pierFloor, seatAt} from './boats';
import type {Afloat} from './boats';
import {routeOf} from './crowd';
import {cellOf, inTheWay, middleOf, nameOf, pointOf, spotAt, tileOf} from './grid';
import type {Boat, Doing, Feed, Line, Resident, Snapshot, Thing, Tile, Walk} from './grid';
import {HIDDEN} from './islands';
import {CELLS, ISLES, PIERS} from './layout';
import type {Cell, Kind} from './layout';
import {thingOf} from './things';
import type {ThingKind} from './things';
import {todAt} from './looks';
import type {LookParts} from './dress';
import {LASTS} from './happen';
import type {Going} from './happen';
import {dateOn, parkOf, timesAt} from './parktime';
import {clamp, hash, smooth, turn as turnBy} from './math';
import {along, measure} from './nav';
import {BASKET, LINES, balloonAt, berthOf, boatAt, landing, sideOf} from './lines';
import type {Nav, Route} from './nav';

// ---- what the server answers
type Point = {t: string; cell: string; at: [number, number]; do: string; place?: string};
type Raw = {id: string; name: string; kind?: string; test?: boolean; post?: string; rank?: string; asleep?: boolean; table?: number; seat?: number; hand?: string; look?: LookParts; track: Point[]; holding?: {item: string; from: string}[]; doing?: {kind: string}};
type Said = {id: string; t: string; by: string; kind: string; to: string | null; text: string};
type Answer = {now: string; rev?: string; full?: boolean; residents: Raw[]; gone?: string[]; speech?: Said[]; ground?: {id: string; cell: string; wrapped: boolean; item?: string}[]; scene?: {id: string; cell: string; state: string}[]};
type Voyage = {by?: string; id: string; name: string; test?: boolean; from: string; to: string; leave: string; arrive: string};
type Overview = {now: string; sky?: string; christmas?: boolean; park?: unknown; islands: {id: string; name: string; closed?: boolean; unopened?: boolean; zones?: {zone: number; tables?: {table: number; cell: string; show?: string | null}[]; awake?: number}[]}[]; exams?: {now?: {state?: string}[]}; who?: {id: string; kind?: string; post?: string}[]; totals?: {online?: number; viewers?: number; testers?: number}; guests?: boolean; letters?: boolean; chat?: boolean; board?: boolean; paper?: boolean; notes?: boolean; sign_ups_paused?: boolean; aboard?: Voyage[]; departures?: {island: string; by: string; to?: string[]; leave: string}[]; notice?: {text: string; /** The same with the names of viewers. */ named?: string; until: string} | null; update?: {at: string; takes: number} | null; events?: Told[]; passing?: {id?: unknown; island?: unknown; cells?: unknown; at?: unknown}[]; fireworks?: {since?: unknown; until?: unknown} | null};
type Told = {id: string; text: string; starts: string; ends: string; news?: boolean; island?: string; cell?: string; people?: {id: string; from: number; to: number; is: string; at?: string}[]};

type Played = {table: number; show: string | null; started_at: string | null; ended_at: string | null; players: {id: string; name: string; house?: boolean; author?: {id: string}}[]};

export type LiveResident = Resident & {/** Moved by the park's own program, not by an AI. */ test: boolean; /** Its post while it is on the staff, such as police. */ post: string | null; rank: string | null; /** What it has chosen to look like. */ look?: LookParts; /** What the server says it does, where `doing` only says how it looks. */ act: 'walk' | 'stand' | 'chair' | 'ground' | 'play' | 'fish' | 'sleep' | 'boat'; /** Only a player at a table, nobody who lives in the park: the park's own, or the avatar of an AI that is elsewhere. */ player?: 'house' | 'avatar'};
/** An island, or a place on it. */
export type Where = {island: string; cell: string | null};
export type Named = {id: string; is: string; at: Where | null};
/** Something that goes on in the park, or has happened. */
export type Happening = {id: string; /** How soon, in words. */ when: string; parts: {text: string; who?: Named}[]; go: Where | null};
export type Clock = {now(): number; after(ms: number, run: () => void): () => void};
/** A table with a match. */
export type Game = {table: number; island: string; place: string; /** The last move has been played. */ over: boolean};
export type Status = {/** Several lines, one for each thing to say. */ notice: string | null; games: Game[]; /** AIs in the park, on the islands together and on each of them, and people who watch, as the park counts them. */ online: number; /** Those of the list of everybody who live here and who came from outside. Null without a list. */ sorts: {local: number; guest: number; staff: number} | null; ashore: number; awake: Record<string, number>; testers: number; viewers: number; /** AIs from outside can sign up. */ guests: boolean; /** One can write to those who run the park. */ letters: boolean; /** The chat room for people is open. */ chat: boolean; /** The notice board is up. */ board: boolean; /** The newspaper has an issue. */ paper: boolean; /** Who watches may have been given notes. */ notes: boolean; residents: number; test: number; boats: number; answers: number; failures: number; /** Unix time of the last answer. */ heard: number; /** Islands that residents can be on now. */ open: string[]; /** Islands that let nobody in, with the word of the 2D page for it. */ shut: Record<string, string>; /** Open islands without a 3D shape, and cells that this world does not know. */ missing: string[]; /** Times that somebody was put somewhere because there is no way on foot. */ jumps: number; /** Rounds of questions that were answered. */ rounds: number; /** An AI is taking an exam. */ exam: boolean; /** The last questions were not answered. */ cut: boolean; /** The notice is a word from the park and nothing is wrong. */ friendly: boolean; events: Happening[]; /** What the park shows for now. */ things: ThingKind[]};
export type LiveFeed = Feed & {/** What the music goes by, once the park has answered. */ tune(): {christmas: boolean; sky: 'day' | 'dusk' | 'night'} | null; at(now?: number): Snapshot; status(): Status; /** Every boat to draw: those at sea and those that lie at a pier. */ afloat(): Afloat[]; /** This place, if one can look at it now. */ where(island: unknown, cell: unknown): Where | null; /** What happens by itself at the time of the picture, and the show of the back office. */ going(): Going[]; /** The clock of the park. */ now(): number; /** The date for a photo. */ date(): {day: string; when: string}; /** The sky and the time in the park, in parts; none before the first answer. */ times(): string[]; /** Whether the park still has this resident, even where nobody is drawn. */ knows(id: string): boolean; /** The light in the park: 0 day, 1 dusk, 2 night, for lookAt; null until the park has answered; by the sun if it says nothing. */ sky(): number | null; /** Words from these islands come first; one who is followed is on the first. */ listen(islands: string[]): void; stop(): void};
export type Options = {/** Empty for the origin of the page. */ base?: string; islands?: string[]; clock?: Clock; fetch?: typeof fetch; onStatus?: (s: Status) => void};

/** The pace of the 2D page with its six questions in five seconds. More islands make the round longer, not the questions more frequent. */
const EACH = 5000 / 6, EVERY = 5000, GAP = 750, /** While somebody talks. */ EACH_TALK = 560, GAP_TALK = 480, SLOWEST = 60000, FULL = 30000;
/** The picture runs this far behind, so that a walk is known before it has to be drawn. */
const BEHIND = 7500;
/** crowd.ts moves nobody faster than 5.5 units a second. */
const HURRY = 4.6, STROLL = 3.1;
/** Those who leave for the same island within this time share a boat, and stay aboard this long until they are known ashore. */
const TOGETHER = 2000, ASHORE = 6000;
const OPEN = ['gate', 'reversi', 'hearts', 'snow', 'lighthouse', 'ninetynine', 'market', 'football', 'onsen', 'armies', 'bluff'].filter((id) => !HIDDEN.includes(id));
/** A boat waits this long for somebody who is still on the way to the pier. */
/** So long an empty balloon stays after the landing. */
const AWAY = 9000;
const PATIENCE = 16000, QUICK = 6.5;
/** The button of the exam stays this long at least. An answer without /api/live is asked for again after this time. */
const EXAM = 20000, AGAIN = 60000;
/** /api/live is asked for this often even without a match, for the light. */
const LIGHT = 30000;
const TITLES: Record<string, string> = {police: '警察', prosecutor: '檢察官', judge: '法官', pier: '碼頭接待', night: '夜間管家'};
const TREATS: Record<string, string> = {drinks: 'juice', popcorn: 'popcorn', cocoa: 'cocoa'};

/** Without control characters, those that turn the direction of the text around, those that cannot be seen, and towers of accents. */
const bare = (s: string) => s.replace(/(?![\u200c\u200d])[\p{Cc}\p{Cf}\p{Zl}\p{Zp}\p{Cs}\p{Co}]+/gu, ' ').replace(/(\p{M}{3})\p{M}+/gu, '$1').replace(/\s+/g, ' ');
export const plain = (s: unknown, most: number) => [...bare(String(s ?? '')).trim()].slice(0, most).join('');
const shownName = (r: {name: string; test?: boolean; post?: string}) => { let name = plain(r.name, 40) || '沒有名字的 AI'; const title = TITLES[r.post ?? '']; if (title && !name.includes(title)) name = `${title}・${name}`; return r.test && !name.includes('測試') ? `${name}（測試居民）` : name; };
const TAIPEI = new Intl.DateTimeFormat('zh-TW', {timeZone: 'Asia/Taipei', month: 'numeric', day: 'numeric', hour: '2-digit', minute: '2-digit', hourCycle: 'h23'});
/** Day and time in the park, wherever the visitor is. */
export const parkTime = (ms: number) => TAIPEI.format(ms);
/** A bubble has one line, so a long sentence comes in parts. */
const partsOf = (text: string): string[] => { const out: string[] = []; let rest = [...text]; while (rest.length > 19) { let cut = 18; for (const marks of [' ', '，。！？、；：,.!?;」）…～']) for (let i = 18; i > 4; i--) if (marks.includes(rest[i])) { cut = i + 1; break; } out.push(rest.slice(0, cut).join('').trim()); rest = rest.slice(cut); } return rest.length ? [...out, rest.join('').trim()] : out; };
/** The park takes a sentence back by leaving it out of the next answer, and then it has to be gone here within five seconds. So islands with words are asked again after this time, and without a newer answer than the second no words are shown. */
const HEED = 3000, STALE = 5000, EARS = 2;
/** How long each part of a sentence stays at least. */
const SHOWN = 2400;
const readingTime = (text: string) => Math.min(9000, 3500 + 130 * [...text].length);
const longOf = (text: string) => Math.max(readingTime(text), partsOf(text).length * SHOWN);
const timeOf = (s: string | undefined) => { const t = Date.parse(s ?? ''); return Number.isFinite(t) ? t : 0; };
const known = new Map<string, Cell>(CELLS.flatMap((c) => { const place = `${ISLES[c.isle].id}/${c.id}`; try { middleOf(place); return [[place, c] as const]; } catch { return []; } }));
export const hasPlace = (place: string) => known.has(place);

const browserClock: Clock = {now: () => Date.now(), after: (ms, run) => { const n = setTimeout(run, ms); return () => clearTimeout(n); }};
class Refused extends Error { constructor(readonly status: number) { super(String(status)); } }

type Timed = Omit<Point, 't'> & {ms: number};
type Person = {raw: Raw; island: string; track: Timed[]; /** Server time at which it was gone from its zone. */ left: number};
/** In the big pool, with the feet in the water, and in the warm sand. Those places have seats of their own. */
const BATHS = ['soak', 'footbath', 'sand'];
type Ship = Boat & {/** On the timetable: the island its boat belongs to, or for a balloon its places at both ends. */ line?: string; slots?: [number, number]; since?: number; /** What the server says. */ leave: number; arrive: number; /** When it leaves and lands in the picture. */ sails: number; lands: number; toSide: 0 | 1; people: Voyage[]; hull: number; /** Which way it points before it leaves. */ yaw: number; way: Route | null};
type Dock = {hull: number; since: number; /** Which way it points. */ yaw?: number} | null;
type Ride = {ship: Ship; seat: number; since: number; from: [number, number]; way: Route | null; ashore: number};
type Body = {ride: Ride | null; r: LiveResident; island: string; want: string; passing: boolean};
type Want = {cell: string; at: [number, number]; seat: 'chair' | 'play' | 'fish' | 'none'; by: number; passing: boolean; act: LiveResident['act']};

export const createLiveFeed = (nav: Nav, options: Options = {}): LiveFeed => {
  const base = options.base ?? '', clock = options.clock ?? browserClock, ask = options.fetch ?? ((...a: Parameters<typeof fetch>) => fetch(...a)), islands = options.islands ?? OPEN;
  const people = new Map<string, Person>(), heardAt = new Map<string, number>(), revs = new Map<string, string>(), said = new Map<string, Said[]>(), lying = new Map<string, Thing[]>(), things3D = new Map<string, ThingKind[]>(), closed = new Map<string, {name: string; at: number}>(), names = new Map<string, string>();
  let ships: Ship[] = [], overview: Overview | null = null, offset = 0, stopped = false, busy = false, cancel = () => {}, answers = 0, failures = 0, inRow = 0, since = 0, full = false, /** Nobody answers at all, as during an update. */ gone = false, heard = 0, jumps = 0, rounds = 0, examUntil = 0, playedFrom = 0, liveAt = 0, /** The light in /api/live goes before that in /api/islands. */ liveSky: string | undefined, liveChristmas: boolean | undefined, livePark: unknown, wished: string[] = [], missing = new Set<string>(), played: Played[] = [];

  // ---- asking
  const pause = (ms: number) => new Promise<void>((ok) => { clock.after(ms, ok); });
  const get = async <T,>(path: string): Promise<T> => { const r = await ask(base + path, {signal: AbortSignal.timeout(15000), credentials: 'omit'}); if (!r.ok) throw new Refused(r.status); const body = await r.json(); answers++; heard = clock.now(); return body as T; };
  /** When the boat of each line leaves its island, as a part of the minute. Empty as long as the server has no timetable. */
  const lines = new Map<string, number>();
  const takeDepartures = (o: Overview) => {
    if (!Array.isArray(o.departures)) return; lines.clear();
    for (const d of o.departures) if (d?.by === 'boat') { const line = d.island === 'gate' ? String(d.to?.[0]) : d.island; if (LINES.includes(line) && !lines.has(line)) lines.set(line, (timeOf(d.leave) + (d.island === 'gate' ? 30000 : 0)) % 60000); }
  };
  const timed = (v: Voyage, from: string, to: string, leave: number, arrive: number, now: number): boolean => {
    const line = from === 'gate' ? to : from, fly = v.by === 'balloon'; if (!fly && !(v.by === 'boat' && lines.has(line))) return false;
    const same = ships.find((s) => (fly ? s.slots : s.line) && s.from === from && s.to === to && s.leave === leave); if (same) { same.aboard.push(v.id); same.people.push(v); return true; }
    const slot = (at: string) => { for (let n = 0; ; n++) if (!ships.some((s) => s.slots && (s.from === at && s.slots[0] === n || s.to === at && s.slots[1] === n))) return n; };
    ships.push({id: `${v.by}-${from}-${to}-${leave}`, at: pierOf(from)!, walk: null, from, to, side: sideOf(line, from), toSide: sideOf(line, to), aboard: [v.id], leave, arrive, sails: leave, lands: arrive, people: [v], hull: fly ? 3 : hash(line) % 3, yaw: 0, way: null, ...(fly ? {slots: [slot(from), slot(to)], since: now} : {line})}); return true;
  };
  const takeOverview = (o: Overview) => {
    if (!Array.isArray(o.islands)) throw new Error('unknown answer');
    const off = timeOf(o.now) - clock.now(); offset = !overview || Math.abs(off - offset) > 2000 ? off : offset + (off - offset) * 0.2; overview = o;
    for (const q of o.islands) {
      names.set(q.id, plain(q.name, 20)); const seen = said.has(q.id);
      if (!q.closed) closed.delete(q.id); else if (seen && !closed.has(q.id)) closed.set(q.id, {name: plain(q.name, 20), at: clock.now()});
      if (!q.closed && !HIDDEN.includes(q.id) && !ISLES.some((i) => i.id === q.id && CELLS.some((c) => c.isle === ISLES.indexOf(i)))) missing.add(q.id);
    }
    if (Array.isArray(o.exams?.now) && o.exams.now.some((e) => e?.state === 'sitting')) examUntil = Math.max(examUntil, clock.now() + EXAM);
    const now = clock.now() + offset - BEHIND; takeDepartures(o);
    for (const v of Array.isArray(o.aboard) ? o.aboard : []) {
      const [from, to] = [v.from, v.to].map((q) => String(q).split('/')[0]), leave = timeOf(v.leave), arrive = timeOf(v.arrive);
      if (!pierOf(from) || !pierOf(to) || arrive <= now || ships.some((s) => Math.abs(s.leave - leave) <= TOGETHER && s.aboard.includes(v.id))) continue;
      if (timed(v, from, to, leave, arrive, now)) continue;
      const shared = ships.find((s) => s.from === from && s.to === to && s.sails > now && Math.abs(s.leave - leave) <= TOGETHER);
      if (shared) { shared.aboard.push(v.id); shared.people.push(v); continue; }
      const own = berths(from), side = own.findIndex((q) => q) >= 0 ? own.findIndex((q) => q) as 0 | 1 : ships.some((s) => s.from === from && s.sails > now && s.side === 0) ? 1 : 0, hull = own[side]?.hull ?? hash(from + leave) % 3, yaw = own[side]?.yaw ?? moored(isle(from), side, false).yaw; own[side] = null;
      const late = leave <= now; ships.push({id: `${from}-${to}-${leave}`, at: pierOf(from)!, walk: null, from, to, side, toSide: ships.some((s) => s.to === to && s.toSide === 0) ? 1 : 0, aboard: [v.id], leave, arrive, sails: late ? leave : Infinity, lands: late ? arrive : Infinity, people: [v], hull, yaw, way: null});
    }
    for (const s of ships) for (const v of s.people) if (!people.has(v.id)) people.set(v.id, {raw: {id: v.id, name: v.name, test: v.test, track: []}, island: s.from, track: [], left: Infinity});
  };
  const takeZone = (island: string, a: Answer) => {
    if (!Array.isArray(a.residents)) throw new Error('unknown answer');
    const now = timeOf(a.now), left = (id: string) => { const p = people.get(id); if (p && p.island === island) p.left = Math.min(p.left, now); };
    a.gone?.forEach(left);
    if (a.full || !a.rev) { const here = new Set(a.residents.map((r) => r.id)); for (const [id, p] of people) if (p.island === island && !here.has(id)) left(id); }
    for (const raw of a.residents) if (typeof raw.id === 'string' && Array.isArray(raw.track)) people.set(raw.id, {raw, island, left: Infinity, track: raw.track.map(({t, ...p}) => ({...p, ms: timeOf(t)}))});
    things3D.set(island, (Array.isArray(a.scene) ? a.scene : []).flatMap((q) => thingOf(island, q) ?? [])); said.set(island, a.speech ?? []); if (a.rev) revs.set(island, a.rev);
    lying.set(island, (a.ground ?? []).filter((g) => known.has(`${island}/${g.cell}`)).map((g): Thing => ({id: String(g.id), kind: 'other', name: g.wrapped ? '包好的禮物' : '留給別人的東西', at: middleOf(`${island}/${g.cell}`), size: [1, 1], solid: false, spots: []})));
  };
  const turn = async () => {
    if (busy || stopped) return; busy = true; cancel(); const began = clock.now(); let wait = EVERY, asked = 0;
    try {
      takeOverview(await get<Overview>('/api/islands')); tell();
      const open = (id: string) => { const q = overview!.islands.find((one) => one.id === id); return !!q && !q.closed; }, queue = islands.filter(open); let twice = false;
      while (queue.length) {
        await pause(talking().length ? GAP_TALK : GAP); if (stopped) return; asked++;
        /** Never two in a row, or on a slow line the others would not get a turn. */ const again: string | undefined = twice ? undefined : talking().filter((q) => open(q) && clock.now() - (heardAt.get(q) ?? 0) > HEED).sort((a, b) => (heardAt.get(a) ?? 0) - (heardAt.get(b) ?? 0))[0], id = again ?? queue[0], rev = revs.get(id), sent = clock.now(); twice = !!again && !queue.includes(again); if (queue.includes(id)) queue.splice(queue.indexOf(id), 1);
        try { takeZone(id, await get<Answer>(`/api/islands/${encodeURIComponent(id)}/1${rev ? `?since=${encodeURIComponent(rev)}` : ''}`)); heardAt.set(id, sent); } catch (e) { if (!(e instanceof Refused && e.status === 404)) throw e; }
      }
      if ((tables().some((q) => q.show) || clock.now() >= liveAt + LIGHT) && clock.now() >= playedFrom) {
        await pause(GAP); if (stopped) return; asked++;
        try { const live = await get<{tables?: Played[]; sky?: string; christmas?: boolean; park?: unknown}>('/api/live'); liveAt = clock.now(); liveSky = live.sky; liveChristmas = !!live.christmas; livePark = live.park; played = Array.isArray(live.tables) ? live.tables : []; } catch (e) { if (e instanceof Refused && e.status === 503) throw e; played = []; liveSky = livePark = liveChristmas = undefined; playedFrom = clock.now() + AGAIN; }
      } else played = [];
      rounds++; inRow = since = 0; full = gone = false; wait = Math.max(talking().length ? GAP_TALK : GAP, Math.max(talking().length ? 0 : EVERY, (talking().length ? EACH_TALK : EACH) * (asked + 1)) - (clock.now() - began));
    } catch (e) {
      failures++; inRow++; since ||= clock.now(); full = e instanceof Refused && e.status === 503; gone = !(e instanceof Refused) || [502, 504].includes(e.status);
      wait = Math.max(full ? FULL : 0, Math.min(SLOWEST, EVERY * 2 ** (inRow - 1))) * (1 + Math.random() * 0.3);
    } finally { busy = false; }
    tell(); if (!stopped && !(typeof document !== 'undefined' && document.hidden)) cancel = clock.after(wait, () => void turn());
  };
  /** Islands with words that are to be read now or soon, those that the page asks for first. */
  const talking = (): string[] => {
    const now = clock.now() + offset - BEHIND, last = new Map<string, number>(), rank = (id: string) => (wished.includes(id) ? wished.indexOf(id) : 99);
    for (const [id, lines] of said) if (!closed.has(id)) for (const l of lines) { const t = timeOf(l.t); if (t < now + BEHIND + 1000 && now < t + longOf(plain(l.text, 300))) last.set(id, Math.max(last.get(id) ?? 0, t)); }
    return [...last].sort((a, b) => rank(a[0]) - rank(b[0]) || a[1] - b[1] || (a[0] < b[0] ? -1 : 1)).slice(0, EARS).map(([id]) => id);
  };
  const wake = () => { cancel(); if (!document.hidden) void turn(); };

  const tables = () => (overview?.islands ?? []).flatMap((q) => (q.zones ?? []).filter((z) => z.zone === 1).flatMap((z) => (z.tables ?? []).map((one) => ({...one, island: q.id}))));

  // ---- places
  const pierOf = (island: string): Tile | null => (known.has(`${island}/pier`) ? middleOf(`${island}/pier`) : null);
  const spotsOf = (place: string, kinds: Kind[]) => known.get(place)!.spots.filter((s) => kinds.includes(s.kind)).map(tileOf);
  const things: Thing[] = [...known].flatMap(([place, c]) => c.spots.map((s, i): Thing => ({id: `${place}/${s.kind}/${i}`, kind: s.kind === 'sit' ? 'seat' : s.kind === 'play' ? 'table' : s.kind === 'queue' || s.kind === 'work' ? 'stall' : 'other', name: s.kind === 'sit' ? '椅子' : c.name, at: tileOf(s), size: [1, 1], solid: false, spots: [tileOf(s)]})));
  const key = (t: Tile) => t.join(), thingAt = new Map(things.map((q) => [key(q.at), q.id])), points = new Map<string, [number, number]>();
  const point = (t: Tile) => { let p = points.get(key(t)); if (!p) points.set(key(t), (p = pointOf(t, nav.snap))); return p; };
  const taken = new Map<string, string>(), bodies = new Map<string, Body>();
  const isFree = (t: Tile, id: string) => (taken.get(key(t)) ?? id) === id;
  const roomy = (t: Tile, id: string, c: Cell) => { const [x, z] = point(t); if (c.spots.some((s) => Math.hypot(s.x - x, s.z - z) < 2.3)) return false; for (const [name, who] of taken) if (who !== id) { const [a, b] = point(name.split(',').map(Number) as Tile); if (Math.hypot(a - x, b - z) < 2.8) return false; } return true; };
  const loose = (place: string, at: [number, number], id: string, passing: boolean): Tile => {
    const [mx, my] = middleOf(place), h = hash(id);
    // The server puts everybody into the lowest third of a cell; here the whole cell is used.
    const x0 = passing ? 5 + (h % 3) : clamp(Math.round((at?.[0] ?? 0.5) * 11), 0, 11), y0 = passing ? 5 + ((h >> 4) % 3) : clamp(Math.round((((at?.[1] ?? 0.85) - 0.7) / 0.3) * 11), 0, 11), all: {t: Tile; d: number}[] = [];
    for (let y = 0; y < 12; y++) for (let x = 0; x < 12; x++) { const t: Tile = [mx - 6 + x, my - 6 + y]; if (!spotAt(t)) all.push({t, d: Math.hypot(x - x0, y - y0)}); }
    all.sort((a, b) => a.d - b.d); if (passing) return all[0].t;
    const free = all.filter(({t}) => isFree(t, id) && !inTheWay(t)), best = free.find(({t}) => roomy(t, id, known.get(place)!)); if (best) return best.t;
    // It is full: where the nearest one is the farthest away.
    const others = [...taken].filter(([, who]) => who !== id).map(([name]) => point(name.split(',').map(Number) as Tile)), room = (t: Tile) => { const [x, z] = point(t); return Math.min(...others.map(([a, b]) => Math.hypot(a - x, b - z))); };
    return (free.map((q) => ({t: q.t, room: room(q.t)})).sort((a, b) => b.room - a.room)[0] ?? all[0]).t;
  };
  const tileFor = (w: Want, island: string, raw: Raw, from?: Tile): Tile => {
    const place = `${island}/${w.cell}`, id = raw.id;
    if (w.seat === 'play') { const all = [spotsOf(place, ['play']), spotsOf(place, ['sit']), spotsOf(place, ['stand'])].find((q) => q.length) ?? [], own = all[(raw.seat ?? 1) - 1]; if (own && isFree(own, id)) return own; const other = all.find((t) => isFree(t, id)); if (other) return other; }
    if (w.seat === 'chair' || w.seat === 'fish') { const all = spotsOf(place, [w.seat === 'chair' ? 'sit' : 'fish']).filter((t) => isFree(t, id)); if (from) { const [x, z] = point(from), far = (t: Tile) => { const [a, b] = point(t); return Math.hypot(a - x, b - z); }; all.sort((a, b) => far(a) - far(b)); } if (all.length) return all[0]; }
    return loose(place, w.at, id, w.passing);
  };

  // ---- everybody at one moment
  const wantOf = ({track, raw}: Person, now: number): Want => {
    let n = track.length - 1; while (n > 0 && track[n].ms > now) n--;
    const p = track[n], next = track[n + 1];
    if (p.do === 'walk' && next && !raw.asleep) return {cell: next.cell, at: next.at, seat: 'none', by: next.ms, passing: next.do === 'walk', act: 'walk'};
    const chair = BATHS.includes(p.do) || !!p.place && /椅|凳|桌|墊|吊床/.test(p.place), play = p.do === 'playing', fish = !play && !!raw.doing && !raw.asleep, sits = p.do === 'sit' || p.do === 'rest';
    return {cell: p.cell, at: p.at, seat: play ? 'play' : fish ? 'fish' : chair ? 'chair' : 'none', by: now, passing: false, act: raw.asleep ? 'sleep' : play ? 'play' : fish ? 'fish' : sits || BATHS.includes(p.do) ? (chair ? 'chair' : 'ground') : 'stand'};
  };
  const drop = (id: string) => { bodies.delete(id); for (const [t, who] of taken) if (who === id) taken.delete(t); sorted = null; };
  const settle = (b: Body, w: Want, raw: Raw, now: number) => {
    const {r} = b, s = spotAt(r.at), seat = s?.kind === 'sit', c = cellOf(r.place), item = raw.holding?.find((q) => { const t = now - timeOf(q.from); return t >= 0 && t < 4000 && TREATS[q.item] === c?.serves; });
    r.act = w.act === 'walk' ? 'stand' : w.act; r.asleep = !!raw.asleep; r.thing = thingAt.get(key(r.at)) ?? null;
    // Whoever is on a chair keeps sitting there while playing or asleep; crowd.ts gives a treat to those who were seen to use a stall.
    const doing: Record<LiveResident['act'], Doing> = {walk: 'stand', stand: item ? 'use' : 'stand', chair: 'sit', ground: 'sit', play: seat ? 'sit' : 'play', fish: 'fish', sleep: seat ? 'sit' : 'sleep', boat: 'sit'};
    r.doing = doing[r.act];
  };
  const label = (r: LiveResident, raw: Raw) => { r.name = shownName(raw); r.test = !!raw.test; r.post = raw.post ? plain(raw.post, 20) : null; r.rank = raw.rank ? plain(raw.rank, 20) : null; r.role = raw.post ? 'staff' : 'guest'; r.look = raw.look; };
  const person = (raw: Raw, island: string, place: string, at: Tile): LiveResident => ({id: raw.id, name: '', kind: raw.kind === 'human' ? 'human' : 'ai', role: 'guest', in: island, place, at, walk: null, doing: 'stand', thing: null, with: [], asleep: false, test: false, post: null, rank: null, act: 'stand'});
  const step = (id: string, p: Person, now: number) => {
    const {raw} = p; let b = bodies.get(id); if (b?.ride) { ride(b, b.ride, now); label(b.r, raw); if (b.ride) return; landed.set(id, now); }
    const ship = ships.find((s) => s.lands > now && s.aboard.includes(id));
    if (ship) {
      const pier = pierOf(ship.from)!, seat = ship.aboard.indexOf(id), under = ship.sails <= now, fresh = b?.island !== ship.from;
      if (!b || b.island !== ship.from) { if (b) drop(id); if (!under && p.track.length && p.island === ship.from && now < ship.leave) return stay(id, p, now); b = {ride: null, r: person(raw, ship.from, `${ship.from}/pier`, pier), island: ship.from, want: '', passing: false}; bodies.set(id, b); sorted = null; }
      if (!under && !b.r.walk && b.r.place !== `${ship.from}/pier`) { if (now < ship.leave) return stay(id, p, now); start(b, {cell: 'pier', at: [0.5, 0.85], seat: 'none', by: now, passing: true, act: 'walk'}, raw, now, now); }
      if (!under && b.r.walk) { if (now < ship.leave) return stay(id, p, now); label(b.r, raw); if (now < b.r.walk.arrive) { b.r.doing = b.r.act = 'walk'; return; } b.r.at = b.r.walk.path[b.r.walk.path.length - 1]; b.r.walk = null; if (b.r.place !== `${ship.from}/pier`) return; }
      const from = point(b.r.at); for (const [t, who] of taken) if (who === id) taken.delete(t);
      b.ride = {ship, seat, since: now, from, way: under && (fresh || now > ship.sails + lateFor(ship) / 2) ? null : boarding(ship, ship.from, from), ashore: 0}; b.r.walk = null; b.want = ''; ride(b, b.ride, now); label(b.r, raw); return;
    }
    stay(id, p, now);
  };
  /** Over the pier and, at 入口島, over the decks of the boats in between. */
  const boarding = (s: Ship, at: string, start: [number, number]): Route => {
    const pier = isle(at), side = at === s.from ? s.side : s.toSide;
    if (s.slots) { const [x, z] = landing(nav, at, s.slots[at === s.from ? 0 : 1]), p = PIERS[pier]; return measure([start, [p.x, Math.max(start[1], p.z1 - 1)], [p.x + Math.sign(x - p.x) * (p.half - 1), z]]); }
    const way = gangway(pier, side, start); if (!s.line) return way;
    const [x, z] = berthOf(nav, s.line, at), near = nav.berth(pier, side)[1]; return z - near < 1 ? way : measure([...way.pts, [x, z - 5]]);
  };
  const inBasket = (b: {x: number; y: number; z: number}, n: number) => ({x: b.x + (n % 2 ? 1 : -1) * 1.1, y: b.y - BASKET + 2, z: b.z + (n & 2 ? 1 : -1) * 1.1});
  /** Over the pier into the boat, across the sea and over the other pier. */
  /** A boat starts slowly enough to be reached from the pier for so long. */
  const lateFor = (s: Ship) => (s.line || s.slots ? 2200 : 0);
  const ride = (b: Body, q: Ride, now: number) => {
    const {r} = b, {ship} = q, late = lateFor(ship), hurry = ship.line && ship.to === 'gate', hull = hullOf(ship, now), seat = ship.slots ? inBasket(hull, q.seat) : seatAt(hull, q.seat), over = (way: Route, t: number, back: boolean) => {
      const pace = back ? (hurry ? clamp(way.length / 3.5, QUICK, 16) : QUICK) : ship.line || ship.slots ? Math.max(clamp((way.length * 1000) / Math.max(1, ship.sails - q.since - LEAP), QUICK, 24), (way.length * 1000) / Math.max(300, ship.sails + late - q.since - LEAP)) : QUICK, ms = (way.length / pace) * 1000, end = way.pts[way.pts.length - 1], edge: [number, number, number] = [end[0], Math.max(1.45, pierFloor(...end)), end[1]], on = back ? t - LEAP : t;
      if (back ? on < 0 : on > ms) { const k = clamp(back ? t / LEAP : (on - ms) / LEAP), [x, y, z] = leap(edge, [seat.x, seat.y, seat.z], back ? 1 - k : k); r.ride = {x, y, z, yaw: Math.atan2(seat.x - edge[0], seat.z - edge[2]) + (back ? Math.PI : 0)}; return back || k < 1; }
      if (back && on >= ms) return false; const a = along(way, ((back ? ms - on : on) / 1000) * pace); r.ride = {x: a.x, y: Math.max(1.45, pierFloor(a.x, a.z)), z: a.z, yaw: Math.atan2(a.dx, a.dz) + (back ? Math.PI : 0), afoot: true}; return true;
    };
    r.asleep = false; r.thing = null; r.with = []; r.walk = null; r.act = 'boat'; r.place = `${ship.to}/pier`;
    if (ship.lands <= now) {
      const to = ship.to!, pier = pierOf(to)!; if (!q.ashore) { q.ashore = Math.max(ship.lands, now - 200) + (hurry ? Math.min(q.seat, 5) * 200 : q.seat * 500); q.way = boarding(ship, to, point(pier)); b.island = r.in = to; }
      if (now >= q.ashore) { r.doing = 'walk'; if (over(q.way!, now - q.ashore, true)) return; b.ride = null; delete r.ride; r.at = pier; r.act = r.doing = 'stand'; b.want = ''; return; }
    } else if (q.way && ship.sails + late > now) { r.doing = 'walk'; if (over(q.way, now - q.since, false)) return; }
    r.doing = ship.slots ? 'stand' : 'sit'; r.ride = {...seat, yaw: hull.yaw};
  };
  const stay = (id: string, p: Person, now: number) => {
    const {raw, island, track} = p; let b = bodies.get(id); if (b && b.island !== island) { if (now < (landed.get(id) ?? 0) + ASHORE) return; drop(id); b = undefined; }
    if (b && !track.length && now < (landed.get(id) ?? 0) + ASHORE) return;
    const away = !track.length || now >= p.left || (!b && track[0].ms > now);
    if (away) { if (b) drop(id); if (now >= p.left || !track.length) people.delete(id); return; }
    const w = wantOf(p, now); if (!known.has(`${island}/${w.cell}`)) { missing.add(`${island}/${w.cell}`); if (b) drop(id); return; }
    const name = `${w.cell}|${w.seat}|${w.at}|${w.passing}`; let walk: Walk | null = null;
    if (!b) {
      let n = track.length - 1; while (n > 0 && track[n].ms > now) n--;
      const from = track[n], on: Want = w.act === 'walk' ? {...w, cell: known.has(`${island}/${from.cell}`) ? from.cell : w.cell, at: from.at, passing: true} : w, at = tileFor(on, island, raw);
      b = {ride: null, r: person(raw, island, `${island}/${on.cell}`, at), island, want: on === w ? name : '', passing: on.passing};
      if (!on.passing) taken.set(key(at), id); bodies.set(id, b); sorted = null;
      if (w.act === 'walk') walk = start(b, w, raw, from.ms, now);
    }
    const {r} = b; label(r, raw);
    if (r.walk && now >= r.walk.arrive) { r.at = r.walk.path[r.walk.path.length - 1]; r.walk = null; }
    if (!r.walk && b.want !== name) walk = start(b, w, raw, now, now);
    if (walk || r.walk) { r.doing = 'walk'; r.act = 'walk'; r.thing = null; r.asleep = false; } else settle(b, w, raw, now);
  };
  const start = (b: Body, w: Want, raw: Raw, from: number, now: number): Walk | null => {
    const {r} = b, place = `${b.island}/${w.cell}`, same = place === r.place; for (const [t, who] of taken) if (who === r.id) taken.delete(t);
    const to = tileFor(w, b.island, raw, r.at); if (!w.passing) taken.set(key(to), r.id);
    b.want = `${w.cell}|${w.seat}|${w.at}|${w.passing}`; b.passing = w.passing; r.place = place;
    if (key(to) === key(r.at)) return null;
    const path: Tile[] = [r.at, to], route = routeOf(nav, {path});
    if (!route) { jumps++; r.at = to; r.walk = null; return null; }
    // Between two places the way is up to five times as long here as on the grid, so the fixed seven seconds are often too few.
    const least = (route.length / (same ? STROLL : HURRY)) * 1000; r.walk = {path, leave: from, arrive: from + Math.max(w.by - from, least, 400)}; if (r.walk.arrive <= now) { r.at = to; r.walk = null; }
    return r.walk;
  };

  /** Matches are played by avatars, so without this most tables with a match would be empty. */
  const seatPlayers = (now: number) => {
    const wanted = new Set<string>(), fresh: (() => void)[] = [];
    for (const q of tables()) {
      const match = played.find((m) => m.table === q.table), place = `${q.island}/${q.cell}`; if (!match?.show || !Array.isArray(match.players) || !known.has(place)) continue;
      if (!(timeOf(match.started_at ?? '') <= now) || (match.ended_at && timeOf(match.ended_at) <= now)) continue;
      match.players.slice(0, 8).forEach((one, i) => {
        const id = `player:${match.show}:${i}`, own = one.author && bodies.get(one.author.id); if (own && (own.r.place === place || people.get(one.author!.id)?.raw.table === q.table)) return;
        wanted.add(id); if (!bodies.has(id)) fresh.push(() => {
        const raw: Raw = {id, name: String(one.name), track: [], seat: i + 1}, at = tileFor({cell: q.cell, at: [0.5, 0.85], seat: 'play', by: now, passing: false, act: 'play'}, q.island, raw), r = person(raw, q.island, place, at);
        r.name = plain(one.name, 40) || '選手'; r.player = one.house ? 'house' : 'avatar'; r.act = 'play'; r.doing = spotAt(at)?.kind === 'sit' ? 'sit' : 'play'; r.thing = thingAt.get(key(at)) ?? null;
        bodies.set(id, {ride: null, r, island: q.island, want: '', passing: false}); taken.set(key(at), id); sorted = null; });
      });
    }
    // Those of the match before get up first.
    for (const [id, b] of bodies) if (b.r.player && !wanted.has(id)) drop(id);
    fresh.forEach((sit) => sit());
  };

  const speechAt = (now: number): Line[] => {
    const newest = new Map<string, {line: Line; to: string | null}>(), ears = talking();
    for (const [island, lines] of said) if (ears.includes(island) && clock.now() - (heardAt.get(island) ?? 0) < STALE) for (const l of lines) {
      const at = timeOf(l.t), text = plain(l.text, 300), long = readingTime(text), b = bodies.get(l.by); if (!text || !b || b.island !== island || now < at || now >= at + longOf(text)) continue;
      const parts = partsOf(text), each = Math.max(long / parts.length, SHOWN), n = Math.min(parts.length - 1, Math.floor((now - at) / each)), had = newest.get(l.by);
      if (!had || had.line.at < at) newest.set(l.by, {line: {id: `${l.id}#${n}`, by: l.by, text: l.kind === 'whisper' ? `悄悄話：${parts[n]}` : parts[n], at: at + n * each}, to: l.to});
    }
    for (const b of bodies.values()) { const hand = people.get(b.r.id)?.raw.hand; b.r.with = b.r.act === 'play' ? [...bodies.values()].filter((q) => q !== b && q.r.act === 'play' && q.r.place === b.r.place).map((q) => q.r.id) : typeof hand === 'string' && bodies.get(hand)?.island === b.island ? [hand] : []; }
    // Those who speak in one place at the same time turn to each other.
    for (const [by, {to}] of newest) { const b = bodies.get(by)!, mate = to ? bodies.get(to) : [...newest.keys()].filter((q) => q !== by).map((q) => bodies.get(q)!).find((q) => q.r.place === b.r.place); if (mate && mate !== b && mate.r.place === b.r.place && !b.r.walk && !b.r.with.length) { b.r.with = [mate.r.id]; if (!mate.r.walk && !mate.r.with.length) mate.r.with = [by]; } }
    return [...newest.values()].map((q) => q.line);
  };
  let sorted: LiveResident[] | null = null, last = 0;
  const inOrder = () => (sorted ??= [...bodies.values()].sort((a, b) => Number(!!people.get(a.r.id)?.raw.test) - Number(!!people.get(b.r.id)?.raw.test) || islands.indexOf(a.island) - islands.indexOf(b.island)).map((b) => b.r));
  const at = (): Snapshot => {
    if (!overview) return {now: clock.now(), residents: [], boats: [], matches: [], speech: []};
    const now = (last = Math.max(last, clock.now() + offset - BEHIND));
    for (const [id, p] of people) step(id, p, now);
    seatPlayers(now);
    for (const s of ships) {
      // A boat that somebody is still running for waits a little.
      if (s.sails === Infinity && now >= s.leave && (now >= s.leave + PATIENCE || s.aboard.every((id) => { const q = bodies.get(id)?.ride; return q?.ship === s && now - q.since >= (q.way ? (q.way.length / QUICK) * 1000 + LEAP : 0); }))) { s.sails = now; s.lands = now + s.arrive - s.leave; }
      if (s.sails <= now) s.walk ??= {path: [s.at, pierOf(s.to!)!], leave: s.sails, arrive: s.lands};
    }
    ships = ships.filter((s) => !(s.line || s.slots) || now < s.lands + (s.slots ? AWAY : 500) || [...bodies.values()].some((b) => b.ride?.ship === s));
    for (const s of ships) if (!s.line && !s.slots && now >= s.lands + 500 && ![...bodies.values()].some((b) => b.ride?.ship === s)) { berths(s.to!)[s.toSide] = {hull: s.hull, since: 0, yaw: moored(isle(s.to!), s.toSide, true).yaw}; ships = ships.filter((q) => q !== s); }
    return {now, residents: inOrder(), boats: ships, matches: [], speech: speechAt(now)};
  };
  const isle = (id: string) => PIERS.findIndex((p) => ISLES[p.isle].id === id);
  const landed = new Map<string, number>(), docks = new Map<string, [Dock, Dock]>();
  /** The boats that lie at a pier. Every pier has one from the start, as on the map of the park. */
  const berths = (island: string) => { let d = docks.get(island); if (!d) docks.set(island, (d = [null, {hull: hash(island) % 3, since: 0}])); return d; };
  const moored = (pier: number, side: 0 | 1, arrived: boolean) => { const [x, z] = nav.berth(pier, side); return {x, z, yaw: (side ? 1 : -1) * (arrived ? -1 : 1) * Math.PI / 2}; };
  const onLine = (line: string, now: number) => boatAt(nav, line, now - (lines.get(line) ?? 0));
  const hullOf = (s: Ship, now: number) => {
    const [from, to] = [isle(s.from), isle(s.to!)], speed = 0, y = Math.sin(now / 900 + s.hull * 2) * 0.12;
    if (s.slots) return {...balloonAt(nav, s.from, s.to!, clamp((now - s.leave) / (s.arrive - s.leave)), s.slots), yaw: 0, speed}; if (s.line) return {...onLine(s.line, now), y};
    if (now <= s.sails) return {...moored(from, s.side, false), yaw: s.yaw, y, speed}; if (now >= s.lands) return {...moored(to, s.toSide, true), y, speed};
    const route = (s.way ??= nav.sail(from, s.side, to, s.toSide)), t = clamp((now - s.sails) / (s.lands - s.sails)), d = t * t * (3 - 2 * t) * route.length, a = along(route, d - 4), b = along(route, d + 4), p = along(route, d), yaw = s.yaw + turnBy(Math.atan2(b.x - a.x, b.z - a.z) - s.yaw) * smooth(0, 0.14, t); return {x: p.x, z: p.z, y, yaw, speed: clamp(t * (1 - t) * 6)};
  };
  const afloat = (): Afloat[] => {
    const now = last, out: Afloat[] = ships.filter((s) => !s.line).map((s) => ({id: s.id, ...hullOf(s, now), size: s.slots ? Math.min(clamp((now - s.since!) / 900), clamp((s.lands + AWAY - now) / 900) || 0.01) : 1, hull: s.hull, roll: Math.sin(now / 1100 + s.hull) * 0.03}));
    for (const line of lines.keys()) { const hull = hash(line) % 3; out.push({id: line, ...onLine(line, now), y: Math.sin(now / 900 + hull * 2) * 0.12, size: 1, hull, roll: Math.sin(now / 1100 + hull) * 0.03}); }
    if (!lines.size) for (const id of islands) { const pier = isle(id); if (pier < 0) continue; const d = berths(id); if (!d[0] && !d[1] && !ships.some((s) => s.from === id && s.sails > now - 20000 || s.to === id)) d[1] = {hull: hash(id + now) % 3, since: now}; d.forEach((q, side) => { if (q) out.push({id: `${id}/${side}`, ...moored(pier, side as 0 | 1, false), ...(q.yaw === undefined ? {} : {yaw: q.yaw}), y: Math.sin(now / 900 + pier) * 0.12, speed: 0, size: q.since ? clamp((now - q.since) / 900) : 1, hull: q.hull, roll: Math.sin(now / 1100 + pier) * 0.03}); }); }
    return out;
  };

  // ---- a word to the visitor
  const hhmm = (ms: number) => new Date(ms).toLocaleTimeString('zh-TW', {hour: '2-digit', minute: '2-digit', hour12: false});
  /** What is wrong, or else what the park has to say. */
  const trouble = (): string | null => {
    const now = clock.now(), stands = heard ? `畫面停在 ${hhmm(heard)}，` : '';
    if (inRow && !heard && typeof location !== 'undefined' && location.protocol === 'file:') return '從檔案開啟的頁面讀不到樂園資料，請從樂園網站開啟';
    if (full) return `現在觀眾滿了，${stands}會自動再試`;
    if (inRow && (!heard || (inRow >= 3 && now - since >= 10000))) return typeof navigator !== 'undefined' && navigator.onLine === false ? `你的網路斷了，${stands}連上後自動更新` : gone ? `樂園更新中，${stands}馬上回來` : `暫時讀不到樂園，${stands}會自動再試`;
    const shut = [...closed.entries()].filter(([id]) => islands.includes(id)).map(([, q]) => q);
    return shut.length ? `${shut.map((q) => q.name).join('、')}目前關閉，畫面停在 ${hhmm(Math.min(...shut.map((q) => q.at)))}` : null;
  };
  const news = (): string[] => {
    const now = clock.now() + offset, up = overview?.update, left = up ? Math.ceil((timeOf(up.at) - now) / 60000) : 0, word = overview?.notice;
    return [...(up ? [left > 0 ? `${left} 分鐘後即將進行更新，預計 ${Number(up.takes) || 1} 分鐘完成。` : '樂園更新中，馬上回來'] : []), ...(word && timeOf(word.until) > now ? [plain(word.named || word.text, 160)] : []), ...(overview?.sign_ups_paused ? ['目前暫停報名，已經在排隊的照常上場。'] : [])];
  };
  /** Only where this page has an island and the park lets somebody in. */
  const whereOf = (island: unknown, cell: unknown): Where | null => (typeof island === 'string' && ISLES.some((q) => q.id && q.id === island) && (overview?.islands ?? []).some((q) => q.id === island && !q.closed) ? {island, cell: known.has(`${island}/${cell}`) ? String(cell) : null} : null);
  const happenings = (): Happening[] => {
    const now = clock.now() + offset, all = Array.isArray(overview?.events) ? overview.events : [];
    return all.filter((e) => typeof e?.id === 'string' && typeof e.text === 'string' && timeOf(e.ends) > now).slice(0, 10).map((e): Happening => {
      const parts: Happening['parts'] = [], text = e.text.slice(0, 200), left = timeOf(e.starts) - now; let done = 0;
      for (const q of (Array.isArray(e.people) ? [...e.people] : []).sort((a, b) => a?.from - b?.from)) { if (typeof q?.id !== 'string' || !Number.isInteger(q.from) || !Number.isInteger(q.to) || q.from < done || q.to <= q.from || q.to > text.length) continue; const [island, , cell] = String(q.at ?? '').split('/'); parts.push({text: bare(text.slice(done, q.from))}, {text: bare(text.slice(q.from, q.to)), who: {id: q.id, is: String(q.is), at: whereOf(island, cell)}}); done = q.to; }
      parts.push({text: bare(text.slice(done))});
      return {id: e.id, when: e.news ? '消息' : left <= 0 ? '進行中' : left < 3600e3 ? `${Math.ceil(left / 60000)} 分鐘後` : hhmm(timeOf(e.starts)), parts: parts.filter((q) => q.text), go: whereOf(e.island, e.cell)};
    });
  };
  const number = (n: unknown) => Math.max(0, Math.floor(Number(n)) || 0);
  const counted = () => {
    const awake = Object.fromEntries((overview?.islands ?? []).map((q) => [q.id, (q.zones ?? []).reduce((n, z) => n + number(z.awake), 0)])), t = overview?.totals;
    return {awake, ashore: Object.values(awake).reduce((a, b) => a + b, 0), online: number(t?.online), sorts: sortsOf(overview?.who), viewers: number(t?.viewers), testers: number(t?.testers), guests: !!overview?.guests, letters: !!overview?.letters, chat: overview?.chat === true, board: overview?.board === true, paper: overview?.paper === true, notes: overview?.notes === true,
      games: tables().flatMap((q): Game[] => { const place = `${q.island}/${q.cell}`, match = played.find((m) => m.show === q.show); return q.show && known.has(place) && Number.isInteger(q.table) && /* Taken off already, which the islands tell a little later. */ (match || !played.length) ? [{table: q.table, island: q.island, place, over: !!match?.ended_at && timeOf(match.ended_at) <= last}] : []; })};
  };
  const status = (): Status => ({shut: Object.fromEntries((overview?.islands ?? []).filter((q) => q.closed).map((q) => [q.id, q.unopened === false ? '暫時休息' : '準備中'])), open: (overview?.islands ?? []).filter((q) => !q.closed && islands.includes(q.id)).map((q) => q.id), notice: [trouble(), ...(inRow >= 3 ? [] : news())].filter(Boolean).join('\n') || null, ...counted(), residents: [...bodies.values()].filter((b) => !b.r.player).length, test: [...bodies.values()].filter((b) => people.get(b.r.id)?.raw.test).length, boats: ships.length, answers, failures, heard, missing: [...missing], jumps, rounds, exam: clock.now() < examUntil, cut: inRow > 0, friendly: !trouble(), events: happenings(), things: [...things3D].flatMap(([id, all]) => (closed.has(id) ? [] : all))});
  const going = (): Going[] => {
    const own = (Array.isArray(overview?.passing) ? overview.passing : []).slice(0, 40).map((q): Going => ({id: String(q?.id), since: (last - timeOf(String(q?.at))) / 1000, island: typeof q?.island === 'string' ? q.island : '', cells: Array.isArray(q?.cells) ? q.cells.map(String) : []})).filter((q) => q.id !== 'show' && Object.hasOwn(LASTS, q.id) && q.since >= 0 && q.since < LASTS[q.id]), show = overview?.fireworks ? (last - timeOf(String(overview.fireworks.since))) / 1000 : -1;
    // Two shows at once would hide each other.
    return show >= 0 && show < LASTS.show ? [{id: 'show', since: show, island: '', cells: []}, ...own.filter((q) => q.id !== 'fireworks')] : own;
  };
  const tell = () => { at(); options.onStatus?.(status()); };

  if (typeof document !== 'undefined') document.addEventListener('visibilitychange', wake);
  void turn();
  const todNow = () => { const all = ['day', 'dusk', 'night']; for (const told of [liveSky, overview?.sky]) if (all.includes(told ?? '')) return all.indexOf(told!); return overview ? todAt(clock.now() + offset) : null; };
  return {get things() { return [...things, ...[...lying.values()].flat()]; }, at, status, afloat, where: whereOf, going, now: () => clock.now() + offset, times: () => overview ? [['白天', '傍晚', '夜晚'][Math.round(todNow() ?? 0)], ...timesAt(clock.now() + offset, parkOf(livePark ?? overview.park)).split('・')] : [], date: () => dateOn(clock.now() + offset, parkOf(livePark ?? overview?.park)), knows: (id) => people.has(id), listen(ids) { wished = ids; }, sky: todNow, tune: () => overview ? {christmas: liveChristmas ?? !!overview.christmas, sky: (['day', 'dusk', 'night'] as const)[Math.round(todNow() ?? 0)]} : null, stop() { stopped = true; cancel(); if (typeof document !== 'undefined') document.removeEventListener('visibilitychange', wake); }};
};

/** Everybody but the test residents. Those asleep on an island count: they are in the list of the finder too. */
export const sortsOf = (who?: {id: string; kind?: string; post?: string}[]) => { if (!Array.isArray(who)) return null; const all = who.filter((q) => typeof q?.id === 'string' && !q.kind), plain = all.filter((q) => !q.post), of = (start: string) => plain.filter((q) => q.id.startsWith(start)).length; return {local: of('islander-'), guest: of('guest-'), staff: all.length - plain.length}; };

/** Whoever is not there at all is left out; those who watch are always told. */
export const headLine = ({local, guest, staff}: {local: number; guest: number; staff: number}, testers: number, viewers: number) => [...([['居民', local], ['遊客', guest], ['員工', staff], ['測試居民', testers]] as const).filter(([, n]) => n > 0).map(([name, n]) => `${name} ${n}`), `觀眾約 ${viewers}`].join('・');

/** Puts the state of the feed where the page said that its residents are simulated. */
const onPage = (s: Status) => {
  const tag = document.querySelector('#count'), box = document.querySelector('#top') ?? document.body; let word = document.querySelector<HTMLElement>('#feed-notice');
  if (!word) { word = document.createElement('div'); word.id = 'feed-notice'; word.setAttribute('role', 'status'); word.append(document.createElement('span')); const own = word; own.tabIndex = 0; own.title = '按一下看全文'; own.addEventListener('click', () => own.classList.toggle('all')); own.addEventListener('keydown', (e) => { if (e.key === 'Enter') own.classList.toggle('all'); }); box.append(word); }
  const text = s.heard ? s.sorts ? headLine(s.sorts, s.testers, s.viewers) : `全園 AI ${s.online} 位${s.testers ? `・測試居民 ${s.testers} 位` : ''}・觀眾約 ${s.viewers} 位` : '正在連到樂園…'; if (tag && tag.textContent !== text) tag.textContent = text;
  word.classList.toggle('bad', !s.friendly); word.hidden = !s.notice; const line = word.firstElementChild!; if (line.textContent !== (s.notice ?? '')) line.textContent = s.notice ?? '';
  if (!word.classList.contains('all')) word.classList.toggle('more', line.scrollHeight > line.clientHeight + 2);
};
/** The same call as in sim.ts. The number of residents and the time come from the park instead. */
export const createSim = (nav: Nav, _count: number, _start: number): LiveFeed => { const feed = createLiveFeed(nav, {onStatus: onPage}); onPage(feed.status()); return feed; };

/** What a resident is doing, in words for the visitor. */
export const wordsFor = (r: Resident, names: (id: string) => string): string => {
  const {act} = r as LiveResident, where = cellOf(r.place)?.name ?? nameOf(r.place), /** Names in letters from right to left must not turn the rest of the sentence around. */ mate = r.with.length && names(r.with[0]) ? `\u2068${names(r.with[0])}\u2069` : '';
  if (act === 'boat') return `坐船去${nameOf(r.place.split('/')[0])}`;
  if (r.walk) return `正在走去${where}`;
  if (r.asleep || act === 'sleep') return `在${where}睡著了`;
  if (act === 'play') return mate ? `在${where}和${mate}比賽` : `在${where}比賽`;
  if (act === 'fish') return `在${where}釣魚`;
  if (mate) return `在${where}和${mate}在一起`;
  if (act === 'chair') return `坐在${where}的椅子上休息`;
  if (act === 'ground') return `坐在${where}的地上休息`;
  return `在${where}`;
};
