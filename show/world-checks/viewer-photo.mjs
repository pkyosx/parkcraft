// LOUNGE=1 BOARD=1 PAST=60 NOW=2026-12-24T05:50:00Z ./with.sh 100 day 110 node viewer-photo.mjs <folder for the pictures> [size...]: a viewer takes a photo of the map. A mouse saves it at once; a finger sees it first, and Back or Escape closes it. No two buttons overlap. The picture has all that can be seen of the map, and no whisper.
import {readFile} from "node:fs/promises";
import {join} from "node:path";
import {launch} from "./browser.mjs";
const [out, ...only] = process.argv.slice(2), at = `http://127.0.0.1:${process.env.PORT}`, b = await launch();
let failed = 0;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };
const SIZES = {wide: [1280, 800], narrow: [500, 800], phone: [390, 844], small: [360, 640], tablet: [820, 1180]}, TOUCH = ["phone", "small", "tablet"];
const VIEWS = {park: ["/?island=gate", "八爪樂園-八爪樂園全景-20261224.png"], island: ["/?island=gate", "八爪樂園-入口島-20261224.png"], cell: ["/?island=gate&cell=plaza", "八爪樂園-歡迎廣場-20261224.png"]};
/** The buttons that lie over others, and where the column of the zoom is. */
const layout = () => {
  // Of a list that can be moved sideways only the part in its box.
  const seen = (one) => {
    let {left, top, right, bottom} = one.getBoundingClientRect();
    for (let box = one.parentElement; box; box = box.parentElement) if (getComputedStyle(box).overflowX !== "visible") { const r = box.getBoundingClientRect(); [left, top, right, bottom] = [Math.max(left, r.left), Math.max(top, r.top), Math.min(right, r.right), Math.min(bottom, r.bottom)]; }
    return {left, top, right, bottom};
  };
  const all = [...document.querySelectorAll(".world button, .world summary, .world > aside, .minimap .people-map")].filter((one) => !one.closest(".marks") && one.getBoundingClientRect().width && one.checkVisibility({visibilityProperty: true})).map((one) => ({one, name: (one.getAttribute("aria-label") ?? one.textContent).slice(0, 10), r: seen(one)})).filter(({r}) => r.right - r.left > 1 && r.bottom - r.top > 1);
  const pairs = all.flatMap((a, n) => all.slice(n + 1).filter((b) => !a.one.contains(b.one) && !b.one.contains(a.one) && a.r.left < b.r.right - .5 && b.r.left < a.r.right - .5 && a.r.top < b.r.bottom - .5 && b.r.top < a.r.bottom - .5).map((b) => `${a.name}/${b.name}`));
  const {left, top, right, bottom} = document.querySelector(".zoom").getBoundingClientRect();
  return {pairs, zoom: [left, top, right, bottom].map(Math.round)};
};
/** Two who stand in sight say something, one of them in a whisper; false while fewer than two stand there, as some may still be on their way. */
const speak = (turn) => {
  // Under the header there is no room for a bubble.
  const top = Math.max(40, document.querySelector(".world > header").getBoundingClientRect().bottom), [a, b] = park.drawn.spots.filter(({posture, y, x, size}) => posture !== "walk" && x > 60 && x < innerWidth - 60 && y - size * .78 > top && y < innerHeight * (innerWidth > 600 ? .9 : .56)).map(({id}) => id), t = new Date(park.data.server()).toISOString();
  const lines = [{id: `check-a${turn}`, t, by: a, kind: "aloud", to: null, text: "拍照囉！"}, {id: `check-b${turn}`, t, by: b ?? a, kind: "whisper", to: a, text: "小聲一點。"}];
  park.data.speechIn = () => b ? lines : lines.slice(0, 1);
  return Boolean(a && b);
};
/** Whoever is not on the way and of whom at least half is in sight, from the header to the text of the cell. */
const inSight = () => {
  const top = document.querySelector(".world > header").getBoundingClientRect().bottom, text = document.querySelector(".world > aside")?.getBoundingClientRect(), low = text && innerWidth <= 600 ? text.top : innerHeight;
  return {camera: JSON.stringify([park.camera, park.focus]), ids: park.drawn.spots.filter(({posture, x, y, size}) => posture !== "walk" && x - size * .2 >= 0 && x + size * .2 <= innerWidth && y - size * .4 >= top && y - size * .4 <= low).map(({id}) => id)};
};
const pictured = (ids) => {
  const {camera, view, drawn} = taken, out = ({x, y, w, h}) => x < 0 || y < 0 || x + w > view.w || y + h > view.h, at = new Map(drawn.spots.map((spot) => [spot.id, spot]));
  const cut = ids.filter((id) => { const one = at.get(id); return !one || out({x: one.x - one.size * .2, y: one.y - one.size * .78, w: one.size * .4, h: one.size * .78}); });
  const islands = park.park.sites.filter(({open}) => open).map(({id, box: {x, y, w, h}}) => ({id, out: out({x: (x - camera.x) * camera.k + view.w / 2, y: (y - camera.y) * camera.k + view.h / 2, w: w * camera.k, h: h * camera.k})}));
  return {cut, islands: islands.length, missing: islands.filter(({out}) => out).map(({id}) => id), bubbles: drawn.bubbles.length, cutBubbles: drawn.bubbles.filter(out).length, texts: globalThis.painted, camera: JSON.stringify([park.camera, park.focus])};
};
for (const [size, [width, height]] of Object.entries(SIZES).filter(([size]) => !only.length || only.includes(size))) {
  const touch = TOUCH.includes(size), g = await (await b.newContext({viewport: {width, height}, deviceScaleFactor: touch ? 2 : 1, hasTouch: touch, isMobile: touch})).newPage();
  g.setDefaultTimeout(12000);
  g.on("pageerror", (e) => say(false, size, e.message));
  g.on("request", (request) => { if (!new RegExp(`^(${at}|data:|blob:)`).test(request.url()) || request.method() !== "GET") say(false, size, "sent", request.method(), request.url()); });
  await g.addInitScript((shares) => { localStorage.setItem("octopark-met", "yes"); if (shares) { navigator.canShare = () => true; navigator.share = async ({files: [file]}) => { window.shared = `${file.name} ${file.type}`; }; } }, touch && size !== "tablet");
  await g.addInitScript(() => {
    const write = CanvasRenderingContext2D.prototype.fillText;
    globalThis.painted = []; globalThis.shown = [];
    CanvasRenderingContext2D.prototype.fillText = function (text, ...rest) { if (this.canvas.matches(".world > canvas")) shown.push(text); else if (this.canvas.width === 1504) painted.push(text); return write.call(this, text, ...rest); };
  });
  const window = g.locator(".world > .match"), camera = g.locator(".zoom .camera"), menu = g.getByRole("button", {name: "選單", exact: true}), shot = (what) => g.screenshot({path: join(out, `${size}-${what}.png`)});
  const press = async () => { if (width > 600) return camera.click(); await menu.click(); await g.locator("#menu").getByRole("button", {name: "拍照", exact: true}).click(); };
  const saved = async (button, view, file) => {
    const [down] = await Promise.all([g.waitForEvent("download"), button()]), path = join(out, `saved-${size}-${view}.png`);
    await down.saveAs(path);
    const png = await readFile(path);
    say(down.suggestedFilename() === file && png.readUInt32BE(16) === 1600 && png.readUInt32BE(20) === 1200, size, view, "saves 1600 x 1200", down.suggestedFilename());
  };
  // On wide screens nobody can be seen whole on the plaza.
  for (const [view, [address, file]] of Object.entries(width > 600 ? {...VIEWS, cell: ["/?island=gate&cell=juice", "八爪樂園-果汁吧-20261224.png"]} : VIEWS)) {
    await g.goto(at + address);
    await g.waitForFunction("window.park?.drawn.residents > 0 && !park.flying && !park.sprites.working && !park.art.loading", null, {timeout: 25000});
    if (view === "park") { await g.evaluate(() => park.go({})); await g.waitForFunction("!park.flying && park.level === 'park' && !park.art.loading"); }
    await g.locator(".past").waitFor(); await g.waitForTimeout(900);
    const {pairs, zoom} = await g.evaluate(layout);
    say(!pairs.length, size, view, "every button is free", JSON.stringify(pairs), "zoom", zoom.join());
    await shot(view);
    if (view === "park") { await menu.click(); say(await camera.count() + await g.locator("#menu").getByRole("button", {name: "拍照", exact: true}).count() === 1, size, "has one way to take a photo"); await shot("menu"); await menu.click(); }
    if (view === "cell") {
      // Whoever speaks may walk off, so another pair gets a turn; in the end both bubbles have to be on the screen at once.
      let both = false;
      for (let turn = 0; turn < 5 && !both; turn++) {
        if (!await g.waitForFunction(speak, turn, {polling: 400}).then(() => true, () => false)) break;
        both = await g.waitForFunction(() => { const said = shown.splice(0); return said.some((text) => text.includes("悄悄話")) && said.includes("拍照囉！"); }, null, {polling: 400, timeout: 4000}).then(() => true, () => false);
      }
      say(both, size, "shows what is said aloud and a whisper at once", both ? "" : JSON.stringify(await g.evaluate(() => [innerWidth, innerHeight, park.drawn.bubbles, park.drawn.spots.map(({id, posture, x, y, size}) => [id, posture, ...[x, y, size].map(Math.round)])])));
      await shot("cell-speaks");
    }
    const {camera: stood, ids} = await g.evaluate(inSight);
    await g.evaluate(() => { painted.length = 0; delete globalThis.taken; globalThis.pressed = performance.now(); });
    const compare = async () => {
      const found = await g.evaluate(pictured, ids);
      if (view === "park") say(found.islands >= 5 && !found.missing.length, size, "park, has every island in the picture", found.islands, found.missing.join());
      else say(ids.length > 0 && !found.cut.length, size, view, "has every visible resident in the picture", ids.length, found.cut.join());
      if (view === "cell") say(found.texts.includes("拍照囉！") && !found.texts.some((text) => text.includes("悄悄話") || text.includes("小聲一點")), size, "says in the picture what was said aloud, and no whisper");
      say(!found.cutBubbles, size, view, "has every bubble in full", found.bubbles);
      say(found.camera === stood, size, view, "stays where it was");
    };
    if (!touch) { await saved(press, view, file); await compare(); await g.getByText("照片存好了，在下載資料夾").waitFor(); await shot(`${view}-told`); continue; }
    const place = () => g.evaluate(() => [park.focus.island, park.focus.cell, new URLSearchParams(location.search).get("island")].join()), before = await place(), focused = () => g.evaluate(() => document.activeElement?.textContent || document.activeElement?.getAttribute("aria-label"));
    await press(); await window.locator("img").waitFor(); console.log(size, view, "took", await g.evaluate(() => Math.round(performance.now() - pressed)), "ms with the menu");
    await compare(); await g.waitForTimeout(400); await shot(`${view}-photo`);
    say(await focused() === "存圖", size, view, "the focus starts on 存圖");
    const shares = await g.evaluate(() => Boolean(navigator.canShare?.({files: [new File([""], "a.png", {type: "image/png"})]}))), names = (await window.locator(".shot button").allTextContents()).join();
    say(names === (shares ? "存圖,分享,關閉" : "存圖,關閉"), size, view, "has its buttons in order", names);
    say(await window.evaluate((box) => [box, ...box.querySelectorAll("*")].every((one) => { const r = one.getBoundingClientRect(); return r.left >= 0 && r.right <= innerWidth && r.top >= 0 && r.bottom <= innerHeight; })), size, view, "all of it is on the screen");
    await saved(() => window.getByRole("button", {name: "存圖"}).click(), view, file);
    if (size !== "tablet") { await window.getByRole("button", {name: "分享"}).click(); say(await g.evaluate(() => globalThis.shared) === `${file} image/png`, size, view, "shares the file"); }
    const closes = async (how, close) => { await close(); await window.waitFor({state: "detached"}); await g.waitForTimeout(500); say(await place() === before && await focused() === (width > 600 ? "把眼前的畫面拍成照片" : "選單"), size, view, how, "closes it, stays there and gives the focus back", await place(), await focused()); };
    await closes("Back", () => g.evaluate(() => history.back()));
    await press(); await window.locator("img").waitFor(); await closes("Escape", () => g.keyboard.press("Escape"));
    await press(); await window.locator("img").waitFor(); await closes("關閉", () => window.locator(".shot").getByRole("button", {name: "關閉"}).click());
  }
  await g.evaluate(() => { HTMLCanvasElement.prototype.toBlob = (done) => done(null); });
  await press(); await g.getByText("這次沒拍成，再按一次看看").waitFor(); say(true, size, "tells that it did not work"); await shot("failed");
  await g.context().close();
}
await b.close(); process.exit(failed ? 1 : 0);
