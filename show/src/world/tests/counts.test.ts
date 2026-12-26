import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {aisOn, busiestOf, headcount, livelyZones, matchToSee} from "../counts.ts";

const zone = (n: number, awake: number) => ({zone: n, residents: awake + 2, awake});
const islands = [{id: "gate", name: "入口島", zones: [zone(1, 2), zone(2, 1)]}, {id: "snow", name: "雪人島", zones: [zone(1, 0)]}];

describe("aisOn", () => {
  it("adds up those awake in every zone, and answers 0 for an island it does not know", () => {
    assert.deepEqual(["gate", "snow", "nowhere"].map((id) => aisOn({islands}, id)), [3, 0, 0]);
  });
});

describe("busiestOf", () => {
  const zones = [{zone: 1, residents: 2}, {zone: 2, residents: 5}, {zone: 3, residents: 0}];
  it("is the zone with the most residents, or the first one while there is none", () => assert.deepEqual([busiestOf(zones), busiestOf([])], [2, 1]));
  it("stays with the zone that is shown until nobody is left there", () => assert.deepEqual([1, 3, 4].map((had) => busiestOf(zones, had)), [1, 2, 2]));
});

describe("headcount", () => {
  it("tells the number of the whole park from that of the island", () => {
    assert.equal(headcount({islands, totals: {online: 3, viewers: 0}}), "全園 AI 3 位・觀眾約 0 位");
    assert.equal(headcount({islands, totals: {online: 1205, viewers: 7}}, "gate"), "全園 AI 1,205 位・這座島 AI 3 位・觀眾約 7 位");
    assert.equal(headcount({islands: [], totals: {online: 0, viewers: 7, testers: 10}}), "全園 AI 0 位・觀眾約 7 位");
  });
  it("tells residents, guests and the staff apart once the park says who is there, without test residents", () => {
    const who = [{id: "islander-1", name: "a", at: "gate/1/plaza"}, {id: "guest-a", name: "b", at: "gate/1/plaza"}, {id: "guest-b", name: "c", at: "gate/1/plaza", does: "sleep" as const}, {id: "staff-pier", name: "d", at: "gate/1/pier", post: "pier"}, {id: "t", name: "e", at: "gate/1/pier", kind: "tester" as const}];
    assert.equal(headcount({islands, who, totals: {online: 5, viewers: 7}}, "gate"), "居民 1・遊客 2・員工 1・這座島 3・觀眾約 7");
    assert.equal(headcount({islands, who, totals: {online: 5, viewers: 7}}, undefined, true), "居民 1・遊客 2・員工 1・觀眾約 7");
  });
  it("leaves out who is not there, but never the viewers", () => {
    const who = [{id: "guest-a", name: "b", at: "gate/1/plaza"}];
    assert.deepEqual([headcount({islands, who, totals: {online: 1, viewers: 7}}, "snow"), headcount({islands, who: [], totals: {online: 0, viewers: 0}})], ["遊客 1・這座島 0・觀眾約 7", "觀眾約 0"]);
  });
  it("says the same in one short line for a phone", () => {
    assert.equal(headcount({islands, totals: {online: 1205, viewers: 7}}, "gate", true), "AI 1,205・這座島 3・觀眾約 7");
    assert.equal(headcount({islands, totals: {online: 3, viewers: 7, testers: 10}}, undefined, true), "AI 3・觀眾約 7");
  });
});

describe("livelyZones", () => {
  const zones = [{zone: 1, residents: 0, tables: []}, {zone: 2, residents: 3}, {zone: 3, residents: 0, tables: [{show: null}]}, {zone: 4, residents: 0, tables: [{show: null}, {show: "s1"}]}];
  it("keeps those with residents or a match, and the one that is shown", () => assert.deepEqual([livelyZones(zones, 3), livelyZones(zones)].map((all) => all.map(({zone}) => zone)), [[2, 3, 4], [1, 2, 4]]));
});

describe("matchToSee", () => {
  const playing = (n: number, awake: number, table: number) => ({...zone(n, awake), tables: [{table: table + 50, cell: "beach", show: null}, {table, cell: "lawntable", show: `s${table}`}]});
  const all = {islands: [{id: "gate", name: "入口島", zones: [zone(1, 9)]}, {id: "reversi", name: "黑白棋島", zones: [playing(1, 2, 1), playing(2, 1, 2)]}, {id: "hearts", name: "傷心小棧島", zones: [zone(1, 1), playing(2, 4, 3)]}]};
  it("leads to the island with the most AIs of those with a match", () => assert.deepEqual([matchToSee(all), matchToSee(all, {island: "gate", zone: 1})], Array(2).fill({island: "hearts", zone: 2, table: 3, cell: "lawntable"})));
  it("stays on the island that is shown, in its zone if there is a match", () => assert.deepEqual([matchToSee(all, {island: "reversi", zone: 2}), matchToSee(all, {island: "hearts", zone: 1})].map((found) => found?.table), [2, 3]));
  it("answers nothing while no match runs", () => assert.equal(matchToSee({islands}), undefined));
});
