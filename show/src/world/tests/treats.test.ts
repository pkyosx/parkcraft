import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {SHOWN, hasSoup, treatAt, treatWords} from "../treats.ts";

const at = (second: number) => new Date(second * 1000).toISOString();
const treat = {item: "soup", t: at(20)};

describe("treatAt", () => {
  it("is seen from its time on for a while, unless asleep", () => {
    assert.equal(treatAt({asleep: false, treat}, 19000), null);
    assert.equal(treatAt({asleep: false, treat}, 21000)!.at, 1);
    assert.equal(treatAt({asleep: false, treat}, (20 + SHOWN) * 1000), null);
    assert.equal(treatAt({asleep: true, treat}, 21000), null);
  });
});

describe("treatWords", () => {
  it("tells who treats everybody to what", () => assert.equal(treatWords("海鷗", treat), "海鷗請大家吃一鍋海鮮湯！"));
});

describe("hasSoup", () => {
  const held = (item: string) => ({asleep: false, holding: [{item: "drinks", from: at(0), until: at(900)}, {item, from: at(20), until: at(320)}]});
  it("lasts from the first spoon until the bowl is empty, unless asleep", () => {
    assert.deepEqual([19, 20, 319, 320].map((second) => hasSoup(held("soup"), second * 1000)), [false, true, true, false]);
    assert.equal(hasSoup({...held("soup"), asleep: true}, 21000), false);
  });
  it("is not there for those who hold something else", () => assert.equal(hasSoup(held("popcorn"), 21000), false));
});
