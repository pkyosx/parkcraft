// BOARD=1 LOUNGE=1 PAST=60 ./with.sh 100 day 100 node three.mjs <name>: the way from the map back to the 3D front page, in six sizes, from three addresses, with the longest notice; not there while 3D is off, on a device without it and inside another page. Screenshots in shots/.
import {launch} from "./browser.mjs";
const b = await launch(process.env.ENGINE === "webkit" ? [] : ["--enable-unsafe-swiftshader"]), at = `http://127.0.0.1:${process.env.PORT}`, core = process.env.ENGINE ?? "chromium", name = process.argv[2] ?? "three"; let bad = 0;
const say = (ok, ...w) => { if (!ok) bad++; console.log(ok ? "ok" : "NOT OK", core, ...w); };
const SIZES = {wide: [1440, 900], tablet: [768, 1024], phone: [390, 664], small: [360, 640], low: [664, 390], lower: [844, 390]}, link = (g) => g.getByRole("link", {name: "看 3D 島群"});
const open = async (size, address, {notice, off, blind} = {}) => {
  const [width, height] = SIZES[size], touch = Math.min(width, height) < 500, c = await b.newContext({viewport: {width, height}, reducedMotion: "reduce", ...touch && {deviceScaleFactor: 2, hasTouch: true, isMobile: true}});
  await c.addInitScript((blind) => { localStorage.setItem("octopark-met", "yes"); if (blind) { const get = HTMLCanvasElement.prototype.getContext; HTMLCanvasElement.prototype.getContext = function (kind, ...more) { return kind === "webgl2" ? null : get.call(this, kind, ...more); }; } }, blind);
  const g = await c.newPage(); g.setDefaultTimeout(30000); g.on("pageerror", (e) => say(false, size, e.message));
  await g.route((u) => u.pathname === "/api/islands", async (r) => { try { const a = await r.fetch(), j = await a.json(); j.guests = true; if (notice) j.notice = {text: "公告" + "很長很長的公告文字總共剛好二十個字喔喔、".repeat(6) + "結束", until: new Date(Date.now() + 36e5).toISOString()}; await r.fulfill({response: a, json: j}); } catch { await r.continue().catch(() => {}); } });
  await g.route((u) => u.pathname === "/" && !u.search, (r) => r.request().method() === "HEAD" ? r.fulfill({headers: {"Content-Security-Policy": off ? "frame-ancestors 'self'" : "default-src 'none'; script-src 'unsafe-inline'; frame-ancestors 'self'"}, body: ""}) : r.continue());
  await g.goto(at + address); await g.waitForFunction("window.park?.camera && document.querySelector('.world > header nav .board')"); await g.waitForTimeout(1200); return g;
};
for (const size of Object.keys(SIZES)) await Promise.all([["park", "/?island=all"], ["island", "/?island=gate"], ["cell", "/?island=gate&cell=belltower"]].flatMap(([level, address]) => [false, true].map(async (notice) => {
  const g = await open(size, address, {notice}), what = `${level}${notice ? "-notice" : ""}`; await g.screenshot({path: `shots/${name}-${core}-${size}-${what}.png`});
  const seen = await g.evaluate(() => {
    const a = [...document.querySelectorAll("header nav a")].find((e) => e.textContent === "看 3D 島群"); if (!a) return {there: false};
    const r = a.getBoundingClientRect(), others = [...document.querySelectorAll(".world > header button, .world > header summary, .world > header .count, .zoom button, .world > aside, .minimap button")].filter((e) => e.checkVisibility()).filter((e) => { const o = e.getBoundingClientRect(); return o.width && o.left < r.right - 1 && o.right > r.left + 1 && o.top < r.bottom - 1 && o.bottom > r.top + 1; }).map((e) => e.textContent.slice(0, 8));
    return {there: true, hit: [[.1, .5], [.5, .5], [.9, .5]].every(([x, y]) => a.contains(document.elementFromPoint(r.left + r.width * x, r.top + r.height * y))), in: r.left >= 0 && r.right <= innerWidth && r.top >= 0 && r.bottom <= innerHeight, high: Math.round(r.height), others};
  });
  say(seen.there && seen.hit && seen.in && seen.high >= 44 && !seen.others.length, size, what, JSON.stringify(seen));
  if (level === "cell" && !notice) { const [r] = await Promise.all([g.waitForRequest((r) => r.isNavigationRequest() && r.url() === at + "/"), link(g).click()]); say(Boolean(r), size, "it leads to the front page"); }
  await g.context().close();
})));
for (const [what, how] of [["while 3D is off", {off: true}], ["on a device without 3D", {blind: true}]]) { const g = await open("phone", "/?island=gate", how); say(await link(g).count() === 0, "it is not there", what); await g.context().close(); }
const g = await open("wide", "/?island=gate"); await g.setContent(`<iframe src="${at}/?island=gate" width="800" height="600"></iframe>`); const inside = g.frameLocator("iframe"); await inside.locator("header nav .board").waitFor(); say(await inside.getByRole("link", {name: "看 3D 島群"}).count() === 0, "it is not there inside another page");
await b.close(); process.exit(bad ? 1 : 0);
