// How far bubbles are from whoever speaks, what they cover and how often somebody in view speaks without any bubble: node bubbles.mjs <name> [seconds] [file], with PORT from with.sh. Three islands, wide and on a phone, with screenshots in shots/. The file has what is said instead of the made-up lines: one line of text each, or JSON with a list of texts, a list of {text} or an answer of the server with `speech`. Who speaks and when stays made up.
import {readFileSync} from "node:fs";
import {launch} from "./browser.mjs";
const [name = "bubbles", seconds = "60", file] = process.argv.slice(2);
const textsIn = (path) => {
  const raw = readFileSync(path, "utf8");
  if (!path.endsWith(".json")) return raw.split("\n").map((line) => line.trim()).filter(Boolean);
  const all = JSON.parse(raw);
  return (Array.isArray(all) ? all : all.speech).map((one) => typeof one === "string" ? one : one.text).filter(Boolean);
};
const texts = file ? textsIn(file) : null;
if (texts && !texts.length) throw new Error(`nothing is said in ${file}`);
/** Puts the texts of the file, one after the other, into what the stand-in server answers. */
const retell = async (g) => {
  const told = new Map();
  await g.route(/\/api\/islands\/[^/?]+\/\d+/, async (route) => {
    const response = await route.fetch();
    if (!response.ok()) return route.fulfill({response});
    const json = await response.json();
    for (const line of json.speech ?? []) {
      if (!told.has(line.id)) told.set(line.id, texts[told.size % texts.length]);
      line.text = told.get(line.id);
    }
    await route.fulfill({response, json});
  });
};
const b = await launch();
let failed = 0;
const watch = () => {
  const seen = window.said = {from: Date.now(), looks: 0, silent: 0, speaking: 0, mute: 0, voices: 0, heard: 0, onFace: 0, under: 0, lines: 0, tails: [], covered: {}, hiders: {}, by: new Set()};
  const hit = (a, b) => Math.max(0, Math.min(a.x + a.w, b.x + b.w) - Math.max(a.x, b.x)) * Math.max(0, Math.min(a.y + a.h, b.y + b.h) - Math.max(a.y, b.y));
  // Measured here and not taken from the page, which may have left some out.
  let buttons = [], turn = 0;
  setInterval(() => {
    if (turn++ % 5 === 0) buttons = [...document.querySelectorAll(".world button")].filter((one) => one.checkVisibility({visibilityProperty: true, opacityProperty: true}) && !one.closest(".marks")).map((one) => { const {x, y, width: w, height: h} = one.getBoundingClientRect(); return {x, y, w, h, what: one.getAttribute("aria-label") ?? one.textContent}; }).filter(({y, h}) => y + h > park.top);
    const {bubbles, spots, firm} = park.drawn, spoken = bubbles.filter(({by}) => by), heads = new Map(spots.map((spot) => [spot.id, spot]));
    seen.looks++;
    if (!spoken.length) seen.silent++;
    const {w, h} = park.view, inView = ({x, y, size}) => x >= 8 && x <= w - 8 && y - size * .63 >= park.top + 6 && y - size * .63 <= h - 8;
    const voices = new Set(park.data.speechIn(park.watched).map(({by}) => by).filter((by) => heads.has(by) && inView(heads.get(by))));
    if (voices.size) {
      seen.speaking++;
      if (!spoken.length) seen.mute++;
      seen.voices += voices.size;
      seen.heard += spoken.filter(({by}) => voices.has(by)).length;
    }
    for (const box of spoken) {
      const {x, y, size} = heads.get(box.by), top = y - size * .82;
      if (!seen.by.has(box.by)) seen.lines++;
      if (hit(box, {x: x - size * .2, y: y - size * .79, w: size * .4, h: size * .32}) > 1) seen.onFace++;
      const over = buttons.find((button) => hit(button, box) > 20);
      if (over) { seen.under++; seen.hiders[over.what] = (seen.hiders[over.what] ?? 0) + 1; }
      // Without a length of its own a bubble is measured from its edge to the top of the head.
      seen.tails.push(box.tail ?? Math.hypot(Math.max(box.x - x, 0, x - box.x - box.w), Math.max(box.y - top, 0, top - box.y - box.h)));
      for (const kind of new Set(firm.filter((one) => hit(one, box) > 20).map(({kind}) => kind))) seen.covered[kind] = (seen.covered[kind] ?? 0) + 1;
    }
    seen.by = new Set(spoken.map(({by}) => by));
  }, 200);
};
await Promise.all((process.env.ISLANDS ?? "reversi,hearts,gate").split(",").flatMap((island) => Object.entries({wide: [1440, 900], phone: [390, 664]}).map(async ([size, [width, height]]) => {
  const g = await (await b.newContext({viewport: {width, height}, ...width < 600 && {hasTouch: true, isMobile: true, deviceScaleFactor: 2}})).newPage();
  g.on("pageerror", (e) => { failed++; console.log("NOT OK", island, size, e.message); });
  if (texts) await retell(g);
  await g.goto(`http://127.0.0.1:${process.env.PORT}/island/${island}`);
  await g.waitForFunction("window.park?.drawn.bubbles.some(({by}) => by)", null, {timeout: 40000});
  await g.evaluate(watch);
  for (let n = 1; n <= 3; n++) { await g.waitForTimeout(Number(seconds) * 1000 / 3); await g.screenshot({path: `shots/${name}-${island}-${size}-${n}.png`}); }
  const {from, looks, silent, speaking, mute, voices, heard, onFace, under, lines, tails, covered, hiders} = await g.evaluate("window.said"), longest = Math.max(...tails);
  const share = speaking ? mute / speaking : 0, ok = longest <= 40 && lines > 0 && onFace === 0 && share <= .05;
  if (!ok) failed++;
  console.log(ok ? "ok" : "NOT OK", island, size, `longest tail ${longest.toFixed(0)} px, ${(lines / (Date.now() - from) * 60000).toFixed(1)} lines a minute, somebody in view speaks but no bubble ${(share * 100).toFixed(1)}% (of ${(speaking / looks * 100).toFixed(0)}% of the time), no bubble at all ${(silent / looks * 100).toFixed(0)}%, ${(heard / (voices || 1) * 100).toFixed(0)}% of the speakers in view have one, on the face of the speaker ${onFace} times, under a button ${(under / tails.length * 100).toFixed(1)}%${under ? ` (${Object.entries(hiders).map(([what, n]) => `${what} ${(n / tails.length * 100).toFixed(1)}%`).join(", ")})` : ""}, ${(tails.length / looks).toFixed(1)} bubbles at a time, share that covers:`, Object.entries(covered).map(([kind, n]) => `${kind} ${(n / tails.length * 100).toFixed(1)}%`).join(", ") || "nothing");
})));
await b.close();
process.exit(failed ? 1 : 0);
