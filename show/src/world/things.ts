/** What residents catch, give and wear, about 150 wide around the origin, in few enough strokes to be known at the size of a thumbnail. */
type Paint = (c: CanvasRenderingContext2D) => void;
const INK = "#2a2147";
const fill = (c: CanvasRenderingContext2D, color: string, path: string) => { c.fillStyle = color; c.fill(new Path2D(path)); };
const line = (c: CanvasRenderingContext2D, color: string, width: number, path: string) => { c.strokeStyle = color; c.lineWidth = width; c.lineCap = c.lineJoin = "round"; c.stroke(new Path2D(path)); };
const dot = (c: CanvasRenderingContext2D, color: string, x: number, y: number, r: number, tall = r) => { c.fillStyle = color; c.beginPath(); c.ellipse(x, y, r, tall, 0, 0, 7); c.fill(); };
const eye = (c: CanvasRenderingContext2D, x: number, y: number, r = 8) => { dot(c, "#fff", x, y, r); dot(c, INK, x + r * 0.25, y, r * 0.55); };

/** A fish that looks to the right: half its length and height, its back, belly and fins. */
const fish = (w: number, h: number, back: string, belly: string, fin: string, more?: Paint): Paint => (c) => {
  fill(c, fin, `M${-w * 0.7} 0L${-w * 1.2} ${-h * 0.85}Q${-w} 0 ${-w * 1.2} ${h * 0.85}ZM${-w * 0.35} ${-h * 0.7}Q0 ${-h * 1.75} ${w * 0.35} ${-h * 0.75}ZM${-w * 0.1} ${h * 0.7}L${-w * 0.35} ${h * 1.4}L${w * 0.2} ${h * 0.75}Z`);
  fill(c, back, `M${-w * 0.8} 0Q${-w * 0.2} ${-h * 1.35} ${w * 0.55} ${-h * 0.75}Q${w * 0.95} ${-h * 0.4} ${w} 0Q${w * 0.95} ${h * 0.4} ${w * 0.55} ${h * 0.75}Q${-w * 0.2} ${h * 1.35} ${-w * 0.8} 0Z`);
  fill(c, belly, `M${-w * 0.7} ${h * 0.08}Q${w * 0.2} ${h * 0.5} ${w * 0.97} ${h * 0.12}Q${w * 0.9} ${h * 0.45} ${w * 0.55} ${h * 0.75}Q${-w * 0.15} ${h * 1.3} ${-w * 0.7} ${h * 0.08}Z`);
  more?.(c);
  eye(c, w * 0.62, -h * 0.2, Math.max(6, h * 0.2));
};

/** A bowl of seafood soup. The steam sways with the time. */
export function drawSoup(c: CanvasRenderingContext2D, time: number) {
  const sway = 8 * Math.sin(time * 2);
  line(c, "#c3cde0", 7, [-26, 2, 30].map((x, n) => `M${x} -30Q${x - 12 + (n % 2 ? -sway : sway)} -42 ${x} -52T${x + sway / 2} -72`).join(""));
  fill(c, "#3d7ad8", "M-72 -14H72Q66 44 28 48V56H-28V48Q-66 44 -72 -14Z");
  line(c, "#fffaf0", 6, "M-48 14Q-36 2 -24 14T0 14T24 14T48 14");
  dot(c, "#fffaf0", 0, -14, 72, 20); dot(c, "#f0a04b", 0, -13, 61, 14);
  line(c, "#ff6b57", 12, "M-44 -14Q-38 -36 -12 -24");
  fill(c, "#4a3f70", "M4 -10Q2 -34 24 -36Q46 -34 42 -10Z"); line(c, "#a9a0d0", 4, "M23 -14V-30M14 -14L11 -26M32 -14L35 -26");
  line(c, "#4fae6a", 6, "M-10 -8L-2 -10M-28 -6L-22 -5M50 -14L54 -13");
}

