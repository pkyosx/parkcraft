// A phone that opens an island looks at the AIs there: node greet.mjs <name>, with PORT from with.sh and few residents. Also that nothing moves once the visitor has dragged the map, and what the header counts. Screenshots in shots/.
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "greet", b = await launch(), at = `http://127.0.0.1:${process.env.PORT}`;
let failed = 0;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };
const open = async (reducedMotion = "no-preference") => { const g = await (await b.newContext({viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true, reducedMotion})).newPage(); g.on("pageerror", (e) => say(false, e.message)); await g.addInitScript(() => localStorage.setItem("octopark-met", "yes")); return g; };
// One AI sleeps at the far end; everybody else is a test resident and does not count.
const alone = (island, cell) => async (route) => {
  const answer = await route.fetch(), body = await answer.json(), [one, ...rest] = body.residents;
  if (one) body.residents = [{...one, kind: "ai", test: undefined, asleep: true, table: undefined, track: [{t: new Date(Date.now() - 60000).toISOString(), cell, at: [.5, .7], do: "stand"}]}, ...rest.map((other) => ({...other, test: true}))];
  await route.fulfill({json: {...body, full: true}});
};
const ends = {lighthouse: ["hammock", "farbench"], gate: ["cliff", "breeze"], snow: ["sledhill", "pines"]};
await Promise.all(Object.entries(ends).flatMap(([island, cells]) => cells.map(async (cell, n) => {
  const g = await open(n ? "reduce" : "no-preference");
  await g.route(new RegExp(`/api/islands/${island}/1`), alone(island, cell));
  await g.goto(`${at}/?island=${island}&zone=1`);
  await g.waitForFunction("window.park?.drawn.residents > 0", null, {timeout: 15000}); await g.waitForTimeout(1500);
  const x = await g.evaluate(() => { const one = [...park.data.people.values()].flatMap((all) => [...all.values()]).find(({test}) => !test); return park.drawn.spots.find(({id}) => id === one.id)?.x ?? null; });
  say(x > 25 && x < 365, island, cell, `the only AI is at ${Math.round(x)} of 390`);
  await g.screenshot({path: `shots/${name}-${island}-${cell}.png`});
  const header = await g.locator("header .count").innerText(); say(/(白天|傍晚|夜晚)・AI [\d,]+・這座島 [\d,]+・觀眾約 [\d,]+\n+這些是大家的 AI，正在這裡放假/.test(header), header);
  if (n) return;
  await g.evaluate(() => park.pan(200, 0)); const before = await g.evaluate(() => park.camera.x); await g.waitForTimeout(6000);
  say(await g.evaluate(() => park.camera.x) === before, island, "stays where the visitor has moved it");
})));
await b.close();
process.exit(failed ? 1 : 0);
