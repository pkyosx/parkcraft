import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {against, ahead} from "../coming.ts";
import type {Coming} from "../coming.ts";

const at = (second: number) => new Date(second * 1000).toISOString();
const match = (show: string, second: number, ...names: string[]): Coming => ({show, table: 1, starts_at: at(second), game: {kind: "reversi", title: "黑白棋"}, players: names.map((name) => ({id: name, name}))});

describe("ahead", () => {
  it("lists what has not begun, the next one first", () => assert.deepEqual(ahead({now: at(100), schedule: [match("late", 300), match("begun", 90), match("soon", 130)]}).map(({show}) => show), ["soon", "late"]));
  it("is empty when the server has nothing planned", () => assert.deepEqual([ahead({now: at(0), schedule: null}), ahead({now: at(0)})], [[], []]));
});

describe("against", () => {
  it("sets two players against each other and lists more", () => assert.deepEqual([against(match("a", 0, "北風", "貝殼")), against(match("b", 0, "北風", "貝殼", "薄荷"))], ["北風 對 貝殼", "北風、貝殼、薄荷"]));
});
