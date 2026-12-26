// What an AI said goes away once the server does not list it any more, and after a minute when the server does not answer: node taken.mjs, with PORT from with.sh. On the island page and the grid world, also without motion. Takes about 80 seconds.
import {launch} from "./browser.mjs";
const at = `http://127.0.0.1:${process.env.PORT}`, b = await launch();
let failed = 0;
const pages = {
  island: ["/island/gate", () => ({all: park.data.speechIn("gate/1").length, shown: park.drawn.bubbles.length})],
  grid: ["/grid.html", () => ({all: grid.zones.reduce((sum, {speech}) => sum + speech.length, 0), shown: 0})],
};
const until = async (g, look, want) => { const from = Date.now(); while (Date.now() - from < 75000) { const {all, shown} = await g.evaluate(look); if (want(all, shown)) return (Date.now() - from) / 1000; await g.waitForTimeout(100); } return Infinity; };
await Promise.all(Object.entries(pages).flatMap(([name, [path, look]]) => ["no-preference", "reduce"].flatMap((reducedMotion) => ["taken", "offline"].map(async (what) => {
  const g = await (await b.newContext({viewport: {width: 1280, height: 800}, reducedMotion})).newPage();
  g.on("pageerror", (e) => { failed++; console.log("NOT OK", name, e.message); });
  await g.goto(at + path);
  await g.waitForFunction("window.park?.data.overview || window.grid?.feed.overview");
  await until(g, look, (all, shown) => all > 0 && (name === "grid" || shown > 0));
  if (what === "taken") await g.route(/\/api\/islands\/\w+\/\d/, async (route) => { const answer = await route.fetch(); await route.fulfill({json: {...await answer.json(), speech: []}}); });
  else await g.route("**/api/**", (route) => route.abort());
  const took = await until(g, look, (all, shown) => !all && !shown), ok = took <= (what === "taken" ? 6.5 : 61);
  if (!ok) failed++;
  console.log(ok ? "ok" : "NOT OK", name, reducedMotion === "reduce" ? "without motion" : "", what, `gone after ${took.toFixed(1)} s`);
}))));
await b.close();
process.exit(failed ? 1 : 0);
