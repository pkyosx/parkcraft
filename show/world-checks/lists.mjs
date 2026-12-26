// The two lists of the header on phones: node lists.mjs <name>, with PORT from with.sh. Both have to be on the screen as a whole, on an island and in a cell. Screenshots in shots/.
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "lists", b = await launch();
let failed = 0;
await Promise.all([[390, 664], [360, 640], [1280, 800]].flatMap(([width, height]) => ["", "&cell=pier"].map(async (cell) => {
  const g = await (await b.newContext({viewport: {width, height}, deviceScaleFactor: 2, ...width < 600 && {hasTouch: true, isMobile: true}})).newPage();
  await g.goto(`http://127.0.0.1:${process.env.PORT}/?island=hearts${cell}`);
  await g.waitForFunction("window.park?.drawn.residents > 0"); await g.waitForTimeout(500);
  for (const list of ["島嶼", "選單"]) {
    await g.getByRole("button", {name: list, exact: true}).click();
    const {left, right, wide} = await g.locator(".islands ul").evaluate((ul) => { const {left, right} = ul.getBoundingClientRect(); return {left, right, wide: ul.scrollWidth - ul.clientWidth}; });
    const ok = left >= 0 && right <= width && wide <= 0; if (!ok) failed++;
    console.log(ok ? "ok" : "NOT OK", width, cell, list, Math.round(left), Math.round(right));
    await g.screenshot({path: `shots/${name}-${width}${cell && "-cell"}-${list === "島嶼" ? "islands" : "menu"}.png`});
    await g.keyboard.press("Escape");
  }
})));
await b.close();
process.exit(failed ? 1 : 0);
