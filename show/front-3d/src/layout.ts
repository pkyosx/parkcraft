// Where everything is. Each cell of world.json has a place in the 3D world here; the scene, the paths on the ground and the residents all use this table.
import {mix, smooth} from './math';
import {PLACES, settle} from './places';
import {HIDDEN, NEW} from './islands';
export type Isle = {id: string; name: string; x: number; z: number; rx: number; rz: number; seed: number; h: number; bump?: number; hills?: [number, number, number, number][]; /** Hollows for water: x, z, half width, half depth, how deep. */ pits?: [number, number, number, number, number][]; /** Level ground: x, z and radius. */ flats?: [number, number, number][]; /** Residents may land here. */ open?: boolean};
export const ISLES: Isle[] = [
  {id: 'gate', name: '入口島', x: 0, z: 8, rx: 94, rz: 70, seed: 1, h: 4, bump: 0.35, open: true, hills: [[77, 18, 9, 18], [-34, -30, 3, 14]], flats: [[56, 14, 8], [67, 26, 7], [72, 13, 3.2], [37, 17, 5]]},
  {id: 'reversi', name: '黑白棋島', x: -222, z: -168, rx: 116, rz: 90, seed: 2, h: 6, open: true, hills: [[-60, -46, 16, 30], [62, -50, 12, 28]]},
  {id: 'hearts', name: '傷心小棧島', x: 228, z: -152, rx: 100, rz: 78, seed: 3, h: 6, open: true, hills: [[60, -44, 10, 20], [-50, -46, 8, 22]]},
  {id: 'lighthouse', name: '燈塔島', x: 12, z: -248, rx: 80, rz: 56, seed: 4, h: 7, open: true, hills: [[0, -10, 7, 18]]},
  {id: 'ninetynine', name: '九九島', x: 178, z: -392, rx: 112, rz: 74, seed: 5, h: 8, open: true},
  {id: '', name: '', x: -96, z: -272, rx: 20, rz: 14, seed: 7, h: 4, hills: [[0, 0, 7, 7]]},
  {id: 'snow', name: '雪人島', x: 205, z: 74, rx: 80, rz: 60, seed: 15, h: 4.4, bump: 0.25, open: true, hills: [[57, -17, 24, 14], [-52, -36, 9, 14]]},
  {id: 'market', name: '夜市島', x: -202, z: 78, rx: 70, rz: 48, seed: 16, h: 4.4, bump: 0.3, open: true},
  {id: '', name: '', x: 112, z: -84, rx: 22, rz: 15, seed: 8, h: 4, hills: [[3, 0, 9, 8]]},
  {id: '', name: '', x: -372, z: -40, rx: 34, rz: 22, seed: 9, h: 6, hills: [[-6, 0, 14, 13]]},
  {id: '', name: '', x: 372, z: -30, rx: 32, rz: 22, seed: 10, h: 6, hills: [[4, 0, 14, 12]]},
  /* Last, as the others are known by their number. */ ...(HIDDEN.includes('bluff') ? [] : [{id: 'bluff', name: '吹牛島', x: -146, z: -392, rx: 124, rz: 62, seed: 6, h: 8, open: true}]),
];
ISLES.forEach(settle);
export const isleOf = (id: string) => ISLES.findIndex((q) => q.id === id);
/** The shore is a wavy ellipse. */
export const wob = (a: number, s: number) => 1 + 0.06 * Math.sin(3 * a + s) + 0.04 * Math.sin(5 * a + 2 * s) + 0.018 * Math.sin(11 * a + 3 * s);
const LEVEL = new Map<Isle, number[]>();
export const heightAt = (q: Isle, x: number, z: number): {h: number; rho: number} => {
  const at = slopeAt(q, x, z); if (!q.flats || at.rho > 1) return at;
  let level = LEVEL.get(q); if (!level) LEVEL.set(q, (level = q.flats.map(([a, b]) => slopeAt(q, q.x + a, q.z + b).h)));
  q.flats.forEach(([a, b, r], i) => { at.h = mix(at.h, level![i], smooth(r + 4.5, r, Math.hypot(x - q.x - a, z - q.z - b))); }); return at;
};
const slopeAt = (q: Isle, x: number, z: number): {h: number; rho: number} => {
  const dx = x - q.x, dz = z - q.z, rho = Math.hypot(dx / q.rx, dz / q.rz) / wob(Math.atan2(dz / q.rz, dx / q.rx), q.seed);
  if (rho > 1) return {h: -(rho - 1) * 22, rho};
  let h = smooth(1, 0.84, rho) * 1.9 + smooth(0.83, 0.75, rho) * (q.h - 1.9);
  for (const [a, b, H, w] of q.hills ?? []) h += H * Math.exp(-((dx - a) ** 2 + (dz - b) ** 2) / (w * w)) * smooth(0.95, 0.6, rho);
  for (const [a, b, w, d, H] of q.pits ?? []) h -= H * smooth(1.04, 0.86, Math.hypot((dx - a) / w, (dz - b) / d));
  return {h: h + smooth(0.8, 0.6, rho) * (q.bump ?? 0.5) * Math.sin(dx * 0.13 + q.seed) * Math.sin(dz * 0.17), rho};
};

