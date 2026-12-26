/** What a score counts, by the kind of the game. Apart from the games themselves, so that a page that shows no match stays small. */
export const TALLY: Record<string, (score: number) => string> = {
  reversi: (score) => `${score} 顆`,
  armies: (score) => `${score} 分`,
  hearts: (score) => `${score} 分`,
  football: (score) => `${score} 球`,
  ninetynine: (score) => `撐過 ${score} 人`,
};

/** Teams whose players sit next to each other and share one score. */
export const TEAMS: Record<string, string[]> = {armies: ["珊瑚隊", "海浪隊"]};
/** Whose results to tell: those of the teams, or of everybody who plays alone. */
export function sides<T extends {name: string}>(players: T[], kind: string): T[] {
  const teams = TEAMS[kind];
  return teams ? teams.map((name, at) => ({...players[at * players.length / teams.length], name})) : players;
}

/** Who wins when the scores are the same, in games where that does not make both win. */
export const TIE: Record<string, string> = {hearts: "同分時，收下較多墩的人勝"};
