// The small window of the front page, against a real server on which a match is on and another has ended: node window.mjs <address> <name>. Chromium wide and Safari's engine on a phone, screenshots in shots/. PLAYWRIGHT= for another version of the library.
import {launch, webkit as own} from "./browser.mjs";
const [at, name = "window"] = process.argv.slice(2), {webkit} = process.env.PLAYWRIGHT ? await import(process.env.PLAYWRIGHT) : {webkit: own};
const phone = {viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true};
let failed = 0;
const run = async (b, size, options) => {
  const say = (ok, what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", size, what); };
  const g = await (await b.newContext(options)).newPage(), shot = (what) => g.screenshot({path: `shots/${name}-${size}-${what}.png`});
  g.on("pageerror", (e) => say(false, e.message));
  g.on("response", (r) => { if (r.status() >= 400 && !r.url().endsWith("/chat")) say(false, `${r.status()} ${r.url()}`); });
  const button = (what) => g.getByRole("button", {name: what, exact: true}), inside = g.frameLocator("iframe"), waiting = g.locator(".match > .loading");
  const pick = async (what) => { await button("選單").click(); await button(what).click(); };
  await g.goto(`${at}/?island=reversi`);
  await g.waitForFunction("window.park?.camera && !park.drawn.waiting && document.querySelector('.marks > .match')", null, {timeout: 20000});
  // The page of the match is held back, as on a slow line.
  await g.route("**/show.js*", async (route) => { await new Promise((done) => setTimeout(done, 2000)); await route.continue(); });
  await g.waitForTimeout(1500);
  await g.locator(".marks > .match").first().click();
  await g.waitForTimeout(700);
  say(await waiting.innerText() === "正在載入比賽。", "a match that is not there yet says so"); await shot("loading");
  await inside.locator("h1").first().waitFor({timeout: 10000}); await waiting.waitFor({state: "detached", timeout: 5000});
  say(true, "the match takes its place"); await shot("match"); await button("關閉").click();
  for (const page of ["排名", "戰績", "回放"]) {
    await pick(page); await waiting.waitFor({state: "detached", timeout: 10000});
    const home = await inside.locator("a[href='/']").evaluateAll((all) => all.filter((one) => one.getClientRects().length).map((one) => one.textContent));
    say(!home.length, `${page} shows no link home ${home.join(" ")}`); await shot(page);
    if (page === "排名") { await inside.getByRole("link", {name: "戰績", exact: true}).first().click(); await inside.getByRole("heading", {name: "戰績"}).first().waitFor({timeout: 8000}); await waiting.waitFor({state: "detached", timeout: 5000}); say(await inside.locator(".brand").isHidden(), "nor does the page behind a link"); }
    await button("關閉").click();
  }
  await pick("剛打完"); await g.locator(".recent li").first().waitFor({timeout: 8000}); await shot("recent");
  say(/勝 .+ \d+ 顆/.test(await g.locator(".recent").innerText()), "the list tells who won");
  for (const page of ["精彩回顧", "看回放與下載"]) {
    await button(page).first().click(); await waiting.waitFor({state: "detached", timeout: 10000}); await g.waitForTimeout(1500); await shot(page);
    say((await inside.locator("body").innerText()).length > 20, `${page} opens`);
    await button("關閉").click(); say(await g.locator(".recent li").first().waitFor({timeout: 5000}).then(() => true, () => false), `closing ${page} leads back to the list`);
  }
  await button("關閉").click(); say(await g.locator(".world > .match").count() === 0 && await g.evaluate(() => park.focus.island) === "reversi", "closing the list leads back to the island");
};
const all = await Promise.all([launch(), webkit.launch()]);
await Promise.all([run(all[0], "wide", {viewport: {width: 1440, height: 900}}), run(all[1], "phone", phone)].map((one) => one.catch((e) => { failed++; console.log("NOT OK", e.message.slice(0, 400)); })));
await Promise.all(all.map((b) => b.close()));
process.exit(failed ? 1 : 0);
