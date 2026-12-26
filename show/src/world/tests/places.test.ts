import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import {describe, it} from "node:test";
import {CROWD, Places, STANDING, seatsFor, signUnder} from "../places.ts";
import {overlap} from "../room.ts";
import {SMALL} from "../signs.ts";

const chair = {kind: "chair", x: 0, y: -100};
const make = () => new Places((cell) => cell === "beach" ? [chair, ...STANDING.slice(0, 2)] : undefined);

describe("Places", () => {
  it("never gives two residents the same place", () => {
    const places = make();
    const seats = Array.from({length: 12}, (_, n) => places.of(`r${n}`, "plaza", "stand"));
    assert.equal(new Set(seats).size, 12);
    assert.ok(!seats.includes(null));
    assert.equal(places.of("r12", "plaza", "stand"), null);
  });
  it("keeps a place until its resident leaves", () => {
    const places = make();
    const first = places.of("a", "plaza", "stand");
    places.of("b", "plaza", "stand"); places.settle();
    assert.equal(places.of("b", "plaza", "stand") === first, false); places.settle();
    assert.equal(places.of("c", "plaza", "stand"), first);
  });
  it("gives a copy the same places, and is not changed by it", () => {
    const places = make(), first = places.of("a", "plaza", "stand"), second = places.of("b", "plaza", "stand"), copy = places.copy();
    assert.deepEqual([copy.of("b", "plaza", "stand"), copy.of("a", "plaza", "stand")], [second, first]);
    copy.settle(); copy.settle(); copy.of("c", "plaza", "stand");
    assert.deepEqual([places.of("a", "plaza", "stand"), places.of("b", "plaza", "stand")], [first, second]);
  });
  it("offers a chair to those who sit, and only to them", () => {
    const places = make();
    assert.equal(places.of("a", "beach", "stand")!.kind, "stand");
    assert.equal(places.of("b", "beach", "sit"), chair);
    assert.equal(places.of("c", "beach", "sit")!.kind, "stand");
  });
  it("gives each bath to one bather only, and a place beside it to the rest", () => {
    const pool = [0, 60].map((x) => ({kind: "soak", x, y: -80})), beside = {kind: "stand", x: 150, y: -8}, places = new Places(() => [...pool, beside]);
    assert.deepEqual(["a", "b", "c"].map((id) => places.of(id, "bigpool", "soak")), [...pool, beside]);
    assert.equal(new Places(() => [...pool, beside]).of("a", "bigpool", "stand"), beside);
    for (const doing of ["sit", "rest", "sand"] as const) assert.equal(new Places(() => [...pool, beside]).of("a", "bigpool", doing), beside);
  });
  it("keeps the places at the news stand for the press, and the first for the editor", () => {
    const wall = [{kind: "editor", x: 122, y: -52}, {kind: "press", x: 58, y: -52}, ...STANDING.slice(0, 2)], places = new Places(() => wall), kinds = (list: [string, Parameters<Places["of"]>[2]][]) => list.map(([id, doing]) => places.of(id, "wall", doing)?.kind);
    assert.deepEqual(kinds([["a", "stand"], ["b", "sit"], ["c", "rest"]]), ["stand", "stand", undefined]);
    assert.deepEqual(kinds([["r", "reporter"], ["s", "reporter"], ["e", "editor"]]), ["press", undefined, "editor"]);
  });
  it("leaves out a place that hides the face of somebody, as long as there are others", () => {
    const [front, behind, apart] = [[0, -10], [4, -40], [90, -10]].map(([x, y]) => ({kind: "stand", x, y})), places = new Places(() => [front, behind, apart]);
    assert.deepEqual(["a", "b", "c"].map((id) => places.of(id, "beach", "stand")), [front, apart, behind]);
  });
  it("keeps those apart who go the same way, each in one lane until it arrives", () => {
    const places = make(), lanes = () => ["a", "b", "c"].map((id) => places.laneOf(id, "rink", "igloo"));
    assert.deepEqual(lanes(), [0, 1, 2]); places.settle();
    places.laneOf("b", "rink", "igloo"); places.settle();
    assert.deepEqual([places.laneOf("b", "rink", "igloo"), places.laneOf("d", "igloo", "rink")], [1, 0]);
  });
});

