import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {longer, told, unread, whereNow} from "../past.ts";
import type {Past} from "../past.ts";

const who = {id: "a", is: "away" as const, from: 0, to: 2};

describe("unread", () => {
  it("is so for a newest one that was not seen last, and never without any", () => {
    assert.deepEqual([unread("b", "a"), unread("b", null), unread("b", "b"), unread(null, "a")], [true, true, false, false]);
  });
});

describe("whereNow", () => {
  it("finds who is in the park, awake or asleep", () => {
    assert.deepEqual(whereNow(who, [{id: "a", at: "gate/1/pier"}]), {...who, is: "here", at: "gate/1/pier"});
    assert.deepEqual(whereNow(who, [{id: "a", at: "gate/1/pier", does: "sleep"}]), {...who, is: "sleep", at: "gate/1/pier"});
  });
  it("leads to the jail after a sentence, and nowhere before one", () => {
    const held = (kind: "sentenced" | "detained") => [{id: "a", at: "lighthouse/1/jail", held: {kind}}] as Parameters<typeof whereNow>[1];
    assert.deepEqual([whereNow(who, held("sentenced")).is, whereNow(who, held("sentenced")).at], ["jailed", "lighthouse/1/jail"]);
    assert.deepEqual([whereNow(who, held("detained")).is, whereNow(who, held("detained")).at], ["away", undefined]);
  });
  it("is away for who has left, whatever the list says", () => {
    assert.equal(whereNow({...who, is: "here", at: "gate/1/pier"}, []).is, "away");
  });
});

describe("longer", () => {
  it("puts older ones below and nothing twice", () => {
    const one = (id: string): Past => ({id, kind: "notice", at: "", text: id});
    assert.deepEqual(longer([one("c"), one("b")], [one("b"), one("a")]).map(({id}) => id), ["c", "b", "a"]);
  });
});

describe("told", () => {
  const now = new Date(2026, 11, 25, 10, 0).getTime(), at = (...time: [number, number, number, number]) => new Date(2026, ...time).toISOString();
  it("has the day unless it is today", () => {
    assert.deepEqual([told(at(11, 25, 9, 5), now), told(at(11, 24, 23, 59), now), told(at(11, 3, 0, 0), now)], ["09:05", "昨天 23:59", "12/3 00:00"]);
  });
});
