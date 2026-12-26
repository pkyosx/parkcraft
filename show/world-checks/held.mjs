// What residents hold: HOLDING=gate/plaza ./with.sh 150 day 70 node held.mjs <name>, with PORT from with.sh. Screenshots in shots/ of the island and of the two cells where they are. Every picture has to be drawn, nobody else may be drawn with one, and without motion nothing may move.
import {readdirSync} from "node:fs";
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "held", [island, first] = process.env.HOLDING.split("/"), b = await launch();
const codes = readdirSync(new URL("../../web/art/held", import.meta.url)).filter((file) => file.endsWith(".svg")).map((file) => file.slice(0, -4));
const phone = {viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true};
let failed = 0;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };
// What is drawn in one picture, and where on the screen.
const drawn = () => {
  const {things} = park.sprites, was = things.draw, list = [];
  things.draw = (c, item, at, ...rest) => { const {a, b, c: k, d, e, f} = c.getTransform(), done = was.call(things, c, item, at, ...rest); if (done) list.push([item, Math.round(a * at[0] + k * at[1] + e), Math.round(b * at[0] + d * at[1] + f)]); return done; };
  park.dirty = true; park.frame(); things.draw = was;
  return list;
};
await Promise.all(Object.entries({wide: {viewport: {width: 1440, height: 900}}, phone, calm: {...phone, reducedMotion: "reduce"}}).map(async ([size, options]) => {
  const g = await (await b.newContext(options)).newPage(), asked = new Set(), seen = new Set();
  g.on("pageerror", (e) => say(false, size, e.message));
  g.on("request", (r) => { const [, item] = /\/art\/held\/(.+)\.svg/.exec(r.url()) ?? []; if (item) asked.add(item); });
  g.on("response", (r) => { if (r.status() >= 400 && !r.url().endsWith("/api/viewer")) say(false, size, r.status(), r.url()); });
  await g.addInitScript(() => localStorage.setItem("octopark-met", "yes"));
  await g.goto(`http://127.0.0.1:${process.env.PORT}/island/${island}`);
  await g.waitForFunction("window.park?.drawn.residents > 0 && !park.flying && !park.sprites.working && !park.art.loading", null, {timeout: 25000});
  const cells = await g.evaluate(([island, first]) => [first, ...new Set([...park.data.people.get(`${island}/1`).values()].filter(({holding}) => holding.length).map(({track}) => track.at(-1).cell).filter((cell) => cell !== first))], [island, first]);
  for (const cell of [null, ...cells]) {
    if (cell) await g.evaluate(([island, cell]) => park.go({island, zone: 1, cell}), [island, cell]);
    await g.waitForTimeout(3000);
    const list = await g.evaluate(drawn), items = list.map(([item]) => item), twice = items.filter((item, n) => items.indexOf(item) !== n);
    items.forEach((item) => seen.add(item));
    say(items.length && !twice.length, size, cell ?? island, `${items.length} drawn`, twice.length ? `more than once: ${twice.join(" ")}` : "");
    await g.screenshot({path: `shots/${name}-${size}-${cell ?? island}.png`});
    if (size !== "calm") continue;
    await g.waitForTimeout(1500);
    // The last one goes from cell to cell.
    const rest = (all) => JSON.stringify(all.filter(([item]) => item !== codes.at(-1)));
    say(rest(list) === rest(await g.evaluate(drawn)), size, cell ?? island, "nothing moves");
  }
  const missing = codes.filter((item) => !seen.has(item)), unknown = [...asked].filter((item) => !codes.includes(item));
  say(!missing.length, size, `${seen.size} of ${codes.length} things drawn`, missing.join(" "));
  say(!unknown.length, size, "asks only for pictures that are there", unknown.join(" "));
}));
await b.close();
process.exit(failed ? 1 : 0);
