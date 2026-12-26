// Which functions the time goes to while the map is drawn. ./with.sh 1200 night 70 node profile.mjs <island> [wide|phone]
import {build} from "esbuild";
import {chromium} from "playwright-core";
import {readdirSync} from "node:fs";
import {homedir} from "node:os";
import {join} from "node:path";
const [island = "gate", kind = "wide"] = process.argv.slice(2);
const cache = join(homedir(), "Library/Caches/ms-playwright/chromium-1260");
const deep = (dir) => readdirSync(dir, {withFileTypes: true}).flatMap((item) => item.isDirectory() ? deep(join(dir, item.name)) : [join(dir, item.name)]);
const executablePath = deep(cache).find((path) => /\/MacOS\/(Chromium|Google Chrome for Testing)$/.test(path));
const {outputFiles} = await build({entryPoints: ["../src/world/main.tsx"], bundle: true, write: false, format: "iife", target: "es2022", define: {"process.env.NODE_ENV": '"production"'}});
const b = await chromium.launch({executablePath, args: ["--headless=new", "--use-angle=metal", "--enable-gpu", "--ignore-gpu-blocklist"], ignoreDefaultArgs: ["--headless"]});
try {
  const c = await b.newContext(kind === "phone" ? {viewport: {width: 390, height: 760}, deviceScaleFactor: 3, isMobile: true, hasTouch: true} : {viewport: {width: 1280, height: 800}, deviceScaleFactor: 2});
  const g = await c.newPage();
  await g.route("**/world.js*", (route) => route.fulfill({contentType: "text/javascript", body: outputFiles[0].text}));
  await g.goto(`http://127.0.0.1:${process.env.PORT}/`);
  await g.waitForFunction("window.park?.frames > 0 && !park.art.loading");
  const cdp = await c.newCDPSession(g);
  await cdp.send("Profiler.enable");
  await cdp.send("Profiler.setSamplingInterval", {interval: 500});
  const cell = await g.evaluate((island) => { const cells = park.data.islands.find(({id}) => id === island).cells; return (cells.find(({id}) => id === "plaza") ?? cells[4]).id; }, island);
  for (const [level, focus] of [["park", {}], ["island", {island, zone: 1}], ["cell", {island, zone: 1, cell}]]) {
    await g.evaluate((focus) => park.go(focus), focus);
    await g.waitForFunction((level) => park.level === level && !park.flying && !park.sprites.working && (level === "park" || park.drawn.residents > 0), level, {timeout: 15000});
    await g.waitForTimeout(500);
    const before = await g.evaluate("({spent: park.spent, frames: park.frames})");
    await cdp.send("Profiler.start");
    await g.waitForTimeout(3000);
    const {profile} = await cdp.send("Profiler.stop");
    const after = await g.evaluate("({spent: park.spent, frames: park.frames})");
    const frames = after.frames - before.frames, byId = new Map(profile.nodes.map((node) => [node.id, node]));
    const self = new Map();
    profile.samples.forEach((id, n) => { const {functionName} = byId.get(id).callFrame; self.set(functionName || "(anonymous)", (self.get(functionName || "(anonymous)") ?? 0) + profile.timeDeltas[n] / 1000); });
    console.log(`${level}: ${Math.round(frames / 3)} frames a second, ${((after.spent - before.spent) / frames).toFixed(2)} ms of drawing each`);
    console.log([...self].filter(([name]) => name !== "(idle)").sort((a, b) => b[1] - a[1]).slice(0, 14).map(([name, ms]) => `  ${(ms / frames).toFixed(3)} ms ${name}`).join("\n"));
  }
} finally { await b.close(); }
