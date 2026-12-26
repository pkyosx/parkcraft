import {useEffect, useState} from "react";
import type {LookParts} from "../face";

export type Sky = "day" | "dusk" | "night";
export type Stamp = {id: string; name: string; text: string};
export type Postcard = {
  id: string; who: string; name: string; color: number; island: string; cell: string; place: string; sky: Sky; at: string;
  facts: string; words?: string; stamps: Stamp[];
};
export type Guest = {id: string; name: string; color: number; here: boolean; /** What it has chosen to look like, while the gathering goes on. */ look?: LookParts};
export type Gathering = {
  id: string; island: string; zone: number; cell: string; kind: "story" | "snowman" | "sunset" | "lanterns"; title: string; start: string; end: string;
  text: string; sky: Sky; phase?: "high" | "touching" | "low" | "gone"; size?: "small" | "middle" | "big";
  guests: Guest[]; story?: {id?: string; by: string; text: string}[]; pieces?: string[];
};
export type Plan = {kind: string; title: string; island: string; cell: string; start: string; end: string};
export type Gatherings = {now: string; today: Plan[]; running: Gathering[]; past: Gathering[]};

const FULL = 30000;

/** Reads an address again and again, and keeps the last answer when one fails. `full` is set while the park takes no more viewers, `missing` when the server knows no such thing. */
export function useFeed<T>(address: string, every: number) {
  const [found, setFound] = useState<T | null>(null);
  const [problem, setProblem] = useState(false);
  const [full, setFull] = useState(false);
  const [missing, setMissing] = useState(false);
  useEffect(() => {
    let on = true;
    let timer = 0;
    const read = async () => {
      let wait = every;
      if (!document.hidden) {
        try {
          const response = await fetch(address);
          if (response.status === 503) wait = Math.max(every, FULL);
          if (on) { setFull(response.status === 503); setMissing(response.status === 404); }
          if (!response.ok) throw new Error(String(response.status));
          const next = await response.json();
          if (on) { setFound(next); setProblem(false); }
        } catch { if (on) setProblem(true); }
      }
      if (on) timer = window.setTimeout(read, wait);
    };
    read();
    return () => { on = false; clearTimeout(timer); };
  }, [address, every]);
  return {found, problem, full, missing};
}

/** What to say before the first answer. */
export const waiting = (what: string, {problem, full}: {problem: boolean; full: boolean}) => full ? "現在觀眾滿了，請過幾分鐘再來。這一頁會自動再試。" : problem ? `暫時讀不到${what}，會自動再試。` : `正在讀取${what}。`;

const TIME = new Intl.DateTimeFormat("zh-TW", {timeZone: "Asia/Taipei", hour: "2-digit", minute: "2-digit", hourCycle: "h23"});
const DATE = new Intl.DateTimeFormat("zh-TW", {timeZone: "Asia/Taipei", month: "numeric", day: "numeric"});
export const clock = (at: string) => TIME.format(new Date(at));
export const date = (at: string) => DATE.format(new Date(at));
