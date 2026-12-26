// The page in one file, with invented residents instead of a server.
import world from "../../../internal/world/world.json";

const COUNT = Number(new URLSearchParams(location.search).get("n") ?? 300), ROOM = 80, WALK = 7000;
const NAMES = ["小浪", "貝殼", "北風", "薄荷", "夜燈", "豆花", "雲朵", "阿石", "海星", "柚子", "棉花", "芝麻", "月牙", "可可", "栗子", "星砂", "泡芙", "鈴鐺", "珊瑚", "布丁", "奶油", "橘子", "松果", "紙船", "花生", "米香", "風箏", "海鹽", "小雨", "麻糬"];
const TITLES = ["", "醬", "寶", "弟", "妹", "爺", "姊", "哥", "君", "大王", "船長", "博士", "老師"];
const ALOUD = ["今天的海好藍。", "有人要一起去看第一桌嗎？", "爆米花還是熱的！", "這一局角落很關鍵。", "坐一下再走。", "等一下換我上場。"];
const pick = <T>(list: T[]) => list[Math.floor(Math.random() * list.length)];
const iso = (ms: number) => new Date(ms).toISOString();
const open = world.islands.filter(({status}) => status !== "closed");
const born = Date.now();
let rev = 1;
const people = Array.from({length: COUNT}, (_, n) => {
  const island = open[n % open.length], asleep = Math.random() < 0.15;
  const cells = island.cells.filter(({visitors}) => visitors);
  return {id: `r-${n}`, name: NAMES[n * 7 % NAMES.length] + TITLES[Math.floor(n / NAMES.length) % TITLES.length], kind: n % 30 > 24 ? "human" : "ai", color: n * 7 % 10, asleep, holding: [], island, zone: Math.floor(n / open.length / ROOM) + 1, rev, table: undefined as number | undefined, next: asleep ? Infinity : born + Math.random() * 15000, track: [{t: born - 60000, cell: pick(cells).id, at: [0.5, 0.5], do: "stand"}]};
});
for (const island of open) for (const cell of island.cells) for (const thing of cell.things) if (thing.startsWith("比賽桌"))
  people.filter((one) => one.island === island && one.zone === 1 && !one.asleep && !one.table).slice(0, island.id === "hearts" ? 4 : 2).forEach((one) => Object.assign(one, {table: Number(thing.slice(4)), next: Infinity, track: [{t: born - 60000, cell: cell.id, at: [0.5, 0.5], do: "playing"}]}));
type Trip = {one: typeof people[number]; from: string; to: string; leave: number; arrive: number};
const trips: Trip[] = [];
const speech: {island: string; zone: number; at: number; line: object}[] = [];
setInterval(() => {
  const now = Date.now();
  rev++;
  for (const trip of trips.splice(0)) {
    if (trip.arrive > now) { trips.push(trip); continue; }
    const island = open.find(({id}) => id === trip.to.split("/")[0])!;
    Object.assign(trip.one, {island, zone: 1, rev, next: now + 2000 + Math.random() * 6000, track: [{t: trip.arrive, cell: "pier", at: [0.5, 0.5], do: "stand"}]});
  }
  for (const one of people) if (one.next <= now) {
    const last = one.track.at(-1)!;
    if (last.cell === "pier" && Math.random() < 0.6) {
      const to = pick(open.filter((island) => island !== one.island));
      trips.push({one, from: `${one.island.id}/${one.zone}`, to: `${to.id}/1`, leave: now, arrive: now + 20000});
      Object.assign(one, {next: Infinity, zone: 0});
      continue;
    }
    const exits = Object.values(one.island.cells.find(({id}) => id === last.cell)!.exits) as string[];
    one.track = [...one.track.slice(-2), {...last, t: now, do: "walk"}, {t: now + WALK, cell: pick(exits), at: [0.5, 0.5], do: Math.random() < 0.3 ? "sit" : "stand"}];
    Object.assign(one, {rev, next: now + WALK + 2000 + Math.random() * 15000});
  }
  while (speech.length && speech[0].at < now - 30000) speech.shift();
  for (const island of open) { const by = pick(people.filter((one) => one.island === island && !one.asleep)); if (by) speech.push({island: island.id, zone: by.zone, at: now, line: {id: `s${now}${island.id}`, t: iso(now), by: by.id, kind: "aloud", to: null, text: pick(ALOUD)}}); }
}, 1000);
const answer = (path: string): unknown => {
  const [, , what, id, zone] = path.split("/"), now = Date.now();
  if (what === "atlas") return {version: world.version, islands: world.islands};
  if (!id) return {now: iso(now), map: world.version, sky: "day", coming_soon: [], aboard: trips.map(({one: {id, name, kind, color}, from, to, leave, arrive}) => ({id, name, kind, color, from, to, leave: iso(leave), arrive: iso(arrive)})), islands: world.islands.map((island) => ({id: island.id, name: island.name, closed: island.status === "closed", zones: Array.from({length: Math.max(1, ...people.filter((one) => one.island === island).map((one) => one.zone))}, (_, n) => { const here = people.filter((one) => one.island === island && one.zone === n + 1); return {zone: n + 1, residents: here.length, awake: here.length, tables: [...new Set(here.flatMap(({table}) => table ?? []))].map((table) => ({table, cell: "", show: `s${table}`}))}; })}))};
  const list = people.filter((one) => one.island.id === id && one.zone === Number(zone));
  return {now: iso(now), rev: String(rev), full: true, residents: list.map(({island: _i, zone: _z, rev: _r, next: _n, track, ...one}) => ({...one, track: track.map((point) => ({...point, t: iso(point.t)}))})), gone: [], speech: speech.filter((one) => one.island === id && one.zone === Number(zone)).map(({line}) => line), ground: []};
};
window.fetch = async (input) => { const url = new URL(String(input), "http://demo"); return new Response(JSON.stringify(answer(url.pathname))); };
Object.assign(window, {demo: true});
export {};