export type Kind = 'stand' | 'sit' | 'ground' | 'queue' | 'play' | 'watch' | 'skate' | 'sled' | 'fish' | 'board' | 'work';
/** A place for one resident. yaw 0 faces +z. h is the height of the seat. */
export type Spot = {x: number; z: number; yaw: number; kind: Kind; h?: number};
export type Cell = {id: string; name: string; isle: number; x: number; z: number; /** What those who stand here look at. */ look: [number, number]; spots: Spot[]; /** What the stall here hands out. */ serves?: 'juice' | 'popcorn' | 'cocoa' | 'noodles'};
export type Bench = {isle: number; x: number; z: number; yaw: number};
export type Pier = {isle: number; x: number; /** Where the stem begins and where the middle of the head is. */ z0: number; z1: number; half: number; deep: number; stem: number; y: number};
export type Path = {isle: number; pts: [number, number][]; half: number; /** Planks instead of stone. */ wood?: boolean};
export const BENCHES: Bench[] = [], PATHS: Path[] = [], CELLS: Cell[] = [];

/** Places are written relative to the middle of the island; for 入口島 that is (0, 0) of the world. */
const base = (isle: number): [number, number] => (isle ? [ISLES[isle].x, ISLES[isle].z] : [0, 0]);
const cell = (isle: number, id: string, name: string, x: number, z: number, look: [number, number], more: {benches?: [number, number, number][]; spots?: [Kind, number, number, number, number?][]; serves?: Cell['serves']} = {}) => {
  const [bx, bz] = base(isle), spots: Spot[] = [];
  for (const [x1, z1, yaw] of more.benches ?? []) { BENCHES.push({isle, x: bx + x1, z: bz + z1, yaw}); for (const s of [-1, 1]) spots.push({x: bx + x1 + Math.cos(yaw) * s * 1.25 + Math.sin(yaw) * 0.35, z: bz + z1 - Math.sin(yaw) * s * 1.25 + Math.cos(yaw) * 0.35, yaw, kind: 'sit', h: 1.2}); }
  for (const [kind, x1, z1, yaw, h] of more.spots ?? []) spots.push({x: bx + x1, z: bz + z1, yaw, kind, h});
  CELLS.push({id, name, isle, x: bx + x, z: bz + z, look: [bx + look[0], bz + look[1]], spots, serves: more.serves});
};
const path = (isle: number, half: number, pts: [number, number][], wood = false) => { const [bx, bz] = base(isle); PATHS.push({isle, half, wood, pts: pts.map(([x, z]) => [bx + x, bz + z])}); };
const line = (kind: Kind, x: number, z: number, dx: number, dz: number, n: number): [Kind, number, number, number][] => Array.from({length: n}, (_, i) => [kind, x + dx * i, z + dz * i, Math.atan2(-dx, -dz)]);
const PI = Math.PI, face = (x: number, z: number, tx: number, tz: number) => Math.atan2(tx - x, tz - z);
const ringOf = (kind: Kind, cx: number, cz: number, r: number, from: number, to: number, n: number, h?: number): [Kind, number, number, number, number?][] => Array.from({length: n}, (_, i) => { const a = mix(from, to, n > 1 ? i / (n - 1) : 0.5), x = cx + Math.sin(a) * r, z = cz + Math.cos(a) * r; return [kind, x, z, face(x, z, cx, cz), h]; });

