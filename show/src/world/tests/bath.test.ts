import assert from "node:assert/strict";
import {existsSync, readFileSync} from "node:fs";
import {describe, it} from "node:test";
import {bathing, sunk} from "../bath.ts";
import type {LookData} from "../../kit/person.tsx";

const look = {kind: "cat", build: "tall", hair: "long", glasses: "round", hat: "crab", top: "hoodie", neck: "scarf", back: "wings", hand: "balloon", marks: ["blush", "beard"]} as LookData;

describe("bathing", () => {
  it("keeps the face and leaves out what would show beside a head in the water", () => {
    const {look: seen, shadow} = bathing("soak", look, 0);
    assert.deepEqual([seen.kind, seen.hair, seen.glasses], ["cat", "long", "round"]);
    assert.deepEqual([seen.hat, seen.top, seen.neck, seen.back, seen.hand, shadow], ["none", "tee", "none", "none", "none", false]);
    assert.deepEqual(seen.marks, ["blush"]);
  });
  it("keeps the hat in the sand, and everything at the foot bath", () => {
    assert.equal(bathing("sand", look, 0).look.hat, "crab");
    assert.deepEqual(bathing("sand", look, 0).look.marks, look.marks);
    assert.equal(bathing("footbath", look, 0).look, look);
  });
});

describe("sunk", () => {
  it("puts taller residents deeper, so that every chin is at the water", () => assert.ok(sunk("soak", {top: 300, neck: 167}) > sunk("soak", {top: 247, neck: 117})));
});

describe("the hot spring in cells.json", () => {
  const {cells, seats, clear} = JSON.parse(readFileSync(new URL("../../../../web/art/cells.json", import.meta.url), "utf8"));
  const kinds = (cell: string, kind: string) => seats.onsen[cell].filter((seat: {kind: string}) => seat.kind === kind).length;
  it("has as many places as the server lets in", () => assert.deepEqual([kinds("bigpool", "soak"), kinds("footbath", "footbath"), kinds("sandbath", "sand"), kinds("cedar", "bench"), kinds("bamboo", "bench")], [5, 3, 3, 4, 2]));
  it("has a picture for every cell and sky, and the ground", () => {
    const names = ["ground", ...cells.filter((cell: string) => cell.startsWith("onsen/")).map((cell: string) => cell.slice(6))];
    assert.equal(names.length, 11);
    for (const name of names) for (const sky of ["day", "dusk", "night"]) assert.ok(existsSync(new URL(`../../../../web/art/onsen/${name}-${sky}.svg`, import.meta.url)), `${name}-${sky}`);
    for (const name of names.slice(1)) assert.ok(clear.onsen[name].length, name);
  });
});
