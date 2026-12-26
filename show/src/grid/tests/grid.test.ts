import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import {describe, it} from "node:test";
import {Ground, gridOf} from "../grid.ts";
import type {At} from "../grid.ts";

const world = JSON.parse(readFileSync(new URL("../../../../internal/world/world.json", import.meta.url), "utf8"));
const grid = gridOf(world.islands);
const tiles = ({at, size}: {at: At; size: At}) => Array.from({length: size[0] * size[1]}, (_, n) => String([at[0] + n % size[0], at[1] + Math.floor(n / size[0])]));

describe("gridOf", () => {
  it("gives every island and every place tiles of its own", () => {
    for (const list of [grid.islands, grid.islands.flatMap(({places}) => places)]) {
      const all = list.flatMap(tiles);
      assert.equal(new Set(all).size, all.length);
    }
  });
  it("keeps the things of a place inside it and apart from each other", () => {
    for (const {places, things} of grid.islands) for (const place of places) {
      const own = things.filter(({id}) => id.startsWith(`${place.id}/`)).flatMap(tiles);
      assert.equal(new Set(own).size, own.length, place.id);
      assert.ok(own.every((tile) => tiles(place).includes(tile)), place.id);
    }
  });
  it("finds room for an island that it does not know", () => {
    const more = gridOf([...world.islands, {...world.islands[0], id: "extra"}]);
    assert.ok(more.islands.at(-1)!.at[1] + more.islands.at(-1)!.size[1] <= more.size[1]);
    assert.deepEqual(more.islands.slice(0, -1), grid.islands);
  });
});

describe("Ground", () => {
  const solid = new Set(grid.islands.flatMap(({things}) => things.filter((thing) => thing.solid)).flatMap(tiles));
  it("leads from every place through each of its exits, around what stands there", () => {
    for (const land of grid.islands) {
      const ground = new Ground(land);
      for (const place of land.places) for (const exit of place.exits) {
        const free = ground.freeIn(place.id);
        const path = ground.way(free[0], ground.freeIn(exit).at(-1)!);
        assert.ok(path, `${place.id} to ${exit}`);
        for (let n = 1; n < path.length; n++) {
          const [[ax, ay], [bx, by]] = [path[n - 1], path[n]];
          assert.ok(ax === bx || ay === by);
          for (let i = 0; i <= Math.abs(bx - ax) + Math.abs(by - ay); i++) {
            const tile: At = [ax + Math.sign(bx - ax) * i, ay + Math.sign(by - ay) * i];
            assert.ok(ground.placeAt(tile) && !solid.has(String(tile)), `${place.id} at ${tile}`);
          }
        }
      }
    }
  });
  it("lets everybody reach a seat at every table", () => {
    for (const land of grid.islands) {
      const ground = new Ground(land);
      for (const {id, kind, spots} of land.things) if (kind === "table") for (const spot of spots) assert.ok(ground.way(ground.freeIn(id.slice(0, id.lastIndexOf("/")))[0], spot), id);
    }
  });
  it("knows no way into the jail", () => {
    const ground = new Ground(grid.islands.find(({id}) => id === "gate")!);
    assert.equal(ground.way(ground.freeIn("gate/juice")[0], ground.freeIn("gate/jail")[0]), null);
  });
});