// ---- 入口島
export const TABLES: {x: number; z: number; r: number; isle: number; parasol?: string}[] = [];
const seats = (isle: number, x: number, z: number, n: number, a0: number, parasol?: string): [Kind, number, number, number, number?][] => { const [bx, bz] = base(isle); TABLES.push({isle, x: bx + x, z: bz + z, r: 1.9, parasol}); return ringOf('sit', x, z, 3.5, a0, a0 + (PI * 2 * (n - 1)) / n, n, 1.25); };
cell(0, 'breeze', '海風步道', -42, -40, [-70, -90], {benches: [[-50, -30.5, face(-50, -30.5, -66, -62)], [-36, -37.5, face(-36, -37.5, -46, -72)], [-20, -41, face(-20, -41, -24, -80)]]});
cell(0, 'arch', '大拱門', 0, 17, [0, 0]);
cell(0, 'belltower', '鐘樓', 50, 1, [53, -16], {benches: [[62, -2, face(62, -2, 50, 6)]]});
cell(0, 'wall', '旅人留言牆', -62, 42, [-69, 33]);
cell(0, 'plaza', '歡迎廣場', 0, 31, [0, 31], {serves: 'popcorn', benches: [0.7, 2.25, 4.03, 5.58].map((a) => [Math.sin(a) * 13.4, 31 + Math.cos(a) * 13.4, a + PI] as [number, number, number]), spots: line('queue', -21.6, 24.2, 1.9, 1.5, 3)});
cell(0, 'juice', '果汁吧', 47, 34, [56, 22], {serves: 'juice', spots: [...line('queue', 54.9, 27.6, -0.75, 2.5, 4), ...seats(0, 66, 33, 3, 0.4, '#ff7d61'), ...seats(0, 37, 25, 3, 1.4, '#6fd9c8'), ['work', 57, 19.7, -0.3]]});
cell(0, 'police', '派出所', 69, -14.5, [72, -24]);
cell(0, 'jail', '靜靜小屋', 76, -4, [76, -4]);
cell(0, 'pier', '碼頭', 0, 84, [0, 130], {spots: [['fish', -3.6, 80, -PI / 2], ['fish', 3.6, 88, PI / 2], ['fish', -3.6, 92, -PI / 2]]});
cell(0, 'luggage', '行李沙灘', 44, 56, [54, 58], {benches: [[34, 66.5, 0.35], [43, 65.5, 0.5]]});
cell(0, 'cliff', '觀海崖', 73, 30, [110, 40], {benches: [[72, 21, 1.35], [69, 36, 0.95]]});
path(0, 5.4, [[0, -44], [0, 66]]); path(0, 2.6, [[-14, 33], [-34, 40], [-60, 43]]); path(0, 2.3, [[-60, 43], [-72, 24], [-72, -2], [-61, -24]]);
path(0, 3.3, [[-63, -21], [-46, -37], [-24, -46], [0, -43]], true); path(0, 2.5, [[4, 15], [28, 16.5], [44, 10], [50, 1]]); path(0, 2.3, [[44, 10], [42.5, 22], [46, 33]]);
path(0, 2.7, [[14, 33], [32, 35], [48, 34]]); path(0, 2.3, [[47, 34], [50, 45], [46, 55]]); path(0, 2.6, [[46, 57], [26, 64], [2, 67]], true); path(0, 2.3, [[48, 54], [62, 44], [73, 30]]);
/** The front of the snow slope, from the top to the foot. */
export const SLED: [number, number, number, number] = [ISLES[6].x + 56, ISLES[6].z - 13, ISLES[6].x + 44, ISLES[6].z + 19];
export const RINK = {x: ISLES[6].x - 8, z: ISLES[6].z + 14, r: 12.4, y: 4.75, /** The gap in the snow bank. */ gate: [ISLES[6].x - 8 + 11.2, ISLES[6].z + 14 - 9.6] as [number, number]};
{ const s = 6;
  cell(s, 'pines', '雪松小徑', -46, -20, [-52, -36], {benches: [[-36, -27, 0.3], [-58, -14, 1.5]]});
  cell(s, 'bigtree', '大聖誕樹', -12, -4.5, [-12, -21]);
  cell(s, 'cabin', '暖爐小屋', 22, -10, [24, -26], {benches: [[14, -13.6, 0.9], [34, -13.6, -0.9]]});
  cell(s, 'snowmen', '雪人廣場', -40, 13, [-46, 1]);
  cell(s, 'rink', '結冰的湖', 6.5, 1.5, [-8, 14], {spots: Array.from({length: 7}, () => ['skate', RINK.gate[0] - ISLES[6].x + 2, RINK.gate[1] - ISLES[6].z - 1.6, 0] as [Kind, number, number, number])});
  cell(s, 'cocoa', '熱可可攤', 25, 12, [32, 1], {serves: 'cocoa', spots: [...line('queue', 30.6, 5.8, -0.7, 2.5, 4), ...seats(s, 40, 13, 3, 0.2, '#e2445c'), ['work', 32.6, -1.4, -0.27]]});
  cell(s, 'sledhill', '雪橇坡', 51, 18, [56, -14], {spots: [['sled', 56, -13, 0], ['sled', 56, -13, 0], ['sled', 56, -13, 0]]});
  cell(s, 'pier', '碼頭', -34, 60, [-34, 110], {spots: [['fish', -38, 62, -PI / 2]]});
  cell(s, 'igloo', '冰屋', -9, 43, [3, 39]);
  cell(s, 'wishbell', '許願鐘', 32, 39, [36, 31], {benches: [[24, 31, 1.3], [47, 31, -1.4]]});
  const p = (...a: [number, number][]) => path(s, 2.5, a);
  p([-46, -18], [-32, -7], [-32, 5], [-42, 12]); p([-32, -7], [-12, -3]); p([-12, -3], [8, -8], [22, -10]); p([-42, 11], [-26, 8], [-22, -4]); p([-42, 11], [-36, 30], [-34, 46]); p([22, -10], [26, 12]); p([8, -4], [8, 1], [25, 12]);
  p([25, 12], [40, 20], [51, 18]); p([26, 12], [22, 26], [32, 40]); p([-34, 44], [-22, 43], [-9, 43]); p([-9, 43], [2, 50], [18, 46], [32, 40]); p([51, 18], [66, 8], [64, -10], [57, -15]); }
{ const s = 1;
  cell(s, 'garden', '花園', -78, 24, [-86, 8], {benches: [[-86, 30, 1.6]]}); cell(s, 'castlegate', '城堡大門', 6, 25, [6, 0]); cell(s, 'cloister', '城牆迴廊', 74, 14, [74, 0]);
  cell(s, 'signup', '報名處', -48, 46, [-50, 38]);
  cell(s, 'lawntable', '草地棋桌', 2, 48, [2, 48], {spots: [['play', 2 - 5.6, 48, PI / 2, 1.45], ['play', 2 + 5.6, 48, -PI / 2, 1.45], ...ringOf('watch', 2, 48, 7.6, -0.95, 0.95, 5), ...ringOf('watch', 2, 48, 7.8, PI - 0.9, PI + 0.9, 5), ...line('queue', -10, 48, -2.7, 0.35, 4)]});
  cell(s, 'gardentable', '樹蔭棋桌', 42, 46, [42, 46], {spots: ringOf('sit', 42, 46, 5.2, 0.4, 0.4 + PI * 1.5, 4, 1.45)});
  cell(s, 'snacks', '點心攤', 72, 40, [78, 30], {serves: 'popcorn', spots: line('queue', 77, 36, -0.7, 2.5, 3)});
  cell(s, 'pier', '碼頭', -34, 92, [-34, 140]); cell(s, 'seatable', '海邊棋桌', -4, 71, [-4, 71], {spots: ringOf('sit', -4, 71, 5.2, 0.4, 0.4 + PI * 1.5, 4, 1.45)}); cell(s, 'beach', '沙灘', 40, 72, [44, 120], {benches: [[34, 74, 0], [46, 73, 0.1]]});
  const p = (...a: [number, number][]) => path(s, 2.8, a); path(s, 6, [[6, 14], [6, 32]]); p([-78, 24], [-48, 46], [-34, 80]); p([-78, 24], [-40, 26], [6, 28], [40, 26], [74, 18]); p([6, 28], [-3, 36], [-14, 46], [-48, 46]); p([4, 34], [15, 46], [32, 52], [56, 48], [72, 40]); p([-16, 47], [-14, 62], [-34, 78]); p([15, 47], [12, 64], [40, 70]); }
{ const s = 2;
  cell(s, 'balloon', '熱氣球草坡', -76, 18, [-84, 4]); cell(s, 'tentdoor', '大帳篷門口', -4, 45, [-4, 20]); cell(s, 'backstage', '後台', 74, -10, [60, -14]);
  cell(s, 'signup', '報名處', -50, 42, [-52, 33]); cell(s, 'hearttable', '紅心牌桌', -30, 52, [-30, 52], {spots: ringOf('sit', -30, 52, 5.2, 0.4, 0.4 + PI * 1.5, 4, 1.45)}); cell(s, 'spadetable', '黑桃牌桌', 24, 52, [24, 52], {spots: ringOf('sit', 24, 52, 5.2, 0.4, 0.4 + PI * 1.5, 4, 1.45)});
  cell(s, 'snacks', '點心攤', 60, 40, [66, 32], {serves: 'popcorn', spots: line('queue', 64.6, 37, -0.7, 2.5, 3)}); cell(s, 'pier', '碼頭', -46, 78, [-46, 120]); cell(s, 'moontable', '月光牌桌', -4, 63, [-4, 100]); cell(s, 'picnic', '野餐草地', 42, 56, [42, 56]);
  const p = (...a: [number, number][]) => path(s, 2.8, a); p([-76, 18], [-50, 42], [-42, 52], [-46, 68]); p([-50, 42], [-22, 44], [-4, 45], [30, 44], [60, 40]); p([60, 40], [76, 22], [74, -10]); p([-4, 45], [-4, 62]); }
{ const s = 3;
  cell(s, 'base', '燈塔腳下', 0, 10, [0, -10]); cell(s, 'top', '燈塔頂', 15, 4, [0, -10]); cell(s, 'pier', '碼頭', -44, 56, [-44, 100]); cell(s, 'shells', '貝殼步道', -20, 26, [-20, 60]);
  cell(s, 'meadow', '星空草原', 30, 14, [60, -40], {benches: [[30, 8, 0.4]]}); cell(s, 'observatory', '觀星台', 48, 8, [54, -4]); cell(s, 'tidepool', '潮池', -56, 14, [-62, 18]);
  cell(s, 'campfire', '營火沙灘', -4, 38, [-4, 38], {spots: ringOf('ground', -4, 38, 5.6, 0.5, 5.8, 7)}); cell(s, 'hammock', '吊床林', 22, 32, [22, 60], {benches: [[24, 34, 0.1]]}); cell(s, 'farbench', '世界盡頭的長椅', 50, 24, [100, 40], {benches: [[52, 24, 1.2]]});
  const p = (...a: [number, number][]) => path(s, 2.4, a); p([0, 10], [-20, 26], [-42, 34]); p([0, 10], [15, 8], [30, 14], [48, 10]); p([-20, 26], [-4, 29], [22, 30], [50, 22]); p([30, 14], [22, 30]); p([-42, 34], [-56, 16]); }
{ const s = 7, u = 70 / 54, S = (kind: Kind, x: number, z: number, dx: number, dz: number, n: number) => line(kind, x * u, z * u, dx, dz, n);
  cell(s, 'lanterns', '燈籠街', -40 * u, 3 * u, [-38 * u, -5 * u]); cell(s, 'noodles', '麵攤', -21 * u, 1 * u, [-22 * u, -9 * u], {serves: 'noodles', spots: S('queue', -21.4, -2.6, 0.3, 2.6, 3)}); cell(s, 'games', '撈金魚攤', -13 * u, 13 * u, [-20 * u, 12 * u], {spots: ringOf('stand', -20 * u, 12 * u, 10, 0.4, 2.6, 4)});
  cell(s, 'stage', '街頭舞台', 24 * u, 20.5 * u, [29 * u, 13 * u]); cell(s, 'square', '夜市廣場', 5 * u, 13 * u, [5 * u, 18 * u], {spots: [-4, -1.4, 1.4, 4].flatMap((a) => [['sit', (5 + a) * u, 21.4 * u, PI, 1.7], ['sit', (5 + a) * u, 14.6 * u, 0, 1.7]] as [Kind, number, number, number, number][])});
  cell(s, 'snacks', '點心攤', 18 * u, -1 * u, [19 * u, -12 * u], {serves: 'juice', spots: S('queue', 18.6, -5.4, 0, 2.6, 3)}); cell(s, 'fortune', '占卜小屋', 33 * u, 5 * u, [36 * u, 2 * u]); cell(s, 'pier', '碼頭', 0, 56, [0, 100]); cell(s, 'mystery', '秘密攤位', -30 * u, 17 * u, [-37 * u, 11 * u]); cell(s, 'seawall', '看海堤防', 16 * u, 27 * u, [16 * u, 60 * u]); }
{ const s = 4;
  cell(s, 'dicelamp', '骰子燈架', -38, 28, [-38, 0]); cell(s, 'bignumber', '數字塔', 56, 25, [88, 0]); cell(s, 'steps', '九十九階', 42, 10, [42, -20]); cell(s, 'signup', '報名處', -70, 35, [-75, 27]);
  cell(s, 'reversetable', '迴轉牌桌', -8, 43, [-8, 43], {spots: ringOf('sit', -8, 43, 5.2, 0.4, 0.4 + PI * 1.5, 4, 1.45)}); cell(s, 'cliffedge', '崖邊牌桌', 32, 46, [32, 46], {spots: ringOf('sit', 32, 46, 5.2, 0.4, 0.4 + PI * 1.5, 4, 1.45)});
  cell(s, 'snacks', '點心攤', 62, 42, [68, 33], {serves: 'popcorn', spots: line('queue', 66.6, 37.5, -0.7, 2.5, 3)}); cell(s, 'pier', '碼頭', -46, 76, [-46, 120]); cell(s, 'domino', '骨牌沙灘', -14, 60, [-14, 100], {benches: [[-3, 59, 0.1]]}); cell(s, 'calmbench', '冷靜長椅', 24, 60, [24, 110], {benches: [[17, 60, -0.1], [30, 59, 0.15]]});
  const p = (...a: [number, number][]) => path(s, 2.8, a); p([-70, 35], [-54, 31], [-38, 28], [-14, 31], [10, 29], [36, 27], [56, 25]); p([42, 26], [42, 8]); p([-70, 35], [-56, 47], [-46, 62]); p([-14, 31], [-16, 43], [-16, 52], [-14, 60]); p([36, 27], [23, 38], [22, 50], [24, 59]); p([56, 25], [62, 42]); p([-46, 60], [-14, 60]); }
