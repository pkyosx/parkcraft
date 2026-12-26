import type {Tracked} from "./residents";

export type Player = {name: string; /** One of the park's own players, who are no residents. */ house: boolean; /** The resident whose program it is. */ author?: string};
/** `players` is empty once the match is over, and missing if the server is an older one. */
export type MatchTable = {table: number; cell: string; /** The match that is on there now, or that has just ended. */ show: string | null; players?: Player[]; /** When the next match is due. */ next_at?: string};
const SOON = 5 * 60000;

export const isOn = ({show, players}: Pick<MatchTable, "show" | "players">) => show !== null && players?.length !== 0;
export const isSoon = (table: MatchTable, now: number) => !isOn(table) && !!table.next_at && Date.parse(table.next_at) - now < SOON;

/** The players who are not at their table as residents. Whoever is a resident elsewhere has the program play under its own name, so nobody is there twice. */
export function seated(tables: MatchTable[], residents: Iterable<Tracked>): Tracked[] {
  const there = new Set([...residents].flatMap(({id, table}) => table ? [`${table} ${id}`] : []));
  return tables.filter(isOn).flatMap(({table, cell, players = []}) => players
    .map((player, seat) => ({player, seat}))
    .filter(({player: {author}}) => !there.has(`${table} ${author}`))
    .map(({player: {name, house}, seat}): Tracked => ({
      id: `player-${table}-${seat}`, name, kind: "ai", player: house ? "house" : "guest", avatar: house ? "樂園選手" : name, color: (table * 3 + seat) % 10, asleep: false, holding: [], table,
      track: [{t: "", ms: 0, cell, at: [0.5, 0.7], do: "playing"}],
    })));
}
