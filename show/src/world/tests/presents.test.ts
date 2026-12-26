import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {LANDS, SHOWN, besideAt, presentAt, wrapFor} from "../presents.ts";
import type {Present} from "../presents.ts";

const present = (does: "give" | "open", more: Partial<Present> = {}): Present => ({do: does, with: "b", t: new Date(20000).toISOString(), ...more});

describe("presentAt", () => {
  it("is seen from its time on for a while", () => {
    assert.equal(presentAt({asleep: false, present: present("give")}, 19000), null);
    assert.equal(presentAt({asleep: false, present: present("give")}, 21000)!.at, 1);
    assert.equal(presentAt({asleep: false, present: present("give")}, 20000 + SHOWN * 1000), null);
  });
  it("is not opened by somebody asleep", () => assert.equal(presentAt({asleep: true, present: present("open")}, 21000), null));
});

describe("besideAt", () => {
  it("counts one that is on its way only once it lies there", () => {
    const givers = [{present: present("give")}];
    assert.equal(besideAt({id: "b", gifts: 2}, givers, 19000), 1);
    assert.equal(besideAt({id: "b", gifts: 2}, givers, 20000 + LANDS * 1000), 2);
    assert.equal(besideAt({id: "c", gifts: 2}, givers, 19000), 2);
  });
  it("counts one that is opened until then", () => {
    assert.equal(besideAt({id: "b", gifts: 0, present: present("open")}, [], 19000), 1);
    assert.equal(besideAt({id: "b", gifts: 0, present: present("open")}, [], 21000), 0);
  });
});

describe("wrapFor", () => {
  it("wraps presents in papers unlike the clothes, and several in different ones", () => {
    const papers = (clothes: string) => new Set([0, 1, 2].map((nth) => wrapFor(clothes, nth)[0]));
    for (const paper of ["#e8405c", "#7a4fd8", "#ffd02e", "#2f74e6", "#ff5fae"]) {
      assert.equal(papers(paper).size, 3);
      assert.ok(!papers(paper).has(paper));
    }
  });
});
