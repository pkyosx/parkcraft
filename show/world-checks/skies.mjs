// The sky changes while somebody watches: node skies.mjs <name>, with PORT from with.sh. The islands stay in sight until those of the new sky are there, the old pictures are let go, and the page tells the time that the server has. Screenshots in shots/.
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "skies", b = await launch();
let failed = 0;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };
const phone = {viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true};
await Promise.all(Object.entries({wide: {viewport: {width: 1440, height: 900}}, phone, calm: {...phone, reducedMotion: "reduce"}}).map(async ([size, options]) => {
  const g = await (await b.newContext(options)).newPage();
  let told = {sky: "day", park: {clock: "", day_minutes: 240, shift_minutes: 120}}, slow = 0;
  g.on("pageerror", (e) => say(false, size, e.message));
  await g.route("**/api/islands", async (route) => { const answer = await route.fetch(); await route.fulfill({response: answer, json: {...await answer.json(), ...told}}); });
  await g.route("**/art/**", async (route) => { if (slow) await new Promise((done) => setTimeout(done, slow)); await route.continue(); });
  await g.addInitScript(() => localStorage.setItem("octopark-met", "yes"));
  await g.goto(`http://127.0.0.1:${process.env.PORT}/?island=gate`);
  await g.waitForFunction("window.park?.drawn.residents > 0 && !park.flying && !park.art.loading", null, {timeout: 25000});
  const line = () => g.locator(".world > header [role=status]").first().innerText();
  for (const [sky, minutes, word] of [["dusk", 240, "傍晚"], ["night", 240, "夜晚"], ["day", 1440, "白天"]]) {
    slow = 900; told = {sky, park: {clock: "", day_minutes: minutes, shift_minutes: minutes === 1440 ? 0 : 120}};
    await g.evaluate(() => { window.gaps = 0; window.watch = setInterval(() => { if (!park.drawn.residents) window.gaps++; }, 16); });
    const came = await g.waitForFunction((sky) => park.art.sky === sky && !park.art.loading, sky, {timeout: 12000}).then(() => true, () => false);
    await g.waitForTimeout(600);
    const {gaps, old} = await g.evaluate((sky) => { clearInterval(window.watch); return {gaps: window.gaps, old: [...park.art.pictures.keys()].filter((url) => /-(day|dusk|night)\.svg/.test(url) && !url.includes(`-${sky}.svg`)).length}; }, sky);
    const text = (await line()).replace(/\s/g, "");
    say(came && !gaps && !old, size, sky, `the island was away ${gaps} times, ${old} old pictures left`);
    say(text.includes(word) && /台灣(時間)?\d\d:\d\d/.test(text) && text.includes("樂園") === (minutes !== 1440), size, sky, text);
    const {right, parts} = await g.evaluate(() => ({right: Math.max(...[...document.querySelectorAll(".world > header .count, .world > header .count p, .world > header .count span")].map((e) => e.getBoundingClientRect().right)), parts: document.querySelectorAll(".world > header .count span").length}));
    say(parts > 3 && right <= options.viewport.width, size, sky, `the line at the top ends at ${Math.round(right)} of ${options.viewport.width}`);
    await g.screenshot({path: `shots/${name}-${size}-${sky}.png`});
  }
}));
await b.close(); process.exit(failed ? 1 : 0);
