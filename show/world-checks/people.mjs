// What people cost: ./with.sh <residents> <sky> 100 node people.mjs <name>, once more with WEB=<older web folder> to compare. Desktop and phone; pictures go to shots/.
import {launch} from "./browser.mjs";
const [name, island = "gate"] = process.argv.slice(2);
const b = await launch(["--js-flags=--expose-gc"]);
for (const [kind, viewport, deviceScaleFactor] of [["wide", {width: 1280, height: 800}, 1], ["phone", {width: 390, height: 760}, 2]]) {
  const g = await (await b.newContext({viewport, deviceScaleFactor})).newPage();
  let bytes = 0;
  const cdp = await g.context().newCDPSession(g);
  await cdp.send("Network.enable"); cdp.on("Network.loadingFinished", ({encodedDataLength}) => { bytes += encodedDataLength; });
  g.on("pageerror", (e) => { console.log("error", e.message); process.exitCode = 1; });
  await g.addInitScript(() => { window.long = []; new PerformanceObserver((list) => window.long.push(...list.getEntries().map((one) => one.duration))).observe({entryTypes: ["longtask"]}); });
  const start = Date.now();
  await g.goto(`http://127.0.0.1:${process.env.PORT}/island/${island}`);
  await g.waitForFunction("window.park?.drawn?.residents > 0 && !park.flying && !park.art.loading && !park.sprites.working", null, {timeout: 45000, polling: 50});
  const settled = Date.now() - start, first = bytes;
  const cost = async (level) => {
    await g.waitForFunction("!park.flying && !park.art.loading && !park.sprites.working", null, {timeout: 30000});
    await g.waitForTimeout(level === "island" ? 6000 : 3000);
    await g.screenshot({path: `shots/${name}-${kind}-${level}.png`});
    const found = await g.evaluate(async () => {
      const c = document.querySelector("canvas").getContext("2d"), times = [];
      for (let n = 0; n < 40; n++) { const start = performance.now(); park.frame(); c.getImageData(0, 0, 1, 1); times.push(performance.now() - start); if (n % 10 === 9) await new Promise((done) => setTimeout(done)); }
      const size = (list) => list.reduce((sum, one) => sum + (one ? one.width * one.height * 4 : 0), 0);
      const people = park.sprites.people;
      gc();
      return {drawn: park.drawn.spots.length, of: park.drawn.residents, frame_ms: +times.sort((a, b) => a - b)[20].toFixed(1), people_MB: +((people?.bytes ?? 0) / 1e6).toFixed(1), pictures: people?.size ?? 0, others_MB: +(size([...park.sprites.made.values()]) / 1e6).toFixed(1), script_MB: +(performance.memory.usedJSHeapSize / 1e6).toFixed(1), long_tasks: window.long.length, longest_ms: Math.round(Math.max(0, ...window.long))};
    });
    console.log(name, kind, level, JSON.stringify(found));
  };
  console.log(name, kind, `settled ${settled} ms, ${Math.round(first / 1000)} KB`);
  await cost("island");
  await g.evaluate((island) => park.go({island, zone: 1, cell: "plaza"}), island);
  await cost("cell");
  await g.context().close();
}
await b.close();