// Everything is in front of the cardboard castle: it reaches from shore to shore, so nobody can walk round to the back.
if (!HIDDEN.includes('bluff')) { const s = isleOf('bluff'), four = (x: number, z: number) => ({spots: ringOf('sit', x, z, 5.2, 0.4, 0.4 + PI * 1.5, 4, 1.45)});
  cell(s, 'facade', '豪華大門', -40, 19, [-20, 6]); cell(s, 'scaffold', '鷹架後台', 3, 28, [20, 0]); cell(s, 'statue', '傳說銅像', 43, 34, [50, 20]);
  cell(s, 'signup', '報名處', -65, 23, [-70, 14]); cell(s, 'masktable', '面具牌桌', -21, 31, [-21, 31], four(-21, 31)); cell(s, 'truthtable', '真心牌桌', 23, 36, [23, 36], four(23, 36));
  cell(s, 'snacks', '點心攤', 53, 42, [59, 36], {serves: 'popcorn'}); cell(s, 'pier', '碼頭', -48, 64, [-48, 110]); cell(s, 'drytable', '海底牌桌', -2, 46, [-2, 46], four(-2, 46)); cell(s, 'confess', '說實話的樹洞', 33, 47, [34, 80], {benches: [[37, 47, 0.1]]});
  const p = (...a: [number, number][]) => path(s, 2.6, a); p([-48, 50], [-55, 36], [-65, 23], [-40, 19], [-30, 22], [3, 27], [14, 28], [43, 34], [53, 42]); p([-55, 36], [-32, 39], [-12, 38], [10, 37], [14, 28]); p([10, 37], [14, 46], [33, 47], [43, 34]); }
