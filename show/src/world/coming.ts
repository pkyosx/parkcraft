export type Coming = {show: string; table: number; starts_at: string; game: {kind: string; title: string}; players: {id: string; name: string}[]};

/** The matches that have not begun, the next one first. */
export const ahead = ({now, schedule}: {now: string; schedule?: Coming[] | null}) => (schedule ?? []).filter(({starts_at: start}) => Date.parse(start) > Date.parse(now)).sort((a, b) => Date.parse(a.starts_at) - Date.parse(b.starts_at));
export const against = ({players}: Pick<Coming, "players">) => players.map(({name}) => name).join(players.length > 2 ? "、" : " 對 ");
