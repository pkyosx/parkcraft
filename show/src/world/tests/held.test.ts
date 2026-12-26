import assert from "node:assert/strict";
import {readdirSync} from "node:fs";
import {describe, it} from "node:test";
import {PICTURED, TREATS, carriedBy, handOf, heldAt} from "../held.ts";
import {merge} from "../residents.ts";
import type {Resident} from "../residents.ts";

const at = (second: number) => new Date(second * 1000).toISOString();
const NOW = 100_000;

describe("PICTURED", () => {
  it("lists the pictures that are there, together with the treats", () => assert.deepEqual([...PICTURED, ...TREATS].sort(), readdirSync(new URL("../../../../web/art/held", import.meta.url)).filter((file) => file.endsWith(".svg")).map((file) => file.slice(0, -4)).sort()));
});

describe("heldAt", () => {
  it("is the thing received last, wherever it is in the list", () => {
    const [older, newer] = [{item: "eel", from: at(10)}, {item: "gift", from: at(20)}];
    assert.deepEqual([[older, newer], [newer, older]].map((holding) => heldAt(holding, NOW)), ["gift", "gift"]);
  });
  it("passes over what has no picture", () => assert.equal(heldAt([{item: "eel", from: at(10)}, {item: "popcorn", from: at(20)}, {item: "constructor", from: at(30)}], NOW), "eel"));
  it("shows a treat only where treats are asked for", () => assert.deepEqual([false, true].map((treats) => heldAt([{item: "drinks", from: at(10)}], NOW, treats)), [null, "drinks"]));
  it("lasts from the time it is received until just before its end", () => assert.deepEqual([9, 10, 19, 20].map((second) => heldAt([{item: "key", from: at(10), until: at(20)}], second * 1000)), [null, "key", "key", null]));
  it("shows what stays, which the server sends without a time", () => assert.equal(heldAt([{item: "tuna", from: "0001-01-01T00:00:00Z"}], NOW), "tuna"));
  it("is nothing with empty hands", () => assert.equal(heldAt([], NOW), null));
});

describe("carriedBy", () => {
  const body = (more: Partial<Parameters<typeof carriedBy>[0]> = {}, who: Partial<Resident> = {}) => ({
    one: merge(new Map(), {now: at(0), full: true, residents: [{id: "a", name: "小浪", kind: "ai", color: 1, asleep: false, holding: [{item: "key", from: at(1)}], track: [], ...who}]}).get("a")!, posture: "stand" as const, plays: false, ...more});
  it("shows the thing while walking, standing and sitting", () => { for (const posture of ["walk", "stand", "talk", "sit", "ground", "away", "awaysit", "skate", "sled"] as const) assert.equal(carriedBy(body({posture}), NOW), "key", posture); });
  it("shows it with the staff as well", () => assert.equal(carriedBy(body({}, {post: "judge"}), NOW), "key"));
  it("shows nothing while asleep or holding hands", () => { for (const who of [{asleep: true}, {hand: "b"}]) assert.equal(carriedBy(body({}, who), NOW), null, JSON.stringify(who)); });
  it("shows nothing while the hands do something else", () => {
    const busy: Parameters<typeof body>[0][] = [{plays: true}, {fishing: {phase: "wait", at: 1}}, {fishing: {phase: "caught", at: 1}}, {present: {at: 1, present: {do: "open", wrapped: true, with: "b", t: at(99)}}}, {takes: true}, {puts: true}, {deal: {at: 1, deal: {} as NonNullable<Parameters<typeof carriedBy>[0]["deal"]>["deal"]}}, {posture: "reach"}, {posture: "hold"}, {posture: "cheer"}, {act: {} as NonNullable<Parameters<typeof carriedBy>[0]["act"]>}];
    for (const more of busy) assert.equal(carriedBy(body(more), NOW), null, JSON.stringify(more));
  });
});

describe("handOf", () => {
  const near = (found: readonly number[], goal: readonly number[]) => found.every((value, n) => Math.abs(value - goal[n]) <= 1.5);
  it("is at the side of each build while standing", () => { for (const [build, goal] of Object.entries({small: [-57, -55], regular: [-63, -77], round: [-79, -77], tall: [-54, -105]})) assert.ok(near(handOf("ai", build, "stand").at, goal), build); });
  it("is lower on a chair and lowest on the ground", () => assert.deepEqual((["stand", "sit", "ground"] as const).map((posture) => handOf("ai", "regular", posture).at), [[-63, -78], [-63, -62], [-63, -38]]));
  it("moves with the steps and is back after a round", () => {
    const [start, half, round] = [0, 0.5, 1].map((step) => handOf("ai", "regular", "walk", step).at);
    assert.ok(half[0] < start[0]);
    assert.ok(near(round, start));
  });
  it("is known for those without a look in every posture that shows a thing", () => { for (const kind of ["ai", "human"]) for (const posture of ["walk", "stand", "talk", "sit", "ground", "away", "awaysit", "skate", "sled"] as const) { const {at: [x, y], r} = handOf(kind, undefined, posture); assert.ok(Math.abs(x) < 90 && y < -30 && y > -130 && r > 10, `${kind} ${posture}`); } });
});
