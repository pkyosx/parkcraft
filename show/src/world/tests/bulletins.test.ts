import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {current, found, partsOf, whenOf} from "../bulletins.ts";
import type {Named} from "../bulletins.ts";

const now = Date.parse("2026-12-26T12:00:00Z"), at = (minutes: number) => new Date(now + minutes * 60000).toISOString();
const who = (from: number, to: number, id = "a"): Named => ({id, is: "here", at: "gate/1/pier", from, to});

describe("current", () => {
  it("leaves out what is over, and keeps the order", () => {
    const one = (id: string, ends: number) => ({id, text: id, starts: at(-60), ends: at(ends)});
    assert.deepEqual(current([one("b", 5), one("over", 0), one("a", 1)], now).map(({id}) => id), ["b", "a"]);
    assert.deepEqual(current(undefined, now), []);
  });
});

describe("found", () => {
  const gone: Named = {id: "a", is: "away", from: 0, to: 2}, held = (kind: "detained" | "sentenced", id = "a") => [{id, at: "gate/1/jail", held: {kind, rule: "override"}}];
  it("leads to the cottage only for whoever was found guilty", () => {
    assert.deepEqual(found(gone, held("sentenced")), {...gone, is: "jailed", at: "gate/1/jail"});
    for (const everybody of [undefined, [], held("detained"), held("sentenced", "b"), [{id: "a", at: "gate/1/plaza"}]]) assert.deepEqual(found(gone, everybody), gone);
  });
  it("leaves those who are in the park where they are", () => assert.deepEqual(found(who(0, 2), held("sentenced")), who(0, 2)));
});

describe("whenOf", () => {
  it("counts down to the start, then tells that it is on", () => assert.deepEqual([90, 60, 59.5, 10, 0.2, 0, -5].map((minutes) => whenOf({starts: at(minutes)}, now)), ["2 小時後", "1 小時後", "1 小時後", "10 分鐘後", "1 分鐘後", "進行中", "進行中"]));
  it("tells no time for what has happened", () => assert.equal(whenOf({starts: at(-5), news: true}, now), null));
});

describe("partsOf", () => {
  const text = "今天的第一名：露珠、月牙";
  it("cuts the names out of the text", () => assert.deepEqual(partsOf({text, people: [who(10, 12, "b"), who(7, 9)]}), [{text: "今天的第一名："}, {text: "露珠", who: who(7, 9)}, {text: "、"}, {text: "月牙", who: who(10, 12, "b")}]));
  it("keeps the whole text when a place does not fit it", () => {
    for (const people of [[], [who(-1, 2)], [who(5, 5)], [who(10, 13)], [who(NaN, 2)]]) assert.deepEqual(partsOf({text, people}), [{text}]);
    assert.deepEqual(partsOf({text, people: [who(7, 9), who(8, 12, "b")]}).map((part) => part.text), ["今天的第一名：", "露珠", "、月牙"]);
  });
});
