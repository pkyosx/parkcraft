import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {Places, STANDING} from "../places.ts";

const chair = {kind: "chair", x: 0, y: -100};
const make = () => new Places((cell) => cell === "beach" ? [chair, ...STANDING.slice(0, 2)] : undefined);

describe("Places", () => {
  it("never gives two residents the same place", () => {
    const places = make();
    const seats = Array.from({length: 12}, (_, n) => places.of(`r${n}`, "plaza", "stand"));
    assert.equal(new Set(seats).size, 12);
    assert.ok(!seats.includes(null));
    assert.equal(places.of("r12", "plaza", "stand"), null);
  });
  it("keeps a place until its resident leaves", () => {
    const places = make();
    const first = places.of("a", "plaza", "stand");
    places.of("b", "plaza", "stand"); places.settle();
    assert.equal(places.of("b", "plaza", "stand") === first, false); places.settle();
    assert.equal(places.of("c", "plaza", "stand"), first);
  });
  it("offers a chair to those who sit, and only to them", () => {
    const places = make();
    assert.equal(places.of("a", "beach", "stand")!.kind, "stand");
    assert.equal(places.of("b", "beach", "sit"), chair);
    assert.equal(places.of("c", "beach", "sit")!.kind, "stand");
  });
});
