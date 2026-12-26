// Memory of a page that stays open: ./with.sh 300 day 2000 node memory.mjs <minutes> [island]. Every few minutes it also visits another island, as people do.
import {launch} from "./browser.mjs";
const [minutes = "30", island = "gate"] = process.argv.slice(2);
const b = await launch(["--js-flags=--expose-gc"]);
const c = await b.newContext({viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true});
const g = await c.newPage(), cdp = await c.newCDPSession(g);
g.on("pageerror", (e) => { console.log("error", e.message); process.exitCode = 1; });
await g.goto(`http://127.0.0.1:${process.env.PORT}/island/${island}`);
await g.waitForFunction("window.park?.drawn.residents > 0 && !park.art.loading", null, {timeout: 60000});
await cdp.send("Performance.enable");
const others = ["reversi", "hearts", "lighthouse"];
for (let n = 0; n <= +minutes; n++) {
  if (n % 5 === 0) {
    await g.evaluate(() => gc());
    const {metrics} = await cdp.send("Performance.getMetrics"), of = (name) => metrics.find((one) => one.name === name).value;
    // Pictures that were drawn for the screen are kept outside the script's own memory.
    const pictures = await g.evaluate(() => [...park.art.pictures.values()].flatMap(({made}) => [...made.values()]).reduce((sum, {width, height}) => sum + width * height * 4, 0));
    console.log(`${n} min: script ${(of("JSHeapUsedSize") / 1e6).toFixed(1)} MB, pictures ${(pictures / 1e6).toFixed(0)} MB, elements ${of("Nodes")}`);
  }
  if (n === +minutes) break;
  if (n % 5 === 2) await g.evaluate((id) => park.go({island: id}), others[Math.floor(n / 5) % others.length]);
  if (n % 5 === 3) await g.evaluate((id) => park.go({island: id}), island);
  await g.waitForTimeout(60000);
}
await b.close();
