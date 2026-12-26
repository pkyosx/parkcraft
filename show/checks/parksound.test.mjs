// The sounds of the islands without a browser: node --experimental-strip-types --test checks/parksound.test.mjs
import assert from "node:assert/strict";
import {beforeEach, describe, mock, test} from "node:test";

let context, fetched, missing, store;
const settle = async () => { for (let i = 0; i < 20; i++) await Promise.resolve(); };
class Param { constructor(value = 0) { this.value = value; this.plan = []; } setTargetAtTime(to, at, pace) { this.plan.push({to, at, pace}); } setValueAtTime() {} linearRampToValueAtTime() {} cancelScheduledValues() { this.plan = []; } }
class Node { constructor(_, {gain, pan, frequency, ...options} = {}) { Object.assign(this, options); this.gain = new Param(gain); this.pan = new Param(pan); this.frequency = new Param(frequency); } connect(to) { this.next = to; return to; } disconnect() { this.next = null; } }
class Source extends Node { constructor(on, options) { super(on, options); this.name = options.buffer?.name; context.sources.push(this); } start(at) { this.at = at; } stop(at = context.currentTime) { this.end = at; } }
class Context {
  constructor() { context = this; this.state = "suspended"; this.currentTime = 0; this.sources = []; }
  async resume() { if (this.state !== "running") { this.state = "running"; this.onstatechange?.(); } }
  async suspend() { this.state = "suspended"; this.onstatechange?.(); }
  async decodeAudioData(name) { return {name, duration: 1}; }
}
const define = (name, value) => Object.defineProperty(globalThis, name, {configurable: true, writable: true, value});
define("location", {search: ""}); define("navigator", {}); define("addEventListener", () => {});
define("document", {hidden: false, addEventListener(type, run) { this.runs = {...this.runs, [type]: [...this.runs?.[type] ?? [], run]}; }});
define("localStorage", {getItem: (key) => store.get(key) ?? null, setItem: (key, value) => store.set(key, value)});
store = new Map();
const {listen, near, ofWorld, ofGrid, parkSound, Strait} = await import("../src/parksound.ts");
const {sound} = await import("../src/sound.ts");

const place = (id, x, y, ground = "石板") => ({id, x, y, ground});
const GATE = [["breeze", 0, 0, "木棧道"], ["arch", 1, 0], ["belltower", 2, 0], ["wall", 0, 1, "草地"], ["plaza", 1, 1], ["juice", 2, 1, "木棧道"], ["jail", 3, 1], ["pier", 1, 2, "木棧道"], ["luggage", 2, 2, "沙地"], ["cliff", 3, 2, "草地"]].map(([id, x, y, ground]) => place(`gate/${id}`, x, y, ground));
const SNOW = [place("snow/pier", 21, 2, "木棧道"), place("snow/rink", 21, 1, "冰面")];
const PLAZA = {x: 1, y: 1};
const LOCAL = ["pier", "plaza", "promenade", "arch", "belltower", "notes", "juicebar", "beach", "cliff", "jail"];
const view = (more = {}) => ({time: 1000, ear: PLAZA, half: 1, far: 0, phone: false, sky: "day", places: GATE, residents: [], boats: [], followed: null, ...more});
const one = (id, more = {}) => ({id, ...PLAZA, walks: false, sits: false, holds: [], ...more});
const hear = (now, before = null, lasts = () => 1) => listen(view(now), before, lasts, () => 0.5);
const names = ({effects}) => effects.map(({sound: name}) => name);
/** Everybody takes one more step between two pictures. */
function steps(people, more = {}, lasts) {
  const before = hear({...more, residents: people.map((who) => ({...who, walks: true, steps: 0.9}))});
  return hear({...more, time: 1016, residents: people.map((who) => ({...who, walks: true, steps: 1.1}))}, before.memory, lasts);
}
const crowd = (count, more = {}) => Array.from({length: count}, (_, n) => one(`r${n}`, {x: 1 + n * 0.02, ...more}));
const local = ({blend}) => Object.keys(blend).filter((loop) => LOCAL.includes(loop));

