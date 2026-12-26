import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import {describe, it} from "node:test";
import {gridOf} from "../grid.ts";
import type {At} from "../grid.ts";
import type {Resident} from "../now.ts";
import type {Decorations} from "../../world/christmas.ts";
import {paint} from "../paint.ts";

const world = JSON.parse(readFileSync(new URL("../../../../internal/world/world.json", import.meta.url), "utf8"));
const grid = gridOf(world.islands), land = grid.islands.find(({id}) => id === "gate")!, place = land.places.find(({id}) => id === "gate/plaza")!;
const person = (n: number, more: Partial<Resident> = {}): Resident => ({id: `r${n}`, name: `旅客${n}`, kind: "ai", role: "guest", color: 0, place: place.id, at: [place.at[0] + n % 2 * 6, place.at[1] + (n >> 1) * 2] as At, walk: null, doing: "stand", thing: null, with: [], asleep: false, until: Infinity, ...more});

/** The texts that are written on the screen of a phone. */
function written(people: Resident[], k: number, chosen: string | null = null) {
  const texts: string[] = [];
  const c = new Proxy({}, {get: (_, key) => key === "measureText" ? (text: string) => ({width: text.length * 11}) : key === "fillText" ? (text: string) => texts.push(text) : () => {}, set: () => true}) as unknown as CanvasRenderingContext2D;
  paint(c, {camera: {x: place.at[0] + 6, y: place.at[1] + 6, k}, view: {w: 390, h: 664}, grid, zones: [{key: "gate/1", land, zone: 1, people, speech: [], playing: new Map(), due: Infinity}], boats: [], now: 0, chosen, christmas: null});
  return texts;
}
const crowd = (count: number) => Array.from({length: count}, (_, n) => person(n));
const names = (texts: string[]) => texts.filter((text) => text.startsWith("旅客"));

describe("paint", () => {
  it("writes the names of a few people as soon as a phone opens the island", () => assert.equal(names(written(crowd(10), 12.7)).length, 10));
  it("writes only the chosen name where many people are on the screen", () => assert.deepEqual(names(written(crowd(11), 12.7, "r4")), ["旅客4"]));
  it("writes the names among many people from close by", () => assert.ok(names(written(crowd(11), 26)).length > 1));
  it("shortens the mark of a test resident, but keeps it", () => assert.ok(written([person(0, {name: "阿栗（測試居民）", test: true})], 12.7).includes("阿栗・測試")));
  it("decorates open islands under the people, and lets it snow only for those who want motion", () => {
    const seen = (still: boolean | null) => {
      const calls: string[] = [], asked = new Set<string>();
      const pictures = {of: (name: string) => { asked.add(name); return {}; }, at: (url: string) => { asked.add(url); return {}; }} as unknown as Decorations;
      const c = new Proxy({}, {get: (_, key) => key === "measureText" ? () => ({width: 9}) : (...args: unknown[]) => { calls.push(key === "fillText" ? `text ${args[0]}` : String(key)); }, set: () => true}) as unknown as CanvasRenderingContext2D;
      paint(c, {camera: {x: place.at[0] + 6, y: place.at[1] + 6, k: 26}, view: {w: 390, h: 664}, grid, zones: [{key: "gate/1", land, zone: 1, people: [person(0)], speech: [], playing: new Map(), due: Infinity}], boats: [], now: 0, chosen: null, christmas: still === null ? null : {pictures, ratio: 2, still}});
      return {asked, arcs: calls.filter((one) => one === "arc").length, pictures: calls.indexOf("drawImage"), name: calls.indexOf("text 旅客0")};
    };
    const [none, still, moving] = [seen(null), seen(true), seen(false)];
    assert.equal(none.asked.size + none.arcs, 0);
    assert.ok(still.asked.has("grid/gate/plaza") && still.asked.has("/art/staff/santa-hat.svg") && still.pictures >= 0 && still.pictures < still.name);
    assert.ok(moving.arcs > still.arcs + 50);
  });
});
