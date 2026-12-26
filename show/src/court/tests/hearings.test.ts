import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import {describe, it} from "node:test";
import {aheadOf, countdown, date, headline, listed, pressing, reasonOf, speaker, tally} from "../hearings.ts";
import type {Hearing, Hearings} from "../hearings.ts";

const examples: Record<string, Hearings> = JSON.parse(readFileSync(new URL("../../../world-checks/court-hearings.json", import.meta.url), "utf8"));
const first = (name: string): [Hearing, number] => [examples[name].hearings![0], examples[name].now];

describe("headline", () => {
  it("tells every step in words", () => assert.deepEqual(
    ["scheduled", "charge", "judging", "result_guilty", "result_not_guilty", "result_overturned", "cancelled"].map((name) => headline(...first(name))),
    ["等待開庭", "檢察官說明中", "法官考慮中", "有違規", "沒有違規", "已還清白", "取消開庭"]));
  it("only says that a case is being heard for a step it does not know", () => {
    const [one, now] = first("charge");
    assert.deepEqual([...["plea", "moved"].map((name) => headline(...first(name))), ...["vote", "constructor"].map((step) => headline({...one, step}, now))], Array(4).fill("審理中"));
  });
  it("says that a case is being heard once the time of the judge is up", () => { const [one] = first("judging"); assert.deepEqual([headline(one, one.ends), headline(one, one.ends + 9)], ["審理中", "審理中"]); });
  it("says nothing of guilt for an outcome it does not know", () => { const [one, now] = first("result_guilty"); assert.equal(headline({...one, result: {outcome: "split"}}, now), "結果宣布了"); });
});

describe("countdown", () => {
  it("tells what is left by the clock of the server", () => assert.deepEqual(["scheduled", "charge", "judging"].map((name) => countdown(...first(name))?.left), ["10 分 0 秒", "35 秒", "1 分 50 秒"]));
  it("ends without a zero or a negative number", () => { const [one] = first("judging"); assert.deepEqual([countdown(one, one.ends - 0.2)?.left, countdown(one, one.ends), countdown(one, one.ends + 5)], ["1 秒", null, null]); });
  it("tells hours for a hearing on the next morning", () => { const [one] = first("scheduled"); assert.equal(countdown(one, one.ends - 36300)?.left, "10 小時 5 分"); });
  it("is missing for a step without a known end", () => assert.deepEqual(["plea", "moved", "result_guilty", "cancelled"].map((name) => countdown(...first(name))), [null, null, null, null]));
});

describe("pressing", () => {
  it("is set while something can change at any moment", () => assert.deepEqual(["scheduled", "charge", "plea", "judging", "moved", "result_guilty", "cancelled"].map((name) => pressing(...first(name))), [false, true, true, true, true, false, false]));
  it("is set shortly before a hearing begins", () => { const [one] = first("scheduled"); assert.deepEqual([pressing(one, one.starts - 16), pressing(one, one.starts - 15), pressing(one, one.starts + 3)], [false, true, true]); });
});

describe("listed", () => {
  const [result, now] = first("result_guilty"), [charge] = first("charge"), [next] = first("scheduled");
  it("puts what is going on first and keeps the order of the rest", () => assert.deepEqual(listed([{...result, case: "a"}, {...charge, case: "b"}, {...next, case: "c", starts: now + 900}], now).map((one) => one.case), ["b", "a", "c"]));
  it("drops a result when its time is up", () => assert.deepEqual(listed([result], result.ends), []));
});

describe("tally", () => {
  const past = (name: string) => tally(examples[name].decided![0]);
  it("is empty while opinions are taken, and for a case without them", () => assert.deepEqual(["opinions_charge", "opinions_judging", "result_guilty", "cancelled"].map((name) => tally(first(name)[0])), [[], [], [], []]));
  it("tells that the numbers are still to come", () => assert.deepEqual(tally(first("opinions_waiting")[0]), ["稍後公布人數。"]));
  it("tells the numbers, and that they decide nothing", () => assert.deepEqual([past("opinions_decided"), past("opinions_overturned")], [["猜有違規 18 人，猜沒有違規 7 人。", "觀眾猜的不影響判決。"], ["改判以前猜的：猜有違規 18 人，猜沒有違規 7 人。", "觀眾猜的不影響判決。"]]));
  it("tells a number that is zero", () => { const [one] = examples.opinions_decided.decided!; assert.equal(tally({...one, opinions: {open: false, guilty: 0, not_guilty: 6}})[0], "猜有違規 0 人，猜沒有違規 6 人。"); });
  it("tells no numbers when there were too few", () => assert.deepEqual(past("opinions_few"), ["猜的人太少，不公布人數。", "觀眾猜的不影響判決。"]));
  it("tells nothing when they were closed during the hearing", () => { const [one] = first("opinions_charge"); assert.deepEqual(tally({...one, opinions: {open: false}}), []); });
});

describe("aheadOf", () => {
  it("keeps the nearest difference, so that a countdown never goes back up", () => assert.deepEqual([aheadOf(null, 1000, 10.2), aheadOf(989.8, 1002, 12.9), aheadOf(989.8, 1002, 12.1)], [989.8, 989.8, 989.9]));
  it("follows a server whose clock was put back", () => assert.equal(aheadOf(990, 900, 10), 890));
});

describe("words", () => {
  it("tells who speaks and why a hearing was cancelled, and never a code", () => assert.deepEqual([speaker("judge"), speaker("clerk"), reasonOf({...first("cancelled")[0]}), reasonOf({...first("cancelled")[0], reason: "rain"})], ["法官", "現場", "這件案子交給園方決定。", ""]));
  it("tells times in Taiwan", () => assert.equal(date(Date.UTC(2026, 11, 27, 16, 5) / 1000), "12/28 00:05"));
});
