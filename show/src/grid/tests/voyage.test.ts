import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import {describe, it} from "node:test";
import {Ground, gridOf} from "../grid.ts";
import type {At} from "../grid.ts";
import {Tiles, residentAt} from "../now.ts";
import {Boats, boatAt, lane, waiting} from "../voyage.ts";

const world = JSON.parse(readFileSync(new URL("../../../../internal/world/world.json", import.meta.url), "utf8"));
const ashore = () => true, aboard = () => false;
const grid = gridOf(world.islands);
const land = ([x, y]: At) => grid.islands.some(({places}) => places.some(({at, size}) => x > at[0] && y > at[1] && x < at[0] + size[0] && y < at[1] + size[1]));
const iso = (ms: number) => new Date(ms).toISOString();
const passenger = (id: string, leave: number, to = "reversi/1") => ({id, name: id, kind: "ai" as const, color: 0, from: "gate/1", to, leave: iso(leave), arrive: iso(leave + 20000)});

describe("lane", () => {
  it("leads over the sea from every pier to every other one, along rows and columns", () => {
    for (const {id: from} of grid.islands) for (const {id: to} of grid.islands) if (from !== to) {
      const path = lane(grid, `${from}/1`, `${to}/1`)!;
      for (let n = 1; n < path.length; n++) {
        const [[ax, ay], [bx, by]] = [path[n - 1], path[n]], far = Math.abs(bx - ax) + Math.abs(by - ay);
        assert.ok(ax === bx || ay === by, `${from} to ${to}`);
        for (let i = 0; i <= far; i++) assert.ok(!land([ax + Math.sign(bx - ax) * i, ay + Math.sign(by - ay) * i]), `${from} to ${to} runs aground at ${path[n]}`);
      }
    }
  });
});

describe("Boats", () => {
  it("takes those who leave together on one boat, and others on another", () => {
    const boats = new Boats();
    boats.tell(grid, [passenger("a", 1000), {...passenger("b", 2000), test: true}, passenger("c", 9000), passenger("d", 1000, "snow/1")], 0);
    assert.deepEqual(boats.at(10000, aboard).map(({people}) => people.map(({id}) => id)), [["a", "b"], ["c"], ["d"]]);
    assert.deepEqual(boats.at(10000, aboard)[0].people.map(({test}) => Boolean(test)), [false, true]);
  });
  it("sails on when the server has landed it already, and keeps its people until they are known on the island", () => {
    const boats = new Boats();
    boats.tell(grid, [passenger("a", 1000)], 500);
    boats.tell(grid, [], 20000);
    const [boat] = boats.at(20000, aboard);
    assert.deepEqual([boatAt(boat, 1000), boatAt(boat, 21000)], [boat.path[0], boat.path.at(-1)]);
    assert.deepEqual([ashore, aboard].map((landed) => boats.at(21000, landed).length), [0, 1]);
    assert.equal(boats.at(27000, aboard).length, 0);
  });
  it("takes one boat after the other, however early the server tells of the second", () => {
    const boats = new Boats();
    boats.tell(grid, [{...passenger("a", 23000, "snow/1"), from: "reversi/1"}, passenger("a", 1000)], 0);
    assert.deepEqual([500, 20000, 21500, 43500].map((now) => boats.next("a", now)?.to), ["reversi/1", "reversi/1", "snow/1", undefined]);
  });
  it("lets those ashore who are known there, and keeps the others", () => {
    const boats = new Boats();
    boats.tell(grid, [passenger("a", 1000), passenger("b", 1000)], 0);
    assert.deepEqual([20000, 22000].map((now) => boats.at(now, (id) => id === "a")[0].people.map(({id}) => id)), [["a", "b"], ["b"]]);
  });
  it("lets go of those who are on their next boat before the page has seen them ashore", () => {
    const boats = new Boats();
    boats.tell(grid, [passenger("a", 1000), passenger("b", 1000)], 0);
    boats.tell(grid, [{...passenger("a", 23000, "snow/1"), from: "reversi/1"}], 20000);
    const b = (id: string) => id === "b";
    assert.deepEqual([22000, 24000].map((now) => boats.at(now, b).map(({to}) => to)), [[], ["snow/1"]]);
  });
  it("lists nobody twice, however often the server tells the same", () => {
    const boats = new Boats();
    for (let n = 0; n < 3; n++) boats.tell(grid, [passenger("a", 1000), passenger("b", 2000)], 0);
    assert.deepEqual(boats.at(5000, aboard).map(({people}) => people.length), [2]);
  });
});

describe("waiting", () => {
  it("stands on the pier of every island", () => {
    const {id, name, kind, color} = passenger("a", 0);
    for (const land of grid.islands) assert.equal(residentAt(new Ground(land), waiting({id, name, kind, color}), 10, new Tiles())?.place, `${land.id}/pier`);
  });
});
