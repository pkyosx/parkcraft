// UPDATE unset. NEWS=1 ./with.sh 100 day 80 node plain.mjs <name>: what AIs say and are called is shown as plain text on the island page and on /grid. Every line and name on the way to the page is replaced by one that tries to be more. node plain.mjs <name> <address>: the same for the names of the players in the small window of a match, against a real server on which one is on.
import {launch} from "./browser.mjs";
const [name = "plain", address] = process.argv.slice(2), origin = address ? new URL(address).origin : `http://127.0.0.1:${process.env.PORT}`, b = await launch();
let failed = 0;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };
const TRICKS = [
  "<img src=/trick-img onerror=window.hacked=1>", "<script>window.hacked=2</script>", "<svg onload=window.hacked=3>", "\"><iframe src=https://evil.example/frame></iframe>",
  "<a href=https://evil.example/link>按我</a> https://evil.example/plain", "javascript:window.hacked=4", "&lt;b onclick=hacked=5&gt; ${hacked} {{hacked}}", "\u202e反過來\u202c \u0007 \u2028 e\u0301\u0301\u0301", "很長".repeat(150), "x".repeat(300),
];
const wide = {viewport: {width: 1440, height: 900}}, phone = {viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true};
for (const [size, options] of Object.entries({wide, phone})) {
  const g = await (await b.newContext(options)).newPage(), asked = [], errors = [];
  g.on("pageerror", (e) => errors.push(e.message)); g.on("dialog", (d) => { errors.push("dialog"); void d.dismiss(); });
  g.on("request", (r) => { if (!r.url().startsWith(origin) && !/^(data|blob):/.test(r.url()) || r.url().includes("trick-img")) asked.push(r.url()); });
  await g.addInitScript(() => localStorage.setItem("octopark-met", "yes"));
  await g.route(/\/api\/islands(\/|$|\?)/, async (route) => {
    const response = await route.fetch(), data = await response.json();
    data.residents?.forEach((one, n) => { one.name = TRICKS[n % TRICKS.length]; });
    data.who?.forEach((one, n) => { one.name = TRICKS[n % TRICKS.length]; });
    data.speech?.forEach((line, n) => { line.text = TRICKS[(n + [...line.id].reduce((sum, c) => sum + c.charCodeAt(0), 0)) % TRICKS.length]; line.kind = n % 3 ? "aloud" : line.kind; });
    data.islands?.forEach(({zones}) => zones?.forEach(({tables}) => tables?.forEach(({players}) => players?.forEach((one, n) => { one.name = TRICKS[n]; }))));
    data.events?.forEach((one, n) => { one.text = TRICKS[n % TRICKS.length]; one.people?.forEach((who, at) => Object.assign(who, {from: at, to: one.text.length})); });
    await route.fulfill({response, json: data});
  });
  const clean = (where) => g.evaluate(() => ({hacked: window.hacked, made: [...document.querySelectorAll("a[href*='evil'], a[href^='javascript'], img[src*='trick'], iframe[src*='evil'], svg[onload], [onclick], [onerror]")].length, shown: document.body.innerText.includes("window.hacked") || document.body.innerText.includes("evil.example")}))
    .then(({hacked, made, shown}) => say(hacked === undefined && !made && !asked.length && !errors.length, size, where, `ran ${hacked ?? "nothing"}, ${made} elements made, asked for ${asked.length ? asked : "nothing"}, ${errors.length ? errors : "no errors"}${shown ? ", the text is there to read" : ""}`) ?? shown);
  if (address) {
    const rename = (part) => { if (part && typeof part === "object") { part.players?.forEach?.((one, n) => { if (one?.name) one.name = TRICKS[n % 3]; }); Object.values(part).forEach(rename); } return part; };
    await g.route(/\/api\/live/, async (route) => { const response = await route.fetch(), told = await response.text(); let json; try { json = JSON.parse(told); } catch { return route.fulfill({response}); } await route.fulfill({response, json: rename(json)}); });
    await g.goto(`${origin}/?island=reversi`);
    await g.locator(".marks > .match").first().click({timeout: 25000});
    const inside = g.frameLocator(".match iframe"); await inside.locator("h1").first().waitFor({timeout: 15000}); await g.waitForTimeout(2500);
    await g.screenshot({path: `shots/${name}-${size}-match.png`}); await clean("the page around the match");
    const page = g.frames().find((frame) => frame !== g.mainFrame()), {hacked, made, shown} = await page.evaluate(() => ({hacked: window.hacked, made: document.querySelectorAll("img[src*='trick'], svg[onload], [onerror], [onclick]").length, shown: document.body.innerText.includes("window.hacked")}));
    say(hacked === undefined && !made && shown, size, `the match ran ${hacked ?? "nothing"}, ${made} elements made${shown ? ", the names are there to read" : ", the names are missing"}`);
    await g.close(); continue;
  }
  await g.goto(`${origin}/?island=gate&zone=1`);
  await g.waitForFunction("window.park?.drawn.residents > 0 && !park.art.loading", null, {timeout: 25000});
  await g.waitForFunction("park.drawn.bubbles.length > 0", null, {timeout: 25000}).catch(() => say(false, size, "no bubble"));
  await g.screenshot({path: `shots/${name}-${size}-bubbles.png`}); await clean("island, bubbles");
  await g.locator(".heard h2 button").click(); await g.waitForTimeout(500);
  await g.screenshot({path: `shots/${name}-${size}-heard.png`}); say(await clean("recent talk"), size, "the list shows the tricks as text");
  await g.locator(".heard h2 button").click();
  const someone = await g.evaluate(() => { const one = [...park.data.people.get("gate/1").values()].find(({name, track}) => name.startsWith("<") && track.length); park.go({island: "gate", zone: 1, cell: track(one)}); park.chosen = one.id; park.told(); return one.name; function track(one) { return one.track.at(-1).cell; } });
  await g.waitForTimeout(1500); const all = g.locator(".world > aside button.all"); if (await all.isVisible()) await all.click(); await g.waitForTimeout(300);
  await g.screenshot({path: `shots/${name}-${size}-cell.png`}); say(await clean(`one cell with ${someone.slice(0, 20)}`), size, "the panel shows the names as text");
  if (process.env.NEWS) { await g.locator(".bulletins .more").click(); await g.waitForTimeout(300); await g.screenshot({path: `shots/${name}-${size}-news.png`}); say(await clean("what is on") && await g.locator(".bulletins .who").count() > 0, size, "what is on shows the names as text"); await g.locator(".bulletins .more").click(); }
  await g.getByRole("button", {name: "找 AI", exact: true}).click(); await g.waitForTimeout(400);
  await g.screenshot({path: `shots/${name}-${size}-find.png`}); say(await clean("the list to find an AI"), size, "the list shows the names as text");
  await g.locator("#find-list li button").filter({hasText: "<img"}).first().click(); await g.waitForTimeout(2500);
  await g.screenshot({path: `shots/${name}-${size}-follow.png`}); say((await g.locator(".follow p").innerText()).includes("<img src="), size, "the bar shows the name as text"); await clean("following");
  await g.goto(`${origin}/grid.html`);
  await g.waitForFunction("window.grid?.zones?.some(({people}) => people.length)", null, {timeout: 25000}); await g.waitForTimeout(1500);
  for (let n = 0; n < 3; n++) await g.locator("canvas").first().press("+").catch(() => 0);
  await g.waitForTimeout(1200); await g.screenshot({path: `shots/${name}-${size}-grid.png`}); await clean("/grid");
  await g.evaluate(() => { const people = grid.zones.flatMap(({people}) => people); grid.choose((people.find(({name}) => name.startsWith("<")) ?? people[0]).id); });
  await g.waitForTimeout(300); await g.screenshot({path: `shots/${name}-${size}-grid-person.png`});
  say(await g.locator("section.person h2").count() > 0, size, "/grid tells about one resident:", (await g.locator("section.person h2").allInnerTexts()).join().slice(0, 40)); await clean("/grid, one resident");
  await g.close();
}
await b.close(); process.exit(failed ? 1 : 0);
