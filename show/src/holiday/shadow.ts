import type {At, Sky} from "../world/map.ts";

export type Head = "rabbit" | "cat" | "bird" | "dino" | "elephant" | "snail" | "fish" | "crab";
export type Trunk = "teapot" | "bread" | "balloon" | "boat" | "turtle" | "caterpillar" | "cloud" | "drum";
export type Tail = "octopus" | "peacock" | "whale" | "spring" | "broom" | "kite" | "fox" | "rocket";
export type Motion = "yawn" | "moon" | "dance" | "sneeze" | "swim" | "nap";
export type Kind = "head" | "body" | "tail";
export type Figure = {head: Head; body: Trunk; tail: Tail; motion: Motion};
/** What is on the cloud, from the server: `text` is the sentence that the makers read, `makers` the names in it. Times are ISO. */
export type Shadow = Figure & {id: string; text: string; makers: string[]; since: string; until: string};
/** Who holds something up before the lamp. The server tells only the kind until the light turns. */
export type Raised = {by: string; kind: Kind};

/** With `w` it is a line of that width with round ends, without it a filled shape. */
export type Shape = {d: string; w?: number};
/** `cuts` are openings the light falls through, `eyes` are [x, y, r], the mouth opens at `mouth`. */
export type Part = {name: string; ink: Shape[]; cuts?: Shape[]; eyes?: [number, number, number][]; mouth?: At};

/** Every head turns on NECK and every tail on REAR; each body covers both. The animal looks to the right. */
export const NECK: At = [52, -34], REAR: At = [-64, 6];
/** Room for any animal at rest: x, y, width, height. */
export const ROOM = [-182, -176, 356, 280] as const;
const FEET: At = [0, 60];

const r1 = (n: number) => Math.round(n * 10) / 10;
function oval(x: number, y: number, rx: number, ry = rx, degrees = 0): string {
  const a = degrees * Math.PI / 180, k = 0.5523;
  const p = (u: number, v: number) => `${r1(x + u * rx * Math.cos(a) - v * ry * Math.sin(a))} ${r1(y + u * rx * Math.sin(a) + v * ry * Math.cos(a))}`;
  return `M${p(1, 0)}C${p(1, k)} ${p(k, 1)} ${p(0, 1)}C${p(-k, 1)} ${p(-1, k)} ${p(-1, 0)}C${p(-1, -k)} ${p(-k, -1)} ${p(0, -1)}C${p(k, -1)} ${p(1, -k)} ${p(1, 0)}Z`;
}
const round = (...of: Parameters<typeof oval>): Shape => ({d: oval(...of)});
/** A filled shape with rounded corners. */
const soft = (d: string, w = 6): Shape[] => [{d}, {d, w}];
/** A point `far` from (x, y); 90 degrees is up. */
const away = (x: number, y: number, far: number, degrees: number): At => [r1(x + far * Math.cos(degrees * Math.PI / 180)), r1(y - far * Math.sin(degrees * Math.PI / 180))];
const feet = (...at: number[]): Shape[] => at.map((x) => ({d: `M${x} 42V64H${x + 7}`, w: 21}));
const neck: Shape = {d: "M52 -34L78 -62", w: 46};
const root: Shape = {d: "M-54 5L-82 2", w: 36};
const coil = Array.from({length: 121}, (_, n) => {
  const t = n / 120, a = t * Math.PI * 6, along = 100 * t + 21 * Math.sin(a), side = 27 * Math.cos(a);
  return `${n ? "L" : "M"}${r1(-109 - 0.36 * along + 0.93 * side)} ${r1(5 - 0.93 * along - 0.36 * side)}`;
}).join("");
const FAN = [92, 112, 132, 152, 172, 192, 212];

