import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {timesAt} from "../parktime.ts";

const at = (time: string) => Date.parse(`2026-12-26T${time}+08:00`), fast = {clock: "", day_minutes: 240, shift_minutes: 0}, late = {...fast, shift_minutes: 120};

describe("timesAt", () => {
  it("tells both times while the park is faster", () => {
    assert.equal(timesAt(at("15:05"), fast), "樂園 18:30・台灣時間 15:05");
    assert.equal(timesAt(at("15:05"), fast, true), "樂園 18:30・台灣 15:05");
  });
  it("begins a day of the park every four hours", () => {
    for (const time of ["00:00", "04:00", "20:00"]) assert.equal(timesAt(at(time), fast), `樂園 00:00・台灣時間 ${time}`);
    assert.equal(timesAt(at("03:59:59"), fast), "樂園 23:59・台灣時間 03:59");
  });
  it("begins the day of the park later by the shift, also before that time of the night", () => {
    for (const [real, park] of [["21:05", "18:30"], ["00:50", "17:00"], ["02:00", "00:00"], ["01:59:59", "23:59"]]) assert.equal(timesAt(at(real), late), `樂園 ${park}・台灣時間 ${real.slice(0, 5)}`);
  });
  it("tells the time once while both are the same", () => assert.equal(timesAt(at("15:05"), {clock: "15:05", day_minutes: 1440, shift_minutes: 0}), "台灣時間 15:05"));
});
