// NOTICE="<long text>" NEWS=1 BOARD=1 LOUNGE=1 PAST=60 ./with.sh 60 day 60 node strips.mjs <name>: under a notice of several lines, nothing of the header looks out above the small window, and the strips lie on each other without a gap. Screenshots in shots/.
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "strips", b = await launch(), at = `http://127.0.0.1:${process.env.PORT}`;
let failed = 0;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };
for (const [size, [width, height]] of Object.entries({wide: [1440, 900], phone: [390, 844], small: [360, 640]})) {
  const phone = width < 600, g = await (await b.newContext({viewport: {width, height}, deviceScaleFactor: phone ? 2 : 1, hasTouch: phone, isMobile: phone})).newPage();
  g.on("pageerror", (e) => say(false, size, e.message)); await g.addInitScript(() => localStorage.setItem("octopark-met", "yes"));
  await g.goto(`${at}/?island=gate`); await g.waitForFunction("window.park?.drawn.residents > 0 && !park.sprites.working && !park.art.loading", null, {timeout: 25000}); await g.waitForTimeout(600);
  const box = (what) => g.locator(what).first().evaluate((one) => { const {top, bottom} = one.getBoundingClientRect(); return {top, bottom}; });
  const told = await box(".announcement"), news = await g.locator(".bulletins").count() ? await box(".bulletins") : told, nav = await box(".world > header nav > button");
  say(told.top === 0 && Math.abs(news.top - (news === told ? 0 : told.bottom)) < 1 && Math.abs(nav.top - news.bottom - 12) < 1, size, "the strips lie on each other and the buttons 12 px below", JSON.stringify({told, news, nav})); await g.screenshot({path: `shots/${name}-${size}-map.png`});
  for (const what of ["公告欄", "聊天", "廣播"]) {
    await (what === "廣播" ? g.locator("button.past") : g.getByRole("button", {name: what, exact: true})).click(); await g.waitForTimeout(700);
    const pane = await box(".world > .match"), out = await g.evaluate((top) => [...document.querySelectorAll(".world > header nav button")].filter((one) => { const r = one.getBoundingClientRect(); return r.width && r.top < top - 1; }).map((one) => one.textContent), pane.top);
    say(!out.length && Math.abs(pane.top - news.bottom - 12) < 1, size, what, "covers the buttons behind it", JSON.stringify(out)); await g.screenshot({path: `shots/${name}-${size}-${what}.png`});
    await g.getByRole("button", {name: "關閉", exact: true}).click(); await g.waitForTimeout(400);
  }
  await g.context().close();
}
await b.close(); process.exit(failed ? 1 : 0);