export const HEADS: Record<Head, Part> = {
  rabbit: {name: "兔子頭", ink: [neck, round(86, -76, 35, 30), round(110, -68, 17, 15), round(68, -126, 12, 38, -14), round(97, -128, 12, 38, 10)], eyes: [[100, -82, 6]], mouth: [114, -63]},
  cat: {name: "貓頭", ink: [neck, round(88, -76, 39, 31), {d: "M52 -80Q50 -124 59 -126Q74 -122 88 -102Z"}, {d: "M92 -102Q108 -122 119 -126Q128 -120 125 -78Z"}, {d: "M112 -68L150 -77M112 -61L150 -58", w: 5}], eyes: [[86, -80, 6], [109, -80, 6]], mouth: [99, -62]},
  bird: {name: "小鳥頭", ink: [neck, round(84, -78, 32, 30), {d: "M104 -98Q142 -88 148 -74Q128 -62 102 -58Z"}, {d: "M80 -102Q74 -120 60 -124M82 -102Q82 -122 80 -132M86 -102Q92 -120 102 -126", w: 10}], eyes: [[95, -84, 6]], mouth: [124, -74]},
  dino: {name: "恐龍頭", ink: [neck, ...soft("M88 -58C70 -46 50 -50 44 -58L36 -66Q26 -74 16 -84Q24 -92 32 -94Q18 -100 15 -114Q28 -118 38 -116Q30 -126 32 -140Q46 -138 55 -131Q56 -142 68 -150C90 -132 96 -90 88 -58Z"), {d: "M74 -112C98 -118 118 -106 134 -90Q162 -84 160 -58Q159 -46 150 -52Q142 -56 134 -51C114 -42 86 -44 72 -56Z"}, ...soft("M88 -107L108 -98Q126 -120 136 -152Q110 -134 88 -107Z"), ...soft("M124 -90L137 -82L144 -102Q131 -100 124 -90Z")], cuts: [{d: "M78 -124Q94 -86 74 -52", w: 5}, {d: "M110 -61Q128 -58 146 -68", w: 5}], eyes: [[109, -82, 7]], mouth: [128, -61]},
  elephant: {name: "大象頭", ink: [neck, round(88, -80, 37, 34), round(58, -86, 29, 37, -10), {d: "M112 -74Q134 -66 134 -40", w: 24}, {d: "M134 -44Q134 -20 149 -21Q163 -24 158 -42", w: 17}], cuts: [{d: "M76 -112Q94 -84 77 -56", w: 5}], eyes: [[107, -88, 6]], mouth: [110, -58]},
  snail: {name: "蝸牛頭", ink: [neck, round(82, -68, 31, 25), round(100, -60, 25, 19), {d: "M76 -82Q72 -106 62 -122M94 -82Q98 -106 110 -122", w: 10}, round(61, -126, 13), round(112, -126, 13)], cuts: [{d: "M98 -54Q108 -49 116 -58", w: 5}], eyes: [[63, -127, 6], [114, -127, 6]], mouth: [108, -56]},
  fish: {name: "魚頭", ink: [neck, {d: "M36 -56C42 -112 102 -124 134 -100Q144 -92 146 -84Q147 -78 140 -77L128 -74L139 -71Q146 -69 143 -62C130 -30 70 -24 38 -46Z"}, {d: "M44 -84Q26 -116 36 -142Q56 -148 78 -138Q100 -128 114 -106L80 -92Z"}, {d: "M60 -44L64 -18Q86 -6 104 -18Q116 -28 114 -48Z"}], cuts: [{d: "M92 -104Q74 -74 92 -42", w: 5}, {d: "M68 -92Q78 -84 68 -76Q78 -68 68 -60M52 -84Q62 -76 52 -68Q62 -60 52 -52", w: 4}, {d: "M50 -106L45 -130M65 -112L62 -132M80 -116L79 -128M88 -20L89 -30M101 -24L100 -34", w: 4}], eyes: [[113, -87, 10]], mouth: [131, -74]},
  crab: {name: "螃蟹頭", ink: [neck, round(88, -74, 43, 28), {d: "M78 -94V-114M100 -94V-114", w: 9}, round(77, -117, 11), round(101, -117, 11), {d: "M54 -82Q37 -90 34 -106M122 -82Q140 -90 143 -106", w: 13}, {d: "M34 -106Q14 -118 25 -139M34 -106Q54 -118 43 -139M143 -106Q123 -118 134 -139M143 -106Q163 -118 152 -139", w: 12}, {d: "M120 -66L144 -58M114 -56L132 -42", w: 8}], cuts: [{d: "M78 -66Q90 -56 102 -66", w: 5}], eyes: [[79, -118, 5], [103, -118, 5]], mouth: [90, -63]},
};

