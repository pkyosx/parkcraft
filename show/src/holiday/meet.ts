import {bodyWidth, handAt, headTop, neckAt} from "../kit/person";
import type {LookData} from "../kit/person";
import {isBath} from "../world/bath";
import {FIGURE} from "../world/sprites";
import {dressed} from "../world/people";
import {dutyOf} from "../world/staff";
import type {Body, Scene} from "../world/paint";
import type {Site} from "../world/map";
import {SCREEN_HEAD, blanket, drawsBlanket, drawsHat, duet, hat, together} from "./duet";
import type {Act, Build, Moment} from "./duet";

export type Played = Act & {hat: boolean; blanket: boolean};
export type Shared = {row: number; x: number; y: number; /** Before all residents of the row. */ front?: boolean; /** The text has little room beside it on a phone. */ slim?: boolean; draw?: (c: CanvasRenderingContext2D) => void; /** What is going on, in the words that the two read as well. */ text: string; id: string; shown: number};

const measured = new WeakMap<LookData, Build>();
/** The measures of a resident. The staff, and those without a look of their own, have the usual figure. */
export function buildOf({one}: Body): Build {
  if (!one.look || dutyOf(one)) return SCREEN_HEAD;
  // A hat that was sneaked on sits where the own one was.
  const {look} = dressed(one.look, one.wears === "hat" ? ["hat"] : []);
  let build = measured.get(look);
  if (!build) measured.set(look, build = {top: headTop(look), neck: neckAt(look), width: bodyWidth(look), high: handAt(look, "high"), hold: handAt(look, "hold"), reach: handAt(look, "reach")});
  return build;
}

/** Brings those together who do something with each other, and answers what they share. */
export function pairs(all: Body[], {now, still}: Scene, site: Site, unit: number): Shared[] {
  const byID = new Map(all.map((body) => [body.one.id, body]));
  const size = FIGURE * unit;
  const playing: {moment: Moment; at: number; part: number}[] = [];
  for (const {one} of all) for (const moment of one.moments ?? []) {
    const at = (now - Date.parse(moment.t)) / 1000;
    const part = together(at, moment.seconds);
    if (part > 0) playing.push({moment, at, part});
  }
  // The latest counts: an answer follows its offer before that one is over.
  playing.sort((a, b) => Date.parse(b.moment.t) - Date.parse(a.moment.t));
  const busy = new Set<string>();
  const shared: Shared[] = [];
  for (const {moment, at, part} of playing) {
    const [from, to] = [byID.get(moment.from), byID.get(moment.to)];
    if (!from || !to || busy.has(moment.from) || busy.has(moment.to) || from.plays || to.plays || from.posture === "walk" || to.posture === "walk" || from.cell !== to.cell) continue;
    busy.add(moment.from); busy.add(moment.to);
    // Whoever stands on the left stays there.
    const turned = from.x > to.x;
    const side = turned ? -1 : 1;
    const time = still ? moment.seconds * 0.45 : Math.min(moment.seconds, Math.max(0, at));
    const both = duet(moment, time, site.id === "snow", buildOf(from), buildOf(to));
    if (isBath(from.posture) || isBath(to.posture)) {
      // Nobody is pulled out of a bath: both stay where they are.
      for (const [body, act, other] of [[from, both.from, to], [to, both.to, from]] as const) {
        body.meets = true;
        if (body.posture === "stand" || body.posture === "talk") [body.posture, body.left] = [act.posture, other.x < body.x];
      }
      shared.push({row: Math.max(from.row, to.row), x: (from.x + to.x) / 2, y: Math.min(from.y, to.y), text: moment.text, id: moment.id, shown: still ? 1 : part});
      continue;
    }
    const near = still ? 1 : part;
    // A sleeper stays where it is.
    const middle = moment.do === "blanket" ? to.x - side * both.apart / 2 * size : (from.x + to.x) / 2;
    const y = moment.do === "blanket" ? to.y : Math.max(from.y, to.y);
    const place = (body: Body, act: Act, x: number) => {
      const arrived = near > 0.98 || still;
      body.x += (x - body.x) * near; body.y += (y - body.y) * near;
      const keeps = body === to && moment.do === "blanket";
      body.act = {...act, turn: act.turn * side, up: act.up * near, hat: drawsHat(moment), blanket: drawsBlanket(moment)};
      if (keeps) return;
      body.posture = arrived ? act.posture : "stand";
      body.left = turned ? !act.left : act.left;
    };
    place(from, both.from, middle + side * (both.shift - both.apart / 2) * size);
    place(to, both.to, middle + side * (both.shift + both.apart / 2) * size);
    const {front} = both;
    shared.push({row: Math.max(from.row, to.row), x: middle + side * both.shift * size, y, text: moment.text, id: moment.id, shown: still ? 1 : part, draw: front && near > 0.98 ? (c) => { c.scale(side, 1); front(c); } : undefined});
  }
  // Those who hold hands and go nowhere stand side by side.
  for (const body of all) {
    const other = byID.get(body.one.hand ?? "");
    if (!other || body.one.id > other.one.id || busy.has(body.one.id) || busy.has(other.one.id) || body.cell !== other.cell || body.plays || other.plays) continue;
    const [left, right] = body.x <= other.x ? [body, other] : [other, body];
    if ([body, other].some(({posture}) => posture === "walk" || isBath(posture))) continue;
    const middle = (left.x + right.x) / 2;
    const reach = (buildOf(left).hold.x + buildOf(right).hold.x) / 2 * size;
    [left.x, right.x] = [middle - reach, middle + reach];
    left.y = right.y = Math.max(left.y, right.y);
    if (left.posture === "stand") [left.posture, left.left] = ["hold", false];
    if (right.posture === "stand") [right.posture, right.left] = ["hold", true];
  }
  return shared;
}

/** The hat and the blanket that somebody keeps for a while. The feet are at the origin. */
export function wear(c: CanvasRenderingContext2D, body: Body, scale: number) {
  const {one, act, plays, posture} = body;
  if (plays || !one.wears && !one.blanket) return;
  c.save(); c.scale(scale, scale);
  const low = posture === "ground" || posture === "sleep" ? 36 : posture === "footbath" ? 22 : 0;
  if (one.wears === "hat" && !act?.hat && posture !== "soak") hat(c, 0, low - buildOf(body).top);
  if (one.blanket && one.asleep && !act?.blanket) blanket(c, 0, 0);
  c.restore();
}
