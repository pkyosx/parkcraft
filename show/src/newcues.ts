import type {Event} from "./feed";
import type {Cue, Cues} from "./sound";

/**
 * Sounds of the newer games. Each game hands in its own frames, so that a change to its
 * animation moves the sounds too: `cues: ninetynineCues({LAND, ROLL, ...})` in its `Game`.
 */
const SEATS = [0, 0, -0.5, 0, 0.5];
const panOf = (event: Event) => SEATS[event.seat ?? 0] ?? 0;

type Ninetynine = {LAND: number; ROLL: number; OPEN: number; HIT: number; DOWN: number};
/** From this count on the number itself is heard, higher the closer it is to 99. */
const TENSE = 80;
const LIMIT = 99;
/** Frames from the landing until somebody sits still. */
const BOUNCE = 12;

export const ninetynineCues = ({LAND, ROLL, OPEN, HIT, DOWN}: Ninetynine): Cues => ({
  sounds: ["deal", "card", "count", "limit", "relief", "gasp", "bonk", "munch"],
  of: (events, step) => {
    const event = events[step], pan = panOf(event);
    if (event.action === "deal") return [{frame: 0, sound: "deal"}];
    if (event.action === "out") return [{frame: OPEN, sound: "gasp"}, {frame: HIT, sound: "bonk", moment: true, pan}, {frame: DOWN + BOUNCE, sound: "munch", pan}];
    if (event.action !== "play") return [];
    const found: Cue[] = [{frame: 0, sound: "card", pan}];
    const now: number = event.position.total, before: number = events[step - 1]?.position.total ?? 0, frame = LAND + ROLL;
    if (now === LIMIT && before < LIMIT) found.push({frame, sound: "limit", moment: true, gain: 0.9});
    else if (before >= 90 && now < TENSE) found.push({frame, sound: "relief"});
    else if (now >= TENSE && now > before) found.push({frame, sound: "count", rate: 2 ** ((now - TENSE) / (LIMIT - TENSE))});
    return found;
  },
});

type Bluff = {LAND: number; HUSH: number; TURN: number; VERDICT: number; SWEEP: number; TOLD: number; THROWN: number};
type Said = Event & {count?: number; honest?: boolean; cards?: string[]; answers?: {challenge: boolean}[]};

export const bluffCues = ({LAND, HUSH, TURN, VERDICT, SWEEP, TOLD, THROWN}: Bluff): Cues => ({
  sounds: ["deal", "card", "call", "hush", "caught", "honest", "sly", "gather"],
  of: (events, step) => {
    const event = events[step] as Said, pan = panOf(event);
    const cards = (from: number, apart: number, many = 0): Cue[] => Array.from({length: many}, (_, n) => ({frame: from + n * apart, sound: "card", rate: 1 + 0.04 * n, gain: 0.8, pan}));
    switch (event.action) {
      case "deal": return [{frame: 0, sound: "deal"}];
      case "play": return cards(0, Math.min(3, LAND / 4), event.count);
      case "answer": return event.answers?.some(({challenge}) => challenge) ? [{frame: 0, sound: "call"}] : [];
      // The hush is the same for the truth and for a lie; only the verdict tells them apart.
      case "reveal": return [{frame: 0, sound: "hush"}, ...cards(HUSH, TURN, event.cards?.length), {frame: VERDICT, sound: event.honest ? "honest" : "caught", moment: true}, {frame: SWEEP, sound: "gather"}];
      case "boast": return [{frame: TOLD, sound: "sly", moment: true, gain: 0.7, pan}, {frame: THROWN, sound: "card", pan}];
    }
    return [];
  },
});

/** Frames from the end of a miss until the stands laugh, when the player sits. */
const LAUGH = 15;
type Incident = {tick: number; type: string; player: number};
const PITCH: Record<string, Omit<Cue, "frame">> = {
  kick: {sound: "kick"}, pass: {sound: "kick", gain: 0.6}, shot: {sound: "kick", rate: 0.85}, whiff: {sound: "whoosh", moment: true, gain: 0.8}, bump: {sound: "boing"},
  post: {sound: "clang", moment: true, gain: 0.8}, save: {sound: "thud"}, tackle: {sound: "thud", rate: 1.2}, tackle_miss: {sound: "thud", rate: 0.8, gain: 0.4},
  kickoff: {sound: "whistle"}, half_time: {sound: "whistle_long"}, full_time: {sound: "whistle_long"},
};
/** `perTick` is the frames between two pictures of the server, `netAt` the frame at which a goal counts. */
export const footballCues = ({perTick, netAt}: {perTick: number; netAt: (event: Event) => number}): Cues => ({
  sounds: ["kick", "whoosh", "boing", "clang", "thud", "whistle", "whistle_long", "cheer", "laugh"],
  of: (events, step) => ((events[step] as Event & {incidents?: Incident[]}).incidents ?? []).flatMap(({type, tick}): Cue[] =>
    // Everybody cheers for a goal, an own goal too: the park is on nobody's side.
    ["goal", "own_goal", "empty_goal"].includes(type) ? [{frame: netAt(events[step]), sound: "cheer", moment: true}] : !PITCH[type] ? [] : [{frame: tick * perTick, ...PITCH[type]},
      // The picture then rests on the player on the ground, while the stands laugh.
      ...type === "whiff" ? [{frame: netAt(events[step]) + LAUGH, sound: "laugh"}] : []]),
});

type Round = Event & {round?: {popped: number[]; hits: {amount: number}[]; holders?: number[]}};
/** A crowd of bubbles is one rising flurry, not fifty sounds. */
const MOST = 6;

/** `pace` is how fast the frames of an event go: its picture is drawn by the clock, and needs fewer of them when they are slow. */
export const armiesCues = ({act, pop, pace}: {/** The frames at which everybody shoots, and at which bubbles close. */ act: number; pop: number; pace: (event: Event) => number}): Cues => ({
  sounds: ["ting", "blub", "bubble", "flag"],
  of: (events, step) => {
    const {action, round, position} = events[step] as Round;
    if (action === "pick") return [{frame: 0, sound: "ting", gain: 0.4, rate: 2 ** ([0, 2, 5, 7, 9][step % 5] / 12)}];
    if (action !== "round" || !round) return [];
    // A hit below zero is a starfish that heals.
    const shots = Math.min(MOST, round.hits.filter(({amount}) => amount > 0).length), popped = Math.min(MOST, round.popped.length);
    const found: Cue[] = Array.from({length: shots}, (_, n) => ({frame: act + 3 * n, sound: "blub", rate: 0.85 + 0.07 * ((n * 5) % 6), gain: 0.5, pan: 0.6 * Math.sin(n * 2.4)}));
    for (let n = 0; n < popped; n++) found.push({frame: pop + 3 * n, sound: "bubble", rate: 2 ** ([0, 2, 5, 7, 9, 12][n] / 12), moment: round.popped.length >= 4, gain: 0.8, pan: 0.5 * Math.sin(n * 2)});
    const before = events[step - 1]?.position.holders ?? [];
    if ((position.holders ?? []).some((team: number, at: number) => team && team !== before[at])) found.push({frame: pop + 6, sound: "flag"});
    const slow = pace(events[step]);
    return found.map((cue) => ({...cue, frame: cue.frame * slow}));
  },
});
