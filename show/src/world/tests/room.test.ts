import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import {describe, it} from "node:test";
import {HANGS, TAIL, bestSpot, faceOf, firstFree, freePlace, inSight, overlap, placeAt, placesAround, placesLow, placesWithin, tailOf} from "../room.ts";
import type {Box, Try} from "../room.ts";
import {SMALL} from "../signs.ts";

const speaker = {x: 400, y: 400, size: 100}, bubble = {w: 160, h: 50}, view = {x: 0, y: 0, w: 800, h: 600};
const places = placesAround(speaker, bubble);
const find = (firm: Box[], soft: Box[] = [], now?: number, inside = view) => { const n = freePlace(places, bubble, firm, soft, inside, now); return n === null ? null : places[n]; };

describe("placesAround", () => {
  it("has a tail of at most 40 pixels everywhere, for small and large residents", () => {
    for (const size of [30, 100, 300]) for (const place of placesAround({...speaker, size}, bubble)) assert.ok(tailOf(place) <= TAIL);
  });
  it("goes along with a speaker who walks", () => {
    const moved = placesAround({...speaker, x: 430, y: 410}, bubble);
    assert.deepEqual(moved.map(({x, y}, n) => [Math.round(x - places[n].x), Math.round(y - places[n].y)]), places.map(() => [30, 10]));
  });
});

describe("placesLow", () => {
  it("leaves the face of the speaker free, with a tail of at most 40 pixels", () => {
    for (const size of [30, 100, 300]) for (const place of placesLow({...speaker, size}, bubble)) {
      assert.ok(tailOf(place) <= TAIL);
      assert.equal(overlap({...place, ...bubble}, faceOf({...speaker, size})), 0);
    }
  });
  it("starts below the name under the feet", () => assert.ok(placesLow({...speaker, foot: 420}, bubble)[0].y > 420));
});

describe("placesWithin", () => {
  it("has a place that leaves the face free wherever in the view the face is, on a phone and on a desktop", () => {
    for (const inside of [{x: 8, y: 100, w: 374, h: 556}, {x: 8, y: 80, w: 1424, h: 812}]) for (const size of [30, 100, 300]) for (const across of [0, 0.1, 0.5, 0.9, 1]) for (const down of [0, 0.1, 0.5, 0.9, 1]) {
      const one = {x: inside.x + across * inside.w, y: inside.y + down * inside.h + size * 0.63, size}, there = placesWithin(one, bubble, inside);
      const at = freePlace(there, bubble, [faceOf(one)], [], inside);
      assert.ok(at !== null, `${size} at ${across}, ${down}`);
      assert.ok(tailOf(there[at]) <= TAIL);
    }
  });
});

describe("inSight", () => {
  it("is true as long as the middle of the face is in the view, even when the feet are not", () => {
    assert.ok(inSight({x: 400, y: 640, size: 100}, view));
    assert.ok(!inSight({x: 400, y: 680, size: 100}, view));
    assert.ok(!inSight({x: -5, y: 400, size: 100}, view));
  });
});

describe("freePlace", () => {
  it("takes the place right above the head when nothing is in the way", () => assert.equal(find([]), places[0]));
  it("moves aside for something firm above the head", () => {
    const {x} = find([{x: 330, y: 200, w: 40, h: 110}])!;
    assert.ok(x >= 370);
  });
  it("goes beside the head when there is no room above", () => {
    const {root, tip} = find([{x: 0, y: 0, w: 800, h: 312}])!;
    assert.equal(root[1], tip[1]);
  });
  it("covers scenery rather than nothing being said, but as little as possible", () => {
    assert.ok(find([], [{...view, weight: 2}]));
    assert.ok(find([], [{x: 300, y: 200, w: 100, h: 110, weight: 2}])!.x >= 380);
  });
  it("answers null when something firm is everywhere around", () => assert.equal(find([{x: 200, y: 200, w: 400, h: 200}]), null));
  it("stays in the view", () => {
    const inside = {x: 350, y: 0, w: 450, h: 600};
    assert.ok(find([], [], undefined, inside)!.x >= 350);
  });
  it("goes beside the speaker below an announcement that leaves no room above the head", () => {
    const {x, y, root, tip} = find([], [], undefined, {x: 0, y: 320, w: 800, h: 280})!;
    assert.ok(y >= 320 && root[1] === tip[1] && (x >= 422 || x + bubble.w <= 378));
  });
  it("keeps its place as long as that is free", () => {
    assert.equal(find([], [], 9), places[9]);
    assert.notEqual(find([{...places[9], ...bubble}], [], 9), places[9]);
  });
});

describe("firstFree", () => {
  const short = {w: 160, h: 30}, wall = [{x: 0, y: 0, w: 800, h: 600}];
  const over = (size: Try["size"], firm: Box[]): Try => ({size, places: () => placesAround(speaker, size), firm, soft: []});
  it("takes the first try that has a free place", () => {
    const tries = [over(bubble, wall), over(short, [])];
    assert.equal(placeAt(tries, firstFree(tries, view)!)!.one, tries[1]);
  });
  it("answers null when no try has one", () => assert.equal(firstFree([over(bubble, wall), over(short, wall)], view), null));
  it("keeps the place of a bubble, and does not let it grow when that is taken", () => {
    const now = firstFree([over(bubble, wall), over(short, [])], view)!;
    assert.equal(firstFree([over(bubble, []), over(short, [])], view, now), now);
    assert.equal(firstFree([over(bubble, []), over(short, wall)], view, now), null);
  });
  it("searches again when the try of the bubble is gone", () => {
    const now = firstFree([over(bubble, wall), over(short, [])], view)!;
    assert.equal(firstFree([over(bubble, [])], view, now), 0);
  });
});

describe("bestSpot", () => {
  it("hangs the name of the square where it covers neither of the small snowmen, on phones and on wide screens", () => {
    const {clear} = JSON.parse(readFileSync(new URL("../../../../web/art/cells.json", import.meta.url), "utf8")), {snowmen} = SMALL.snow;
    for (const u of [0.73, 0.79, 1, 1.4]) {
      const boxes = (all: number[][], weight: number, down = 0) => all.map(([x, y, w, h]): Box => ({x: x * u, y: (y + down) * u, w: w * u, h: h * u, weight})), name = {w: 80, h: 30}, small = boxes(snowmen, 8);
      const spots = HANGS.map(([side, down]) => ({x: side * u - name.w / 2, y: (down - 230) * u, far: Math.abs(side) + down}));
      const {x, y} = spots[bestSpot(name, spots, [...small, ...boxes(clear.snow.snowmen, 2), ...boxes(clear.snow.pier, 2, 235)])];
      assert.deepEqual(small.map((one) => overlap({x, y, ...name}, one)), [0, 0], `at ${u}`);
    }
  });
});
