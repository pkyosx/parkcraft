// The first visit: UPDATE=12 OPEN=snow ./with.sh 100 day 60 node first.mjs <name>, with PORT from with.sh. The introduction is there once, the notice is a strip on top, and on a phone the sign of an open cell lies below the header. Without UPDATE there is no notice. Screenshots in shots/.
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "first", b = await launch(), at = `http://127.0.0.1:${process.env.PORT}`;
let failed = 0;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };
const sizes = {wide: [1440, 900], low: [1280, 720], large: [1610, 898], middle: [650, 800], phone: [390, 664], small: [360, 640]};
const ready = (g) => g.waitForFunction("window.park?.drawn.residents > 0 && !park.sprites.working && !park.art.loading");
const crossing = () => {
  const all = [...document.querySelectorAll(".first button, .invite summary, .world > header nav button, .count, .minimap, .zoom button, .heard h2 button")].map((one) => [one.innerText.trim() || one.getAttribute("aria-label") || one.className, one, one.getBoundingClientRect()]).filter(([, , r]) => r.width);
  return all.flatMap(([a, one, r], n) => all.slice(n + 1).filter(([, other, o]) => !one.contains(other) && !other.contains(one) && r.left < o.right - 1 && o.left < r.right - 1 && r.top < o.bottom - 1 && o.top < r.bottom - 1).map(([o]) => `${a} × ${o}`));
};
await Promise.all(Object.entries(sizes).map(async ([size, [width, height]]) => {
  const phone = width < 600, g = await (await b.newContext({viewport: {width, height}, deviceScaleFactor: phone ? 2 : 1, hasTouch: phone, isMobile: phone})).newPage();
  g.on("pageerror", (e) => say(false, size, e.message));
  await g.goto(`${at}/?island=gate&zone=1`); await ready(g); await g.waitForTimeout(1500);
  const first = g.locator(".first");
  say(await first.count() === 1, size, "the introduction is there on the first visit");
  const over = await g.evaluate(crossing); say(!over.length, size, "nothing lies on top of something else", over.join(", "));
  if (process.env.UPDATE) { const strip = await g.locator(".announcement").boundingBox(); say(strip?.y <= 1 && strip.height > 0 && strip.height < 70, size, "the notice is a strip on top", JSON.stringify(strip)); }
  await g.screenshot({path: `shots/${name}-${size}.png`});
  await g.getByLabel("關閉介紹").click();
  say(await first.count() === 0, size, "it closes"); await g.reload(); await ready(g);
  say(await first.count() === 0, size, "it does not come back"); await g.waitForTimeout(1500);
  await g.screenshot({path: `shots/${name}-${size}-later.png`});
  if (!phone) return;
  for (const cell of ["police", "plaza"]) {
    await g.evaluate((cell) => park.go({island: "gate", zone: 1, cell}), cell); await g.waitForTimeout(2500);
    const rows = await g.evaluate(() => new Set([...document.querySelectorAll(".world > header nav > button, .world > header nav > div > button")].filter((one) => one.offsetWidth && getComputedStyle(one).position !== "fixed").map((one) => Math.round(one.getBoundingClientRect().top))).size);
    say(rows === 1, size, cell, `the buttons take ${rows} row`);
    await g.screenshot({path: `shots/${name}-${size}-${cell}.png`});
  }
}));
await b.close();
process.exit(failed ? 1 : 0);
