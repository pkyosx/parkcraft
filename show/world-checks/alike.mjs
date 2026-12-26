// Can everybody be seen? ALIKE=1 ./with.sh 300 dusk 85 node alike.mjs <name> wide|phone <island,island>, with PORT from with.sh. Everybody has the colours of the ground. Draws each cell with and without the residents and tells how much of their outline has a contrast of 3 to 1 against what is behind; WEB=<folder> measures another version. Screenshots in shots/.
import {launch} from "./browser.mjs";
const [name = "alike", size = "wide", islands = "gate"] = process.argv.slice(2), b = await launch();
const g = await (await b.newContext({...size === "wide" ? {viewport: {width: 1280, height: 800}} : {viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true}, reducedMotion: "reduce"})).newPage();
let failed = 0;
g.on("pageerror", (e) => { failed++; console.log("NOT OK", e.message); });
await g.addInitScript(() => localStorage.setItem("octopark-met", "yes"));
const settled = () => g.waitForFunction("window.park?.camera && !park.flying && !park.sprites.working && !park.art.loading && park.drawn.spots.length > 0", null, {timeout: 20000});
for (const island of islands.split(",")) {
  await g.goto(`http://127.0.0.1:${process.env.PORT}/?island=${island}`); await settled();
  const cells = await g.evaluate((island) => park.data.islands.find(({id}) => id === island).cells.map(({id}) => id), island), shares = [];
  for (const cell of [null, ...cells]) {
    await g.evaluate(([island, cell]) => park.go({island, zone: 1, ...cell && {cell}}), [island, cell]);
    await g.waitForTimeout(250); await settled();
    const seen = await g.evaluate(async () => {
      const canvas = document.querySelector(".world canvas"), {width: w, height: h} = canvas, c = canvas.getContext("2d"), at = park.data.now(), {now} = park.data, {draw, drawStaff} = park.sprites;
      const paint = async () => { park.dirty = true; await new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done))); return c.getImageData(0, 0, w, h).data; };
      park.data.now = () => at;
      const shown = await paint();
      Object.assign(park.sprites, {draw() {}, drawStaff: () => true});
      const bare = await paint();
      Object.assign(park.sprites, {draw, drawStaff}); park.data.now = now; park.dirty = true;
      const line = (v) => (v /= 255) <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4;
      const table = Array.from({length: 256}, (_, v) => line(v)), light = (data, n) => 0.2126 * table[data[n]] + 0.7152 * table[data[n + 1]] + 0.0722 * table[data[n + 2]];
      const changed = new Uint8Array(w * h);
      for (let n = 0; n < w * h; n++) changed[n] = Math.abs(shown[4 * n] - bare[4 * n]) + Math.abs(shown[4 * n + 1] - bare[4 * n + 1]) + Math.abs(shown[4 * n + 2] - bare[4 * n + 2]) > 6;
      const deep = Math.round(4 * devicePixelRatio);
      let edge = 0, clear = 0;
      for (let y = deep; y < h - deep; y += 2) for (let x = deep; x < w - deep; x++) {
        const n = y * w + x;
        if (!changed[n]) continue;
        for (const way of [-1, 1]) {
          if (changed[n - way] || changed[n - 2 * way]) continue;
          edge++;
          const behind = light(bare, 4 * n) + 0.05;
          for (let step = 0; step <= deep; step++) { const front = light(shown, 4 * (n + way * step)) + 0.05; if (Math.max(front / behind, behind / front) >= 3) { clear++; break; } }
        }
      }
      return {edge, share: edge ? clear / edge : null};
    });
    if (seen.share !== null) shares.push([cell ?? "island", seen.share]);
    const shot = (what) => g.screenshot({path: `shots/${name}-${size}-${island}-${cell ?? "all"}${what}.jpg`, type: "jpeg", quality: 82});
    await shot("");
    if (!cell) {
      // For those who look for everybody without the names; an older page has them always.
      await g.evaluate(async () => { const at = park.data.now(); window.clock = park.data.now; park.data.now = () => at; park.unnamed = true; park.dirty = true; await new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done))); });
      await shot("-unnamed");
      await g.evaluate(async () => { park.unnamed = false; park.dirty = true; await new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done))); });
      await shot("-named");
      await g.evaluate(() => { park.data.now = window.clock; });
    }
  }
  console.log(island, size, `worst ${Math.min(...shares.map(([, share]) => share)).toFixed(2)}`, shares.map(([cell, share]) => `${cell} ${share.toFixed(2)}`).join(" "));
}
await b.close(); process.exit(failed ? 1 : 0);
