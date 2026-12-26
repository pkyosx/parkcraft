import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {islandsOf} from "../atlas.ts";
import type {Island} from "../map.ts";

const island = (id: string, name = id) => ({id, name, status: "", intro: "", cells: []}) as Island;
const seen = (id: string, closed = false) => ({id, name: id, closed, zones: []});

describe("islandsOf", () => {
  const atlas = {version: 2, islands: [island("a", "atlas"), {...island("b", "atlas"), outline: true}]};
  const read = async (...[overview, from, had = []]: [Parameters<typeof islandsOf>[0], Parameters<typeof islandsOf>[1], Parameters<typeof islandsOf>[2]?]) => {
    const asked: string[] = [];
    const found = await islandsOf(overview, from, had, async (id) => { asked.push(id); return island(id, "asked"); });
    return {asked, names: found.map(({name}) => name)};
  };
  it("takes every island from the atlas", async () => assert.deepEqual(await read({map: 2, islands: [seen("a"), seen("b", true)]}, atlas), {asked: [], names: ["atlas", "atlas"]}));
  it("asks for one that is open but only outlined, and for one that the atlas does not know", async () => {
    assert.deepEqual(await read({map: 2, islands: [seen("a"), seen("b"), seen("c")]}, atlas), {asked: ["b", "c"], names: ["atlas", "asked", "asked"]});
  });
  it("asks for all without an atlas or with one of another version", async () => {
    for (const from of [null, {...atlas, version: 1}]) assert.deepEqual((await read({map: 2, islands: [seen("a"), seen("b", true)]}, from)).asked, ["a", "b"]);
  });
  it("keeps what it had", async () => assert.deepEqual(await read({map: 2, islands: [seen("a")]}, null, [island("a", "had")]), {asked: [], names: ["had"]}));
});
