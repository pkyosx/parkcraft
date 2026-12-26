// The invitation: node invite.mjs <name>, with PORT from with.sh. 「複製」 and 「關閉」 have to be in sight however far one scrolls, and the keyboard opens, copies and closes it. Screenshots in shots/.
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "invite", b = await launch();
let failed = 0;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };
await Promise.all([[390, 664], [360, 640], [1440, 900]].map(async ([width, height]) => {
  const c = await b.newContext({viewport: {width, height}, deviceScaleFactor: 2, permissions: ["clipboard-read", "clipboard-write"], ...width < 600 && {hasTouch: true, isMobile: true}}), g = await c.newPage();
  g.on("pageerror", (e) => say(false, width, e.message));
  await g.goto(`http://127.0.0.1:${process.env.PORT}/?island=gate`);
  await g.waitForFunction("window.park?.drawn.residents > 0", null, {timeout: 30000}); await g.waitForTimeout(800);
  const invite = g.locator(".invite"), button = (what) => invite.getByRole("button", {name: what, exact: true});
  await invite.locator("summary").focus(); await g.keyboard.press("Enter");
  for (const [part, where] of [[0, "top"], [.5, "middle"], [1, "end"]]) {
    await invite.evaluate((box, part) => { box.scrollTop = box.scrollHeight * part; }, part); await g.waitForTimeout(200);
    for (const what of ["複製", "關閉"]) say(await button(what).evaluate((one) => { const {x, y, width, height} = one.getBoundingClientRect(); return [[x + 4, y + height / 2], [x + width - 4, y + height / 2], [x + width / 2, y + 2], [x + width / 2, y + height - 2]].every(([x, y]) => document.elementFromPoint(x, y) === one); }), width, what, "is in sight at the", where);
    await g.screenshot({path: `shots/${name}-${width}-${where}.png`});
  }
  await button("複製").focus(); await g.keyboard.press("Enter"); await g.waitForTimeout(300);
  say(await g.evaluate(() => navigator.clipboard.readText()) === await invite.locator(".words").textContent(), width, "copies the words as they are");
  say(/複製好了/.test(await invite.getByRole("status").innerText()), width, "says that it has copied"); await g.screenshot({path: `shots/${name}-${width}-copied.png`});
  await g.keyboard.press("Tab"); await g.keyboard.press("Enter");
  say(await invite.evaluate((box) => !box.open && document.activeElement === box.querySelector("summary")), width, "closes, and the keyboard is back at what opens it");
}));
await b.close();
process.exit(failed ? 1 : 0);
