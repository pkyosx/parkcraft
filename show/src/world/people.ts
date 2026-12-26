import {fullLook} from "../face";
import type {LookParts} from "../face";
import type {LookData} from "../kit/person";

/** What somebody looks like, with a name for all of it by which its pictures are kept. */
export type Dressed = {key: string; look: LookData; /** The near hand holds something that is drawn apart. */ carries?: boolean};
const known = new WeakMap<LookParts, Map<string, Dressed>>();

/** `without` are parts that something else is drawn in place of, such as a hat that was sneaked on. */
export function dressed(parts: LookParts, without: ("hat" | "hand")[] = [], carries = false): Dressed {
  let all = known.get(parts);
  if (!all) known.set(parts, all = new Map());
  const which = `${without}/${carries}`;
  let found = all.get(which);
  if (!found) {
    const left: LookParts = {...parts};
    for (const part of without) left[part] = "none";
    all.set(which, found = {key: JSON.stringify(left) + (carries ? "/carries" : ""), look: fullLook(left), carries});
  }
  return found;
}
