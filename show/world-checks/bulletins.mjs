// NEWS=1 HELD=credentials,detained ./with.sh 100 day 60 node bulletins.mjs <name>: what is on in the park: the strip, the others behind its button, the way to a place and to those who are named. Screenshots in shots/.
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "bulletins", b = await launch(), at = `http://127.0.0.1:${process.env.PORT}`;
let failed = 0;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };
await Promise.all(Object.entries({wide: [1440, 900], phone: [390, 664], small: [360, 640]}).map(async ([size, [width, height]]) => {
  const phone = width < 600, g = await (await b.newContext({viewport: {width, height}, deviceScaleFactor: phone ? 2 : 1, hasTouch: phone, isMobile: phone})).newPage();
  g.on("pageerror", (e) => say(false, size, e.message)); await g.addInitScript(() => localStorage.setItem("octopark-met", "yes"));
  await g.goto(`${at}/`); await g.waitForFunction("window.park?.drawn.residents > 0 && !park.sprites.working && !park.art.loading", null, {timeout: 25000});
  await g.waitForTimeout(600); // The island fades in.
  const bar = g.locator(".bulletins"), rows = bar.locator("[role=listitem]"), shot = (what) => g.screenshot({path: `shots/${name}-${size}-${what}.png`});
  const overlap = () => g.evaluate(() => { const bar = document.querySelector(".bulletins").getBoundingClientRect(), nav = document.querySelector(".world > header nav").getBoundingClientRect(); return {tall: Math.round(bar.height), below: nav.top >= bar.bottom, wide: document.documentElement.scrollWidth <= innerWidth}; });
  await shot("closed"); const closed = await overlap(); say(await rows.count() === 1 && closed.below && closed.wide, size, "one is shown, and the header is below it", JSON.stringify(closed), (await bar.innerText()).replaceAll("\n", " | "));
  const more = bar.locator(".more"), rest = Number((await more.innerText()).match(/\d+/)); await more.click(); await g.waitForTimeout(300); await shot("open"); say(await rows.count() === rest + 1, size, `all ${rest + 1} are shown`);
  const lines = await rows.evaluateAll((all) => all.map((one) => { const words = document.createRange(); words.selectNodeContents(one); const box = one.getBoundingClientRect(); return {length: one.innerText.length, lines: Math.round(box.height / parseFloat(getComputedStyle(one).lineHeight || "24")), out: one.scrollWidth > one.clientWidth + 1 || words.getBoundingClientRect().right > innerWidth + 1}; }));
  say(!lines.some(({out}) => out), size, "nothing runs out of its row; the longest:", JSON.stringify(lines.reduce((a, b) => a.length > b.length ? a : b)));
  const order = await rows.allInnerTexts(); console.log("   ", order.map((one) => one.replaceAll("\n", " ")).join(" / "));
  await rows.filter({hasText: "月牙船長"}).locator(".who").click(); say((await bar.locator(".drop > p").innerText()) === "月牙船長現在不在樂園裡", size, "tells that somebody is not here"); await shot("away");
  const look = async (text, button, what, want) => { if (await more.getAttribute("aria-expanded") === "false") await more.click(); await rows.filter({hasText: text}).locator(button).first().click(); await g.waitForTimeout(3000); const now = await g.evaluate(() => ({focus: {...park.focus}, followed: park.followed?.id, chosen: park.chosen, open: document.querySelectorAll(".bulletins [role=listitem]").length, picked: document.querySelector(".picked")?.innerText})); say(want(now), size, what, JSON.stringify(now)); await shot(what.replaceAll(" ", "-")); };
  await look("沙雪人", "button:not(.who)", "to the place", ({focus, open}) => focus.island === "gate" && focus.cell === "luggage" && open === 1);
  await look("今天的第一名：", ".who", "stays with one who is awake", ({followed}) => followed);
  await look("阿石", ".who", "to the jail", ({focus, followed}) => focus.cell === "jail" && !followed);
  const asleep = order.find((one) => one.startsWith("黑白棋今天")).split("、")[1].replace(/\s*去看看\s*/, "").trim();
  await look(asleep, ".who >> nth=1", "to one who sleeps", ({picked, followed}) => !followed && picked?.includes("離線"));
  await g.close();
}));
await b.close(); process.exit(failed ? 1 : 0);
