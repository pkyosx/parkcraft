import {reveal} from "./camera.ts";
import type {Camera, View} from "./camera";
import type {Box} from "./room";

type Shown = {spots: {id: string; cell: string; x: number; y: number; size: number; holds?: number}[]; tags: (Box & {id: string})[]};
/** How much of a phone the text of a cell takes at most, as in world.css, with its distance from the edge. */
const TEXT = {share: 0.4, edge: 12};
/** Room for a name that is not drawn yet, and a gap. */
const NAME = 24, GAP = 6;

/** On a phone the text of a cell lies over the lower part of the map: where the camera has to be for somebody in that cell to be seen above it, with the name and what is carried. Null when nobody has to move. */
export function aboveText({spots, tags}: Shown, id: string, cell: string, camera: Camera, view: View, top: number): Camera | null {
  const spot = spots.find((one) => one.id === id && one.cell === cell), tag = tags.find((one) => one.id === id);
  if (!spot) return null;
  const {x, y, size, holds = 0} = spot;
  const left = Math.min(x - size * (holds < 0 ? 0.5 : 0.22), tag?.x ?? x), right = Math.max(x + size * (holds > 0 ? 0.5 : 0.22), tag ? tag.x + tag.w : x);
  const head = Math.min(y - size * 0.82, tag?.y ?? y), foot = Math.max(y + NAME, tag ? tag.y + tag.h : y);
  const to = reveal(camera, view, {x: left - GAP, y: head - GAP, w: right - left + 2 * GAP, h: foot - head + 2 * GAP}, top, view.h * (1 - TEXT.share) - TEXT.edge);
  return to.x === camera.x && to.y === camera.y ? null : to;
}
