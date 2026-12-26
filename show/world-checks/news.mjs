// The news stand at the wall of the gate: PRESS=1 CROWD=gate/wall ./with.sh 120 day 60 node news.mjs <name>, with PORT from with.sh. An editor and two reporters have the places before the stand, ten others have none of them, and the text beside the map says what the press does. Screenshots in shots/, wide, on a phone and without motion.
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "news", b = await launch(), phone = {viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true};
let failed = 0;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };
await Promise.all(Object.entries({wide: {viewport: {width: 1440, height: 900}}, phone, calm: {...phone, reducedMotion: "reduce"}}).map(async ([size, options]) => {
  const g = await (await b.newContext(options)).newPage();
  g.on("pageerror", (e) => say(false, size, e.message));
  await g.addInitScript(() => localStorage.setItem("octopark-met", "yes"));
  await g.goto(`http://127.0.0.1:${process.env.PORT}/?island=gate&zone=1&cell=wall`);
  await g.waitForFunction("window.park?.drawn.residents > 0 && !park.flying && !park.sprites.working && !park.art.loading", null, {timeout: 25000});
  await g.waitForTimeout(1000);
  const all = await g.evaluate(() => {
    const people = park.data.people.get("gate/1"), drawn = new Set(park.drawn.spots.map(({id}) => id));
    return [...park.crowds.placesOn("gate").held].filter(([key]) => key.endsWith("|wall")).map(([key, {seat}]) => ({id: key.split("|")[0], seat})).filter(({id}) => people.has(id) && drawn.has(id)).map(({id, seat}) => ({id, press: people.get(id).press, kind: seat.kind, at: `${seat.x},${seat.y}`}));
  });
  await g.screenshot({path: `shots/${name}-${size}.png`});
  const press = all.filter((one) => one.press), others = all.filter((one) => !one.press);
  say(press.length === 3 && press.every(({press, kind}) => kind === (press === "editor" ? "editor" : "press")), size, "the press has its places:", press.map(({press, at}) => `${press} ${at}`).join(" "));
  say(others.length >= 10 && others.every(({kind}) => kind === "stand"), size, `${others.length} others stand elsewhere`);
  say(new Set(all.map(({at}) => at)).size === all.length, size, "nobody has the place of somebody else");
  for (const [who, title] of [...press.map(({id, press}) => [id, press === "editor" ? "主編" : "記者"])]) {
    await g.evaluate((id) => { park.chosen = id; park.told(); }, who);
    const text = await g.locator(".picked").textContent({timeout: 5000}).catch(() => "");
    say(text.includes(`${title} ·`) && !text.includes("AI ·"), size, text);
    say(await g.evaluate((id) => park.drawn.tags.filter((tag) => tag.id === id).every(({name}) => name === park.data.people.get("gate/1").get(id).name), who), size, "the name has no title in front");
    if (title === "主編") { await g.waitForTimeout(1200); await g.screenshot({path: `shots/${name}-${size}-editor.png`}); }
  }
  await g.evaluate(() => { park.chosen = null; park.go({island: "gate", zone: 1}); }); await g.waitForTimeout(2000);
  await g.screenshot({path: `shots/${name}-${size}-island.png`});
}));
await b.close();
process.exit(failed ? 1 : 0);
