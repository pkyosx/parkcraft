import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {toPark, toScreen} from "../camera.ts";
import {aboveText} from "../chosen.ts";

describe("aboveText", () => {
  const camera = {x: 0, y: 0, k: 0.79}, view = {w: 390, h: 664}, top = 60, text = 664 * 0.6 - 12;
  const at = (x: number, y: number, holds?: number) => ({spots: [{id: "a", cell: "pier", x, y, size: 95, holds}], tags: [{id: "a", x: x - 50, y: y + 3, w: 100, h: 17}]});
  const moved = (shown: ReturnType<typeof at>, [x, y]: [number, number]) => toScreen(aboveText(shown, "a", "pier", camera, view, top)!, view, toPark(camera, view, [x, y]));
  it("brings the feet and the name of somebody in front out from under the text", () => assert.ok(moved(at(200, 420), [200, 440])[1] <= text));
  it("keeps what is carried on the screen", () => assert.ok(moved(at(360, 300, 1), [360 + 95 * 0.5, 300])[0] <= view.w));
  it("does not move for somebody who can be seen, who is in another cell or who is not there", () => {
    assert.equal(aboveText(at(200, 300), "a", "pier", camera, view, top), null);
    assert.equal(aboveText(at(200, 420), "a", "plaza", camera, view, top), null);
    assert.equal(aboveText(at(200, 420), "b", "pier", camera, view, top), null);
  });
});
