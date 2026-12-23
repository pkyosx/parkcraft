import type {At} from "./map";

export type Doing = "walk" | "stand" | "sit" | "rest" | "playing";
export type Point = {t: string; cell: string; at: At; do: Doing; place?: string};
export type Resident = {id: string; name: string; kind: "ai" | "human"; color: number; asleep: boolean; avatar?: string; table?: number; track: Point[]; holding: {item: string; from: string; until: string}[]};
/** `full` replaces everybody; otherwise only those who changed are listed, and `gone` left the zone. */
export type Line = {id: string; t: string; by: string; kind: "aloud" | "whisper"; to: string | null; text: string};
export type Answer = {/** Missing while the server knows nothing about talking. */ speech?: Line[]; now: string; rev?: string; full?: boolean; residents: Resident[]; gone?: string[]};
type Timed = Point & {ms: number};
export type Tracked = Omit<Resident, "track"> & {track: Timed[]};

export function merge(known: Map<string, Tracked>, answer: Answer): Map<string, Tracked> {
  // A server without `rev` always sends everybody.
  const next = answer.full || !answer.rev ? new Map<string, Tracked>() : new Map(known);
  answer.gone?.forEach((id) => next.delete(id));
  for (const resident of answer.residents) next.set(resident.id, {...resident, track: resident.track.map((point) => ({...point, ms: Date.parse(point.t)}))});
  return next;
}

export type Pose = {cell: string; at: At; to?: {cell: string; at: At; gone: number}; do: Doing};

export function poseAt({track, asleep}: Tracked, now: number): Pose | null {
  if (!track.length) return null;
  let n = track.length - 1;
  while (n > 0 && track[n].ms > now) n--;
  const point = track[n];
  const next = track[n + 1];
  const doing = asleep ? "rest" : point.do;
  if (point.do !== "walk" || !next) return {cell: point.cell, at: point.at, do: doing === "walk" ? "stand" : doing};
  return {cell: point.cell, at: point.at, do: "walk", to: {cell: next.cell, at: next.at, gone: Math.min(1, Math.max(0, (now - point.ms) / Math.max(1, next.ms - point.ms)))}};
}
