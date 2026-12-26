// The music player without a browser: node --experimental-strip-types --test checks/tunes.test.mjs
import assert from "node:assert/strict";
import {readdirSync} from "node:fs";
import {beforeEach, mock, test} from "node:test";

import {nearest} from "../src/grid/grid.ts";

let tunes, tap, context, fetched, aborted, session;
const settle = async () => { for (let i = 0; i < 20; i++) await Promise.resolve(); };
/** The viewer waits, and so does the music. */
const wait = async (ms) => { if (context?.state === "running") context.currentTime += ms / 1000; mock.timers.tick(ms); await settle(); };
class Node { constructor(_, options) { Object.assign(this, options); this.plan = []; this.gain = {setTargetAtTime: (to, at) => this.plan.push([to, at]), cancelScheduledValues: () => { this.plan = []; }}; } connect(to) { this.next = to; return to; } }
class Source extends Node { constructor(on, options) { super(on, options); context.sources.push(this); } start(when, offset) { Object.assign(this, {when, offset}); } stop(when) { this.end = when; } }
class Context {
  constructor() { context = this; this.state = "suspended"; this.currentTime = 0; this.sources = []; }
  async resume() { if (this.state !== "running") { this.state = "running"; this.onstatechange?.(); } }
  async suspend() { this.state = "suspended"; this.onstatechange?.(); }
  async decodeAudioData(data) { return data; }
}
let page = 0;
async function open() {
  context = null; fetched = []; aborted = [];
  const store = (map) => ({getItem: (key) => map.get(key) ?? null, setItem: (key, value) => map.set(key, value)});
  const define = (name, value) => Object.defineProperty(globalThis, name, {configurable: true, writable: true, value});
  define("document", {hidden: false, addEventListener(type, run) { this[type] = run; }}); define("addEventListener", (type, run) => { if (type === "pointerup") tap = () => run({target: {}}); }); define("navigator", {});
  define("localStorage", store(new Map())); define("sessionStorage", store(session));
  define("AudioContext", Context); define("GainNode", Node); define("AudioBufferSourceNode", Source);
  define("fetch", async (file, {signal}) => { fetched.push(file.slice(7, -4)); signal.addEventListener("abort", () => aborted.push(file.slice(7, -4))); return {ok: true, arrayBuffer: async () => file}; });
  ({tunes} = await import(`../src/tunes.ts?${++page}`));
  tunes.subscribe(() => {});
}
const last = () => context.sources.at(-1);
beforeEach(async () => { mock.timers.reset(); mock.timers.enable({apis: ["setTimeout", "Date"], now: 1e12}); session = new Map(); await open(); });

