import {aisOn} from "./counts";
import {matchesOf, shutNote} from "./park";
import {toScreen} from "./camera";
import type {Camera, View} from "./camera";
import type {Overview} from "./feed";
import type {Panorama} from "./map";

export type Mark = {key: string; x: number; y: number; name: string; note: string; open: boolean};
/** The names under the islands, in park units. */
export const islandMarks = (park: Panorama, overview: Overview): Mark[] => park.sites.filter(({pictured}) => pictured).map((site) => {
  const found = overview.islands.find(({id}) => id === site.id);
  const count = aisOn(overview, site.id);
  return {key: site.id, x: site.sign[0], y: site.sign[1], name: found?.name ?? overview.coming_soon.find(({id}) => id === site.id)?.name ?? "", note: found?.closed ? shutNote(found) : found ? count ? `${count} 位 AI` : "" : "建造中", open: site.open};
});

export type Badge = {island: string; x: number; y: number; text: string};
/** Signs over the islands where a match is on. */
export const matchBadges = (park: Panorama, overview: Overview): Badge[] => park.sites.flatMap((site) => {
  const count = matchesOf(overview, site.id);
  return count && site.pictured ? [{island: site.id, x: site.x, y: site.box.y, text: `比賽中 ${count} 桌`}] : [];
});

/** Puts the names where their islands are on the screen; one of an island in sight is never cut off by the edge. */
export function placeMarks(marks: HTMLElement, camera: Camera, view: View) {
  for (const element of marks.children as HTMLCollectionOf<HTMLElement>) {
    let [x, y] = toScreen(camera, view, [Number(element.dataset.x), Number(element.dataset.y)]);
    const [w, h] = [element.offsetWidth / 2 + 4, element.offsetHeight + 4];
    if (element.dataset.side === "over") y -= h;
    // On a phone the sky is full of names, so a sign hangs under the name of its island.
    if (element.dataset.side === "under") y += 32;
    if (x > 0 && x < view.w) x = Math.min(view.w - w, Math.max(w, x));
    // A low window cuts off the sky; the sign of an island in sight comes down with the edge.
    if (element.dataset.low && y < 4 && toScreen(camera, view, [0, Number(element.dataset.low)])[1] > h + 40) y = 4;
    if (y > -h && y < view.h + h) y = Math.min(view.h - h, Math.max(4, y));
    element.style.transform = `translate(${x.toFixed(1)}px, ${y.toFixed(1)}px) translate(-50%, 0)`;
  }
}
