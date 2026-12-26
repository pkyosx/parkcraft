import type {Overview} from "./feed";
import {fishingSeats} from "./fishing.ts";
import type {Cell, Island} from "./map";
import {trueText} from "./states.ts";
import type {Thing} from "./states";

const SIDES = ["北", "東", "南", "西"];

/** What an AI reads about a place when it looks around, in the same words as the server's describe(). Left out are islands that nobody can go to, and what depends on who is there: free seats, the match, what people say and carry. */
export function wordsAt(island: Pick<Island, "id" | "cells">, cell: Cell, {sky, fishing, islands}: Pick<Overview, "sky" | "fishing"> & {islands: Pick<Overview["islands"][number], "id" | "name" | "closed">[]}, changed: Thing[] = []): string[] {
  const things = [...cell.things, ...fishing && fishingSeats(island.id, cell.id).length ? ["釣竿"] : []];
  const ways = SIDES.flatMap((side) => { const to = island.cells.find(({id}) => id === cell.exits[side]); return to ? [`${side}邊通往${to.name}`] : []; });
  const others = islands.filter(({id, closed}) => id !== island.id && !closed).map(({name}) => name);
  return [trueText(cell.text[sky], changed, island.id, cell.id), things.length && `這裡有${things.join("、")}。`, ways.length && `${ways.join("，")}。`, cell.id === "pier" && others.length && `從這裡搭船可以到${others.join("、")}。`].filter((line) => typeof line === "string");
}

/** Whether the words above are all that an AI reads in this cell. */
export const sourceOf = (cell: string, changed: Thing[] = []) => changed.some((thing) => thing.cell === cell) ? "AI 走到這裡，還會讀到別的線索。" : "AI 走到這裡，讀到的也是這些字。";
