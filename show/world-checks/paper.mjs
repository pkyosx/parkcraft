// The newspaper: PAPER=full|video|withdrawn|empty ./with.sh 60 day 60 node paper.mjs <name>, with PORT from with.sh. Three widths side by side; the last sentence is always there and nothing scrolls sideways. full also has the keyboard, addresses and Back, markup inside the texts, and the small window of the front page. Screenshots in shots/.
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "paper", what = process.env.PAPER ?? "full", at = `http://127.0.0.1:${process.env.PORT}`, b = await launch();
const ENDING = "島上的員工有時會演出小故事", FIRST = "積木塔撐到最後", SECOND = "風箏飛走以後，白鯨先找到了線";
let failed = 0;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };

async function run([width, height]) {
  const c = await b.newContext({viewport: {width, height}, deviceScaleFactor: 2, ...width < 600 && {hasTouch: true, isMobile: true}});
  c.setDefaultTimeout(10000);
  const open = async (address, prepare) => {
    const g = await c.newPage();
    g.on("pageerror", (e) => say(false, width, e.message));
    // The browser itself reports the video that is missing on purpose, and what the stand-in server does not have.
    g.on("console", (line) => { if (line.type() === "error" && !/\/(video|api\/viewer)$/.test(line.location().url)) say(false, width, line.text(), line.location().url); });
    await prepare?.(g);
    await g.goto(at + address);
    return g;
  };
  const title = (g, text) => g.locator(".issue h2").filter({hasText: text}).waitFor();
  const seen = async (g, state) => {
    say(await g.evaluate(() => document.documentElement.scrollWidth <= innerWidth), width, state, "does not scroll sideways");
    say(await g.evaluate((text) => document.querySelector("main").lastElementChild.textContent === text && document.body.innerText.trimEnd().endsWith(text), ENDING), width, state, "ends with the sentence about the staff");
    await g.screenshot({path: `shots/${name}-${what}-${width}-${state}.png`, fullPage: true});
  };
  const only = async (g, text, state) => {
    await g.locator("#paper > .message", {hasText: text}).waitFor();
    say(await g.locator("#paper > .message").innerText() === text && await g.locator(".issue").count() === 0, width, state, "says only", text);
    await seen(g, state);
  };

  if (what === "empty") {
    await only(await open("/paper"), "第一期還在編，出刊後就看得到。", "none");
    const g = await open("/?island=gate");
    await g.waitForFunction("window.park?.drawn.residents > 0", null, {timeout: 25000});
    await g.getByRole("button", {name: "選單", exact: true}).click(); await g.getByRole("button", {name: "回放", exact: true}).waitFor();
    return say(await g.getByRole("button", {name: "島上小報", exact: true}).count() === 0, width, "the menu has no newspaper while there is none");
  }
  if (what === "withdrawn") {
    const g = await open("/paper?issue=2");
    await only(g, "這一期已下架", "gone");
    say(!(await g.locator("body").innerText()).includes(SECOND), width, "the title of a withdrawn issue is not told");
    const latest = await open("/paper"); await title(latest, FIRST);
    return seen(latest, "before");
  }
  if (what === "video") {
    const asked = [], g = await open("/paper", (page) => page.on("request", (request) => { if (request.url().endsWith("/video")) asked.push(request.url()); }));
    const cover = g.getByRole("button", {name: "播放影片"});
    await cover.locator("img").evaluate((img) => img.decode());
    const box = await cover.boundingBox();
    say(Math.abs(box.width / box.height - 16 / 9) < .02, width, "the cover is 16:9");
    await g.waitForTimeout(1000);
    say(!asked.length, width, "no video is asked for before the press"); await seen(g, "cover");
    const before = await g.locator("body").innerText();
    await cover.focus(); await Promise.all([g.waitForRequest(/\/video$/), g.keyboard.press("Enter")]);
    await g.locator(".issue video").waitFor({state: "detached"}); await cover.waitFor();
    say(asked.length > 0 && await g.locator("body").innerText() === before, width, "the cover stays when the video cannot be loaded, without a word"); return seen(g, "missing");
  }

  const pages = async () => {
    const g = await open("/paper"); await title(g, SECOND);
    say(await g.locator(".others, .replays, .video").count() === 0, width, "nothing stands for other stories, a match or a video that are not there"); await seen(g, "latest");
    await g.getByRole("link", {name: FIRST}).click(); await title(g, FIRST);
    say(new URL(g.url()).search === "?issue=1", width, "an issue from the list has its own address");
    say(await g.getByRole("link", {name: "看回放", exact: true}).getAttribute("href") === "/watch?match=s12", width, "the match leads to its replay");
    const story = g.locator(".others details").first(), reason = story.locator("p");
    say(!await reason.isVisible(), width, "the other stories are folded");
    await story.locator("summary").focus(); await g.keyboard.press("Enter");
    say(await reason.isVisible(), width, "the keyboard opens one"); await seen(g, "first");
    await g.goBack(); await title(g, SECOND);
    say(new URL(g.url()).search === "", width, "Back leads to the latest issue");
    const direct = await open("/paper?issue=1"); await title(direct, FIRST);
    say(true, width, "a shared address opens its issue");
  };
  const hostile = async () => {
    const bad = `<script>window.pwn=1</script><b id="pwn">b</b><img src=x onerror="window.pwn=1"> https://example.com/${"long".repeat(60)}`;
    const spoil = (issue) => ({...issue, corrected_at: "2026-12-24T17:05:00Z", editor: {name: bad, comment: bad}, others: [{title: bad, reporter_name: bad, islands: [], why_not: bad}],
      lead: {...issue.lead, title: bad, news_point: bad, reporter_name: bad, body: [[{text: bad}, {quote: 1}]], quotes: [{n: 1, speaker_name: bad, text: bad, island: "gate"}]}});
    const g = await open("/paper", (page) => page.route("**/api/paper", async (route) => {
      const response = await route.fetch(), front = await response.json();
      await route.fulfill({response, json: {latest: spoil(front.latest), issues: front.issues.map((row) => ({...row, title: bad}))}});
    }));
    await title(g, "window.pwn=1"); await g.locator(".others summary").click(); await g.waitForTimeout(300);
    say(await g.evaluate(() => window.pwn === undefined && !document.querySelector("#pwn, #paper script, #paper img")), width, "markup in the texts stays text");
    say(await g.locator("#paper a").evaluateAll((all) => all.every((one) => one.origin === location.origin && ["/paper", "/watch"].includes(one.pathname))), width, "addresses in the texts are no links");
    say((await g.locator(".corrected").innerText()).includes("12/25 01:05"), width, "a corrected issue says when"); await seen(g, "hostile");
  };
  const small = async () => {
    const g = await open("/?island=gate", (page) => page.addInitScript(() => localStorage.setItem("octopark-met", "yes")));
    await g.getByRole("button", {name: "選單", exact: true}).click(); await g.getByRole("button", {name: "島上小報", exact: true}).click();
    const inside = g.frameLocator(".match iframe"); await inside.locator(".issue h2").waitFor({timeout: 25000}); await g.locator(".match > .loading").waitFor({state: "detached"});
    say(await inside.locator(".masthead").isHidden(), width, "the small window has no second way home");
    say(await inside.locator("html").evaluate((page) => page.scrollWidth <= page.clientWidth), width, "the small window does not scroll sideways");
    await g.screenshot({path: `shots/${name}-${what}-${width}-window.png`});
  };
  await Promise.all([pages(), hostile(), small()]);
}
await Promise.all([[1440, 900], [390, 664], [360, 640]].map((size) => run(size).catch((e) => say(false, size[0], e.message.slice(0, 400)))));
await b.close();
process.exit(failed ? 1 : 0);
