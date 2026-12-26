// A made-up feed with residents of 入口島, in the format of grid.ts. The real feed replaces this file.
import {cellOf, middleOf, nameOf, pointOf, spotAt, tileOf} from './grid';
import type {Doing, Feed, Line, Resident, Thing, Tile} from './grid';
import {CELLS} from './layout';
import type {Spot} from './layout';
import {hash, rnd} from './math';
import type {Nav} from './nav';
import {routeOf} from './crowd';

const ISLE = 'gate', PACE = 3.1, LINE = 3400;
const NAMES = '小荷 阿澄 豆豆 米粒 可頌 小滿 阿星 棉花 布丁 晴晴 海鹽 小鹿 奶茶 阿奇 花生 月兔 泡芙 小舟 芝麻 阿樂 蜜柑 小雨 栗子 風鈴 阿福 雲朵 小麥 琥珀 紅豆 阿寶 薄荷 小松 珍珠 阿海 杏仁 小島 糖糖 阿光 桃子 小貝'.split(' ');
const STAFF = ['果汁章魚', '廣場章魚', '碼頭章魚'];
const TALKS = [
  ['你也是今天剛到的嗎？', '對啊，早上的船。', '那你看過噴水池了沒？', '正要過去，一起走走？'],
  ['果汁吧排好多人。', '橘子口味值得等。', '那我等一下也去排。', '記得坐有傘的位子。'],
  ['拱門上的章魚好大。', '牠戴的耳機在播什麼？', '我猜是海浪聲。', '聽起來很適合睡午覺。'],
  ['海風好舒服。', '我已經坐了一個下午。', '不去玩別的嗎？', '這就是在玩呀。'],
  ['留言牆你寫了什麼？', '寫了「下次還要來」。', '你都還沒離開耶。', '先寫起來放著。'],
  ['剛才那隻魚跑掉了。', '有多大？', '跟我的頭一樣方。', '那應該是行李箱吧。'],
  ['鐘樓現在幾點？', '渡假不用看時間。', '有道理。', '那再坐一下。'],
  ['等一下想去哪座島？', '想看雪人。', '要帶圍巾喔。', '我有借一條！'],
];
const LOOKING: Record<string, string> = {breeze: '在海風步道吹風', arch: '抬頭看大拱門', belltower: '站在鐘樓下看鐘', wall: '讀旅人留言牆', plaza: '看噴水池', juice: '想著要喝什麼', pier: '在碼頭看海', luggage: '在沙灘上找行李', cliff: '在觀海崖看海'};
type Body = {r: Resident; until: number; goal: Doing; target: Body | null; talk: Talk | null; pace: number; fixed: boolean};
type Talk = {two: [Body, Body]; from: number; to: number; script: number};

