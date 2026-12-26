// BOARD=1 LOUNGE=1 PAST=60 ./with.sh 100 day 80 node board.mjs <name>: the notice board: its button, the parts, plain text, something new while it is open, and what is shown when it is empty, closed or cannot be read. Screenshots in shots/.
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "board", b = await launch(), at = `http://127.0.0.1:${process.env.PORT}`;
let failed = 0;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };
await Promise.all(Object.entries({wide: [1440, 900], phone: [390, 664], small: [360, 640]}).map(async ([size, [width, height]]) => {
  const phone = width < 600, g = await (await b.newContext({viewport: {width, height}, deviceScaleFactor: phone ? 2 : 1, hasTouch: phone, isMobile: phone})).newPage();
  g.on("pageerror", (e) => say(false, size, e.message)); g.on("dialog", () => say(false, size, "a text was run")); await g.addInitScript(() => localStorage.setItem("octopark-met", "yes"));
  const button = g.locator(".board"), pane = g.locator(".world > .match"), shot = (what) => g.screenshot({path: `shots/${name}-${size}-${what}.png`});
  const covered = () => button.evaluate((one) => { const a = one.getBoundingClientRect(); return [...document.querySelectorAll(".world button, .world summary, .world > header p, .world > aside")].filter((other) => { const r = other.getBoundingClientRect(); return other !== one && !(other.closest("details:not([open])") && other.tagName !== "SUMMARY") && r.width && getComputedStyle(other).visibility === "visible" && r.left < a.right && r.right > a.left && r.top < a.bottom && r.bottom > a.top; }).map((other) => other.textContent.slice(0, 12)); });
  const clear = async (where) => { const over = await covered(); say(!over.length, size, "the button covers nothing", where, JSON.stringify(over)); };
  for (const [where, query] of Object.entries({home: "", park: "?island=all", island: "?island=reversi", cell: "?island=gate&cell=pier"})) {
    await g.goto(`${at}/${query}`); await g.waitForFunction("window.park?.camera && (park.drawn.residents > 0 || !park.focus.island) && !park.sprites.working && !park.art.loading", null, {timeout: 25000}); await button.waitFor(); await g.waitForTimeout(600); await shot(where); await clear(where);
  }
  const page = pane.frameLocator("iframe"), items = page.locator("li h3");
  await button.click(); await items.first().waitFor(); await shot("open");
  const born = Date.now(), first = await items.allInnerTexts();
  say(JSON.stringify(first.filter((text) => text !== "測試項目三")) === JSON.stringify(["測試項目一", "<img src=x onerror=alert(1)>", "測試項目二", "測試點子"]) && await page.locator("img").count() === 0, size, "each in its part, and a text stays a text");
  say(JSON.stringify((await page.locator("h2").allInnerTexts()).filter((text) => text !== "正在做")) === JSON.stringify(["現在就有", "快要打開", "改過的名稱"]), size, "the parts are in their order");
  say((await page.locator("li small").allInnerTexts()).every((text) => /^更新：\d+\/\d+ \d\d:\d\d$/.test(text)), size, "each has its time");
  say(JSON.stringify(await page.locator("li b").allInnerTexts()) === JSON.stringify(["預計時間：測試時間"]), size, "only what has a time expected tells it");
  say(await page.locator("html").evaluate((one) => one.scrollWidth <= one.clientWidth), size, "nothing is wider than the window");
  say(await button.count() === 0, size, "the button is away while the board is open");
  await page.getByText("測試項目三").waitFor({timeout: 50000}); say(await page.locator("h2").count() === 4, size, `what is new comes by itself, after ${Math.round((Date.now() - born) / 1000)} s`);
  for (const [what, reply, words] of [["empty", {json: {sections: [{id: "now", title: "現在就有", items: []}]}}, "公告欄還沒有內容。"], ["closed", {json: {sections: []}}, "公告欄目前關閉。"], ["unread", {status: 500, json: {}}, "暫時讀不到公告欄，會自動再試。"]]) {
    await g.route("**/api/board", (route) => route.fulfill(reply)); await pane.getByRole("button", {name: "關閉"}).click(); await button.click(); await page.getByText(words).waitFor(); await shot(what); say(true, size, what, words); await g.unroute("**/api/board");
  }
  await g.close();
}));
await b.close(); process.exit(failed ? 1 : 0);
