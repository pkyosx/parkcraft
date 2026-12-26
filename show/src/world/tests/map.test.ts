import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import {describe, it} from "node:test";
import {meets} from "../camera.ts";
import {cellRect, mapRect, panorama} from "../map.ts";
import type {Rect} from "../map.ts";

const world = JSON.parse(readFileSync(process.env.WORLD ?? new URL("../../../../internal/world/world.json", import.meta.url), "utf8"));
const within = (a: Rect, w: number, h: number) => a.x >= 0 && a.y >= 0 && a.x + a.w <= w && a.y + a.h <= h;

describe("panorama", () => {
  it("shows every island once, with those still being built closed", () => {
    const {sites} = panorama(world.islands, world.coming_soon, 1.6);
    assert.deepEqual(sites.map(({id, open}) => [id, open]), [...world.islands.map(({id}: {id: string}) => [id, true]), ...world.coming_soon.map(({id}: {id: string}) => [id, false])]);
  });
  it("keeps an island closed until the server opens it", () => {
    const open = (closed: boolean) => panorama([{...world.islands[0], closed}], [], 1.6).sites[0].open;
    assert.deepEqual([open(true), open(false)], [false, true]);
  });
  it("finds a place for islands that were added to the data", () => {
    const more = [1, 2, 3, 4, 5].map((n) => ({...world.islands[0], id: `new-${n}`}));
    for (const shape of [1.6, 0.5]) {
      const {w, h, sites} = panorama([...world.islands, ...more], world.coming_soon, shape);
      assert.equal(new Set(sites.map(({x, y}) => `${x},${y}`)).size, world.islands.length + 5 + world.coming_soon.length);
      sites.forEach(({x, y}) => assert.ok(x > 0 && x < w && y > 0 && y < h));
    }
  });
});

describe("cellRect", () => {
  it("gives every cell a place of their own inside the map of their island", () => {
    const {sites} = panorama(world.islands, world.coming_soon, 1.6);
    const cells: Record<string, number> = {};
    for (const island of world.islands) {
      const site = sites.find(({id}) => id === island.id)!;
      const rects: Rect[] = island.cells.map((cell: any) => cellRect(site, cell));
      const map = mapRect(site);
      cells[island.id] = rects.length;
      rects.forEach((a, n) => {
        assert.ok(within({...a, x: a.x - map.x, y: a.y - map.y}, map.w, map.h));
        rects.slice(n + 1).forEach((b) => assert.ok(!meets({x: a.x + 0.1, y: a.y + 0.1, w: a.w - 0.2, h: a.h - 0.2}, b)));
      });
    }
    assert.deepEqual(cells, Object.fromEntries(world.islands.map(({id}: {id: string}) => [id, id === "gate" ? 11 : 10])));
  });
});
