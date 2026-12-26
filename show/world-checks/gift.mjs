// Presents that are given and opened: GIFTS=<island>/<cell>,... node gift.mjs <name> [phone|calm]
import {launch} from "./browser.mjs";
const [name, kind] = process.argv.slice(2);
const b = await launch();
await Promise.all(process.env.GIFTS.split(",").map(async (place) => {
  const g = await (await b.newContext(kind === "phone" ? {viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true} : {viewport: {width: 1280, height: 720}, reducedMotion: kind === "calm" ? "reduce" : "no-preference"})).newPage();
  g.on("pageerror", (e) => console.log("error", e.message));
  await g.goto(`http://127.0.0.1:${process.env.PORT}/island/${place}`);
  await g.waitForFunction("window.park?.camera && !park.flying && !park.art.loading && park.drawn.residents > 0", null, {timeout: 30000});
  const shot = (what) => g.screenshot({path: `shots/${name}-${place.replace("/", "-")}-${what}.png`});
  const who = () => g.evaluate(() => park.drawn.spots.filter(({acts}) => acts).map(({id}) => id).join());
  // Without motion the page is drawn so rarely that one can follow the other without a pause.
  const next = (last) => g.waitForFunction((last) => { const now = park.drawn.spots.filter(({acts}) => acts).map(({id}) => id).join(); if (now !== last) window.passed = true; return now && window.passed; }, last, {timeout: 40000});
  let last = "";
  for (const [what, moments] of [["1give", [600, 1600]], ["2open", [500, 1300, 2000]], ["3asleep", [600, 1600]], ["4away", [600]]]) {
    await g.evaluate(() => { window.passed = false; });
    await next(last);
    last = await who();
    for (const [n, wait] of (kind === "calm" ? [600] : moments).entries()) { await g.waitForTimeout(wait); await shot(`${what}-${n}`); }
  }
  console.log(place, "done");
}));
await b.close();
