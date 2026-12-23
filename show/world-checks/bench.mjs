// Frames per second, time to draw, first download and wait. One browser, one page at a time, so pages do not slow each other down.
import {spawn} from "node:child_process";
import {readdirSync, writeFileSync} from "node:fs";
import {homedir} from "node:os";
import {join} from "node:path";
import {chromium} from "playwright-core";
const [out = "bench.json", counts = "50,100,300,1200"] = process.argv.slice(2);
const cache = join(homedir(), "Library/Caches/ms-playwright/chromium-1260");
const deep = (dir) => readdirSync(dir, {withFileTypes: true}).flatMap((item) => item.isDirectory() ? deep(join(dir, item.name)) : [join(dir, item.name)]);
const executablePath = deep(cache).find((path) => /\/MacOS\/(Chromium|Google Chrome for Testing)$/.test(path));
const b = await chromium.launch({executablePath, args: ["--headless=new", "--use-angle=metal", "--enable-gpu", "--ignore-gpu-blocklist"], ignoreDefaultArgs: ["--headless"]});
const rows = [];
const servers = counts.split(",").map((count, n) => ({count, port: 18791 + n, child: spawn("node", ["../sim/serve.mjs", String(18791 + n), count, process.env.SKY ?? "night"])}));
try {
  await new Promise((done) => setTimeout(done, 800));
  for (const {count, port} of servers) for (const [kind, options] of [["desktop", {viewport: {width: 1280, height: 800}, deviceScaleFactor: 2}], ["phone", {viewport: {width: 390, height: 760}, deviceScaleFactor: 3, isMobile: true, hasTouch: true}]]) {
    const c = await b.newContext(options);
    const g = await c.newPage();
    let bytes = 0;
    const cdp = await c.newCDPSession(g);
    await cdp.send("Network.enable");
    cdp.on("Network.loadingFinished", ({encodedDataLength}) => { bytes += encodedDataLength; });
    const from = Date.now();
    await g.goto(`http://127.0.0.1:${port}/`);
    await g.waitForFunction("window.park?.frames > 0");
    const wait = Date.now() - from;
    await g.waitForTimeout(300);
    const row = {count: +count, kind, wait, kb: Math.round(bytes / 1024)};
    for (const [level, focus] of [["park", {}], ["island", {island: "gate", zone: 1}], ["cell", {island: "gate", zone: 1, cell: "plaza"}]]) {
      await g.evaluate((focus) => park.go(focus), focus);
      await g.waitForFunction((level) => park.level === level && !park.flying && !park.sprites.working && (level === "park" || park.drawn.residents > 0), level);
      await g.waitForTimeout(250);
      row[level] = await g.evaluate(() => new Promise((done) => {
        const gaps = []; const spent = park.spent, frames = park.frames; let last = 0; const start = performance.now();
        const tick = (now) => { if (last) gaps.push(now - last); last = now; if (now - start < 2000) requestAnimationFrame(tick); else { gaps.sort((a, b) => a - b); done({fps: Math.round(1000 * gaps.length / gaps.reduce((a, b) => a + b, 0)), slow: Math.round(gaps[Math.floor(gaps.length * .95)]), draw: +((park.spent - spent) / (park.frames - frames)).toFixed(1)}); } };
        requestAnimationFrame(tick);
      }));
    }
    rows.push(row);
    console.log(JSON.stringify(row));
    await c.close();
  }
} finally { await b.close(); servers.forEach(({child}) => child.kill()); }
writeFileSync(out, JSON.stringify(rows, null, 1));
