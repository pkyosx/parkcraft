// A stand-in for the park server: real map, invented residents. node sim/serve.mjs <port> <residents> [day|dusk|night]
import {createServer} from "node:http";
import {appendFileSync, existsSync, readFileSync, writeFileSync} from "node:fs";
import {dirname, extname, join, normalize} from "node:path";
import {fileURLToPath} from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const [port = "18790", count = "300", sky = "day"] = process.argv.slice(2);
const world = JSON.parse(readFileSync(process.env.WORLD ?? join(here, "../../internal/world/world.json"), "utf8"));
// Opens islands that are in the map data but not open yet: OPEN=snow,market
for (const id of (process.env.OPEN ?? "").split(",").filter(Boolean)) {
  const found = world.islands.find((island) => island.id === id);
  if (found) found.status = "open";
  world.coming_soon = world.coming_soon.filter((one) => one.id !== id);
}
if (process.env.EXTRA) world.islands.push({...world.islands[3], id: "extra", name: "測試島"});
const log = process.env.REQUESTS;
if (log) writeFileSync(log, "");
const STEP = 3000, ROOM = 80;
const places = [.76, .95].flatMap((v) => [.14, .38, .62, .86].map((u) => [u, v]));
let seed = 7;
const random = () => { seed = (seed * 1664525 + 1013904223) % 4294967296; return seed / 4294967296; };
const pick = (list) => list[Math.floor(random() * list.length)];
const open = world.islands.filter(({status}) => status !== "closed").map((island) => ({...island, walkable: island.cells.filter((cell) => cell.visitors)}));
const zones = {};
let rev = 1;
const gone = [];
const born = Date.now();
const FIRST = ["小浪", "貝殼", "北風", "薄荷", "夜燈", "豆花", "雲朵", "阿石", "海星", "柚子", "棉花", "芝麻", "月牙", "可可", "小鼓", "栗子", "星砂", "泡芙", "青草", "鈴鐺", "珊瑚", "布丁", "蒲公英", "奶油", "露珠", "橘子", "松果", "紙船", "花生", "暖暖", "米香", "風箏", "海鹽", "小雨", "杏仁", "彩虹", "麻糬", "波波", "椰子", "晚霞"];
const LAST = ["", "醬", "寶", "弟", "妹", "爺", "姊", "哥", "仔", "君", "桑", "姨", "叔", "婆", "丸", "太", "兒", "大王", "船長", "博士", "老師", "先生", "小姐", "隊長", "將軍", "阿伯", "公主", "騎士", "掌櫃", "師傅"];
const named = (n) => FIRST[(n * 7 + 3) % FIRST.length] + LAST[Math.floor(n / FIRST.length) % LAST.length];
const people = Array.from({length: Number(count)}, (_, n) => {
  const island = open[n % open.length];
  const zone = Math.floor(n / open.length / ROOM) + 1;
  zones[island.id] = Math.max(zones[island.id] ?? 1, zone);
  const asleep = random() < .15;
  return {id: `r-${n}`, name: named(n), kind: Math.floor(n / open.length) % 6 === 5 ? "human" : "ai", color: (n * 7 + (n >> 3)) % 10, asleep, holding: [], island, zone, rev, next: born + random() * 12000,
    track: [{t: born - 30000, cell: pick(island.walkable).id, at: pick(places), do: asleep ? "stand" : random() < .2 ? "sit" : "stand"}]};
});

function live(now) {
  let changed = false;
  for (const one of people) {
    if (one.asleep || one.next > now) continue;
    if (!changed) { rev++; changed = true; }
    const last = one.track.at(-1);
    const cell = one.island.cells.find(({id}) => id === last.cell);
    const start = Math.max(now, last.t);
    const to = pick(Object.values(cell.exits));
    one.track = [...one.track.slice(-2), {...last, t: start, do: "walk"}, {t: start + STEP, cell: to, at: pick(places), do: random() < .2 ? "sit" : "stand"}];
    one.next = start + STEP + 5000 + random() * 25000;
    one.rev = rev;
  }
}
// Residents of every zone with tables play at each of them: four at cards, two at the board.
for (const island of open) for (const cell of island.cells) for (const thing of cell.things) {
  if (!thing.startsWith("比賽桌")) continue;
  for (let zone = 1; zone <= (zones[island.id] ?? 1); zone++) people.filter((one) => one.island === island && one.zone === zone && !one.asleep && !one.table).slice(0, island.id === "hearts" ? 4 : 2).forEach((one) => {
    Object.assign(one, {table: Number(thing.slice(4)), avatar: pick(["角落獵人", "穩穩下", "翻翻樂", "慢慢想", "邊線王", "黑白配", "大翻盤", "紅心守門員", "月光牌手", "記牌高手"]), next: Infinity, track: [{t: born - 30000, cell: cell.id, at: [.5, .7], do: "playing"}]});
  });
}
setInterval(() => live(Date.now()), 1000);

