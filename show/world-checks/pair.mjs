// Residents who do something together, on phones: PAIR=<island>/<cell>/<act>[/sit],... node pair.mjs <name>
import {launch} from "./browser.mjs";
const [name] = process.argv.slice(2);
const b = await launch();
const look = async (pair, [width, height]) => {
  const [island, cell] = pair.split("/");
  const g = await (await b.newContext({viewport: {width, height}, deviceScaleFactor: 2, hasTouch: true, isMobile: true})).newPage();
  g.on("pageerror", (e) => console.log("error", e.message));
  await g.goto(`http://127.0.0.1:${process.env.PORT}/island/${island}/${cell}`);
  await g.waitForFunction("window.park?.camera && !park.flying && !park.art.loading && park.drawn.spots.filter(({acts}) => acts).length >= 2 && park.drawn.bubbles.some(({by}) => !by)", null, {timeout: 40000});
  // Names move at most every 700 ms.
  await g.waitForTimeout(3000);
  await g.waitForFunction(() => { const on = park.drawn.bubbles.some(({by}) => !by); window.since = on ? window.since ?? Date.now() : undefined; return on && Date.now() - window.since > 1500; }, null, {timeout: 20000});
  // The edge of the caption, 4 pixels wide, may be touched.
  const covered = () => g.evaluate(() => {
    const boxes = [...document.querySelectorAll(".marks > button:not(.crowded)")].map((e) => ({what: e.textContent, r: e.getBoundingClientRect()}));
    boxes.push({what: "header", r: document.querySelector("header .count").getBoundingClientRect()}, {what: "text", r: document.querySelector("aside").getBoundingClientRect()});
    const meets = (r, x, y, w, h) => r.x < x + w && x < r.right && r.y < y + h && y < r.bottom;
    const people = park.drawn.spots.filter(({acts}) => acts).flatMap(({x, y, size}) => boxes.filter(({r}) => meets(r, x - size * 0.15, y - size * 0.75, size * 0.3, size * 0.7)).map(({what}) => `${what} covers somebody`));
    const said = park.drawn.bubbles.filter(({by}) => !by).flatMap(({x, y, w, h}) => [...boxes, ...park.drawn.bubbles.filter(({by}) => by).map((one) => ({what: "speech", r: {x: one.x, y: one.y, right: one.x + one.w, bottom: one.y + one.h}}))].filter(({r}) => meets(r, x + 4, y + 4, w - 8, h - 8)).map(({what}) => `${what} covers what they do`));
    return [...people, ...said];
  });
  // A caption that moves out of somebody's way may be under a name until the names are placed again.
  const first = await covered();
  await g.waitForTimeout(900);
  const later = await covered(), hidden = first.filter((what) => later.includes(what));
  await g.screenshot({path: `shots/${name}-${cell}-${width}x${height}.png`});
  console.log(cell, `${width}x${height}`, hidden.length ? hidden : "ok");
  if (hidden.length) process.exitCode = 1;
  await g.close();
};
// One cell after the other, its sizes at once.
for (const pair of process.env.PAIR.split(",")) await Promise.all([[390, 664], [360, 640], [390, 844]].map((size) => look(pair, size)));
await b.close();
