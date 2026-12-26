import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {around, clear, closeTo, cover, fit, flight, freeOf, levelOf, limit, liveliest, mix, reveal, roam, seen, toScreen, widen, withWhole, zoomAt} from "../camera.ts";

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

describe("freeOf", () => {
  const phone = {w: 360, h: 640}, text = {x: 12, y: 400, w: 270, h: 228};
  it("ends at the text of a cell on a phone, and at the edge of the screen without one", () => assert.deepEqual([freeOf(phone, 96, [text]), freeOf(phone, 184, [])], [{x: 0, y: 96, w: 360, h: 304}, {x: 0, y: 184, w: 360, h: 456}]));
  it("begins below a list that hangs from the header", () => assert.deepEqual(freeOf(phone, 160, [{x: 12, y: 168, w: 336, h: 140}]), {x: 0, y: 308, w: 360, h: 332}));
  it("keeps the whole height where the map goes on beside the text", () => assert.deepEqual(freeOf(view, 60, [{x: 12, y: 500, w: 300, h: 288}]), {x: 0, y: 60, w: 1280, h: 740}));
  it("keeps the whole height when hardly anything would be left", () => assert.deepEqual(freeOf(phone, 96, [{x: 12, y: 110, w: 336, h: 520}]), {x: 0, y: 96, w: 360, h: 544}));
});

describe("closeTo", () => {
  const camera = {x: 500, y: 400, k: 1}, screen = {w: 1000, h: 800}, area = {x: 0, y: 100, w: 1000, h: 700};
  it("leaves out the empty sea and keeps some room around the islands", () => assert.deepEqual(closeTo([{x: 200, y: 200, w: 100, h: 100}, {x: 400, y: 300, w: 100, h: 100}], camera, screen, area), {x: 182, y: 182, w: 336, h: 236}));
  it("does not reach beyond the free part", () => assert.deepEqual(closeTo([{x: 0, y: 100, w: 500, h: 200}], camera, screen, area), {x: 0, y: 100, w: 530, h: 230}));
  it("is the free part when an island reaches out of it, or without any", () => assert.deepEqual([closeTo([{x: 900, y: 200, w: 200, h: 100}], camera, screen, area), closeTo([], camera, screen, area)], [area, area]));
});

describe("withWhole", () => {
  const phone = {w: 360, h: 640}, area = {x: 0, y: 100, w: 360, h: 300};
  it("goes up and down for those who would be cut off", () => assert.deepEqual(withWhole(area, [{x: 100, y: 150, size: 100}, {x: 200, y: 410, size: 100}], phone), {x: 0, y: 64, w: 360, h: 368}));
  it("leaves out those of whom less than half is in it, and those beside it", () => assert.deepEqual(withWhole(area, [{x: 100, y: 120, size: 100}, {x: 200, y: 460, size: 100}, {x: 500, y: 150, size: 100}], phone), area));
  it("ends at the edge of the screen", () => assert.deepEqual(withWhole({...area, y: 20}, [{x: 100, y: 65, size: 100}], phone), {x: 0, y: 0, w: 360, h: 320}));
});

