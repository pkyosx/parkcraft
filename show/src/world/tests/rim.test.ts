import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {DARK, LIGHT, RIM_ROOM, reachAt} from "../rim.ts";

const light = (hex: string) => { const [r, g, b] = [1, 3, 5].map((at) => parseInt(hex.slice(at, at + 2), 16) / 255).map((one) => one <= 0.04045 ? one / 12.92 : ((one + 0.055) / 1.055) ** 2.4); return 0.2126 * r + 0.7152 * g + 0.0722 * b; };
const contrast = (a: string, b: string) => { const [low, high] = [light(a), light(b)].sort((x, y) => x - y); return (high + 0.05) / (low + 0.05); };

describe("the edge of a figure", () => {
  it("stands out from the ground, whatever colour that has, under every sky", () => {
    for (const edge of Object.values(LIGHT))
      for (let level = 0; level < 256; level++) for (const color of [[1, 1, 1], [1, 0.4, 1], [0.3, 1, 0.3], [1, 0.6, 0.2], [0.4, 0.4, 1]].map((mix) => "#" + mix.map((one) => Math.round(one * level).toString(16).padStart(2, "0")).join(""))) assert.ok(Math.max(contrast(color, edge), contrast(color, DARK)) > 3, `${color} next to ${edge}`);
  });
  it("fits into the room around a figure, and can still be seen far away", () => {
    for (const size of [0.25, 0.5, 1]) assert.ok(reachAt(size).dark <= RIM_ROOM * size);
    for (const size of [0.06, 0.12]) assert.ok(reachAt(size).light >= 0.8 && reachAt(size).dark - reachAt(size).light > 0.59);
  });
});