describe("seatsFor", () => {
  const read = (path: string) => JSON.parse(readFileSync(new URL(`../../../../${path}`, import.meta.url), "utf8"));
  const {seats, clear} = read("web/art/cells.json"), {islands}: {islands: {id: string; cells: {id: string; col: number; row: number}[]}[]} = read("internal/world/world.json");
  const cells = islands.filter(({id}) => seats[id]).flatMap(({id, cells}) => cells.filter((cell) => cell.id !== "pier" && seats[id][cell.id].length).map((cell) => {
    const below = cells.find(({col, row}) => col === cell.col && row === cell.row + 1), under: [number, number, number, number][] = below ? clear[id][below.id] : [];
    return {name: `${id}/${cell.id}`, own: seats[id][cell.id] as typeof STANDING, all: seatsFor(seats[id][cell.id], [...clear[id][cell.id], ...SMALL[id]?.[cell.id] ?? []], under), under};
  }));
  it("has room for ten who stand in the square of the snowmen, and for eight or more who stand or sit in every cell", () => {
    const standing = new Map(cells.map(({name, all}) => { const places = new Places(() => all); return [name, Array.from({length: CROWD}, (_, n) => places.of(`r${n}`, "", "stand")).filter(Boolean).length]; }));
    assert.equal(standing.get("snow/snowmen"), 10);
    assert.deepEqual(cells.filter(({name, all}) => standing.get(name)! + all.filter(({kind}) => kind === "bench" || kind === "ground").length < 8).map(({name}) => name), []);
  });
  it("puts nobody in front of the face of somebody else", () => { for (const {name, own, all} of cells) for (const one of all.filter((seat) => !own.includes(seat))) for (const other of all) assert.ok(other === one || Math.abs(one.x - other.x) >= 44 || Math.abs(one.y - other.y) >= 44, `${name} ${one.x},${one.y}`); });
  it("lets nobody stand behind the juice bar or anything else in the cell below", () => {
    const tower = cells.find(({name}) => name === "gate/belltower")!;
    assert.deepEqual(tower.own.filter((seat) => !tower.all.includes(seat)).map(({x, y}) => [x, y]), [[-91, -10], [-33, -15]]);
    for (const {name, all, under} of cells) for (const {kind, x, y} of all) for (const [left, top, w, h] of under) assert.ok(kind !== "stand" || overlap({x: x - 24, y: y - 95, w: 48, h: 95}, {x: left, y: top + 235, w, h}) <= 48 * 95 * 0.1, `${name} ${x},${y}`);
  });
  it("adds nothing where nobody may stand or where there is room", () => assert.deepEqual([seatsFor([], [], []), seatsFor(STANDING, [], [])], [[], STANDING]));
});

describe("signUnder", () => {
  const sides = [{kind: "play", view: "side" as const, x: -112, y: -120}, {kind: "play", view: "side" as const, x: 112, y: -120}];
  it("hangs in the middle below a table with nobody in front", () => {
    const {at, shift} = signUnder({y: -84}, [...sides, ...STANDING]);
    assert.deepEqual([at, shift[0]], [[0, -84], 0]); assert.ok(shift[1] > 0);
  });
  it("leaves the player in front of a round table and the name free at every scale", () => {
    const {at, shift} = signUnder({y: -74}, [...sides, {kind: "play", view: "back", x: 0, y: -50}]);
    for (const scale of [0.4, 0.61, 0.77, 2.3]) assert.ok(at[0] * scale + shift[0] + 36 < -3 * Math.max(10, 10.5 * scale), `at ${scale}`);
    assert.equal(at[1], -74);
  });
});
