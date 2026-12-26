// Residents on every island in sight, and ten in one cell: CROWD=snow/snowmen STAFF=snow ./with.sh 100 day 60 node crowd.mjs <name>, with PORT from with.sh. Drags from the gate halfway to the next island by mouse and counts who is drawn on both; then the crowd by the snowmen, and on a phone each of the front row chosen in turn. Screenshots in shots/.
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "crowd", b = await launch();
const phone = {viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true};
let failed = 0;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };
const open = async (size, options, place) => {
  const g = await (await b.newContext(options)).newPage();
  g.on("pageerror", (e) => say(false, size, e.message));
  await g.addInitScript(() => localStorage.setItem("octopark-met", "yes"));
  await g.goto(`http://127.0.0.1:${process.env.PORT}/island/${place}`);
  await g.waitForFunction("window.park?.drawn.residents > 0 && !park.flying && !park.sprites.working && !park.art.loading", null, {timeout: 25000});
  await g.waitForTimeout(1000);
  return g;
};
const seen = () => ({focus: park.focus.island, here: park.drawn.spots.length, others: Object.fromEntries(park.drawn.others), read: park.data.wanted});
// Everybody's place on the gate, by resident and cell.
const seats = () => [...park.crowds.placesOn("gate")?.held ?? []].map(([key, {seat}]) => [key, `${seat.x},${seat.y}`]);

const islands = async () => {
  const g = await open("wide", {viewport: {width: 1440, height: 900}}, "gate");
  const drag = async (x, y) => { await g.mouse.move(720, 450); await g.mouse.down(); await g.mouse.move(720 - x / 2, 450 - y / 2); await g.mouse.move(720 - x, 450 - y); await g.mouse.up(); };
  // So many pixels until the camera is `share` of the way from the gate to the island on its right.
  const way = (share) => g.evaluate((share) => {
    const {sites} = park.park, gate = sites.find(({id}) => id === "gate"), next = sites.filter(({id, y, x}) => id !== "gate" && Math.abs(y - gate.y) < 200 && x > gate.x).sort((a, b) => a.x - b.x)[0], {x, k} = park.camera;
    return {next: next.id, dx: (gate.x + (next.x - gate.x) * share - x) * k};
  }, share);
  const to = async (share) => { for (let n = 0; n < 8; n++) { const {dx} = await way(share); if (Math.abs(dx) < 2) break; await drag(Math.max(-550, Math.min(550, dx)), 0); } };
  const alone = await g.evaluate(seen), {next} = await way(0.5);
  say(alone.here > 0 && alone.read.length === 1, "at the gate", JSON.stringify(alone));
  await to(0.45);
  await g.waitForFunction((next) => park.drawn.others.get(next) > 0, next, {timeout: 5000}).catch(() => {});
  const [half, before] = [await g.evaluate(seen), await g.evaluate(seats)];
  say(half.focus === "gate" && half.here > 0 && half.others[next] > 0, `halfway to ${next}`, JSON.stringify(half));
  await g.screenshot({path: `shots/${name}-half.png`});
  await to(0.56); await g.waitForTimeout(150);
  const [over, after] = [await g.evaluate(seen), new Map(await g.evaluate(seats))];
  const moved = before.filter(([key, seat]) => after.has(key) && after.get(key) !== seat);
  say(over.focus === next && over.here > 0 && over.others.gate > 0, `${next} in focus`, JSON.stringify(over));
  say(after.size > 0 && !moved.length, `${moved.length} of ${before.length} at the gate changed places with the focus`);
  await g.screenshot({path: `shots/${name}-over.png`});
  await to(1.05); await g.waitForTimeout(150);
  const gone = await g.evaluate(seen);
  say(gone.here > 0 && !gone.read.some((key) => key.startsWith("gate/")), `at ${next} the gate is not read any more`, JSON.stringify(gone));
  await g.evaluate(() => park.go({})); await g.waitForFunction("!park.flying && park.level === 'park'"); await g.waitForTimeout(150);
  say(await g.evaluate(() => !park.data.wanted.length && !park.drawn.spots.length), "the whole park reads no zone");
  await g.close();
};

const crowd = async (size, options) => {
  const g = await open(size, options, "snow/snowmen");
  const found = await g.evaluate(() => {
    const here = park.drawn.spots.filter(({cell, walks}) => cell === "snowmen" && !walks), named = new Set(park.drawn.tags.map(({id}) => id)), hit = (a, b) => Math.max(0, Math.min(a.x + a.w, b.x + b.w) - Math.max(a.x, b.x)) * Math.max(0, Math.min(a.y + a.h, b.y + b.h) - Math.max(a.y, b.y));
    const faces = here.map(({x, y, size}) => ({x: x - size * .2, y: y - size * .79, w: size * .4, h: size * .32}));
    const {camera: {x, y, k}, view} = park, site = park.site("snow"), u = site.s * .42 * k, cell = park.data.islands.find(({id}) => id === "snow").cells.find(({id}) => id === "snowmen");
    const at = [(site.x - x) * k + view.w / 2 + (cell.col - site.cols / 2 + .5) * 425 * u, (site.y + 70 * site.s - y) * k + view.h / 2 + (cell.row - site.rows + 1) * 235 * u];
    const {x: left, y: top, width, height} = document.querySelector('.marks [data-cell="snowmen"]').getBoundingClientRect(), label = {x: left, y: top, w: width, h: height}, small = park.art.smallOf("snow", "snowmen").map(([left, top, w, h]) => ({x: at[0] + left * u, y: at[1] + top * u, w: w * u, h: h * u}));
    return {here: here.length, unnamed: here.filter(({id}) => !named.has(id)).length, hidden: faces.flatMap((a, n) => faces.slice(n + 1).filter((other) => hit(a, other) > a.w * a.h * .25)).length, staff: park.drawn.tags.filter(({name}) => /^(警察|檢察官|法官|碼頭接待|夜間管家)・/.test(name)).length, small: small.map((one) => Math.round(hit(one, label) / one.w / one.h * 100))};
  });
  await g.screenshot({path: `shots/${name}-${size}.png`});
  say(found.here >= 10 && !found.unnamed && !found.hidden && found.staff >= 6, size, "by the snowmen:", JSON.stringify(found));
  say(found.small.every((part) => part < 10), size, `the name of the square covers ${found.small.join("% and ")}% of the small snowmen`);
  if (size === "phone") for (const id of await g.evaluate(() => park.drawn.spots.filter(({cell, walks}) => cell === "snowmen" && !walks).sort((a, b) => b.y - a.y).slice(0, 4).map(({id}) => id))) {
    await g.evaluate((id) => { park.chosen = id; park.dirty = true; park.told(); }, id);
    await g.waitForTimeout(1500);
    const {foot, head, text, top} = await g.evaluate((id) => { const spot = park.drawn.spots.find((one) => one.id === id), tag = park.drawn.tags.find((one) => one.id === id); return {foot: tag ? Math.max(spot.y, tag.y + tag.h) : Infinity, head: spot.y - spot.size * .8, text: document.querySelector(".world > aside").getBoundingClientRect().top, top: document.querySelector("header").getBoundingClientRect().bottom}; }, id);
    say(foot <= text && head >= top, size, `${id} is seen from ${Math.round(head)} to ${Math.round(foot)}, between ${Math.round(top)} and the text at ${Math.round(text)}`);
    await g.screenshot({path: `shots/${name}-${size}-${id}.png`});
  }
  await g.close();
};
await Promise.all([islands(), crowd("wide", {viewport: {width: 1440, height: 900}}), crowd("phone", phone)]);
await b.close();
process.exit(failed ? 1 : 0);
