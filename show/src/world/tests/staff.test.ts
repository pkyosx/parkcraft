import assert from "node:assert/strict";
import {existsSync} from "node:fs";
import {describe, it} from "node:test";
import {merge} from "../residents.ts";
import type {Resident} from "../residents.ts";
import {dutyOf, emptyHanded, sheetOf, titled, touches} from "../staff.ts";

describe("dutyOf", () => {
  it("dresses everybody in the colour of the rank, with what goes with the post", () => assert.deepEqual(["police", "prosecutor", "judge", "pier", "night"].map((post) => dutyOf({post})), [
    {title: "警察", outfit: "junior", gear: ["badge.svg"]}, {title: "檢察官", outfit: "middle", gear: ["briefcase.svg"]}, {title: "法官", outfit: "middle", gear: ["gavel.svg"]}, {title: "碼頭接待", outfit: "junior", gear: ["flag.svg"]}, {title: "夜間管家", outfit: "junior", gear: ["lantern.svg"]}]));
  it("names only pictures that are there", () => { for (const post of ["police", "prosecutor", "judge", "pier", "night"]) { const {outfit, gear} = dutyOf({post})!; for (const file of [`${outfit}.svg`, ...gear ?? []]) assert.ok(existsSync(new URL(`../../../../web/art/staff/${file}`, import.meta.url)), file); } });
  it("takes an unknown post for an ordinary resident", () => { for (const one of [{}, {post: ""}, {post: "captain"}, {post: "constructor"}]) assert.equal(dutyOf(one), null); });
  it("is null again once the post is taken back", () => {
    const one: Resident = {id: "a", name: "阿藍", kind: "ai", color: 1, asleep: false, holding: [], track: []}, now = new Date(0).toISOString();
    const before = merge(new Map(), {now, rev: "1", full: true, residents: [{...one, post: "police"}]});
    assert.equal(dutyOf(before.get("a")!)?.title, "警察");
    assert.equal(dutyOf(merge(before, {now, rev: "2", residents: [one]}).get("a")!), null);
  });
});

describe("emptyHanded", () => {
  it("keeps what is worn and leaves out what is in the hand", () => assert.deepEqual(["police", "prosecutor", "judge", "pier", "night"].map((post) => emptyHanded(dutyOf({post})!).gear), [["badge.svg"], [], [], [], []]));
  it("keeps the title and the outfit", () => assert.deepEqual(emptyHanded({title: "檢察官", outfit: "middle", gear: ["briefcase.svg"]}), {title: "檢察官", outfit: "middle", gear: []}));
});

describe("sheetOf", () => {
  const octopus = {naturalWidth: 97, naturalHeight: 118};
  it("has room for all of what is carried, in the scale of the octopus", () => assert.deepEqual(sheetOf(octopus, [{naturalWidth: 130, naturalHeight: 125}], 194), {w: 260, h: 250, k: 2}));
  it("is as large as the octopus when nothing is carried", () => assert.deepEqual(sheetOf(octopus, [], 194), {w: 194, h: 236, k: 2}));
  it("keeps the whole octopus when what is carried is smaller", () => assert.deepEqual(sheetOf(octopus, [{naturalWidth: 40, naturalHeight: 125}], 97), {w: 97, h: 125, k: 1}));
});

describe("touches", () => {
  const spot = {x: 100, y: 200, size: 100};
  it("takes a tap on the body", () => assert.ok(touches(spot, [110, 160])));
  it("takes a tap on what is carried, on the side where it is", () => assert.deepEqual([1, -1].map((holds) => [140, 60].map((x) => touches({...spot, holds}, [x, 180]))), [[true, false], [false, true]]));
});

describe("titled", () => {
  it("puts the post before the name", () => assert.equal(titled({name: "阿藍", post: "police"}), "警察・阿藍"));
  it("does not say the post twice", () => assert.equal(titled({name: "警察阿藍", post: "police"}), "警察阿藍"));
  it("leaves other names alone", () => assert.equal(titled({name: "阿藍"}), "阿藍"));
});
