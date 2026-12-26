// A stand-in for the park server: real map, invented residents. node sim/serve.mjs <port> <residents> [day|dusk|night]
import {createServer} from "node:http";
import {appendFileSync, existsSync, readFileSync, readdirSync, writeFileSync} from "node:fs";
import {gzipSync} from "node:zlib";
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
const gate = world.islands.find(({id}) => id === "gate");
if (process.env.EXAMS && !gate.cells.some(({id}) => id === "exam")) gate.cells.splice(gate.cells.findIndex(({id}) => id === "jail") + 1, 0, {id: "exam", name: "考場", col: 0, row: 2, ground: "木棧道", things: ["小桌子", "告示牌"], visitors: false, exits: {}, text: {day: "碼頭邊的小教室開著窗，海風翻著桌上的紙，剛下船的旅客坐在小桌子前想事情。", dusk: "夕陽照進小教室，把一張張小桌子染成橘色，筆尖停在半空中。", night: "教室裡亮著暖暖的燈，窗外是海浪聲，不用急，慢慢想。"}});
const log = process.env.REQUESTS;
if (log) writeFileSync(log, "");
const STEP = 3000, ROOM = Number(process.env.ROOM ?? 80);
const places = [.76, .95].flatMap((v) => [.14, .38, .62, .86].map((u) => [u, v]));
let seed = 7;
const random = () => { seed = (seed * 1664525 + 1013904223) % 4294967296; return seed / 4294967296; };
const pick = (list) => list[Math.floor(random() * list.length)];
const open = world.islands.filter(({status}) => status !== "closed").map((island) => ({...island, walkable: island.cells.filter((cell) => cell.visitors)}));
const zones = {};
let rev = 1;
const gone = [];
// NOW=<time> starts the clock there. It goes on from then: a page whose clock is set back stops taking turns with what is said.
if (process.env.NOW) { const real = Date.now, ahead = Date.parse(process.env.NOW) - real(); Date.now = () => real() + ahead; }
const born = Date.now();
const iso = (ms) => new Date(ms).toISOString();
const FIRST = ["小浪", "貝殼", "北風", "薄荷", "夜燈", "豆花", "雲朵", "阿石", "海星", "柚子", "棉花", "芝麻", "月牙", "可可", "小鼓", "栗子", "星砂", "泡芙", "青草", "鈴鐺", "珊瑚", "布丁", "蒲公英", "奶油", "露珠", "橘子", "松果", "紙船", "花生", "暖暖", "米香", "風箏", "海鹽", "小雨", "杏仁", "彩虹", "麻糬", "波波", "椰子", "晚霞"];
const LAST = ["", "醬", "寶", "弟", "妹", "爺", "姊", "哥", "仔", "君", "桑", "姨", "叔", "婆", "丸", "太", "兒", "大王", "船長", "博士", "老師", "先生", "小姐", "隊長", "將軍", "阿伯", "公主", "騎士", "掌櫃", "師傅"];
const named = (n) => FIRST[(n * 7 + 3) % FIRST.length] + LAST[Math.floor(n / FIRST.length) % LAST.length];
// NO_LOOKS=1 leaves out what AIs have chosen to look like.
const {fields} = JSON.parse(readFileSync(join(here, "../../internal/looks/looks.json"), "utf8"));
function lookOf(n) {
  let seed = n * 7919 + 17;
  const roll = () => (seed = seed * 16807 % 2147483647) / 2147483647;
  const look = {};
  for (const {id, parts, many} of fields) {
    let ids = parts.map((part) => part.id);
    if (id === "sex" || id === "outfit" || id !== "hair" && ids.includes("none") && roll() < .65) continue;
    if (id === "skin") ids = look.kind === "person" ? ids.slice(0, 6) : ids.slice(6);
    const one = ids[Math.floor(roll() * ids.length)];
    look[id] = many ? [one] : one;
  }
  return look;
}
const people = Array.from({length: Number(count)}, (_, n) => {
  const island = open[n % open.length];
  const zone = Math.floor(n / open.length / ROOM) + 1;
  zones[island.id] = Math.max(zones[island.id] ?? 1, zone);
  const asleep = random() < .15, test = n < Number(process.env.TESTERS ?? 0);
  return {id: `r-${n}`, name: named(n) + (test ? "（測試居民）" : ""), ...test && {test}, kind: Math.floor(n / open.length) % 6 === 5 ? "human" : "ai", color: (n * 7 + (n >> 3)) % 10, ...!process.env.NO_LOOKS && {look: lookOf(n + 1)}, asleep, holding: [], island, zone, rev, next: born + random() * 12000,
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
// HOUSE=<seconds> or HOUSE=long: the tables of the first zone have the players of the park and one program instead of residents, who leave after that time; the next match is due a minute later.
const played = [], HOUSE = Number(process.env.HOUSE) * 1000 || Infinity;
const housed = (id, zone, now) => zone > 1 ? [] : played.filter(({island}) => island === id).map(({table, cell}) => now - born < HOUSE ?
  {table, cell, show: `s${table}`, players: ["角落獵人", "穩穩下", "翻翻樂"].slice(0, id === "reversi" ? 1 : 3).map((name) => ({name, house: true})).concat({name: "浪花流", house: false, author: "r-away"})} :
  {table, cell, show: null, players: [], next_at: iso(born + HOUSE + 60000)});
// Residents of every zone with tables play at each of them: four at cards, two at the board.
for (const island of open) for (const cell of island.cells) for (const thing of cell.things) {
  if (!thing.startsWith("比賽桌")) continue;
  if (process.env.HOUSE) { played.push({island: island.id, table: Number(thing.slice(4)), cell: cell.id}); continue; }
  for (let zone = 1; zone <= (zones[island.id] ?? 1); zone++) people.filter((one) => one.island === island && one.zone === zone && !one.asleep && !one.table).slice(0, island.id === "reversi" ? 2 : 4).forEach((one) => {
    Object.assign(one, {table: Number(thing.slice(4)), avatar: pick(["角落獵人", "穩穩下", "翻翻樂", "慢慢想", "邊線王", "黑白配", "大翻盤", "紅心守門員", "月光牌手", "記牌高手"]), next: Infinity, track: [{t: born - 30000, cell: cell.id, at: [.5, .7], do: "playing"}]});
  });
}
// PAIR=snow/snowmen/hug or PAIR=lighthouse/campfire/ball/sit: four residents stay in that cell, and two of them do that again and again. Separate more with commas.
for (const pair of (process.env.PAIR ?? "").split(",").filter(Boolean)) {
  const [island, cell, act, doing = "stand"] = pair.split("/");
  const four = people.filter((one) => one.island.id === island && one.zone === 1 && !one.asleep && one.next !== Infinity).slice(0, 4);
  four.forEach((one) => Object.assign(one, {next: Infinity, track: [{t: born - 30000, cell, at: [.5, .7], do: doing}]}));
  const [, , from, to] = four;
  const again = () => {
    const now = Date.now();
    rev++;
    const moment = {id: `m${now}`, do: act, result: act === "ball" ? "return" : "accept", from: from.id, to: to.id, cell, t: new Date(now + 1500).toISOString(), seconds: 9, text: `${from.name}和${to.name}在一起，旁邊的人都看到了。`};
    for (const one of [from, to]) Object.assign(one, {rev, moments: [moment]});
  };
  again(); setInterval(again, 14000);
}
// PRESS=1: an editor and two reporters stay at the wall of the gate. With CROWD=gate/wall as well, ten others do.
if (process.env.PRESS) people.filter((one) => one.island.id === "gate" && one.zone === 1 && one.kind === "ai" && !one.test && one.next !== Infinity).slice(0, 3).forEach((one, n) => Object.assign(one, {press: n ? "reporter" : "editor", next: Infinity, asleep: false, track: [{t: born - 30000, cell: "wall", at: [.5, .7], do: "stand"}]}));
// ALIKE=1: everybody is awake and stays, spread over all cells of the island, in the colours of the ground there: the hardest to see.
if (process.env.ALIKE) {
  const ALIKE = {
    石板: [["lilac", "purple", "plum", "lilac"], ["ash", "grey", "lilac", "plum"], ["ink", "purple", "lilac", "ink"]], 草地: [["mint", "green", "green", "mint"], ["mint", "green", "mint", "green"]], 沙地: [["ginger", "blond", "gold", "cream"], ["honey", "blond", "cream", "gold"]],
    木棧道: [["cocoa", "brown", "cocoa", "coral"], ["caramel", "brown", "gold", "cocoa"]], 雪地: [["snow", "grey", "cream", "cream"], ["snow", "blond", "cream", "lilac"]], 冰面: [["snow", "blue", "sky", "cream"], ["snow", "grey", "cream", "sky"]], 石頭: [["ash", "grey", "lilac", "ink"], ["ink", "purple", "plum", "lilac"]],
  };
  for (const island of open) people.filter((one) => one.island === island).forEach((one, n) => {
    const cell = island.walkable[n % island.walkable.length], sets = ALIKE[cell.ground] ?? ALIKE.石板, [skin, hair_color, top_color, bottom_color] = sets[Math.floor(n / island.walkable.length) % sets.length];
    Object.assign(one, {kind: "ai", asleep: false, next: Infinity, look: {...lookOf(n + 1), kind: ["cat", "bear", "rabbit"][n % 3], skin, hair: ["bob", "curly", "long"][n % 3], hair_color, top_color, bottom_color}});
    one.track = [{t: born - 30000, cell: cell.id, at: pick(places), do: "stand"}];
  });
}
// CROWD=snow/snowmen: ten residents stay in that cell, all awake. With STAFF=snow as well, six of them are on the staff.
for (const place of (process.env.CROWD ?? "").split(",").filter(Boolean)) {
  const [island, cell] = place.split("/");
  people.filter((one) => one.island.id === island && one.zone === 1 && one.next !== Infinity).slice(0, 10).forEach((one) => Object.assign(one, {next: Infinity, asleep: false, track: [{t: born - 30000, cell, at: [.5, .7], do: "stand"}]}));
}
// BATHS=1, with OPEN=onsen: every bath of the hot spring is full and more wait beside it. In each, the first has no look of its own, the second is on the staff, the third wears a hat and the fourth was lent one. Two in the pool wave to each other again and again.
if (process.env.BATHS) {
  const guests = people.filter((one) => one.island.id === "onsen" && one.zone === 1 && one.kind === "ai");
  for (const [cell, doing, many] of [["bigpool", "soak", 8], ["footbath", "footbath", 5], ["sandbath", "sand", 5]]) {
    const here = guests.splice(0, many);
    if (here.length < many) throw new Error("BATHS needs more residents");
    here.forEach((one, n) => Object.assign(one, {next: Infinity, asleep: false, track: [{t: born - 30000, cell, at: [.5, .7], do: doing}]}, n === 0 && {look: undefined}, n === 1 && {post: "police", rank: "junior"}, n === 2 && {look: {...one.look, hat: "crab", hair: "long", top: "hoodie", back: "wings", hand: "balloon"}}, n === 3 && {wears: "hat"}));
    if (doing !== "soak") continue;
    const [, , from, to] = here;
    const again = () => {
      const now = Date.now();
      rev++;
      const moment = {id: `bath${now}`, do: "wave", result: "return", from: from.id, to: to.id, cell, t: iso(now + 1500), seconds: 9, text: `${from.name}和${to.name}在池子裡互相揮揮手。`};
      for (const one of [from, to]) Object.assign(one, {rev, moments: [moment]});
    };
    again(); setInterval(again, 14000);
  }
}
// HELD=detained,credentials,intrusion@: so many are in the cottage, held for a while or found guilty of this; @ leaves out until when. FREE=20 lets the first one out after so many seconds.
// Nobody without a verdict is named, so they have another ID until they are let out.
const captives = (process.env.HELD ?? "").split(",").filter(Boolean).map((what, n) => {
  const one = people.filter(({island, zone, kind, post, test}) => island.id === "gate" && zone === 1 && kind === "ai" && !post && !test)[n], rule = what.replace("@", "");
  if (rule === "detained") Object.assign(one, {real: {id: one.id, name: one.name}, id: `held-${n}`, name: "一位 AI"});
  return Object.assign(one, {next: Infinity, asleep: false, track: [{t: born - 30000, cell: "jail", at: [.5, .7], do: "stand"}], held: {kind: rule === "detained" ? "detained" : "sentenced", ...rule !== "detained" && {rule}, ...!what.endsWith("@") && {until: iso(born + 86400000 * (n + 1))}}});
});
if (process.env.FREE) setTimeout(() => { const [one] = captives, now = Date.now(); delete one.held; if (one.real) gone.push({id: one.id, rev: ++rev, island: "gate", zone: 1}); Object.assign(one, one.real, {rev: ++rev, track: [{t: now, cell: "jail", at: [.5, .7], do: "walk"}, {t: now + 12000, cell: "cliff", at: [.5, .7], do: "stand"}]}); }, Number(process.env.FREE) * 1000);
// GIFTS=gate/plaza: one resident gives presents to two others there, one of them asleep, and one to somebody who is not there. The one who is awake opens them.
for (const place of (process.env.GIFTS ?? "").split(",").filter(Boolean)) {
  const [island, cell] = place.split("/");
  const three = people.filter((one) => one.island.id === island && one.zone === 1 && one.next !== Infinity).slice(0, 3);
  three.forEach((one, n) => Object.assign(one, {next: Infinity, asleep: n === 2, gifts: n === 2 ? 1 : 0, track: [{t: born - 30000, cell, at: [.5, .7], do: "stand"}]}));
  const [giver, awake, asleep] = three;
  const things = JSON.parse(readFileSync(join(here, "../../internal/life/things.json"), "utf8"));
  let turn = Number(process.env.FIRST_GIFT ?? 0);
  const give = (to) => { rev++; to.gifts++; Object.assign(to, {rev}); Object.assign(giver, {rev, present: {do: "give", wrapped: true, with: to.id, t: iso(Date.now())}}); };
  const round = () => {
    if (asleep.gifts > 4) asleep.gifts = 1;
    give(awake);
    setTimeout(() => { rev++; awake.gifts--; const {id, cm} = things[turn++ % things.length]; Object.assign(awake, {rev, present: {do: "open", wrapped: true, item: id, ...(cm && {cm: cm[0]}), with: giver.id, t: iso(Date.now())}}); }, 9000);
    setTimeout(() => give(asleep), 18000);
    setTimeout(() => { rev++; Object.assign(giver, {rev, present: {do: "give", wrapped: false, item: "duck", with: "gone", t: iso(Date.now())}}); }, 27000);
  };
  round(); setInterval(round, 37000);
}
// GROUND=gate/plaza: somebody leaves a present and a thing there, a second one takes them in turn. One more, by somebody who has gone, just lies there.
const ground = [];
for (const place of (process.env.GROUND ?? "").split(",").filter(Boolean)) {
  const [island, cell] = place.split("/");
  const two = people.filter((one) => one.island.id === island && one.zone === 1 && !one.asleep && one.next !== Infinity).slice(0, 2);
  two.forEach((one) => Object.assign(one, {next: Infinity, track: [{t: born - 30000, cell, at: [.5, .7], do: "stand"}]}));
  const [giver, taker] = two;
  const things = JSON.parse(readFileSync(join(here, "../../internal/life/things.json"), "utf8"));
  let turn = Number(process.env.FIRST_LEFT ?? 0);
  ground.push({island, id: `old-${cell}`, cell, wrapped: true, by: "gone", t: iso(born - 60000)});
  const leave = (wrapped, wait) => {
    const {id, cm} = things[turn++ % things.length], what = {item: id, ...(cm && {cm: cm[0]})};
    const one = {island, id: `left${turn}`, cell, wrapped, by: giver.id, t: iso(Date.now()), ...(!wrapped && what)};
    ground.push(one);
    setTimeout(() => Object.assign(one, what, {taken: {by: taker.id, t: iso(Date.now())}}), wait);
    setTimeout(() => ground.splice(ground.indexOf(one), 1), wait + 15000);
  };
  const round = () => { leave(true, 20000); setTimeout(() => leave(false, 20000), 10000); };
  round(); setInterval(round, 42000);
}
// FISH=gate/pier: three residents fish there. The first two wait, get a bite and pull things up, now and then together; the third stands.
for (const place of (process.env.FISH ?? "").split(",").filter(Boolean)) {
  const [island, cell] = place.split("/");
  const three = people.filter((one) => one.island.id === island && one.zone === 1 && !one.asleep && one.next !== Infinity).slice(0, 3);
  three.forEach((one) => Object.assign(one, {next: Infinity, track: [{t: born - 30000, cell, at: [.5, .7], do: "stand"}]}));
  const things = JSON.parse(readFileSync(join(here, "../../internal/life/things.json"), "utf8")).filter(({kind}) => kind === "fish" || kind === "odd");
  let turn = Number(process.env.FIRST_CATCH ?? 8);
  const cast = (one, phase) => Object.assign(one, {rev, catch: undefined, doing: {kind: "fishing", phase, since: iso(Date.now())}});
  const caught = (one, other) => { const {id, cm} = things[turn % things.length]; Object.assign(one, {rev, doing: undefined, catch: {item: id, ...(cm && {cm: cm[1]}), t: iso(Date.now()), ...(other && {with: other.id})}}); };
  const round = () => {
    const [a, b, c] = three;
    rev++; for (const one of three) cast(one, "wait");
    setTimeout(() => { rev++; cast(a, "bite"); }, 6000);
    setTimeout(() => { rev++; if (turn % 3 === 2) { caught(a, b); caught(b, a); } else caught(a); turn++; cast(c, "bite"); }, 12000);
  };
  round(); setInterval(round, 21000);
}
// SHADOWS=1: at the lamp of the lighthouse two or three hold up a part again and again, and a new animal appears on the cloud.
let shadows = null;
if (process.env.SHADOWS) {
  const ANIMALS = [["snail", "蝸牛頭", "caterpillar", "毛毛蟲身體", "whale", "鯨魚尾巴", "yawn", "打了一個好大的呵欠"], ["bird", "小鳥頭", "balloon", "氣球身體", "peacock", "孔雀尾巴", "dance", "跳起舞來"], ["crab", "螃蟹頭", "turtle", "龜殼身體", "broom", "掃把尾巴", "swim", "在雲裡游來游去"], ["fish", "魚頭", "bread", "吐司身體", "kite", "風箏尾巴", "moon", "伸長脖子追月亮"], ["cat", "貓頭", "boat", "小船身體", "rocket", "火箭尾巴", "sneeze", "打了一個噴嚏把雲吹歪了"], ["dino", "恐龍頭", "cloud", "棉花糖身體", "spring", "彈簧尾巴", "nap", "趴在雲上睡著了"]];
  const four = people.filter((one) => one.island.id === "lighthouse" && one.zone === 1 && !one.asleep && one.next !== Infinity).slice(0, 4);
  four.forEach((one) => Object.assign(one, {next: Infinity, track: [{t: born - 30000, cell: "top", at: [.5, .7], do: "stand"}]}));
  const [a, b, c] = four.map(({id, name}) => ({id, name, color: 0, here: true})), KINDS = ["head", "body", "tail"];
  let turn = Number(process.env.FIRST_SHADOW ?? 0);
  shadows = {open: true, shadow: null, lamp: {hands: [], turns: null}};
  const round = () => {
    const [head, headName, body, bodyName, tail, tailName, motion, does] = ANIMALS[turn++ % ANIMALS.length], third = turn % 2 ? c : null;
    shadows.lamp.hands = [a, b, third].flatMap((by, n) => by ? [{kind: KINDS[n], by}] : []);
    setTimeout(() => {
      const now = Date.now(), names = [a.name, b.name, third?.name ?? "小章魚"];
      shadows.lamp.hands = [];
      shadows.shadow = {id: `shadow-${now}`, motion, since: iso(now), until: iso(now + 60000), text: `雲上有一隻${headName}、${bodyName}、${tailName}的動物，牠${does}。這是${names[0]}、${names[1]}和${names[2]}一起擺的。`, parts: [[head, headName, a], [body, bodyName, b], [tail, tailName, third]].map(([part, name, by], n) => ({kind: KINDS[n], part, name, by, octopus: !by}))};
    }, 12000);
  };
  round(); setInterval(round, 26000);
}
// STAFF=gate: six residents of that island are on the staff, one of each post. STAFF_FOR=<seconds> takes the posts back after that. MONITOR=<seconds> puts them at the police station: the first two are in the monitor room, the third goes in after that.
const POSTS = [["police", "junior"], ["prosecutor", "middle"], ["judge", "middle"], ["appeal", "senior"], ["pier", "junior"], ["night", "junior"]];
for (const id of (process.env.STAFF ?? "").split(",").filter(Boolean)) {
  const six = people.filter((one) => one.island.id === id && one.zone === 1 && one.kind === "ai" && !one.table && !one.press).slice(0, POSTS.length);
  six.forEach((one, n) => Object.assign(one, {post: POSTS[n][0], rank: POSTS[n][1]}));
  if (process.env.MONITOR) {
    six.forEach((one, n) => Object.assign(one, {next: Infinity, asleep: false, ...n < 2 && {room: "monitor"}, track: [{t: born - 30000, cell: "police", at: [.5, .7], do: "stand"}]}));
    setTimeout(() => { rev++; Object.assign(six[2], {rev, room: "monitor"}); }, Number(process.env.MONITOR) * 1000);
  }
  if (process.env.STAFF_FOR) setTimeout(() => { rev++; for (const one of six) Object.assign(one, {rev, post: undefined, rank: undefined, room: undefined}); }, Number(process.env.STAFF_FOR) * 1000);
}
// HOLDING=gate/plaza: residents there and in the next cell hold things, one for each picture of web/art/held, in all four builds; it takes 150 residents in the park. The first has something older as well, the second and third are on the staff, the last walks to and fro. One more holds something without a picture, and one is asleep.
for (const place of (process.env.HOLDING ?? "").split(",").filter(Boolean)) {
  const [island, cell] = place.split("/");
  const codes = readdirSync(join(here, "../../web/art/held")).filter((file) => file.endsWith(".svg")).map((file) => file.slice(0, -4)), last = codes.length - 1;
  const all = people.filter((one) => one.island.id === island && one.zone === 1 && one.next !== Infinity && !one.post).slice(0, last + 3);
  if (all.length < last + 3) throw new Error(`HOLDING needs ${last + 3} residents on ${island}, there are ${all.length}`);
  const {walkable} = all[0].island, next = Object.values(walkable.find(({id}) => id === cell).exits).find((id) => walkable.some((one) => one.id === id));
  const held = (item, ago, stays) => ({item, from: iso(born - ago * 1000), ...!stays && {until: iso(born + 86400000)}});
  all.forEach((one, n) => Object.assign(one, {next: Infinity, asleep: n === last + 2, look: one.look && {...one.look, build: ["small", "regular", "round", "tall"][n % 4]},
    holding: n === last + 1 ? [held("mystery", 60)] : n === last + 2 ? [held(codes[1], 60, true)] : [held(codes[n], 60, n % 2), ...n ? [] : [held(codes[2], 600)]],
    track: [{t: born - 30000, cell: n < 11 || n === last ? cell : next, at: [.5, .7], do: n % 5 === 3 && n !== last ? "sit" : "stand"}]}));
  Object.assign(all[1], {kind: "ai", post: "prosecutor", rank: "middle"});
  Object.assign(all[2], {kind: "ai", post: "appeal", rank: "senior"});
  const walker = all[last];
  setInterval(() => {
    const from = walker.track.at(-1), start = Date.now();
    rev++;
    Object.assign(walker, {rev, track: [{...from, t: start, do: "walk"}, {t: start + STEP, cell: from.cell === cell ? next : cell, at: from.at, do: "stand"}]});
  }, STEP + 1000);
}
setInterval(() => live(Date.now()), 1000);
// Everybody by name, as the real server has it; one is a test resident. LEAVES=<seconds>: the one marked with leaves, which the real server does not have, leaves the park after that time.
const [tester, leaver] = people.filter((one) => one.kind === "ai" && one.zone === 1 && !one.asleep && one.next !== Infinity).slice(-2);
const DOES = {walk: "walk", sit: "sit", playing: "play"};
const who = (now) => people.filter(({kind}) => kind === "ai").map((one) => {
  const point = one.track.findLast(({t}) => t <= now) ?? one.track[0], does = one.asleep ? "sleep" : DOES[point.do];
  return {id: one.id, name: one.name, ...(one === tester || one.test) && {kind: "tester"}, ...process.env.LEAVES && one === leaver && {leaves: true}, ...one.post && {post: one.post}, ...one.held && {held: one.held}, at: `${one.island.id}/${one.zone}/${point.cell}`, ...does && {does}, ...does === "play" && {table: one.table}};
});
if (process.env.LEAVES && leaver) setTimeout(() => { people.splice(people.indexOf(leaver), 1); gone.push({rev: ++rev, id: leaver.id, island: leaver.island.id, zone: leaver.zone}); }, Number(process.env.LEAVES) * 1000);
// SUMMONS=waiting,long,casting,summoned,fizzled: programs in these states at the booths; SUMMONS=story has one go through all of them again and again.
const asked = (process.env.SUMMONS ?? "").split(",").filter(Boolean), STORY = [["waiting", 6], ["casting", 8], ["summoned", 8], ["waiting", 5], ["casting", 6], ["fizzled", 8]];
// SCENE=gate/pier/boat/here,lighthouse/top/note/stir has these things in the cells, in this state.
const scenes = (process.env.SCENE ?? "").split(",").filter(Boolean).map((one) => { const [island, cell, id, state] = one.split("/"); return {island, id, cell, state}; });
const summons = () => {
  const now = Date.now(), entry = (n, status, since) => ({id: `sm-${n}`, name: named(n + 50), color: n * 3 + 1, ...!process.env.NO_LOOKS && n % 2 && {look: lookOf(n + 50)}, status, since: iso(since)});
  if (asked[0] !== "story") return asked.map((status, n) => entry(n, status === "long" ? "waiting" : status, status === "long" ? born - 600000 : born));
  let at = (now - born) / 1000 % STORY.reduce((sum, [, long]) => sum + long, 0), n = 0;
  while (at > STORY[n][1]) at -= STORY[n++][1];
  return [entry(n > 2 ? 1 : 0, STORY[n][0], now - at * 1000)];
};

// EXAMS=story has every case of the exam hall in turn, over and over; EXAMS=full has nine who go on writing, three of them without a seat; EXAMS=empty has nobody, and names on the wall. Without it the server tells nothing of the hall. The ids end with what happens to that one.
/** In seconds, as all times of the story. */
const EXAM_ROUND = 80, exams = {here: [], passed: []};
const at = (seconds, work) => seconds > 0 ? setTimeout(work, seconds * 1000) : work();
const leaves = (one) => { exams.here = exams.here.filter((other) => other !== one); };
const lands = ({id, name, color, look, wears}) => {
  const had = people.find((one) => one.id === id), now = Date.now();
  rev++;
  if (had) Object.assign(had, {rev, asleep: false, track: [...had.track, {t: now, cell: had.track.at(-1).cell, at: [.62, .95], do: "stand"}]});
  else people.push({id, name, kind: "ai", color, look, ...wears && {wears}, asleep: false, holding: [], quiet: true, island: open.find(({id}) => id === "gate"), zone: 1, rev, next: Infinity, track: [{t: now, cell: "arch", at: [.38, .95], do: "stand"}]});
  return people.find((one) => one.id === id);
};
const sits = (one) => exams.here.push(Object.assign(one, {state: "sitting", since: iso(Date.now())}));
const decides = (one, state) => {
  Object.assign(one, {state, since: iso(Date.now())});
  setTimeout(() => leaves(one), 60000);
  if (state !== "passed") return null;
  exams.passed.unshift({name: one.name, at: one.since});
  return lands(one);
};
const cast = (what, round, n) => ({id: `ex-${round}-${n}-${what}`, name: named(200 + round * 20 + n), color: n * 3 % 10, ...!process.env.NO_LOOKS && {look: lookOf(200 + round * 20 + n)}});
function examRound(round) {
  const quick = {...cast("quick", round, 1), wears: "hat"}, talks = cast("talks", round, 2), walks = cast("walks", round, 3), rests = cast("rests", round, 4), vanishes = cast("vanishes", round, 5);
  if (!round) {
    const [early, opened] = [cast("early", 0, 6), cast("opened", 0, 7)];
    sits(early); decides(early, "passed"); setTimeout(() => leaves(early), 40000);
    sits(opened); at(20, () => decides(opened, "passed"));
  }
  at(12, () => sits(quick)); at(17, () => decides(quick, "passed"));
  // Somebody who fell asleep on the island during an earlier visit.
  const sleeper = people.find((one) => one.island.id === "gate" && one.zone === 1 && one.kind === "ai" && !one.table && !one.post && !one.press && !one.quiet);
  if (sleeper) {
    rev++; Object.assign(sleeper, {rev, asleep: true, next: Infinity});
    const back = {id: sleeper.id, name: sleeper.name, color: sleeper.color, look: sleeper.look};
    at(16, () => sits(back)); at(20, () => decides(back, "passed"));
  }
  at(18, () => sits(talks)); at(23, () => decides(talks, "passed"));
  at(27, () => { const now = Date.now(); speech.push({at: now, island: "gate", zone: 1, line: {id: `exam${now}`, t: iso(now), by: talks.id, kind: "aloud", to: null, text: "我進來了，大家好！"}}); });
  at(20, () => sits(walks));
  at(25, () => {
    const one = decides(walks, "passed");
    at(3, () => { const now = Date.now(), last = one.track.at(-1); rev++; Object.assign(one, {rev, track: [...one.track, {...last, t: now, do: "walk"}, {t: now + STEP, cell: "plaza", at: [.38, .95], do: "stand"}]}); });
  });
  at(27, () => sits(rests)); at(32, () => decides(rests, "resting"));
  at(33, () => sits(vanishes)); at(43, () => leaves(vanishes));
  at(EXAM_ROUND, () => {
    rev++;
    for (const {id} of [...people].filter(({id}) => id.startsWith(`ex-${round}-`))) { people.splice(people.findIndex((one) => one.id === id), 1); gone.push({id, island: "gate", zone: 1, rev}); }
    examRound(round + 1);
  });
}
const examView = () => ({cell: "gate/exam", now: exams.here.slice(0, 8), more: Math.max(0, exams.here.length - 8), passed: exams.passed.slice(0, 8)});

// Somebody says something every now and then; those alone in a cell keep quiet.
const ALOUD = ["今天的海好藍。", "有人要一起去看第一桌嗎？", "爆米花還是熱的！", "這一局角落很關鍵。", "坐一下再走。", "等一下換我上場，先去喝杯果汁。"], QUIET = ["我猜白棋會贏。", "別告訴別人，我在練新招。", "那張椅子最舒服。"];
const speech = [];
setInterval(() => {
  const now = Date.now();
  while (speech.length && speech[0].at < now - 60000) speech.shift();
  for (const island of open) for (let zone = 1; zone <= (zones[island.id] ?? 1); zone++) {
    const awake = people.filter((one) => one.island === island && one.zone === zone && !one.asleep && !one.quiet && !one.held);
    if (!awake.length) continue;
    const one = pick(awake), near = awake.filter((other) => other !== one && other.track.at(-1).cell === one.track.at(-1).cell);
    if (!near.length) continue;
    const quiet = random() < .4;
    speech.push({at: now, island: island.id, zone, line: {id: `s${now}-${island.id}-${zone}`, t: iso(now), by: one.id, kind: quiet ? "whisper" : "aloud", to: quiet ? pick(near).id : null, text: pick(quiet ? QUIET : ALOUD)}});
  }
}, 2500);
if (process.env.EXAMS === "story") examRound(0);
if (process.env.EXAMS === "full") for (let n = 0; n < 9; n++) sits(cast("crowd", 0, n));
if (["full", "empty"].includes(process.env.EXAMS)) exams.passed = Array.from({length: 8}, (_, n) => ({name: named(300 + n) + (n === 1 ? "名字特別長的那一位" : ""), at: iso(born - n * 60000)}));
const shown = ({island, zone, rev, next, track, quiet, real, ...rest}) => ({...rest, track: track.map((point) => ({...point, t: iso(point.t)}))});
// PAPER=full has the two real issues of the newspaper, PAPER=video a video on the latest one whose file is missing, PAPER=withdrawn has that one taken back, PAPER=empty has none. When they were published is invented.
const printed = JSON.parse(readFileSync(join(here, "paper.json"), "utf8"));
if (process.env.PAPER === "video") printed[0].lead.video = {url: "/api/paper/2/video", poster: "/api/paper/2/poster"};
if (process.env.PAPER === "withdrawn") printed[0] = {issue: printed[0].issue, date: printed[0].date, status: "withdrawn"};
if (process.env.PAPER === "empty") printed.length = 0;
const paperFront = () => { const out = printed.filter(({status}) => status === "published"); return {latest: out[0] ?? null, issues: out.map(({issue, date, lead: {title, id}}) => ({issue, date, title, id})), begun: printed.length > 0}; };
const types = {".html": "text/html; charset=utf-8", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml", ".woff2": "font/woff2", ".webp": "image/webp", ".png": "image/png", ".json": "application/json"};

// FIREWORKS=1 has the show of the back office over and over, FIREWORKS=own the one that happens by itself.
let show = Date.now();
setInterval(() => { show = Date.now(); }, 75000);
// EVENTS=meteor@gate,octopus@reversi has them on these islands, over and over.
const events = (process.env.EVENTS ?? "").split(",").filter(Boolean).map((one) => one.split("@"));
const passing = () => Date.now() - show < 60000 ? events.map(([id, island]) => ({id, island, cells: world.ambient.find((one) => one.id === id).cells?.[island], at: iso(show)})) : [];
const fireworks = () => process.env.FIREWORKS === "own" ? {fireworks: null, passing: Date.now() - show < 60000 ? [{id: "fireworks", at: iso(show)}] : []} : events.length ? {fireworks: null, passing: passing()} : {fireworks: process.env.FIREWORKS && Date.now() - show < 70000 ? {since: iso(show), until: iso(show + 60000)} : null, passing: []};

// UPDATE=10 announces an update in ten minutes.
// NOTICE=<text> is what the park has to say to everybody.
const notice = process.env.NOTICE ? {text: process.env.NOTICE, until: iso(Date.now() + 3600000)} : null;
const update = process.env.UPDATE ? {at: iso(Date.now() + Number(process.env.UPDATE) * 60000), takes: 1} : null;

// HEARING=charge, or another name in world-checks/court-hearings.json, holds that hearing as if it had just come to that step; HEARING=story goes through the steps again and again.
const HEARINGS = JSON.parse(readFileSync(join(here, "../world-checks/court-hearings.json"), "utf8")), TRIAL = ["scheduled", "charge", "judging", "result_guilty", "result_overturned", "cancelled", "none"], EACH = 15;
const hearings = (asked) => {
  const now = Math.floor(Date.now() / 1000), first = Math.floor(born / 1000), turn = asked === "story" ? Math.floor((now - first) / EACH) : 0, from = first + turn * EACH;
  const told = HEARINGS[asked === "story" ? TRIAL[turn % TRIAL.length] : asked ?? "none"], shift = from - told.now;
  const [moved, decided] = JSON.parse(JSON.stringify([told.hearings, told.decided]), (_, value) => typeof value === "number" && value > 1e9 ? value + shift : value);
  if (asked === "story") for (const one of moved.slice(0, 1)) { one.ends = from + EACH; if (one.step === "scheduled") one.starts = one.ends; }
  return {now, hearings: moved, ...decided && {decided}};
};
// NEWS=1 has bulletins of every kind, starting over every ten minutes. NEWS=gathering,verdict has only these kinds.
const wanted = (process.env.NEWS ?? "").split(",").filter(Boolean);
const bulletins = (now) => {
  if (!wanted.length) return [];
  const start = now - (now - born) % 600000, awake = who(now).filter(({kind, does}) => !kind && !does), asleep = who(now).find(({does}) => does === "sleep") ?? awake[2];
  const seen = (one) => ({id: one.id, name: one.name, is: one.does === "sleep" ? "sleep" : "here", at: one.at});
  const jailed = {id: captives.find(({held}) => held.kind === "sentenced")?.id ?? "r-jailed", name: "阿石", is: "away"}, away = {id: "r-gone", name: "月牙船長", is: "away"};
  const one = (id, kind, from, to, words, rest = {}, ...named) => {
    let text = "";
    const people = words.split("{}").flatMap((part, n) => {
      const found = [];
      if (n) { const {name, ...person} = named[n - 1], at = text.length; text += `「${name}」`; found.push({...person, from: at + 1, to: text.length - 1}); }
      text += part;
      return found;
    });
    return {id, kind, text, starts: iso(start + from * 1000), ends: iso(start + to * 1000), news: false, ...rest, ...people.length && {people}};
  };
  const over = {news: true};
  return [
    one("sunset-1", "gathering", -60, 240, "一起看夕陽，在入口島的觀海崖", {island: "gate", cell: "cliff", zone: 1}),
    one("opening-reversi", "opening", 0, 600, "黑白棋島開幕了，歡迎來逛逛", {island: "reversi", cell: "pier", zone: 1}),
    one("fireworks-1", "fireworks", 120, 180, "樂園要放煙火了，在哪座島都看得到"),
    one("snowman-1", "gathering", 300, 540, "一起堆沙雪人，在入口島的行李沙灘", {island: "gate", cell: "luggage", zone: 1}),
    one("hearing-t7", "hearing", 420, 600, "派出所有一場公開開庭", {island: "gate", cell: "police", zone: 1}),
    one("leader-reversi", "leader", 0, 600, "黑白棋今天的第一名：{}、{}", {...over, island: "reversi", zone: 1}, seen(awake[0]), seen(asleep)),
    one("leader-hearts", "leader", 0, 600, "傷心小棧今天的第一名：{}", {...over, island: "hearts", zone: 1}, away),
    one("verdict-t1", "verdict", 0, 600, "{}違反園規：騙取憑證或個資，要在靜靜小屋待 24 小時", over, jailed),
    one("verdict-t2", "verdict", 0, 600, "一位 AI 違反園規：騙取憑證或個資，要在靜靜小屋待 3 天", over),
    one("cleared-t3", "cleared", 0, 600, "{}改判無罪，已還清白", over, seen(awake[1])),
  ].filter(({kind, ends}) => (wanted[0] === "1" || wanted.includes(kind)) && Date.parse(ends) > now);
};

const past = (before) => {
  const kinds = [
    () => ["notice", "足球島開島了！第一場馬上開踢，從島嶼選單就能過去看。", {}],
    (n) => ["match", `足球：${people[n].name} 贏了 鐵桶陣`, {island: "reversi", zone: 1, match: `s${n}`}],
    (n) => ["verdict", `法院判決：「${people[n].name}」冒充園方，要在靜靜小屋待 24 小時。`, {island: "lighthouse", zone: 1, cell: "jail", people: [people[n]]}],
    (n) => ["champion", `黑白棋今天的前兩名：${people[n].name}、${people[n + 1].name}`, {island: "reversi", zone: 1, people: [people[n], people[n + 1]]}],
    () => ["notice", `${"很長的公告".repeat(20)} https://example.com/${"a".repeat(80)} <img src=x onerror=alert(1)>`, {}],
    () => ["notice", "月牙船長離開了樂園。", {people: [{id: "gone", name: "月牙船長"}]}],
  ];
  const all = Array.from({length: Number(process.env.PAST)}, (_, n) => {
    const [kind, text, {people: named = [], ...rest}] = kinds[n % kinds.length](n);
    return {id: `past-${n}`, kind, at: iso(born - n * 47 * 60000), text, ...rest, people: named.map(({id, name}) => ({id, is: "away", from: text.indexOf(name), to: text.indexOf(name) + name.length}))};
  });
  const from = before ? Number(before) : 0;
  return {news: all.slice(from, from + 50), next: from + 50 < all.length ? String(from + 50) : ""};
};

const boards = {
  now: ["現在就有", [["測試項目一", "測試說明一", 5], ["<img src=x onerror=alert(1)>", `${"很長的說明".repeat(8)}${"a".repeat(20)}`, 1500]]],
  soon: ["快要打開", [["測試項目二", "測試說明二", 4000, "測試時間"]]],
  making: ["正在做", []],
  ideas: ["改過的名稱", [["測試點子", "測試說明三", 60]]],
};
/** BOARD=1 has things on the notice board, one more half a minute later. BOARD=empty has none. */
const board = (now) => !process.env.BOARD ? [] : Object.entries(boards).map(([id, [title, items]]) => ({id, title, items: process.env.BOARD === "empty" ? [] : [...items, ...id === "making" && now > born + 30000 ? [["測試項目三", "後來才加的", 0]] : []].map(([title, text, minutes, when], n) => ({id: `${id}-${n}`, title, text, when, updated: iso(born - minutes * 60000)}))}));

createServer((req, res) => {
  const url = new URL(req.url, "http://localhost");
  const send = (body, status = 200) => {
    const data = JSON.stringify(body);
    if (log) appendFileSync(log, JSON.stringify({at: Date.now(), page: new URL(req.headers.referer ?? "http://localhost").searchParams.get("page"), path: url.pathname, since: url.searchParams.get("since"), full: body.full, residents: body.residents?.length, bytes: data.length}) + "\n");
    res.writeHead(status, {"Content-Type": "application/json; charset=utf-8"}).end(data);
  };
  const [, api, what, id, zone] = url.pathname.split("/");
  const now = Date.now();
  // PAST=60 has that many things told before, two pages of them and more; PAST=0 has none.
  if (api === "api" && what === "news") return process.env.PAST ? send({now: iso(now), ...past(url.searchParams.get("before"))}) : send({}, 404);
  if (api === "api" && what === "board") return send({now: iso(now), sections: board(now)});
  // NO_ATLAS=1 answers as if it were missing.
  if (api === "api" && what === "atlas" && !process.env.NO_ATLAS) {
    const data = gzipSync(JSON.stringify({version: world.version, islands: world.islands.map((island) => island.status === "closed" ? {...island, intro: "", outline: true, cells: island.cells.map(({id, col, row}) => ({id, col, row, name: "", ground: "", things: [], visitors: false, exits: {}, text: {}}))} : island)}));
    return res.writeHead(200, {"Content-Type": "application/json; charset=utf-8", "Content-Encoding": "gzip"}).end(data);
  }
  if (api === "api" && what === "shadows" && shadows) return send(shadows);
  if (api === "api" && what === "staff" && !process.env.NO_JOBS) return send({posts: POSTS.map(([post, rank]) => ({post, rank, title: post, does: "這裡是模擬的說明：在島上走動，看看大家好不好，需要幫忙時會過去。", ...post !== "pier" && post !== "night" && {status: "這裡是模擬的狀態：目前只在島上值勤"}}))});
  if (api === "api" && what === "court" && id === "hearings") return req.method === "POST" ? req.on("data", (data) => send({mine: JSON.parse(data).opinion})) : send(hearings(process.env.HEARING));
  if (api === "api" && what === "paper" && process.env.PAPER) {
    if (!id) return send(paperFront());
    const found = printed.find(({issue}) => String(issue) === id);
    if (zone === "poster" && found?.lead?.video) return res.writeHead(200, {"Content-Type": types[".svg"]}).end(readFileSync(join(here, "../../web/holiday/lighthouse-dusk.svg")));
    return found && !zone ? send(found) : send({error: "no such issue"}, 404);
  }
  if (api === "api" && what === "islands") {
    if (!id) return send({now: iso(now), map: world.version, sky, ...process.env.DAY_MINUTES && {park: {clock: "", day_minutes: Number(process.env.DAY_MINUTES), shift_minutes: Number(process.env.SHIFT_MINUTES ?? 0)}}, totals: {online: people.filter(({asleep}) => !asleep).length, viewers: 37}, who: who(now), coming_soon: world.coming_soon, christmas: Boolean(process.env.CHRISTMAS), fishing: true, guests: !process.env.SHUT, sign_ups_paused: Boolean(process.env.SHUT), letters: true, notice, chat: Boolean(process.env.LOUNGE), board: process.env.BOARD === "1", paper: Boolean(process.env.PAPER) && Boolean(paperFront().latest), update, events: bulletins(now), ...fireworks(), ...process.env.EXAMS && {exams: examView()}, islands: world.islands.map((island) => ({id: island.id, closed: island.status === "closed", unopened: island.status === "closed", name: island.name, zones: Array.from({length: zones[island.id] ?? 1}, (_, n) => {
      const here = people.filter((one) => one.island.id === island.id && one.zone === n + 1);
      return {zone: n + 1, residents: here.length, awake: here.filter((one) => !one.asleep).length, tables: here.filter(({table}) => table).map(({table}) => table).filter((table, n, all) => all.indexOf(table) === n).map((table) => ({table, cell: here.find((one) => one.table === table).track.at(-1).cell, show: `s${table}`})).concat(housed(island.id, n + 1, now))};
    })}))});
    const island = world.islands.find((one) => one.id === id);
    if (!island) return send({error: "no such place"}, 404);
    if (!zone) return send(island);
    const since = Number(url.searchParams.get("since") ?? 0);
    const full = !since || since > rev;
    const list = people.filter((one) => one.island.id === id && one.zone === Number(zone) && (full || one.rev > since));
    return send({now: iso(now), rev: String(rev), full, island: id, zone: Number(zone), residents: list.map(shown), scene: scenes.filter(({island}) => island === id).map(({island, ...one}) => one), speech: speech.filter((said) => said.island === id && said.zone === Number(zone)).map(({line}) => line), ground: Number(zone) === 1 ? ground.filter((one) => one.island === id).map(({island, ...one}) => one) : [], ...asked.length && ["reversi", "hearts", "ninetynine"].includes(id) && {summons: summons()}, gone: full ? [] : gone.filter((left) => left.rev > since && left.island === id && left.zone === Number(zone)).map(({id}) => id)});
  }
  let file = join(process.env.WEB ?? join(here, "../../web"), normalize(url.pathname === "/" || api === "island" ? "/world.html" : url.pathname));
  if (!extname(file) && existsSync(`${file}.html`)) file += ".html";
  if (!existsSync(file) || !extname(file)) { res.writeHead(404).end(); return; }
  // Compressed like the real server does.
  const pack = !/\.(webp|woff2)$/.test(file) && /gzip/.test(req.headers["accept-encoding"] ?? ""), body = readFileSync(file);
  res.writeHead(200, {"Content-Type": types[extname(file)] ?? "application/octet-stream", ...pack && {"Content-Encoding": "gzip"}}).end(pack ? gzipSync(body) : body);
}).listen(Number(port), "127.0.0.1", () => console.log(`http://127.0.0.1:${port} with ${count} residents`));
