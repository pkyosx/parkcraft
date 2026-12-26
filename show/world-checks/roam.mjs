// Every island can be dragged to the middle of the screen: OPEN=snow UPDATE=12 ./with.sh 100 day 70 node roam.mjs <name> [large|wide|phone] [island|cell|button|middle], with PORT from with.sh. On three screens and at three scales, by mouse, and by its name; the frame on the small map has to agree. Then, without zooming out, from the gate to other islands by mouse, by finger (phone) and by key, and back into an island by zooming. Screenshots of the snow island in shots/.
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "roam", part = process.argv[4], b = await launch();
let failed = 0;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };
const off = (id) => {
  const {box} = park.park.sites.find((site) => site.id === id), {x, y, k} = park.camera, whole = park.park;
  const frame = document.querySelector(".minimap .frame")?.getBoundingClientRect(), map = document.querySelector(".minimap .frame")?.parentElement.getBoundingClientRect();
  const want = [x - park.view.w / 2 / k, x + park.view.w / 2 / k].map((at) => Math.min(1, Math.max(0, at / whole.w)));
  return {dx: (box.x + box.w / 2 - x) * k, dy: (box.y + box.h / 2 - y) * k, frame: frame && map.width ? Math.max(Math.abs((frame.left - map.left) / map.width - want[0]), Math.abs((frame.right - map.left) / map.width - want[1])) : 0};
};
for (const [size, [width, height]] of Object.entries({large: [3220, 1796], wide: [1440, 900], phone: [390, 664]}).filter(([size]) => !process.argv[3] || size === process.argv[3])) {
  const g = await (await b.newContext({viewport: {width, height}})).newPage();
  g.on("pageerror", (e) => say(false, size, e.message));
  await g.addInitScript(() => localStorage.setItem("octopark-met", "yes"));
  await g.goto(`http://127.0.0.1:${process.env.PORT}/?island=snow&zone=1`);
  await g.waitForFunction("window.park?.drawn.residents > 0 && !park.art.loading", null, {timeout: 25000}); await g.waitForTimeout(1000);
  await g.screenshot({path: `shots/${name}-${size}.png`});
  const now = () => g.evaluate(() => ({...park.camera, island: park.focus.island, cell: park.focus.cell, url: new URLSearchParams(location.search).get("island"), told: document.querySelector("header")?.textContent}));
  const landed = async () => { await g.waitForTimeout(100); await g.waitForFunction(() => !park.flying, null, {timeout: 8000}); await g.waitForTimeout(200); };
  const cdp = size === "phone" && process.env.ENGINE !== "webkit" && await g.context().newCDPSession(g);
  const drag = async (x, y) => {
    const from = [width / 2, height * .4], to = [from[0] - x, from[1] - y];
    if (!cdp) { await g.mouse.move(...from); await g.mouse.down(); await g.mouse.move((from[0] + to[0]) / 2, (from[1] + to[1]) / 2); await g.mouse.move(...to); await g.mouse.up(); return; }
    const touch = (type, at) => cdp.send("Input.dispatchTouchEvent", {type, touchPoints: at ? [{x: at[0], y: at[1]}] : []});
    await touch("touchStart", from); await touch("touchMove", [(from[0] + to[0]) / 2, (from[1] + to[1]) / 2]); await touch("touchMove", to); await touch("touchEnd");
  };
  for (const [scale, factor] of [["island", 1], ["cell", 0]].filter(([scale]) => !part || part === scale)) for (const goal of ["hearts", "snow"]) {
    await g.evaluate((cell) => park.go({island: "gate", ...(cell && {cell: park.data.islands.find(({id}) => id === "gate").cells[0].id})}), !factor); await landed();
    const start = await now(), passed = [];
    let jump = 0, n = 0;
    for (; n < 60; n++) {
      const before = await now(), {dx, dy} = await g.evaluate(off, goal), part = (d, most) => Math.max(-most, Math.min(most, d)), x = part(dx, width * .4), y = part(dy, height * .3);
      if (Math.hypot(dx, dy) < 6) break;
      await drag(x, y);
      const after = await now();
      jump = Math.max(jump, Math.hypot((after.x - before.x) * after.k - x, (after.y - before.y) * after.k - y));
      if (passed.at(-1) !== after.island) passed.push(after.island);
    }
    const end = await now();
    say(end.island === goal && end.url === goal && Math.abs(end.k / start.k - 1) < 1e-6 && Boolean(end.cell) === !factor && jump < 12, size, `gate to ${goal} at the scale of a ${scale}: ${n} drags over ${passed}, at most ${jump.toFixed(1)} px off, scale ×${(end.k / start.k).toFixed(3)}`);
    await g.waitForFunction("park.drawn.residents > 0", null, {timeout: 8000}).catch(() => say(false, size, goal, "nobody there after dragging"));
    await g.screenshot({path: `shots/${name}-${size}-${scale}-${goal}.png`});
    if (factor) {
      await drag(width * .3, 0);
      const before = await now();
      for (let i = 0; i < 4; i++) await g.evaluate(() => park.zoom(1.15));
      const after = await now();
      say(after.island === before.island && Math.hypot(after.x - before.x, after.y - before.y) * after.k < 6, size, goal, "zooming in keeps the island and the place");
    }
  }
  if (!part || part === "button") {
    await g.evaluate(() => park.go({island: "gate"})); await landed();
    await g.locator("canvas").first().focus();
    for (let i = 0; i < 80 && (await now()).island === "gate"; i++) await g.keyboard.press("ArrowUp");
    const {island} = await now();
    say(island !== "gate", size, `the arrow key leads from the gate to ${island}`);
    await g.evaluate(() => park.go({island: "reversi"})); await landed();
    await g.evaluate(() => { const {x, y, width, height} = document.querySelector(".marks > button.match").getBoundingClientRect(); park.pan(innerWidth / 2 - x - width / 2, innerHeight * 0.45 - y - height / 2); }); await g.waitForTimeout(300);
    const button = g.locator(".marks > button.match").first(), {x, y, width: w, height: h} = await button.boundingBox(), from = [x + w / 2, y + h / 2], before = await now();
    await g.mouse.move(...from); await g.mouse.down(); await g.mouse.move(from[0] - 40, from[1] - 10); await g.mouse.move(from[0] - 90, from[1] - 30); await g.mouse.up(); await g.waitForTimeout(200);
    const after = await now(), off = Math.hypot((after.x - before.x) * after.k - 90, (after.y - before.y) * after.k - 30);
    say(off < 1 && await g.evaluate(() => !park.opened), size, `a drag that begins on the sign of a match moves the map, ${off.toFixed(1)} px off, and opens nothing`);
    await button.click(); await g.waitForTimeout(300);
    say(await g.evaluate(() => Boolean(park.opened)), size, "a click on it opens the match");
    await g.evaluate(() => park.open(null));
  }
  if (!part || part === "middle") for (const id of ["snow", "gate"]) for (const factor of [1, 0.6, 1.4]) {
    await g.evaluate((id) => park.go({island: id}), id); await g.waitForTimeout(1300);
    const flown = await g.evaluate(off, id);
    if (factor === 1 && width >= height) say(Math.abs(flown.dx) < width * .06 && Math.abs(flown.dy) < height * .06, size, id, `by its name it stops ${flown.dx.toFixed(0)}, ${flown.dy.toFixed(0)} px from the middle`);
    await g.evaluate((factor) => park.zoom(factor), factor);
    for (let n = 0; n < 6; n++) {
      const {dx, dy} = await g.evaluate(off, id), part = (d, most) => Math.max(-most, Math.min(most, d)), x = part(dx, width * .3), y = part(dy, height * .2);
      if (Math.hypot(dx, dy) < 3) break;
      await g.mouse.move(width / 2, height * .4); await g.mouse.down(); await g.mouse.move(width / 2 - x / 2, height * .4 - y / 2); await g.mouse.move(width / 2 - x, height * .4 - y); await g.mouse.up();
    }
    await g.waitForTimeout(150);
    const {dx, dy, frame} = await g.evaluate(off, id);
    say(Math.hypot(dx, dy) < 6 && frame < .02, size, id, `×${factor}`, `dragged to ${dx.toFixed(0)}, ${dy.toFixed(0)} px from the middle, the frame on the small map is ${(frame * 100).toFixed(1)}% off`);
  }
  await g.close();
}
await b.close();
process.exit(failed ? 1 : 0);
