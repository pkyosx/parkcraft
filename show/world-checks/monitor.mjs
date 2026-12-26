// The staff in the monitor room of the police station: STAFF=gate MONITOR=30 ./with.sh 60 day 70 node monitor.mjs <name>, with PORT from with.sh. Whoever is inside is only in the list of the cell. Screenshots in shots/ of the island and the cell.
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "monitor", b = await launch();
let failed = 0;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };
const seen = () => {
  const staff = [...park.data.people.get("gate/1").values()].filter(({post}) => post), names = (list) => list.map(({name}) => name).sort().join(" ");
  const listed = [...document.querySelectorAll(".world > aside li button")].filter((one) => one.textContent.endsWith("在監控室裡")).map((one) => one.firstChild.textContent.split("・").at(-1));
  return {
    inside: names(staff.filter(({room}) => room)), listed: listed.sort().join(" "),
    outside: names(staff.filter(({room}) => !room)), drawn: names(staff.filter(({id}) => park.drawn.spots.some((spot) => spot.id === id && spot.cell === "police"))),
    talking: park.drawn.bubbles.filter(({by}) => staff.some(({id, room}) => id === by && room)).length,
  };
};
await Promise.all(Object.entries({wide: {viewport: {width: 1440, height: 900}}, phone: {viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true}}).map(async ([size, options]) => {
  const g = await (await b.newContext(options)).newPage();
  g.on("pageerror", (e) => say(false, size, e.message));
  g.on("response", (r) => { if (r.status() >= 400 && !r.url().endsWith("/api/viewer")) say(false, size, r.status(), r.url()); });
  await g.goto(`http://127.0.0.1:${process.env.PORT}/?island=gate&zone=1`);
  await g.waitForFunction("window.park?.drawn.residents > 0 && !park.sprites.working && !park.art.loading");
  await g.waitForTimeout(1500);
  await g.screenshot({path: `shots/${name}-${size}.png`});
  await g.evaluate(() => park.go({island: "gate", zone: 1, cell: "police"}));
  await g.waitForTimeout(3000);
  const check = async (count, when) => {
    const found = await g.evaluate(seen);
    say(found.inside.split(" ").length >= count && found.listed === found.inside && found.drawn === found.outside && !found.talking, size, when, JSON.stringify(found));
  };
  await check(2, "two are inside:");
  await g.screenshot({path: `shots/${name}-${size}-cell.png`});
  await g.evaluate(() => { park.chosen = [...park.data.people.get("gate/1").values()].find(({room}) => room).id; park.told(); });
  const told = await g.locator(".world > aside .picked").innerText();
  say(told.includes("在監控室裡"), size, told);
  await g.waitForFunction(() => [...park.data.people.get("gate/1").values()].filter(({room}) => room).length === 3, null, {timeout: 45000});
  await g.waitForTimeout(1000);
  await check(3, "one more went in:");
  await g.screenshot({path: `shots/${name}-${size}-later.png`});
  console.log(await g.evaluate(() => park.art.has("gate", "police")) ? "the picture is there" : "there is no picture yet");
}));
await b.close();
process.exit(failed ? 1 : 0);
