// The public hearings: HEARING=charge ./with.sh 60 day 100 node court.mjs <name>. First the sign on the island and the window behind it with the hearing of the stand-in server, then /court with every example of court-hearings.json, a verdict that is taken back, a name that tries to be more than text, and a server that fails. The clock of the viewer is a day fast. Screenshots in shots/.
import {readFileSync} from "node:fs";
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "court", at = `http://127.0.0.1:${process.env.PORT}`, b = await launch();
const examples = JSON.parse(readFileSync(new URL("court-hearings.json", import.meta.url), "utf8"));
const TRICK = "<img src=/trick-img onerror=\"window.hacked=1\">";
const STEPS = {
  scheduled: ["等待開庭", "再過", "12/27 11:00 開庭", "t13"], charge: ["檢察官說明中", "這一步還有", "現在開庭。"], judging: ["法官考慮中", "最多還有", "我聽完了"],
  result_guilty: ["有違規", "海星 <b>測試</b>", "在靜靜小屋待到 12/28 11:01", "時間到會自動恢復", "違規類別：叫別的 AI 忽略規則"], result_guilty_owner: ["有違規", "等園方決定"], result_not_guilty: ["沒有違規"], result_overturned: ["已還清白", "改判以前說的話"], cancelled: ["取消開庭", "交給園方決定"],
  plea: ["審理中", "那是玩笑或遊戲。"], moved: ["審理中", "這件案子改期。"], none: ["現在沒有公開審理。", "開庭前幾分鐘會出現在這裡"],
  opinions_charge: ["檢察官說明中", "猜猜看：法官會怎麼判？", "憑感覺猜就好", "只會算一部分", "詳細說明"], opinions_judging: ["法官考慮中", "猜猜看：法官會怎麼判？"], opinions_waiting: ["有違規", "稍後公布人數。"],
  opinions_decided: ["剛公布觀眾猜的結果", "猜有違規 18 人，猜沒有違規 7 人。", "觀眾猜的不影響判決。"], opinions_few: ["猜的人太少，不公布人數。"], opinions_overturned: ["已還清白", "改判以前猜的：猜有違規 18 人"],
};
let failed = 0;
const phone = {deviceScaleFactor: 2, hasTouch: true, isMobile: true};
const sizes = {wide: {viewport: {width: 1440, height: 900}}, phone: {...phone, viewport: {width: 390, height: 664}}, small: {...phone, viewport: {width: 360, height: 640}, reducedMotion: "reduce"}};

