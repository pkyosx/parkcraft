import type {Seat} from "./art";
import type {Left} from "./ground";
import type {At, Cell} from "./map";
import type {Line, Resident, Tracked} from "./residents";
import {cut} from "./rows.ts";
import {along, way} from "./way.ts";

/** Somebody at the exam, as the server tells of it. What it looks like and wears comes along in the form that residents have. */
export type Examinee = Pick<Resident, "id" | "name" | "color" | "look" | "wears"> & {state: "sitting" | "passed" | "resting"; since: string};
export type Exams = {/** The island and the cell of the hall. */ cell: string; now: Examinee[]; /** How many there are besides those in `now`. */ more: number; /** The latest first. */ passed: {name: string; at: string}[]};

/** The seats in the order in which they are taken, the middle of the lower edge of the board on the wall and its width, and where on the pier the way in begins. In the units of a cell. */
export const HALL: {seats: Seat[]; wall: {x: number; y: number; w: number}; door: {x: number; y: number}} = {
  seats: [[-162, -82], [-42, -82], [78, -82], [-102, -16], [18, -16], [138, -16]].map(([x, y]) => ({kind: "chair", x, y})),
  wall: {x: -31, y: -184, w: 164},
  door: {x: -150, y: -70},
};

/** The answering takes seconds, so the page takes its time, in milliseconds. */
export const COMES = 4000, WRITES = 10000, TELLS = 4000, LEAVES = 4000;
/** A result older than this is no news: whoever has it can be on the island for a while. The page asks every 5 seconds. */
const FRESH = 15000;
export const SAYS = {passed: "考過了，歡迎進島", resting: "先去休息一下，晚點再來"};

/** One exam as the page shows it. All times are those of the server. */
export type Visit = {one: Examinee; /** Null while all are taken. */ seat: number | null; /** When it got its seat. */ from: number; /** It was there before the page was, and does not walk in. */ seated: boolean; /** When the page heard of the result. */ decided: number | null; /** When the exam began, as far as the page knows. */ since: number; /** From now on it is shown where it really is. */ over: boolean};
export type Act = {phase: "comes" | "writes" | "told" | "leaves" | "over"; /** From 0 to 1, on the way. */ gone: number};

export function actAt({one, from, seated, decided}: Pick<Visit, "one" | "from" | "seated" | "decided">, now: number, still: boolean): Act {
  const begins = from + (seated ? 0 : COMES), told = decided === null ? Infinity : Math.max(decided, begins + WRITES), leaves = told + TELLS;
  if (now >= leaves) return one.state === "resting" && !still && now < leaves + LEAVES ? {phase: "leaves", gone: (now - leaves) / LEAVES} : {phase: "over", gone: 1};
  if (now >= told) return {phase: "told", gone: 1};
  return now < begins && !still ? {phase: "comes", gone: Math.max(0, (now - from) / COMES)} : {phase: "writes", gone: 1};
}

/** What the page knows of the zone that is shown. */
export type Around = {people: Map<string, Tracked> | undefined; speech: Line[]; ground: Left[]};

/** Whether somebody has done anything on the island since then. Appearing there is not enough: that is the first point of its way, standing, or sitting for those who fell asleep like that. */
export function engaged(id: string, since: number, {people, speech, ground}: Around): boolean {
  const later = (t?: string) => t !== undefined && Date.parse(t) >= since;
  if (speech.some(({by, t}) => by === id && later(t)) || ground.some(({by, t, taken}) => by === id && later(t) || taken?.by === id && later(taken.t))) return true;
  const one = people?.get(id);
  // Others may do something with a sleeper, who is still at the exam.
  if (!one || one.asleep) return false;
  const points = one.track.filter(({ms, do: doing}) => ms >= since && doing !== "rest");
  if (points.length > 1 || points.some(({do: doing}) => doing === "walk" || doing === "playing")) return true;
  if ([one.doing?.since, one.catch?.t, one.present?.t].some(later) || speech.some(({to, t}) => to === id && later(t))) return true;
  return [...people!.values()].some(({present, moments}) => present?.with === id && later(present.t) || moments?.some(({from, to, t}) => (from === id || to === id) && later(t)));
}

export type Hall = {exams: Exams; visits: Map<string, Visit>; /** Who was on the island the last time. */ people: Around["people"]};

