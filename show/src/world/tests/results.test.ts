import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {outcome, settled, tieRule} from "../results.ts";
import type {Result} from "../results.ts";

const ended = (match: string, second: number): Result => ({match, ended_at: new Date(second * 1000).toISOString(), game: {kind: "reversi", title: "黑白棋"}, players: []});

describe("settled", () => {
  it("keeps a result back until the viewers, who are behind, have seen the end", () => {
    const live = {delay_ms: 5000, recent: [ended("new", 98), ended("old", 95)]};
    assert.deepEqual(settled({...live, now: new Date(100000).toISOString()}).map(({match}) => match), ["old"]);
    assert.deepEqual(settled({...live, now: new Date(103000).toISOString()}).map(({match}) => match), ["new", "old"]);
  });
  it("is empty when nothing was played", () => assert.deepEqual(settled({now: new Date(0).toISOString(), delay_ms: 0}), []));
});

describe("outcome", () => {
  it("says who won and what the score counts", () => assert.deepEqual([
    outcome({id: "a", name: "北風", score: 40, winner: true}, "reversi"), outcome({id: "b", name: "貝殼", score: 0, winner: false}, "hearts"), outcome({id: "c", name: "薄荷", score: 3, winner: true}, "ninetynine")],
    ["勝 北風 40 顆", "貝殼 0 分", "勝 薄荷 撐過 3 人"]));
  it("shows a score of an unknown game as it is", () => assert.equal(outcome({id: "a", name: "北風", score: 7}, "liar"), "北風 7"));
});

describe("tieRule", () => {
  const hearts = (...players: [number, boolean][]) => tieRule({game: {kind: "hearts", title: "傷心小棧"}, players: players.map(([score, winner], n) => ({id: `${n}`, name: `${n}`, score, winner}))});
  it("explains why one of two with the same score won", () => assert.equal(hearts([8, false], [0, false], [18, false], [0, true]), "同分時，收下較多墩的人勝"));
  it("says nothing when both won, or when nobody else has that score", () => assert.deepEqual([hearts([6, false], [0, true], [0, true], [20, false]), hearts([19, false], [0, true], [5, false], [2, false])], [undefined, undefined]));
});
