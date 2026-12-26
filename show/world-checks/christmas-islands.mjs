// Every island in its Christmas dress: node christmas-islands.mjs <name> <wide|phone> <island...>, with PORT from with.sh and CHRISTMAS=1. Of each the island page and the grid world.
import {launch} from "./browser.mjs";
const [name, size, ...islands] = process.argv.slice(2), b = await launch(), at = `http://127.0.0.1:${process.env.PORT}`;
const options = {wide: {viewport: {width: 1440, height: 900}}, phone: {viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true}}[size];
const c = await b.newContext(options);
const open = async (path, shot, ready) => {
  const g = await c.newPage();
  g.on("pageerror", (e) => console.log("NOT OK", shot, e.message));
  g.on("response", (r) => { if (r.status() >= 400 && !r.url().includes("/api/viewer")) console.log("NOT OK", shot, r.status(), r.url()); });
  await g.goto(at + path); await g.waitForTimeout(3000); await ready?.(g); await g.waitForTimeout(4500);
  await g.screenshot({path: `shots/${name}-${shot}-${size}.png`});
  if (shot === `grid-${islands[0]}`) {
    const box = await g.locator("button.sound").boundingBox(), over = await g.evaluate(() => { const r = document.querySelector("button.sound").getBoundingClientRect(), hit = document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2); return Boolean(hit?.closest("button.sound")); });
    console.log(size, "sound button", JSON.stringify(box), over ? "can be pressed" : "NOT OK, covered");
  }
  await g.close();
};
await Promise.all(islands.flatMap((id) => [open(`/island/${id}`, `island-${id}`), open("/grid.html", `grid-${id}`, (g) => g.evaluate((id) => grid.go(id, false), id))]));
await b.close();
