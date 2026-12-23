import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {cover, flight, levelOf, limit, mix, toScreen, zoomAt} from "../camera.ts";

const view = {w: 1280, h: 800};
const near = (a: number, b: number) => assert.ok(Math.abs(a - b) < 1e-6, `${a} is not ${b}`);

describe("zoomAt", () => {
  it("keeps the point under the pointer in place", () => {
    const camera = {x: 40, y: -20, k: 0.3};
    const point: [number, number] = [500, 200];
    const at = toScreen(camera, view, point);
    const after = toScreen(zoomAt(camera, view, at, 2.5), view, point);
    near(after[0], at[0]); near(after[1], at[1]);
  });
  it("stops at the closest zoom allowed", () => assert.equal(zoomAt({x: 0, y: 0, k: 1}, view, [0, 0], 10, 0.1, 2).k, 2));
});

describe("limit", () => {
  const park = {x: 0, y: 0, w: 1920, h: 1080};
  const least = cover(park, view).k;
  it("does not zoom out past the whole park", () => near(limit({x: 0, y: 0, k: 0.001}, park, view, least, 9).k, least));
  it("never shows what is beyond the edge", () => {
    const {x, y, k} = limit({x: 1e6, y: -1e6, k: 2}, park, view, least, 9);
    near(x + view.w / 2 / k, park.w); near(y - view.h / 2 / k, 0);
  });
});

describe("levelOf", () => {
  const steps = {park: 0.1, island: 0.6, cell: 1.8};
  it("answers each level at its own fit", () => assert.deepEqual([0.1, 0.6, 1.8].map((k) => levelOf(k, steps)), ["park", "island", "cell"]));
});

describe("flight", () => {
  const from = {x: 0, y: 0, k: 0.1};
  const to = {x: 900, y: 300, k: 1.5};
  it("starts and ends exactly where asked", () => { assert.deepEqual(flight(from, to, 0), from); assert.deepEqual(flight(from, to, 1), to); });
  it("never zooms the wrong way", () => {
    const scales = Array.from({length: 21}, (_, n) => flight(from, to, n / 20).k);
    assert.deepEqual(scales, [...scales].sort((a, b) => a - b));
  });
});

describe("mix", () => {
  it("keeps the camera where it is when an island comes into focus", () => {
    const park = {x: 0, y: 0, w: 1920, h: 1080}, island = {x: 100, y: 400, w: 600, h: 300};
    const camera = {x: 620, y: 500, k: 1.2};
    assert.deepEqual(limit(camera, mix(park, island, 0), view, 0.5, 9), camera);
    assert.deepEqual(mix(park, island, 1), island);
  });
});
