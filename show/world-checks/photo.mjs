// The page of a photo with made-up samples: node photo.mjs <folder for the pictures> [sample...]. Serves web/ itself and stops at the end. PHOTOS is another file of samples.
import {createServer} from "node:http";
import {readFile} from "node:fs/promises";
import {extname, join, normalize} from "node:path";
import {fileURLToPath} from "node:url";
import {launch} from "./browser.mjs";

const at = (path) => path.startsWith("/") ? path : fileURLToPath(new URL(path, import.meta.url)), read = async (path) => JSON.parse(await readFile(at(path), "utf8"));
const [out, ...only] = process.argv.slice(2), photos = await read(process.env.PHOTOS ?? "../sim/photos.json"), {islands} = await read("../../internal/world/world.json");
const KINDS = {".html": "text/html; charset=utf-8", ".js": "text/javascript", ".json": "application/json", ".svg": "image/svg+xml", ".webp": "image/webp", ".png": "image/png", ".woff2": "font/woff2"};
const server = createServer(async (req, res) => {
  const {pathname} = new URL(req.url, "http://here"), [, api, kind, id] = pathname.split("/");
  const known = api === "api" && (kind === "photos" ? photos[id] : islands.find((one) => one.id === id));
  res.setHeader("Content-Security-Policy", "frame-ancestors 'self'");
  if (api === "api") return res.writeHead(known ? 200 : 404, {"Content-Type": KINDS[".json"]}).end(JSON.stringify(known ?? {}));
  const file = api === "photo" ? "/photo.html" : normalize(pathname);
  try { const body = await readFile(join(at("../../web"), file)); res.writeHead(200, {"Content-Type": KINDS[extname(file)] ?? "text/plain"}).end(body); } catch { res.writeHead(404).end(); }
});
await new Promise((done) => server.listen(0, "127.0.0.1", done));
const browser = await launch();
try {
  for (const name of only.length ? only : [...Object.keys(photos), "missing"]) for (const [size, options] of [["wide", {viewport: {width: 1280, height: 800}}], ["phone", {viewport: {width: 360, height: 700}, deviceScaleFactor: 2, hasTouch: true, isMobile: true}]]) {
    const page = await (await browser.newContext({...options, acceptDownloads: true})).newPage(), began = Date.now();
    page.on("pageerror", (error) => console.log("error", error.message));
    page.on("request", (request) => { if (!/^(http:\/\/127\.0\.0\.1|data:|blob:)/.test(request.url())) console.log("outside", request.url()); });
    await page.goto(`http://127.0.0.1:${server.address().port}/photo/${name}`);
    await page.waitForSelector(name === "missing" ? ".note" : "img.card", {timeout: 40000});
    console.log(name, size, `${Date.now() - began} ms`, "wider than the screen:", await page.evaluate(() => document.documentElement.scrollWidth - innerWidth));
    await page.screenshot({path: join(out, `photo-${name}-${size}${process.env.ENGINE ?? ""}.png`), fullPage: true});
    if (name !== "missing" && size === "wide") {
      const [saved] = await Promise.all([page.waitForEvent("download"), page.click("button")]);
      console.log(saved.suggestedFilename());
      await saved.saveAs(join(out, `photo-${name}-saved${process.env.ENGINE ?? ""}.png`));
    }
    if (name !== "missing" && size === "phone") {
      await page.evaluate(() => { navigator.canShare = () => true; navigator.share = async ({files: [file]}) => { window.shared = `${file.name} ${file.type} ${file.size}`; }; });
      await page.click("button");
      console.log("shared", await page.evaluate(() => window.shared));
    }
    await page.context().close();
  }
} finally { await browser.close(); server.close(); }
