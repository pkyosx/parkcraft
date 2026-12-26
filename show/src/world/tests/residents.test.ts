import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {merge, poseAt} from "../residents.ts";
import type {Answer, Resident} from "../residents.ts";

const at = (second: number) => new Date(second * 1000).toISOString();
const someone = (id: string, more: Partial<Resident> = {}): Resident => ({id, name: id, kind: "ai", color: 1, asleep: false, holding: [], track: [{t: at(0), cell: "pier", at: [0.5, 0.8], do: "stand"}], ...more});
const answer = (more: Partial<Answer>): Answer => ({now: at(0), rev: "2", residents: [], ...more});
const start = merge(new Map(), answer({full: true, residents: [someone("a"), someone("b")]}));

describe("merge", () => {
  it("keeps those who did not change and updates those who did", () => {
    const next = merge(start, answer({residents: [someone("b", {name: "new"})]}));
    assert.deepEqual([...next.values()].map(({name}) => name), ["a", "new"]);
  });
  it("removes those who left", () => assert.deepEqual([...merge(start, answer({gone: ["a"]})).keys()], ["b"]));
  it("replaces everybody on a full answer", () => assert.deepEqual([...merge(start, answer({full: true, residents: [someone("c")]})).keys()], ["c"]));
  it("replaces everybody when the server knows no changes", () => assert.deepEqual([...merge(start, answer({rev: undefined, residents: [someone("c")]})).keys()], ["c"]));
});

describe("poseAt", () => {
  const walker = merge(new Map(), answer({full: true, residents: [someone("w", {track: [{t: at(0), cell: "pier", at: [0, 1], do: "walk"}, {t: at(10), cell: "plaza", at: [1, 1], do: "stand"}]})]})).get("w")!;
  it("is part of the way there during a walk", () => assert.equal(poseAt(walker, 4000)!.to!.gone, 0.4));
  it("stands at the goal afterwards", () => assert.deepEqual(poseAt(walker, 11000), {cell: "plaza", at: [1, 1], do: "stand"}));
  it("rests while asleep", () => assert.equal(poseAt({...walker, asleep: true}, 11000)!.do, "rest"));
  it("is inside once it has come to the cell of the room, and stands there again after leaving it", () => {
    const watcher = {...walker, room: "monitor"};
    assert.deepEqual([4000, 11000].map((now) => poseAt(watcher, now)!.do), ["walk", "inside"]);
    assert.deepEqual(poseAt(watcher, 11000), {cell: "plaza", at: [1, 1], do: "inside"});
    assert.equal(poseAt({...watcher, room: undefined}, 11000)!.do, "stand");
  });
});
