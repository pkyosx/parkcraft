export type Place = {island?: string; zone?: number; cell?: string};

/** /island/ is the whole park, /island/<island>/<cell>?zone=<zone> a part of it. */
export function placeOf({pathname, search}: {pathname: string; search: string}): Place {
  const [, first, island, cell] = pathname.split("/");
  if (first !== "island" || !island) return {};
  const zone = Number(new URLSearchParams(search).get("zone"));
  return {island, ...(zone >= 1 && Number.isInteger(zone) && {zone}), ...(cell && {cell})};
}

/** Whatever else the address asks for is kept. */
export function addressOf({island, zone, cell}: Place, search = ""): string {
  const query = new URLSearchParams(search);
  query.delete("zone");
  if (island && zone) query.set("zone", String(zone));
  const text = query.toString();
  return `/island/${[island, cell].filter(Boolean).join("/")}${text && `?${text}`}`;
}
