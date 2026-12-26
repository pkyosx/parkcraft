// Programs that are being summoned, at the booth of a match island: SUMMONS=waiting,casting,fizzled ./with.sh 60 day 45 node summons.mjs <name> [seconds between pictures] [how many], with PORT from with.sh. SUMMONS=story goes through all states. Pictures in shots/, wide, on a phone and without motion.
import {launch} from "./browser.mjs";
const [name = "summons", gap = "0", many = "1"] = process.argv.slice(2), b = await launch(), phone = {viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true};
let failed = 0;
await Promise.all(Object.entries({wide: {viewport: {width: 1440, height: 900}}, phone, calm: {...phone, reducedMotion: "reduce"}}).map(async ([size, options]) => {
  const g = await (await b.newContext(options)).newPage();
  g.on("pageerror", (e) => { failed++; console.log("NOT OK", size, e.message); });
  await g.goto(`http://127.0.0.1:${process.env.PORT}/?island=reversi&zone=1${size === "wide" ? "" : "&cell=signup"}`);
  await g.waitForFunction("window.park?.drawn.residents > 0"); await g.waitForTimeout(2000);
  for (let n = 0; n < Number(many); n++) { await g.screenshot({path: `shots/${name}-${size}${Number(many) > 1 ? `-${n}` : ""}.png`}); if (Number(gap)) await g.waitForTimeout(Number(gap) * 1000); }
  const there = await g.evaluate(() => park.data.summons.get("reversi/1")?.length ?? 0);
  if (!there) failed++;
  console.log(there ? "ok" : "NOT OK", size, `${there} are being summoned`);
}));
await b.close();
process.exit(failed ? 1 : 0);
