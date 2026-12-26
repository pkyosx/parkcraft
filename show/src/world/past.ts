import {found} from "./bulletins.ts";
import type {Named} from "./bulletins";
import type {Who} from "./follow";

/** Something the park has told everybody before. */
export type Past = {id: string; kind: string; at: string; text: string; island?: string; zone?: number; cell?: string; people?: Named[]; match?: string};
export type Page = {news: Past[]; /** What to ask for what is older, empty at the end. */ next: string};

const LAST = "octopark-news";

/** Whether the newest one is another than the one that was seen last. */
export const unread = (newest: string | null, seen: string | null): boolean => newest !== null && newest !== seen;

export const seenLast = (): string | null => { try { return localStorage.getItem(LAST); } catch { return null; } };
export const see = (id: string) => { try { localStorage.setItem(LAST, id); } catch { /* It is only shown as new again. */ } };

/** The list does not tell where anybody is, but that of everybody in the park does. Who is held without a sentence is not led to. */
export function whereNow(who: Named, everybody: Pick<Who, "id" | "at" | "held" | "does">[] = []): Named {
  const one = everybody.find(({id}) => id === who.id);
  return one && !one.held ? {...who, is: one.does === "sleep" ? "sleep" : "here", at: one.at} : found({...who, is: "away", at: undefined}, everybody);
}

/** What is older goes below. Something that came in the meantime moves the pages, so nothing is listed twice. */
export const longer = (list: Past[], older: Past[]): Past[] => [...list, ...older.filter(({id}) => !list.some((one) => one.id === id))];

const day = (time: Date) => new Date(time.getFullYear(), time.getMonth(), time.getDate()).getTime();

/** The time, with the day unless it is today. */
export function told(at: string, now: number): string {
  const time = new Date(at), days = Math.round((day(new Date(now)) - day(time)) / 86400000);
  const clock = time.toLocaleTimeString("zh-TW", {hour: "2-digit", minute: "2-digit", hourCycle: "h23"});
  return days <= 0 ? clock : days === 1 ? `昨天 ${clock}` : `${time.getMonth() + 1}/${time.getDate()} ${clock}`;
}
