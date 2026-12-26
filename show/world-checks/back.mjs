// The back button and the small window, and the end of the island list: node back.mjs <name>, with PORT from with.sh. ENGINE=webkit takes the core of Safari. Back closes a match first and leaves the island only then; after the button of the window it needs no extra step. Screenshots in shots/.
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "back", b = await launch();
let failed = 0;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };
await Promise.all([[390, 664], [360, 640]].map(async ([width, height]) => {
  const g = await (await b.newContext({viewport: {width, height}, deviceScaleFactor: 2, hasTouch: true, isMobile: true})).newPage(), at = `http://127.0.0.1:${process.env.PORT}`;
  g.setDefaultTimeout(12000);
  g.on("pageerror", (e) => say(false, width, e.message));
  await g.addInitScript(() => localStorage.setItem("octopark-met", "yes"));
  const ready = (island) => g.waitForFunction((island) => window.park?.camera && !park.flying && park.focus.island === island, island, {timeout: 25000});
  const window = g.locator(".world > .match"), place = () => g.evaluate(() => [park.focus.island, new URLSearchParams(location.search).get("island")].join());
  const back = async () => { await g.evaluate(() => history.back()); await g.waitForTimeout(700); };
  const watch = async () => { await g.locator(".marks > button.match").first().dispatchEvent("click"); await window.waitFor(); };
  const link = async (step) => {
    await g.goto(`${at}/?island=gate`); await ready("gate");
    await g.evaluate(() => park.go({island: "reversi"})); await ready("reversi");
    await g.locator(".marks > button.match").first().waitFor({state: "attached"});
    say(await place() === "reversi,reversi", width, step, "starts on the island");
  };
  await link("back");
  await watch(); await back();
  say(await window.count() === 0 && await place() === "reversi,reversi", width, "the first step back closes the match and stays", await place());
  await back(); await ready("gate");
  say(await place() === "gate,gate", width, "the second one leaves the island", await place());
  await link("button");
  for (const time of [1, 2]) { await watch(); await g.getByRole("button", {name: "關閉", exact: true}).click(); await g.waitForTimeout(700); say(await window.count() === 0 && await place() === "reversi,reversi", width, `closed by the button, time ${time}`); }
  await back(); await ready("gate");
  say(await place() === "gate,gate", width, "one step back leaves the island after that", await place());
  // What was told before closes its window and goes to a place at once.
  for (const [what, leave] of [["go", () => { park.open(null); park.go({island: "snow"}); }], ["follow", () => { park.open(null); park.follow(park.feed.overview.who.find(({at}) => at.startsWith("snow/")).id); }]]) {
    await link(what); await watch(); await g.evaluate(leave); await g.waitForTimeout(1300);
    say(await window.count() === 0 && (await place()).startsWith("snow"), width, `${what}: the window closes and the camera leaves`, await place());
    await back(); await g.waitForTimeout(700);
    say(await place() === "reversi,reversi", width, `${what}: one step back leads to where the window was open`, await place());
  }
  await link("again"); await watch();
  await g.evaluate(() => { const page = park.opened; park.open(null); park.open(page); }); await g.waitForTimeout(700);
  say(await window.count() === 1, width, "a window opened at once after another stays open");
  await back();
  say(await window.count() === 0 && await place() === "reversi,reversi", width, "and one step back closes it", await place());
  // The page in the window goes on to another page before the window is closed.
  await link("inside"); await watch();
  await g.locator(".match iframe").evaluate((frame) => new Promise((done) => { frame.addEventListener("load", done, {once: true}); frame.contentWindow.location.href = "/?island=snow"; }));
  await g.getByRole("button", {name: "關閉", exact: true}).click(); await g.waitForTimeout(900);
  await back();
  say(await place() === "gate,gate", width, "also when the page in the window has moved on", await place());
  for (const [button, list] of [["島嶼", "island-list"], ["選單", "menu"]]) {
    await g.getByRole("button", {name: button, exact: true}).click();
    const cut = await g.locator(`#${list}`).evaluate((ul) => { const end = ul.getBoundingClientRect().bottom, last = [...ul.children].map((li) => li.getBoundingClientRect()).find((row) => row.top < end && row.bottom > end); return {more: ul.scrollHeight > ul.clientHeight + 1, shown: last ? (end - last.top) / last.height : null}; });
    say(!cut.more || cut.shown > 0.3 && cut.shown < 0.7, width, list, cut.more ? `shows ${cut.shown?.toFixed(2)} of its last row` : "fits");
    await g.screenshot({path: `shots/${name}-${process.env.ENGINE ?? "chromium"}-${width}-${list}.png`});
    await g.getByRole("button", {name: button, exact: true}).click();
  }
}).map((one) => one.catch((e) => say(false, e.message.slice(0, 400)))));
await b.close(); process.exit(failed ? 1 : 0);
