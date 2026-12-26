// Things left on the ground: GROUND=<island>/<cell> node ground.mjs <name> <wide|phone|calm|phone-calm> <island or island/cell>
import {launch} from "./browser.mjs";
const [name, kind, place] = process.argv.slice(2);
const b = await launch();
const g = await (await b.newContext({...kind.startsWith("phone") ? {viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true} : {viewport: {width: 1280, height: 720}}, reducedMotion: kind.endsWith("calm") ? "reduce" : "no-preference"})).newPage();
g.on("pageerror", (e) => { console.log("error", e.message); process.exitCode = 1; });
await g.goto(`http://127.0.0.1:${process.env.PORT}/island/${place}`);
await g.waitForFunction("window.park?.camera && !park.flying && !park.art.loading && park.drawn.residents > 0", null, {timeout: 30000});
for (const [what, wrapped, taken, second] of [["1put", true, false, 0.4], ["2put", false, false, 0.4], ["3lie", false, false, 3], ["4come", true, true, -0.6], ["4open", true, true, 0.8], ["5open", true, true, 2.2], ["6take", false, true, 0.5], ["7take", false, true, 2.5], ["8back", false, true, 6.6]]) {
  await g.waitForFunction(({wrapped, taken, second}) => [...park.data.ground.values()].flat().some((one) => {
    const since = (park.data.now() - Date.parse(taken ? one.taken?.t : one.t)) / 1000;
    return one.wrapped === wrapped && since >= second && since < second + 0.6;
  }), {wrapped, taken, second}, {timeout: 60000});
  await g.waitForTimeout(kind.endsWith("calm") ? 700 : 60);
  await g.screenshot({path: `shots/${name}-${kind}-${place.replace("/", "-")}-${what}.png`});
}
await b.close();
console.log(place, kind, "done");
