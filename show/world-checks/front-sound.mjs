// The sound of the 3D front page: node front-sound.mjs <page.html> <folder for pictures>, with PORT of a real server; the page is served in place of its own, under the policy of the server, and the answers about the season and the sky are replaced. ARGS=--use-angle=metal, ENGINE=webkit.
import {mkdirSync, readFileSync} from "node:fs";
import {launch} from "./browser.mjs";
const [page, dir] = process.argv.slice(2), at = `http://127.0.0.1:${process.env.PORT}`, engine = process.env.ENGINE ?? "chromium";
const policy = /threePolicy = "([^"]+)"/.exec(readFileSync(new URL("../../server/world_page.go", import.meta.url), "utf8"))[1];
mkdirSync(dir, {recursive: true});
const b = await launch([...(process.env.ARGS ?? "").split(" ").filter(Boolean), ...engine === "chromium" ? ["--autoplay-policy=user-gesture-required"] : []]);
let bad = 0;
const say = (good, what) => { if (!good) bad++; console.log(good ? "  ok " : "  NOT OK ", what); };
const ears = () => {
  window.ears = {contexts: [], files: [], meters: []};
  const Audio = window.AudioContext;
  window.AudioContext = class extends Audio { constructor(...given) { super(...given); ears.contexts.push(this); } };
  const {connect} = AudioNode.prototype, get = window.fetch;
  AudioNode.prototype.connect = function (to, ...more) {
    if (to === this.context.destination && this instanceof GainNode) { const meter = new AnalyserNode(this.context, {fftSize: 32768}); connect.call(this, meter); ears.meters.push(meter); }
    return connect.call(this, to, ...more);
  };
  window.fetch = (...given) => { const name = /(?:tunes|sounds)\/(.+)\.mp3/.exec(String(given[0])); if (name) ears.files.push(name[1]); return get(...given); };
  ears.all = (state) => ears.contexts.length > 0 && ears.contexts.every((one) => one.state === state);
  ears.loud = () => ears.meters.map((meter) => { const wave = new Float32Array(meter.fftSize); meter.getFloatTimeDomainData(wave); return Math.round(200 * Math.log10(Math.hypot(...wave.subarray(0, 32000)) / Math.sqrt(32000) + 1e-6)) / 10; });
  window.hide = (on) => { Object.defineProperty(document, "hidden", {configurable: true, get: () => on}); document.dispatchEvent(new Event("visibilitychange")); };
};
const until = async (g, what, ms = 25000) => { for (const end = Date.now() + ms; Date.now() < end; await g.waitForTimeout(50)) if (await g.evaluate(what)) return true; return false; };
const drag = async (g, w, h) => { await g.mouse.move(w * .6, h * .5); await g.mouse.down(); await g.mouse.move(w * .5, h * .52, {steps: 5}); await g.mouse.up(); };
const files = (g) => g.evaluate("ears.files.join()"), label = (g) => g.locator("#sound").getAttribute("aria-label");
try {
  for (const [w, h] of [[1280, 720], [390, 664], [360, 640], [664, 390]]) {
    const name = `${engine}-${w}x${h}`, park = {christmas: true, sky: "day"}, errors = [], touch = Math.min(w, h) < 500;
    const c = await b.newContext({viewport: {width: w, height: h}, deviceScaleFactor: 1, ...touch && {hasTouch: true, isMobile: true}}), g = await c.newPage();
    g.on("pageerror", (e) => e.message.includes("access control checks") || errors.push(e.message.slice(0, 200)));
    await c.addInitScript(ears);
    await c.route((url) => url.origin === at, async (route) => {
      const {pathname, search} = new URL(route.request().url());
      if (pathname === "/" && !search) return route.fulfill({contentType: "text/html; charset=utf-8", headers: {"content-security-policy": policy}, body: readFileSync(page)});
      if (pathname !== "/api/live" && pathname !== "/api/islands") return route.fallback();
      try { await route.fulfill({json: {...await (await route.fetch()).json(), ...park}}); } catch { await route.abort().catch(() => {}); }
    });
    const open = async (path) => { await g.goto(at + path); await g.locator(path === "/" ? "#sound" : "button.sound").waitFor(); if (path === "/") await until(g, "!!(window.park && park.view && park.view())"); await g.waitForTimeout(1500); };
    await open("/");
    say(await label(g) === "點一下放音樂" && !await files(g) && await g.evaluate("ears.contexts.length") === 0, `${name}: silent, nothing fetched before the first tap`);
    const seen = await g.evaluate(() => { const r = document.querySelector("#sound").getBoundingClientRect(); return {box: [r.x, r.y, r.right, r.bottom].map(Math.round), top: !!document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2)?.closest("#sound"), crossed: [...document.querySelectorAll("nav button")].filter((e) => { const q = e.getBoundingClientRect(); return e.id !== "sound" && q.x < r.right && q.right > r.x && q.y < r.bottom && q.bottom > r.y; }).length}; });
    const [left, top, right, bottom] = seen.box;
    say(seen.top && !seen.crossed && left >= 0 && top >= 0 && right <= w && bottom <= h && right - left >= 44 && bottom - top >= 44, `${name}: the button is in sight and free: ${JSON.stringify(seen)}`);
    await g.screenshot({path: `${dir}/front-sound-${name}-before.png`});
    await drag(g, w, h);
    say(await until(g, "ears.all('running') && ears.contexts.length === 2 && ears.files.length === 2"), `${name}: begins when the view is dragged: ${await files(g)}`);
    const first = await g.evaluate("ears.loud()"); await g.waitForTimeout(7000); const later = await g.evaluate("ears.loud()");
    say(later.length === 2 && later.every((level, n) => level > -50 && level > first[n] + 3), `${name}: comes in softly, in dB: ${first} then ${later}`);
    say(await label(g) === "聲音開著" && (await files(g)).split(",").sort().join() === "christmas-day,waves", `${name}: the tune of Christmas and the sea`);
    const phone = (want) => g.evaluate((want) => (navigator.audioSession?.type ?? want) === want, want);
    say(await phone("ambient"), `${name}: a silenced phone stays silent`);
    await g.screenshot({path: `${dir}/front-sound-${name}-on.png`});
    if (w === 1280) {
      park.sky = "night"; say(await until(g, "ears.files.at(-1) === 'christmas-night'", 60000), `${name}: night brings the other tune`);
      park.christmas = false; say(await until(g, "ears.files.at(-1) === 'gate-night'", 60000), `${name}: without the decorations the first island plays`);
      await g.evaluate("hide(true)"); say(await until(g, "ears.all('suspended')"), `${name}: silent on a hidden page`);
      await g.evaluate("hide(false)"); say(await until(g, "ears.all('running')"), `${name}: goes on when it is back`);
    }
    // Any file will do that a film can play; the films of the park are not on every server.
    await g.evaluate(() => new Promise((done) => { const frame = Object.assign(document.createElement("iframe"), {srcdoc: "<video src=/tunes/snow-day.mp3 controls></video>", onload: done}); frame.id = "film"; frame.style.cssText = "position:fixed;left:0;top:0;width:300px;height:160px;z-index:9"; document.body.append(frame); }));
    const film = g.frameLocator("#film").locator("video"), tap = () => film.evaluate((one) => one.paused ? one.play() : one.pause());
    await tap(); say(await until(g, "ears.all('suspended')") && await label(g) === "聲音開著", `${name}: silent while a film plays in a window`);
    await tap(); say(await until(g, "ears.all('running')"), `${name}: goes on when the film stops`);
    await tap(); await until(g, "ears.all('suspended')"); await g.evaluate(() => document.querySelector("#film").remove()); say(await until(g, "ears.all('running')"), `${name}: goes on when the window is closed`);
    await g.locator("#sound").click();
    say(await until(g, "ears.all('suspended')") && await label(g) === "放音樂", `${name}: the button silences all`);
    await open("/"); await drag(g, w, h); await g.waitForTimeout(700);
    say(!await files(g) && await g.evaluate("ears.contexts.length") === 0 && await label(g) === "放音樂", `${name}: stays off after a reload`);
    await open("/?island=gate"); await drag(g, w, h); await g.waitForTimeout(700);
    say(!await files(g), `${name}: stays off on the island page`);
    await g.locator("button.sound").click(); say(await until(g, "ears.all('running') && ears.contexts.length === 2"), `${name}: switched on there`);
    await open("/"); await drag(g, w, h); say(await until(g, "ears.all('running') && ears.contexts.length === 2"), `${name}: and then on here as well`);
    await g.locator("#sound").click(); await until(g, "ears.all('suspended')"); await g.locator("#sound").click();
    say(await until(g, "ears.all('running')") && await phone("playback"), `${name}: who presses the button hears it on a silenced phone too`);
    say(!errors.length, `${name}: no errors ${JSON.stringify(errors.slice(0, 2))}`);
    await c.unrouteAll({behavior: "ignoreErrors"}); await c.close();
  }
} catch (e) { say(false, e.message.slice(0, 400)); }
await b.close();
console.log(bad ? "NOT PASSED" : "PASS");
process.exit(bad ? 1 : 0);
