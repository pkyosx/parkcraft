// The hot spring with all of its baths full, by day, dusk and night: node baths.mjs <name> [day] [dusk] [night]. Starts stand-in parks of its own and ends them. Pictures in shots/, wide, on a phone and (by day) without motion.
import {spawn} from "node:child_process";
import {mkdirSync} from "node:fs";
import {createServer} from "node:net";
import {fileURLToPath} from "node:url";
import {launch} from "./browser.mjs";

const [name = "baths", ...skies] = process.argv.slice(2), shots = fileURLToPath(new URL("shots/", import.meta.url));
const phone = {viewport: {width: 390, height: 844}, deviceScaleFactor: 2, hasTouch: true, isMobile: true};
const SIZES = {wide: {viewport: {width: 1280, height: 720}}, phone}, BATHS = [["bigpool", "soak", 5, 8], ["footbath", "footbath", 3, 5], ["sandbath", "sand", 3, 5]];
mkdirSync(shots, {recursive: true});
let failed = 0;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };
const free = () => new Promise((done) => { const one = createServer().listen(0, "127.0.0.1", () => { const {port} = one.address(); one.close(() => done(port)); }); });
const parks = [];
let browser;
const end = async () => { for (const park of parks) park.kill(); await Promise.race([browser?.close(), new Promise((done) => setTimeout(done, 3000))]).catch(() => {}); };
for (const signal of ["SIGINT", "SIGTERM"]) process.on(signal, () => void end().then(() => process.exit(1)));
setTimeout(() => { console.log("NOT OK took too long"); void end().then(() => process.exit(1)); }, 85000).unref();

async function open(sky) {
  const port = await free(), at = `http://127.0.0.1:${port}`;
  parks.push(spawn(process.execPath, [fileURLToPath(new URL("../sim/serve.mjs", import.meta.url)), String(port), "180", sky], {stdio: ["ignore", "ignore", "inherit"], env: {...process.env, OPEN: "onsen", BATHS: "1"}}));
  for (let n = 0; n < 50; n++) { if (await fetch(`${at}/api/islands`).then(({ok}) => ok, () => false)) return at; await new Promise((done) => setTimeout(done, 100)); }
  throw new Error(`the park of the ${sky} does not answer`);
}

async function look(at, sky, size, options) {
  const context = await browser.newContext(options), g = await context.newPage(), called = `${sky} ${size}`;
  g.setDefaultTimeout(15000);
  g.on("pageerror", (e) => say(false, called, e.message));
  g.on("console", (one) => { if (one.type() === "error" && !/Failed to load resource/.test(one.text())) say(false, called, one.text()); });
  g.on("response", (r) => { if (r.status() >= 400 && r.url().includes("/art/")) say(false, called, r.status(), r.url()); });
  const settled = () => g.waitForFunction("window.park?.camera && !park.flying && !park.sprites.working && !park.art.loading && park.drawn.spots.length > 0");
  await g.goto(`${at}/island/onsen`);
  await settled(); await g.waitForTimeout(800);
  await g.screenshot({path: `${shots}${name}-${sky}-${size}-island.png`});
  for (const [cell, doing, places, guests] of BATHS) {
    await g.evaluate((cell) => park.go({island: "onsen", zone: 1, cell}), cell);
    await g.waitForTimeout(300); await settled(); await g.waitForTimeout(1500);
    const {seats, seen, there, named, said} = await g.evaluate((cell) => {
      const ids = [...park.data.people.get("onsen/1").values()].filter(({track}) => track.at(-1).cell === cell && track.length === 1).map(({id}) => id);
      const held = [...park.places.held].filter(([key]) => key.endsWith(`|${cell}`) && ids.includes(key.split("|")[0])).map(([, {seat}]) => seat);
      return {seats: held.map(({kind, x, y}) => `${kind} ${x} ${y}`), there: ids.length, seen: park.drawn.spots.filter(({id}) => ids.includes(id)).length, named: park.drawn.tags.filter(({id}) => ids.includes(id)).length, said: park.drawn.bubbles.filter(({by}) => !by).length};
    }, cell);
    const inside = seats.filter((seat) => seat.startsWith(`${doing} `)).length;
    say(there >= guests && inside === places && new Set(seats).size === seats.length && seen === there, called, cell, `${inside} of ${places} places taken, ${seen} of ${there} seen, ${named} names, ${said} captions`);
    await g.screenshot({path: `${shots}${name}-${sky}-${size}-${cell}.png`});
  }
  await context.close();
}

try {
  browser = await launch();
  for (const sky of skies.length ? skies : ["day", "dusk", "night"]) {
    const at = await open(sky), sizes = {...SIZES, ...sky === "day" && {calm: {...phone, reducedMotion: "reduce"}}};
    await Promise.all(Object.entries(sizes).map(([size, options]) => look(at, sky, size, options).catch((e) => say(false, sky, size, e.message))));
    parks.pop().kill();
  }
} catch (e) { say(false, e.message); }
await end();
process.exit(failed ? 1 : 0);
