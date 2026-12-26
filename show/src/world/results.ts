import {TALLY, TIE} from "../tally.ts";

type Player = {id: string; name: string; score?: number; winner?: boolean};
export type Result = {match: string; ended_at: string; game: {kind: string; title: string}; players: Player[]};
export type Live = {now: string; delay_ms: number; recent?: Result[]};

/** A result stays out of sight until everybody has watched the last move. */
export const settled = ({now, delay_ms: delay, recent = []}: Live) => recent.filter(({ended_at: end}) => Date.parse(end) <= Date.parse(now) - delay);
export const outcome = ({name, score, winner}: Player, kind: string) => [winner && "勝", name, score !== undefined && (TALLY[kind]?.(score) ?? score)].filter((one) => one !== false && one !== undefined).join(" ");
/** Said when somebody lost with the score of a winner. */
export const tieRule = ({game, players}: Pick<Result, "game" | "players">) => players.some((one) => !one.winner && players.some(({winner, score}) => winner && score === one.score)) ? TIE[game.kind] : undefined;
