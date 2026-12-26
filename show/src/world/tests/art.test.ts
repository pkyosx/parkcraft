import assert from "node:assert/strict";
import {afterEach, beforeEach, describe, it} from "node:test";
import {Art} from "../art.ts";
import type {Sky} from "../map";

const late = new Set<string>(), asked: string[] = [], made: {width: number}[] = [];
class Picture {
  naturalWidth = 450;
  naturalHeight = 400;
  private url = "";
  set src(url: string) { this.url = url; asked.push(url); }
  decode() { return late.has(this.url) ? new Promise(() => {}) : Promise.resolve(); }
}
const canvas = () => { const one = {width: 0, height: 0, getContext: () => ({drawImage() {}})}; made.push(one); return one; };
Object.assign(globalThis, {Image: Picture, document: {createElement: canvas}, fetch: async () => ({json: async () => ({cells: ["a/pier", "b/pier"], seats: {}, clear: {}, tables: {}, weather: {}})})});
const come = () => new Promise((done) => setTimeout(done));

describe("turn", () => {
  let art: Art;
  const both: [string, string[]][] = [["a", ["pier"]], ["b", ["pier"]]];
  const turn = async (sky: Sky, now: number) => { art.turn(sky, both, now); await come(); return art.turn(sky, both, now); };
  beforeEach(async () => { late.clear(); asked.length = made.length = 0; art = new Art(() => {}); await come(); });

  it("keeps the old sky until every island in sight is there in the new one", async () => {
    assert.equal(await turn("day", 0), "day");
    late.add("/art/b/pier-night.svg");
    assert.equal(await turn("night", 1000), "day");
    late.clear();
    assert.equal(await turn("dusk", 2000), "dusk");
  });
  it("shows the islands in the new sky at once", async () => {
    await turn("day", 0);
    assert.equal(await turn("night", 1000), "night");
    assert.equal(art.arrival("a", ["pier"], "night", 1000), 1);
  });
  it("does not wait forever for a picture that never comes", async () => {
    await turn("day", 0);
    late.add("/art/a/ground-night.svg");
    assert.equal(await turn("night", 1000), "day");
    assert.equal(await turn("night", 7000), "night");
  });
  it("frees the pictures of the old sky and asks for them again when it returns", async () => {
    await turn("day", 0);
    art.get("a/pier", "day", 512, "/art/xmas/a/pier.svg"); await come(); art.get("a/pier", "day", 512, "/art/xmas/a/pier.svg");
    assert.ok(made.length && made.every(({width}) => width));
    await turn("night", 1000);
    assert.ok(made.every(({width}) => !width));
    asked.length = 0;
    assert.equal(await turn("day", 9000), "day");
    assert.ok(asked.includes("/art/a/pier-day.svg"));
  });
});

const plain = () => ({width: 0, height: 0, getContext: () => ({drawImage() {}})});
const had = {fetch: globalThis.fetch, Image: globalThis.Image, document: globalThis.document};
const settled = () => new Promise((done) => setTimeout(done, 5));

describe("Art", () => {
  beforeEach(() => Object.assign(globalThis, {
    fetch: async () => ({json: async () => ({cells: ["gate/pier"], seats: {}, clear: {}, tables: {}, weather: {}})}),
    Image: class { src = ""; naturalWidth = 100; naturalHeight = 100; decode = async () => {}; },
    document: {createElement: plain},
  }));
  afterEach(() => { Object.assign(globalThis, had); });

  it("asks for a frame once an island is there, which then shows it", async () => {
    let frames = 0;
    const art = new Art(() => { frames++; });
    await settled();
    assert.equal(art.arrival("gate", ["pier"], "day", 0), 0);
    await settled();
    frames = 0;
    assert.equal(art.arrival("gate", ["pier"], "day", 100), 0);
    assert.equal(frames, 1);
    assert.equal(art.arrival("gate", ["pier"], "day", 450), 1);
    assert.equal(frames, 1);
  });
  it("asks for a frame for every sharper picture that has to wait for its turn", async () => {
    let frames = 0;
    const art = new Art(() => { frames++; }), both = (width: number) => ["ground", "pier"].map((name) => art.get(`gate/${name}`, "day", width)!.width);
    ["ground", "pier"].forEach((name) => art.get(`gate/${name}`, "day", 100));
    await settled();
    art.frame(); both(100);
    frames = 0;
    art.frame(); assert.deepEqual(both(500), [512, 128]); assert.equal(frames, 1);
    art.frame(); assert.deepEqual(both(500), [512, 512]); assert.equal(frames, 1);
  });
});
