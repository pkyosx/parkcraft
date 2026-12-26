// The staff on the island page: STAFF=gate STAFF_FOR=30 ./with.sh 60 day 60 node staff.mjs <name>, with PORT from with.sh. Screenshots in shots/ of the island and of the cell of each, and once the posts are taken back everybody has to look ordinary again.
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "staff", b = await launch(), at = `http://127.0.0.1:${process.env.PORT}`;
const phone = {viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true};
let failed = 0;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };
// Counts the staff in one picture, as they are drawn.
const drawn = () => { const made = park.sprites, was = made.drawStaff; let n = 0; made.drawStaff = (...all) => { const done = was.apply(made, all); if (done) n++; return done; }; park.dirty = true; park.frame(); made.drawStaff = was; return n; };
const tags = () => park.drawn.tags.map(({name}) => name).filter((one) => /^(警察|檢察官|法官|碼頭接待|夜間管家)・/.test(one));
await Promise.all(Object.entries({wide: {viewport: {width: 1440, height: 900}}, phone, calm: {...phone, reducedMotion: "reduce"}}).map(async ([size, options]) => {
  const g = await (await b.newContext(options)).newPage();
  g.on("pageerror", (e) => say(false, size, e.message));
  g.on("response", (r) => { if (r.status() >= 400 && !r.url().endsWith("/api/viewer")) say(false, size, r.status(), r.url()); });
  await g.goto(`${at}/island/gate`);
  await g.waitForFunction("window.park?.data.people.get('gate/1')?.size && park.drawn.spots.length");
  await g.waitForTimeout(5000);
  await g.screenshot({path: `shots/${name}-${size}.png`});
  const [seen, named] = [await g.evaluate(drawn), await g.evaluate(tags)];
  say(seen > 0 && named.length > 0, size, `${seen} drawn as staff, named ${named.join(" ")}`);
  const cells = await g.evaluate(() => [...park.data.people.get("gate/1").values()].filter(({post, track}) => post && Date.parse(track.at(-1).t) <= park.data.now()).map(({post, track}) => [post, track.at(-1).cell]));
  for (const [post, cell] of cells.slice(0, size === "calm" ? 1 : 2)) {
    await g.evaluate((cell) => park.go({island: "gate", zone: 1, cell}), cell);
    await g.waitForTimeout(2500);
    await g.evaluate((post) => { park.chosen = [...park.data.people.get("gate/1").values()].find((one) => one.post === post).id; park.told(); }, post);
    const told = await g.waitForSelector(".world > aside .job", {timeout: 5000}).then(() => g.locator(".world > aside .job").allInnerTexts(), () => []);
    say(told.length === (["pier", "night"].includes(post) ? 1 : 2), size, post, "is there for:", ...told);
    await g.screenshot({path: `shots/${name}-${size}-${post}.png`});
  }
  await g.evaluate(() => park.go({island: "gate", zone: 1}));
  const back = await g.waitForFunction(() => ![...park.data.people.get("gate/1").values()].some(({post}) => post), null, {timeout: 40000}).catch(() => null);
  await g.waitForTimeout(1500);
  const [after, still] = [await g.evaluate(drawn), await g.evaluate(tags)];
  say(back && !after && !still.length, size, `after the posts are taken back: ${after} drawn as staff, ${still.length} named`);
}));
await b.close();
process.exit(failed ? 1 : 0);
