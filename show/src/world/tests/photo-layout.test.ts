import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {STANDING} from "../places.ts";
import {arrange, captionOf, dateOf, lineUp, onPier, figureRect, fileOf, frameOf, rowsFrame, signFor, signature} from "../photo-layout.ts";
import type {PhotoPerson} from "../photo-layout.ts";
import type {Seat} from "../art.ts";

const group = (count: number, more: Partial<PhotoPerson>[] = []): PhotoPerson[] => Array.from({length: count}, (_, n) => ({id: String(n + 1), name: "小浪", color: 0, look: {}, doing: "stand", ...more[n]}));
const seats: Seat[] = [{kind: "bench", x: -182, y: -152}, {kind: "bench", x: -141, y: -152, flip: true}, {kind: "stand", x: 0, y: -150, view: "back"}, ...STANDING];
const holds = (outer: {x: number; y: number; w: number; h: number}, inner: typeof outer) => inner.x >= outer.x && inner.y >= outer.y && inner.x + inner.w <= outer.x + outer.w && inner.y + inner.h <= outer.y + outer.h;

describe("dateOf", () => {
  it("has the day with dots and the part of the day", () => assert.equal(dateOf({day: "2026-12-24", when: "晚上"}), "2026.12.24 晚上"));
});

describe("captionOf", () => {
  const at = Date.parse("2026-12-24T05:50:00Z");
  it("has the whole park, the island, or the island and the place", () => assert.deepEqual([captionOf(at), captionOf(at, undefined, "入口島"), captionOf(at, undefined, "入口島", "歡迎廣場")].map(({place}) => place), ["八爪樂園全景", "入口島", "入口島・歡迎廣場"]));
  it("has the day and the part of the day in Taiwan, like the photos of the server", () => {
    for (const [hour, when] of [[0, "深夜"], [4, "深夜"], [5, "早上"], [11, "中午"], [13, "下午"], [17, "傍晚"], [19, "晚上"], [23, "晚上"]] as const) {
      const {day, when: said} = captionOf(Date.parse(`2026-12-25T${String(hour).padStart(2, "0")}:30:00+08:00`));
      assert.deepEqual([day, said], ["2026-12-25", when]);
    }
  });
  it("has the part of the day in the park while days pass faster there, and the day in Taiwan", () => {
    const fast = {clock: "", day_minutes: 240, shift_minutes: 0};
    for (const [time, when] of [["20:00", "深夜"], ["20:49", "深夜"], ["20:50", "早上"], ["21:50", "中午"], ["22:10", "下午"], ["22:50", "傍晚"], ["23:10", "晚上"], ["23:59", "晚上"]] as const) {
      const {day, when: said} = captionOf(Date.parse(`2026-12-25T${time}:00+08:00`), fast);
      assert.deepEqual([time, day, said], [time, "2026-12-25", when]);
    }
  });
});

describe("fileOf", () => {
  it("names the park, the place without its island and the day", () => assert.equal(fileOf({place: "入口島・歡迎廣場", day: "2026-12-24"}), "八爪樂園-歡迎廣場-20261224.png"));
  it("leaves out what a file name may not have", () => assert.equal(fileOf({place: "a/b:c", day: "2026-12-24"}), "八爪樂園-abc-20261224.png"));
});

describe("signature", () => {
  it("has the name of the park and the address of the page", () => assert.equal(signature("park.example:8080"), "八爪樂園 ParkCraft・park.example:8080"));
});

describe("arrange", () => {
  it("gives everybody a place of their own, up to twelve", () => {
    for (let count = 1; count <= 12; count++) assert.equal(new Set([...arrange(group(count), seats).values()].map(({x, y}) => `${x},${y}`)).size, count);
  });
  it("turns nobody away from the camera", () => assert.ok([...arrange(group(12), seats).values()].every(({view}) => view !== "back")));
  it("puts those who sit on a bench", () => assert.equal(arrange(group(3, [{doing: "sit"}]), seats).get("1")!.kind, "bench"));
  it("leaves those who bathe in the water", () => assert.equal(arrange(group(3, [{doing: "soak"}]), [...seats, {kind: "soak", x: 60, y: -80}]).get("1")!.kind, "soak"));
  it("has nobody stand before a head in the water", () => {
    const placed = arrange(group(3, [{doing: "soak"}]), [...seats, {kind: "soak", x: 0, y: -80}]);
    assert.ok(["2", "3"].every((id) => Math.abs(placed.get(id)!.x) >= 80 || placed.get(id)!.y <= -80));
  });
  it("keeps the order from left to right of those in one row", () => {
    const placed = arrange(group(4, [{at: [0.9, 0.8]}, {at: [0.2, 0.8]}, {at: [0.6, 0.8]}, {at: [0.4, 0.8]}]), seats);
    assert.deepEqual([...placed].sort(([, a], [, b]) => a.x - b.x).map(([id]) => id), ["2", "4", "3", "1"]);
  });
  it("puts whoever took the photo in the middle of those with the same place", () => {
    const xs = [...arrange(group(5, Array.from({length: 5}, () => ({at: [0.5, 0.7] as [number, number]}))), seats, "4")].sort(([, a], [, b]) => a.x - b.x).map(([id]) => id);
    assert.equal(xs.indexOf("4"), 2);
  });
  it("lets those stand who play at a table", () => assert.ok([...arrange(group(4, Array.from({length: 4}, () => ({doing: "playing"}))), [...seats, {kind: "play", x: 0, y: -90}]).values()].every(({kind}) => kind === "stand")));
  it("puts two who hold hands side by side, even if only one of them says so", () => {
    const placed = arrange(group(5, [{}, {hand: "4"}]), seats), [a, b] = [placed.get("2")!, placed.get("4")!];
    assert.deepEqual([Math.abs(a.x - b.x), a.y - b.y], [48, 0]);
  });
});

