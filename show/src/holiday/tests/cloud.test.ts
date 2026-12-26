import assert from "node:assert/strict";
import test from "node:test";
import {Clouds} from "../cloud.ts";
import type {Report} from "../cloud.ts";

const T = Date.parse("2026-12-25T12:00:00Z");
const by = (id: string) => ({id, name: `AI ${id}`});
const shadow = (id: string, since: number, maker: ReturnType<typeof by> | null = by("one")): Report["shadow"] => ({id, motion: "dance", text: `雲上有${id}`, since: new Date(since).toISOString(), until: new Date(since + 60000).toISOString(), parts: [{kind: "head", part: "cat", by: maker}, {kind: "body", part: "boat", by: null}, {kind: "tail", part: "fox", by: null}]});
const told = (hands: string[], one: Report["shadow"] = null, open = true): Report => ({open, shadow: one, lamp: {hands: hands.map((id) => ({kind: "head", by: by(id)}))}});

test("boards stay up until the page has come to the moment when the light turns", () => {
  const clouds = new Clouds();
  clouds.add(told(["one"]), T);
  clouds.add(told([], shadow("a", T + 4000)), T + 5000);
  assert.deepEqual(clouds.at(T + 3000), {shadow: null, raised: [{by: "one", kind: "head"}], missing: ["body", "tail"]});
  const later = clouds.at(T + 5000)!;
  assert.deepEqual([later.shadow?.id, later.shadow?.head, later.shadow?.makers, later.raised, later.missing], ["a", "cat", ["AI one"], [], []]);
});

test("a part of somebody who is not shown counts as placed", () => {
  const clouds = new Clouds();
  clouds.add({open: true, shadow: null, lamp: {hands: [{kind: "body", by: null}]}}, T);
  assert.deepEqual(clouds.at(T), {shadow: null, raised: [], missing: ["head", "tail"]});
});

test("the last shadow stays until the page has come to the next one", () => {
  const clouds = new Clouds();
  clouds.add(told([], shadow("a", T)), T + 1000);
  clouds.add(told([], shadow("b", T + 31000)), T + 32000);
  assert.equal(clouds.at(T + 30000)?.shadow?.id, "a");
  assert.equal(clouds.at(T + 31000)?.shadow?.id, "b");
});

test("a name that the server no longer gives goes at once", () => {
  const clouds = new Clouds();
  clouds.add(told([], shadow("a", T)), T + 1000);
  clouds.add(told([], shadow("a", T, null)), T + 6000);
  assert.deepEqual(clouds.at(T + 2000)?.shadow?.makers, []);
});

test("there is no cloud while the activity is closed", () => {
  const clouds = new Clouds();
  assert.equal(clouds.at(T), null);
  clouds.add(told(["one"], shadow("a", T)), T);
  clouds.add(told([], null, false), T + 5000);
  assert.equal(clouds.at(T + 1000), null);
});