describe("near", () => {
  test("a place is heard in full up to half its width", () => assert.deepEqual([near(0), near(0.5)], [1, 1]));
  test("a place gets softer all the way from 0.5 to 1.5", () => { const heard = [0.5, 0.7, 0.9, 1, 1.2, 1.4].map(near); assert.deepEqual(heard, [...heard].sort((a, b) => b - a)); assert.equal(near(1), 0.5); });
  test("a place is silent from 1.5 on", () => assert.deepEqual([near(1.5), near(9)], [0, 0]));
});

describe("listen", () => {
  test("between two places both are heard", () => assert.deepEqual(local(hear({ear: {x: 1, y: 1.5}, places: GATE.filter(({id}) => /plaza|pier/.test(id))})).sort(), ["pier", "plaza"]));
  test("a place beside the picture is at most six tenths to that side", () => {
    const {blend} = hear({ear: {x: 1.9, y: 1}, half: 0.2, places: GATE.filter(({id}) => /plaza|jail/.test(id))});
    assert.deepEqual([blend.plaza.pan, blend.jail.pan], [-0.6, 0.6]);
  });
  test("an effect on the left edge is six tenths to the left", () => assert.equal(steps([one("a", {x: 0.5})], {half: 0.5}).effects[0].pan, -0.6));
  for (const [far, sea, plaza, step] of [[0, 0.6, 1, 1], [1, 0.8, 0.3, 0], [2, 1, 0, 0], [0.5, 0.7, 0.65, 0.5]]) test(`the zoom ${far} has the levels of the table`, () => {
    const only = [place("gate/plaza", 1, 1)], {blend} = hear({far, places: only});
    assert.ok(Math.abs(blend.birds.level / 0.3 - sea) < 1e-9);
    assert.ok(Math.abs((blend.plaza?.level ?? 0) / 1.6 - plaza) < 1e-9);
    assert.ok(Math.abs((steps([one("a")], {far, places: only}).effects[0]?.gain ?? 0) / 0.55 - step) < 1e-9);
  });
  test("high tones go away with the distance", () => assert.deepEqual([0, 1, 2].map((far) => hear({far}).hertz), [18000, 9000, 5000]));
  test("a whole island still has its boats", () => {
    const boats = [{id: "b", x: 1, y: 2, leave: 0, arrive: 1010}], far = 1, before = hear({far, boats});
    assert.deepEqual(names(hear({far, boats, time: 1016}, before.memory)), ["boat_land"]);
  });
  test("a bell is heard from the other end of a whole island", () => {
    const rings = [{at: 1010, x: 2, y: 0}], more = {far: 1, rings, ear: {x: 0, y: 2}};
    assert.deepEqual(names(hear({...more, time: 1016}, hear(more).memory)), ["bell"]);
  });
  test("the whole park has no effects", () => {
    const boats = [{id: "b", x: 1, y: 2, leave: 0, arrive: 1010}], far = 2;
    assert.deepEqual(names(hear({far, boats, time: 1016}, hear({far, boats}).memory)), []);
  });
  test("at most five loops play, three of them of places", () => {
    const {blend} = hear();
    assert.equal(Object.keys(blend).length, 5);
    assert.equal(local({blend}).length, 3);
    assert.ok(blend.plaza);
  });
  test("a crowd counts as one of the five loops", () => assert.equal(Object.keys(hear({residents: crowd(9, {walks: true, steps: 0})}).blend).length, 5));
  for (const [sky, loop] of [["day", "birds"], ["dusk", "birds"], ["night", "crickets"]]) test(`the sky at ${sky} is one loop`, () => assert.deepEqual(Object.keys(hear({sky, places: []}).blend), ["waves", loop]));
  test("the snow island has snow instead of crickets", () => assert.deepEqual(Object.keys(hear({sky: "night", places: SNOW, ear: {x: 21, y: 1}}).blend), ["waves", "snow"]));
  test("the sea is louder at the pier than on the plaza", () => assert.ok(hear({ear: {x: 1, y: 2}}).blend.waves.level > hear().blend.waves.level));
  test("the hot spring is heard on its island", () => {
    const heard = (id) => Object.keys(hear({places: [place(id, 1, 1)]}).blend);
    assert.deepEqual(["bigpool", "source", "footbath", "pier", "sandbath"].map((cell) => heard(`onsen/${cell}`)[2]), ["onsen", "onsen", "onsen", "pier", "beach"]);
  });
  test("a place without a sound has only sea and sky", () => assert.deepEqual(Object.keys(hear({places: [place("hearts/picnic", 1, 1)]}).blend), ["waves", "birds"]));
  test("somebody followed at sea hears only the sea", () => assert.deepEqual(Object.keys(hear({sails: true}).blend), ["waves"]));

  test("at most eight effects play at the same time", () => {
    const more = {residents: crowd(4, {holds: [{from: 1010, until: 1e9, drink: true}]}), rings: Array.from({length: 4}, () => ({...PLAZA, at: 1010})), boats: Array.from({length: 4}, (_, n) => ({id: `b${n}`, ...PLAZA, leave: 1010, arrive: 1012}))};
    const residents = (sits) => [...more.residents, ...crowd(3).map((who) => ({...who, id: `s${who.id}`, sits}))];
    const before = hear({...more, residents: residents(false)});
    assert.equal(hear({...more, residents: residents(true), time: 1016}, before.memory).effects.length, 8);
    assert.equal(hear({...more, phone: true, residents: residents(true), time: 1016}, before.memory).effects.length, 5);
  });
  test("at most two of a kind play at the same time", () => assert.deepEqual(names(steps(crowd(4))), ["step_stone", "step_stone"]));
  test("a kind is heard again when the first two have ended", () => {
    const first = steps(crowd(4)), residents = (steps) => crowd(4, {walks: true, steps});
    assert.deepEqual(names(hear({time: 1900, residents: residents(2.1)}, first.memory)), []);
    const again = hear({time: 1901, residents: residents(2.2)}, first.memory);
    assert.deepEqual(names(hear({time: 2100, residents: residents(3.1)}, again.memory)), ["step_stone", "step_stone"]);
  });
  test("at most four walkers are heard, the nearest", () => {
    const grounds = ["石板", "草地", "沙地", "石頭", "雪地", "冰面"], places = grounds.map((ground, n) => place(`x/${n}`, 1 + n / 20, 1, ground));
    const walkers = grounds.map((_, n) => one(`r${n}`, {x: 1 + n / 20})).reverse();
    assert.deepEqual(names(steps(walkers, {places})), ["step_stone", "step_grass", "step_sand", "step_rock"]);
  });
  test("the followed one comes first", () => {
    const far = one("me", {x: 1.4, y: 1.6});
    assert.equal(names(steps([...crowd(3), far], {followed: "me", places: [...GATE.filter(({id}) => id !== "gate/pier"), place("gate/pier", 1.4, 1.6, "沙地")]}))[0], "step_sand");
  });
  test("the followed one takes the place of the farthest", () => {
    const others = [one("close", {x: 1.1}), one("far", {x: 1.3})], first = steps(others);
    const residents = (steps) => [...others, one("me", {x: 1.2, walks: true, steps})], followed = "me";
    const before = hear({time: 1020, residents: residents(0.9), followed}, first.memory);
    const {effects, stops, memory} = hear({time: 1030, residents: residents(1.1), followed}, before.memory);
    assert.equal(effects.length, 1);
    assert.deepEqual(stops, [first.memory.playing.find(({who}) => who === "far").key]);
    assert.deepEqual(memory.playing.map(({who}) => who), ["close", "me"]);
  });
  test("eight walkers make no crowd", () => assert.equal(hear({residents: crowd(8, {walks: true, steps: 0})}).blend.crowd_walk, undefined));
  test("more than eight walkers become a crowd with two clear ones", () => {
    const heard = steps(crowd(9).reverse());
    assert.ok(heard.blend.crowd_walk.level > 0);
    assert.deepEqual(heard.memory.playing.map(({who}) => who), ["r0", "r1"]);
  });
  for (const [ground, step] of [["木棧道", "step_wood"], ["石板", "step_stone"], ["草地", "step_grass"], ["沙地", "step_sand"], ["石頭", "step_rock"], ["雪地", "snow_step"], ["冰面", "step_ice"]]) test(`${ground} sounds like ${step}`, () => assert.deepEqual(names(steps([one("a")], {places: [place("x/y", 1, 1, ground)]})), [step]));

  test("a step waits until the drawn foot falls", () => {
    const at = (time, steps, before) => hear({time, residents: [one("a", {walks: true, steps})]}, before);
    const first = at(1000, 0.2), second = at(1300, 0.9, first.memory);
    assert.deepEqual([names(first), names(second), names(at(1316, 1.05, second.memory))], [[], [], ["step_stone"]]);
  });
  test("without drawn feet the steps keep a steady pace, and end with the walk", () => {
    let memory = null; const at = [];
    for (let time = 0; time <= 4000; time += 20) { const heard = hear({time, residents: [one("a", {walks: time < 2500})]}, memory, () => 0.2); memory = heard.memory; if (heard.effects.length) at.push(time); }
    assert.deepEqual(at.slice(1).map((time, n) => time - at[n]), [420, 420, 420, 420, 420]);
  });
  test("sitting down and getting up are heard once each", () => {
    let memory = null; const heard = [];
    for (const [n, sits] of [false, true, true, null, true, false].entries()) { const next = hear({time: 1000 + n * 16, residents: [one("a", {sits})]}, memory); memory = next.memory; heard.push(...names(next)); }
    assert.deepEqual(heard, ["sit", "stand"]);
  });
  test("a drink is heard when the picture is that far, not when the page is told", () => {
    const residents = [one("a", {holds: [{from: 1500, until: 1e9, drink: true}]})];
    const early = hear({residents}), then = hear({residents, time: 1490}, early.memory);
    assert.deepEqual([names(then), names(hear({residents, time: 1506}, then.memory))], [[], ["drink"]]);
  });
  test("what is finished is heard in time although the server took it away before", () => {
    const first = hear({residents: [one("a", {holds: [{from: 0, until: 1500, drink: true}]})]}), then = hear({residents: [one("a")], time: 1490}, first.memory);
    assert.deepEqual([names(then), names(hear({residents: [one("a")], time: 1506}, then.memory))], [[], ["finished"]]);
    assert.equal(hear({residents: [one("a", {holds: [{from: 0, until: Infinity, drink: false}]})]}).memory.meals.size, 0);
  });
  test("a clock that goes back a little does not repeat a sound", () => {
    const boats = [{id: "b", ...PLAZA, leave: 1010, arrive: 9e9}], first = hear({boats, time: 1016}, hear({boats}).memory);
    assert.deepEqual(names(hear({boats, time: 1020}, hear({boats, time: 1002}, first.memory).memory)), []);
  });

  test("another island takes over in three seconds", () => {
    const places = [...GATE, ...SNOW], first = hear({places}), ear = {x: 21, y: 1};
    const there = hear({places, ear, time: 1016}, first.memory);
    assert.deepEqual([first.seconds, there.seconds], [0.75, 3]);
    const later = hear({places, ear, time: 4000}, there.memory);
    assert.deepEqual([later.seconds, hear({places, ear, time: 4020}, later.memory).seconds], [3, 0.75]);
  });
  test("places that are only flown over are not asked for", () => {
    const flying = hear({ear: {x: 2.9, y: 2}, time: 1016}, hear({ear: {x: 2.5, y: 2}, places: [], far: 0}).memory);
    assert.deepEqual([local(flying), flying.soon], [[], []]);
  });
  test("a jump of the camera brings no old effects", () => {
    const walker = one("a", {walks: true, steps: 5.5, x: 3, y: 2, holds: [{from: 500, until: 1e9, drink: true}]}), sitter = one("b", {sits: true, x: 3, y: 2});
    const boats = [{id: "b", x: 3, y: 2, leave: 0, arrive: 900}];
    assert.deepEqual(names(hear({ear: {x: 3, y: 2}, time: 1016, residents: [walker, sitter], boats}, hear({}).memory)), []);
  });
  test("a long time without pictures brings no old effects", () => {
    const boats = [{id: "b", ...PLAZA, leave: 5000, arrive: 9000}], residents = (sits) => [one("a", {sits, holds: [{from: 6000, until: 1e9, drink: true}]})];
    assert.deepEqual(names(hear({time: 20000, boats, residents: residents(true)}, hear({boats, residents: residents(false)}).memory)), []);
  });
  test("a missing effect is silent and takes nobody's place", () => {
    const lasts = (effect) => effect === "step_grass" ? undefined : 1, places = [place("x/a", 1, 1, "草地"), place("x/b", 1.4, 1, "石板")];
    assert.deepEqual(names(steps([one("a"), one("b"), one("c"), one("d", {x: 1.4})], {places}, lasts)), ["step_stone"]);
  });
  test("a phone gets the sounds of a boat only near a pier", () => {
    const soon = (phone) => hear({phone, ear: {x: 3, y: 1}}).soon.includes("boat_land");
    assert.deepEqual([soon(true), soon(false)], [false, true]);
  });
});

