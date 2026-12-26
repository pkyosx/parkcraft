import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {pressAt, pressOf, pressSeats} from "../press.ts";
import {dutyOf, titled} from "../staff.ts";

describe("pressOf", () => {
  it("names the work of a reporter and of the editor", () => assert.deepEqual(["reporter", "editor"].map((press) => pressOf({press})), ["記者", "主編"]));
  it("takes everybody else, and unknown work, for an ordinary resident", () => { for (const one of [{}, {press: ""}, {press: "printer"}, {press: "constructor"}]) assert.equal(pressOf(one), undefined); });
  it("makes nobody a member of the staff", () => { const one = {name: "阿藍", press: "editor"}; assert.deepEqual([dutyOf(one), titled(one)], [null, "阿藍"]); });
});

describe("pressSeats", () => {
  it("has seven places at the wall of the gate, the first for the editor, and those right of the door face left", () => {
    const seats = pressSeats("gate", "wall");
    assert.deepEqual(seats.map(({kind}) => kind), ["editor", ...Array(6).fill("press")]);
    for (const {x, flip} of seats) assert.equal(Boolean(flip), x > 122);
  });
  it("has none anywhere else", () => assert.deepEqual([pressSeats("gate", "plaza"), pressSeats("snow", "wall")], [[], []]));
});

describe("pressAt", () => {
  it("is set only for the press, and only at the stand", () => assert.deepEqual([pressAt({press: "editor"}, "gate", "wall"), pressAt({press: "reporter"}, "gate", "plaza"), pressAt({}, "gate", "wall")], ["editor", null, null]));
});