/** Every island where boats call has one pier; the boats lie along the outer side of its head. */
export const PIERS: Pier[] = [
  {isle: 0, x: 0, z0: 63, z1: 103, half: 13.5, deep: 4, stem: 4.4, y: 2.52},
  ...([...[[1, -34, 26], [2, -46, 24], [3, -44, 24], [6, -34, 22], [7, 0, 20], [4, -46, 24]], ...(isleOf('bluff') < 0 ? [] : [[isleOf('bluff'), -48, 24]])] as [number, number, number][]).map(([isle, dx, L]): Pier => { const q = ISLES[isle], x = q.x + dx, shore = q.z + q.rz * Math.sqrt(1 - (dx / q.rx) ** 2) * 0.9; let z0 = shore; while (heightAt(q, x, z0).h < 1.6) z0--; return {isle, x, z0, z1: shore + L, half: 14, deep: 4, stem: 4.6, y: 2.6}; }),
];
for (const q of NEW) {
  settle(q.isle);
  const s = ISLES.push(q.isle) - 1, {x, z, rx, rz} = q.isle, {dx, length} = q.pier, out = z + rz * Math.sqrt(1 - (dx / rx) ** 2) * 0.9, z1 = out + length; let z0 = out; while (heightAt(q.isle, x + dx, z0).h < 1.6) z0--;
  q.place({cell: (...a) => cell(s, ...a), path: (...a) => path(s, ...a), line, ring: ringOf, seats: (...a) => seats(s, ...a), face, ground: (a, b) => heightAt(q.isle, x + a, z + b).h});
  PIERS.push({isle: s, x: x + dx, z0, z1, half: 14, deep: 4, stem: 4.6, y: 2.6});
}
/** Islands of the table without a model: only land and trees. */
export const PLAIN: number[] = [];
for (const id of Object.keys(PLACES)) if (isleOf(id) < 0 && !HIDDEN.includes(id)) { const q: Isle = {id, name: '', x: 0, z: 0, rx: 80, rz: 60, seed: 40 + PLAIN.length, h: 5}; settle(q); PLAIN.push(ISLES.push(q) - 1); }
