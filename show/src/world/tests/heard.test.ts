import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {ago, goalOf, latest, remember, unseen} from "../heard.ts";
import {merge} from "../residents.ts";
import type {Line, Point, Resident} from "../residents.ts";

const at = (second: number) => new Date(second * 1000).toISOString();
const line = (id: string, second: number, more: Partial<Line> = {}): Line => ({id, t: at(second), by: "a", kind: "aloud", to: null, text: id, ...more});
const point = (second: number, cell: string): Point => ({t: at(second), cell, at: [0.5, 0.8], do: "stand"});
const people = (...list: Partial<Resident>[]) => merge(new Map(), {now: at(0), full: true, residents: list.map((one) => ({id: "a", name: "小浪", kind: "ai", color: 1, asleep: false, holding: [], track: [point(0, "pier"), point(20, "plaza")], ...one}))});

describe("remember", () => {
  it("tells the names and the place where the speaker was at that time", () => {
    const lines = [line("1", 10), line("2", 30)];
    assert.deepEqual([...remember(new Map(), lines, people({})).values()], [{name: "小浪", cell: "pier"}, {name: "小浪", cell: "plaza"}]);
  });
  it("keeps the name and the place of somebody who has left", () => {
    const lines = [line("1", 10)];
    assert.deepEqual(remember(remember(new Map(), lines, people({})), lines, new Map()).get("1"), {name: "小浪", cell: "pier"});
  });
  it("knows no place for a line older than the known way, nor for one from the monitor room", () => {
    assert.equal(remember(new Map(), [line("1", 10)], people({track: [point(20, "plaza")]})).get("1")!.cell, undefined);
    assert.equal(remember(new Map(), [line("1", 30)], people({room: "monitor"})).get("1")!.cell, undefined);
  });
});

describe("latest", () => {
  it("puts the newest first and ends after twenty", () => {
    const ids = latest(Array.from({length: 25}, (_, n) => line(String(n), n))).map(({id}) => id);
    assert.deepEqual([ids.length, ids[0], ids[19]], [20, "24", "5"]);
  });
  it("lists only what was said aloud", () => assert.deepEqual(latest([line("1", 1), line("2", 2, {kind: "whisper", to: "b"}), line("3", 3)]).map(({id}) => id), ["3", "1"]));
  it("lists the same words of the same speaker once, the newest, unless other words of that speaker came between", () => {
    const say = (second: number, by: string, text: string) => line(String(second), second, {by, text}), ids = (...lines: Line[]) => latest(lines).map(({id}) => id);
    assert.deepEqual(ids(say(1, "a", "好"), say(2, "b", "好"), say(3, "a", "好")), ["3", "2"]);
    assert.deepEqual(ids(say(1, "a", "好"), say(2, "a", "走吧"), say(3, "a", "好")), ["3", "2", "1"]);
  });
});

describe("ago", () => {
  it("counts in tens of seconds, then in minutes", () => assert.deepEqual([3, 10, 59, 60, 150].map((now) => ago(at(0), now * 1000)), ["剛剛", "10 秒前", "50 秒前", "1 分鐘前", "2 分鐘前"]));
});

describe("goalOf", () => {
  it("leads to where the speaker is now", () => assert.deepEqual(goalOf(people({}).get("a"), "pier", 30000), {cell: "plaza", who: "a"}));
  it("leads to where it was said when the speaker has left, is in the monitor room or at the exam", () => {
    assert.deepEqual(goalOf(undefined, "pier", 30000), {cell: "pier"});
    assert.deepEqual(goalOf(people({room: "monitor"}).get("a"), "pier", 30000), {cell: "pier"});
    assert.deepEqual(goalOf(people({track: []}).get("a"), "pier", 30000), {cell: "pier"});
  });
  it("leads nowhere when neither is known", () => assert.equal(goalOf(undefined, undefined, 30000), null));
});

describe("unseen", () => {
  it("is true once there is a line that was not in the list before", () => assert.deepEqual([["1"], ["1", "2"]].map((ids) => unseen(ids.map((id) => ({id})), new Set(["1"]))), [false, true]));
});
