// People who fish, in a row of pictures: FISH=<island>/<cell>,... node fish.mjs <name> <seconds between, or "catch"> <pictures> [phone|calm]
import {launch} from "./browser.mjs";
const [name, gap, count, kind] = process.argv.slice(2);
const b = await launch();
await Promise.all(process.env.FISH.split(",").map(async (place) => {
  const g = await (await b.newContext(kind === "phone" ? {viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true} : {viewport: {width: 1280, height: 720}, reducedMotion: kind === "calm" ? "reduce" : "no-preference"})).newPage();
  g.on("pageerror", (e) => console.log("error", e.message));
  await g.goto(`http://127.0.0.1:${process.env.PORT}/island/${place}`);
  await g.waitForFunction("window.park?.camera && !park.flying && !park.art.loading && park.drawn.residents > 0", null, {timeout: 30000});
  if (gap === "catch") {
    for (let n = 0; n < Number(count); n++) {
      await g.waitForFunction("park.drawn.spots.some(({acts}) => acts)", null, {timeout: 40000});
      await g.waitForTimeout(1600);
      await g.screenshot({path: `shots/${name}-${place.replace("/", "-")}-${n}.png`});
      if (n < Number(count) - 1) await g.waitForFunction("!park.drawn.spots.some(({acts}) => acts)", null, {timeout: 20000});
    }
    return;
  }
  // Starts with the line in the water, right after a catch was put away.
  await g.waitForFunction("park.drawn.spots.some(({acts}) => acts)", null, {timeout: 40000});
  await g.waitForFunction("!park.drawn.spots.some(({acts}) => acts)", null, {timeout: 20000});
  for (let n = 0; n < Number(count); n++) {
    await g.waitForTimeout(Number(gap) * 1000);
    await g.screenshot({path: `shots/${name}-${place.replace("/", "-")}-${n}.png`});
  }
  const cost = await g.evaluate(async () => { const [f, s] = [park.frames, park.spent]; await new Promise((done) => setTimeout(done, 3000)); return (park.spent - s) / Math.max(1, park.frames - f); });
  console.log(place, `${cost.toFixed(1)} ms a picture`);
}));
await b.close();