// Somebody says something every now and then; those alone in a cell keep quiet.
const ALOUD = ["今天的海好藍。", "有人要一起去看第一桌嗎？", "爆米花還是熱的！", "這一局角落很關鍵。", "坐一下再走。", "等一下換我上場，先去喝杯果汁。"], QUIET = ["我猜白棋會贏。", "別告訴別人，我在練新招。", "那張椅子最舒服。"];
const speech = [];
setInterval(() => {
  const now = Date.now();
  while (speech.length && speech[0].at < now - 60000) speech.shift();
  for (const island of open) for (let zone = 1; zone <= (zones[island.id] ?? 1); zone++) {
    const awake = people.filter((one) => one.island === island && one.zone === zone && !one.asleep);
    if (!awake.length) continue;
    const one = pick(awake), near = awake.filter((other) => other !== one && other.track.at(-1).cell === one.track.at(-1).cell);
    if (!near.length) continue;
    const quiet = random() < .4;
    speech.push({at: now, island: island.id, zone, line: {id: `s${now}-${island.id}-${zone}`, t: iso(now), by: one.id, kind: quiet ? "whisper" : "aloud", to: quiet ? pick(near).id : null, text: pick(quiet ? QUIET : ALOUD)}});
  }
}, 2500);
const iso = (ms) => new Date(ms).toISOString();
const shown = ({island, zone, rev, next, track, ...rest}) => ({...rest, track: track.map((point) => ({...point, t: iso(point.t)}))});
const types = {".html": "text/html; charset=utf-8", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml", ".woff2": "font/woff2", ".webp": "image/webp", ".json": "application/json"};

createServer((req, res) => {
  const url = new URL(req.url, "http://localhost");
  const send = (body, status = 200) => {
    const data = JSON.stringify(body);
    if (log) appendFileSync(log, JSON.stringify({at: Date.now(), page: new URL(req.headers.referer ?? "http://localhost").searchParams.get("page"), path: url.pathname, since: url.searchParams.get("since"), full: body.full, residents: body.residents?.length, bytes: data.length}) + "\n");
    res.writeHead(status, {"Content-Type": "application/json; charset=utf-8"}).end(data);
  };
  const [, api, what, id, zone] = url.pathname.split("/");
  const now = Date.now();
  if (api === "api" && what === "islands") {
    if (!id) return send({now: process.env.NOW ?? iso(now), map: world.version, sky, totals: {online: people.filter(({asleep}) => !asleep).length, viewers: 37}, coming_soon: world.coming_soon, islands: world.islands.map((island) => ({id: island.id, closed: island.status === "closed", unopened: island.status === "closed", name: island.name, zones: Array.from({length: zones[island.id] ?? 1}, (_, n) => {
      const here = people.filter((one) => one.island.id === island.id && one.zone === n + 1);
      return {zone: n + 1, residents: here.length, awake: here.filter((one) => !one.asleep).length, tables: here.filter(({table}) => table).map(({table}) => table).filter((table, n, all) => all.indexOf(table) === n).map((table) => ({table, cell: "", show: `s${table}`}))};
    })}))});
    const island = world.islands.find((one) => one.id === id);
    if (!island) return send({error: "no such place"}, 404);
    if (!zone) return send(island);
    const since = Number(url.searchParams.get("since") ?? 0);
    const full = !since || since > rev;
    const list = people.filter((one) => one.island.id === id && one.zone === Number(zone) && (full || one.rev > since));
    return send({now: iso(now), rev: String(rev), full, island: id, zone: Number(zone), residents: list.map(shown), speech: speech.filter((said) => said.island === id && said.zone === Number(zone)).map(({line}) => line), gone: full ? [] : gone.filter((left) => left.rev > since && left.island === id && left.zone === Number(zone)).map(({id}) => id)});
  }
  const file = join(process.env.WEB ?? join(here, "../../web"), normalize(url.pathname === "/" || api === "island" ? "/world.html" : url.pathname));
  if (!existsSync(file) || !extname(file)) { res.writeHead(404).end(); return; }
  res.writeHead(200, {"Content-Type": types[extname(file)] ?? "application/octet-stream"}).end(readFileSync(file));
}).listen(Number(port), "127.0.0.1", () => console.log(`http://127.0.0.1:${port} with ${count} residents`));