describe("lineUp", () => {
  const fire: [number, number, number, number][] = [[-40, -180, 80, 100]];
  const crowds = [[], fire].flatMap((things) => Array.from({length: 10}, (_, n) => lineUp(group(n + 3), things)));
  it("has two rows, with room for a hat and a name between them, and nobody close to the next one", () => {
    for (const {places} of crowds) {
      const all = [...places.values()], rows = [...new Set(all.map(({y}) => y))];
      assert.equal(rows.length, 2);
      assert.ok(Math.abs(rows[0] - rows[1]) >= 118 + 20);
      for (const a of all) for (const b of all) assert.ok(a === b || a.y !== b.y || Math.abs(a.mid - b.mid) >= 68);
    }
  });
  it("leaves the sight of the place free, with about as many on each side", () => {
    for (let count = 3; count <= 12; count++) {
      const xs = [...lineUp(group(count, [{hand: "2"}, {}, {hand: "4"}]), fire).places.values()].map(({x}) => x);
      assert.ok(xs.every((x) => Math.abs(x) >= 52));
      if (count > 6) assert.ok(Math.abs(xs.filter((x) => x < 0).length * 2 - count) <= 2, `${count}`);
    }
  });
  it("keeps those together who hold hands, even if only one of them says so", () => {
    const {places} = lineUp(group(7, [{}, {hand: "5"}]), fire), [a, b] = [places.get("2")!, places.get("5")!];
    assert.deepEqual([Math.abs(a.x - b.x), a.y - b.y], [48, 0]);
  });
  it("has those in front who sit or sleep, and whoever took the photo", () => {
    const {places} = lineUp(group(8, [{}, {}, {}, {}, {}, {doing: "sit"}, {doing: "rest"}]), [], "8"), near = Math.max(...[...places.values()].map(({y}) => y));
    assert.deepEqual(["6", "7", "8"].map((id) => [places.get(id)!.y, places.get(id)!.kind]), [[near, "ground"], [near, "ground"], [near, "stand"]]);
  });
  it("is in the picture as a whole", () => {
    for (const rows of crowds) for (const place of rows.places.values()) assert.ok(holds(rowsFrame(rows), figureRect(place)));
  });
});

describe("onPier", () => {
  it("shows every face on a narrow pier, up to twelve", () => {
    for (let count = 2; count <= 12; count++) {
      const spots = onPier([{kind: "stand", x: -190, y: -92}, {kind: "stand", x: -70, y: -88}], count);
      for (const a of spots) for (const b of spots) assert.ok(a === b || a.y !== b.y || Math.abs(a.x - b.x) >= 47, `${count}`);
    }
  });
});

describe("frameOf", () => {
  it("contains everybody and the sign in the shape of the picture", () => {
    for (let count = 1; count <= 12; count++) {
      const placed = [...arrange(group(count, [{doing: "sit"}]), seats).values()], sign = signFor("gate", "plaza", "歡迎廣場", placed, []).rect, frame = frameOf(placed, sign, 1.5);
      for (const rect of [...placed.map(figureRect), sign]) assert.ok(holds(frame, rect), `${count}`);
      assert.ok(Math.abs(frame.w / frame.h - 1.5) < 1e-9);
    }
  });
  it("is closer for one than for twelve", () => {
    const [one, twelve] = [1, 12].map((count) => { const placed = [...arrange(group(count), seats).values()]; return frameOf(placed, signFor("gate", "plaza", "歡迎廣場", placed, []).rect).w; });
    assert.ok(one < twelve);
  });
});

describe("signFor", () => {
  it("is the lettering of the cell where there is one", () => assert.deepEqual(signFor("gate", "arch", "大拱門", [], []), {rect: {x: -130, y: -312, w: 260, h: 78}, drawn: false}));
});
