// What an AI reads about a place, on the page: node words.mjs <name>, with PORT from with.sh. Screenshots in shots/ of the place that says the most, wide and on two phones.
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "words", b = await launch();
let failed = 0;
await Promise.all(Object.entries({wide: [1440, 900], phone: [390, 664], small: [360, 640]}).map(async ([size, [width, height]]) => {
  const g = await (await b.newContext({viewport: {width, height}, deviceScaleFactor: 2, ...width < 600 && {hasTouch: true, isMobile: true}})).newPage();
  g.on("pageerror", (e) => { failed++; console.log("NOT OK", size, e.message); });
  await g.goto(`http://127.0.0.1:${process.env.PORT}/?island=gate&cell=pier`);
  await g.waitForFunction("window.park?.drawn.residents > 0"); await g.waitForTimeout(2500);
  const said = await g.locator(".world > aside").innerText(), ok = ["這裡有", "釣竿", "北邊通往", "從這裡搭船可以到"].every((part) => said.includes(part)) && !said.includes("（");
  if (!ok) failed++;
  console.log(ok ? "ok" : "NOT OK", size, said.replaceAll("\n", " / "));
  await g.screenshot({path: `shots/${name}-${size}.png`});
  await g.evaluate(() => park.go({island: "gate", cell: "juice"})); await g.waitForTimeout(2000);
  await g.screenshot({path: `shots/${name}-${size}-juice.png`});
  if (size !== "wide") return;
  // Whoever is in the place that is told about keeps the name in sight, in every place of the island, and the map does not jump when it is touched.
  for (const cell of await g.evaluate(() => park.data.islands.find(({id}) => id === "gate").cells.map(({id}) => id))) {
    await g.evaluate((id) => park.go({island: "gate", cell: id}), cell); await g.waitForTimeout(1300);
    const {hidden, jump} = await g.evaluate(() => {
      const box = document.querySelector(".world > aside").getBoundingClientRect(), here = new Set([...document.querySelectorAll(".world > aside li")].map((one) => one.firstChild.firstChild.textContent));
      const hidden = park.drawn.tags.filter(({name, x, y, w, h}) => here.has(name) && x < box.right && x + w > box.left && y < box.bottom && y + h > box.top).map(({name}) => name);
      const before = park.camera.x * park.camera.k; park.pan(0, 0); return {hidden, jump: Math.abs(park.camera.x * park.camera.k - before)};
    });
    if (hidden.length || jump > 1) { failed++; console.log("NOT OK", cell, "hidden:", hidden.join("、"), "jump:", Math.round(jump)); }
  }
}));
await b.close();
process.exit(failed ? 1 : 0);