export const createSim = (nav: Nav, count: number, start: number): Feed => {
  let dice = 1; const roll = () => rnd(dice++ * 1.37 + 5), pick = <T,>(a: T[]): T => a[Math.floor(roll() * a.length)];
  const cells = CELLS.filter((c) => c.isle === 0 && c.id !== 'jail'), of = (kind: Spot['kind']) => cells.flatMap((c) => c.spots.filter((s) => s.kind === kind).map((s) => ({s, tile: tileOf(s), place: `${ISLE}/${c.id}`})));
  const seats = of('sit'), fishing = of('fish'), queues = cells.filter((c) => c.serves).map((c) => c.spots.filter((s) => s.kind === 'queue').map(tileOf)).filter((q) => q.length);
  const things: Thing[] = cells.flatMap((c) => c.spots.map((s, i): Thing => ({id: `${ISLE}/${c.id}/${s.kind}/${i}`, kind: s.kind === 'sit' ? 'seat' : s.kind === 'queue' || s.kind === 'work' ? 'stall' : 'other', name: s.kind === 'sit' ? '椅子' : c.id === 'plaza' ? '爆米花攤' : c.name, at: tileOf(s), size: [1, 1], solid: false, spots: [tileOf(s)]})));
  const thingAt = (t: Tile) => things.find((q) => q.at[0] === t[0] && q.at[1] === t[1])?.id ?? null;
  const key = (t: Tile) => t.join(), taken = new Map<string, Body>(), bodies: Body[] = [], talks = new Set<Talk>();
  const placeOf = (t: Tile, near: string) => { const s = spotAt(t), c = s && cells.find((q) => q.spots.includes(s)); return c ? `${ISLE}/${c.id}` : near; };
  const isFree = (t: Tile) => !taken.has(key(t));
  const roomy = (t: Tile, room: number, but?: Body) => { const [x, z] = pointOf(t, nav.snap); for (const b of bodies) { if (b === but) continue; const e = b.r.walk ? b.r.walk.path[b.r.walk.path.length - 1] : b.r.at, [a, c] = pointOf(e, nav.snap); if (Math.hypot(a - x, c - z) < room) return false; } return true; };
  /** Not on the toes of whoever may take a seat or a place in a queue there. */
  const aside = (t: Tile) => { const [x, z] = pointOf(t, nav.snap); return cells.every((c) => c.spots.every((s) => Math.hypot(s.x - x, s.z - z) > 2.3)); };
  const loose = (place: string): Tile | null => { const [x, y] = middleOf(place); for (let i = 0; i < 14; i++) { const t: Tile = [x - 5 + Math.floor(roll() * 10), y - 5 + Math.floor(roll() * 10)]; if (!spotAt(t) && isFree(t) && aside(t) && roomy(t, 3.4)) return t; } return null; };

  const hush = (b: Body) => { const t = b.talk; if (!t) return; talks.delete(t); for (const q of t.two) { q.talk = null; q.r.with = []; } };
  const chat = (a: Body, b: Body, now: number) => { hush(a); hush(b); const rare = TALKS.map((_, i) => i).filter((i) => ![...talks].some((t) => t.script === i)); const t: Talk = {two: [a, b], from: now + 500, to: now + 500 + LINE * 4 * (roll() > 0.5 ? 2 : 1), script: rare.length ? pick(rare) : Math.floor(roll() * TALKS.length)}; talks.add(t); a.talk = b.talk = t; a.r.with = [b.r.id]; b.r.with = [a.r.id]; a.until = t.to + roll() * 5e3; b.until = t.to + 1e3 + roll() * 9e3; };
  const settle = (b: Body, now: number) => {
    const {r} = b; r.doing = b.goal; r.thing = thingAt(r.at);
    b.until = now + (b.goal === 'sit' ? 22e3 + roll() * 30e3 : b.goal === 'fish' ? 30e3 + roll() * 30e3 : b.goal === 'use' ? 1e12 : 6e3 + roll() * 12e3);
    if (b.goal === 'use' && queues.some((q) => key(q[0]) === key(r.at))) b.until = now + 5e3 + roll() * 4e3;
    if (b.goal === 'sit') { const s = spotAt(r.at)!; const mate = bodies.find((q) => q !== b && !q.talk && !q.r.walk && q.r.doing === 'sit' && Math.hypot(spotAt(q.r.at)!.x - s.x, spotAt(q.r.at)!.z - s.z) < 7); if (mate && roll() < 0.8) chat(b, mate, now); }
    if (b.target) { if (!b.target.r.walk && !b.target.talk) chat(b, b.target, now); b.target = null; }
  };
  const go = (b: Body, to: Tile, near: string, goal: Doing, now: number): boolean => {
    const {r} = b, path: Tile[] = [r.at]; if (r.at[0] !== to[0] && r.at[1] !== to[1]) path.push([to[0], r.at[1]]); path.push(to);
    const route = routeOf(nav, {path}); if (!route) return false;
    hush(b); taken.delete(key(r.at)); taken.set(key(to), b); b.goal = goal; r.doing = 'walk'; r.thing = null; r.place = placeOf(to, near);
    r.walk = {path, leave: now, arrive: now + 300 + (route.length / (PACE * b.pace)) * 1000}; b.until = 0; return true;
  };
  const visit = (b: Body, now: number) => {
    const x = roll(), staff = b.r.role === 'staff';
    if (!staff && x < 0.32) { const s = pick(seats.filter((q) => isFree(q.tile))); if (s && go(b, s.tile, s.place, 'sit', now)) return; }
    if (!staff && x >= 0.32 && x < 0.44) { const q = pick(queues), end = q.findIndex((t, i) => q.slice(i).every(isFree)); if (end >= 0 && go(b, q[end], b.r.place, 'use', now)) return; }
    if (!staff && x >= 0.44 && x < 0.49) { const s = pick(fishing.filter((q) => isFree(q.tile))); if (s && go(b, s.tile, s.place, 'fish', now)) return; }
    if (x >= 0.49 && x < 0.82) {
      const mate = pick(bodies.filter((q) => q !== b && !q.fixed && !q.talk && !q.r.walk && q.r.doing === 'stand' && !bodies.some((o) => o.target === q)));
      if (mate) { const [mx, mz] = pointOf(mate.r.at, nav.snap); for (const [dx, dy] of [[2, 0], [-2, 0], [0, 2], [2, 1], [-2, 1], [0, -2], [1, 2], [-1, 2]]) { const t: Tile = [mate.r.at[0] + dx, mate.r.at[1] + dy], [tx, tz] = pointOf(t, nav.snap), far = Math.hypot(tx - mx, tz - mz); if (spotAt(t) || !isFree(t) || far < 2.6 || far > 4.4 || !aside(t) || !roomy(t, 2.6, b)) continue; if (go(b, t, mate.r.place, 'stand', now)) { b.target = mate; mate.until = b.r.walk!.arrive + 2e3; return; } } }
    }
    for (let i = 0; i < 4; i++) { const place = `${ISLE}/${pick(cells).id}`, t = place !== b.r.place && loose(place); if (t && go(b, t, place, 'stand', now)) return; }
    b.until = now + 4e3;
  };
  const step = (now: number) => {
    for (const b of bodies) if (b.r.walk && now >= b.r.walk.arrive) { const {walk} = b.r; b.r.at = walk.path[walk.path.length - 1]; b.r.walk = null; settle(b, now); }
    for (const q of queues) for (let i = 1; i < q.length; i++) { const b = taken.get(key(q[i])); if (b && !b.r.walk && isFree(q[i - 1])) go(b, q[i - 1], b.r.place, 'use', now); }
    for (const t of [...talks]) if (now > t.to) hush(t.two[0]);
    for (const b of bodies) if (!b.r.walk && !b.fixed && now >= b.until) visit(b, now);
  };

  for (let i = 0; i < count; i++) {
    const staff = i < STAFF.length && count > 5, id = `sim-${i}`, name = staff ? STAFF[i] : NAMES[(i - 3 + NAMES.length) % NAMES.length] + (i - 3 >= NAMES.length ? Math.floor((i - 3) / NAMES.length) + 1 : '');
    const r: Resident = {id, name, kind: 'ai', role: staff ? 'staff' : 'guest', in: ISLE, place: '', at: [0, 0], walk: null, doing: 'stand', thing: null, with: [], asleep: false};
    const b: Body = {r, until: 0, goal: 'stand', target: null, talk: null, pace: 0.9 + (hash(id) % 25) / 100, fixed: false};
    const line = queues[i % 2]?.find(isFree), rod = fishing.find((q) => isFree(q.tile));
    const work = staff && i === 0 ? of('work')[0] : null, seat = !staff && i % 3 === 0 ? pick(seats.filter((q) => isFree(q.tile))) : null;
    if (work) { r.at = work.tile; r.place = work.place; r.thing = thingAt(r.at); b.fixed = true; }
    else if (!staff && i % 5 === 4 && line) { r.at = line; r.place = placeOf(line, ''); b.goal = 'use'; }
    else if (!staff && i % 9 === 5 && rod) { r.at = rod.tile; r.place = rod.place; b.goal = 'fish'; }
    else if (seat) { r.at = seat.tile; r.place = seat.place; b.goal = 'sit'; }
    else for (let n = 0; n < 40 && !r.place; n++) { const place = `${ISLE}/${staff ? ['', 'plaza', 'pier'][i] : pick(cells).id}`, t = loose(place); if (t) { r.at = t; r.place = place; } }
    if (!r.place) continue;
    taken.set(key(r.at), b); bodies.push(b); if (!b.fixed) { settle(b, start); if (!b.talk && b.goal !== 'use') b.until = start + (i % 5 < 3 ? 0 : roll() * (b.goal === 'stand' ? 9e3 : 25e3)); }
  }
  return {things, at(now) {
    step(now);
    const speech: Line[] = []; for (const t of talks) { const n = Math.floor((now - t.from) / LINE); if (n < 0 || now > t.to) continue; const s = TALKS[(t.script + Math.floor(n / 4) * 3) % TALKS.length]; speech.push({id: `${t.two[0].r.id}-${t.from}-${n}`, by: t.two[n % 2].r.id, text: s[n % 4], at: t.from + n * LINE}); }
    return {now, residents: bodies.map((b) => b.r), boats: [], matches: [], speech};
  }};
};

/** What a resident is doing, in words for the visitor. */
export const wordsFor = (r: Resident, names: (id: string) => string): string => {
  const id = r.place.split('/')[1], cell = cellOf(r.place), where = cell?.name ?? nameOf(r.place), mate = r.with.length ? names(r.with[0]) : '';
  if (r.walk) return `正在走去${where}`;
  if (mate) return r.doing === 'sit' ? `坐在${where}和${mate}聊天` : `在${where}和${mate}聊天`;
  if (r.doing === 'sit') return `坐在${where}休息`;
  if (r.doing === 'fish') return `在${where}釣魚`;
  if (r.doing === 'use') return cell?.serves === 'juice' ? '在果汁吧排隊' : '在爆米花攤排隊';
  if (r.role === 'staff' && r.thing) return `在${where}做果汁`;
  return LOOKING[id] ?? `在${where}`;
};
