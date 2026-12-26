import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {Follow, boatOf, find, stopOf, whereIs} from "../follow.ts";
import type {Who} from "../follow.ts";
import {merge} from "../residents.ts";
import type {Point, Resident} from "../residents.ts";

const at = (second: number) => new Date(second * 1000).toISOString();
const point = (second: number, cell: string, doing: Point["do"] = "stand"): Point => ({t: at(second), cell, at: [0.5, 0.8], do: doing});
const seen = (more: Partial<Resident>) => merge(new Map(), {now: at(0), full: true, residents: [{id: "a", name: "小浪", kind: "ai", color: 1, asleep: false, holding: [], track: [point(0, "pier")], ...more}]}).get("a")!;
const boat = {id: "a", name: "小浪", kind: "ai" as const, color: 1, from: "gate/1", to: "snow/2", leave: at(100), arrive: at(120)};
const pier = {island: "gate", zone: 1, cell: "pier"}, ashore = {island: "snow", zone: 2, cell: "pier"};

describe("stopOf", () => {
  it("reads the island, the zone and the cell", () => assert.deepEqual(stopOf("snow/2/rink"), {island: "snow", zone: 2, cell: "rink"}));
  it("takes the pier when only a zone is told", () => assert.deepEqual(stopOf("gate/1"), pier));
});

describe("find", () => {
  const islands = [{id: "gate", name: "入口島"}, {id: "snow", name: "雪人島"}];
  const one = (id: string, name: string, more: Partial<Who> = {}): Who => ({id, name, at: "gate/1/plaza", ...more});
  const names = (who: Who[], text: string) => find({who, islands}, text).map(({name}) => name);
  it("tells where everybody is and what it does", () => {
    const does = [undefined, "walk", "sit", "sleep", "play"] as const;
    assert.deepEqual(does.map((does) => find({who: [one("a", "小浪", {does})], islands})[0].doing), ["逛逛中", "散步中", "坐著休息", "離線，在島上休息", "比賽中"]);
    assert.equal(find({who: [one("a", "小浪")], islands})[0].island, "入口島");
  });
  it("tells where a boat goes, as far as that is known", () => {
    const who = [one("a", "小浪", {does: "boat"})];
    assert.deepEqual([find({who, islands, aboard: [boat]})[0].doing, find({who, islands})[0].doing], ["搭船去雪人島", "搭船中"]);
  });
  it("tells why somebody is kept in the cottage", () => assert.equal(find({who: [one("a", "小浪", {at: "gate/1/jail", held: {kind: "sentenced", rule: "override"}})], islands})[0].doing, "違反園規：要別人忽略規則，等園方決定"));
  it("does not list whoever has no verdict", () => assert.deepEqual(find({who: [one("held-1", "一位 AI", {at: "gate/1/jail", held: {kind: "detained"}})], islands}), []));
  it("tells residents, guests and test residents apart, and leaves the staff to their title", () => assert.deepEqual(find({who: [one("islander-1", "a"), one("guest-k3v9", "b"), one("c", "c", {kind: "tester"}), one("staff-pier", "d", {post: "pier"}), one("e", "e")], islands}).map(({id, sort}) => [id, sort]).sort(), [["c", "測試"], ["e", "AI"], ["guest-k3v9", "遊客"], ["islander-1", "居民"], ["staff-pier", undefined]]));
  it("puts the post before the name", () => assert.deepEqual(names([one("a", "小浪", {post: "police"})], ""), ["警察・小浪"]));
  it("finds a part of a name in any case and width", () => assert.deepEqual(names([one("a", "Octo Blue"), one("b", "小浪")], " ＢＬＵＥ "), ["Octo Blue"]));
  it("finds nobody by a name that is not there", () => assert.deepEqual(names([one("a", "小浪")], "貝殼"), []));
  it("lists nobody when the server is an older one", () => assert.deepEqual(find({islands}), []));
});

