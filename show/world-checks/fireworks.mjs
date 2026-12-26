// Fireworks at chosen seconds of the show: FIREWORKS=<1|own> node fireworks.mjs <name> <wide|phone|calm> <island, island/cell or park> <second...>; "none" measures without them
import {launch} from "./browser.mjs";
const [name, kind, place, ...seconds] = process.argv.slice(2);
const b = await launch();
const g = await (await b.newContext(kind === "phone" ? {viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true} : {viewport: {width: 1280, height: 720}, reducedMotion: kind === "calm" ? "reduce" : "no-preference"})).newPage();
g.on("pageerror", (e) => { console.log("error", e.message); process.exitCode = 1; });
await g.goto(`http://127.0.0.1:${process.env.PORT}/island/${place === "park" ? "" : place}`);
await g.waitForFunction("window.park?.camera && !park.flying && !park.art.loading && park.frames > 2", null, {timeout: 30000});
for (const second of seconds) {
  if (second === "none") await g.waitForFunction(() => park.show === null, null, {timeout: 90000}); else await g.waitForFunction((second) => park.show >= second && park.show < second + 6, Number(second), {timeout: 90000});
  const from = await g.evaluate(() => [park.frames, performance.now()]);
  await g.screenshot({path: `shots/${name}-${kind}-${place.replace("/", "-")}-${second}.png`});
  await g.waitForTimeout(1000);
  console.log(place, kind, second, "s:", await g.evaluate(([frames, at]) => Math.round((park.frames - frames) / (performance.now() - at) * 1000), from), "frames a second");
}
await b.close();
