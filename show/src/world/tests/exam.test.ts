import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {readFileSync} from "node:fs";
import {COMES, HALL, LEAVES, SAYS, TELLS, WRITES, actAt, among, engaged, follow, lettering, placeOf, showOf} from "../exam.ts";
import type {Around, Examinee, Exams, Hall} from "../exam.ts";
import type {Cell} from "../map.ts";
import {merge} from "../residents.ts";
import type {Line, Point, Resident} from "../residents.ts";
import {TILE} from "../map.ts";

const iso = (ms: number) => new Date(ms).toISOString();
const examinee = (id: string, state: Examinee["state"], since: number): Examinee => ({id, name: `<b>${id}</b>`, color: 1, state, since: iso(since)});
const exams = (now: Examinee[], more: Partial<Exams> = {}): Exams => ({cell: "gate/exam", now, more: 0, passed: [], ...more});
const point = (ms: number, more: Partial<Point> = {}): Point => ({t: iso(ms), cell: "arch", at: [0.5, 0.8], do: "stand", ...more});
const people = (...list: (Partial<Resident> & {id: string})[]) => merge(new Map(), {now: iso(0), full: true, residents: list.map((one) => ({name: one.id, kind: "ai", color: 1, asleep: false, holding: [], track: [point(0)], ...one}))});
const line = (by: string, ms: number, more: Partial<Line> = {}): Line => ({id: `${by}${ms}`, t: iso(ms), by, kind: "aloud", to: null, text: "嗨", ...more});
const nobody: Around = {people: undefined, speech: [], ground: []};
const START = 1_000_000;
/** A page that has been open for a while, with nobody at the exam. */
const quiet = () => follow(null, exams([]), nobody, START, false)!;
/** Goes from one moment to the next: when, who is listed, and what is known of the island. */
const play = (steps: [number, Examinee[], Partial<Around>?][], from: Hall | null = quiet(), still = false) => steps.reduce<Hall | null>((hall, [at, now, around]) => follow(hall, exams(now), {...nobody, ...around}, START + at, still), from)!;
const phases = (hall: Hall, at: number, still = false) => showOf(hall, START + at, still).players.map(({one, act}) => `${one.id} ${act.phase}`);

describe("HALL", () => {
  it("has a seat at every desk of the picture that is laid over the people", () => {
    const desks = [...readFileSync(new URL("../../../../web/art/gate/exam-front-day.svg", import.meta.url), "utf8").matchAll(/translate\((-?\d+) (-?\d+)\)/g)].map(([, x, y]) => [Number(x), Number(y)]);
    assert.deepEqual(HALL.seats.map(({x, y}) => [x, y]), desks);
  });
});

describe("actAt", () => {
  const at = (state: Examinee["state"], decided: number | null, now: number, {seated = false, still = false} = {}) => actAt({one: examinee("a", state, 0), from: 0, seated, decided}, now, still).phase;
  it("walks in, writes for ten seconds and only then gets a result that was known long before", () => {
    const told = COMES + WRITES;
    assert.deepEqual([0, COMES - 1, COMES, told - 1, told, told + TELLS - 1, told + TELLS].map((now) => at("passed", 10, now)), ["comes", "comes", "writes", "writes", "told", "told", "over"]);
  });
  it("writes on until there is a result", () => assert.deepEqual([at("sitting", null, 90000), at("passed", 90000, 90000), at("passed", 90000, 90000 + TELLS)], ["writes", "told", "over"]));
  it("leaves after a result that sends it to rest", () => {
    const leaves = COMES + WRITES + TELLS;
    assert.deepEqual([leaves - 1, leaves, leaves + LEAVES - 1, leaves + LEAVES].map((now) => at("resting", 10, now)), ["told", "leaves", "leaves", "over"]);
  });
  it("does not walk in when it was there before the page", () => assert.deepEqual([at("sitting", null, 0, {seated: true}), at("passed", 10, WRITES - 1, {seated: true}), at("passed", 10, WRITES, {seated: true})], ["writes", "writes", "told"]));
  it("never walks without motion, and takes as long until the result", () => {
    const told = COMES + WRITES;
    assert.deepEqual([0, told - 1, told, told + TELLS - 1, told + TELLS].map((now) => at("resting", 10, now, {still: true})), ["writes", "writes", "told", "told", "over"]);
  });
});

