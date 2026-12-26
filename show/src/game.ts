import type {ComponentType} from "react";
import type {Event, Player} from "./feed";
import type {Ending} from "./finale";
import {ROLLED} from "./finale";
import type {Cues} from "./sound";

export type Scene = {
  /** The name of this match, the same live, in the replay and in the recap. */ match: string;
  events: Event[]; step: number; /** Frames since this move began, at 30 a second. */ frame: number; /** Milliseconds since this move began. */ since: number;
  /** The result is out: the last move is done and has been left alone for a moment. */ ended: boolean; /** Milliseconds since then. */ after?: number; /** Seconds until the next match on this stage. */ next?: number; /** Seconds, for idle motion; 0 keeps everything still. */ time: number; /** Shown as a still picture. */ still: boolean; players: Player[];
};
export type View = {scene: Scene; line: string};
/** Seats count from 0. */
export type Team = {name: string; color: string; seats: number[]};
export type Game = {
  /** Viewers choose a team before an avatar. Leave it out when everybody plays alone. */
  teams?: Team[];
  title: string;
  /** How to win, in one line, for somebody who has never played. */
  goal: string;
  /** What to look at instead while the match is young, up to this step. */
  early?: {goal: string; until: number};
  /** How far a match is, once this many moves are on air. */
  progress: (aired: number) => string;
  /** A final score with its unit. */
  tally: (score: number) => string;
  framesOf: (event: Event) => number;
  /** The last step the viewer has seen the outcome of. */
  landed: (scene: Scene) => number;
  lineAt: (events: Event[], step: number, players: Player[], ended: boolean, match: string) => string;
  /** Where the match stands, for somebody who comes in now. */
  nowLine: (scene: Scene) => string;
  describe: (event: Event, players: Player[]) => string;
  /** What a finished match came to, from all of its moves. */
  endingOf: (events: Event[], players: Player[]) => Ending;
  Wide: ComponentType<View>;
  Small: ComponentType<View>;
  /** Left out while a game has no sounds of its own. */
  cues?: Cues;
  /** The scores by seat that the viewer has already seen. */
  scores?: (scene: Scene) => number[];
  /** Board, names and scores only. */
  Mini: ComponentType<{scene: Scene}>;
};

/** The line under the picture. How the points change at the end is told after they have changed. */
export const lineOf = (game: Game, scene: Scene) => {
  const {events, players, ended, match, after = Infinity} = scene;
  return game.lineAt(events, game.landed(scene), players, ended && (after >= ROLLED || !game.endingOf(events, players).rolls), match);
};

export const HOLD = 3;
export const TAKEOVER: Record<string, string> = {time: "超時", steps: "超出運算上限", memory: "超出記憶體上限", error: "沒有交出合法動作"};
/** Repeats the latest remark for a few steps, so that there is time to read it. */
export function latest(step: number, first: number, remark: (at: number) => string) {
  for (let at = step; at >= Math.max(first, step - HOLD + 1); at--) {
    const found = remark(at);
    if (found) return found;
  }
  return "";
}
