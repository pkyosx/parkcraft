// node place-pictures.mjs [island...]: pictures of every cell as the island page shows it, without anybody, for the see_place tool.
// Needs playwright-core as world-checks does; PLAYWRIGHT is another place to load it from, PLAYWRIGHT_BROWSERS_PATH where its browser is.
// Letters are drawn with web/octo-sans.woff2, never with a font of this computer. It stops if a letter is not in there: subset.sh adds them.
import {existsSync, mkdirSync, mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync} from "node:fs";
import {homedir, tmpdir} from "node:os";
import {join, resolve} from "node:path";
import {pathToFileURL} from "node:url";
import {TILE} from "./src/world/map.ts";

const {chromium} = await import(process.env.PLAYWRIGHT ? pathToFileURL(process.env.PLAYWRIGHT).href : "playwright-core");
const root = resolve(import.meta.dirname, ".."), art = join(root, "web/art"), to = join(root, "places");
const read = (path) => JSON.parse(readFileSync(join(root, path), "utf8"));
const {cells: drawn, tables} = read("web/art/cells.json"), dressed = new Set(read("web/art/xmas/list.json"));
const SEA = {day: "#48a3b3", dusk: "#774f78", night: "#1f285a"};
/** What is seen around the middle of the lower edge of a cell. */
const FRAME = {left: -280, top: -385, w: 560, h: 420}, MARGIN = 500, QUALITY = 0.7;

