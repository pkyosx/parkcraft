// The line about the match before, in show/: node --experimental-strip-types --test checks/last.test.ts
import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {lastBefore, resultLine} from "../src/last.ts";
import type {Result} from "../src/last.ts";

const HOLD = 20000;
const ended = (match: string, second: number, table = 1, kind = "reversi"): Result => ({match, table, ended_at: new Date(second * 1000).toISOString(), game: {kind}, players: []});
const line = (kind: string, ...players: [string, number, boolean][]) => resultLine({...ended("m", 0, 1, kind), players: players.map(([name, score, winner]) => ({name, score, winner}))});

describe("lastBefore", () => {
  const next = {table: 1, game: {kind: "reversi"}};
  const found = (recent: Result[], second: number) => lastBefore(next, recent, second * 1000, HOLD)?.match;
  it("tells nothing before the picture has shown the end", () => {
    // The server lists a result once its own clock is past the end by the delay, so the page can have it early.
    for (const second of [90, 99, 100, 109]) assert.equal(found([ended("a", 100)], second), undefined);
    assert.equal(found([ended("a", 100)], 100 + HOLD / 1000), "a");
  });
  it("does not pass an older match off as the last one", () => assert.equal(found([ended("new", 100), ended("old", 10)], 101), undefined));
  it("takes the same table, then the same game, never another game", () => {
    assert.equal(found([ended("cards", 60, 3, "hearts"), ended("other", 50, 4), ended("same", 40)], 200), "same");
    assert.equal(found([ended("cards", 60, 3, "hearts"), ended("other", 50, 4)], 200), "other");
    assert.equal(found([ended("cards", 60, 1, "hearts")], 200), undefined);
  });
});

describe("resultLine", () => {
  it("reversi", () => {
    assert.equal(line("reversi", ["海獺", 59, true], ["限制派", 5, false]), "上一場：海獺 59：5 勝 限制派");
    assert.equal(line("reversi", ["限制派", 5, false], ["海獺", 59, true]), "上一場：海獺 59：5 勝 限制派");
    assert.equal(line("reversi", ["海獺", 32, false], ["限制派", 32, false]), "上一場：海獺 和 限制派 32：32 平手");
  });
  it("hearts, where the lowest wins", () => {
    assert.equal(line("hearts", ["甲", 13, false], ["乙", 3, true], ["丙", 4, false], ["丁", 6, false]), "上一場：乙 3 分獲勝（分數最少的贏）");
    assert.equal(line("hearts", ["甲", 0, true], ["乙", 0, true], ["丙", 20, false], ["丁", 6, false]), "上一場：甲、乙 0 分並列第一（分數最少的贏）");
    assert.equal(line("hearts", ["甲", 0, true], ["乙", 0, false], ["丙", 20, false], ["丁", 6, false]), "上一場：甲 0 分獲勝（同分時，收下較多墩的人勝）");
  });
  it("ninetynine", () => {
    assert.equal(line("ninetynine", ["甲", 0, false], ["乙", 3, true], ["丙", 1, false], ["丁", 2, false]), "上一場：乙 撐到最後，獲勝");
    assert.equal(line("ninetynine", ["甲", 2, true], ["乙", 2, true], ["丙", 1, false], ["丁", 0, false]), "上一場：甲、乙 並列第一");
  });
  it("a game nobody knows yet", () => assert.equal(line("liar", ["甲", 1, true], ["乙", 0, false]), "上一場：甲 獲勝"));
});