export const BODIES: Record<Trunk, Part> = {
  teapot: {name: "茶壺身體", ink: [round(0, 2, 76, 50), {d: "M-30 -46Q0 -58 30 -46", w: 13}, round(0, -62, 10, 9), {d: "M-46 -34C-46 -108 40 -108 38 -38", w: 11}, {d: "M-34 42H34L42 62Q0 68 -42 62Z"}]},
  bread: {name: "吐司身體", ink: [{d: "M-52 54Q-66 54 -66 40V-6C-90 -18 -84 -62 -46 -62H42C80 -62 86 -18 64 -6V40Q64 54 50 54Z"}, ...feet(-36, 28)], cuts: [{d: "M-58 -15C-76 -24 -70 -50 -45 -50H41C67 -50 72 -24 56 -15", w: 6}]},
  balloon: {name: "氣球身體", ink: [{d: "M-70 -10C-70 -48 -40 -72 0 -72C40 -72 72 -48 72 -10C70 20 40 34 26 52H-26C-40 34 -70 20 -70 -10Z"}, {d: "M-21 50L-18 70M21 50L18 70", w: 7}, {d: "M-27 68Q-27 65 -23 65H23Q27 65 27 68L23 88Q22 95 15 95H-15Q-22 95 -23 88Z"}]},
  boat: {name: "小船身體", ink: [{d: "M-90 -16C-60 -8 -34 -6 -8 -8C20 -12 36 -40 86 -48C88 2 68 46 36 48H-46C-74 44 -88 14 -90 -16Z"}, {d: "M-6 -4V-104", w: 9}, {d: "M-7 -98Q-44 -66 -50 -26H-7Z"}, {d: "M-5 -92Q20 -70 24 -40L-5 -28Z"}, {d: "M-88 54Q-70 40 -52 54T-16 54T20 54T56 54T88 52", w: 10}]},
  turtle: {name: "龜殼身體", ink: [{d: "M-76 30C-76 -32 -42 -64 0 -64C42 -64 78 -32 78 30Z"}, {d: "M-76 30H78", w: 22}, ...feet(-48, 42)]},
  caterpillar: {name: "毛毛蟲身體", ink: [round(-60, 14, 28), round(-24, 0, 32), round(16, 2, 32), round(50, -14, 33), {d: "M-68 36V54M-50 36V54M-32 26V50M-14 26V50M8 28V50M26 28V50M46 12V38M62 10V34", w: 11}]},
  cloud: {name: "棉花糖身體", ink: [round(0, -10, 60, 48), round(-54, 4, 28), round(-44, -34, 27), round(-6, -54, 29), round(38, -38, 31), round(56, -2, 29), round(30, 24, 26), round(-28, 26, 26), {d: "M-31 34H31L9 93Q7 98 0 98Q-7 98 -9 93Z"}], cuts: [{d: "M-13 57Q0 61 13 57", w: 6}, {d: "M-6 77L7 73", w: 6}, {d: "M-54 -20Q-48 -40 -28 -34M-16 -46Q0 -62 16 -46M-34 14Q-26 -6 -6 4M12 -4Q28 -20 40 -2M6 30Q16 14 32 24", w: 5}]},
  drum: {name: "大鼓身體", ink: [{d: "M-68 -50H66Q82 0 66 48H-68Q-84 0 -68 -50Z"}, {d: "M-72 -52H70M-72 46H70", w: 14}, ...feet(-40, 32)], cuts: [{d: "M-46 34L-30 -32L-13 34L4 -32L21 34L38 -6", w: 5}]},
};