describe("engaged", () => {
  const since = 10000, on = (one: Partial<Resident>, more: Partial<Around> = {}) => engaged("a", since, {...nobody, people: people({id: "a", ...one}, {id: "b"}), ...more});
  it("is false for somebody who has only appeared, standing or sitting, or is not there", () => {
    assert.deepEqual([on({track: [point(11000)]}), on({track: [point(5000, {do: "rest"}), point(11000, {do: "sit"})]}), engaged("a", since, nobody)], [false, false, false]);
  });
  it("is false for what was done before the exam", () => {
    assert.equal(on({track: [point(1000, {do: "walk"}), point(4000, {do: "sit"}), point(11000)], present: {do: "give", with: "b", t: iso(9000)}}, {speech: [line("a", 9000)]}), false);
  });
  it("is true once it speaks, walks, sits down or plays", () => {
    assert.ok(on({}, {speech: [line("a", 12000)]}));
    assert.ok(on({track: [point(11000), point(12000, {do: "walk"})]}));
    assert.ok(on({track: [point(5000), point(12000, {do: "walk"})]}));
    assert.ok(on({track: [point(11000), point(12000, {do: "sit"})]}));
    assert.ok(on({track: [point(11000, {do: "playing"})]}));
  });
  it("is true once it does something with somebody, whoever began", () => {
    const moments = [{id: "m", do: "hug", result: "offer" as const, from: "b", to: "a", cell: "arch", t: iso(12000), seconds: 9, text: ""}];
    assert.ok(on({moments}));
    assert.ok(on({present: {do: "give", with: "b", t: iso(12000)}}));
    assert.ok(on({}, {speech: [line("b", 12000, {kind: "whisper", to: "a"})]}));
    assert.ok(on({}, {ground: [{id: "g", cell: "arch", wrapped: true, by: "b", t: iso(1000), taken: {by: "a", t: iso(12000)}}]}));
    assert.ok(engaged("a", since, {...nobody, people: people({id: "a"}, {id: "b", present: {do: "give", with: "a", t: iso(12000)}})}));
  });
  it("is false for a sleeper that others do something with", () => assert.equal(on({asleep: true}, {speech: [line("b", 12000, {kind: "whisper", to: "a"})]}), false));
});

describe("follow", () => {
  const passed = examinee("a", "passed", START + 5000), sitting = examinee("a", "sitting", START), told = 5000 + COMES + WRITES;
  it("shows the whole exam of somebody who had passed before the page heard of it", () => {
    const [comes, writes, result, over] = [5000, 5000 + COMES, told, told + TELLS].map((at) => phases(play([[5000, [passed]], [at, [passed]]]), at));
    assert.deepEqual([comes, writes, result, over], [["a comes"], ["a writes"], ["a told"], []]);
  });
  it("does not begin again while the result is still listed", () => assert.deepEqual(phases(play([[5000, [passed]], [told + TELLS, [passed]], [50000, [passed]]]), 50000), []));
  it("begins again for a new exam after a result", () => {
    const again = examinee("a", "sitting", START + 60000);
    assert.deepEqual(phases(play([[5000, [examinee("a", "resting", START + 5000)]], [40000, [examinee("a", "resting", START + 5000)]], [61000, [again]]]), 61000), ["a comes"]);
  });
  it("ends at once when it speaks on the island, and stays over", () => {
    const hall = play([[5000, [sitting]], [8000, [passed], {speech: [line("a", START + 7000)]}], [9000, [passed]]]);
    assert.deepEqual([phases(hall, 9000), showOf(hall, START + 9000, false).hidden.size], [[], 0]);
  });
  it("goes on when it merely stands where it appeared", () => assert.deepEqual(phases(play([[5000, [sitting]], [8000, [passed], {people: people({id: "a", track: [point(START + 5001)]})}]]), 8000), ["a comes"]));
  it("removes somebody without a result who is not listed any more", () => assert.deepEqual(phases(play([[5000, [sitting]], [10000, []]]), 10000), []));
  it("shows of what it finds on opening only those who still sit, in their seats", () => {
    assert.deepEqual(phases(play([[6000, [passed, examinee("b", "resting", START), examinee("c", "sitting", START)]]], null), 6000), ["c writes"]);
  });
  it("skips a result that is no news, and one of somebody who was already seen on the island", () => {
    assert.deepEqual(phases(play([[30000, [passed]]]), 30000), []);
    const there = {people: people({id: "a", track: [point(START + 5001)]})};
    assert.deepEqual(phases(play([[5500, [], there], [6000, [passed], there]]), 6000), []);
    const asleep = {people: people({id: "a", asleep: true})};
    assert.deepEqual(phases(play([[4000, [], asleep], [6000, [passed], asleep]]), 6000), ["a comes"]);
  });
  it("fills the seats in order, and gives one that is free to the next who waits", () => {
    const all = Array.from({length: HALL.seats.length + 2}, (_, n) => examinee(`r${n}`, "sitting", START));
    const full = play([[1000, all]]), later = play([[1000, all], [2000, all.slice(1)]]);
    assert.deepEqual(showOf(full, START + 1000, false).players.map(({seat}) => seat), HALL.seats);
    assert.equal(showOf(full, START + 1000, false).waiting, 2);
    assert.deepEqual([later.visits.get(`r${HALL.seats.length}`)!.seat, later.visits.get("r1")!.seat, showOf(later, START + 2000, false).waiting], [0, 1, 1]);
    assert.ok(phases(later, 2000).includes(`r${HALL.seats.length} comes`));
  });
  it("lets those without a seat go to the island as soon as they have passed", () => {
    const all = Array.from({length: HALL.seats.length + 1}, (_, n) => examinee(`r${n}`, "sitting", START)), last = `r${HALL.seats.length}`;
    const hall = play([[1000, all], [3000, all.map((one) => one.id === last ? examinee(last, "passed", START + 3000) : one)]]);
    assert.equal(showOf(hall, START + 3000, false).hidden.has(last), false);
  });
  it("knows nothing without the field, and then takes the next list like that of a new page", () => {
    const shut = follow(play([[1000, [sitting]]]), undefined, nobody, START + 2000, false);
    assert.equal(shut, null);
    assert.deepEqual(phases(play([[6000, [passed]]], shut), 6000), []);
  });
});

