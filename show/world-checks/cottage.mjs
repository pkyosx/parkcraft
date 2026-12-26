// HELD=detained,credentials,intrusion@ FREE=25 ./with.sh 60 night 70 node cottage.mjs <name>: those who are kept in the cottage, on the island, close by, in the list and in the search, and the first one on the way out. Screenshots in shots/.
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "cottage", b = await launch(), at = `http://127.0.0.1:${process.env.PORT}`;
const held = (process.env.HELD ?? "").split(",").filter(Boolean), count = held.length, guilty = held.filter((one) => one !== "detained").length;
let failed = 0;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };
await Promise.all(Object.entries({wide: [1440, 900], phone: [390, 664]}).map(async ([size, [width, height]]) => {
  const phone = width < 600, g = await (await b.newContext({viewport: {width, height}, deviceScaleFactor: phone ? 2 : 1, hasTouch: phone, isMobile: phone})).newPage();
  g.on("pageerror", (e) => say(false, size, e.message)); await g.addInitScript(() => localStorage.setItem("octopark-met", "yes"));
  const shot = (what) => g.screenshot({path: `shots/${name}-${size}-${what}.png`});
  const ready = () => g.waitForFunction("window.park?.drawn.residents > 0 && !park.sprites.working && !park.art.loading", null, {timeout: 25000}).then(() => g.waitForTimeout(600));
  await g.goto(`${at}/?island=gate`); await ready(); await shot("island");
  await g.goto(`${at}/?island=gate&cell=jail`); await ready(); await shot("cell");
  const seen = await g.evaluate(() => { const kept = new Set([...park.feed.everybody("gate/1").values()].filter(({held}) => held).map(({id}) => id)); return {kept: kept.size, spots: park.drawn.spots.filter(({id}) => kept.has(id)).map(({x, y}) => [Math.round(x), Math.round(y)]), tags: park.drawn.tags.filter(({id}) => kept.has(id)).map(({name, below}) => `${name}｜${below}`), hidden: [...park.drawn.hidden]}; });
  say(seen.kept === count && seen.spots.length === Math.min(count, 3), size, "they are at the window:", JSON.stringify(seen));
  say(seen.tags.length === seen.spots.length, size, "each has a label");
  say(seen.tags.filter((one) => one === "調查中｜null").length === Math.min(3, held.filter((one) => one === "detained").length), size, "whoever has no verdict is not named");
  say(await g.evaluate(() => { const kept = park.drawn.spots.filter(({cell, walks}) => cell === "jail" && !walks), names = park.drawn.tags.filter(({id}) => kept.some((one) => one.id === id)); return [...kept].sort((a, b) => a.x - b.x).map(({id}) => id).join() === [...names].sort((a, b) => a.y - b.y).map(({id}) => id).join(); }), size, "the names are in the order of the faces");
  const list = await g.locator("aside li").allInnerTexts(); say(list.filter((one) => /調查中|違反園規/.test(one)).length === count, size, "the list:", list.join(" / ").replaceAll("\n", " "));
  if (seen.spots.length) { const {x, y} = await g.evaluate(() => { const [one] = park.drawn.spots.filter(({cell}) => cell === "jail"), box = park.canvas.getBoundingClientRect(); return {x: box.x + one.x, y: box.y + one.y - one.size * 0.55}; }); await g.mouse.click(x, y); await g.waitForTimeout(300); say(await g.locator("aside .picked").count() === 1, size, "a press on the window tells:", (await g.locator("aside .picked").innerText().catch(() => "")).replaceAll("\n", " ")); await shot("picked"); }
  await g.getByRole("button", {name: "找 AI"}).click(); const found = await g.locator("#find-list li").allInnerTexts(); say(found.filter((one) => /違反園規/.test(one)).length === guilty && !found.some((one) => /調查中|一位 AI/.test(one)), size, "the search has those with a verdict, and nobody else who is held"); await g.keyboard.press("Escape");
  if (process.env.FREE) {
    const out = await g.waitForFunction((count) => [...park.feed.everybody("gate/1").values()].filter(({held}) => held).length === count - 1, count, {timeout: 45000}).then(() => true, () => false);
    await g.waitForTimeout(5500); await shot("out"); const now = await g.evaluate(() => park.drawn.spots.filter(({walks}) => walks).length);
    say(out && now > 0, size, "the one who is let out walks away");
  }
  await g.close();
}));
await b.close(); process.exit(failed ? 1 : 0);
