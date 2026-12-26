// PAST=60 ./with.sh 100 day 55 node past.mjs <name>: what was told before: the button with its dot, the window, names, places, older ones. Screenshots in shots/.
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "past", b = await launch(), at = `http://127.0.0.1:${process.env.PORT}`;
let failed = 0;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };
await Promise.all(Object.entries({wide: [1440, 900], phone: [390, 664], small: [360, 640]}).map(async ([size, [width, height]]) => {
  const phone = width < 600, g = await (await b.newContext({viewport: {width, height}, deviceScaleFactor: phone ? 2 : 1, hasTouch: phone, isMobile: phone})).newPage();
  g.on("pageerror", (e) => say(false, size, e.message)); g.on("dialog", () => say(false, size, "a text was run")); await g.addInitScript(() => localStorage.setItem("octopark-met", "yes"));
  const ready = () => g.waitForFunction("window.park?.drawn.residents > 0 && !park.sprites.working && !park.art.loading", null, {timeout: 25000});
  const button = g.locator(".past"), dot = g.locator(".past em"), list = g.locator(".past-news"), rows = list.locator("li"), shot = (what) => g.screenshot({path: `shots/${name}-${size}-${what}.png`});
  const covered = () => button.evaluate((one) => { const a = one.getBoundingClientRect(); return [...document.querySelectorAll(".world button, .world summary")].filter((other) => { const r = other.getBoundingClientRect(); return other !== one && !other.closest(".marks") && r.width && getComputedStyle(other).visibility === "visible" && r.left < a.right && r.right > a.left && r.top < a.bottom && r.bottom > a.top; }).map((other) => other.textContent.slice(0, 12)); });
  await g.goto(`${at}/`); await ready(); await button.waitFor(); await g.waitForTimeout(500); await shot("map"); say(!(await covered()).length, size, "it covers no button on the map", JSON.stringify(await covered()));
  await g.locator(".world > header nav > button").first().click(); await g.waitForTimeout(2000); await shot("park"); say(await button.evaluate((one) => { const text = document.createRange(); text.selectNodeContents(one); return new Set([...text.getClientRects()].filter((r) => r.width > 2 && r.height > 14).map((r) => Math.round(r.top))).size === 1; }) && !(await covered()).length, size, "one line of text over the whole park, and it covers no button", JSON.stringify(await covered()));
  await g.goto(`${at}/?island=gate`); await ready(); await button.waitFor(); await g.waitForTimeout(500); await shot("island"); say(!(await covered()).length, size, "nor on an island", JSON.stringify(await covered()));
  say(await dot.count() === 1, size, "something new has a dot");
  await button.click(); await rows.first().waitFor(); await shot("open"); say(await list.evaluate((one) => { const box = one.getBoundingClientRect(), first = one.querySelector("li").getBoundingClientRect(), more = one.querySelector(":scope > button").getBoundingClientRect(); return first.top >= box.top && more.top >= one.querySelector("ol").getBoundingClientRect().bottom; }), size, "the newest is in sight and the older ones are asked for below"); say(await rows.count() === 50 && await list.evaluate((one) => one.scrollWidth <= one.clientWidth), size, "50 are shown and none is too wide");
  say((await rows.nth(4).innerText()).includes("<img src=x"), size, "a text stays a text");
  await list.locator("> button").click(); await g.waitForFunction(() => document.querySelectorAll(".past-news li").length === 60); say(await list.locator("> button").count() === 0, size, "the older ones are added, and then there are no more");
  await rows.nth(5).locator(".who").click(); say((await rows.nth(5).innerText()).includes("月牙船長現在不在樂園裡"), size, "tells that somebody is not here");
  await rows.nth(1).getByRole("button", {name: "看回放"}).click(); await g.locator(".match iframe").waitFor(); say((await g.locator(".match iframe").getAttribute("src")) === "/replay?match=s1", size, "leads to the match"); await g.getByRole("button", {name: "關閉"}).click(); await rows.first().waitFor(); say(true, size, "closing the match leads back");
  await rows.nth(2).getByRole("button", {name: "去看看"}).click(); await g.waitForTimeout(2500); say(await g.evaluate(() => park.focus.island === "lighthouse" && park.focus.cell === "jail"), size, "leads to the place"); await shot("place"); say(!(await covered()).length, size, "covers nothing there", JSON.stringify(await covered()));
  say(await dot.count() === 0, size, "the dot is gone once it was read");
  await button.click(); await rows.first().waitFor(); const who = rows.nth(3).locator(".who").first(); await who.click(); await g.waitForTimeout(1500); say(await g.evaluate(() => Boolean(park.followed || park.chosen)), size, "leads to somebody"); await shot("who"); say(!(await covered()).length, size, "covers nothing beside somebody", JSON.stringify(await covered())); await g.close();
}));
await b.close(); process.exit(failed ? 1 : 0);
