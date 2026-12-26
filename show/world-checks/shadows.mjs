// The shadows on the cloud: node shadows.mjs <name> [night-wide|dusk-wide|night-phone|dusk-calm ...]. Three animals at once, at dusk and at night, wide and on a phone. Without a group it looks at all of them. A picture every second in shots/.
import {spawn} from "node:child_process";
import {mkdirSync} from "node:fs";
import {createServer} from "node:net";
import {fileURLToPath} from "node:url";
import {launch} from "./browser.mjs";

const [name = "shadows", ...groups] = process.argv.slice(2), shots = fileURLToPath(new URL("shots/", import.meta.url));
const phone = {viewport: {width: 390, height: 844}, deviceScaleFactor: 2, hasTouch: true, isMobile: true}, wide = {viewport: {width: 1280, height: 720}};
const RUNS = [["night", "wide", wide, 0], ["dusk", "wide", wide, 1], ["night", "phone", phone, 2], ["dusk", "calm", {...phone, reducedMotion: "reduce"}, 3]];
const wanted = RUNS.filter(([sky, size]) => !groups.length || groups.includes(`${sky}-${size}`));
if (wanted.length < groups.length) { console.log("NOT OK no such group:", ...groups); process.exit(1); }
mkdirSync(shots, {recursive: true});
let failed = 0, browser;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };
const free = () => new Promise((done) => { const one = createServer().listen(0, "127.0.0.1", () => { const {port} = one.address(); one.close(() => done(port)); }); });
const parks = [];
const end = async () => { for (const park of parks) park.kill(); await Promise.race([browser?.close(), new Promise((done) => setTimeout(done, 3000))]).catch(() => {}); };
for (const signal of ["SIGINT", "SIGTERM"]) process.on(signal, () => void end().then(() => process.exit(1)));
setTimeout(() => { console.log("NOT OK took too long"); void end().then(() => process.exit(1)); }, 70000).unref();

/** Draws one moment without a cloud, with an empty one and as it is. Tells in CSS pixels what of the cloud, the light and the animal can be seen, and whether a caption lies over the lamp or the cloud. */
const picture = () => {
  // All three are of the same instant, so that nothing else has moved.
  const today = Date.now, date = Date.now(), at = performance.now();
  Date.now = () => date; performance.now = () => at;
  const {feed, camera, view} = park, canvas = document.querySelector("canvas"), c = canvas.getContext("2d"), {width, height} = canvas, ratio = width / view.w;
  const cloud = {...feed.clouds.at(feed.now()), raised: []}, kept = [...park.kept], speech = feed.speechIn;
  const drawn = (shown) => { feed.clouds.at = () => shown; park.dirty = true; park.frame(); return c.getImageData(0, 0, width, height).data; };
  feed.speechIn = () => [];
  const none = drawn(null), empty = drawn({...cloud, shadow: null}), full = drawn(cloud), captions = park.drawn.bubbles.filter(({by}) => !by);
  delete feed.clouds.at; delete performance.now; Date.now = today;
  feed.speechIn = speech;
  park.kept.clear(); for (const [id, at] of kept) park.kept.set(id, at);
  park.dirty = true;
  const apart = (a, i, b, j) => Math.abs(a[i] - b[j]) + Math.abs(a[i + 1] - b[j + 1]) + Math.abs(a[i + 2] - b[j + 2]), INK = [42, 33, 72];
  const area = () => ({n: 0, left: Infinity, up: Infinity, right: 0, down: 0}), [sky, under, light, animal] = [area(), area(), area(), area()];
  const add = (to, x, y) => { to.n++; to.left = Math.min(to.left, x); to.right = Math.max(to.right, x); to.up = Math.min(to.up, y); to.down = Math.max(to.down, y); };
  const told = captions.map(({x, y, w, h}) => [x * ratio - 2, y * ratio - 2, (x + w) * ratio + 2, (y + h) * ratio + 2]);
  for (let y = 0; y < height; y++) for (let x = 0; x < width; x++) {
    const i = (y * width + x) * 4;
    if (told.some(([left, up, right, down]) => x >= left && x <= right && y >= up && y <= down)) { if (apart(none, i, empty, i) > 24) add(under, x, y); continue; }
    if (apart(none, i, empty, i) <= 24) { if (apart(empty, i, full, i) > 24) add(light, x, y); continue; }
    add(sky, x, y);
    if (apart(full, i, INK, 0) < 24 && apart(empty, i, full, i) > 60) add(animal, x, y);
  }
  const site = park.site("lighthouse"), cell = feed.islands.find(({id}) => id === "lighthouse").cells.find(({id}) => id === "top"), unit = site.s * 0.42;
  const lamp = [(site.x + (cell.col + 0.5 - site.cols / 2) * 425 * unit - camera.x) * camera.k + view.w / 2, (site.y + 70 * site.s + ((cell.row + 1 - site.rows) * 235 - 188) * unit - camera.y) * camera.k + view.h / 2].map((at) => at * ratio), round = 30 * unit * camera.k * ratio;
  const lit = told.some(([left, up, right, down]) => lamp[0] - round < right && left < lamp[0] + round && lamp[1] - round < down && up < lamp[1] + round);
  const size = (n) => Math.round(n / ratio ** 2);
  return {cloud: size(sky.n), light: size(light.n), animal: size(animal.n), wide: Math.max(0, Math.round((animal.right - animal.left) / ratio)), high: Math.max(0, Math.round((animal.down - animal.up) / ratio)), covered: [...lit ? ["lamp"] : [], ...size(under.n) > 20 ? ["cloud"] : []]};
};

