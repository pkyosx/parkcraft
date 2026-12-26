import {useEffect, useState} from "react";
import {Outage, inTime} from "../outage.ts";
import {aheadOf} from "./hearings.ts";
import type {Hearing, Hearings} from "./hearings.ts";

export type Answer = {hearings: Hearing[]; decided: Hearing[]; ahead: number; /** When it came, by `clock`. */ at: number};
export type Found = {answer: Answer | null; problem: "full" | "failed" | null};
export type Every = (answer: Answer | null) => number;

/** The server lets nobody new watch while the park is full. */
const FULL = 30;
/** After this many seconds without a new answer a result may have been taken back, so the old one is not shown any more. */
const STALE = 40;
export const clock = () => performance.now() / 1000;
export const serverNow = ({ahead}: Answer) => clock() + ahead;
export const fresh = ({answer}: Found) => answer && clock() - answer.at < STALE ? answer : null;

/** Reads the hearings while the page can be seen, and at once when it can be seen again. */
export function watch(told: (found: Found) => void, every: Every) {
  const outage = new Outage();
  let answer: Answer | null = null, timer = 0, turn = 0;
  const read = async () => {
    clearTimeout(timer);
    const own = ++turn;
    if (document.hidden) return;
    let problem: Found["problem"] = null;
    try {
      const response = await fetch("/api/court/hearings", {signal: inTime(), cache: "no-store"});
      if (!response.ok) throw new Error(String(response.status));
      const {now, hearings, decided}: Hearings = await response.json();
      if (own !== turn) return;
      const at = clock();
      answer = {hearings: hearings ?? [], decided: decided ?? [], ahead: aheadOf(answer?.ahead ?? null, now, at), at};
      outage.answered();
    } catch (error) {
      if (own !== turn) return;
      problem = (error as Error).message === "503" ? "full" : "failed";
      outage.failed(error);
    }
    told({answer, problem});
    timer = setTimeout(read, (problem === "full" ? FULL : outage.wait(every(answer) * 1000) / 1000) * 1000) as unknown as number;
  };
  document.addEventListener("visibilitychange", read);
  void read();
  return () => { turn++; clearTimeout(timer); document.removeEventListener("visibilitychange", read); };
}

export function useHearings(every: Every, on = true): Found {
  const [found, setFound] = useState<Found>({answer: null, problem: null});
  useEffect(() => on ? watch(setFound, every) : undefined, [every, on]);
  return found;
}