export const TAILS: Record<Tail, Part> = {
  octopus: {name: "章魚腳尾巴", ink: [root, {d: "M-78 -4C-98 -30 -104 -70 -130 -68C-148 -64 -144 -44 -131 -48M-80 0C-108 -20 -130 -8 -148 -20C-160 -30 -170 -14 -160 -6M-80 6C-106 14 -124 6 -142 20C-152 32 -140 42 -132 34M-76 10C-90 32 -104 34 -108 52C-108 66 -92 66 -92 54", w: 15}]},
  peacock: {name: "孔雀尾巴", ink: [root, {d: `M-72 0${FAN.map((a) => `L${away(-72, 0, 86, a)}`).join("")}Z`}, ...FAN.flatMap((a) => [round(...away(-72, 0, 48, a), 46, 13, -a), round(...away(-72, 0, 88, a), 17)])], cuts: FAN.map((a) => round(...away(-72, 0, 90, a), 6))},
  whale: {name: "鯨魚尾巴", ink: [{d: "M-10 8L-30 -3Q-46 -9 -62 -12C-86 -17 -102 -32 -108 -54L-134 -46C-130 -4 -100 28 -52 28Q-28 26 -10 8Z"}, {d: "M-112 -40C-128 -44 -164 -48 -170 -80C-146 -90 -122 -78 -116 -56Z"}, {d: "M-128 -42C-114 -60 -108 -92 -78 -98C-70 -72 -88 -46 -112 -38Z"}]},
  spring: {name: "彈簧尾巴", ink: [root, {d: coil, w: 11}]},
  broom: {name: "掃把尾巴", ink: [root, {d: "M-80 0L-108 -34", w: 15}, ...soft("M-118 -26C-126 -34 -140 -46 -168 -52L-114 -116C-104 -90 -100 -68 -96 -50Z", 5)], cuts: [{d: "M-119 -38L-106 -53M-164 -74L-134 -54M-149 -94L-124 -63M-133 -115L-114 -70", w: 6}]},
  kite: {name: "風箏尾巴", ink: [root, {d: "M-80 2C-100 22 -122 14 -124 -10", w: 8}, {d: "M-124 -10L-166 -46L-148 -102L-106 -66Z"}, {d: "M-124 -10L-166 -46L-148 -102L-106 -66Z", w: 9}, {d: "M-107 13L-120 32L-98 34ZM-107 13L-104 -8L-88 6Z", w: 5}, {d: "M-107 13L-120 32L-98 34ZM-107 13L-104 -8L-88 6Z"}], cuts: [{d: "M-124 -10L-148 -102M-166 -46L-106 -66", w: 4}]},
  fox: {name: "狐狸尾巴", ink: [{d: "M-10 8L-30 -3Q-46 -9 -62 -12C-86 -17 -96 -42 -100 -66C-104 -88 -118 -104 -136 -114C-168 -86 -172 -30 -140 4C-116 28 -82 32 -52 26Q-28 22 -10 8Z"}], cuts: [{d: "M-164 -62L-148 -54L-134 -66L-119 -55L-99 -64", w: 5}]},
  rocket: {name: "火箭尾巴", ink: [root, {d: "M-74 -8L-110 -10", w: 32}, ...soft("M-122 -106C-94 -90 -83 -45 -101 5H-144C-162 -45 -151 -90 -122 -106Z"), ...soft("M-95 -32Q-76 -18 -79 16Q-92 7 -106 5Z"), ...soft("M-149 -32Q-169 -18 -166 16Q-153 7 -139 5Z"), {d: "M-139 4C-149 32 -137 41 -133 34C-133 49 -122 56 -122 56C-122 56 -112 49 -112 34C-108 41 -95 32 -106 4Z"}], cuts: [round(-122, -50, 13), {d: "M-148 -77Q-122 -69 -97 -77M-144 14H-101", w: 6}]},
};

export const MOTIONS: Record<Motion, string> = {yawn: "打呵欠", moon: "追月亮", dance: "跳舞", sneeze: "打噴嚏", swim: "游泳", nap: "打瞌睡"};
/** Seconds of one round, after which every motion is where it began. */
export const ROUND = 4;
const STILL: Record<Motion, number> = {yawn: 1.9, moon: 2, dance: 0.5, sneeze: 2.05, swim: 0.5, nap: 1};

/** Turns are clockwise, in radians; `eyes` and `mouth` say how far they are open. */
export type Pose = {x: number; y: number; turn: number; wide: number; tall: number; head: number; tail: number; eyes: number; mouth: number};
const clamp = (x: number) => Math.min(1, Math.max(0, x));
const span = (at: number, start: number, end: number) => { const p = clamp((at - start) / (end - start)); return p * p * (3 - 2 * p); };
const part = (motion: Motion, seconds: number, still: boolean) => ((still ? STILL[motion] : seconds) / ROUND % 1 + 1) % 1;

