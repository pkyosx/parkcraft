import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {waiting} from "../feed.ts";

describe("waiting", () => {
  it("tells a full park from one that cannot be read and from one that has not answered yet", () => {
    assert.deepEqual([{full: true, problem: true}, {full: false, problem: true}, {full: false, problem: false}].map((state) => waiting("小報", state)), ["現在觀眾滿了，請過幾分鐘再來。這一頁會自動再試。", "暫時讀不到小報，會自動再試。", "正在讀取小報。"]);
  });
});
