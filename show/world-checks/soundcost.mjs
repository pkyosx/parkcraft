// Milliseconds that one frame takes with the sounds of the islands off and on, and those spent in parkSound alone while people walk: node soundcost.mjs <phone|wide> <island|grid> <view...>
// Views: default, crowd (most residents while they can be heard), close (steps can be heard), whole (the whole grid world). ENGINE=webkit for Safari's engine.
import {launch, webkit} from "./browser.mjs";
const [kind, page, ...views] = process.argv.slice(2);
const b = await (process.env.ENGINE === "webkit" ? webkit.launch() : launch());
const g = await (await b.newContext(kind === "phone" ? {viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true} : {viewport: {width: 1280, height: 720}})).newPage();
const address = `http://127.0.0.1:${process.env.PORT}/${page === "grid" ? "grid.html" : "island/gate"}`;
// Chromium only gives an isolated page a clock finer than 0.1 ms.
await g.route(address, async (route) => { const response = await route.fetch(); await route.fulfill({response, headers: {...response.headers(), "cross-origin-opener-policy": "same-origin", "cross-origin-embedder-policy": "require-corp"}}); });
await g.addInitScript(() => {
  window.ears = {starts: []};
  window.AudioContext = class extends AudioContext { constructor(...given) { super(...given); ears.context = this; } };
  const {start} = AudioBufferSourceNode.prototype;
  AudioBufferSourceNode.prototype.start = function (...given) { ears.starts.push(this.buffer.duration); return start.apply(this, given); };
});
await g.goto(address);
await g.waitForFunction(() => window.park ? park.camera && !park.flying && !park.art.loading && park.frames > 20 && park.drawn.spots.length : window.grid?.spots.length && grid.frames > 20, null, {timeout: 30000});
await g.locator("button.sound").click();
await g.waitForFunction("ears.context?.state === 'running'");
for (const view of views) {
  const found = await g.evaluate(async (view) => {
    const stage = window.park ?? window.grid, {feed} = stage, c = document.querySelector("canvas").getContext("2d"), {server} = feed, {w, h} = stage.view;
    const wait = (ms) => new Promise((done) => setTimeout(done, ms));
    const loops = () => new Set(ears.starts.filter((seconds) => seconds > 20)).size;
    const middle = (list) => [...list].sort((one, other) => one - other)[list.length >> 1];
    const drawn = () => window.park ? park.drawn.spots.filter(({x, y}) => x >= 0 && y >= 0 && x <= w && y <= h) : grid.spots;
    const walkers = () => window.park ? drawn().filter(({posture}) => posture === "walk").length : grid.zones.flatMap(({people}) => people).filter(({id, walk}) => walk && feed.now() >= walk.leave && feed.now() < walk.arrive && grid.spots.some((spot) => spot.id === id)).length;
    if (view === "whole") { grid.camera = {x: grid.grid.size[0] / 2, y: grid.grid.size[1] / 2, k: grid.least}; grid.pan(0, 0); }
    if (view === "crowd" || view === "close") {
      // Residents are only heard from closer than a whole island, and steps only from close to a place.
      const near = view === "close", lands = window.grid?.grid.islands.filter(({open}) => open), r = window.park?.site(park.focus.island).box;
      const island = lands ? Math.min(w / lands[0].size[0], h / lands[0].size[1]) : park.steps.island;
      const k = !near ? island * 1.03 : lands ? Math.max(island * 1.3, Math.min(48, Math.max(w, h) / 24)) : park.steps.cell;
      const at = lands ? lands.flatMap((land) => near ? land.places : land).map(({at, size}) => [at[0] + size[0] / 2, at[1] + size[1] / 2]) : [1, 2, 3, 4, 5].flatMap((x) => [1, 2, 3].map((y) => [r.x + r.w * x / 6, r.y + r.h * y / 4]));
      let best = {count: -1};
      for (const [x, y] of at) { stage.camera = {x, y, k}; stage.pan(0, 0); stage.frame(); if (drawn().length > best.count) best = {count: drawn().length, camera: stage.camera}; }
      stage.camera = best.camera; stage.pan(0, 0);
    }
    for (let known = -1; known !== loops();) { known = loops(); await wait(3000); }

    feed.stop();
    const moment = server();
    feed.server = () => moment;
    const costs = {off: [], on: []}, residents = drawn().length;
    for (let n = 0; n < 40; n++) {
      // In turn, so that whatever else the computer does falls on both alike.
      const state = n % 2 ? "on" : "off", wanted = state === "on" ? "running" : "suspended";
      document.querySelector("button.sound").click();
      for (let tries = 0; ears.context.state !== wanted; tries++) { if (tries > 300) throw new Error(`never ${wanted}`); await wait(10); }
      await wait(60);
      // Twenty at once, because Safari's clock only knows whole milliseconds.
      const start = performance.now();
      for (let m = 0; m < 20; m++) { stage.frame(); c.getImageData(0, 0, 1, 1); }
      costs[state].push((performance.now() - start) / 20);
    }
    // What two halves of the same differ by is noise.
    const noise = Math.max(...Object.values(costs).map((list) => Math.abs(middle(list.filter((_, n) => n % 2)) - middle(list.filter((_, n) => !(n % 2))))));

    feed.server = server; feed.stopped = false; feed.start();
    await wait(4000);
    const inside = [], before = ears.starts.length, walking = [], clock = ears.context.currentTime;
    let from = 0, {frames, corner} = stage;
    // parkSound comes after the small map and before the frame is counted.
    if (window.park) Object.defineProperty(stage, "corner", {configurable: true, get() { from = performance.now(); return null; }, set() {}});
    else { const draw = stage.drawMini; stage.drawMini = (...given) => { draw.apply(stage, given); from = performance.now(); }; }
    Object.defineProperty(stage, "frames", {configurable: true, get: () => frames, set(n) { inside.push(performance.now() - from); frames = n; }});
    for (let n = 0; n < 40; n++) { await wait(250); walking.push(walkers()); }
    delete stage.drawMini;
    if (window.park) Object.defineProperty(stage, "corner", {configurable: true, writable: true, value: corner});
    Object.defineProperty(stage, "frames", {configurable: true, writable: true, value: frames});
    inside.sort((one, other) => one - other);
    return {
      residents, off: middle(costs.off), on: middle(costs.on), noise, inside: middle(inside), mean: inside.reduce((sum, ms) => sum + ms, 0) / inside.length, p95: inside[Math.floor(inside.length * 0.95)], most: inside.at(-1), pictures: inside.length, walking: walking.reduce((sum, n) => sum + n, 0) / walking.length,
      heard: ears.starts.slice(before).filter((seconds) => seconds < 20).length, loops: loops(), sound: ears.context.state === "running" && ears.context.currentTime > clock + 5,
    };
  }, view);
  const {residents, off, on, noise, inside, mean, p95, most, pictures, walking, heard, loops, sound} = found;
  if (!sound || !loops || !residents && view !== "whole") throw new Error(`not measured: ${JSON.stringify(found)}`);
  console.log(`${kind} ${page} ${view}: ${residents} residents, off ${off.toFixed(2)} ms, on ${on.toFixed(2)} ms, noise ${noise.toFixed(2)} ms; parkSound ${inside.toFixed(3)} ms, mean ${mean.toFixed(3)} ms, 95% ${p95.toFixed(3)} ms, most ${most.toFixed(2)} ms in ${pictures} pictures, ${walking.toFixed(1)} walking, ${heard} effects, ${loops} loops started`);
}
await b.close();
