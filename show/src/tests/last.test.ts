import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {resultLine} from "../last.ts";

const of = (kind: string, scores: number[]) => ({match: "m", table: 1, ended_at: "", game: {kind}, players: scores.map((score, at) => ({name: `選手${at + 1}`, score, winner: score === Math.max(...scores)}))});

describe("resultLine", () => {
  it("names the team that won, not everybody in it", () => assert.equal(resultLine(of("armies", [7, 7, 7, 7, 7, 4, 4, 4, 4, 4])), "上一場：珊瑚隊 獲勝"));
  it("names everybody who shares the win in a game without teams", () => assert.equal(resultLine(of("ninetynine", [3, 3, 1, 0])), "上一場：選手1、選手2 並列第一"));
});
