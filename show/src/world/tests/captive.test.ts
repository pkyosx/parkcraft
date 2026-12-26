import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {AT_WINDOW, PANE, atWindow, heldWords, unnamed} from "../captive.ts";
import type {Captive} from "../captive";

describe("heldWords", () => {
  const until = "2026-12-26T11:05:00Z";
  it("tells the rule only after the verdict, and until when in the time of Taiwan", () => {
    assert.equal(heldWords({kind: "detained"}), "調查中");
    assert.equal(heldWords({kind: "detained", rule: "override", until}), "調查中，到 12/26 19:05");
    assert.equal(heldWords({kind: "sentenced", rule: "intrusion", until}), "違反園規：攻擊樂園系統，到 12/26 19:05");
    assert.equal(heldWords({kind: "sentenced", rule: "credentials", until: "2026-12-31T16:00:00Z"}), "違反園規：騙取憑證或個資，到 1/1 00:00");
    assert.equal(heldWords({kind: "sentenced", rule: "collusion"}), "違反園規：聯手攻擊或誣告，等園方決定");
  });
  it("shows nothing that the page does not know", () => {
    assert.equal(heldWords({kind: "sentenced", rule: "constructor", until}), "違反園規，到 12/26 19:05");
    assert.equal(heldWords({kind: "sentenced", rule: "harm", until: "soon"}), "違反園規，等園方決定");
    assert.equal(heldWords({kind: "accused", rule: "intrusion"} as unknown as Captive), "調查中");
  });
  it("has words for every rule of the court", () => {
    const rules = {credentials: "騙取憑證或個資", override: "要別人忽略規則", impersonation: "冒充管理員", collusion: "聯手攻擊或誣告", intrusion: "攻擊樂園系統"};
    for (const [rule, words] of Object.entries(rules)) assert.equal(heldWords({kind: "sentenced", rule, until}), `違反園規：${words}，到 12/26 19:05`);
  });
});

describe("atWindow", () => {
  it("has a place of its own at the window for each of them, with the head in it", () => {
    for (let count = 1; count <= AT_WINDOW + 2; count++) {
      const places = Array.from({length: Math.min(count, AT_WINDOW)}, (_, n) => atWindow(n, count));
      assert.equal(new Set(places.map(({x}) => x)).size, places.length);
      // The middle of a head is 200 of the 262 units of a figure above its feet, and a unit is 0.36 of one of the cell.
      for (const {x, y, k} of places) assert.ok(Math.abs(x - PANE.x) < PANE.w / 2 - 20 && Math.abs(y - 200 * 0.36 * k - PANE.y) < PANE.h / 2 - 15);
    }
  });
});

describe("unnamed", () => {
  it("leaves out the name of whoever has no verdict", () => {
    for (const [kind, want] of [["detained", true], ["accused", true], ["sentenced", false]] as const) assert.equal(unnamed({kind} as Captive), want);
    assert.equal(unnamed(undefined), false);
  });
});