describe("Strait", () => {
  const pier = {x: 1, y: 2}, people = (...ids) => new Map(ids.map((id) => [id, {}])), boat = (id, from, to) => ({id, from, to});
  test("somebody who comes from a boat lands", () => {
    const strait = new Strait(), a = people("x");
    strait.look("gate/1", a, [boat("me", "snow/1", "gate/1")], pier);
    assert.deepEqual(strait.look("gate/1", people("x", "me"), [], pier).map(({arrive, leave}) => [arrive, leave]), [["now", null]]);
  });
  test("two who board together leave in one boat", () => {
    const strait = new Strait(), aboard = [boat("a", "gate/1", "snow/1"), boat("b", "gate/1", "snow/1")];
    strait.look("gate/1", people("a", "b", "c"), [], pier);
    assert.deepEqual(strait.look("gate/1", people("c"), aboard, pier).map(({arrive, leave}) => [arrive, leave]), [[null, "now"]]);
  });
  test("another zone brings no boats", () => {
    const strait = new Strait();
    strait.look("gate/1", people("a"), [], pier);
    assert.deepEqual(strait.look("gate/2", people("b"), [boat("a", "gate/2", "snow/1")], pier), []);
  });
});

const cell = (id, col, row, ground = "石板") => ({id, col, row, ground});
describe("ofWorld", () => {
  const site = {id: "gate", x: 1000, y: 1000, s: 1 / 0.42, cols: 2, rows: 1, open: true}, corner = [1000 - 425, 1000 + 70 / 0.42 - 235];
  const stage = (more = {}) => ({camera: {x: corner[0] + 212.5, y: corner[1] + 117.5, k: 2}, view: {w: 1000, h: 600}, steps: {park: 0.5, island: 1, cell: 2}, park: {w: 9, h: 9, wide: true, sites: [site]}, focus: {island: "gate", zone: 1}, chosen: "a", drawn: {spots: []}, data: {now: () => 5, overview: {sky: "dusk", aboard: []}, islands: [{id: "gate", cells: [cell("plaza", 0, 0), cell("juice", 1, 0, "木棧道")]}], people: new Map([["gate/1", new Map([["a", {holding: [{item: "drinks", from: new Date(7).toISOString(), until: new Date(9).toISOString()}]}]])]])}, ...more});
  test("a camera over the middle of a place is at that place", () => {
    const {ear, places, far} = ofWorld(stage(), new Strait());
    assert.ok(Math.hypot(ear.x - places[0].x, ear.y - places[0].y) < 1e-6);
    assert.ok(Math.abs(places[1].x - places[0].x - 1) < 1e-6);
    assert.equal(far, 0);
  });
  for (const [k, far] of [[1, 1], [0.5, 2], [0.3, 2]]) test(`the scale ${k} is ${far} away`, () => assert.equal(ofWorld(stage({camera: {x: 0, y: 0, k}}), new Strait()).far, far));
  test("a resident is told as the picture shows it", () => {
    const spot = (more) => ({id: "a", x: 500, y: 300, gone: 34.56, posture: "walk", ...more}), tell = (more) => ofWorld(stage({drawn: {spots: [spot(more)]}}), new Strait()).residents[0];
    const walker = tell({});
    assert.deepEqual([walker.walks, Math.round(walker.steps * 1e6) / 1e6, walker.sits, walker.holds], [true, 2, false, [{from: 7, until: 9, drink: true}]]);
    assert.deepEqual([tell({posture: "awaysit"}).sits, tell({posture: "sleep"}).sits, tell({posture: "sit", fishing: "wait"}).sits], [true, null, null]);
  });
  test("those beside the screen are not told", () => assert.deepEqual(ofWorld(stage({drawn: {spots: [{id: "a", x: -5, y: 300, gone: 0, posture: "walk"}]}}), new Strait()).residents, []));
});

