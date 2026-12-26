import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import {describe, it} from "node:test";
import {LANES, along, way} from "../way.ts";
import {STANDING} from "../places.ts";

/** Where a table and its two players are, in a cell. */
const TABLE = {left: -150, right: 150, top: -150, bottom: -30};
const inside = ([x, y]: number[], col: number, row: number) => { const dx = x - (col + 0.5) * 425; const dy = y - (row + 1) * 235; return dx > TABLE.left && dx < TABLE.right && dy > TABLE.top && dy < TABLE.bottom; };
const sides = STANDING.filter(({x, y}) => Math.abs(x) > 155 || y > -30);

describe("way", () => {
  it("goes around the table of the cells it passes", () => {
    for (const [col, row] of [[0, 1], [2, 1], [1, 0], [1, 2], [0, 0]]) for (const a of sides) for (const b of sides) {
      for (let lane = 0; lane < LANES; lane++) {
      const points = way({col: 1, row: 1, ...a}, {col, row, ...b}, lane);
      for (let n = 0; n <= 60; n++) { const {at} = along(points, n / 60); assert.ok(!inside(at, 1, 1) && !inside(at, col, row), `${a.x},${a.y} to ${b.x},${b.y} in ${col}/${row}`); }
    }
    }
  });
  it("stays in front of the police station", () => {
    const {seats, clear} = JSON.parse(readFileSync(new URL("../../../../web/art/cells.json", import.meta.url), "utf8"));
    const [[left, top, wide, high]] = clear.gate.police;
    assert.ok(seats.gate.police.length >= 8);
    for (const a of seats.gate.belltower) for (const b of seats.gate.police) for (let lane = 0; lane < LANES; lane++) for (const points of [way({col: 2, row: 0, ...a}, {col: 3, row: 0, ...b}, lane), way({col: 3, row: 0, ...b}, {col: 2, row: 0, ...a}, lane)]) for (let n = 0; n <= 60; n++) {
      const [x, y] = along(points, n / 60).at, [dx, dy] = [x - 3.5 * 425, y - 235];
      assert.ok(!(dx > left && dx < left + wide && dy > top && dy < top + high), `${a.x},${a.y} to ${b.x},${b.y}`);
    }
  });
});

describe("way at a pier", () => {
  const boards = ([x, y]: number[]) => x >= -196 && x <= 235 && y >= -250 && y <= -46;
  it("stays on the boards", () => {
    const pier = {id: "pier", col: 0, row: 2, x: -38, y: -70};
    for (const other of [{col: 0, row: 1, x: 158, y: -9}, {col: 1, row: 2, x: -168, y: -16}]) for (const points of [way(pier, other), way(other, pier)]) for (let n = 0; n <= 60; n++) {
      const [x, y] = along(points, n / 60).at;
      const [dx, dy] = [x - 212.5, y - 705];
      if (dy > -225 && dx < 205) assert.ok(boards([dx, dy]), `${dx},${dy}`);
    }
  });
});

describe("way in the square of the snowmen", () => {
  it("passes above the sign of the ferry on the way to and from every cell but the pier", () => {
    const {seats, clear} = JSON.parse(readFileSync(new URL("../../../../web/art/cells.json", import.meta.url), "utf8")), [[left, top, wide]] = clear.snow.pier;
    for (const a of seats.snow.snowmen) for (const [id, col, row] of [["pines", 0, 0], ["rink", 1, 1]] as const) for (const b of seats.snow[id]) for (let lane = 0; lane < LANES; lane++) {
      const from = {id: "snowmen", col: 0, row: 1, ...a}, to = {id, col, row, ...b};
      for (const points of [way(from, to, lane), way(to, from, lane)]) for (let n = 0; n <= 60; n++) {
        const [x, y] = along(points, n / 60).at, [dx, dy] = [x - 212.5, y - 470];
        assert.ok(dx <= left || dx >= left + wide || dy <= top + 235, `${id} ${dx},${dy}`);
      }
    }
  });
});

describe("along", () => {
  const points = way({col: 0, row: 0, x: -168, y: -16}, {col: 1, row: 0, x: 38, y: -8});
  it("starts and ends at the two places", () => { assert.deepEqual(along(points, 0).at, points[0]); assert.deepEqual(along(points, 1).at.map(Math.round), points[points.length - 1].map(Math.round)); });
  it("looks where it goes", () => { assert.equal(along(points, 0.5).left, false); assert.equal(along([...points].reverse(), 0.5).left, true); });
});
