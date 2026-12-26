// The list of what was said lately: ./with.sh 100 day 60 node heard.mjs <name>, with PORT from with.sh. Only what was said aloud, a line leads to its speaker, and one that the server takes down goes away. Screenshots in shots/.
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "heard", b = await launch();
let failed = 0;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };
const sizes = {wide: [1440, 900], low: [1280, 720], phone: [390, 664], small: [360, 640]};
// Who says the same again right away is listed once.
const spoken = () => { const after = new Map(); return park.data.speechIn("gate/1").filter(({kind}) => kind === "aloud").sort((a, b) => Date.parse(b.t) - Date.parse(a.t)).filter(({by, text}) => { const again = after.get(by) === text; after.set(by, text); return !again; }).map(({text}) => text).sort(); };
const covered = () => {
  const list = document.querySelector("#heard-list").getBoundingClientRect();
  return [...document.querySelectorAll(".world > header button, .zoom button, .heard h2 button")].filter((one) => { const r = one.getBoundingClientRect(); return r.width && r.left < list.right && list.left < r.right && r.top < list.bottom && list.top < r.bottom; }).map((one) => one.innerText);
};
await Promise.all(Object.entries(sizes).map(async ([size, [width, height]]) => {
  const phone = width < 600, g = await (await b.newContext({viewport: {width, height}, deviceScaleFactor: phone ? 2 : 1, hasTouch: phone, isMobile: phone})).newPage();
  g.on("pageerror", (e) => say(false, size, e.message));
  await g.addInitScript(() => localStorage.setItem("octopark-met", "yes"));
  await g.goto(`http://127.0.0.1:${process.env.PORT}/?island=gate&zone=1`);
  await g.waitForFunction("window.park?.drawn.residents > 0 && !park.sprites.working && !park.art.loading");
  await g.waitForFunction(() => park.data.speechIn("gate/1").some(({kind}) => kind === "aloud"), null, {timeout: 20000});
  const toggle = g.locator(".heard h2 button");
  say(await g.locator(".heard h2 em").count() === 1, size, "a mark tells of something new");
  await g.screenshot({path: `shots/${name}-${size}.png`});
  await toggle.click();
  const listed = await g.evaluate(() => [...document.querySelectorAll("#heard-list li span")].map((one) => one.textContent).sort()), aloud = await g.evaluate(spoken);
  say(listed.length > 0 && JSON.stringify(listed) === JSON.stringify(aloud), size, `lists ${listed.length} of ${aloud.length} said aloud`);
  const box = await g.locator("#heard-list").boundingBox(), over = await g.evaluate(covered);
  say(box.x >= 0 && box.y >= 0 && box.x + box.width <= width && box.y + box.height <= height && !over.length, size, "the list is on the screen and covers no button", JSON.stringify(box), over.join(" "));
  await g.screenshot({path: `shots/${name}-${size}-open.png`});
  await g.locator("#heard-list li button").first().click();
  await g.waitForTimeout(1800);
  const found = await g.evaluate(() => { const one = park.drawn.spots.find(({id}) => id === park.chosen); return {level: park.level, chosen: park.chosen, x: one?.x, y: one?.y}; });
  say(found.level === "cell" && (!found.chosen || found.x > 0 && found.x < width && found.y > 0 && found.y < height), size, "a line leads to its speaker:", JSON.stringify(found));
  await g.screenshot({path: `shots/${name}-${size}-gone-to.png`});
  if (await toggle.getAttribute("aria-expanded") !== "true") await toggle.click();
  await g.route(/\/api\/islands\/gate\/1/, async (route) => { const answer = await route.fetch(); await route.fulfill({json: {...await answer.json(), speech: []}}); });
  const from = Date.now();
  const quiet = await g.waitForFunction(() => !document.querySelector("#heard-list li span"), null, {timeout: 8000}).then(() => true, () => false);
  say(quiet, size, `what is taken down leaves the list after ${((Date.now() - from) / 1000).toFixed(1)} s`);
}));
await b.close();
process.exit(failed ? 1 : 0);