describe("ofGrid", () => {
  const land = {id: "gate", open: true, places: [{id: "gate/pier", ground: "木棧道", at: [84, 84], size: [12, 12]}]};
  const boat = {from: "snow/1", to: "gate/1", leave: 0, arrive: 1000, path: [[0, 0], [120, 0]], people: []};
  const walker = {id: "a", at: [84, 84], doing: "walk", walk: {path: [[84, 84], [96, 84]], leave: 0, arrive: 1000}};
  const stage = (more = {}) => ({camera: {x: 90, y: 90, k: 48}, view: {w: 1280, h: 800}, grid: {size: [256, 156]}, zones: [{key: "gate/1", zone: 1, land, people: [walker]}], spots: [{id: "a"}], boats: {at: () => [boat]}, chosen: null, follows: false, picked: null, sailing: null, feed: {now: () => 500, overview: {sky: "day"}, people: new Map()}, ...more});
  test("a walker is where it is drawn, without steps of its own", () => { const [{x, walks, steps}] = ofGrid(stage()).residents; assert.deepEqual([x, walks, steps], [90.5 / 12, true, undefined]); });
  test("the ear is on somebody who is followed", () => assert.equal(ofGrid(stage({follows: true, chosen: "a", picked: {one: walker, zone: {zone: 1}}})).ear.x, 90.5 / 12));
  test("somebody followed on a boat is at sea", () => { const {sails, ear} = ofGrid(stage({follows: true, chosen: "b", sailing: boat})); assert.deepEqual([sails, ear.x], [true, 60.5 / 12]); });
  test("the whole world is as far away as can be", () => assert.equal(ofGrid(stage({camera: {x: 128, y: 78, k: 5}})).far, 2));
});

