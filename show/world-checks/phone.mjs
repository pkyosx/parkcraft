// Every open island as a phone shows it on the way in: node phone.mjs <name> [island...]
import assert from "node:assert/strict";
import {launch} from "./browser.mjs";
const [name, ...only] = process.argv.slice(2);
const b = await launch();
for (const [width, height] of [[390, 664], [360, 640]]) {
  const g = await (await b.newContext({viewport: {width, height}, deviceScaleFactor: 2, hasTouch: true, isMobile: true})).newPage();
  g.on("pageerror", (e) => console.log("error", e.message));
  await g.goto(`http://127.0.0.1:${process.env.PORT}/`);
  await g.waitForFunction("window.park?.camera && !park.art.loading");
  const open = await g.evaluate(() => park.data.overview.islands.filter(({closed}) => !closed).map(({id}) => id));
  for (const island of only.length ? only : open) {
    if (!open.includes(island)) throw new Error(`${island} is closed: set OPEN=${island}`);
    await g.evaluate((island) => { park.go({island}); park.flying = null; park.camera = park.goal(park.focus); }, island);
    await g.waitForFunction("park.level === 'island' && park.drawn.residents > 0 && !park.sprites.working && !park.art.loading", null, {timeout: 45000});
    await g.waitForTimeout(1200);
    const [before, after] = await g.evaluate(() => { const {y} = park.camera; park.pan(0, 0); return [y, park.camera.y]; });
    assert.ok(Math.abs(after - before) < 0.01, `${island} jumps from ${before} to ${after} at the first touch`);
    await g.screenshot({path: `shots/${name}-${island}-${width}.png`});
  }
  await g.close();
}
await b.close();
