import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import {describe, it} from "node:test";
import {nameOf, sizeOf} from "../things.ts";

describe("sizeOf", () => {
  it("shows longer fish larger", () => assert.deepEqual([12, 40, 95, 210].map(sizeOf).toSorted((a, b) => a - b), [12, 40, 95, 210].map(sizeOf)));
  it("shows things without a length as they are drawn", () => assert.equal(sizeOf(undefined), 1));
});

describe("nameOf", () => {
  it("knows everything in the bag, and the soup, by the name that the server uses", () => {
    const things = JSON.parse(readFileSync(new URL("../../../../internal/life/things.json", import.meta.url), "utf8")) as {id: string; name: string}[];
    assert.deepEqual(things.map(({id}) => [id, nameOf(id)]), things.map(({id, name}) => [id, name]));
    const life = readFileSync(new URL("../../../../server/life.go", import.meta.url), "utf8");
    assert.equal(nameOf("soup"), life.match(/soupName\s*=\s*"(.+?)"/)![1]);
  });
});
