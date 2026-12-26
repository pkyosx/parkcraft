// The grid world, as one file or from a server: node grid.mjs <file.html or address> <name> <least number of people> [and the same again]. All of it at once, in one browser. Screenshots of the world, an island and a place, on a computer and a phone; walks are followed step by step.
import {launch} from "./browser.mjs";
const given = process.argv.slice(2), targets = Array.from({length: Math.ceil(given.length / 3)}, (_, n) => given.slice(n * 3, n * 3 + 3));
const b = await launch();
let failed = 0;
const check = (ok, what) => { console.log(ok ? "ok" : "NOT OK", what); if (!ok) failed++; };
await Promise.all(targets.flatMap(([file, name = "grid", least = "250"]) => Object.entries({wide: {viewport: {width: 1440, height: 900}}, phone: {viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true}}).map(async ([size, options]) => {
  const kind = `${name}-${size}`;
  const g = await (await b.newContext(options)).newPage();
  g.on("pageerror", (e) => check(false, `${kind}: ${e.message}`));
  await g.goto(file.startsWith("http") ? file : `file://${file}`);
  await g.waitForFunction("window.grid?.spots.length > 0", null, {timeout: 20000});
  await g.waitForTimeout(6500);
  await g.screenshot({path: `shots/${kind}-island.png`});
  const solid = await g.evaluate(async () => {
    const seen = new Set(), wrong = [];
    // Where there are few people, it can take a while until somebody walks.
    for (let n = 0; n < 60 || !seen.size && n < 300; n++) {
      await new Promise((done) => setTimeout(done, 100));
      const now = grid.feed.now();
      for (const {land, people} of grid.zones) for (const one of people) if (one.walk && now > one.walk.leave && now < one.walk.arrive) { seen.add(one.id); for (const [x, y] of one.walk.path) if (land.things.some(({solid, at, size}) => solid && x >= at[0] && y >= at[1] && x < at[0] + size[0] && y < at[1] + size[1])) wrong.push(one.id); }
    }
    return {walking: seen.size, wrong};
  });
  check(solid.walking > (+least > 50 ? 5 : 0) && !solid.wrong.length, `${kind}: ${solid.walking} people walked, ${solid.wrong.length} through things`);
  const camera = () => g.evaluate(() => ({...grid.camera}));
  const before = await camera(), [x, y] = size === "wide" ? [700, 400] : [200, 300];
  await g.mouse.move(x, y); await g.mouse.down(); await g.mouse.move(x - 60, y - 40, {steps: 5}); await g.mouse.up();
  const dragged = await camera();
  check(Math.abs(dragged.x - before.x - 60 / before.k) < 0.1 && Math.abs(dragged.y - before.y - 40 / before.k) < 0.1, `${kind}: the world follows a drag`);
  await g.getByLabel("拉近").click(); await g.getByLabel("拉近").click();
  check((await camera()).k > before.k * 2, `${kind}: comes closer`);
  await g.waitForTimeout(1200);
  await g.screenshot({path: `shots/${kind}-near.png`});
  await g.locator("canvas").first().focus(); await g.keyboard.press("0"); await g.waitForTimeout(1500);
  const whole = await g.evaluate(() => grid.spots.length);
  check(await g.evaluate(() => { const at = grid.zones.flatMap(({people}) => people.filter(({walk}) => !walk).map(({at}) => String(at))); return new Set(at).size === at.length; }), `${kind}: nobody stands on somebody else`);
  check(whole >= +least, `${kind}: ${whole} people in sight of the whole world`);
  await g.screenshot({path: `shots/${kind}-world.png`});
  const box = await g.locator(".mini").boundingBox();
  await g.keyboard.press("+"); await g.keyboard.press("+"); await g.keyboard.press("+");
  await g.mouse.click(box.x + box.width * 0.12, box.y + box.height * 0.5);
  const jumped = await camera();
  check(jumped.x < 110, `${kind}: the small map leads to the west (${jumped.x.toFixed(0)})`);
  // Close enough to tell people and tables apart, wherever somebody is right now.
  const near = (find) => g.evaluate((find) => { const found = new Function("grid", `return ${find}`)(grid); if (!found) return null; grid.fly({x: found[0] + 0.5, y: found[1] + 0.5, k: 26}, false); return found; }, find);
  const point = ([tx, ty]) => g.evaluate(([tx, ty]) => { const {camera: {x, y, k}, view: {w, h}} = grid; return [w / 2 + (tx + 0.5 - x) * k, h / 2 + (ty + 0.5 - y) * k]; }, [tx, ty]);
  const someone = await near("grid.zones.flatMap(({people}) => people).find(({walk, doing}) => !walk && doing !== 'play')?.at");
  await g.waitForTimeout(300);
  await g.mouse.click(...await point(someone));
  await g.waitForSelector(".person h2", {timeout: 3000}).catch(() => {});
  check(await g.locator(".person h2").count() === 1, `${kind}: a tap tells who it is: ${(await g.locator(".person").textContent().catch(() => "")).slice(0, 60)}`);
  await g.screenshot({path: `shots/${kind}-person.png`});
  await g.getByRole("button", {name: "跟著走"}).click();
  const walker = await g.evaluate(() => { const one = grid.zones.flatMap(({people}) => people).find(({walk, until}) => walk && until - grid.feed.now() > 3000); if (one) grid.choose(one.id, true); return Boolean(one); });
  if (walker) { await g.waitForTimeout(1500); const a = await camera(); await g.waitForTimeout(900); const b = await camera(); check(a.x !== b.x || a.y !== b.y, `${kind}: the world follows who walks`); }
  const sleeper = await g.evaluate(async () => { const one = grid.zones.flatMap(({people}) => people).find(({asleep}) => asleep); if (!one) return null; grid.choose(one.id, true); await new Promise((done) => setTimeout(done, 300)); return grid.follows; });
  if (sleeper !== null) check(!sleeper, `${kind}: nobody who sleeps is followed`);
  await g.locator(".person").getByRole("button", {name: "關閉"}).click();
  const table = await near("grid.zones.flatMap(({land, playing}) => land.things.filter(({id}) => playing.has(id))).map(({at}) => at)[0]");
  if (table) {
    await g.waitForTimeout(300);
    const [px, py] = await point(table), still = await camera(), frames = await g.evaluate(() => grid.frames);
    await g.mouse.click(px + 13, py + 13);
    await g.waitForSelector(".match", {timeout: 3000}).catch(() => {});
    check(await g.locator(".match h2").count() === 1, `${kind}: a tap on a table opens its match: ${await g.locator(".match h2").textContent().catch(() => "")}`);
    if (file.startsWith("http")) {
      const inside = g.frameLocator(".match iframe");
      await inside.locator("h1").first().waitFor({timeout: 15000}).catch(() => {});
      check(await inside.locator("h1").count() > 0 && await inside.locator("header, .others").count() === 0, `${kind}: the match plays inside, without the links that lead away`);
      const {tables} = await (await fetch(new URL("/api/live", file))).json(), number = await g.evaluate(() => grid.match.table);
      const show = await inside.locator(".watch").getAttribute("data-show");
      check(tables.find((one) => one.show === show)?.table === number, `${kind}: it is the match of the table that was tapped (${show} at table ${number})`);
      await g.waitForTimeout(1500);
      const [top, bottom] = await inside.locator(".board").first().evaluate((board) => { const {top, bottom} = board.getBoundingClientRect(), whole = document.documentElement.getBoundingClientRect().width / innerWidth; return [top / innerHeight, bottom / innerHeight, whole]; });
      check(top >= 0 && bottom <= 1.01, `${kind}: the whole board is in the window (${top.toFixed(2)} to ${bottom.toFixed(2)})`);
    }
    await g.screenshot({path: `shots/${kind}-match.png`});
    await g.locator(".match > div button").first().click();
    await g.waitForTimeout(400);
    await g.screenshot({path: `shots/${kind}-match-large.png`});
    await g.locator(".match").getByRole("button", {name: "關閉"}).click();
    const after = await camera();
    check(await g.locator(".match").count() === 0 && after.x === still.x && after.y === still.y && after.k === still.k && await g.evaluate(() => grid.frames) > frames + 5, `${kind}: closing it leads back to the same view, and the world went on`);
  } else console.log(`${kind}: no match is on`);
  if (file.startsWith("http") && size === "wide") {
    const at = (path) => new URL(path, file).href, page = await g.context().newPage();
    // As large as the window over the world.
    await page.setViewportSize({width: 420, height: 620});
    const {tables} = await (await fetch(at("/api/live"))).json();
    for (const {table, show, island} of tables.filter(({show, ended_at}) => show && !ended_at)) {
      await page.goto(at(`/${island}?table=${table}&here`));
      await page.waitForSelector(".watch", {timeout: 12000}).catch(() => {});
      const [seen, [, low]] = [await page.locator(".watch").getAttribute("data-show").catch(() => null), await page.locator(".board").first().evaluate((one) => { const {top, bottom} = one.getBoundingClientRect(); return [top, bottom]; }, null, {timeout: 5000}).catch(() => [0, 0])];
      check(seen === show && low > 0, `${kind}: table ${table} on ${island} shows its own match (${seen})`);
    }
    // A table without a match stays empty here, while the page by itself goes on to another one.
    await page.goto(at("/reversi?table=99&here")); await page.waitForTimeout(3500);
    check(await page.locator(".watch").count() === 0 && await page.locator("header").count() === 0, `${kind}: an empty table shows no other match: ${await page.locator("main").innerText()}`);
    await page.goto(at("/reversi?table=99")); await page.waitForTimeout(3500);
    check(await page.locator("header").count() === 1, `${kind}: the page by itself is as before: ${(await page.locator("main").innerText()).slice(0, 40).replace(/\n/g, " ")}`);
    await page.close();
  }
  const cost = await g.evaluate(async () => { const from = grid.frames, t = performance.now(); await new Promise((done) => setTimeout(done, 2000)); return ((grid.frames - from) / (performance.now() - t) * 1000).toFixed(0); });
  console.log(`${kind}: ${cost} frames a second`);
  await g.context().close();
})));
await b.close();
process.exitCode = failed ? 1 : 0;
