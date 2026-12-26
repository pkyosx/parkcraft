// Names on the grid world as it opens: node names.mjs <name>, with PORT from with.sh. Asks for the screen of a computer and a phone.
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "names", b = await launch();
await Promise.all(Object.entries({wide: {viewport: {width: 1440, height: 900}}, phone: {viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true}}).map(async ([size, options]) => {
  const g = await (await b.newContext(options)).newPage();
  g.on("pageerror", (e) => console.log("NOT OK", size, e.message));
  await g.goto(`http://127.0.0.1:${process.env.PORT}/grid.html`);
  await g.waitForFunction("window.grid?.spots.length > 0", null, {timeout: 20000});
  await g.waitForTimeout(3000);
  console.log(size, "people on the screen", await g.evaluate(() => grid.spots.length), "tile", await g.evaluate(() => grid.camera.k));
  await g.screenshot({path: `shots/${name}-${size}.png`});
}));
await b.close();