async function look([sky, size, options, first]) {
  const port = await free(), at = `http://127.0.0.1:${port}`, called = `${sky} ${size}`;
  parks.push(spawn(process.execPath, [fileURLToPath(new URL("../sim/serve.mjs", import.meta.url)), String(port), "120", sky], {stdio: ["ignore", "ignore", "inherit"], env: {...process.env, SHADOWS: "1", FIRST_SHADOW: String(first)}}));
  for (let n = 0; n < 50 && !await fetch(`${at}/api/islands`).then(({ok}) => ok, () => false); n++) await new Promise((done) => setTimeout(done, 100));
  const g = await (await browser.newContext(options)).newPage();
  g.on("pageerror", (e) => say(false, called, e.message));
  g.setDefaultTimeout(30000);
  await g.goto(`${at}/island/lighthouse`);
  await g.waitForFunction("window.park?.camera && !park.flying && !park.sprites.working && !park.art.loading && park.drawn.spots.length > 0");
  await g.evaluate(() => park.go({island: "lighthouse", zone: 1, cell: "top"}));
  let raised = 0, shadow = "", caption = 0, mixed = 0, found = null;
  // It ends once boards and a full-grown shadow were seen. A page that opened too late for the first boards waits for the next.
  for (let n = 0; n < 45 && !(found && raised >= 2); n++) {
    const next = g.waitForTimeout(1000);
    const seen = await g.evaluate(() => { const now = park.feed.now(), cloud = park.feed.clouds.at(now); return {raised: cloud?.raised.length ?? 0, shadow: cloud?.shadow?.id ?? "", grown: cloud?.shadow ? now - Date.parse(cloud.shadow.since) > 4000 : false, captions: park.drawn.bubbles.filter(({by}) => !by).length}; });
    raised = Math.max(raised, seen.raised);
    if (seen.shadow) { shadow = seen.shadow; caption = Math.max(caption, seen.captions); }
    if (seen.shadow && !caption && seen.raised) mixed++;
    await g.screenshot({path: `${shots}${name}-${sky}-${size}-${String(n).padStart(2, "0")}.png`});
    if (seen.grown && !found) found = await g.evaluate(picture);
    await next;
  }
  say(raised >= 2 && shadow && caption === 1 && mixed < 2, called, `${raised} boards, shadow ${shadow}, ${caption} caption`);
  say(found && found.cloud > 6000 && found.light > 300 && found.animal > 1400 && found.wide >= 75 && found.high >= 60, called, "seen in the picture:", JSON.stringify(found));
  say(found && !found.covered.length, called, "the caption covers neither the lamp nor the cloud");
}

try { browser = await launch(); await Promise.all(wanted.map((run) => look(run).catch((e) => say(false, run[0], run[1], e.message)))); } catch (e) { say(false, e.message); }
await end();
process.exit(failed ? 1 : 0);