describe("showOf", () => {
  const names = [{name: "<i>小浪</i>", at: iso(0)}, {name: "貝殼", at: iso(0)}];
  const wall = (now: Examinee[], more = 0) => { const {waiting, passed} = showOf(follow(quiet(), exams(now, {more, passed: names}), nobody, START, false)!, START, false); return {waiting, passed}; };
  it("has the names of those who passed on the wall only while nobody takes an exam", () => {
    assert.deepEqual([wall([]), wall([examinee("a", "sitting", START)])], [{waiting: 0, passed: ["<i>小浪</i>", "貝殼"]}, {waiting: 0, passed: []}]);
  });
  it("counts those whom the server does not list", () => assert.deepEqual(wall([], 3), {waiting: 3, passed: []}));
  it("changes its mark with every phase, so that a still picture is drawn again", () => {
    const hall = play([[5000, [examinee("a", "passed", START + 5000)]]], quiet(), true);
    assert.equal(new Set([5000, 5000 + COMES, 5000 + COMES + WRITES].map((at) => showOf(hall, START + at, true).mark)).size, 2);
  });
  it("says nothing but whether somebody is in", () => assert.deepEqual(SAYS, {passed: "考過了，歡迎進島", resting: "先去休息一下，晚點再來"}));
});

describe("lettering", () => {
  const measure = (text: string) => [...text].length, names = ["一一", "二二", "三三", "四四", "五五", "六六", "七七"];
  it("writes three names to a row and no more than two rows", () => {
    assert.deepEqual(lettering({waiting: 0, passed: names}, 16, measure), ["剛剛考過", "一一、二二、三三", "四四、五五、六六"]);
    assert.deepEqual(lettering({waiting: 0, passed: names.slice(0, 4)}, 16, measure), ["剛剛考過", "一一、二二、三三", "四四"]);
  });
  it("shortens a name that is too long and leaves the others whole", () => {
    assert.deepEqual(lettering({waiting: 0, passed: ["一一", "很長很長很長很長的名字", "。".repeat(30)]}, 14, measure), ["剛剛考過", "一一、很長很…、…"]);
  });
  it("tells how many have no seat instead of any name, and is empty with neither", () => assert.deepEqual([lettering({waiting: 3, passed: names}, 16, measure), lettering({waiting: 0, passed: []}, 16, measure)], [["還有 3 位在考"], []]));
});

describe("among", () => {
  const zone = people({id: "a"}, {id: "b"});
  it("takes those at the exam from their place on the island, and keeps the others", () => {
    const seen = among(zone, showOf(play([[1000, [examinee("a", "sitting", START)]]]), START + 1000, false))!;
    assert.deepEqual([...seen.values()].map(({id, name, track}) => [id, name, track.length]), [["b", "b", 1], ["a", "<b>a</b>", 0]]);
  });
  it("keeps the look of those at the exam", () => {
    const look = {kind: "cat"}, one = {...examinee("a", "sitting", START), look};
    assert.deepEqual(among(zone, showOf(play([[1000, [one]]]), START + 1000, false))!.get("a")!.look, look);
  });
  it("leaves out those who wait for a seat", () => {
    const all = [...HALL.seats.map((_, n) => examinee(`r${n}`, "sitting", START)), examinee("a", "sitting", START)];
    assert.equal(among(zone, showOf(play([[1000, all]]), START + 1000, false))!.has("a"), false);
  });
  it("changes nothing while nobody takes an exam", () => assert.deepEqual([among(zone, null), among(undefined, null)], [zone, undefined]));
});

describe("placeOf", () => {
  const cell = (id: string, col: number) => ({id, col, row: 2}) as Cell, hall = cell("exam", 0), pier = cell("pier", 1), seat = HALL.seats[0];
  const place = (phase: "comes" | "writes" | "leaves", gone: number) => placeOf({one: examinee("a", "sitting", 0), seat, act: {phase, gone}}, hall, pier);
  const there = [0.5 * TILE.w + seat.x, 3 * TILE.h + seat.y];
  const near = (at: number[], goal: number[]) => assert.ok(Math.hypot(at[0] - goal[0], at[1] - goal[1]) < 0.01, `${at} is not ${goal}`);
  it("comes from the pier to its seat, facing left", () => {
    assert.ok(place("comes", 0).at[0] > TILE.w && place("comes", 0).left);
    near(place("comes", 1).at, there); near(place("writes", 1).at, there);
  });
  it("goes back to the pier when it leaves", () => { near(place("leaves", 0).at, there); near(place("leaves", 1).at, place("comes", 0).at); });
});
