// Boats of the grid world: node boats.mjs <file.html or address> <name>. Follows people from the pier over the sea to the other island: they are in sight all the time and never jump.
import {launch} from "./browser.mjs";
const [file, name = "boats"] = process.argv.slice(2), b = await launch();
let failed = 0;
const check = (ok, what) => { console.log(ok ? "ok" : "NOT OK", what); if (!ok) failed++; };
await Promise.all(Object.entries({wide: {viewport: {width: 1440, height: 900}}, phone: {viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true}}).map(async ([size, options]) => {
  const kind = `${name}-${size}`, g = await (await b.newContext(options)).newPage();
  g.on("pageerror", (e) => check(false, `${kind}: ${e.message}`));
  await g.goto(file.startsWith("http") ? file : `file://${file}`);
  await g.waitForFunction("window.grid?.camera");
  await g.evaluate(() => grid.whole());
  // Somebody who has boarded on the server, but not here yet.
  const who = await g.waitForFunction(() => { const now = grid.feed.now(); for (const {land, zone} of grid.zones) for (const boat of grid.boats.leaving(`${land.id}/${zone}`, now)) if (boat.leave - now > 1500) return boat.people[0].id; }, null, {timeout: 90000}).then((one) => one.jsonValue());
  await g.evaluate((id) => {
    grid.choose(id, true); window.log = [];
    const look = () => { const spot = grid.spots.find((one) => one.id === id), {x, y, k} = grid.camera, {w, h} = grid.view; log.push({now: grid.feed.now(), there: Boolean(grid.sailing || grid.picked), boat: grid.sailing ? grid.sailing.to : null, at: spot ? [x + (spot.x - w / 2) / k, y + (spot.y - h / 2) / k] : null}); requestAnimationFrame(look); };
    look();
  }, who);
  await g.waitForFunction("log.some(({boat}) => boat)", null, {timeout: 15000});
  await g.evaluate(() => { grid.camera = {...grid.camera, k: 16}; });
  await g.waitForTimeout(3000);
  const told = await g.locator(".person").innerText();
  check(told.includes("正在坐船"), `${kind}: the window tells it: ${told.replace(/\n/g, " ").slice(0, 60)}`);
  await g.screenshot({path: `shots/${kind}-sea.png`});
  await g.evaluate(() => { grid.whole(); }); await g.waitForTimeout(900);
  await g.screenshot({path: `shots/${kind}-world.png`});
  await g.evaluate((id) => grid.choose(id, true), who);
  await g.waitForFunction("log.some(({boat}) => boat) && !log.at(-1).boat", null, {timeout: 25000});
  await g.waitForTimeout(2500);
  const log = await g.evaluate(() => window.log), gone = log.filter(({there}) => !there).length, out = log.filter(({there, at}) => there && !at).length;
  let jump = 0, when = "";
  for (let n = 1; n < log.length; n++) if (log[n].at && log[n - 1].at) { const far = Math.hypot(log[n].at[0] - log[n - 1].at[0], log[n].at[1] - log[n - 1].at[1]) - (log[n].now - log[n - 1].now) / 1000 * 25; if (far > jump) { jump = far; when = `${log[n - 1].boat ?? "land"} to ${log[n].boat ?? "land"}`; } }
  check(!gone, `${kind}: in the world in all but ${gone} of ${log.length} frames, and beside the screen in ${out} while the camera catches up`);
  // From the pier to the boat beside it is a step of some tiles.
  check(jump < 12, `${kind}: the longest step is ${jump.toFixed(1)} tiles, ${when}`);
}));
await b.close();
process.exitCode = failed ? 1 : 0;
