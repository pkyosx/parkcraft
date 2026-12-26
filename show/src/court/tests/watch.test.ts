import assert from "node:assert/strict";
import {afterEach, beforeEach, describe, it, mock} from "node:test";
import {fresh, serverNow, watch} from "../watch.ts";
import type {Found} from "../watch.ts";

const page = Object.assign(new EventTarget(), {hidden: false});
const show = (shown: boolean) => { page.hidden = !shown; page.dispatchEvent(new Event("visibilitychange")); };
const settle = async () => { for (let n = 0; n < 20; n++) await Promise.resolve(); };
const pass = async (seconds: number) => { mock.timers.tick(seconds * 1000); await settle(); };
const guilty = {case: "t1", step: "result", result: {outcome: "guilty", name: "海星"}}, cleared = {case: "t1", step: "result", result: {outcome: "overturned"}};

describe("watch", () => {
  let told: Found[] = [], asked = 0, stop = () => {}, time = 0, answer: () => Promise<Response>;
  const begin = async () => { stop = watch((found) => told.push(found), () => 15); await settle(); };
  beforeEach(() => {
    [told, asked, time] = [[], 0, 0]; page.hidden = false;
    answer = async () => Response.json({now: 1000, hearings: [guilty]});
    Object.assign(globalThis, {document: page});
    mock.timers.enable({apis: ["setTimeout"]});
    mock.method(performance, "now", () => time * 1000);
    mock.method(globalThis, "fetch", () => { asked++; return answer(); });
  });
  afterEach(() => { stop(); mock.timers.reset(); mock.restoreAll(); });

  it("reads again after the given time", async () => { await begin(); await pass(14); assert.equal(asked, 1); await pass(1); assert.equal(asked, 2); });
  it("stops while the page is hidden and reads at once when it is back", async () => {
    await begin(); show(false); await pass(60); assert.equal(asked, 1);
    show(true); await settle(); assert.equal(asked, 2); await pass(15); assert.equal(asked, 3);
  });
  it("ignores an answer that was asked for before the page was hidden", async () => {
    let late = (_: Response) => {}; const now = answer; answer = () => new Promise((done) => { late = done; });
    await begin(); show(false); answer = now; show(true); await settle();
    late(Response.json({now: 1, hearings: []})); await settle();
    assert.deepEqual(told.map(({answer}) => answer?.hearings.length), [1]);
  });
  it("forgets a name as soon as an answer comes without it", async () => {
    await begin(); answer = async () => Response.json({now: 1015, hearings: [cleared]}); await pass(15);
    assert.ok(!JSON.stringify(told.at(-1)).includes("海星"));
  });
  it("goes on trying after a failure, and gives up the last answer after a while", async () => {
    await begin(); answer = async () => new Response("", {status: 500}); time = 15; await pass(15);
    assert.equal(told.at(-1)!.problem, "failed"); assert.ok(fresh(told.at(-1)!));
    time = 41; assert.equal(fresh(told.at(-1)!), null); await pass(15); assert.equal(asked, 3);
  });
  it("waits longer while the park is full", async () => { answer = async () => new Response("", {status: 503}); await begin(); assert.equal(told[0].problem, "full"); await pass(29); assert.equal(asked, 1); await pass(1); assert.equal(asked, 2); });
  it("goes on with the time of the server between two answers", async () => { await begin(); time = 7; assert.equal(serverNow(told[0].answer!), 1007); });
});