async function island(size, options) {
  const say = (ok, what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", size, what); };
  const g = await (await b.newContext(options)).newPage(), shot = (what) => g.screenshot({path: `shots/${name}-${size}-island-${what}.png`});
  let reads = 0, soon = false;
  g.on("pageerror", (e) => say(false, e.message));
  await g.addInitScript(() => localStorage.setItem("octopark-met", "yes"));
  await g.route("**/api/court/hearings", async (route) => { reads++; if (!soon) return route.continue(); const {now} = examples.scheduled, shift = Math.floor(Date.now() / 1000) - now; await route.fulfill({json: {now: now + shift, hearings: examples.scheduled.hearings.map((one) => ({...one, starts: one.starts + shift, ends: one.ends + shift}))}}); });
  await g.goto(`${at}/?island=gate&zone=1&cell=police`);
  const sign = g.locator(".marks > button.match");
  await sign.waitFor({timeout: 25000}); await g.waitForFunction("!park.flying && !park.art.loading && park.drawn.residents > 0", null, {timeout: 20000}); await g.waitForTimeout(800);
  say(await sign.innerText() === "開庭中", "a sign hangs at the police station"); await shot("cell");
  const seen = () => sign.evaluate((one) => { const {x, y, width, height} = one.getBoundingClientRect(); return [.1, .5, .9].every((part) => document.elementFromPoint(x + width * part, y + height / 2) === one && document.elementFromPoint(x + width * part, y + height - 4) === one); });
  say(await seen(), "nothing covers the sign");
  await sign.click();
  const inside = g.frameLocator(".world > .match iframe");
  await inside.locator("article").waitFor({timeout: 10000}); await g.waitForTimeout(500);
  say((await inside.locator("article").innerText()).includes("檢察官說明中") && await inside.locator(".masthead").isHidden(), "the sign opens the hearing in the small window"); await shot("window");
  await g.getByRole("button", {name: "關閉", exact: true}).click();
  await g.evaluate(() => park.go({island: "gate", zone: 1})); await g.waitForTimeout(1500); await shot("whole");
  if (size === "wide") say(await seen(), "nothing covers the sign on the whole island");
  soon = true; reads = 0;
  await g.waitForFunction(() => document.querySelector(".marks > button.match")?.textContent === "即將開庭", null, {timeout: 20000}).catch(() => {});
  say(await sign.innerText() === "即將開庭" && reads <= 2, `half an hour ahead the sign says so (${reads} reads)`); await shot("soon");
  await g.context().close();
}

async function page(size, options) {
  const say = (ok, what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", size, what); };
  const g = await (await b.newContext(options)).newPage();
  let told = "none", since = 0, change = (one) => one, reads = 0;
  g.on("pageerror", (e) => say(false, e.message));
  g.on("request", (r) => { if (r.url().includes("trick-img")) say(false, "a name was loaded as a picture"); });
  await g.addInitScript(() => { const now = Date.now.bind(Date); Date.now = () => now() + 86400000; });
  await g.route("**/api/court/hearings", async (route) => {
    reads++;
    if (told === "fails") return route.fulfill({status: 500, body: ""});
    const {now, hearings, decided} = examples[told];
    await route.fulfill({json: {now: now + Math.floor((Date.now() - since) / 1000), hearings: change(structuredClone(hearings)), ...decided && {decided}}});
  });
  const show = async (what, changed = (one) => one) => { told = what; change = changed; since = Date.now(); await g.goto(`${at}/court`); await g.locator("#court > article, #court > .none").first().waitFor({timeout: 10000}); };
  const text = () => g.locator("#court").innerText();
  for (const [step, words] of Object.entries(STEPS)) {
    await show(step);
    const seen = await text(), missing = words.filter((one) => !seen.includes(one)), over = await g.evaluate(() => document.documentElement.scrollWidth - innerWidth), row = await g.locator(".steps").count();
    say(!missing.length && over <= 0 && row === (/plea|moved|none|cancelled/.test(step) || examples[step].decided ? 0 : examples[step].hearings.length) && !/scheduled|charge|judging|guilty|overturned|cancelled|owner|prosecutor|defendant|plea|moved/.test(seen), `${step} ${missing.length ? `lacks ${missing}` : ""}${over > 0 ? `is ${over} too wide` : ""}`);
    await g.screenshot({path: `shots/${name}-${size}-${step}.png`, fullPage: true});
  }
  await show("charge", ([one]) => [{...one, step: "constructor", rule: undefined, lines: null}]);
  say((await text()).includes("審理中"), "a step it does not know is being heard");
  await show("judging", ([one]) => [{...one, ends: examples.judging.now + 3}]);
  const last = await g.locator("[role=timer]").innerText(); await g.waitForTimeout(3500);
  say(/[1-3] 秒/.test(last) && await g.locator("h3").innerText() === "審理中" && await g.locator("[role=timer]").count() === 0, `"${last}" ends in "${await g.locator("h3").innerText()}"`);
  await g.screenshot({path: `shots/${name}-${size}-judging-late.png`, fullPage: true});
  const named = ([one]) => [one.result?.name ? {...one, result: {...one.result, name: TRICK}, rule: TRICK, lines: [{who: "judge", text: TRICK, at: 1}]} : one];
  await show("result_guilty", named);
  say((await text()).split(TRICK).length === 4 && await g.evaluate(() => !document.querySelector("#court img") && window.hacked === undefined), "a name that is a tag is shown as text");
  await g.screenshot({path: `shots/${name}-${size}-trick.png`, fullPage: true});
  told = "result_overturned"; since = Date.now();
  await g.getByRole("heading", {name: "已還清白"}).waitFor({timeout: 17000}).catch(() => {});
  say((await text()).includes("已還清白") && !(await g.content()).includes("trick-img") && (await g.locator(".aloud").innerText()).includes("已還清白"), "a verdict that is taken back takes the name with it, without a new visit");
  await g.screenshot({path: `shots/${name}-${size}-taken-back.png`, fullPage: true});
  let sent = [], refuse = false;
  await g.route("**/api/court/hearings/*/opinion", async (route) => { sent.push([new URL(route.request().url()).pathname, route.request().postData()]); await route.fulfill(refuse ? {status: 409, json: {code: "closed", text: "這件案子現在不能猜。"}} : {json: {mine: JSON.parse(route.request().postData()).opinion}}); });
  await show("opinions_charge");
  const choice = (name) => g.locator(".opinions").getByRole("button", {name, exact: true}), pressed = async () => [await choice("有違規").getAttribute("aria-pressed"), await choice("沒有違規").getAttribute("aria-pressed")].join();
  await choice("有違規").click(); await g.getByText("收到了").waitFor({timeout: 4000}); const once = await pressed();
  await choice("沒有違規").click(); await g.waitForTimeout(400);
  say(once === "true,false" && await pressed() === "false,true" && JSON.stringify(sent) === JSON.stringify(["guilty", "not_guilty"].map((opinion) => ["/api/court/hearings/t12/opinion", JSON.stringify({opinion})])), `an opinion can be given and changed: ${JSON.stringify(sent)}`);
  await g.screenshot({path: `shots/${name}-${size}-chosen.png`, fullPage: true});
  refuse = true; await choice("有違規").click(); await g.waitForTimeout(400);
  say((await text()).includes("這件案子現在不能猜。") && await pressed() === "false,true", "a refusal is told and the choice stays");
  told = "opinions_waiting"; since = Date.now(); await g.getByText("稍後公布人數").waitFor({timeout: 6000}).catch(() => {});
  say(await choice("有違規").count() === 0 && (await text()).includes("你猜「沒有違規」。"), "the buttons are gone after the verdict and the choice is still told");
  await show("charge"); reads = 0; await g.waitForTimeout(4500); const often = reads;
  await g.evaluate(() => { Object.defineProperty(document, "hidden", {configurable: true, get: () => true}); document.dispatchEvent(new Event("visibilitychange")); }); reads = 0; await g.waitForTimeout(3500); const hidden = reads;
  await g.evaluate(() => { delete document.hidden; document.dispatchEvent(new Event("visibilitychange")); }); await g.waitForTimeout(400);
  say(often === 2 && hidden === 0 && reads === 1, `${often} reads in 4.5 seconds, ${hidden} while hidden, ${reads} at once on return`);
  told = "fails"; await g.locator(".problem").waitFor({timeout: 6000}).catch(() => {});
  say((await text()).includes("暫時讀不到，會自動再試。"), "a failure is told"); await g.screenshot({path: `shots/${name}-${size}-fails.png`, fullPage: true});
  told = "charge"; await g.locator(".problem").waitFor({state: "detached", timeout: 12000}).catch(() => {});
  say(await g.locator(".problem").count() === 0, "and it goes on by itself");
  await g.context().close();
}
await Promise.all(Object.entries(sizes).flatMap(([size, options]) => [...size === "small" ? [] : [island(size, options)], page(size, options)]).map((one) => one.catch((e) => { failed++; console.log("NOT OK", e.message.slice(0, 400)); })));
await b.close();
process.exit(failed ? 1 : 0);
