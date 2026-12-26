import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {BLOOM, RISE, SHORT, SHOTS, SHOW, showAt} from "../fireworks.ts";

const since = "2026-12-31T16:00:00Z", start = Date.parse(since), until = "2026-12-31T16:01:00Z";

describe("showAt", () => {
  it("lasts from the start on for the whole show", () => {
    assert.deepEqual([-1, 0, 59, SHOW].map((s) => showAt({fireworks: {since, until}}, start + s * 1000)), [null, 0, 59, null]);
  });
  it("is the last part alone when it happens by itself", () => {
    assert.deepEqual([0, SHORT].map((s) => showAt({fireworks: null, passing: [{id: "fireworks", at: since}]}, start + s * 1000)), [SHOW - SHORT, null]);
  });
  it("shows the one of the back office when both are on", () => {
    assert.equal(showAt({fireworks: {since, until}, passing: [{id: "fireworks", at: since}]}, start + 5000), 5);
  });
  it("is nothing without either", () => assert.equal(showAt({passing: [{id: "meteor", at: since}]}, start), null));
});

describe("SHOTS", () => {
  it("fill the sky from the start to the end without a break", () => {
    for (const shots of Object.values(SHOTS)) {
      const list = [...shots].sort((a, b) => a.start - b.start);
      assert.equal(list[0].start, 0);
      assert.ok(list.every((shot, n) => !n || shot.start - list[n - 1].start < RISE + BLOOM - 1));
      assert.ok(Math.max(...list.map((shot) => shot.start + RISE + BLOOM)) <= SHOW);
    }
  });
});
