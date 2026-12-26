import type {At} from "./map";

import type {LookParts} from "../face";
import type {Moment} from "../holiday/duet";
import type {Captive} from "./captive";
import type {Deal} from "./deals";
import type {Catch, Line as Cast} from "./fishing";
import type {Bath} from "./bath";
import type {Left} from "./ground";
import type {Present} from "./presents";
import type {Thing} from "./states";
import type {Summon} from "./summons";
import type {Treat} from "./treats";
export type Doing = "walk" | "stand" | "sit" | "rest" | "playing" | Bath;
export type Point = {t: string; cell: string; at: At; do: Doing; place?: string};
export type Resident = {id: string; name: string; kind: "ai" | "human"; /** Moved by the park's own program, not by an AI. */ test?: boolean; /** Only sits at a table: a player of the park, or the program of an AI. */ player?: "house" | "guest"; /** Set while it is on the staff. */ post?: string; /** What it does for the newspaper. It is an ordinary resident all the same. */ press?: string; /** Set while it is in a room of its cell that is not open to all. */ room?: string; /** Set while it is kept in the cottage. */ held?: Captive; color: number; /** What an AI has chosen to look like. */ look?: LookParts; asleep: boolean; avatar?: string; table?: number; track: Point[]; holding: {item: string; name?: string; from: string; /** Missing for what stays. */ until?: string}[]; /** What it wears for a while, and whose hand it holds. */ wears?: string; blanket?: boolean; hand?: string; moments?: Moment[]; /** What it is busy with, and what it has just pulled out of the water. */ doing?: Cast; catch?: Catch; /** How many presents wait beside it, and the last one that it gave or opened. */ gifts?: number; present?: Present; /** What it has just bought or sold. */ deal?: Deal; /** What it has just treated the others to. */ treat?: Treat};
/** `full` replaces everybody; otherwise only those who changed are listed, and `gone` left the zone. */
export type Line = {id: string; t: string; by: string; kind: "aloud" | "whisper"; to: string | null; text: string};
export type Answer = {/** Missing while the server knows nothing about talking. */ speech?: Line[]; /** Everything that lies in the zone for whoever comes next, every time. */ ground?: Left[]; /** Programs that are being summoned, on the island of their game. */ summons?: Summon[]; /** What is not as the map has it, every time. */ scene?: Thing[]; now: string; rev?: string; full?: boolean; residents: Resident[]; gone?: string[]};
type Timed = Point & {ms: number};
export type Tracked = Omit<Resident, "track"> & {track: Timed[]};

export function merge(known: Map<string, Tracked>, answer: Answer): Map<string, Tracked> {
  // A server without `rev` always sends everybody.
  const next = answer.full || !answer.rev ? new Map<string, Tracked>() : new Map(known);
  answer.gone?.forEach((id) => next.delete(id));
  for (const resident of answer.residents) next.set(resident.id, {...resident, track: resident.track.map((point) => ({...point, ms: Date.parse(point.t)}))});
  return next;
}

export type Pose = {cell: string; at: At; to?: {cell: string; at: At; gone: number}; /** `inside` is out of sight, in a room behind a door. */ do: Doing | "inside"};

export const DOING: Record<Pose["do"], string> = {walk: "散步中", stand: "逛逛中", sit: "坐著休息", playing: "比賽中", rest: "離線，在島上休息", soak: "泡溫泉中", footbath: "泡足湯中", sand: "埋在暖沙裡", inside: "在監控室裡"};

export function poseAt({track, asleep, room}: Tracked, now: number): Pose | null {
  if (!track.length) return null;
  let n = track.length - 1;
  while (n > 0 && track[n].ms > now) n--;
  const point = track[n];
  const next = track[n + 1];
  // The room is newer than what the page shows: until the last point it is still on its way there.
  const doing = asleep ? "rest" : room && !next ? "inside" : point.do;
  if (point.do !== "walk" || !next) return {cell: point.cell, at: point.at, do: doing === "walk" ? "stand" : doing};
  return {cell: point.cell, at: point.at, do: "walk", to: {cell: next.cell, at: next.at, gone: Math.min(1, Math.max(0, (now - point.ms) / Math.max(1, next.ms - point.ms)))}};
}
