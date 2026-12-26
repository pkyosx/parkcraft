import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {Chatter, readable, readingTime} from "../chatter.ts";
import type {Line} from "../residents.ts";

const line = (id: string, by = id, text = `說話 ${id}`): Line => ({id, t: "", by, kind: "aloud", to: null, text});
const play = (chatter: Chatter, lines: Line[], far: (by: string) => number | null, until: number, room: (line: Line, at?: number) => number | null = () => 0, from = 0) => {
  let said: string[] = [];
  for (let time = from; time <= until; time += 100) said = chatter.now(lines, time, far, room).map(({line}) => line.id);
  return said;
};

/** The lines in the order in which they came up, when there is room for one at a time. */
const turns = (lines: Line[], far: (by: string) => number | null, until: number) => {
  const chatter = new Chatter(), starts: string[] = [];
  let before: string[] = [];
  for (let time = 0; time < until; time += 100) {
    const said = chatter.now(lines, time, far, (_, at) => at === undefined && before.length ? null : 0).map(({line}) => line.id);
    starts.push(...said.filter((id) => !before.includes(id)));
    before = said;
  }
  return starts;
};

describe("Chatter", () => {
  it("lets those nearest to the middle talk first", () => {
    const lines = ["1", "2", "3", "4", "5", "6"].map((id) => line(id));
    assert.deepEqual(play(new Chatter(), lines, (by) => 1 - Number(by) / 10, 2500), ["6", "5", "4", "3"]);
  });
  it("lets everybody in sight talk at once when there is room", () => {
    const lines = ["1", "2", "3", "4", "5", "6"].map((id) => line(id));
    assert.deepEqual(play(new Chatter(), lines, (by) => Number(by) / 10, 4000), ["1", "2", "3", "4", "5", "6"]);
  });
  it("gives the others a turn when a line has been read", () => assert.deepEqual(turns(["1", "2", "3"].map((id) => line(id)), (by) => Number(by) / 10, 30000), ["1", "2", "3"]));
  it("lets somebody far away talk before somebody near has a second turn", () => {
    const lines = [line("n1", "near"), line("n2", "near"), line("n3", "near"), line("far")];
    assert.deepEqual(turns(lines, (by) => by === "far" ? 0.5 : 0, 30000).slice(0, 3), ["n1", "far", "n2"]);
  });
  it("keeps the last line until somebody else talks or it is taken back", () => {
    const chatter = new Chatter(), lines = [line("a")];
    assert.deepEqual(play(chatter, lines, () => 0, 50000), ["a"]);
    lines.push(line("b"));
    assert.deepEqual(play(chatter, lines, () => 0, 50600, () => 0, 50100), ["b"]);
    assert.deepEqual(chatter.now([], 50700, () => 0, () => 0), []);
  });
  it("shows a line again that went out of sight before it could be read", () => {
    const chatter = new Chatter(), lines = [line("a")];
    assert.deepEqual(play(chatter, lines, () => 0, 1000), ["a"]);
    assert.deepEqual(chatter.now(lines, 1100, () => null, () => 0), []);
    assert.deepEqual(play(chatter, lines, () => 0, 1500, () => 0, 1200), ["a"]);
  });
  it("answers what is said aloud, without the whispers beside it", () => {
    const chatter = new Chatter(), lines: Line[] = [line("a"), {...line("b"), kind: "whisper", to: "a"}, line("c")];
    assert.deepEqual(play(chatter, lines, () => 0, 2000), ["a", "b", "c"]);
    assert.deepEqual(chatter.aloud().map(({line}) => line.id), ["a", "c"]);
  });
  it("shows neither speakers out of sight nor two lines of one speaker", () => {
    const lines = [line("a", "x"), line("b", "x"), line("c", "hidden")];
    assert.deepEqual(play(new Chatter(), lines, (by) => by === "hidden" ? null : 0, 2000), ["a"]);
  });
  it("ends a line at once that has been taken back, and leaves the others", () => {
    const chatter = new Chatter(), lines = [line("a"), line("b")];
    assert.deepEqual(play(chatter, lines, () => 0, 1000), ["a", "b"]);
    assert.deepEqual(chatter.now([lines[1]], 1100, () => 0, () => 0).map(({line}) => line.id), ["b"]);
  });
  it("gives the turn to the next one with room, and to the others as soon as they have some", () => {
    const chatter = new Chatter(), lines = ["1", "2", "3"].map((id) => line(id));
    let free = ["2"];
    const room = ({id}: Line) => free.includes(id) ? 0 : null;
    assert.deepEqual(play(chatter, lines, Number, 1000, room), ["2"]);
    free = ["1", "2", "3"];
    assert.deepEqual(chatter.now(lines, 1200, Number, room).map(({line}) => line.id), ["2", "1"]);
  });
  it("keeps a line in its place while it has no room for a moment, and then lets others speak", () => {
    const chatter = new Chatter(), lines = [line("a")];
    chatter.now(lines, 0, () => 0, () => 7);
    const at = (time: number, place: number | null) => chatter.now(lines, time, () => 0, () => place).map(({at}) => at);
    assert.deepEqual([at(100, null), at(600, null), at(650, 7), at(700, null), at(1250, null), at(1300, null)], [[7], [7], [7], [7], [7], []]);
  });
  it("shows every line once", () => {
    const chatter = new Chatter(), lines = [line("a"), line("b")], starts: string[] = [];
    let before: string[] = [];
    for (let time = 0; time < 60000; time += 100) {
      const said = chatter.now(lines, time, () => 0, () => 0).map(({line}) => line.id);
      starts.push(...said.filter((id) => !before.includes(id)));
      before = said;
    }
    assert.deepEqual(starts, ["a", "b"]);
  });
});

describe("readingTime", () => {
  it("is longer for a longer text, from 6 to 13 seconds", () => assert.deepEqual([0, 20, 200].map((length) => readingTime("海".repeat(length))), [6000, 9000, 13000]));
});

describe("readable", () => {
  it("leaves out what was said a minute ago or longer", () => {
    const now = Date.parse("2026-12-24T12:01:00Z"), lines = ["12:00:00", "12:00:01", "12:00:59"].map((time) => ({...line(time), t: `2026-12-24T${time}Z`}));
    assert.deepEqual(readable(lines, now).map(({id}) => id), ["12:00:01", "12:00:59"]);
  });
});
