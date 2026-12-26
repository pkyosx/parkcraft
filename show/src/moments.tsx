import React from "react";
import type {Event} from "./feed";
import type {Scene} from "./game";
import {NEAR} from "./finale";
import {clamp01, easeInOutCubic, lerp} from "./kit/util";
import {nameOf} from "./kinds/kind";
import type {Kinds} from "./kinds/kind";
import * as games from "./kinds/list";

/** What the server marks on a move that is worth noticing. It comes with the move, never ahead of it. */
export type Moment = {kind: string; seat: number; count?: number; lead?: boolean; /** Shown slowly and from close by. */ close?: boolean; hold_ms?: number; /** The final score, winner first; only in a recap. */ score?: number[]};

const KINDS: Kinds = Object.assign({
  decisive: {title: "決定勝負", weight: 10, line: (event, names) => event.position.trick ? `從這一墩起，${nameOf(event, names)} 的分數一直最少，直到最後！` : `${nameOf(event, names)} 從這一步起一路領先到最後！`},
} satisfies Kinds, ...Object.values(games));
export const kindOf = (moment?: Moment) => moment && KINDS[moment.kind];

const SLOW = 0.5;
/** The camera is back before the next move begins: this long after the pause itself. */
export const TAIL = 1200;
const TRAVEL = 450;

/** After a close moment the match moves on, and so does the octopus. */
export const stale = (event: Event, ago: number) => !!event.moment?.close && ago > 1;

/** Moves play at half speed while a moment is on, and fast at the start of a board game; the server leaves the time for it. */
export const paceOf = ({moment, opening, position}: Event) => moment?.close ? SLOW : opening ? 2 : position.board && position.scores[0] + position.scores[1] <= 24 ? 1.5 : 1;

/** Somebody is about to take everything, or has: the whole table reacts, so the whole table stays in view. */
export const shared = (event?: Event) => !!kindOf(event?.moment)?.shared;

/** The seat that won alone, or 0. */
export const winnerOf = ({position: {winner, winners}}: Event): number => winners ? winners.length === 1 ? winners[0] : 0 : winner ?? 0;

/** Moments about more than one player keep the whole table in view: a failed challenge is about both. */
export const whole = (event?: Event) => shared(event) || !!kindOf(event?.moment)?.whole;

/** 0 while the camera is at rest, 1 when it is close. */
export function closeness({events, step, still, since, ended, after = Infinity}: Pick<Scene, "events" | "step" | "still" | "since" | "ended" | "after">) {
  if (ended) return still || winnerOf(events[step]) === 0 ? 0 : easeInOutCubic(Math.min(clamp01(after / TRAVEL), clamp01((NEAR + TRAVEL / 2 - after) / TRAVEL)));
  const moment = events[step]?.moment;
  if (!moment?.close || still) return 0;
  return easeInOutCubic(Math.min(clamp01(since / TRAVEL), clamp01((moment.hold_ms! + TAIL - since) / TRAVEL)));
}

/** Names and scores move with the players, so they never cover the board. Only the octopus stays where it is. */
export function Camera({scene, x, y, zoom, spots, children}: {scene: Scene; /** Where each player stands, for the end. */ spots: number[][]; /** The point to approach, in the 1920 × 1080 picture. */ x: number; y: number; zoom: number; children: React.ReactNode}) {
  const close = closeness(scene);
  const event = scene.events[scene.step];
  const winner = scene.ended ? winnerOf(event) : 0;
  if (winner) [[x, y], zoom] = [spots[winner - 1], 1.4];
  return (
    <div className="camera" data-close={!close || winner || whole(event) ? undefined : event.moment!.seat} style={{transformOrigin: `${x / 19.2}% ${y / 10.8}%`, transform: close ? `scale(${lerp(1, zoom, close)})` : undefined}}>
      {children}
    </div>
  );
}

/** The part of a picture to show on a narrow screen, where only the board comes closer. */
export function closeUp(scene: Scene, [left, top, width, height]: [number, number, number, number], x: number, y: number, zoom: number) {
  const scale = lerp(1, zoom, closeness(scene));
  const at = (start: number, size: number, focus: number) => focus - (focus - start) / scale;
  return `${at(left, width, x)} ${at(top, height, y)} ${width / scale} ${height / scale}`;
}

/** What the octopus says about a moment with one line of its own, for viewers who do not know the rules. */
export const momentLine = (event: Event, names: string[]): string => kindOf(event.moment)?.line?.(event, names) ?? "";
