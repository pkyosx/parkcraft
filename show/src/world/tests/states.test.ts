import assert from "node:assert/strict";
import {existsSync, readFileSync} from "node:fs";
import {describe, it} from "node:test";
import {insteadOf, lensOf} from "../states.ts";

const thing = (id: string, state: string, cell = "pier") => ({id, cell, state});
const there = (file: string) => existsSync(new URL(`../../../../web/art/${file}.svg`, import.meta.url));

describe("insteadOf", () => {
  it("names a picture that exists for every sky at which it is drawn", () => {
    for (const [island, cell, id, state] of [["gate", "pier", "boat", "here"], ["gate", "cliff", "glow", "here"], ["gate", "pier", "pier-lamp", "gone"], ["gate", "pier", "pier-lamp", "wet"], ["gate", "pier", "pier-lamp", "shell"], ["lighthouse", "pier", "pier-lamp", "far"]])
      for (const sky of ["day", "dusk", "night"] as const) {
        assert.equal(insteadOf([thing(id, state, cell)], island, cell, sky), `${island}/${cell}-${state}`);
        assert.ok(there(`${island}/${cell}-${state}-${sky}`), `${island}/${cell}-${state}-${sky}`);
      }
  });
  it("keeps the row on the shore from the first of its things to the last", () => {
    for (const sky of ["day", "dusk", "night"] as const) {
      for (const one of [thing("bags", "here", "luggage"), thing("boat", "here")]) assert.equal(insteadOf([one], "gate", "luggage", sky), "gate/shore-row");
      assert.ok(there(`gate/shore-row-${sky}`));
    }
    for (const things of [[], [thing("bags", "gone", "luggage")], [thing("bags", "here")], [thing("constructor", "here", "luggage")]]) assert.equal(insteadOf(things, "gate", "luggage", "day"), null);
    assert.equal(insteadOf([thing("bags", "here", "luggage")], "snow", "luggage", "day"), null);
  });
  it("draws what the night brings at night only", () => {
    for (const [island, cell] of [["gate", "cliff"], ["lighthouse", "top"], ["lighthouse", "base"]]) {
      const things = [thing("note", "stir", cell)];
      assert.deepEqual((["day", "dusk", "night"] as const).map((sky) => insteadOf(things, island, cell, sky)), [null, null, `${island}/${cell}-stir`]);
      assert.ok(there(`${island}/${cell}-stir-night`));
    }
  });
  it("draws the same one of several things, whatever their order", () => {
    const cliff = [thing("note", "stir", "cliff"), thing("glow", "here", "cliff")], pier = [thing("pier-lamp", "gone"), thing("boat", "here")];
    for (const things of [cliff, cliff.toReversed()]) assert.equal(insteadOf(things, "gate", "cliff", "night"), "gate/cliff-here");
    for (const things of [pier, pier.toReversed()]) assert.equal(insteadOf(things, "gate", "pier", "night"), "gate/pier-here");
  });
  it("keeps the usual picture for what is unknown or in another place", () => {
    for (const things of [[], [thing("boat", "upside-down")], [thing("chime", "here")], [thing("constructor", "here")], [thing("boat", "here", "plaza")], [thing("glow", "here")]]) assert.equal(insteadOf(things, "gate", "pier", "night"), null);
    assert.equal(insteadOf([thing("boat", "here")], "hearts", "pier", "night"), null);
  });
  it("has Christmas decorations of its own where the usual ones would not fit", () => {
    const names: string[] = JSON.parse(readFileSync(new URL("../../../../web/art/xmas/list.json", import.meta.url), "utf8"));
    assert.ok(names.includes("lighthouse/base-stir") && there("xmas/lighthouse/base-stir"));
  });
});

describe("lensOf", () => {
  it("is there only while the cell has a picture with something in the telescope", () => {
    assert.deepEqual(lensOf([thing("glow", "here", "cliff")], "gate", "cliff", "day"), [-25, -298, 90, 90]);
    assert.equal(lensOf([thing("note", "stir", "cliff")], "gate", "cliff", "day"), null);
    assert.equal(lensOf([thing("boat", "here")], "gate", "pier", "day"), null);
  });
});