test("nothing is fetched until the first tap", async () => {
  tunes.set(false, "day", "reversi"); await wait(5000);
  assert.deepEqual(fetched, []);
  tap(); await settle();
  assert.deepEqual(fetched, ["reversi-day"]);
  assert.equal(last().offset, 0);
});
test("a tap before the tune is known counts", async () => {
  tap(); await settle();
  assert.deepEqual(fetched, []);
  tunes.set(false, "day", "gate"); await settle();
  assert.deepEqual(fetched, ["gate-day"]);
});
test("another island goes on from the same place in the tune", async () => {
  tunes.set(false, "day", "gate"); tap(); await settle(); await wait(30000);
  tunes.set(false, "day", "hearts"); await settle(); await wait(1500);
  assert.equal(last().buffer, "/tunes/hearts-day.mp3");
  assert.ok(Math.abs(last().offset - 31.5) < 1e-6, String(last().offset));
  assert.ok(context.sources[0].end > context.currentTime);
});
test("the sky changes in the middle of a tune, also after many rounds", async () => {
  tunes.set(false, "day", "gate"); tap(); await settle(); await wait(250000);
  tunes.set(false, "dusk", "gate"); await settle(); await wait(1500);
  assert.equal(last().buffer, "/tunes/gate-dusk.mp3");
  assert.ok(Math.abs(last().offset - 11.5) < 1e-6, String(last().offset));
});
test("two islands are not heard at the same time, two skies of one island are", async () => {
  tunes.set(false, "day", "gate"); tap(); await settle(); await wait(8500);
  tunes.set(false, "day", "hearts"); await settle(); await wait(1500);
  const [gate, hearts] = context.sources;
  assert.deepEqual(gate.next.plan.at(-1), [0, 10]);
  assert.equal(gate.end, 13);
  assert.deepEqual(hearts.next.plan, [[0.74, 11]]);
  assert.ok(Math.abs(hearts.offset - 10) < 1e-6, String(hearts.offset));
  tunes.set(false, "day", "gate"); await settle(); await wait(8500);
  tunes.set(false, "dusk", "gate"); await settle(); await wait(1500);
  const [, , day, dusk] = context.sources;
  assert.deepEqual(day.next.plan.at(-1), [0, 20]);
  assert.equal(day.end, 26);
  assert.deepEqual(dusk.next.plan, [[0.74, 20]]);
});
test("time while the page was hidden does not count", async () => {
  tunes.set(false, "day", "gate"); tap(); await settle(); await wait(10000);
  document.hidden = true; document.visibilitychange(); await settle(); await wait(60000);
  document.hidden = false; document.visibilitychange(); await settle();
  tunes.set(false, "night", "gate"); await settle(); await wait(1500);
  assert.ok(Math.abs(last().offset - 11.5) < 1e-6, String(last().offset));
});
test("islands that are only passed are not fetched", async () => {
  tunes.set(false, "day", "gate"); tap(); await settle(); await wait(5000);
  for (const island of ["reversi", "hearts", "snow"]) { tunes.set(false, "day", island); await settle(); await wait(500); }
  await wait(1500);
  assert.deepEqual(fetched, ["gate-day", "snow-day"]);
  tunes.set(false, "day", "reversi"); await settle(); await wait(500); tunes.set(false, "day", "snow"); await settle(); await wait(3000);
  assert.deepEqual(fetched, ["gate-day", "snow-day"]);
  assert.equal(context.sources.length, 2);
});
test("leaving during a download stops it", async () => {
  tunes.set(false, "day", "gate"); tap(); await settle();
  const answer = globalThis.fetch; let send;
  globalThis.fetch = (file, options) => { answer(file, options); return new Promise((done) => { send = () => done({ok: true, arrayBuffer: async () => file}); }); };
  tunes.set(false, "day", "reversi"); await settle(); await wait(1500);
  globalThis.fetch = answer;
  tunes.set(false, "day", "hearts"); await settle(); send(); await settle(); await wait(1500);
  assert.deepEqual(aborted, ["reversi-day"]);
  assert.deepEqual(context.sources.map(({buffer}) => buffer), ["/tunes/gate-day.mp3", "/tunes/hearts-day.mp3"]);
});
test("every island has a file for every sky, an unknown island plays that of the park", async () => {
  tunes.set(false, "day", "football"); tap(); await settle(); await wait(2000);
  assert.deepEqual(fetched, ["gate-day"]);
  const files = readdirSync(new URL("../../web/tunes/", import.meta.url));
  for (const island of ["reversi", "hearts", "lighthouse", "snow", "ninetynine", "bluff", "onsen", "market"]) for (const sky of ["day", "dusk", "night"]) {
    tunes.set(false, sky, island); await settle(); await wait(1500);
    assert.equal(fetched.at(-1), `${island}-${sky}`);
    assert.ok(files.includes(`${island}-${sky}.mp3`), `${island}-${sky}`);
  }
});
test("Christmas has another beat and starts at its beginning", async () => {
  tunes.set(false, "day", "gate"); tap(); await settle(); await wait(30000);
  tunes.set(true, "night", "gate"); await settle(); await wait(1500);
  assert.equal(last().buffer, "/tunes/christmas-night.mp3");
  assert.equal(last().offset, 0);
  assert.equal(last().loopEnd, 80.5);
});
test("a key moment hushes the music, the longest of them counts", async () => {
  tunes.hush(2);
  tunes.set(false, "day", "gate"); tap(); await settle(); await wait(1000);
  const out = last().next.next;
  tunes.hush(4); await wait(1000); tunes.hush(1);
  assert.deepEqual(out.plan, [[0.35, 2], [1, 5]]);
  await wait(9000); tunes.hush(1);
  assert.deepEqual(out.plan, [[0.35, 11], [1, 12]]);
});
test("the music is softer beside the other sounds, also in a hush", async () => {
  tunes.share(true); tunes.set(false, "day", "gate"); tap(); await settle();
  const out = last().next.next, beside = 0.5 / 0.74;
  tunes.hush(2);
  assert.deepEqual(out.plan, [[0.35 * beside, 0], [beside, 2]]);
  tunes.share(false);
  assert.deepEqual(out.plan.at(-1), [1, 2]);
});
test("coming from Christmas starts at the beginning as well", async () => {
  tunes.set(true, "night"); tap(); await settle(); await wait(30000);
  tunes.set(false, "night", "gate"); await settle(); await wait(1500);
  assert.equal(last().buffer, "/tunes/gate-night.mp3");
  assert.equal(last().offset, 0);
});
test("the island nearest to the middle of the screen", () => {
  const lands = [{id: "a", at: [0, 0], size: [10, 10]}, {id: "b", at: [20, 0], size: [10, 10]}];
  for (const [point, want] of [[[5, 5], "a"], [[14, 5], "a"], [[16, 5], "b"], [[25, 30], "b"], [[-9, -9], "a"]]) assert.equal(nearest(lands, point).id, want);
  assert.equal(nearest([], [0, 0]), undefined);
});
test("the next page goes on where this one was, on another island too", async () => {
  tunes.set(false, "day", "gate"); tap(); await settle(); await wait(20000);
  await open();
  tunes.set(false, "day", "reversi"); await wait(1000); tap(); await settle();
  assert.ok(Math.abs(last().offset - 21) < 1e-6, String(last().offset));
});