const THINGS: Record<string, [name: string, paint: Paint]> = {
  sardine: ["小沙丁", fish(50, 17, "#5b8fc4", "#dfeaf5", "#4a76a8")],
  mackerel: ["竹莢魚", fish(62, 22, "#4f9a94", "#e4f1ea", "#e0b64c", (c) => line(c, "#e8c65a", 5, "M-44 2Q0 -8 40 -2"))],
  flying: ["飛魚", (c) => { fish(62, 18, "#4a6fd0", "#e6ecff", "#7d9bf0")(c); fill(c, "#a9c0ff", "M14 -10Q-20 -74 -62 -62Q-40 -22 6 -4Z"); line(c, "#6f8de6", 4, "M8 -12L-44 -54M4 -8L-34 -32"); }],
  squid: ["花枝", (c) => { line(c, "#e58aa4", 9, "M-22 6Q-54 -6 -74 4M-22 14Q-52 14 -72 26M-22 -4Q-50 -26 -70 -20M-22 20Q-44 36 -62 44"); fill(c, "#f7b3c4", "M-30 -26H18Q50 -20 74 6Q50 30 18 36H-30Z"); fill(c, "#e58aa4", "M34 -18L58 -46L74 6L58 54L34 28Z"); eye(c, -16, 4, 9); }],
  puffer: ["河豚", (c) => { line(c, "#b98d3c", 6, "M-46 -36L-58 -50M0 -52V-68M44 -36L56 -50M-50 34L-62 46M2 50V66M46 34L58 46"); fill(c, "#d9ab4e", "M-50 0L-82 -20V20Z"); dot(c, "#eec566", 0, 0, 54, 50); fill(c, "#fff6df", "M-50 14Q0 34 50 14Q36 50 0 50Q-36 50 -50 14Z"); [[-20, -26], [6, -34], [-6, -12]].forEach(([x, y]) => dot(c, "#a87a35", x, y, 6)); eye(c, 28, -10, 11); line(c, "#a87a35", 5, "M48 6Q54 10 48 14"); }],
  flounder: ["比目魚", (c) => { fill(c, "#8a6a3c", "M-84 0L-104 -22V22ZM-74 0Q-10 -72 72 0Q-10 72 -74 0Z"); fill(c, "#b58d55", "M-60 0Q-8 -48 66 0Q-8 48 -60 0Z"); [[-26, -10], [2, 14], [10, -16], [-10, 6]].forEach(([x, y]) => dot(c, "#8a6a3c", x, y, 6)); eye(c, 40, -10, 7); eye(c, 46, 8, 7); }],
  eel: ["鰻魚", (c) => { line(c, "#3f4a63", 24, "M-76 18Q-50 -34 -18 0T44 6Q60 4 66 -10"); line(c, "#d8d3b8", 7, "M-68 20Q-48 -20 -18 8T44 14"); eye(c, 66, -14, 6); }],
  bream: ["鯛魚", fish(62, 38, "#f07a72", "#ffd9d0", "#d95560", (c) => [[-10, -18], [12, -24], [4, -4], [-26, -6]].forEach(([x, y]) => dot(c, "#8fd0f0", x, y, 4)))],
  grouper: ["石斑", fish(72, 40, "#9a5f45", "#e9c7a4", "#7a4635", (c) => [[-34, -10], [-8, -26], [12, -8], [-14, 8], [26, -28], [-40, 8]].forEach(([x, y]) => dot(c, "#6b3b2d", x, y, 7)))],
  tuna: ["鮪魚", fish(84, 32, "#34548c", "#e3ebf4", "#e9bc4a")],
  sunfish: ["翻車魚", (c) => { fill(c, "#7d93ad", "M-30 -40L-14 -92L14 -44ZM-30 40L-14 92L14 44Z"); dot(c, "#a7bace", 0, 0, 58, 52); fill(c, "#8ba2bb", "M-48 -32Q-76 0 -48 32Q-38 0 -48 -32Z"); fill(c, "#dfe8f0", "M-20 40Q30 44 54 10Q30 24 -30 26Z"); eye(c, 34, -12, 9); }],
  moonfish: ["月光魚", (c) => { dot(c, "rgb(255 244 180 / .45)", 0, 0, 80, 70); fish(56, 42, "#ffe48a", "#fffbe0", "#f6bf4f")(c); fill(c, "#fff", "M-14 -26q2 10 12 12q-10 2 -12 12q-2 -10 -12 -12q10 -2 12 -12Z"); }],
  boot: ["舊靴子", (c) => { fill(c, "#8a5a3c", "M-34 -58H20V10Q58 12 62 44H-34Z"); fill(c, "#5b3a2a", "M-38 42H66V58H-38Z"); fill(c, "#a9744f", "M-40 -64H26V-44H-40Z"); line(c, "#ffe9c4", 5, "M2 -30H20M2 -12H20"); }],
  key: ["生鏽鑰匙", (c) => { line(c, "#a5623a", 15, "M-10 0H66M40 0V24M62 0V28"); line(c, "#c47a48", 15, "M-62 0a26 26 0 1 0 52 0a26 26 0 1 0 -52 0"); }],
  bottle: ["漂流瓶", (c) => { c.save(); c.rotate(-0.35); fill(c, "#7fd3c0", "M-62 -26H20Q34 -26 40 -12H64V12H40Q34 26 20 26H-62Q-72 0 -62 -26Z"); fill(c, "#fff4dc", "M-48 -14H12V14H-48Z"); line(c, "#c9a26a", 4, "M-38 -5H0M-38 5H-10"); fill(c, "#a8714b", "M62 -10H82V10H62Z"); c.restore(); }],
  shades: ["太陽眼鏡", (c) => { line(c, INK, 9, "M-70 -14H70M-70 -14L-80 6M70 -14L80 6"); fill(c, INK, "M-66 -18H-10V8Q-14 30 -38 30Q-62 30 -66 8ZM10 -18H66V8Q62 30 38 30Q14 30 10 8Z"); line(c, "#8fa6ff", 6, "M-52 8L-38 -8M24 8L38 -8"); }],
  teapot: ["小茶壺", (c) => { line(c, "#c4536a", 11, "M-40 -18Q-78 -20 -70 12Q-64 30 -38 26"); fill(c, "#c4536a", "M34 10Q56 -4 60 -36L78 -30Q76 16 40 34Z"); dot(c, "#e8788c", 0, 10, 48, 42); fill(c, "#c4536a", "M-32 -28Q0 -44 32 -28Z"); dot(c, "#ffc862", 0, -44, 8); }],
  umbrella: ["小雨傘", (c) => { line(c, "#8f5f40", 7, "M0 -44V46Q0 62 16 58"); fill(c, "#ff7d61", "M-70 4Q-62 -58 0 -60Q62 -58 70 4Q52 -10 36 4Q18 -10 0 4Q-18 -10 -36 4Q-52 -10 -70 4Z"); fill(c, "#ffe0b0", "M-36 4Q-30 -44 0 -60Q30 -44 36 4Q18 -10 0 4Q-18 -10 -36 4Z"); }],
  snowglobe: ["雪花球", (c) => { dot(c, "#cfe9fb", 0, -10, 50); fill(c, "#fff", "M-46 10Q0 -8 46 10Q34 40 0 40Q-34 40 -46 10Z"); fill(c, "#3fae84", "M0 -46L24 6H-24Z"); [[-28, -24], [28, -26], [-14, -40]].forEach(([x, y]) => dot(c, "#fff", x, y, 5)); fill(c, "#8f5f40", "M-44 34H44L52 60H-52Z"); }],
  spoon: ["長湯匙", (c) => { line(c, "#aeb6c8", 11, "M-72 30L30 -14"); c.save(); c.translate(50, -24); c.rotate(-0.4); dot(c, "#c9d0de", 0, 0, 30, 20); dot(c, "#99a3b8", 2, 2, 19, 11); c.restore(); }],
  disc: ["黑白棋子", (c) => { dot(c, INK, -24, 14, 42); dot(c, "#4a3f70", -24, 14, 28); dot(c, INK, 24, -14, 45); dot(c, "#fff", 24, -14, 40); dot(c, "#ded3f2", 24, -14, 26); }],
  bell: ["小鈴鐺", (c) => { dot(c, "#a87a35", 0, 44, 12); fill(c, "#ffc862", "M-52 34Q-36 22 -34 -14Q-30 -52 0 -54Q30 -52 34 -14Q36 22 52 34Z"); line(c, "#e2586a", 9, "M-16 -58Q0 -78 16 -58"); fill(c, "#fff0c0", "M-20 -14Q-18 -36 -4 -42Q-10 -16 -14 14Z"); }],
  duck: ["橡皮小鴨", (c) => { fill(c, "#ffd34f", "M-66 0Q-40 8 -24 0H40Q56 12 48 34Q36 54 -10 54Q-58 54 -66 0Z"); dot(c, "#ffd34f", 26, -22, 32); fill(c, "#ff8a4c", "M52 -26Q82 -26 80 -14Q66 -6 50 -10Z"); eye(c, 34, -30, 7); line(c, "#e8ac32", 6, "M-30 22Q-8 38 14 22"); }],
  glove: ["左手手套", (c) => { fill(c, "#5fb0d8", "M-30 34V-34Q-30 -48 -20 -48Q-10 -48 -10 -34V-52Q-10 -64 1 -64Q12 -64 12 -50V-36Q12 -50 22 -50Q32 -50 32 -36V-8Q50 -26 58 -14Q60 0 32 26V34Z"); fill(c, "#fff4dc", "M-36 30H38V56H-36Z"); }],
  skewer: ["烤魚串", (c) => { line(c, "#c99a5b", 8, "M-78 34L78 -34"); c.save(); c.rotate(-0.41); for (const x of [-38, 2, 42]) { dot(c, "#b9713a", x, 0, 21, 25); line(c, "#6b3b22", 5, `M${x - 10} -12L${x - 4} 12M${x + 4} -14L${x + 10} 10`); } c.restore(); }],
  cookie: ["章魚燒", (c) => { fill(c, "#e9c48f", "M-72 6H72L54 48H-54Z"); for (const x of [-38, 2, 40]) { dot(c, "#d08a3e", x, -6, 25); dot(c, "#6b3420", x, -16, 19, 11); } line(c, "#fff4d0", 5, "M-52 -20Q-40 -10 -28 -22M-12 -20Q0 -10 14 -22M28 -20Q40 -10 52 -22"); line(c, "#a8714b", 5, "M44 -14L66 -62"); }],
  omelet: ["月亮蛋餅", (c) => { fill(c, "#e0a02f", "M-74 -14Q0 -52 74 -14Q62 46 0 48Q-62 46 -74 -14Z"); fill(c, "#ffd95e", "M-68 -14Q0 -46 68 -14Q56 36 0 38Q-56 36 -68 -14Z"); line(c, "#4fae6a", 6, "M-36 -8L-26 -2M-6 10L4 4M28 -10L38 -4M-22 20L-14 14M20 22L28 16"); line(c, "#c9503a", 7, "M-50 2Q-34 18 -18 4T14 -6T48 8"); }],
  corn: ["烤玉米", (c) => { c.save(); c.rotate(-0.4); line(c, "#c99a5b", 9, "M-84 0H-50"); fill(c, "#e8a92e", "M-58 -24Q20 -36 72 0Q20 36 -58 24Z"); line(c, "#ffdf73", 7, "M-46 -13H34M-48 0H52M-46 13H34"); line(c, "#a8641f", 5, "M-28 -24V24M-6 -26V26M16 -24V24M38 -17V17"); c.restore(); }],
  mochi: ["麻糬", (c) => { fill(c, "#8fb67a", "M-78 28Q0 6 78 28Q0 60 -78 28Z"); for (const [x, y, color] of [[-34, 10, "#ffc4d2"], [34, 10, "#cfe8b4"], [0, -20, "#fffaf0"]] as const) { dot(c, "#b99f8c", x, y + 3, 33, 27); dot(c, color, x, y, 32, 26); dot(c, "#fff", x - 10, y - 10, 8, 5); } }],
  soup: ["海鮮湯", (c) => drawSoup(c, 0)],
  pineapple: ["鳳梨帽", (c) => { fill(c, "#4fae6a", "M0 -30L-34 -72L-10 -56L0 -88L10 -56L34 -72Z"); dot(c, "#ffc83d", 0, 10, 46, 44); line(c, "#d9962a", 5, "M-36 -14L26 44M-10 -32L42 22M36 -14L-26 44M10 -32L-42 22"); }],
  fisher: ["漁夫帽", (c) => { fill(c, "#7fa66a", "M-44 6Q-40 -50 0 -52Q40 -50 44 6Z"); fill(c, "#5f8650", "M-46 -8H46V8H-46Z"); fill(c, "#8fb67a", "M-48 4H48Q84 22 84 38Q0 18 -84 38Q-84 22 -48 4Z"); }],
  shellpin: ["貝殼髮夾", (c) => { fill(c, "#ff9fb0", "M0 44Q-70 20 -62 -20Q-50 -54 0 -56Q50 -54 62 -20Q70 20 0 44Z"); line(c, "#fff0f0", 6, "M0 36V-44M-6 34L-30 -40M6 34L30 -40M-12 32L-52 -18M12 32L52 -18"); line(c, "#ffc862", 9, "M-34 50H34"); }],
  sailor: ["水手帽", (c) => { dot(c, "#fff", 0, -16, 62, 34); fill(c, "#34548c", "M-52 -2H52V24H-52Z"); fill(c, "#fff", "M-52 6H52V12H-52Z"); line(c, "#34548c", 7, "M44 20Q62 34 56 52M38 22Q46 38 36 52"); dot(c, "#ffc862", 0, 10, 11); }],
  octopus: ["章魚帽", (c) => { line(c, "#e8788c", 17, "M-40 18Q-66 26 -62 48M-16 24Q-26 40 -18 54M16 24Q26 40 18 54M40 18Q66 26 62 48"); dot(c, "#f28ba0", 0, -14, 52, 46); eye(c, -18, -12, 9); eye(c, 18, -12, 9); line(c, "#b84a62", 5, "M-7 8Q0 14 7 8"); }],
  crab: ["螃蟹帽", (c) => { line(c, "#d9483b", 10, "M-46 14L-70 30M-40 26L-58 46M46 14L70 30M40 26L58 46M-44 -8L-60 -34M44 -8L60 -34"); fill(c, "#f0604f", "M-60 -30Q-84 -44 -72 -66L-62 -52L-50 -66Q-40 -44 -60 -30ZM60 -30Q84 -44 72 -66L62 -52L50 -66Q40 -44 60 -30Z"); dot(c, "#f0604f", 0, 10, 54, 34); line(c, "#f0604f", 7, "M-16 -20V-34M16 -20V-34"); eye(c, -16, -38, 9); eye(c, 16, -38, 9); line(c, "#8f2a22", 5, "M-12 18Q0 28 12 18"); }],
  clover: ["四葉草帽", (c) => { fill(c, "#f3e3b3", "M-44 8Q-40 -50 0 -52Q40 -50 44 8Z"); fill(c, "#e3cc8c", "M-48 4H48Q84 20 84 36Q0 18 -84 36Q-84 20 -48 4Z"); for (const [x, y] of [[-11, -29], [11, -29], [-11, -9], [11, -9]]) dot(c, "#3fae5a", x, y, 12); line(c, "#2f8a45", 5, "M0 -18Q4 0 14 8"); }],
  ring_shell: ["貝殼收納戒", (c) => { line(c, "#d9a441", 13, "M-40 18a40 40 0 1 0 80 0a40 40 0 1 0 -80 0"); line(c, "#ffe39a", 4, "M-34 4Q-22 -18 0 -20"); fill(c, "#ff9fb0", "M0 -16Q-34 -30 -28 -52Q-18 -68 0 -68Q18 -68 28 -52Q34 -30 0 -16Z"); line(c, "#fff0f0", 4, "M0 -22V-60M-5 -24L-16 -54M5 -24L16 -54"); }],
  ring_pearl: ["珍珠收納戒", (c) => { line(c, "#d9a441", 13, "M-40 18a40 40 0 1 0 80 0a40 40 0 1 0 -80 0"); line(c, "#ffe39a", 4, "M-34 4Q-22 -18 0 -20"); dot(c, "#e6e0f2", 0, -42, 26); dot(c, "#fffdf8", -3, -45, 21); dot(c, "#fff", -10, -52, 6); }],
  ring_coral: ["珊瑚收納戒", (c) => { line(c, "#d9a441", 13, "M-40 18a40 40 0 1 0 80 0a40 40 0 1 0 -80 0"); line(c, "#ffe39a", 4, "M-34 4Q-22 -18 0 -20"); line(c, "#f0604f", 10, "M0 -18V-66M0 -34L-22 -56M0 -42L22 -64M-13 -47V-68"); dot(c, "#ffb3a6", 0, -68, 5); }],
  print: ["魚拓", (c) => { fill(c, "#fff8e6", "M-66 -48H66V48H-66Z"); fill(c, "#c9a26a", "M-72 -56H72V-44H-72ZM-72 44H72V56H-72Z"); c.save(); c.scale(0.62, 0.62); fish(70, 32, "#3f3a52", "#6d6780", "#3f3a52")(c); c.restore(); fill(c, "#e2586a", "M44 22H58V36H44Z"); }],
};
export const nameOf = (item: string) => THINGS[item]?.[0];
/** Something the page does not know yet comes up as a parcel. */
const PARCEL: Paint = (c) => { fill(c, "#d9a066", "M-48 -34H48V44H-48Z"); fill(c, "#ff7d61", "M-8 -34H8V44H-8ZM-48 -6H48V8H-48Z"); };
/** How many times its drawing something is shown, by its length: the largest are larger than whoever holds them. */
export const sizeOf = (cm?: number) => cm === undefined ? 1 : cm < 25 ? 0.8 : cm < 60 ? 1.1 : cm < 120 ? 1.5 : 2.4;
/** From the middle of a drawing to its lower edge. */
export const depthOf = (item: string) => item === "sunfish" ? 92 : 56;
export const drawThing = (c: CanvasRenderingContext2D, item: string) => (THINGS[item]?.[1] ?? PARCEL)(c);
export const DRAWN = Object.keys(THINGS);
