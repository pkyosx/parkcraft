import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import {describe, it} from "node:test";
import {archipelago, carried, sightOf, siteAt} from "../archipelago.ts";
import {mapRect} from "../map.ts";

const {islands} = JSON.parse(readFileSync(new URL("../../../../internal/world/world.json", import.meta.url), "utf8"));
const opened = (count: number) => islands.map((island: {id: string}, n: number) => ({...island, closed: n >= count}));

describe("archipelago", () => {
  it("shows every open island inside the park and apart from the others", () => {
    for (const shape of [0.6, 1.6]) for (let count = 1; count <= islands.length; count++) {
      const park = archipelago(opened(count), shape), rects = park.sites.map(mapRect);
      assert.equal(rects.length, count);
      rects.forEach((a, n) => {
        assert.ok(a.x >= 0 && a.y >= 0 && a.x + a.w <= park.w && a.y + a.h <= park.h);
        for (const b of rects.slice(n + 1)) assert.ok(a.x + a.w <= b.x || b.x + b.w <= a.x || a.y + a.h <= b.y || b.y + b.h <= a.y);
      });
    }
  });
  it("finds a place for an island it does not know", () => {
    const park = archipelago([...opened(islands.length), {...islands[0], id: "new"}], 1.6);
    assert.ok(park.sites.find(({id}) => id === "new"));
  });
});

describe("sightOf", () => {
  const seen = (id: string) => sightOf(id, islands.find((island: {id: string}) => island.id === id).cells)?.id;
  it("is the arch, the football pitch, and the first table elsewhere", () => assert.deepEqual(["gate", "football", "reversi", "hearts"].map(seen), ["arch", "pitch", "lawntable", "hearttable"]));
  it("is nothing on an island without matches", () => assert.equal(seen("snow"), undefined));
});

describe("siteAt", () => {
  const {sites} = archipelago(opened(islands.length), 1.6), [gate, hearts] = ["gate", "hearts"].map((id) => sites.find((site) => site.id === id)!);
  const [a, b] = [gate, hearts].map(mapRect), y = a.y + a.h / 2, middle = (a.x + a.w + b.x) / 2;
  it("is the island in the middle of the screen, wherever the visitor came from", () => { for (const here of [undefined, "gate", "hearts"]) assert.deepEqual([a, b].map((r) => siteAt(sites, [r.x + r.w / 2, y], here)!.id), ["gate", "hearts"]); });
  it("stays with the island that the visitor comes from in the water halfway", () => assert.deepEqual(["gate", "hearts"].map((here) => siteAt(sites, [middle, y], here)!.id), ["gate", "hearts"]));
  it("passes over an island that is not open", () => assert.notEqual(siteAt(sites.map((site) => site.id === "gate" ? {...site, open: false} : site), [a.x + a.w / 2, y])!.id, "gate"));
});

describe("carried", () => {
  const without = (...closed: string[]) => archipelago(islands.map((island: {id: string}) => ({...island, closed: closed.includes(island.id)})), 1.6);
  const all = without(), camera = {x: 5000, y: 4000, k: 0.3};
  it("leaves the camera alone while the islands lie where they were", () => assert.equal(carried(camera, all, without(), "gate"), camera));
  it("stays over its island when the others make room", () => {
    const less = without("lighthouse", "reversi", "market"), [was, is] = [all, less].map(({sites}) => sites.find(({id}) => id === "gate")!);
    assert.notDeepEqual([was.x, was.y], [is.x, is.y]);
    const moved = carried(camera, all, less, "gate")!;
    assert.deepEqual([moved.x - is.x, moved.y - is.y, moved.k], [camera.x - was.x, camera.y - was.y, camera.k]);
  });
  it("needs a new place when its island is gone, and when it showed the whole park", () => {
    assert.equal(carried(camera, all, without("hearts"), "hearts"), null);
    assert.equal(carried(camera, all, without("hearts")), null);
  });
});
