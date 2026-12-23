import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {Chatter} from "../chatter.ts";
import type {Line} from "../residents.ts";

const line = (id: string, by = id, text = `說話 ${id}`): Line => ({id, t: "", by, kind: "aloud", to: null, text});
const play = (chatter: Chatter, lines: Line[], far: (by: string) => number | null, until: number) => {
  let said: string[] = [];
  for (let time = 0; time <= until; time += 100) said = chatter.now(lines, time, 4, far).map(({line}) => line.id);
  return said;
};

describe("Chatter", () => {
  it("lets those nearest to the middle talk first, up to the most", () => {
    const lines = ["1", "2", "3", "4", "5", "6"].map((id) => line(id));
    assert.deepEqual(play(new Chatter(), lines, (by) => 1 - Number(by) / 10, 2500), ["6", "5", "4", "3"]);
  });
  it("gives the others a turn when a line has been read", () => {
    const chatter = new Chatter();
    const lines = ["1", "2", "3", "4", "5", "6"].map((id) => line(id));
    assert.ok(play(chatter, lines, (by) => Number(by) / 10, 6000).some((id) => id === "5" || id === "6"));
  });
  it("shows neither speakers out of sight nor two lines of one speaker", () => {
    const lines = [line("a", "x"), line("b", "x"), line("c", "hidden")];
    assert.deepEqual(play(new Chatter(), lines, (by) => by === "hidden" ? null : 0, 2000), ["a"]);
  });
});
