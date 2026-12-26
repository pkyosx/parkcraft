import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import {describe, it} from "node:test";
import {SHOWN, fishingAt, fishingSeats} from "../fishing.ts";

const at = (second: number) => new Date(second * 1000).toISOString();
const line = (phase: "wait" | "bite" | "pull", since: number) => ({kind: "fishing", phase, since: at(since)});

describe("fishingAt", () => {
  const caught = {item: "grouper", t: at(20)};
  it("is nothing without a line, before it is cast and while asleep", () => {
    assert.equal(fishingAt({asleep: false}, 5000), null);
    assert.equal(fishingAt({asleep: false, doing: line("wait", 10)}, 5000), null);
    assert.equal(fishingAt({asleep: true, doing: line("wait", 1)}, 5000), null);
  });
  it("waits until the bite begins", () => {
    assert.equal(fishingAt({asleep: false, doing: line("bite", 10)}, 5000)!.phase, "wait");
    assert.deepEqual(fishingAt({asleep: false, doing: line("bite", 10)}, 12000), {phase: "bite", at: 2});
  });
  it("holds a catch up for a while, after a bite, with or without a line", () => {
    assert.equal(fishingAt({asleep: false, catch: caught}, 19000)!.phase, "bite");
    assert.deepEqual(fishingAt({asleep: false, catch: caught, doing: line("pull", 20)}, 21000), {phase: "caught", at: 1, caught});
    assert.equal(fishingAt({asleep: false, catch: caught}, (20 + SHOWN) * 1000), null);
  });
});

describe("fishingSeats", () => {
  const world = JSON.parse(readFileSync(new URL("../../../../internal/world/world.json", import.meta.url), "utf8")) as {islands: {id: string; cells: {id: string}[]}[]};
  it("has places by the water wherever the server lets somebody fish", () => {
    for (const {id, cells} of world.islands) for (const cell of cells) assert.equal(fishingSeats(id, cell.id).length > 1, cell.id === "pier" || ["lighthouse/tidepool", "gate/cliff"].includes(`${id}/${cell.id}`), `${id}/${cell.id}`);
  });
});