const islands = read("internal/world/world.json").islands.filter(({id, cells}) => cells.every((cell) => drawn.includes(`${id}/${cell.id}`)) && (process.argv.length < 3 || process.argv.includes(id)));
const deep = (dir) => readdirSync(dir, {withFileTypes: true}).flatMap((item) => item.isDirectory() ? deep(join(dir, item.name)) : [join(dir, item.name)]);
const executablePath = deep(join(process.env.PLAYWRIGHT_BROWSERS_PATH ?? join(homedir(), "Library/Caches/ms-playwright"), "chromium_headless_shell-1260")).find((path) => path.endsWith("/chrome-headless-shell"));
const work = mkdtempSync(join(tmpdir(), "places-"));
/** The board shows the same boats at all times, which an AI would believe. */
const blankBoard = (drawing) => {
  const blank = drawing.replace(/<text [^>]*y="-[^>]*>[^<]*<\/text>|<rect [^>]*height="32" rx="16"[^>]*><\/rect>/g, "");
  if (blank === drawing) throw new Error("the ferry board looks different now");
  return blank;
};
/** A drawing in an <img> sees no fonts of the page, so each one with letters gets its own. */
const FONT = `@font-face{font-family:"Noto Sans TC";font-weight:100 900;font-display:block;src:url(data:font/woff2;base64,${readFileSync(join(root, "web/octo-sans.woff2"), "base64")}) format("woff2")}`;
const letters = new Set(), ready = new Map();
const prepared = (name) => {
  if (ready.has(name)) return ready.get(name);
  let path = join(art, `${name}.svg`);
  if (!existsSync(path)) throw new Error(`${path} is missing`);
  const original = readFileSync(path, "utf8");
  let drawing = /^\w+\/pier-/.test(name) ? blankBoard(original) : original;
  const texts = drawing.match(/<text\b[^]*?<\/text>/g) ?? [];
  for (const text of texts) {
    if (!/^<text [^>]*font-family="(&quot;)?Noto Sans TC\b/.test(text)) throw new Error(`${path} has letters in another font: ${text}`);
    letters.add(text);
  }
  if (texts.length) drawing = drawing.replace(/<svg\b[^>]*>/, (tag) => `${tag}<style>${FONT}</style>`);
  if (drawing !== original) writeFileSync(path = join(work, `${name.replaceAll("/", "-")}.svg`), drawing);
  ready.set(name, path);
  return path;
};
const image = (name, x, y, width) => `<img src="${pathToFileURL(prepared(name))}" style="left:${x}px;top:${y}px;width:${width}px">`;

/** Asks the browser which font it takes for each letter. */
const checkLetters = async (page) => {
  await page.setContent(`<style>${FONT} b{font:700 20px "Noto Sans TC";white-space:pre}</style><p>${[...letters].join("")}</p>`);
  const all = await page.evaluate(async () => {
    const all = [...new Set(document.querySelector("p").textContent)];
    document.body.replaceChildren(...all.map((letter) => Object.assign(document.createElement("b"), {textContent: letter})));
    await document.fonts.load('700 20px "Noto Sans TC"', all.join(""));
    return all;
  });
  const cdp = await page.context().newCDPSession(page);
  await cdp.send("DOM.enable");
  await cdp.send("CSS.enable");
  const {root: {nodeId}} = await cdp.send("DOM.getDocument");
  const {nodeIds} = await cdp.send("DOM.querySelectorAll", {nodeId, selector: "b"});
  const missing = [];
  for (const [n, nodeId] of nodeIds.entries()) {
    const {fonts} = await cdp.send("CSS.getPlatformFontsForNode", {nodeId});
    if (!fonts.length || fonts.some(({isCustomFont}) => !isCustomFont)) missing.push(all[n]);
  }
  if (missing.length) throw new Error(`web/octo-sans.woff2 has no ${missing.map((letter) => `${letter} (U+${letter.codePointAt(0).toString(16).toUpperCase().padStart(4, "0")})`).join(", ")}`);
};

/** Chromium adds a colour profile, which only says sRGB; TestPictureOf wants the picture alone. */
const pictureAlone = (file) => {
  for (let at = 12; at < file.length;) {
    const size = file.readUInt32LE(at + 4), end = at + 8 + size + size % 2;
    if (file.toString("latin1", at, at + 4) === "VP8 ") {
      const head = Buffer.from("RIFF\0\0\0\0WEBP", "latin1");
      head.writeUInt32LE(4 + end - at, 4);
      return Buffer.concat([head, file.subarray(at, end)]);
    }
    at = end;
  }
  throw new Error("the browser made no lossy WebP");
};
const webp = async (page, png) => pictureAlone(Buffer.from(await page.evaluate(async ([png, quality]) => {
  const image = new Image();
  image.src = `data:image/png;base64,${png}`;
  await image.decode();
  const canvas = Object.assign(document.createElement("canvas"), {width: image.width, height: image.height});
  canvas.getContext("2d", {alpha: false}).drawImage(image, 0, 0);
  return canvas.toDataURL("image/webp", quality).split(",")[1];
}, [png.toString("base64"), QUALITY]), "base64"));

const browser = await chromium.launch({executablePath});
try {
  const plans = islands.map(({id, cells}) => {
    const cols = Math.max(...cells.map(({col}) => col + 1)), rows = Math.max(...cells.map(({row}) => row + 1));
    const [w, h] = [cols * TILE.w + 2 * MARGIN, rows * TILE.h + 2 * MARGIN];
    const foot = ({col, row}) => [MARGIN + (col + 0.5) * TILE.w, MARGIN + (row + 1) * TILE.h];
    const views = ["day", "dusk", "night"].flatMap((sky) => [false, true].map((xmas) => {
      const parts = [image(`${id}/ground-${sky}`, w / 2 - cols * TILE.w / 2 - 90, MARGIN - 90, cols * TILE.w + 180)];
      for (let row = 0; row < rows; row++) {
        const line = cells.filter((cell) => cell.row === row);
        for (const cell of line) {
          const [x, y] = foot(cell);
          parts.push(image(`${id}/${cell.id}-${sky}`, x - 225, y - 370, 450));
          if (xmas && dressed.has(`${id}/${cell.id}`)) parts.push(image(`xmas/${id}/${cell.id}`, x - 225, y - 370, 450));
        }
        for (const cell of line) {
          const table = tables[id]?.[cell.id], [x, y] = foot(cell);
          if (table) parts.push(image(`table/${table.variant}-empty-${sky}`, x - 130, y + table.y - 152, 260));
        }
      }
      return {end: `${sky}${xmas ? "-xmas" : ""}`, html: `<!DOCTYPE html><style>body{margin:0;background:${SEA[sky]}}img{position:absolute}</style>${parts.join("")}`};
    }));
    return {id, cells, w, h, foot, views};
  });
  const desk = await browser.newPage();
  await checkLetters(desk);
  for (const {id, cells, w, h, foot, views} of plans) {
    const page = await browser.newPage({viewport: {width: w, height: h}, reducedMotion: "reduce"});
    mkdirSync(join(to, id), {recursive: true});
    for (const {end, html} of views) {
      const file = join(work, "island.html");
      writeFileSync(file, html);
      await page.goto(pathToFileURL(file).href);
      for (const cell of cells) {
        const [x, y] = foot(cell);
        const png = await page.screenshot({clip: {x: x + FRAME.left, y: y + FRAME.top, width: FRAME.w, height: FRAME.h}});
        writeFileSync(join(to, id, `${cell.id}-${end}.webp`), await webp(desk, png));
      }
    }
    await page.close();
    console.log(id, cells.length * 6);
  }
} finally {
  await browser.close();
  rmSync(work, {recursive: true});
}