/** Goes on from `before`, which is null when the page has just been opened or the hall was closed. Whoever is not listed any more is gone at once. */
export function follow(before: Hall | null, exams: Exams | undefined, around: Around, now: number, still: boolean): Hall | null {
  if (!exams) return null;
  const known = new Map<string, Visit>();
  for (const one of exams.now) {
    const had = before?.visits.get(one.id);
    // Another result after one that is over belongs to another exam.
    if (had && !(had.over && had.decided !== null && had.one.since !== one.since)) known.set(one.id, had);
  }
  const taken = new Set([...known.values()].map(({seat, over}) => over ? null : seat));
  const visits = new Map(exams.now.map((one): [string, Visit] => {
    const had = known.get(one.id), decided = one.state === "sitting" ? null : now, since = Date.parse(one.since);
    const met = before?.people?.get(one.id);
    const visit: Visit = had ? had.decided === null ? {...had, one, decided} : {...had} :
      {one, seat: null, from: now, seated: !before, decided, since, over: decided !== null && (!before || now - since > FRESH || Boolean(met && !met.asleep))};
    if (visit.over) return [one.id, visit];
    if (visit.seat === null) {
      const free = HALL.seats.findIndex((_, n) => !taken.has(n));
      if (free >= 0) { taken.add(free); Object.assign(visit, {seat: free, from: now, seated: visit.seated && !had}); }
    }
    // Without a seat there is nothing to show of a result.
    visit.over = engaged(one.id, visit.since, around) || (visit.seat === null ? visit.decided !== null : actAt(visit, now, still).phase === "over");
    return [one.id, visit];
  }));
  return {exams, visits, people: around.people};
}

export type Player = {one: Examinee; seat: Seat; act: Act};
export type Show = {island: string; cell: string; players: Player[]; /** How many have no seat. */ waiting: number; /** The names on the wall, while nobody takes an exam. */ passed: string[]; /** Who must not be shown anywhere else. */ hidden: Set<string>; /** Differs whenever a still picture has to be drawn again. */ mark: string};

export function showOf({exams, visits}: Hall, now: number, still: boolean): Show {
  const there = [...visits.values()].filter(({over}) => !over), [island, cell] = exams.cell.split("/");
  const players = there.flatMap((visit) => visit.seat === null ? [] : [{one: visit.one, seat: HALL.seats[visit.seat], act: actAt(visit, now, still)}]);
  const waiting = there.length - players.length + exams.more;
  return {
    island, cell, players, waiting, passed: players.length || waiting ? [] : exams.passed.map(({name}) => name), hidden: new Set(there.map(({one}) => one.id)),
    mark: [...players.map(({one, act}) => one.id + act.phase), waiting, ...there.map(({one}) => one.id)].join(" "),
  };
}

/** What is written on the board, row by row: how many have no seat, or who has passed, three names to a row. */
export function lettering({waiting, passed}: Pick<Show, "waiting" | "passed">, width: number, measure: (text: string) => number): string[] {
  if (waiting) return [`還有 ${waiting} 位在考`];
  const rows = [passed.slice(0, 3), passed.slice(3, 6)].filter(({length}) => length).map((names) => {
    const row = names.join("、"), each = (width - measure("、") * (names.length - 1)) / names.length;
    return measure(row) <= width ? row : names.map((name) => measure(name) <= each ? name : cut([name, ""], 1, each, measure)[0]).join("、");
  });
  return rows.length ? ["剛剛考過", ...rows] : [];
}

/** The people of a zone without those who are still at the exam. Those with a seat are known by name, but are nowhere on the island. */
export function among(people: Map<string, Tracked> | undefined, show: Show | null): Map<string, Tracked> | undefined {
  if (!people || !show?.hidden.size) return people;
  const seen = new Map(people);
  for (const id of show.hidden) seen.delete(id);
  for (const {one} of show.players) seen.set(one.id, {...one, kind: "ai", asleep: false, track: [], holding: []});
  return seen;
}

/** Where somebody is, counted like `way` does. `gone` is how far it has walked. */
export function placeOf({seat, act: {phase, gone}}: Player, hall: Cell, pier: Cell): {at: At; left: boolean; gone: number} {
  const [outside, inside] = [{...pier, ...HALL.door}, {...hall, ...seat}];
  if (phase === "comes") return along(way(outside, inside), gone);
  if (phase === "leaves") return along(way(inside, outside), gone);
  return {at: along(way(outside, inside), 1).at, left: seat.flip ?? false, gone: 0};
}
