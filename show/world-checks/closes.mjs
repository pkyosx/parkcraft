// An island closes and opens while somebody watches: node closes.mjs <name>, with PORT from with.sh. Whoever was there comes to the entrance, others stay where they were, and the view of the whole park shows all names again. Screenshots in shots/.
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "closes", b = await launch();
let failed = 0;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };
const phone = {viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true};
await Promise.all(Object.entries({wide: {viewport: {width: 1280, height: 800}}, phone}).flatMap(([size, options]) => ["?island=hearts", "?island=gate", "?island=all"].map(async (address) => {
  const what = `${size} ${address.slice(8)}`, g = await (await b.newContext(options)).newPage();
  let shut = [];
  g.on("pageerror", (e) => say(false, what, e.message));
  await g.route("**/api/islands", async (route) => { const answer = await route.fetch(), told = await answer.json(); for (const one of told.islands) if (shut.includes(one.id)) Object.assign(one, {closed: true, zones: []}); await route.fulfill({response: answer, json: told}); });
  await g.addInitScript(() => localStorage.setItem("octopark-met", "yes"));
  await g.goto(`http://127.0.0.1:${process.env.PORT}/${address}`);
  await g.waitForFunction("window.park?.camera && !park.flying && park.park.sites.length > 3 && !park.art.loading", null, {timeout: 25000});
  const state = () => g.evaluate(() => { const {x, y, k} = park.camera, site = park.site(park.focus.island); return {island: park.focus.island ?? null, at: site && [x - site.x, y - site.y, k].map(Math.round), sites: park.park.sites.map(({id}) => id), shown: !!document.querySelector(".world canvas"), out: park.park.sites.filter(({sign}) => { const [sx, sy] = [(sign[0] - x) * k + innerWidth / 2, (sign[1] - y) * k + innerHeight / 2]; return sx < 0 || sx > innerWidth || sy < 0 || sy > innerHeight; }).length}; });
  const first = await state();
  for (const [closed, step] of [[["hearts", "lighthouse"], "closed"], [[], "open"]]) {
    shut = closed;
    await g.waitForFunction((gone) => park.park.sites.some(({id}) => id === "hearts") !== gone, closed.length > 0, {timeout: 9000}).catch(() => say(false, what, step, "the map did not change"));
    await g.waitForTimeout(500);
    const now = await state();
    if (address === "?island=all") say(now.shown && now.island === null && !now.out, what, step, `${now.sites.length} islands, ${now.out} names outside`);
    else if (address === "?island=hearts") say(now.shown && now.island === "gate" && (await g.evaluate(() => new URLSearchParams(location.search).get("island"))) === "gate", what, step, `at ${now.island}`);
    else say(now.shown && now.island === "gate" && String(now.at) === String(first.at), what, step, `at ${now.at}, was ${first.at}`);
    await g.screenshot({path: `shots/${name}-${size}-${address.slice(8)}-${step}.png`});
  }
})));
await b.close(); process.exit(failed ? 1 : 0);
