import type {Sky} from "./map";

/** Something of a place that is not always as the map has it. */
export type Thing = {id: string; cell: string; state: string};

/** What has a picture of the whole cell, `<island>/<cell>-<state>`; where several are in one cell, the first of these is drawn. */
const DRAWN: {id: string; pictures: string[]; /** Its pictures are for the night only. */ night?: boolean}[] = [
  {id: "boat", pictures: ["gate/pier-here"]},
  {id: "glow", pictures: ["gate/cliff-here"]},
  {id: "note", pictures: ["gate/cliff-stir", "lighthouse/top-stir", "lighthouse/base-stir"], night: true},
  {id: "pier-lamp", pictures: ["gate/pier-gone", "gate/pier-wet", "gate/pier-shell", "lighthouse/pier-far"]},
];

/** Either of these puts the row on the shore: the first is no longer told once the second is there. */
const ROW: Record<string, string> = {bags: "luggage", boat: "pier"};

/** A piece of what a place says of itself that is not true while the thing is there. The server leaves the same pieces out for AIs. */
const UNTRUE: {id: string; place: string; piece: string}[] = [
  {id: "glow", place: "gate/cliff", piece: "，最遠的那座還暗著，好像在等什麼"},
  {id: "low-lamp", place: "lighthouse/pier", piece: "，好像捨不得靠岸"},
];
export const trueText = (text: string, things: Thing[], island: string, cell: string) =>
  UNTRUE.reduce((left, {id, place, piece}) => place === `${island}/${cell}` && things.some((thing) => thing.id === id && thing.cell === cell && thing.state === "here") ? left.replaceAll(piece, "") : left, text);

/** What is seen in a telescope of these pictures: x, y, width and height in the units of the cell. */
const LENS: Record<string, [number, number, number, number]> = {"gate/cliff-here": [-25, -298, 90, 90], "gate/cliff-stir": [-25, -298, 90, 90]};
/** What the names of places keep clear of while a cell has another picture. */
export const lensOf = (things: Thing[], island: string, cell: string, sky: Sky) => LENS[insteadOf(things, island, cell, sky) ?? ""] ?? null;

/** The picture that a cell has instead of its own, if any. */
export function insteadOf(things: Thing[], island: string, cell: string, sky: Sky): string | null {
  if (`${island}/${cell}` === "gate/luggage" && things.some((thing) => thing.state === "here" && ROW[thing.id] === thing.cell)) return "gate/shore-row";
  for (const {id, pictures, night} of DRAWN) {
    if (night && sky !== "night") continue;
    const found = things.find((thing) => thing.id === id && thing.cell === cell && pictures.includes(`${island}/${cell}-${thing.state}`));
    if (found) return `${island}/${cell}-${found.state}`;
  }
  return null;
}
