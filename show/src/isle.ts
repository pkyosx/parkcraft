import {useEffect, useRef, useState} from "react";
import {AI_STRIDE} from "./kit/walker";
import {clamp01, lerp} from "./kit/util";
import type {LookParts} from "./face";
import type {Station} from "./feed";

export type At = [number, number];
/** A spot is a cell plus where in it, 0 to 1 across and down; how large a cell looks is up to this page. */
type Spot = {cell: string; at: At};
export type Cell = {id: string; name: string; about: string; col: number; row: number; ground: string};
export type Place = Spot & {id: string; kind: string; name: string; table?: number | null; seats?: At[]; needs?: number};
type Doing = "walk" | "stand" | "sit" | "watch" | "queue" | "play" | "rest";
/** From `t` on the resident does this; a walk leads straight to the next point. */
type Point = Spot & {t: string; do: Doing; place?: string};
export type Resident = {
  id: string; name: string; kind: "ai" | "human"; color: number; model: string; effort: string; track: Point[];
  look?: LookParts; about?: string;
  record: {game: string; name: string; version: number; matches: number; wins: number; draws: number; losses: number}[];
  holding: {item: string; from: string; until: string}[];
};
export type Line = {id: string; t: string; by: string; kind: "aloud" | "whisper"; to: string | null; text: string};
export type Island = {island: {id: string; name: string; cols: number; rows: number; cells: Cell[]; places: Place[]}; residents: Resident[]; speech: Line[]};

export const WALKER = 0.5;
export const CELL = {w: 425, h: 235, x: 150, y: 330};
export type Body = {resident: Resident; x: number; y: number; do: Doing; cell: string; place?: string; /** Walking cycles so far. */ step: number; left: boolean; holding?: string};

export function project(cells: Cell[], {cell, at}: Spot): At {
  const {col, row} = cells.find(({id}) => id === cell) ?? cells[0];
  return [CELL.x + (col + at[0]) * CELL.w, CELL.y + (row + at[1]) * CELL.h];
}

export function bodyAt(resident: Resident, cells: Cell[], now: number, still: boolean): Body {
  const {track} = resident;
  let at = 0;
  while (at + 1 < track.length && Date.parse(track[at + 1].t) <= now) at++;
  const point = track[at];
  let [x, y] = project(cells, point);
  let step = 0;
  let left = false;
  const next = track[at + 1];
  if (point.do === "walk" && next && !still) {
    const [x1, y1] = project(cells, next);
    const from = Date.parse(point.t);
    const gone = clamp01((now - from) / Math.max(1, Date.parse(next.t) - from));
    left = x1 < x || x1 === x && at > 0 && project(cells, track[at - 1])[0] > x;
    let before = 0;
    for (let k = at; k > 0 && track[k - 1].do === "walk"; k--) {
      const [a, b] = [project(cells, track[k - 1]), project(cells, track[k])];
      before += Math.hypot(b[0] - a[0], b[1] - a[1]);
    }
    step = (before + Math.hypot(x1 - x, y1 - y) * gone) / (AI_STRIDE * WALKER);
    [x, y] = [lerp(x, x1, gone), lerp(y, y1, gone)];
  }
  const held = resident.holding.find(({from, until}) => Date.parse(from) <= now && now < Date.parse(until));
  return {resident, x, y, do: point.do === "walk" && still ? "stand" : point.do, cell: point.cell, place: point.place, step, left, holding: held?.item};
}

const readingTime = (text: string) => Math.min(9000, 3500 + 130 * [...text].length);
export const spoken = (lines: Line[], now: number) => lines.filter((line) => Date.parse(line.t) <= now);
export const speaking = (lines: Line[], now: number) => spoken(lines, now).filter((line) => now < Date.parse(line.t) + readingTime(line.text));

export function useIsland(kind: string, station: Station) {
  const [island, setIsland] = useState<Island | null>(null);
  const [problem, setProblem] = useState(false);
  const running = useRef(false);
  useEffect(() => {
    running.current = true;
    let timer = 0;
    const read = async () => {
      if (!document.hidden) {
        try {
          const response = await fetch(`/api/islands/${kind}`);
          if (!response.ok) throw new Error(String(response.status));
          const found = await response.json();
          if (running.current) { setIsland(found); setProblem(false); }
        } catch { if (running.current) setProblem(true); }
      }
      if (running.current) timer = window.setTimeout(read, station.wait);
    };
    read();
    return () => { running.current = false; clearTimeout(timer); };
  }, [kind, station]);
  return {island, problem};
}