describe("parkSound", () => {
  let time;
  const frame = async (more = {}, ms = 200) => { time += ms; mock.timers.tick(ms); if (context) context.currentTime = time / 1000; parkSound.hear(() => view({time, ...more})); await settle(); };
  const turn = async (on) => { if ((sound.state() === "on") !== on) sound.turn(on); await settle(); };
  const played = (name) => context.sources.filter((source) => source.name === name);
  const fresh = () => { fetched = []; context.sources = []; };
  // The engine is one for the whole page, so it is opened once, with the first test.
  define("AudioContext", Context); define("GainNode", Node); define("StereoPannerNode", Node); define("BiquadFilterNode", Node); define("DynamicsCompressorNode", Node); define("ConstantSourceNode", Source); define("AudioBufferSourceNode", Source);
  define("fetch", async (file) => { const name = /sounds\/(\w+)\.mp3/.exec(file)[1]; fetched.push(name); return {ok: !missing.includes(name), arrayBuffer: async () => name}; });
  beforeEach(() => { mock.timers.reset(); mock.timers.enable({apis: ["setTimeout"], now: 0}); mock.method(performance, "now", () => time); time = Math.max(time ?? 0, 0) + 1e6; fetched = []; missing = []; });

  test("nothing is fetched and no audio opened while the sound is off", async () => {
    await frame(); await frame({residents: crowd(3, {walks: true})});
    assert.deepEqual([fetched, context], [[], undefined]);
  });
  test("turned on, only what is near is fetched", async () => {
    await turn(true); await frame({ear: {x: 1, y: 2.4}, places: GATE.filter(({id}) => /pier|jail|belltower/.test(id))});
    assert.ok(["waves", "birds", "pier", "step_wood"].every((name) => fetched.includes(name)), fetched.join());
    assert.ok(!["jail", "belltower", "plaza", "step_grass"].some((name) => fetched.includes(name)), fetched.join());
  });
  test("a missing file is silent and not asked for with every picture", async () => {
    missing = ["step_ice", "cliff"]; await turn(true); fresh();
    const places = [place("gate/cliff", 1, 1, "冰面")], residents = (steps) => [one("a", {walks: true, steps})];
    for (let n = 0; n < 10; n++) await frame({places, residents: residents(n)});
    assert.deepEqual([fetched.filter((name) => name === "step_ice").length, fetched.filter((name) => name === "cliff").length], [1, 1]);
    assert.deepEqual([...played("step_ice"), ...played("cliff")], []);
  });
  test("the followed one stops the sound of the farthest", async () => {
    await turn(true); fresh();
    const others = (steps) => [one("close", {walks: true, steps}), one("far", {x: 1.3, walks: true, steps})], me = (steps) => one("me", {x: 1.1, walks: true, steps});
    await frame({residents: others(0)}, 5000); await frame({residents: [...others(1), me(0)], followed: "me"}); await frame({residents: [...others(1), me(1)], followed: "me"});
    const [close, far, mine] = played("step_stone");
    assert.deepEqual([close.end, far.end > 0, mine.end], [undefined, true, undefined]);
  });
  test("a loop that is not heard any more is given up", async () => {
    await turn(true); await frame(); fresh();
    for (let n = 0; n < 30; n++) await frame({places: []}, 1000);
    await frame({places: GATE.filter(({id}) => id === "gate/plaza")});
    assert.ok(fetched.includes("plaza"));
  });
  test("a page that was hidden goes on without what happened meanwhile", async () => {
    await turn(true); await frame({residents: [one("a")]}); fresh();
    document.hidden = true; document.runs.visibilitychange.forEach((run) => run()); await settle(); assert.equal(context.state, "suspended");
    document.hidden = false; document.runs.visibilitychange.forEach((run) => run()); await settle();
    await frame({residents: [one("a", {sits: true})]});
    assert.deepEqual([context.state, played("sit")], ["running", []]);
  });
  test("turned off, nothing more is played or fetched", async () => {
    await turn(true); await frame({residents: [one("a")]}); await turn(false); fresh();
    await frame({places: SNOW, residents: [one("a", {sits: true})]});
    assert.deepEqual([context.state, fetched, context.sources], ["suspended", [], []]);
  });
});
