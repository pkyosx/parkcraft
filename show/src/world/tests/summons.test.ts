import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {spellAt} from "../summons.ts";
import type {Summon} from "../summons.ts";

const after = (status: Summon["status"], seconds: number, still = false) => spellAt({status, since: new Date(0).toISOString()}, seconds * 1000, still);

describe("spellAt", () => {
  it("lights the circle while it waits, and shows a faint shadow in less light after a long time", () => {
    const [fresh, long] = [after("waiting", 10), after("waiting", 600)];
    assert.deepEqual([fresh.body, long.body], [0, 0.5]);
    assert.ok(long.light < fresh.light / 2 && long.light > 0);
  });
  it("gets clearer while it is being cast, and never becomes whole before the result", () => {
    const grown = [0, 3, 10, 600].map((at) => after("casting", at).body);
    assert.deepEqual(grown, grown.toSorted((a, b) => a - b)); assert.ok(grown[0] > 0 && grown[3] < 1);
  });
  it("flashes and stands there once it is summoned", () => {
    assert.ok(after("summoned", 0.2).flash > 0.5); const {flash, body, whole} = after("summoned", 10); assert.deepEqual([flash, body, whole], [0, 1, true]);
  });
  it("goes up in smoke when it has fizzled, and keeps only the words", () => {
    const soon = after("fizzled", 1); assert.ok(soon.smoke > 0 && soon.body === 0); const {smoke, body, says} = after("fizzled", 30); assert.deepEqual([smoke, body, says], [0, 0, "召喚法術失敗"]);
  });
  it("shows a picture of its own for each state to those who want no motion", () => {
    const looks = (["waiting", "casting", "summoned", "fizzled"] as const).map((status) => { const {body, smoke, whole} = after(status, 5, true); return JSON.stringify([body, smoke, whole]); });
    assert.equal(new Set(looks).size, 4); assert.deepEqual(after("waiting", 5, true), after("waiting", 9, true));
  });
});
