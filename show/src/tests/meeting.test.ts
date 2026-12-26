import assert from "node:assert/strict";
import {test} from "node:test";
import {meetingLine} from "../meeting.ts";

const never = {together: {matches: 0, wins: [], draws: 0}};
const seats = (...houses: boolean[]) => houses.map((house, at) => ({name: "甲乙丙丁"[at], house}));

test("only players with an entrant among them are told that they meet for the first time", () => {
  for (const [players, line] of [
    [seats(true, true), "甲 對上 乙，今天看誰的！"],
    [seats(true, false), "甲 和 乙 第一次在現場賽碰面！"],
    [seats(true, true, true, true), "這幾位今天同桌，誰會先認識誰的厲害？"],
    [seats(true, true, false, true), "這幾位第一次在現場賽同桌，誰會先認識誰的厲害？"],
  ] as const) assert.equal(meetingLine(never, [...players]), line);
});

test("those who have met are told of the last time", () => {
  const last = {match: "m", winners: [2], versions: [1, 1]};
  assert.equal(meetingLine({together: {matches: 1, wins: [0, 1], draws: 0, last}}, seats(true, false)), "上次 乙 贏了，甲 今天要討回來！");
});
