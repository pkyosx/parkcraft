export type Place = {island?: string; zone?: number; cell?: string; /** The AI that is followed. */ who?: string};
/** Where the page opens. */
export const FIRST = "gate";
const ALL = "all";

/** ?island=<island>&cell=<cell>&zone=<zone>; without an island it is the first one, and ?island=all is the whole park. ?who=<id> follows an AI wherever it is. Shared addresses may still say /island/<island>/<cell>, and links from other pages #island=<island>&cell=<cell>, see frontOf. */
export function placeOf({pathname, search, hash = ""}: {pathname: string; search: string; hash?: string}): Place {
  const query = new URLSearchParams(search), linked = new URLSearchParams(hash.slice(1)), [, first, ...rest] = pathname.split("/");
  const [island, cell] = first === "island" ? [rest[0] || ALL, rest[1]] : query.get("island") || !linked.get("island") ? [query.get("island") || FIRST, query.get("cell")] : [linked.get("island")!, linked.get("cell")];
  const who = query.get("who"), followed = who ? {who} : {};
  if (island === ALL) return followed;
  const zone = Number(query.get("zone"));
  return {island, ...followed, ...(zone >= 1 && Number.isInteger(zone) && {zone}), ...(cell && {cell})};
}

/** Whatever else the address asks for is kept. */
export function addressOf({island, zone, cell, who}: Place, search = ""): string {
  const query = new URLSearchParams(search);
  for (const name of ["island", "cell", "zone", "who"]) query.delete(name);
  query.set("island", island ?? ALL);
  if (island && cell) query.set("cell", cell);
  if (island && zone) query.set("zone", String(zone));
  if (who) query.set("who", who);
  return `/?${query}`;
}

/** A link to a place on the front page, whichever that is: the server never sees what follows the #, so it does not choose the map because of it. */
export const frontOf = ({island, cell}: Place) => island ? `/#${new URLSearchParams({island, ...(cell && {cell})})}` : "/";
