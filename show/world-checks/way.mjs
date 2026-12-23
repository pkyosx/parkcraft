// The way from the park to an island, in still pictures: node way.mjs <name> <wide|phone> <island>
import {launch} from "./browser.mjs";
const [name, kind, island] = process.argv.slice(2);
const b = await launch();
const g = await (await b.newContext(kind === "phone" ? {viewport: {width: 390, height: 760}, deviceScaleFactor: 2} : {viewport: {width: 1280, height: 720}})).newPage();
g.on("pageerror", (e) => console.log("error", e.message));
await g.goto(`http://127.0.0.1:${process.env.PORT}/`);
await g.waitForFunction("window.park?.camera && park.frames > 5 && !park.art.loading");
await g.waitForTimeout(1500);
if (await g.evaluate((island) => park.data.overview.islands.find(({id}) => id === island)?.closed, island)) throw new Error(`${island} is closed: set OPEN=${island}`);
await g.screenshot({path: `shots/${name}-${kind}-0.png`});
// The zone is read first, so that the way there shows what a visitor sees.
await g.evaluate((island) => { park.go({island}); park.flying = null; park.camera = park.goal(park.focus); }, island);
await g.waitForFunction("park.drawn.residents > 0 && !park.sprites.working && !park.art.loading", null, {timeout: 45000}).catch(async (error) => { console.log("stuck", await g.evaluate("JSON.stringify({level: park.level, focus: park.focus, residents: park.drawn.residents, waiting: park.drawn.waiting, sprites: park.sprites.working, loading: park.art.loading, frames: park.frames, problem: park.data.problem})")); throw error; });
const steps = await g.evaluate(() => { const to = park.camera, from = {x: park.park.w / 2, y: park.park.h / 2, k: park.steps.park}; return {from, to}; });
for (const [n, p] of [0.3, 0.45, 0.55, 0.7, 1].entries()) {
  await g.evaluate(({from, to, p}) => { const k = from.k * (to.k / from.k) ** p, q = p === 1 ? 1 : (1 / from.k - 1 / k) / (1 / from.k - 1 / to.k); park.camera = {k, x: from.x + (to.x - from.x) * q, y: from.y + (to.y - from.y) * q}; }, {...steps, p});
  await g.waitForTimeout(400);
  await g.screenshot({path: `shots/${name}-${kind}-${n + 1}.png`});
}
if (kind === "phone") { await g.click(".minimap .fold"); await g.waitForTimeout(600); await g.screenshot({path: `shots/${name}-${kind}-map.png`}); }
await b.close();
