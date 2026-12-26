import {TIE, sides} from "./tally.ts";
import type {Player} from "./feed";

export type Result = {match: string; table: number; ended_at: string; game: {kind: string}; players: Pick<Player, "name" | "score" | "winner">[]};

/** The match before the next one, on the same table if it is still listed. `now` is the time of the picture, not of the server: a result can be on the list before the last move has been played here. That move takes a moment, too. */
export function lastBefore(next: {table: number; game: {kind: string}}, recent: Result[], now: number, hold: number): Result | undefined {
  const same = recent.filter(({game}) => game.kind === next.game.kind);
  const last = same.find(({table}) => table === next.table) ?? same[0];
  return last && Date.parse(last.ended_at) + hold / 2 <= now ? last : undefined;
}

/** What it came to, in one line. */
export function resultLine({game: {kind}, players: all}: Result): string {
  const players = sides(all, kind);
  const winners = players.filter(({winner}) => winner);
  const names = (list: typeof players) => list.map(({name}) => name).join("、");
  if (!winners.length) return `上一場：${kind === "reversi" && players.length === 2 ? `${players[0].name} 和 ${players[1].name} ${players[0].score}：${players[1].score} 平手` : `${names(players)} 平手`}`;
  const [{score}] = winners;
  const together = winners.length > 1;
  if (kind === "reversi" && players.length === 2 && !together) {
    const other = players.find(({winner}) => !winner)!;
    return `上一場：${winners[0].name} ${score}：${other.score} 勝 ${other.name}`;
  }
  if (kind === "hearts") {
    const tied = players.some((player) => !player.winner && player.score === score);
    return `上一場：${names(winners)} ${score} 分${together ? "並列第一" : "獲勝"}（${tied ? TIE.hearts : "分數最少的贏"}）`;
  }
  if (kind === "ninetynine" && !together) return `上一場：${names(winners)} 撐到最後，獲勝`;
  return `上一場：${names(winners)} ${together ? "並列第一" : "獲勝"}`;
}
