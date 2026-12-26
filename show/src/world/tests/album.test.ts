import {describe, it} from "node:test";
import assert from "node:assert/strict";
import {Album} from "../album.ts";

describe("pictures of people", () => {
  it("lets go of those not seen for the longest time", () => {
    const album = new Album<string>(100, 1000);
    album.add("a", "A", 40, 0); album.add("b", "B", 40, 0);
    album.get("a", 5000);
    album.add("c", "C", 40, 5000);
    assert.deepEqual([album.get("a", 5000), album.get("b", 5000), album.get("c", 5000), album.bytes], ["A", undefined, "C", 80]);
  });
  it("keeps what is on the screen, and says that there is no room", () => {
    const album = new Album<string>(100, 1000);
    for (const key of ["a", "b", "c"]) album.add(key, key, 40, 0);
    assert.equal(album.size, 3);
    assert.equal(album.full(500), true);
    assert.equal(album.full(2000), false);
    assert.equal(album.full(2000, 100), true);
    album.add("d", "d", 40, 2000);
    assert.equal(album.bytes, 80);
  });
});
