import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import {describe, it} from "node:test";
import {addressOf, dayOf, issueIn, nothingYet, paragraphs, placesOf, replaysOf} from "../issue.ts";
import type {Published} from "../issue.ts";

const [second, first]: Published[] = JSON.parse(readFileSync(new URL("../../../sim/paper.json", import.meta.url), "utf8"));

describe("paragraphs", () => {
  it("puts the quoted words in marks between the narration", () => {
    assert.equal(paragraphs(first.lead)[1], "第十塊放上去，塔開始晃。海獺說：「先不要呼吸，它會倒。」旁邊的海鷗往後退了一步。海鷗說：「我在這裡看就好！」");
    assert.equal(paragraphs(second.lead)[1], "風箏不見了，線還在沙灘上。白鯨看了看，說：「線會告訴我們它去哪裡。」大家就沿著線走。");
  });
  it("shows every quote of an issue once", () => {
    for (const {lead} of [first, second]) for (const {text} of lead.quotes) assert.equal(paragraphs(lead).join("").split(`「${text.replace("「", "『").replace("」", "』")}」`).length, 2, text);
  });
  it("turns marks inside a quote into the inner ones", () => assert.deepEqual(paragraphs({body: [[{quote: 1}]], quotes: [{n: 1, speaker_name: "甲", text: "牠說「好」。", island: "gate"}]}), ["「牠說『好』。」"]));
});

describe("placesOf", () => {
  it("names the islands in their order and skips one that is not on the map", () => assert.equal(placesOf(["b", "new", "a"], {a: "甲島", b: "乙島"}), "乙島、甲島"));
});

describe("dayOf", () => {
  it("is the same day wherever the reader is", () => assert.deepEqual(["2026-12-24", "2027-01-01"].map(dayOf), ["2026 年 12 月 24 日", "2027 年 1 月 1 日"]));
});

describe("replaysOf", () => {
  it("leads to the replay page, with a number only when there are several", () => {
    assert.deepEqual(replaysOf([]), []);
    assert.deepEqual(replaysOf(["s12"]), [{address: "/watch?match=s12", label: "看回放"}]);
    assert.deepEqual(replaysOf(["s1", "a&b"]), [{address: "/watch?match=s1", label: "看第 1 場的回放"}, {address: "/watch?match=a%26b", label: "看第 2 場的回放"}]);
  });
});

describe("nothingYet", () => {
  it("promises the first issue until there has been one", () => assert.equal(nothingYet({begun: false}), "第一期還在編，出刊後就看得到。"));
  it("says that there is no news once the paper has begun", () => assert.equal(nothingYet({begun: true}), "今天沒有新聞"));
});

describe("issueIn", () => {
  it("reads the issue back from its own address", () => assert.equal(issueIn(new URL(addressOf(12), "http://localhost").search), 12));
  it("is the latest without a proper number", () => assert.deepEqual(["", "?issue=", "?issue=0", "?issue=01", "?issue=-1", "?issue=1.5", "?issue=../x"].map(issueIn), Array(7).fill(null)));
});
