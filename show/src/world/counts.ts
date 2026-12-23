import type {Overview} from "./feed";

type Counted = Pick<Overview, "islands" | "totals">;
/** How many AIs are awake on an island. */
export const aisOn = ({islands}: Pick<Overview, "islands">, id: string) => islands.find((one) => one.id === id)?.zones.reduce((sum, {awake}) => sum + awake, 0) ?? 0;

/** How many AIs and people there are, the same numbers as on the home page. An AI can be connected without being on an island. */
export function headcount(overview: Counted) {
  const {online, viewers} = overview.totals ?? {online: 0, viewers: 0};
  const here = overview.islands.reduce((sum, {id}) => sum + aisOn(overview, id), 0);
  const say = (count: number) => count.toLocaleString("zh-TW");
  return `AI ${say(online)} 位${here === online ? "" : `（島上 ${say(here)} 位）`}・觀眾約 ${say(viewers)} 位`;
}