export function poseOf(motion: Motion, seconds: number, still: boolean): Pose {
  const p = part(motion, seconds, still), wave = (times: number, shift = 0) => Math.sin(2 * Math.PI * (times * p + shift));
  const pose: Pose = {x: 0, y: 0, turn: 0, wide: 1, tall: 1, head: 0, tail: 0, eyes: 1, mouth: 0};
  switch (motion) {
    case "yawn": { const q = span(p, 0.15, 0.42) * (1 - span(p, 0.58, 0.82)); return {...pose, wide: 1 - 0.03 * q, tall: 1 + 0.06 * q, head: -0.28 * q, tail: 0.14 * q + 0.04 * wave(1), eyes: 1 - q, mouth: q}; }
    case "moon": { const q = 0.5 - 0.5 * wave(1, 0.25); return {...pose, x: -22, y: 18 - 12 * Math.abs(wave(2)), wide: 0.8 - 0.02 * q, tall: 0.78 + 0.1 * q, head: -0.1 - 0.12 * q, tail: 0.12 * wave(2)}; }
    case "dance": return {...pose, x: 10 * wave(2), y: -10 * Math.abs(wave(2)), turn: 0.11 * wave(2), head: -0.15 * wave(2), tail: 0.22 * wave(2, 0.25)};
    case "sneeze": { const q = span(p, 0.08, 0.42) * (1 - span(p, 0.46, 0.51)), out = span(p, 0.46, 0.51) * (1 - span(p, 0.56, 0.84)); return {...pose, x: 10 * out - 8 * q, turn: 0.05 * (out - q), tall: 1 + 0.04 * q - 0.05 * out, head: 0.2 * out - 0.26 * q, tail: 0.2 * out - 0.08 * q, eyes: 1 - Math.max(q, out), mouth: Math.max(0.35 * q, 0.8 * out)}; }
    case "swim": return {...pose, x: 12 * wave(1), y: 7 * wave(1, 0.25) - 8, turn: 0.06 * wave(1), head: 0.07 * wave(2), tail: 0.24 * wave(3)};
    case "nap": return {...pose, y: 4, wide: 1.03 - 0.015 * wave(1), tall: 0.91 + 0.03 * wave(1), head: 0.2 - 0.03 * wave(1), tail: -0.08, eyes: 0};
  }
}
/** How far the cloud is pushed aside by a sneeze, in the units of the figure. */
export function shake(motion: Motion, seconds: number, still: boolean): number {
  const q = (part(motion, seconds, still) - 0.47) / 0.4;
  return still || motion !== "sneeze" || q <= 0 || q >= 1 ? 0 : 14 * (1 - q) ** 2 * Math.sin(q * 6 * Math.PI);
}

export type Tones = {ink: string; light: string};
const LIT = "#fff6dc", INK = "#2a2148";
const paths = new Map<string, Path2D>();
function lay(c: CanvasRenderingContext2D, {d, w}: Shape, color: string) {
  let path = paths.get(d);
  if (!path) paths.set(d, path = new Path2D(d));
  if (w) { c.strokeStyle = color; c.lineWidth = w; c.stroke(path); } else { c.fillStyle = color; c.fill(path); }
}
function dot(c: CanvasRenderingContext2D, x: number, y: number, rx: number, ry: number, color: string) {
  c.fillStyle = color; c.beginPath(); c.ellipse(x, y, rx, ry, 0, 0, Math.PI * 2); c.fill();
}
function piece(c: CanvasRenderingContext2D, one: Part, {ink, light}: Tones, [x, y]: At, turn: number, eyes = 1, mouth = 0) {
  c.save(); c.translate(x, y); c.rotate(turn); c.translate(-x, -y);
  for (const shape of one.ink) lay(c, shape, ink);
  for (const shape of one.cuts ?? []) lay(c, shape, light);
  for (const [ex, ey, r] of one.eyes ?? []) dot(c, ex, ey, r, Math.max(1.8, r * eyes), light);
  if (one.mouth && mouth > 0.05) dot(c, ...one.mouth, 3 + 5 * mouth, 9 * mouth, light);
  c.restore();
}
/** What goes with a motion, cut out of the same paper. Nothing fades, as it has only one color. */
function around(c: CanvasRenderingContext2D, motion: Motion, p: number, ink: string) {
  if (motion === "moon") {
    c.save(); c.translate(118 + 12 * Math.sin(2 * Math.PI * p), -186); c.rotate(0.3);
    lay(c, {d: "M4 -22C-18 -20 -26 0 -14 14C-4 26 14 24 21 12C6 14 -6 -2 4 -22Z"}, ink); c.restore();
  } else if (motion === "sneeze") {
    const q = (p - 0.48) / 0.3;
    if (q > 0 && q < 1) for (const [angle, far] of [[-0.5, 44], [-0.15, 58], [0.2, 54], [0.5, 38]]) dot(c, 150 + Math.cos(angle) * far * q, -66 + Math.sin(angle) * far * q + 16 * q * q, 7 * Math.sin(Math.PI * q), 7 * Math.sin(Math.PI * q), ink);
  } else if (motion === "swim") {
    c.save(); c.translate(16 * Math.sin(2 * Math.PI * p), 0);
    lay(c, {d: "M-116 104Q-107 94 -98 104T-80 104T-62 104T-44 104T-26 104T-8 104T10 104T28 104T46 104T64 104T82 104T100 104T118 104T136 104T154 104", w: 7}, ink); c.restore();
  } else if (motion === "nap") for (let n = 0; n < 3; n++) {
    const q = (p + n / 3) % 1, s = Math.sin(Math.PI * q);
    c.save(); c.translate(136 + 26 * q + 5 * Math.sin(q * 9), -96 - 84 * q); c.scale(s, s);
    lay(c, {d: "M-9 -9H9L-9 9H9", w: 6}, ink); c.restore();
  }
}

