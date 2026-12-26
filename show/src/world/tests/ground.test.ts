import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {leftAt, lies, nearAt} from "../ground.ts";
import {LANDS, SHOWN} from "../presents.ts";

const time = (seconds: number) => new Date(seconds * 1000).toISOString();
const left = {t: time(100)}, taken = {t: time(100), taken: {by: "b", t: time(200)}};

describe("leftAt", () => {
  it("is put down, lies there and is taken", () => {
    assert.equal(leftAt(left, 99000), null);
    assert.deepEqual(leftAt(left, 101000), {phase: "put", at: 1});
    assert.deepEqual(leftAt(taken, 199000), {phase: "lies", at: 99});
    assert.deepEqual(leftAt(taken, 201000), {phase: "taken", at: 1});
    assert.equal(leftAt(taken, (200 + SHOWN) * 1000), null);
  });
});

describe("nearAt", () => {
  it("walks there before, stands beside it and walks back", () => {
    assert.equal(nearAt(left, 199000, false), null);
    assert.equal(nearAt(taken, 198000, false), null);
    const [before, there, after] = [199.3, 201, 200 + SHOWN + 0.7].map((at) => nearAt(taken, at * 1000, false)!);
    assert.ok(Math.abs(before.near - 0.5) < 1e-6 && before.walks && !before.back);
    assert.deepEqual(there, {near: 1, walks: false, back: false});
    assert.ok(Math.abs(after.near - 0.5) < 1e-6 && after.walks && after.back);
  });
  it("only stands there without motion", () => {
    assert.equal(nearAt(taken, 199300, true), null);
    assert.equal(nearAt(taken, 201000, true)!.near, 1);
  });
});

describe("lies", () => {
  it("is on the ground once it has come down, and at once without motion", () => {
    assert.equal(lies({phase: "put", at: LANDS / 2}, false), false);
    assert.equal(lies({phase: "put", at: LANDS / 2}, true), true);
    assert.equal(lies({phase: "put", at: LANDS}, false), true);
    assert.equal(lies({phase: "taken", at: 0}, true), false);
  });
});