describe("widen", () => {
  const shape = 1504 / 972, views = {park: 0.2, island: 0.7, cell: 2.4};
  const areas = {phone: {view: {w: 360, h: 640}, area: {x: 0, y: 96, w: 360, h: 304}}, long: {view: {w: 390, h: 844}, area: {x: 0, y: 184, w: 390, h: 660}}, desktop: {view, area: {x: 0, y: 60, w: 1280, h: 740}}, wide: {view: {w: 2560, h: 900}, area: {x: 0, y: 60, w: 2560, h: 840}}};
  for (const [level, k] of Object.entries(views)) for (const [screen, {view, area}] of Object.entries(areas)) it(`has all that is free on a ${screen} screen in the smallest picture of its shape, ${level}`, () => {
    const camera = {x: 700, y: 300, k}, made = widen(camera, view, area, shape), all = seen(made.camera, made.view), free = {x: camera.x - view.w / 2 / k, y: camera.y + (area.y - view.h / 2) / k, w: area.w / k, h: area.h / k};
    near(made.view.w / made.view.h, shape);
    near(made.camera.k, k);
    near(Math.min(all.w - free.w, all.h - free.h), 0);
    near(all.x + all.w / 2, free.x + free.w / 2);
    near(all.y + all.h, free.y + free.h);
  });
  it("can have as much more above as below", () => {
    const camera = {x: 700, y: 300, k: 0.2}, area = {x: 100, y: 300, w: 1000, h: 200}, all = seen(widen(camera, view, area, shape, true).camera, widen(camera, view, area, shape, true).view);
    near(all.y + all.h / 2, camera.y + (area.y + area.h / 2 - view.h / 2) / camera.k);
  });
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

describe("around", () => {
  const area = {x: 10, y: 20, w: 100, h: 50};
  it("leaves an area alone that the camera is over", () => assert.deepEqual(around(area, {x: 60, y: 40}), area));
  it("reaches to a camera beside it", () => assert.deepEqual([around(area, {x: 0, y: 40}), around(area, {x: 150, y: 90})], [{x: 0, y: 20, w: 110, h: 50}, {x: 10, y: 20, w: 140, h: 70}]));
});

describe("roam", () => {
  const park = {x: 0, y: 0, w: 1920, h: 1080}, island = {x: 700, y: 0, w: 400, h: 300}, middle = [900, 150] as const;
  const screens = [{w: 390, h: 664}, {w: 1280, h: 720}, {w: 3220, h: 1796}];
  it("brings an island at the edge to the middle on every screen, at every scale from a little above the whole park", () => {
    for (const view of screens) for (const area of [park, island]) for (const factor of [1.5, 3, 12]) {
      const least = fit(park, view).k, {x, y} = roam({x: middle[0], y: middle[1], k: least * factor}, area, view, least, 99);
      near(x, middle[0]); near(y, middle[1]);
    }
  });
  it("keeps the middle of the screen over the area", () => { const {x, y} = roam({x: 1e6, y: -1e6, k: 5}, park, screens[1], 0.1, 9); assert.deepEqual([x, y], [1920, 0]); });
  it("shows the whole park in the middle when zoomed out to the end", () => { const view = screens[1], least = fit(park, view).k, {x, y} = roam({x: 0, y: 0, k: 0.001}, park, view, least, 9); near(x, 960); near(y, 540); });
  it("does not move what it has let through once", () => { const view = screens[1], least = fit(park, view).k, once = roam({x: 0, y: 0, k: least * 1.2}, park, view, least, 9); assert.deepEqual(roam(once, park, view, least, 9), once); });
});

describe("clear", () => {
  const left = (area: {x: number; w: number}) => { const camera = clear({x: 0, y: 0, k: 2}, {...area, y: 0, h: 10}, view, 300); return toScreen(camera, view, [area.x, 0])[0]; };
  it("moves what is under the left side next to it", () => near(left({x: -220, w: 400}), 300));
  it("leaves alone what is next to it already", () => near(left({x: -100, w: 200}), 440));
  it("keeps the other side on the screen", () => near(left({x: -260, w: 520}), 240));
  it("does not move what is wider than the screen", () => near(left({x: -330, w: 700}), -20));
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

describe("liveliest", () => {
  const at = (...all: [number, number][]) => all.map(([x, weight]) => ({x, weight}));
  it("shows the most residents, and the awake before one asleep", () => assert.deepEqual([liveliest(at([0, 2], [100, 2], [110, 2]), 20, 0), liveliest(at([0, 1], [100, 2]), 20, 0)], [100, 100]));
  it("stays near the middle when both sides are the same", () => assert.equal(liveliest(at([0, 2], [100, 2]), 20, 80), 100));
  it("has nowhere to go on an empty island", () => assert.equal(liveliest([], 20, 80), null));
});

describe("reveal", () => {
  const camera = {x: 100, y: 100, k: 2}, phone = {w: 390, h: 664}, box = {x: 150, y: 200, w: 60, h: 120};
  it("leaves the camera alone while the box can be seen", () => assert.deepEqual(reveal(camera, phone, box, 110, 380), camera));
  it("moves just so far that the box ends above the lower limit, or begins below the upper one", () => assert.deepEqual([reveal(camera, phone, {...box, y: 300}, 110, 380), reveal(camera, phone, {...box, y: 90}, 110, 380)].map(({y}) => y), [120, 90]));
  it("keeps the lower part of a box that is too tall", () => near(toScreen(reveal(camera, phone, {...box, y: 0, h: 400}, 110, 380), phone, [100, 100])[1] - 332 + 400, 380));
  it("brings in a box that reaches over the side", () => assert.deepEqual([-20, 360].map((x) => reveal(camera, phone, {...box, x}, 110, 380).x), [90, 115]));
});
