// The Christmas decorations: node christmas.mjs <name>, with PORT from with.sh and CHRISTMAS=1. Screenshots of an island and of the grid world, and how long one picture takes to draw with and without them.
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "christmas", b = await launch(), at = `http://127.0.0.1:${process.env.PORT}`;
const wide = {viewport: {width: 1440, height: 900}}, phone = {viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true};
const sizes = {wide, phone, calm: {...phone, reducedMotion: "reduce"}};
for (const [page, path, stage] of [["island", "/island/gate", "park"], ["grid", "/grid.html", "grid"]]) await Promise.all(Object.entries(sizes).map(async ([size, options]) => {
  const g = await (await b.newContext(options)).newPage();
  g.on("pageerror", (e) => console.log("NOT OK", page, size, e.message));
  g.on("response", (r) => { if (r.status() >= 400) console.log("NOT OK", page, size, r.status(), r.url()); });
  await g.goto(at + path);
  await g.waitForTimeout(7000);
  await g.screenshot({path: `shots/${name}-${page}-${size}.png`});
  if (size === "calm") return;
  const net = await g.context().newCDPSession(g);
  for (const slower of size === "phone" ? [1, 4] : [1]) {
  await net.send("Emulation.setCPUThrottlingRate", {rate: slower});
  const cost = await g.evaluate((stage) => {
    const it = window[stage], c = document.querySelector("canvas").getContext("2d"), times = {on: [], off: []};
    for (let n = 0; n < 30; n++) for (const on of n % 2 ? [true, false] : [false, true]) { it.feed.overview.christmas = on; const t = performance.now(); it.frame(); c.getImageData(0, 0, 1, 1); times[on ? "on" : "off"].push(performance.now() - t); }
    const middle = (list) => list.sort((a, b) => a - b)[list.length >> 1].toFixed(1);
    return `without ${middle(times.off)} ms, with ${middle(times.on)} ms`;
  }, stage);
  console.log(page, size, slower > 1 ? `${slower} times slower` : "", cost);
  }
}));
await b.close();
