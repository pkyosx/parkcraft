import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {choose, mayFollow} from "../choice.ts";

const tables = [{table: 1, show: "a"}, {table: 4, show: "b"}, {table: 7, show: "c"}];
const playing = ({show}: {show: string}) => show === "b";

describe("choose", () => {
  it("takes the match of the table that was asked for, when several play the same game", () => {
    for (const here of [true, false]) assert.deepEqual(tables.map(({table}) => choose(tables, {number: table, here}, playing)?.show), ["a", "b", "c"]);
  });
  it("leaves the place of a table without a match empty inside another page, and fills it on a page by itself", () => {
    for (const number of [9, 0, NaN]) assert.equal(choose(tables, {number, here: true}, playing), undefined);
    assert.equal(choose(tables, {number: 9, here: false}, playing)?.show, "b");
  });
});

describe("mayFollow", () => {
  it("goes on to the next match of the same table, and to that of another one only on a page by itself", () => {
    const [over, other] = tables, same = {table: 1, show: "d"};
    assert.deepEqual([true, false].map((here) => [same, other, undefined].map((next) => mayFollow(over, next, {number: 1, here}))), [[true, false, false], [true, true, false]]);
  });
});
