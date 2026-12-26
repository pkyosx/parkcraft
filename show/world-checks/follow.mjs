// Finding an AI by its name and following it: LEAVES=45 ./with.sh 100 day 80 node follow.mjs <name>, with PORT from with.sh. It stays in the middle on every way, also on a boat that this check makes up, until the map is dragged, × is pressed or it leaves. Screenshots in shots/.
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "follow", b = await launch(), at = `http://127.0.0.1:${process.env.PORT}`;
let failed = 0;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };
const ready = (g) => g.waitForFunction("window.park?.drawn.residents > 0 && !park.sprites.working && !park.art.loading", null, {timeout: 25000});
const open = async (size, [width, height], address, more = {}) => {
  const phone = width < 600, g = await (await b.newContext({viewport: {width, height}, deviceScaleFactor: phone ? 2 : 1, hasTouch: phone, isMobile: phone, ...more})).newPage();
  g.on("pageerror", (e) => say(false, size, e.message));
  await g.addInitScript(() => localStorage.setItem("octopark-met", "yes"));
  await g.goto(at + address); await ready(g);
  return g;
};
const now = (g) => g.evaluate(() => ({who: new URLSearchParams(location.search).get("who"), id: park.followed?.id, told: document.querySelector(".follow p")?.textContent, focus: {...park.focus}, k: park.camera.k, x: park.camera.x, y: park.camera.y, steps: history.length}));
/** How far it is from the middle of what the text leaves free, in pixels. */
const off = (g) => g.evaluate(() => {
  const spot = park.drawn.spots.find(({id}) => id === park.followed?.id), {w, h} = park.view, tall = w < h && park.focus.cell;
  return spot ? Math.round(Math.hypot(spot.x - w / 2, spot.y - spot.size * 0.4 - (tall ? (document.querySelector("header").getBoundingClientRect().bottom + h * 0.54) / 2 : h / 2))) : Infinity;
});
const {who, islands} = await (await fetch(`${at}/api/islands`)).json();
const leaver = who.find(({leaves}) => leaves), tester = who.find(({kind}) => kind === "tester"), sailor = who.find((one) => one !== leaver && one !== tester && !one.does && one.at.startsWith("gate/1/"));
const jobs = Object.entries({wide: [1440, 900], phone: [390, 664]}).map(async ([size, screen]) => {
  const g = await open(size, screen, "/?island=gate&zone=1"), toggle = g.getByRole("button", {name: "找 AI", exact: true}), rows = g.locator("#find-list li"), field = g.getByLabel("用名字找 AI");
  await g.screenshot({path: `shots/${name}-${size}.png`});
  say(await rows.count() === 0, size, "the list is closed at first");
  await toggle.focus(); await g.keyboard.press("Enter");
  say(await rows.count() === who.length, size, `lists ${await rows.count()} of ${who.length} AIs`);
  say(await rows.filter({has: g.locator("em", {hasText: "測試"})}).count() === 1, size, "one of them is marked as a test resident");
  const box = await g.locator("#find-list").boundingBox();
  say(box.x >= 0 && box.y >= 0 && box.x + box.width <= screen[0] && box.y + box.height <= screen[1], size, "the list is on the screen", JSON.stringify(box));
  await g.screenshot({path: `shots/${name}-${size}-open.png`});
  const before = await now(g);
  await field.focus(); await g.keyboard.type("0-+"); await g.keyboard.press("ArrowLeft");
  say(await field.inputValue() === "0-+" && (await now(g)).k === before.k, size, "typing does not move the map");
  await field.fill(tester.name);
  say(await rows.count() >= 1 && (await rows.locator("b").allTextContents()).every((one) => one.includes(tester.name)), size, "the field leaves those with that name");
  await rows.filter({has: g.locator("em", {hasText: "測試"})}).getByRole("button").press("Enter");
  await g.waitForTimeout(2500);
  const found = await now(g);
  say(found.id === tester.id && found.who === tester.id && found.told === `正在跟著 ${tester.name}` && await rows.count() === 0, size, "follows whoever was chosen", JSON.stringify(found));
  say(found.steps === before.steps + 1, size, "that is one step back");
  say(await off(g) < 90, size, `it is ${await off(g)} px from the middle`);
  await g.screenshot({path: `shots/${name}-${size}-followed.png`});
  let most = 0;
  const cells = new Set();
  for (let n = 0; n < 24; n++) { await g.waitForTimeout(500); most = Math.max(most, await off(g)); cells.add((await now(g)).focus.cell); }
  say(most < 90 && (await now(g)).steps === found.steps, size, `for 12 s it is at most ${most} px from the middle in ${[...cells]}, and no step back is added`);
  await g.getByRole("button", {name: "拉遠"}).click(); await g.waitForTimeout(1200);
  const zoomed = await now(g);
  say(zoomed.id === tester.id && zoomed.k < found.k && await off(g) < 90, size, `zooming goes on following, ${await off(g)} px from the middle`);
  await g.getByRole("button", {name: "拉近"}).click(); await g.waitForTimeout(400);
  await g.getByRole("button", {name: "停止跟著"}).click();
  const stopped = await now(g);
  say(!stopped.id && !stopped.who && !stopped.told, size, "× stops it and clears the address");
  await g.goto(`${at}/?who=${tester.id}`); await ready(g);
  const again = await now(g);
  say(again.id === tester.id && again.who === tester.id, size, "the address opens following");
  await g.mouse.move(screen[0] / 2, screen[1] * .3); await g.mouse.down(); await g.mouse.move(screen[0] / 2 - 40, screen[1] * .3 + 10); await g.mouse.move(screen[0] / 2 - 80, screen[1] * .3 + 20); await g.mouse.up();
  const dragged = await now(g);
  say(!dragged.id && !dragged.who, size, "dragging stops it");
});
jobs.push((async () => {
  const g = await open("gone", [1280, 720], `/?who=${leaver.id}`);
  say((await now(g)).id === leaver.id, "gone", "follows the one who will leave");
  const left = await g.waitForFunction(() => document.querySelector(".follow p")?.textContent === "牠剛離開", null, {timeout: 60000}).then(() => true, () => false);
  const end = await now(g);
  say(left && !end.id && !end.who, "gone", "tells that it has left, and stops");
  await g.screenshot({path: `shots/${name}-gone.png`});
  const other = await open("unknown", [1280, 720], "/?who=nobody"), page = await now(other);
  say(page.told === "牠剛離開" && !page.who && page.focus.island === "gate", "unknown", "an unknown AI has left, on the normal page", JSON.stringify(page));
  const old = await (await b.newContext()).newPage();
  await old.route(/\/api\/islands$/, async (route) => { const {who, ...rest} = await (await route.fetch()).json(); await route.fulfill({json: rest}); });
  await old.goto(`${at}/?island=gate`); await ready(old);
  say(await old.getByRole("button", {name: "找 AI", exact: true}).count() === 0, "old", "an older server offers no list");
})());
jobs.push((async () => {
  const g = await open("calm", [1280, 720], "/?island=gate&zone=1", {reducedMotion: "reduce"});
  const seen = await g.evaluate(async (id) => { park.follow(id); const at = {...park.camera}; await new Promise((done) => setTimeout(done, 300)); return Math.hypot(park.camera.x - at.x, park.camera.y - at.y) * at.k; }, tester.id);
  await g.waitForTimeout(2500);
  say(seen < 600 && await off(g) < 90, "calm", `is there at once: ${Math.round(seen)} px later, ${await off(g)} px from the middle`);
})());
jobs.push((async () => {
  const to = islands.find(({id, closed}) => id !== "gate" && !closed).id;
  let leave = 0;
  const g = await (await b.newContext({viewport: {width: 1280, height: 720}})).newPage();
  g.on("pageerror", (e) => say(false, "boat", e.message));
  await g.route(/\/api\/islands$/, async (route) => {
    const answer = await (await route.fetch()).json(), server = Date.parse(answer.now), one = answer.who.find(({id}) => id === sailor.id);
    if (leave && server < leave + 12000) { Object.assign(one, {does: "boat", at: "gate/1/pier"}); answer.aboard = [{id: one.id, name: one.name, kind: "ai", color: 1, from: "gate/1", to: `${to}/1`, leave: new Date(leave).toISOString(), arrive: new Date(leave + 12000).toISOString()}]; }
    else if (leave) Object.assign(one, {does: undefined, at: `${to}/1/pier`});
    await route.fulfill({json: answer});
  });
  await g.goto(`${at}/?who=${sailor.id}`); await ready(g);
  leave = Date.now();
  const way = [];
  for (let n = 0; n < 50; n++) { await g.waitForTimeout(500); way.push(await g.evaluate(() => ({x: park.camera.x, y: park.camera.y, island: park.focus.island, now: park.data.now(), id: park.followed?.id}))); }
  const early = way.filter(({island, now}) => island === to && now < leave + 11500), sea = way.filter(({now}) => now > leave + 2000 && now < leave + 10000);
  const steps = sea.slice(1).map((one, n) => Math.hypot(one.x - sea[n].x, one.y - sea[n].y));
  say(way.every(({id}) => id === sailor.id) && way.at(-1).island === to, "boat", `follows it to ${way.at(-1).island}`);
  say(!early.length, "boat", "does not change the island before the boat lands");
  say(steps.length > 5 && Math.min(...steps) > 0, "boat", `the camera keeps moving at sea, ${steps.map(Math.round)}`);
  await g.screenshot({path: `shots/${name}-boat.png`});
})());
await Promise.all(jobs);
await b.close();
process.exit(failed ? 1 : 0);
