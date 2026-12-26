import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {pictureOf} from "../season.ts";

const at = (time: string) => Date.parse(`${time}+08:00`);

describe("pictureOf", () => {
  it("shows snow in the nights of 24 and 25 December until the morning after", () => {
    for (const time of ["2026-12-24T19:00", "2026-12-25T01:00", "2026-12-25T23:00", "2026-12-26T05:59"]) assert.equal(pictureOf("night", at(time)), "christmas", time);
  });
  it("shows the usual picture at any other time", () => {
    for (const time of ["2026-12-24T01:00", "2026-12-26T06:00", "2026-12-26T19:00", "2026-11-24T20:00"]) assert.equal(pictureOf("night", at(time)), "night", time);
    assert.deepEqual([pictureOf("day", at("2026-12-24T12:00")), pictureOf("dusk", at("2026-12-24T18:00"))], ["day", "dusk"]);
  });
  it("shows the decorated picture at every time of day while the park is decorated", () => {
    for (const sky of ["day", "dusk", "night"] as const) assert.equal(pictureOf(sky, at("2026-12-24T20:00"), true), `${sky}-xmas`);
  });
});
