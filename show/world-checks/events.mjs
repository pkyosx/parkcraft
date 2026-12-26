// What happens by itself, at chosen seconds: EVENTS=<id>@<island> node events.mjs <name> <wide|phone|calm|phone-calm> <island, island/cell or park> <second...>
import {launch} from "./browser.mjs";
const [name, kind, place, ...seconds] = process.argv.slice(2);
const b = await launch();
const g = await (await b.newContext({...kind.startsWith("phone") ? {viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true} : {viewport: {width: 1280, height: 720}}, reducedMotion: kind.endsWith("calm") ? "reduce" : "no-preference"})).newPage();
g.on("pageerror", (e) => { console.log("error", e.message); process.exitCode = 1; });
await g.goto(`http://127.0.0.1:${process.env.PORT}/island/${place === "park" ? "" : place}`);
await g.waitForFunction("window.park?.camera && !park.flying && !park.art.loading && park.frames > 2", null, {timeout: 30000});
for (const second of seconds) {
  await g.waitForFunction((second) => { const [one] = park.data.overview.passing, since = one && (park.data.now() - Date.parse(one.at)) / 1000; return since >= second && since < second + 1; }, Number(second), {timeout: 90000});
  await g.waitForTimeout(300);
  await g.screenshot({path: `shots/${name}-${kind}-${place.replace("/", "-")}-${second}.png`});
}
await b.close();
console.log(place, kind, "done");