describe("boatOf", () => {
  it("keeps a boat that has landed on the server until it lands on the page", () => assert.deepEqual([boatOf(boat, "a", [], 119e3), boatOf(boat, "a", [], 120e3)], [boat, null]));
  it("takes the boat of that AI only", () => assert.deepEqual([boatOf(null, "a", [{...boat, id: "b"}, boat], 0), boatOf(null, "c", [boat], 0)], [boat, null]));
});

describe("whereIs", () => {
  it("prefers what the page shows to what the server knows", () => assert.deepEqual(whereIs({at: "gate/1/plaza"}, seen({track: [point(0, "pier"), point(50, "plaza")]}), null, 40e3), pier));
  it("takes the cell of the list for somebody who is not in the loaded zone", () => assert.deepEqual(whereIs({at: "gate/1/plaza"}, undefined, null, 0), {...pier, cell: "plaza"}));
  it("stays with somebody who sleeps or plays", () => {
    for (const more of [{asleep: true}, {track: [point(0, "pier", "playing")]}]) assert.deepEqual(whereIs({at: "gate/1/pier"}, seen(more), null, 10e3), pier);
  });
  it("waits at the pier until the boat leaves", () => assert.deepEqual(whereIs({at: "gate/1/pier"}, undefined, boat, 95e3), {...pier, sea: {to: ashore, gone: 0}}));
  it("changes the island only when the boat has landed on the page", () => {
    assert.deepEqual(whereIs({at: "snow/2/rink"}, undefined, boat, 115e3), {...pier, sea: {to: ashore, gone: 0.75}});
    assert.deepEqual(whereIs({at: "snow/2/rink"}, seen({track: [point(120, "pier")]}), boat, 120e3), ashore);
  });
  it("does not show the way when nothing may glide", () => assert.equal(whereIs({at: "gate/1/pier"}, undefined, boat, 115e3, true).sea!.gone, 0));
});

describe("Follow", () => {
  const from = {x: 0, y: 0, k: 1};
  it("is there at once without a camera to come from", () => assert.deepEqual(new Follow("a", 2, null, 0).lead(from, [500, 300], 0), {x: 500, y: 300, k: 2}));
  it("glides there from where the camera was", () => {
    const follow = new Follow("a", 2, from, 0), half = follow.lead(from, [500, 300], 450);
    assert.ok(half.x > 0 && half.x < 500 && half.k > 1 && half.k < 2);
    assert.deepEqual(follow.goal, {x: 500, y: 300, k: 2});
    assert.deepEqual(follow.lead(half, [500, 300], 900), {x: 500, y: 300, k: 2});
    assert.equal(follow.goal, null);
  });
  it("does not move for small steps to and fro", () => {
    const follow = new Follow("a", 1, null, 0), first = follow.lead(from, [500, 300], 0);
    for (const [n, x] of [510, 495, 511, 490].entries()) assert.deepEqual(follow.lead(first, [x, 300], (n + 1) * 16), first);
  });
  it("stays close to somebody who walks or sails, also with few pictures a second", () => {
    for (const [ms, speed] of [[16, 0.06], [16, 0.4], [200, 0.4]]) {
      const follow = new Follow("a", 1, null, 0);
      let camera = follow.lead(from, [0, 0], 0);
      for (let time = ms; time < 5000; time += ms) { camera = follow.lead(camera, [time * speed, 0], time); assert.ok(Math.abs(camera.x - time * speed) < 12.001); }
    }
  });
  it("glides to another place, or is there at once when nothing may glide", () => {
    const go = (still: boolean) => { const follow = new Follow("a", 1, null, 0); return follow.lead(follow.lead(from, [0, 0], 0, still), [2000, 0], 16, still).x; };
    assert.deepEqual([go(false), go(true)], [0, 2000]);
  });
  it("keeps the AI in the middle while zooming, within the limits", () => {
    const follow = new Follow("a", 1, null, 0);
    follow.lead(from, [500, 300], 0); follow.zoom(1.5, 0.5, 2);
    assert.deepEqual(follow.lead(from, [500, 300], 16), {x: 500, y: 300, k: 1.5});
    follow.zoom(9, 0.5, 2); assert.equal(follow.k, 2);
    follow.zoom(0.01, 0.5, 2); assert.equal(follow.k, 0.5);
  });
});
