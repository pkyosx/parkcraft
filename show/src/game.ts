import type {ComponentType} from "react";
import type {Event, Player} from "./feed";

export type Scene = {
  events: Event[]; step: number; /** Frames since this move began, at 30 a second. */ frame: number;
  ended: boolean; /** Seconds, for idle motion; 0 keeps everything still. */ time: number; /** Shown as a still picture. */ still: boolean; players: Player[];
};
export type View = {scene: Scene; line: string};
export type Game = {
  title: string;
  /** How to win, in one line, for somebody who has never played. */
  goal: string;
  /** How far a match is, once this many moves are on air. */
  progress: (aired: number) => string;
  /** A final score with its unit. */
  tally: (score: number) => string;
  framesOf: (event: Event) => number;
  /** The last step the viewer has seen the outcome of. */
  landed: (scene: Scene) => number;
  lineAt: (events: Event[], step: number, players: Player[], ended: boolean) => string;
  describe: (event: Event, players: Player[]) => string;
  Wide: ComponentType<View>;
  Small: ComponentType<View>;
  /** The scores by seat that the viewer has already seen. */
  scores?: (scene: Scene) => number[];
  /** Board, names and scores only. */
  Mini: ComponentType<{scene: Scene}>;
};

export const HOLD = 3;
export const TAKEOVER: Record<string, string> = {time: "超時", steps: "超出運算上限", memory: "超出記憶體上限", error: "沒有交出合法動作"};
export const takeover = (event: Event, name: string) => event.auto && !event.opening ? `${name} ${TAKEOVER[event.fault ?? "time"] ?? TAKEOVER.error}，這一步由章魚代打。` : "";
/** Repeats the latest remark for a few steps, so that there is time to read it. */
export function latest(step: number, first: number, remark: (at: number) => string) {
  for (let at = step; at >= Math.max(first, step - HOLD + 1); at--) {
    const found = remark(at);
    if (found) return found;
  }
  return "";
}