/** The animal in units of ROOM, without its cloud. `light` is what is seen through its eyes. */
export function drawShadow(c: CanvasRenderingContext2D, {head, body, tail, motion}: Figure, seconds: number, still: boolean, tones: Tones = {ink: INK, light: LIT}) {
  if (!HEADS[head] || !BODIES[body] || !TAILS[tail] || !MOTIONS[motion]) return;
  const pose = poseOf(motion, seconds, still);
  c.save();
  c.lineCap = "round"; c.lineJoin = "round";
  around(c, motion, part(motion, seconds, still), tones.ink);
  c.translate(pose.x + FEET[0], pose.y + FEET[1]); c.rotate(pose.turn); c.scale(pose.wide, pose.tall); c.translate(-FEET[0], -FEET[1]);
  piece(c, TAILS[tail], tones, REAR, pose.tail);
  piece(c, BODIES[body], tones, [0, 0], 0);
  piece(c, HEADS[head], tones, NECK, pose.head, pose.eyes, pose.mouth);
  c.restore();
}

export const CLOUD: Shape = {d: [oval(0, -30, 232, 130), oval(0, 14, 205, 120), oval(-120, -110, 112), oval(0, -140, 118), oval(118, -124, 116), oval(-192, -6, 82), oval(188, -10, 86)].join("")};
export const CLOUD_BOX = {left: 276, right: 276, top: 260, bottom: 152};
const SKIES: Record<Sky, {cloud: string; under: string}> = {day: {cloud: "#ffffff", under: "#cfe6ee"}, dusk: {cloud: "#eab9b4", under: "#b98299"}, night: {cloud: "#8d92c6", under: "#5d629d"}};
const mix = (a: string, b: string, p: number) => `#${[1, 3, 5].map((n) => Math.round(parseInt(a.slice(n, n + 2), 16) * (1 - p) + parseInt(b.slice(n, n + 2), 16) * p).toString(16).padStart(2, "0")).join("")}`;

/** Seconds: the beam turns to the cloud, the shadow grows, and before the end it goes. */
export const TURNS = 1.2, GROWS = 0.9, GOES = 1.2;
export type Seen = {/** The beam: 0 is turned away. */ beam: number; shadow: number; /** Seconds of the motion. */ at: number};
export function seenAt({since, until}: Pick<Shadow, "since" | "until">, now: number, still: boolean): Seen | null {
  const gone = (now - Date.parse(since)) / 1000, left = (Date.parse(until) - now) / 1000;
  if (!(gone >= 0 && left > 0)) return null;
  if (still) return {beam: 1, shadow: 1, at: 0};
  return {beam: Math.min(span(gone, 0, TURNS), span(left, 0, GOES / 2)), shadow: Math.min(span(gone, TURNS, TURNS + GROWS), span(left, GOES / 2, GOES)), at: Math.max(0, gone - TURNS - GROWS)};
}

