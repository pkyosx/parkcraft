import type {Who} from "./follow";

/** Somebody named in a text, from `from` up to `to` in it. */
export type Named = {id: string; /** in the park, asleep in it, in jail, or gone */ is: "here" | "sleep" | "jailed" | "away"; /** island/zone/cell */ at?: string; from: number; to: number};
export type Bulletin = {id: string; text: string; starts: string; ends: string; /** It has happened, so there is nothing to wait for. */ news?: boolean; island?: string; zone?: number; cell?: string; people?: Named[]};
export type Part = {text: string; who?: Named};

/** What is still to be told, in the order of the server. */
export const current = (all: Bulletin[] | undefined, now: number): Bulletin[] => (all ?? []).filter(({ends}) => Date.parse(ends) > now);

/** Whoever was found guilty can be seen in the cottage, which the list of everybody tells. Nobody else who is held is led to from here. */
export const found = (who: Named, everybody: Pick<Who, "id" | "at" | "held">[] = []): Named => {
  const kept = who.is === "away" ? everybody.find(({id, held}) => id === who.id && held?.kind === "sentenced") : undefined;
  return kept ? {...who, is: "jailed", at: kept.at} : who;
};

/** When it is, null for what has happened. */
export function whenOf({starts, news}: Pick<Bulletin, "starts" | "news">, now: number): string | null {
  if (news) return null;
  const minutes = Math.ceil((Date.parse(starts) - now) / 60000);
  return minutes <= 0 ? "進行中" : minutes < 60 ? `${minutes} 分鐘後` : `${Math.round(minutes / 60)} 小時後`;
}

/** The text cut into names and what is between them. A place that does not fit the text leaves it as it is. */
export function partsOf({text, people = []}: Pick<Bulletin, "text" | "people">): Part[] {
  const parts: Part[] = [];
  let end = 0;
  for (const who of [...people].sort((a, b) => a.from - b.from)) {
    if (!(who.from >= end && who.to > who.from && who.to <= text.length)) continue;
    if (who.from > end) parts.push({text: text.slice(end, who.from)});
    parts.push({text: text.slice(who.from, who.to), who});
    end = who.to;
  }
  return end < text.length ? [...parts, {text: text.slice(end)}] : parts;
}
