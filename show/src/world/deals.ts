import type {Tracked} from "./residents";
import {nameOf} from "./things.ts";

/** What somebody has just bought from or sold to the octopus, as the server tells of it. */
export type Deal = {do: "buy" | "sell"; item: string; coins: number; t: string};
/** How long it can be seen: longer than the page takes to ask again. */
export const SHOWN = 6;

/** The deal that is seen at that moment, which is a little in the past. */
export function dealAt({deal, asleep}: Pick<Tracked, "deal" | "asleep">, now: number): {at: number; deal: Deal} | null {
  if (!deal || asleep) return null;
  const at = (now - Date.parse(deal.t)) / 1000;
  return at >= 0 && at < SHOWN ? {at, deal} : null;
}

export function dealWords(name: string, {do: does, item, coins}: Deal): string {
  const thing = nameOf(item) ?? "一樣東西";
  return does === "buy" ? `${name}買了${thing} -${coins} 貝殼幣` : `${name}賣掉${thing} +${coins} 貝殼幣`;
}
