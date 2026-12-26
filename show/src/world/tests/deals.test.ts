import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {SHOWN, dealAt, dealWords} from "../deals.ts";
import type {Deal} from "../deals.ts";

const deal: Deal = {do: "sell", item: "tuna", coins: 10, t: new Date(20000).toISOString()};

describe("dealAt", () => {
  it("is seen from its time on for a while, unless asleep", () => {
    assert.equal(dealAt({asleep: false, deal}, 19000), null);
    assert.equal(dealAt({asleep: false, deal}, 21000)!.at, 1);
    assert.equal(dealAt({asleep: false, deal}, 20000 + SHOWN * 1000), null);
    assert.equal(dealAt({asleep: true, deal}, 21000), null);
  });
});

describe("dealWords", () => {
  it("tells what was sold or bought and for how much", () => {
    assert.equal(dealWords("海鷗", deal), "海鷗賣掉鮪魚 +10 貝殼幣");
    assert.equal(dealWords("海鷗", {...deal, do: "buy", item: "fisher", coins: 18}), "海鷗買了漁夫帽 -18 貝殼幣");
  });
});
