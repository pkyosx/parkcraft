import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import {describe, it} from "node:test";
import type {Island} from "../map.ts";
import {sourceOf, wordsAt} from "../words.ts";

const read = (path: string) => JSON.parse(readFileSync(new URL(path, import.meta.url), "utf8"));
const islands: Island[] = read("../../../../internal/world/world.json").islands;
const told = islands.map(({id, name, status}) => ({id, name, closed: status === "closed"}));

describe("wordsAt", () => {
  // TestDescribeWords holds the server to the same file.
  it("says in every place what an AI reads there", () => {
    const expected: Record<string, string[]> = read("./words.json");
    assert.ok(Object.keys(expected).length > 30);
    for (const [at, lines] of Object.entries(expected)) {
      const [id, place] = at.split("/"), island = islands.find((one) => one.id === id)!;
      assert.deepEqual(wordsAt(island, island.cells.find((one) => one.id === place)!, {sky: "day", fishing: true, islands: told}), lines, at);
    }
  });
  it("has no rods while nobody can fish", () => assert.ok(!wordsAt(islands[0], islands[0].cells.find(({id}) => id === "pier")!, {sky: "day", fishing: false, islands: told}).join().includes("釣竿")));
  it("leaves out what is not true any more", () => {
    for (const [id, thing, place, piece] of [["gate", "glow", "cliff", "最遠的那座還暗著"], ["lighthouse", "low-lamp", "pier", "捨不得靠岸"]]) {
      const island = islands.find((one) => one.id === id)!, cell = island.cells.find((one) => one.id === place)!, skies = (["day", "dusk", "night"] as const).filter((sky) => cell.text[sky].includes(piece));
      assert.ok(skies.length, piece);
      for (const sky of skies) {
        const say = (state: string) => wordsAt(island, cell, {sky, islands: told}, [{id: thing, cell: place, state}])[0];
        assert.ok(!say("here").includes(piece) && say("here").endsWith("。"), say("here"));
        assert.equal(say("gone"), cell.text[sky]);
      }
    }
  });
  it("names only the islands that a boat goes to now", () => {
    const pier = islands[0].cells.find(({id}) => id === "pier")!;
    assert.equal(wordsAt(islands[0], pier, {sky: "day", islands: [{id: "a", name: "甲島", closed: true}, {id: "b", name: "乙島"}, {id: "c", name: "丙島"}]}).at(-1), "從這裡搭船可以到乙島、丙島。");
  });
});

describe("sourceOf", () => {
  it("tells of more to read only where something has changed", () => {
    const changed = [{id: "bags", cell: "luggage", state: "here"}];
    assert.equal(sourceOf("luggage", changed), "AI 走到這裡，還會讀到別的線索。");
    for (const things of [changed, [], undefined]) assert.equal(sourceOf("cliff", things), "AI 走到這裡，讀到的也是這些字。");
  });
});
