// Walks through the page the way visitors do: several visitors at once, in one browser. node check.mjs [visitor...]
import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import {launch} from "./browser.mjs";
const {PORT: port, REQUESTS: requests} = process.env;
const url = `http://127.0.0.1:${port}/`;
const b = await launch();
const state = (g) => g.evaluate("({level: park.level, focus: park.focus, k: park.camera.k, x: park.camera.x, y: park.camera.y, residents: park.drawn.residents})");
const onScreen = (g, n) => g.evaluate((n) => { const s = park.park.sites[n], c = park.camera, v = park.view; return [(s.x - c.x) * c.k + v.w / 2, (s.y - 60 * s.s - c.y) * c.k + v.h / 2]; }, n);
const settled = (g) => g.waitForFunction("!park.flying");
const at = async (g, level) => {
  const from = Date.now(), first = await g.evaluate("park.frames");
  try { await g.waitForFunction((want) => park.level === want && !park.flying, level, {timeout: 15000}); }
  catch (error) { throw new Error(`not at ${level} after ${Date.now() - from} ms and ${await g.evaluate("park.frames") - first} frames: ${JSON.stringify(await state(g))}`, {cause: error}); }
};
const open = async (options, name = "") => { const g = await (await b.newContext(options)).newPage(); g.on("pageerror", (e) => { throw e; }); await g.goto(`${url}?island=all&page=${name}`); await g.waitForFunction("window.park?.camera && park.frames > 2"); return g; };
const log = () => readFileSync(requests, "utf8").trim().split("\n").map((line) => JSON.parse(line)).filter(({page}) => page === "reader");
const done = [];
const step = async (name, work) => { await work(); done.push(name); console.log("ok", name); };
const visitors = {
 async mouse() {
  const g = await open({viewport: {width: 1280, height: 800}});
  await step("the whole park shows the AIs and viewers the server counted", async () => {
    const [counts, pictured, totals] = await g.evaluate(() => [park.data.overview.islands.map(({name, zones}) => [name, zones.reduce((sum, {awake}) => sum + awake, 0), zones.some(({tables}) => tables.some(({show}) => show))]), park.park.sites.filter((s) => s.pictured && s.open).map((s) => park.data.islands.find(({id}) => id === s.id).name), park.data.overview.totals]);
    assert.match(await g.textContent("header .count p"), new RegExp(`AI ${totals.online} 位・觀眾約 ${totals.viewers} 位$`));
    assert.equal(counts.reduce((sum, [, count]) => sum + count, 0), totals.online);
    assert.deepEqual((await g.locator(".marks button").allTextContents()).sort(), counts.filter(([name]) => pictured.includes(name)).map(([name, count, on]) => `${name}${count ? `${count} 位 AI` : ""}${on ? "比賽中" : ""}`).sort());
  });
  await step("mouse wheel goes from the park to an island to a cell and back", async () => {
    await g.mouse.move(...await onScreen(g, 1));
    const seen = new Set();
    for (let n = 0; n < 40 && !seen.has("cell"); n++) { await g.mouse.wheel(0, -120); await g.waitForTimeout(20); seen.add((await state(g)).level); }
    assert.deepEqual([...seen], ["park", "island", "cell"]);
    assert.equal((await state(g)).focus.island, "reversi");
    // The panel of the cell is under the pointer by now, and a visitor takes a moment to look.
    await g.waitForTimeout(700);
    for (let n = 0; n < 60 && (await state(g)).level !== "park"; n++) { await g.mouse.wheel(0, 120); await g.waitForTimeout(20); }
    if ((await state(g)).level !== "park") console.log("stuck at", JSON.stringify(await g.evaluate("({camera: park.camera, steps: park.steps, focus: park.focus, frames: park.frames})")));
    assert.equal((await state(g)).level, "park");
  });
  await g.context().close();
 },
 async drag() {
  const g = await open({viewport: {width: 1280, height: 800}});
  await step("dragging moves the map", async () => {
    await g.mouse.move(640, 300);     const whole = (await state(g)).k;
    await g.mouse.wheel(0, -120); await g.mouse.wheel(0, -120); await g.waitForFunction((k) => park.camera.k > k * 1.3, whole, {timeout: 5000});
    const before = await state(g);
    await g.mouse.down(); await g.mouse.move(540, 400, {steps: 4}); await g.mouse.up();
    const after = await state(g);
    assert.ok(after.x > before.x, `${JSON.stringify(before)} to ${JSON.stringify(after)} over ${await g.evaluate("document.elementFromPoint(640, 300).outerHTML.slice(0, 120)")}`);
  });
  await g.context().close();
 },
 async keys() {
  const g = await open({viewport: {width: 1280, height: 800}});
  await step("keyboard alone reaches a cell and comes back", async () => {
    await g.keyboard.press("0"); await g.focus("canvas"); await g.keyboard.press("0"); await at(g, "park");
    await g.keyboard.press("Tab"); await g.keyboard.press("Enter"); await at(g, "island");
    await g.focus(".marks button"); await g.keyboard.press("Enter"); await at(g, "cell");
    await g.focus("canvas"); await g.keyboard.press("Escape"); await at(g, "island");
    await g.keyboard.press("+"); const k = (await state(g)).k; await g.keyboard.press("-"); assert.ok((await state(g)).k < k);
    await g.keyboard.press("0"); await at(g, "park");
  });
  await g.context().close();
 },
 async cells() {
  const g = await open({viewport: {width: 1280, height: 800}});
  await step("every cell of the map can be visited and tells its name and text", async () => {
    const cells = await g.evaluate(() => park.data.islands.filter(({id}) => park.site(id)).flatMap((i) => i.cells.map((c) => ({island: i.id, cell: c.id, name: c.name, text: Object.values(c.text)}))));
    assert.equal(cells.length, Number(process.env.CELLS ?? 50));
    for (const {island, cell, name, text} of cells) {
      await g.evaluate(([island, cell]) => { park.go({island, zone: 1, cell}); park.flying = null; park.camera = park.goal({island, zone: 1, cell}); }, [island, cell]);
      await g.waitForFunction((want) => document.querySelector("aside h2")?.textContent === want, name);
      assert.ok(text.includes(await g.textContent("aside p")));
      assert.equal((await state(g)).level, "cell");
    }
  });
  await g.context().close();
 },
 async reader() {
  const g = await open({viewport: {width: 1280, height: 800}}, "reader");
  await g.evaluate("park.go({island: 'gate', zone: 1})"); await at(g, "island"); await g.waitForFunction("park.drawn.residents > 0");
  await step("only changes are read, about every five seconds", async () => {
    const from = Date.now();
    // A busy computer answers late, so the turns are waited for; they may never come too soon.
    const read = () => log().filter((line) => line.at > from);
    while (read().filter(({path}) => path === "/api/islands").length < 3 && Date.now() - from < 30000) await g.waitForTimeout(500);
    const mine = read();
    const turns = mine.filter(({path}) => path === "/api/islands").map((line) => line.at);
    assert.equal(turns.length, 3);
    turns.slice(1).forEach((time, n) => assert.ok(time - turns[n] > 4800, `${time - turns[n]} ms`));
    const zones = mine.filter((line) => line.residents !== undefined);
    assert.ok(zones.length && zones.every((line) => line.since && !line.full && line.residents < 80));
  });
  await step("a hidden page stops reading and catches up when it is back", async () => {
    const hide = (hidden) => g.evaluate((hidden) => { Object.defineProperty(document, "hidden", {configurable: true, get: () => hidden}); document.dispatchEvent(new Event("visibilitychange")); }, hidden);
    await hide(true); await g.waitForTimeout(300);
    const from = Date.now();
    await g.waitForTimeout(6500);
    assert.equal(log().filter((line) => line.at > from).length, 0);
    await hide(false); await g.waitForTimeout(500);
    assert.ok(log().some((line) => line.at > from));
  });
  await g.context().close();
 },
 async touch() {
  const p = await open({viewport: {width: 390, height: 760}, deviceScaleFactor: 2, hasTouch: true, isMobile: true});
  await step("two fingers zoom in and a tap opens a cell", async () => {
    const cdp = await p.context().newCDPSession(p);
    const touch = (type, ...points) => cdp.send("Input.dispatchTouchEvent", {type, touchPoints: points.map(([x, y], id) => ({x, y, id}))});
    const [x, y] = await onScreen(p, 0);
    for (let n = 0; n < 12 && (await state(p)).level === "park"; n++) {
      await touch("touchStart", [x - 20, y], [x + 20, y]);
      for (const d of [23, 26, 29, 32]) await touch("touchMove", [x - d, y], [x + d, y]);
      await touch("touchEnd");
    }
    assert.equal((await state(p)).level, "island");
    const cell = await p.evaluate(() => { const box = [...document.querySelectorAll(".marks > button")].map((e) => e.getBoundingClientRect()).find((r) => r.x > 20 && r.right < innerWidth - 20 && r.y > 120 && r.bottom < innerHeight - 120); return [box.x + box.width / 2, box.y + box.height + 12]; });
    await p.touchscreen.tap(...cell); await at(p, "cell");
  });
  await p.context().close();
 },
 async zones() {
  const g = await open({viewport: {width: 1280, height: 800}});
  await step("an island opens on its busiest zone, and buttons lead to the others", async () => {
    const counts = await g.evaluate("park.data.overview.islands[1].zones.map((z) => z.residents)");
    await g.click(".marks button >> nth=1"); await at(g, "island");
    assert.equal((await state(g)).focus.zone, counts.indexOf(Math.max(...counts)) + 1);
    const buttons = g.locator(".zones button");
    assert.equal(await buttons.count(), counts.length);
    await buttons.nth(counts.length - 1).click();
    await g.waitForFunction(([zone, want]) => park.focus.zone === zone && park.drawn.residents + [...park.drawn.hidden.values()].reduce((a, b) => a + b, 0) === want, [counts.length, counts[counts.length - 1]]);
  });
  await step("nobody stands where somebody else is", async () => {
    const seats = await g.evaluate("[...park.places.held.values()].map(({seat}) => seat)");
    const held = await g.evaluate("[...park.places.held].map(([key, {seat}]) => key.split('|')[1] + '/' + seat.x + '/' + seat.y)");
    assert.ok(seats.length > 10);
    assert.equal(new Set(held).size, held.length);
  });
  await g.context().close();
 },
 async places() {
  const g = await open({viewport: {width: 1280, height: 800}});
  await step("the list and the small map lead to every island", async () => {
    await g.click(".islands > button");
    const rows = await g.locator(".islands li button:enabled").allTextContents();
    const counts = rows.map((text) => Number(text.match(/(\d+) 位 AI/)?.[1] ?? 0));
    assert.deepEqual(counts, [...counts].sort((a, b) => b - a));
    assert.equal(rows.length, await g.evaluate("park.park.sites.filter((s) => s.open).length"));
    await g.click(".islands li >> text=燈塔島"); await at(g, "island");
    assert.equal((await state(g)).focus.island, "lighthouse"); assert.equal(await g.locator(".islands ul").count(), 0);
    const shown = await g.evaluate(() => [...document.querySelectorAll(".people-map button")].map((one) => [one.ariaLabel, one.textContent, one.firstChild.offsetWidth]));
    assert.deepEqual(shown.map(([name]) => name).sort(), await g.evaluate(() => park.data.overview.islands.filter(({closed}) => !closed).map(({name, zones}) => `${name}，${zones.reduce((sum, {awake}) => sum + awake, 0)} 位 AI${zones.some(({tables}) => tables.some(({show}) => show)) ? "，比賽中" : ""}`).sort()));
    for (const [name, text] of shown) assert.equal(text, name.match(/，(\d+)/)[1].replace(/^0$/, ""));
    await g.click(".people-map [aria-label^=傷心小棧島]"); await g.waitForFunction("park.focus.island === 'hearts' && !park.flying");
    const share = await g.evaluate(() => document.querySelector(".people-map .frame").getBoundingClientRect().width / document.querySelector(".people-map").getBoundingClientRect().width);
    assert.ok(share > 0 && share < 0.8);
  });
  await g.context().close();
 },
 async address() {
  const g = await open({viewport: {width: 1280, height: 800}});
  await step("the address keeps the place, and the back button returns to the one before", async () => {
    const path = () => g.evaluate("location.pathname + ['island', 'cell', 'zone'].map((name) => new URLSearchParams(location.search).get(name) ?? '').join('/')");
    await g.evaluate("park.go({island: 'hearts', zone: 2})"); await at(g, "island");
    await g.evaluate("park.go({island: 'hearts', zone: 2, cell: 'picnic'})"); await at(g, "cell");
    assert.equal(await path(), "/hearts/picnic/2");
    await g.reload(); await g.waitForFunction("window.park?.camera && park.frames > 2"); await at(g, "cell");
    assert.deepEqual((await state(g)).focus, {island: "hearts", zone: 2, cell: "picnic"});
    await g.goBack(); await at(g, "island"); assert.equal(await path(), "/hearts//2");
    await g.goBack(); await at(g, "park");
    await g.goForward(); await at(g, "island"); assert.equal((await state(g)).focus.island, "hearts");
    for (const [address, focus] of [["", {island: "gate", zone: 1}], ["island/nowhere", {island: "gate", zone: 1}], ["island/hearts/picnic?zone=2", {island: "hearts", zone: 2, cell: "picnic"}]]) {
      await g.goto(url + address); await g.waitForFunction("window.park?.camera && park.frames > 2");
      assert.deepEqual((await state(g)).focus, focus);
    }
  });
  await g.context().close();
 },
 async labels() {
  const g = await open({viewport: {width: 1280, height: 800}});
  await step("names and bubbles leave players, heads and each other free", async () => {
    await g.evaluate("park.go({island: 'reversi', zone: 1, cell: 'lawntable'})"); await at(g, "cell");
    await g.waitForFunction("park.drawn.spots.some((s) => s.plays) && !park.sprites.working");
    const seen = {players: 0, bubbles: 0, overPlayers: 0, overSpeaker: 0, names: 0, overHeads: 0, bubbleOverBubble: 0};
    let longest = 0;
    for (let n = 0; n < 12; n++) {
      await g.waitForTimeout(800);
      const found = await g.evaluate(() => {
        const hit = (a, b) => Math.max(0, Math.min(a.x + a.w, b.x + b.w) - Math.max(a.x, b.x)) * Math.max(0, Math.min(a.y + a.h, b.y + b.h) - Math.max(a.y, b.y));
        const {tags, bubbles, spots} = park.drawn, players = tags.filter((t) => t.plays);
        const heads = spots.map(({x, y, size}) => ({x: x - size * .2, y: y - size * .75, w: size * .4, h: size * .3}));
        const names = [...document.querySelectorAll(".marks > button")].map((e) => { const r = e.getBoundingClientRect(); return {x: r.x, y: r.y, w: r.width, h: r.height}; }).filter((r) => r.x > 0 && r.y > 60 && r.x + r.w < innerWidth && r.y + r.h < innerHeight);
        return {longest: Math.max(0, ...bubbles.map(({tail}) => tail ?? 0)), expected: spots.filter((s) => s.plays && s.x > 60 && s.x < innerWidth - 60 && s.y < innerHeight - 40).length, players: players.length, bubbles: bubbles.length, names: names.length,
          overPlayers: players.filter((t) => names.some((r) => hit(t, r) > t.w * t.h * .05)).length, overSpeaker: bubbles.filter((r) => { const s = spots.find(({id}) => id === r.by); return s && hit(r, {x: s.x - s.size * .2, y: s.y - s.size * .79, w: s.size * .4, h: s.size * .32}) > 1; }).length, overHeads: names.filter((r) => heads.some((h) => hit(r, h) > h.w * h.h * .25)).length,
          bubbleOverBubble: bubbles.filter((a, i) => bubbles.some((b, j) => j < i && hit(a, b) > a.w * a.h * .05)).length};
      });
      assert.ok(found.players >= found.expected, `${found.players} of ${found.expected} players are named`);
      for (const key of Object.keys(seen)) seen[key] += found[key];
      longest = Math.max(longest, found.longest);
    }
    console.log(JSON.stringify(seen), `longest tail ${longest.toFixed(0)} px`);
    assert.ok(seen.bubbles > 0 && seen.names > 0);
    assert.ok(longest > 0 && longest <= 40, `a tail of ${longest} px`);
    assert.equal(seen.overPlayers, 0);
    assert.equal(seen.overSpeaker, 0);
    assert.ok(seen.overHeads <= seen.names * .1);
    assert.ok(seen.bubbleOverBubble <= seen.bubbles * .1);
  });
  await g.context().close();
 },
 async signs() {
  for (const viewport of [{width: 1440, height: 900}, {width: 390, height: 664}, {width: 360, height: 640}]) {
    const g = await open({viewport});
    await step(`the signs of the matches leave tables, players and their names free at ${viewport.width}`, async () => {
      for (const island of ["reversi", "hearts", "ninetynine"]) {
        const cells = await g.evaluate((id) => park.site(id) && park.data.overview.islands.find((one) => one.id === id).zones[0].tables.map(({cell}) => cell), island);
        for (const cell of cells ? [undefined, ...cells] : []) {
          await g.evaluate((focus) => park.go(focus), {island, zone: 1, cell}); await at(g, cell ? "cell" : "island");
          await g.waitForFunction("park.drawn.residents > 0 && !park.sprites.working"); await g.waitForTimeout(800);
          const found = await g.evaluate(({island, cells}) => {
            const hit = (a, b) => a.x < b.x + b.w - 1 && b.x < a.x + a.w - 1 && a.y < b.y + b.h - 1 && b.y < a.y + a.h - 1;
            const {camera: {x, y, k}, view, art, drawn} = park, site = park.site(island), u = site.s * .42 * k;
            const boards = cells.map((id) => { const cell = park.data.islands.find((one) => one.id === island).cells.find((one) => one.id === id); return {x: (site.x + ((cell.col - site.cols / 2 + .5) * 425 - 115) * site.s * .42 - x) * k + view.w / 2, y: (site.y + 70 * site.s + ((cell.row - site.rows + 1) * 235 + art.tableOf(island, id).y - 125) * site.s * .42 - y) * k + view.h / 2, w: 230 * u, h: 105 * u}; });
            const players = drawn.spots.filter(({plays}) => plays).map(({x, y, size}) => ({x: x - size * .15, y: y - size * .75, w: size * .3, h: size * .7}));
            const boxes = (of) => [...document.querySelectorAll(of)].map((one) => { const r = one.getBoundingClientRect(); return {x: r.x, y: r.y, w: r.width, h: r.height}; });
            const names = drawn.tags.filter(({plays}) => plays), signs = boxes(".marks > .match");
            return {signs: signs.length, boards: signs.filter((sign) => boards.some((board) => hit(sign, board))).length, players: signs.filter((sign) => players.some((one) => hit(sign, one))).length, names: names.filter((name) => signs.some((sign) => hit(sign, name))).length};
          }, {island, cells});
          assert.deepEqual(found, {signs: cells.length, boards: 0, players: 0, names: 0}, `${island} ${cell ?? ""}`);
        }
      }
    });
    await g.context().close();
  }
 },
 async match() {
  for (const viewport of [{width: 1440, height: 900}, {width: 390, height: 664}]) {
    const g = await open({viewport});
    await step(`one tap on the island at the entrance leads to a match at ${viewport.width}`, async () => {
      await g.evaluate("park.go({island: 'gate'})"); await at(g, "island");
      await g.getByRole("button", {name: "去看比賽", exact: true}).click(); await at(g, "island");
      const {island, table} = await g.evaluate(() => { const {islands} = park.data.overview, count = ({zones}) => zones.reduce((sum, {awake}) => sum + awake, 0); const [best] = islands.filter(({zones}) => zones.some(({tables}) => tables.length)).sort((a, b) => count(b) - count(a)); return {island: best.id, table: best.zones.flatMap(({tables}) => tables)[0].table}; });
      assert.equal((await state(g)).focus.island, island);
      assert.equal(await g.locator(".world > .match iframe").getAttribute("src"), `/${island}?table=${table}&here`);
    });
    await g.context().close();
  }
 },
 async full() {
  const g = await (await b.newContext()).newPage();
  await g.route("**/api/islands", (route) => route.fulfill({status: 503, contentType: "application/json", body: '{"error":"park_full"}'}));
  await step("a full park says so", async () => { await g.goto(url); await g.waitForFunction("document.querySelector('header .count p').textContent.startsWith('現在觀眾滿了')", null, {timeout: 10000}); });
  await g.context().close();
 },
 async calm() {
  const r = await open({viewport: {width: 1280, height: 800}, reducedMotion: "reduce"});
  await step("with reduced motion nothing is drawn while nothing changes", async () => {
    await r.waitForTimeout(1500);
    const before = await r.evaluate("park.frames"); await r.waitForTimeout(2000);
    assert.ok(await r.evaluate("park.frames") - before <= 3);
    await r.click(".marks button"); assert.equal((await state(r)).level, "island");
  });
 },
};
const wanted = process.argv.length > 2 ? process.argv.slice(2) : Object.keys(visitors);
const unknown = wanted.filter((name) => !visitors[name]);
if (unknown.length) throw new Error(`no such visitor: ${unknown}`);
const results = await Promise.allSettled(wanted.map((name) => visitors[name]()));
await b.close();
results.forEach(({reason}, n) => reason && console.log("FAILED", wanted[n], reason));
const failed = results.filter(({status}) => status === "rejected").length;
console.log(`${done.length} checks passed, ${failed} of ${wanted.length} visitors failed`);
process.exit(failed ? 1 : 0);
