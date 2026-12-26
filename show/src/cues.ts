import {useEffect, useRef} from "react";
import type {Event} from "./feed";
import type {Game, Scene} from "./game";
import * as cards from "./hearts";
import * as board from "./reversi";
import {sound} from "./sound";
import {useSoundState} from "./soundbutton";
import type {Cue, Cues} from "./sound";

type Moment = {kind: string; close?: boolean};
const momentOf = (event: Event) => (event as Event & {moment?: Moment}).moment;

/** Do re fa sol la: steps of a five-note scale that fits every chord of the tune. */
const SCALE = [0, 2, 5, 7, 9, 12, 14, 17, 19, 21, 24];
/** Black climbs from do, white from fa. */
const START = [0, 2];
const higher = (steps: number) => 2 ** (SCALE[Math.min(steps, SCALE.length - 1)] / 12);
/** The same small differences for every viewer, so that no two discs or cards sound alike. */
const vary = (step: number, by: number) => 1 + by * (((step * 37) % 11) / 5 - 1);
/** So many discs have to turn before they are heard one by one. */
const FEW = 3;
/** Moments that the picture does not slow down for are only told, and sound softer. */
const weight = (moment?: Moment) => moment?.close ? 1 : 0.7;
/** Seat 1 sits at the bottom, 2 on the left, 3 at the top, 4 on the right. */
const SEATS = [0, 0, -0.5, 0, 0.5];

function reversiCues(event: Event, step: number): Cue[] {
  if (!event.move?.piece) return [];
  const {THROW, turnsOf} = board;
  const pan = (event.move.to.x - 4.5) / 9;
  const found: Cue[] = [{frame: THROW, sound: "disc", rate: vary(step, 0.04), pan}];
  // One note for every disc, higher and higher; discs that turn together share one. Most moves turn one or two, and stay plain.
  const turns = turnsOf(event);
  if (turns.length < FEW) turns.length = 0;
  const frames = [...new Set(turns)];
  frames.forEach((frame, n) => {
    const together = turns.filter((turn) => turn === frame).length;
    found.push({frame, sound: "flip", rate: higher(START[(event.seat ?? 1) - 1] + n), gain: Math.min(1, 0.5 + 0.15 * together) * Math.min(1, 2 / Math.sqrt(frames.length)), pan});
  });
  const moment = momentOf(event);
  const kind = moment?.kind;
  if (kind === "corner") found[0] = {frame: THROW, sound: "corner", moment: true, gain: weight(moment), pan: pan / 2};
  if (kind === "flips" || kind === "lead") found.push({frame: board.framesOf(event), sound: kind, moment: true, gain: weight(moment)});
  return found;
}

function heartsCues(event: Event, step: number): Cue[] {
  const {LAND, PASS, leaves, reached} = cards;
  const pan = SEATS[event.seat ?? 0];
  if (event.action === "deal") return [{frame: 0, sound: "deal"}];
  // Passes that the picture shows together make one sound, with the one that moves.
  if (event.action === "pass") return !cards.hearts.framesOf(event) ? [] : [{frame: 0, sound: "give", rate: vary(step, 0.05), pan}, ...cards.lastPass(event) ? [{frame: PASS, sound: "gather", gain: 0.6}] : []];
  if (event.action !== "play") return [];
  const found: Cue[] = [{frame: 2, sound: "card", rate: vary(step, 0.06), pan}];
  const trick = event.position.trick;
  const moment = momentOf(event);
  const kind = moment?.kind;
  if (kind === "queen_out") found.push({frame: LAND, sound: "queen_out", moment: true});
  if (trick?.winner) {
    found.push({frame: leaves(event), sound: "gather", pan: SEATS[trick.winner]});
    if (kind && ["queen", "moon", "moon_broken", "moon_done"].includes(kind)) found.push({frame: reached(event), sound: kind, moment: true, gain: weight(moment)});
  }
  return found;
}

const CUES = new Map<Game, Cues>([
  [board.reversi, {sounds: ["disc", "flip", "corner", "flips", "lead"], of: (events, step) => reversiCues(events[step], step)}],
  [cards.hearts, {sounds: ["deal", "give", "card", "gather", "queen_out", "queen", "moon", "moon_broken", "moon_done"], of: (events, step) => heartsCues(events[step], step)}],
]);

const FPS = 30;
/** Moves missed by more than this many frames, by joining late or coming back to the page, stay silent. */
const MISSED = 8;

/** Plays what the picture just showed. It reads the scene that was drawn, never the feed, so it cannot be early. */
export function useCues(game: Game, scene: Scene, paused: boolean) {
  const last = useRef({step: -1, frame: Infinity, ended: true});
  const on = useSoundState() === "on";
  const cues = game.cues ?? CUES.get(game);
  useEffect(() => { if (on && cues) sound.prepare([...cues.sounds, "finish"]); }, [on, cues]);
  useEffect(() => {
    const before = last.current;
    const {step, frame, ended, still} = scene;
    last.current = {step, frame, ended};
    if (!cues || paused || step < 0) return;
    const moved = step !== before.step;
    if (moved && (before.step < 0 || step !== before.step + 1)) {
      // The first picture of this page, or a jump: only a move that has just begun is heard.
      if (still || frame > MISSED) return;
    }
    const from = moved ? -1 : before.frame;
    for (const {frame: at, ...note} of cues.of(scene.events, step)) {
      // A still picture shows the outcome at once; its sounds then follow in their usual order.
      if (still) { if (moved) sound.play(note, at / FPS); } else if (at > from && at <= frame) sound.play(note, 0);
    }
    if (ended && !before.ended) sound.play({sound: "finish", moment: true, last: true}, 0);
  });
}
