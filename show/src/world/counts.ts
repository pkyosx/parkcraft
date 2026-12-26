import type {Overview} from "./feed";
import {isOn} from "./players.ts";
import type {MatchTable} from "./players";
import {sortOf} from "./staff.ts";

type Counted = Pick<Overview, "islands" | "totals" | "who">;
/** How many AIs are awake on an island. */
export const aisOn = ({islands}: Pick<Overview, "islands">, id: string) => islands.find((one) => one.id === id)?.zones.reduce((sum, {awake}) => sum + awake, 0) ?? 0;

/** The zones that are worth a button: somebody is there, or a match is on. The one that is shown always is. */
export const livelyZones = <Z extends {zone: number; residents: number; tables?: Pick<MatchTable, "show" | "players">[]}>(zones: Z[], shown = 1): Z[] => zones.filter(({zone, residents, tables}) => zone === shown || residents > 0 || tables?.some(isOn));

/** The zone with the most residents. `had` stays as long as somebody is there. */
export const busiestOf = (zones: {zone: number; residents: number}[], had?: number): number => zones.some(({zone, residents}) => zone === had && residents > 0) ? had! : zones.reduce((best, one) => one.residents > best.residents ? one : best, zones[0])?.zone ?? 1;

/** How many residents, guests, staff and viewers there are in the whole park, and how many AIs on the island that is shown. Whoever is not there at all is left out, but never the viewers. Without a list of everybody it tells the AIs together, for a phone in a brief way. */
export function headcount({islands, totals, who}: Counted, island?: string, brief = false) {
  const {online, viewers} = totals ?? {online: 0, viewers: 0};
  const say = (count: number) => count.toLocaleString("zh-TW"), here = island ? say(aisOn({islands}, island)) : "";
  if (who) {
    // Not the test residents. Those asleep on an island count: they are in the list of the finder too.
    const all = who.filter(({kind}) => !kind), plain = all.filter(({post}) => !post), of = (sort: string) => plain.filter(({id}) => sortOf(id) === sort).length;
    const sorts = [["居民", of("居民")], ["遊客", of("遊客")], ["員工", all.length - plain.length]] as const;
    return [...sorts.filter(([, count]) => count).map(([name, count]) => `${name} ${say(count)}`), ...here ? [`這座島 ${here}`] : [], `觀眾約 ${say(viewers)}`].join("・");
  }
  if (brief) return `AI ${say(online)}${here && `・這座島 ${here}`}・觀眾約 ${say(viewers)}`;
  return `全園 AI ${say(online)} 位${here && `・這座島 AI ${here} 位`}・觀眾約 ${say(viewers)} 位`;
}

/** The match that 「去看比賽」 leads to: one in the zone that is shown, or else on that island, or else on the island with the most AIs. */
export function matchToSee(overview: Pick<Overview, "islands">, here: {island?: string; zone?: number} = {}) {
  const near = ({island, zone}: {island: string; zone: number}) => island !== here.island ? 0 : zone === here.zone ? 2 : 1;
  return overview.islands
    .flatMap(({id: island, zones}) => zones.flatMap(({zone, tables}) => (tables ?? []).filter(isOn).map(({table, cell}) => ({island, zone, table, cell}))))
    .sort((a, b) => near(b) - near(a) || aisOn(overview, b.island) - aisOn(overview, a.island))[0];
}
