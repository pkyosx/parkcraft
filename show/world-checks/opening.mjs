// How long it takes until the grid world shows islands: node opening.mjs <address> [times] [most milliseconds]. A fresh browser every time; Safari's engine is the one that measured the page late.
import {launch} from "./browser.mjs";
// PLAYWRIGHT=<index.mjs of a playwright-core> where the installed WebKit belongs to another version.
const {webkit} = await import(process.env.PLAYWRIGHT ?? "playwright-core");
const [address, times = "5", most = "1000"] = process.argv.slice(2);
let failed = 0;
for (const [engine, start] of Object.entries({webkit: () => webkit.launch(), chromium: () => launch()})) for (const [width, height] of [[390, 664], [360, 640], [1280, 800]]) {
  const took = [];
  for (let n = 0; n < +times; n++) {
    const b = await start();
    const g = await (await b.newContext(width < 800 ? {viewport: {width, height}, deviceScaleFactor: 2, hasTouch: true, isMobile: true} : {viewport: {width, height}})).newPage();
    await g.addInitScript(() => { const look = () => { if (window.grid?.camera && window.grid.zones.length && window.grid.frames) window.shown = performance.now(); else requestAnimationFrame(look); }; look(); });
    await g.goto(address);
    took.push(Math.round(await (await g.waitForFunction("window.shown", null, {timeout: 20000})).jsonValue()));
    if (n === 0) await g.screenshot({path: `shots/opening-${engine}-${width}.png`});
    await b.close();
  }
  const ok = Math.max(...took) <= +most;
  if (!ok) failed++;
  console.log(ok ? "ok" : "NOT OK", engine, width, took.join(" "), "ms");
}
process.exit(failed ? 1 : 0);
