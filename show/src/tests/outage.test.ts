import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {Outage, announced} from "../outage.ts";

const lost = new TypeError("Failed to fetch");
function outage(random = 0) {
  let now = 1000;
  const made = new Outage(() => now, () => random);
  const fail = (seconds: number, error: unknown = lost) => { now += seconds * 1000; made.failed(error); return made.on; };
  return {made, fail};
}

describe("Outage", () => {
  it("is on after ten seconds without an answer, not after a short failure", () => {
    const {fail} = outage();
    assert.deepEqual([0, 5, 4, 1].map((seconds) => fail(seconds)), [false, false, false, true]);
  });
  it("needs some tries, as a page in the background makes none for hours", () => {
    const {fail} = outage();
    assert.deepEqual([0, 3600, 5].map((seconds) => fail(seconds)), [false, false, true]);
  });
  it("is over with the first answer, and starts from the beginning", () => {
    const {made, fail} = outage();
    for (let n = 0; n < 4; n++) fail(5);
    made.answered();
    assert.deepEqual([made.on, fail(5), fail(5)], [false, false, false]);
  });
  it("takes a gateway without a server for no answer, and an error of the server for one", () => {
    const on = (error: Error) => { const {fail} = outage(); return [5, 5, 5, 5].map((seconds) => fail(seconds, error)).at(-1); };
    assert.deepEqual(["502", "504", "500", "full"].map((message) => on(new Error(message))), [true, true, false, false]);
    assert.deepEqual(["TimeoutError", "AbortError"].map((name) => on(new DOMException("", name))), [true, false]);
  });
  it("spreads the viewers over some seconds while it is on", () => {
    const waits = [0, 0.5, 1].map((random) => { const {made, fail} = outage(random); const before = made.wait(2000); for (let n = 0; n < 4; n++) fail(5); return [before, made.wait(2000)]; });
    assert.deepEqual(waits, [[2000, 5000], [2000, 7500], [2000, 10000]]);
  });
});

describe("announced", () => {
  const now = Date.parse("2026-12-24T01:00:00Z"), at = (seconds: number) => new Date(now + seconds * 1000).toISOString();
  const down = () => { const {made, fail} = outage(); for (let n = 0; n < 4; n++) fail(5); return made; };
  const notice = {text: "今晚有煙火", until: at(60)}, update = {at: at(130), takes: 1};
  const says = (told: Parameters<typeof announced>[1], made = new Outage(), online = true) => announced(made, told, now, online);
  it("counts the minutes to an update, and takes a part of one for a whole", () =>
    assert.deepEqual([130, 60, 1].map((seconds) => says({update: {at: at(seconds), takes: 1}})[0]), [3, 1, 1].map((left) => `${left} 分鐘後即將進行更新，預計 1 分鐘完成。`)));
  it("never counts to zero when the update is late", () => assert.deepEqual([0, -90].map((seconds) => says({update: {at: at(seconds), takes: 1}})), [["樂園更新中，馬上回來"], ["樂園更新中，馬上回來"]]));
  it("shows a notice until its time is over, below an update", () => {
    assert.deepEqual(says({notice, update}), ["3 分鐘後即將進行更新，預計 1 分鐘完成。", "今晚有煙火"]);
    assert.deepEqual(says({notice: {...notice, until: at(0)}}), []);
  });
  it("tells only of the update while the server is gone, and a viewer without a network apart", () =>
    assert.deepEqual([true, false].map((online) => says({notice, update}, down(), online)), [["樂園更新中，馬上回來"], ["你的網路斷了，連上後會自動接著更新"]]));
  it("says nothing without any of them, also when the server does not know of updates yet", () => assert.deepEqual([{}, {notice: null, update: null}].map((told) => says(told)), [[], []]));
});
