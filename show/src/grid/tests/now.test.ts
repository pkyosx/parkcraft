import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import {describe, it} from "node:test";
import type {Tracked} from "../../world/residents.ts";
import {Ground, gridOf} from "../grid.ts";
import {Tiles, positionOf, residentAt} from "../now.ts";

const world = JSON.parse(readFileSync(new URL("../../../../internal/world/world.json", import.meta.url), "utf8"));
const grid = gridOf(world.islands);
const ground = (id: string) => new Ground(grid.islands.find((one) => one.id === id)!);
const point = (ms: number, cell: string, doing: string) => ({t: "", ms, cell, at: [0, 0], do: doing});
const person = (more: object) => ({id: "r-1", name: "小浪", kind: "ai", color: 0, asleep: false, holding: [], ...more}) as unknown as Tracked;

describe("residentAt", () => {
  const gate = ground("gate"), tiles = new Tiles();
  const walker = person({track: [point(0, "plaza", "stand"), point(1000, "plaza", "walk"), point(8000, "juice", "sit")]});
  it("walks from its tile in one place to its tile in the next, and stays there", () => {
    const [before, walking, after] = [500, 4000, 9000].map((now) => residentAt(gate, walker, now, tiles)!);
    assert.deepEqual([before.doing, walking.doing, after.doing], ["stand", "walk", "sit"]);
    assert.deepEqual(positionOf(walking, 1000), before.at);
    assert.deepEqual(positionOf(walking, 8000), after.at);
    assert.equal(before.until, 1000);
    assert.equal(walking.walk!.to, "gate/juice");
  });
  it("seats those who play at the same table on different sides of it", () => {
    const all = ["a", "b"].map((id) => residentAt(ground("reversi"), person({id, table: 1, track: [point(0, "lawntable", "playing")]}), 10, tiles, ["a", "b"])!);
    assert.notDeepEqual(all[0].at, all[1].at);
    assert.deepEqual([all[0].thing, all[0].with], ["reversi/lawntable/0", ["b"]]);
  });
  it("sleeps where it lay down", () => assert.equal(residentAt(gate, person({asleep: true, track: [point(0, "arch", "stand")]}), 10, tiles)!.doing, "sleep"));
  it("tells a test resident from an AI", () => assert.deepEqual([true, undefined].map((test) => residentAt(gate, person({test, track: [point(0, "arch", "stand")]}), 10, tiles)!.test), [true, undefined]));
  it("is nobody at a place that the island does not have", () => assert.equal(residentAt(gate, person({track: [point(0, "nowhere", "stand")]}), 10, tiles), null));
});

describe("Tiles", () => {
  const gate = ground("gate"), room = gate.freeIn("gate/arch").length;
  it("gives everybody in a full place a tile of their own, and keeps it", () => {
    const tiles = new Tiles(), ids = Array.from({length: room}, (_, n) => `r-${n}`);
    const first = ids.map((id) => String(tiles.of(gate, "gate/arch", id)));
    assert.equal(new Set(first).size, room);
    tiles.settle();
    assert.deepEqual(ids.map((id) => String(tiles.of(gate, "gate/arch", id))).reverse(), first.reverse());
  });
  it("gives the tile of somebody who has left to the next one", () => {
    const tiles = new Tiles();
    for (let n = 0; n < room; n++) tiles.of(gate, "gate/arch", `r-${n}`);
    tiles.settle();
    for (let n = 1; n < room; n++) tiles.of(gate, "gate/arch", `r-${n}`);
    const left = new Tiles().of(gate, "gate/arch", "r-0");
    tiles.settle();
    assert.deepEqual(tiles.of(gate, "gate/arch", "new"), left);
  });
});
