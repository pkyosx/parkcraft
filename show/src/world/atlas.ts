import type {Overview} from "./feed";
import type {Island} from "./map";

/** All islands in one answer. Of a closed one only the outline is told. */
export type Atlas = {version: number; islands: Known[]};
export type Known = Island & {outline?: boolean};

/** Every island, from the atlas as far as that is there and of the same version. The others are asked for one by one. */
export async function islandsOf({map, islands}: Pick<Overview, "map" | "islands">, atlas: Atlas | null, had: Known[], ask: (id: string) => Promise<Island>): Promise<Known[]> {
  const known = [...atlas?.version === map ? atlas.islands : [], ...had];
  return Promise.all(islands.map(({id, closed}) => known.find((one) => one.id === id && (closed || !one.outline)) ?? ask(id)));
}
