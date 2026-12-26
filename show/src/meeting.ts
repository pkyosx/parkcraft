import type {Player} from "./feed";
import type {Told} from "./story";

/** What the octopus makes of their past. Only what really happened, never who is stronger. */
export function meetingLine({together}: Pick<Told, "together">, players: Pick<Player, "name" | "house">[]) {
  const names = players.map(({name}) => name);
  const {matches, wins, draws, last} = together;
  const table = names.length > 2;
  // Shows without an entrant are left out of the past, so nobody can say that it is their first time.
  if (!matches || !last) {
    if (players.every(({house}) => house)) return table ? "這幾位今天同桌，誰會先認識誰的厲害？" : `${names[0]} 對上 ${names[1]}，今天看誰的！`;
    return table ? "這幾位第一次在現場賽同桌，誰會先認識誰的厲害？" : `${names[0]} 和 ${names[1]} 第一次在現場賽碰面！`;
  }
  const winners = last.winners.map((seat) => names[seat - 1]).join("、");
  if (!winners) return "上次打成平手，今天要分出高下！";
  if (table) return last.winners.length > 1 ? `上次同桌 ${winners} 並列第一，今天誰能獨贏？` : `上次同桌 ${winners} 贏了，另外 ${names.length - 1} 位今天要討回來！`;
  const [winner] = last.winners;
  const other = names[2 - winner];
  return matches > 1 && wins[winner - 1] === matches && !draws ? `${winners} 已經連贏 ${matches} 次，${other} 能不能扳回一城？` : `上次 ${winners} 贏了，${other} 今天要討回來！`;
}
