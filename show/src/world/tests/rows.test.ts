import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {overlap} from "../room.ts";
import type {Box} from "../room.ts";
import {cut, nameAt, rowsOf} from "../rows.ts";

const rows = (text: string, width: number) => rowsOf(text, width, (part) => [...part].length);

describe("rowsOf", () => {
  it("fills every row up to the width", () => assert.deepEqual(rows("今天的海好藍", 4), ["今天的海", "好藍"]));
  it("leaves punctuation at the end of the row before", () => {
    for (const mark of ["。", "，", "！", "？", "、", "」", "！？", "。」"]) assert.deepEqual(rows(`今天的海${mark}好藍`, 4), [`今天的海${mark}`, "好藍"]);
  });
  it("keeps a short text in one row", () => assert.deepEqual(rows("好！", 4), ["好！"]));
});

describe("cut", () => {
  const short = (text: string, most: number) => cut(rows(text, 4), most, 4, (part) => [...part].length);
  it("leaves a text alone that has few enough rows", () => assert.deepEqual(short("今天的海好藍", 2), ["今天的海", "好藍"]));
  it("ends with dots within the width when there is more", () => assert.deepEqual(short("今天的海好藍，風也很舒服", 2), ["今天的海", "好藍…"]));
  it("puts no dots after punctuation", () => assert.deepEqual(short("今天，海好藍", 1), ["今天…"]));
});

describe("nameAt", () => {
  const size = {w: 90, h: 16}, spot = (x: number, over = false) => ({x, y: 200, size: 100, over});
  it("is under the feet, or over the head of somebody behind a table", () => assert.deepEqual([false, true].map((over) => nameAt(spot(100, over), size, () => true)), [{x: 55, y: 203, ...size}, {x: 55, y: 106, ...size}]));
  it("gives everybody a place whose neighbours stand closer than their names are wide", () => {
    const names: Box[] = [];
    for (let n = 0; n < 6; n++) names.push(nameAt(spot(n * 50), size, (box) => !names.some((other) => overlap(box, other) > 0))!);
    assert.ok(names.every(Boolean));
    assert.ok(names.every(({x, w}, n) => x < n * 50 && x + w > n * 50));
  });
  it("goes over the head when a board is below, and nowhere when nothing is free", () => {
    const board = {x: 0, y: 190, w: 300, h: 90};
    assert.equal(nameAt(spot(100), size, (box) => !overlap(box, board))?.y, 106);
    assert.equal(nameAt(spot(100), size, () => false), null);
  });
});
