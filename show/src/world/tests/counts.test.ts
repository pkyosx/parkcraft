import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {aisOn, headcount} from "../counts.ts";

const zone = (n: number, awake: number) => ({zone: n, residents: awake + 2, awake});
const islands = [{id: "gate", name: "入口島", zones: [zone(1, 2), zone(2, 1)]}, {id: "snow", name: "雪人島", zones: [zone(1, 0)]}];

describe("aisOn", () => {
  it("adds up those awake in every zone, and answers 0 for an island it does not know", () => {
    assert.deepEqual(["gate", "snow", "nowhere"].map((id) => aisOn({islands}, id)), [3, 0, 0]);
  });
});

describe("headcount", () => {
  it("tells how many are on the islands only when that is another number", () => {
    assert.equal(headcount({islands, totals: {online: 3, viewers: 0}}), "AI 3 位・觀眾約 0 位");
    assert.equal(headcount({islands, totals: {online: 1205, viewers: 7}}), "AI 1,205 位（島上 3 位）・觀眾約 7 位");
  });
});
