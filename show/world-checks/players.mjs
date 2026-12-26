// Who sits at the tables of the match islands: HOUSE=45 ./with.sh 60 day 90 node players.mjs <name>, with PORT from with.sh. The players of the park sit there while a match is on, and leave when it is over. Screenshots in shots/.
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "players", b = await launch(), phone = {viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true};
let failed = 0;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };
const look = () => ({
  seated: park.drawn.spots.filter(({plays}) => plays).length, tags: [...new Set(park.drawn.tags.filter(({plays}) => plays).map(({name}) => name))].sort().join(" "),
  twice: park.drawn.spots.length - new Set(park.drawn.spots.map(({id}) => id)).size, signs: [...document.querySelectorAll(".marks > .match")].map((one) => one.innerText).join(" "),
});
await Promise.all([["reversi", 2], ["hearts", 4]].flatMap(([island, many]) => Object.entries({wide: {viewport: {width: 1440, height: 900}}, phone}).map(async ([size, options]) => {
  const g = await (await b.newContext(options)).newPage();
  g.on("pageerror", (e) => say(false, island, size, e.message));
  await g.addInitScript(() => localStorage.setItem("octopark-met", "yes"));
  await g.goto(`http://127.0.0.1:${process.env.PORT}/?island=${island}&zone=1`);
  await g.waitForFunction("window.park?.drawn.residents > 0 && !park.sprites.working && !park.art.loading", null, {timeout: 25000}); await g.waitForTimeout(1500);
  const cell = await g.evaluate((island) => park.data.overview.islands.find(({id}) => id === island).zones[0].tables[0].cell, island);
  const [all, tables] = [await g.evaluate(look), await g.evaluate((island) => park.data.overview.islands.find(({id}) => id === island).zones[0].tables.length, island)];
  if (size === "wide") say(all.seated === many * tables, island, size, `${all.seated} sit at ${tables} tables`);
  await g.screenshot({path: `shots/${name}-${island}-${size}.png`});
  await g.evaluate(([island, cell]) => park.go({island, zone: 1, cell}), [island, cell]); await g.waitForTimeout(2000);
  const on = await g.evaluate(look);
  say(on.seated >= many && !on.twice && on.signs.includes("比賽中") && on.tags.includes("樂園選手") && on.tags.includes("浪花流"), island, size, "a match is on:", JSON.stringify(on));
  await g.screenshot({path: `shots/${name}-${island}-${size}-cell.png`});
  const left = await g.waitForFunction(() => !park.drawn.spots.some(({plays}) => plays), null, {timeout: 60000}).then(() => true, () => false);
  // The signs follow once the residents of the zone have come as well.
  await g.waitForFunction(() => document.querySelector(".marks > .match.soon"), null, {timeout: 5000}).catch(() => null);
  const after = await g.evaluate(look);
  say(left && after.signs.includes("下一場快開始") && !after.signs.includes("比賽中"), island, size, "the match is over:", JSON.stringify(after));
  await g.screenshot({path: `shots/${name}-${island}-${size}-after.png`});
})));
await b.close();
process.exit(failed ? 1 : 0);
