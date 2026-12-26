import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {busyWith, doingAt} from "../shifts.ts";

describe("busyWith", () => {
  it("tells what somebody on the staff does at that place at that time of day", () => {
    assert.equal(busyWith({post: "pier"}, "gate/pier", "day", false), "替下船的旅客指路");
    assert.equal(busyWith({post: "pier"}, "gate/pier", "dusk", false), "揮手送今天的船班");
    assert.equal(busyWith({post: "night"}, "lighthouse/hammock", "night", false), "巡吊床，補蓋毯子");
  });
  it("tells nothing on the way, elsewhere, and of everybody else", () => {
    assert.equal(busyWith({post: "pier"}, "gate/pier", "day", true), null);
    assert.equal(busyWith({post: "pier"}, "gate/jail", "day", false), null);
    for (const post of [undefined, "cook"]) assert.equal(busyWith({post}, "gate/pier", "day", false), null);
  });
  it("tells nothing of anybody who is offline", () => {
    for (const post of ["police", "pier"]) assert.equal(busyWith({post, asleep: true}, "gate/pier", "day", false), null);
  });
  it("tells of the police the same wherever they are", () => {
    for (const walks of [true, false]) assert.equal(busyWith({post: "police"}, "snow/pier", "night", walks), "在島上走走");
  });
});

describe("doingAt", () => {
  it("tells of the staff what stands below their names", () => {
    assert.equal(doingAt({post: "pier"}, "stand", "gate/pier", "day"), "替下船的旅客指路");
    assert.equal(doingAt({post: "police"}, "walk", "snow/pier", "night"), "在島上走走");
  });
  it("tells of the staff that they are offline", () => {
    for (const post of ["police", "pier"]) assert.equal(doingAt({post, asleep: true}, "rest", "gate/pier", "day"), "離線，在島上休息");
  });
  it("tells what everybody else does, and the staff on the way, at a table, in the room and in a bath", () => {
    assert.deepEqual([doingAt({}, "stand", "gate/pier", "day"), doingAt({post: "pier"}, "walk", "gate/pier", "day")], ["逛逛中", "散步中"]);
    assert.deepEqual([doingAt({post: "police"}, "playing", "gate/pier", "day"), doingAt({post: "police"}, "inside", "gate/police", "day")], ["比賽中", "在監控室裡"]);
    assert.deepEqual([doingAt({post: "police"}, "soak", "onsen/bigpool", "day"), doingAt({post: "police"}, "sand", "onsen/sandbath", "day")], ["泡溫泉中", "埋在暖沙裡"]);
  });
});