/** In pixels: the lamp, the middle of the cloud, and one unit of the figure. */
export type Stage = {lamp: At; cloud: At; size: number};
/** The cloud floats beside the house of the lamp, between the header and the heads of the residents, and leaves the screen with the lamp. `unit` is one unit of the cell art in pixels. */
export function stageAt(lamp: At, unit: number, top: number): Stage {
  const {right, top: high, bottom} = CLOUD_BOX;
  const size = Math.max(0.28, Math.min(0.6 * unit, (lamp[1] + 60 * unit - top) / (high + bottom)));
  const beside = lamp[0] - 64 * unit - right * size;
  // On a phone the cloud may reach over the edge of the screen, but the animal may not.
  return {lamp, size, cloud: [Math.max(beside, Math.min(lamp[0], 200 * size)), Math.min(lamp[1] + 20 * unit, Math.max(top + high * size, lamp[1] - 190 * unit))]};
}

/** The beam, the cloud, and what is on it; without a shadow only the cloud. */
export function drawShadowScene(c: CanvasRenderingContext2D, {lamp, cloud, size}: Stage, shadow: Shadow | null, now: number, sky: Sky, still: boolean) {
  const seen = shadow && seenAt(shadow, now, still), beam = seen?.beam ?? 0;
  const drift = still ? 0 : 7 * Math.sin(now / 5000) + (seen?.shadow ? shake(shadow!.motion, seen.at, still) : 0);
  const [x, y] = [cloud[0] + drift * size, cloud[1]];
  const light = mix(SKIES[sky].cloud, LIT, beam);
  c.save();
  c.lineCap = "round"; c.lineJoin = "round";
  if (beam > 0) {
    const middle = Math.atan2(y - lamp[1], x - lamp[0]) + (1 - beam) * 0.9, far = Math.hypot(x - lamp[0], y - lamp[1]), half = Math.atan2(170 * size, far);
    const before = c.globalAlpha;
    c.fillStyle = "#ffe9a0";
    for (const [part, strength] of [[1, 0.34], [0.6, 0.3]]) {
      c.globalAlpha = before * strength * beam;
      c.beginPath(); c.moveTo(...lamp);
      c.lineTo(lamp[0] + Math.cos(middle - half * part) * far, lamp[1] + Math.sin(middle - half * part) * far);
      c.lineTo(lamp[0] + Math.cos(middle + half * part) * far, lamp[1] + Math.sin(middle + half * part) * far);
      c.closePath(); c.fill();
    }
    c.globalAlpha = before;
  }
  c.translate(x, y); c.scale(size, size);
  c.save(); c.translate(0, 16); lay(c, CLOUD, mix(SKIES[sky].under, "#e8c98f", beam * 0.6)); c.restore();
  lay(c, CLOUD, light);
  if (seen && seen.shadow > 0) {
    c.clip(paths.get(CLOUD.d)!);
    const grown = 1.3 - 0.3 * seen.shadow;
    c.scale(grown, grown);
    drawShadow(c, shadow!, seen.at, still, {ink: mix(light, INK, seen.shadow), light});
  }
  c.restore();
}
/** The middle of the lamp in the cell "top" of the lighthouse. */
export const LAMP: At = [0, -188];

/** A board in the raised hand of a resident whose feet are at the origin: it tells the kind and never which one. */
export function drawSign(c: CanvasRenderingContext2D, kind: Kind, hand: At) {
  const tone = (of: Kind) => of === kind ? "#4b2f6e" : "#d9c9ea";
  c.save(); c.translate(hand[0], hand[1]);
  c.lineCap = "round"; c.lineJoin = "round";
  lay(c, {d: "M0 12V-20", w: 9}, "#c99a5e");
  c.translate(0, -52);
  dot(c, 0, 0, 44, 38, "#4b2f6e"); dot(c, 0, 0, 39, 33, "#fff4dc");
  lay(c, {d: "M-15 5Q-28 4 -28 -10", w: 9}, tone("tail"));
  dot(c, -1, 8, 16, 12, tone("body"));
  dot(c, 18, -9, 11, 10, tone("head"));
  c.restore();
}
