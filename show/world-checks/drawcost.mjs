// Milliseconds that one frame of an island takes, without fireworks and at chosen seconds of them, everything else standing still: node drawcost.mjs <phone|wide> <island> <second...>
import {launch} from "./browser.mjs";
const [kind, island, ...seconds] = process.argv.slice(2);
const b = await launch();
const g = await (await b.newContext(kind === "phone" ? {viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true} : {viewport: {width: 1280, height: 720}})).newPage();
await g.goto(`http://127.0.0.1:${process.env.PORT}/island/${island}`);
await g.waitForFunction("window.park?.camera && !park.flying && !park.art.loading && park.frames > 20", null, {timeout: 30000});
const costs = await g.evaluate(async (seconds) => {
  const c = document.querySelector("canvas").getContext("2d"), now = park.data.now(), rows = new Map(["none", ...seconds].map((second) => [second, []]));
  park.data.now = () => now;
  // In turn, so that whatever else the computer does falls on all of them alike.
  for (let n = 0; n < 40; n++) for (const [second, list] of rows) {
    park.data.overview.fireworks = second === "none" ? null : {since: new Date(now - second * 1000).toISOString(), until: ""};
    const start = performance.now();
    park.frame(); c.getImageData(0, 0, 1, 1);
    list.push(performance.now() - start);
    if (n % 10 === 9) await new Promise((done) => setTimeout(done));
  }
  return [...rows].map(([second, list]) => [second, list.sort((a, b) => a - b)[list.length >> 1]]);
}, seconds);
console.log(kind, island, costs.map(([second, ms]) => `${second}: ${ms.toFixed(1)} ms`).join(", "));
await b.close();
