// Two tables of one island play at the same time: each tap opens the match of that table, and closing it ends its requests. node match-tables.mjs <address>
import {launch} from "./browser.mjs";
const [address] = process.argv.slice(2), b = await launch(), c = await b.newContext({viewport: {width: 1440, height: 900}});
let failed = 0;
const check = (ok, what) => { console.log(ok ? "ok" : "NOT OK", what); if (!ok) failed++; };
const json = async (path) => (await fetch(new URL(path, address))).json();
const first = (await json("/api/live")).tables.find(({island, show}) => island === "reversi" && show);
const asked = [];
c.on("request", (request) => asked.push(new URL(request.url()).pathname));
// The second match is a copy of the first one under a name of its own.
await c.route("**/api/live", async (route) => { const live = await json("/api/live"); const one = live.tables.find(({show}) => show === first.show) ?? first; await route.fulfill({json: {...live, tables: [...live.tables.filter(({island}) => island !== "reversi"), one, {...one, table: 44, show: "second"}]}}); });
await c.route("**/api/live/second*", async (route) => route.fulfill({json: await json(`/api/live/${first.show}${new URL(route.request().url()).search}`)}));
await c.route("**/api/islands", async (route) => { const all = await json("/api/islands"); all.islands.find(({id}) => id === "reversi").zones[0].tables = [{table: first.table, cell: "lawntable", show: first.show}, {table: 44, cell: "gardentable", show: "second"}]; await route.fulfill({json: all}); });
const g = await c.newPage();
await g.goto(new URL("/grid", address).href);
await g.waitForFunction("window.grid?.camera && grid.zones.some(({playing}) => playing.size > 1)");
for (const [cell, show] of [["lawntable", first.show], ["gardentable", "second"], ["lawntable", first.show]]) {
  const at = await g.evaluate((cell) => { const {at} = grid.zones.flatMap(({land}) => land.things).find(({id}) => id === `reversi/${cell}/0`); grid.fly({x: at[0] - 6, y: at[1], k: 26}, false); return new Promise((done) => setTimeout(() => { const {camera: {x, y, k}, view: {w, h}} = grid; done([w / 2 + (at[0] + 1 - x) * k, h / 2 + (at[1] + 1 - y) * k]); }, 200)); }, cell);
  await g.mouse.click(...at);
  const seen = await g.frameLocator(".match iframe").locator(".watch").getAttribute("data-show", {timeout: 12000}).catch(() => null);
  check(seen === show && await g.locator("iframe").count() === 1, `a tap on ${cell} opens ${show} in one window (${seen})`);
}
await g.locator(".match").getByRole("button", {name: "關閉"}).click();
await g.waitForTimeout(500);
const before = asked.length;
await g.waitForTimeout(11000);
const later = asked.slice(before), left = later.filter((path) => !path.startsWith("/api/islands"));
check(await g.locator("iframe").count() === 0 && later.length > 0 && !left.length, `after closing, the match asks for nothing in 11 seconds while the world goes on (${later.length} requests, ${left.length} of the match)`);
await b.close();
process.exitCode = failed ? 1 : 0;
