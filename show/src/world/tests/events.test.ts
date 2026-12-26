import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {LASTS, going, inView, peek, seaBeside, waterNear} from "../events.ts";
import {cellRect, panorama} from "../map.ts";
import type {Cell} from "../map.ts";

const at = "2026-12-24T12:00:00Z", start = Date.parse(at);

describe("going", () => {
  it("answers the seconds since the start only while it lasts", () => {
    const passing = [{id: "meteor", at}];
    assert.deepEqual([-1, 0, 5, LASTS.meteor].map((s) => going(passing, "meteor", start + s * 1000)), [null, 0, 5, null]);
    assert.equal(going(passing, "shower", start), null);
    assert.equal(going(undefined, "meteor", start), null);
  });
  it("keeps the rain of one island from the others", () => {
    const passing = [{id: "shower", island: "gate", at}];
    assert.deepEqual(["gate", "hearts"].map((island) => going(passing, "shower", start + 1000, island)), [1, null]);
  });
});

describe("LASTS", () => {
  it("ends every event before the server forgets it, with the page 6 seconds behind and 5 between two readings", () => {
    for (const seconds of Object.values(LASTS)) assert.ok(seconds + 6 + 5 < 60);
  });
});

describe("seaBeside", () => {
  it("answers places outside every cell, for the cells by the shore", () => {
    const cells = [["wall", 0, 0], ["plaza", 1, 0], ["jail", 2, 0], ["pier", 1, 1]].map(([id, col, row]) => ({id, col, row}) as Cell);
    const [site] = panorama([{id: "gate", cells}], [], 1.6).sites;
    const places = seaBeside(site, cells, ["plaza", "jail", "pier"]);
    assert.ok(places.length >= 3 && places.some(({behind}) => behind) && places.some(({behind}) => !behind));
    for (const {at: [x, y]} of places) for (const cell of cells) { const r = cellRect(site, cell); assert.ok(x < r.x || x > r.x + r.w || y < r.y || y > r.y + r.h, cell.id); }
  });
  it("answers no place behind the arch, but one on either side of it", () => {
    const cells = [["breeze", 0, 0], ["arch", 1, 0], ["belltower", 2, 0]].map(([id, col, row]) => ({id, col, row}) as Cell);
    const [site] = panorama([{id: "gate", cells}], [], 1.6).sites;
    const behind = (id: string) => seaBeside(site, cells, [id]).filter((water) => water.behind).length;
    assert.deepEqual(["breeze", "arch", "belltower"].map(behind), [2, 0, 2]);
  });
});

describe("waterNear", () => {
  it("answers a place within the picture for every island, wide and tall", () => {
    for (const shape of [1.6, 0.5]) {
      const park = panorama(["gate", "reversi", "hearts", "lighthouse"].map((id) => ({id})), [], shape);
      for (const site of park.sites) { const [x, y] = waterNear(park, site); assert.ok(x > 0 && x < park.w && y > 0 && y < park.h); }
    }
  });
});

describe("peek", () => {
  it("comes up, stays, goes down, and comes up at the next place", () => {
    assert.deepEqual([0, 3, 6.4, 6.9, 10].map(peek), [{turn: 0, out: 0}, {turn: 0, out: 1}, {turn: 0, out: 0}, {turn: 0, out: 0}, {turn: 1, out: 1}]);
  });
});

describe("inView", () => {
  const phone = {w: 390, h: 664}, wide = {w: 1280, h: 720};
  it("keeps the octopus whole, below the header of a phone and out of the corner of the small map", () => {
    assert.ok(inView([200, 170], 60, phone, 108));
    assert.ok(!inView([200, 150], 60, phone, 108));
    assert.ok(!inView([10, 300], 60, phone, 108));
    assert.ok(inView([640, 80], 60, wide, 56));
    assert.ok(!inView([1100, 650], 60, wide, 56));
  });
});
