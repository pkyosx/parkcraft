// What the match window shows when a match is over: node match-next.mjs <address> <seconds> <island:table> [more]. It ends as soon as every table has gone on to its next match.
import {launch} from "./browser.mjs";
const [address, seconds, ...given] = process.argv.slice(2), b = await launch(), until = Date.now() + seconds * 1000;
let failed = 0;
const tables = new Map();
const note = async () => { for (const {show, table} of (await (await fetch(new URL("/api/live", address))).json()).tables) if (show) tables.set(show, table); };
await Promise.all(given.map(async (one) => {
  const [island, number] = one.split(":"), g = await (await b.newContext({viewport: {width: 420, height: 620}})).newPage(), seen = [];
  await g.goto(new URL(`/${island}?table=${number}&here`, address).href);
  let last = "";
  while (Date.now() < until && seen.length < 2) {
    await note();
    const show = await g.locator(".watch").getAttribute("data-show", {timeout: 500}).catch(() => null);
    const text = show ? await g.locator(".bar p").innerText().catch(() => "") : (await g.locator("main").innerText().catch(() => "")).trim();
    if (show && show !== seen.at(-1)) seen.push(show);
    if (`${show} ${text}` !== last) { last = `${show} ${text}`; console.log(new Date().toISOString().slice(11, 19), one, last); }
    await g.waitForTimeout(1500);
  }
  await note();
  const own = seen.every((show) => tables.get(show) === +number);
  if (!own) failed++;
  console.log(own ? "ok" : "NOT OK", `${one}: ${seen.map((show) => `${show} at table ${tables.get(show)}`).join(", then ")}${seen.length < 2 ? " (no next match in this time)" : ""}`);
}));
await b.close();
process.exitCode = failed ? 1 : 0;
