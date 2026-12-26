type Table = {table: number; show: string};
/** `here` is for a page inside another one, about this table alone: no other match may take its place. */
export type Wanted = {number: number; here: boolean};

export function choose<T extends Table>(tables: T[], {number, here}: Wanted, playing: (table: T) => boolean): T | undefined {
  return tables.find(({table}) => table === number) ?? (here ? undefined : tables.find(playing) ?? tables[0]);
}

export const mayFollow = (over: Table, next: Table | undefined, {here}: Wanted): next is Table => Boolean(next) && (!here || next!.table === over.table);
