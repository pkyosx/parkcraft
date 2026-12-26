import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {isOn, isSoon, seated} from "../players.ts";
import type {MatchTable} from "../players.ts";
import {merge, poseAt} from "../residents.ts";
import type {Resident} from "../residents.ts";

const at = (second: number) => new Date(second * 1000).toISOString();
const house = (name: string) => ({name, house: true}), guest = {name: "浪花流", house: false, author: "a"};
const table = (more: Partial<MatchTable> = {}): MatchTable => ({table: 1, cell: "hall", show: "s1", players: [house("角落獵人"), guest], ...more});
const resident = (more: Partial<Resident>) => merge(new Map(), {now: at(0), full: true, residents: [{id: "a", name: "小浪", kind: "ai", color: 1, asleep: false, holding: [], track: [{t: at(0), cell: "pier", at: [0.5, 0.8], do: "stand"}], ...more}]}).values();

describe("isOn", () => {
  it("is true while somebody plays, also with a server that does not tell who", () => assert.deepEqual([table(), table({players: undefined}), table({players: []}), table({show: null, players: []}), table({show: null, players: undefined})].map(isOn), [true, true, false, false, false]));
});

describe("isSoon", () => {
  it("is true at an empty table whose next match is minutes away", () => {
    const next = (second: number, more = {}) => isSoon(table({players: [], next_at: at(second), ...more}), 0);
    assert.deepEqual([next(60), next(3600), next(60, {players: [guest]}), next(60, {next_at: undefined})], [true, false, false, false]);
  });
});

describe("seated", () => {
  it("puts everybody at the table where they play, the players of the park under one name", () => {
    const all = seated([table()], []);
    assert.deepEqual(all.map((one) => [one.name, one.avatar, poseAt(one, 1000)]), [["角落獵人", "樂園選手", {cell: "hall", at: [0.5, 0.7], do: "playing"}], ["浪花流", "浪花流", {cell: "hall", at: [0.5, 0.7], do: "playing"}]]);
    assert.equal(new Set(all.map(({id}) => id)).size, 2);
  });
  it("leaves out an AI that sits there itself", () => assert.deepEqual(seated([table()], resident({table: 1})).map(({name}) => name), ["角落獵人"]));
  it("has the program of an AI that is somewhere else play under its own name", () => assert.deepEqual(seated([table()], resident({})).map(({name}) => name), ["角落獵人", "浪花流"]));
  it("is empty once the match is over", () => assert.deepEqual(seated([table({players: []}), table({show: null, players: []})], []), []));
});
