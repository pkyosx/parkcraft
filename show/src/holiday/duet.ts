import type {Posture} from "../world/sprites";

/** What two residents do together, from the server: `from` started it. */
export type Moment = {id: string; do: string; result: "offer" | "done" | "accept" | "return" | "dodge" | "passed"; from: string; to: string; cell: string; t: string; seconds: number; text: string};
/** Lengths are in the units a resident is drawn in: 335 high, facing right unless `left`. */
export type Act = {posture: Posture; frame: number; left: boolean; turn: number; up: number; squash: number};
type At = {x: number; y: number};
/** Measures of one resident who faces right, with the feet at the origin: how high the head and the chin are, how wide the body, and where the hand in front is. */
export type Build = {top: number; neck: number; width: number; high: At; hold: At; reach: At};
export const SCREEN_HEAD: Build = {top: 262, neck: 148, width: 116, high: {x: 92, y: -216}, hold: {x: 74, y: -78}, reach: {x: 84, y: -130}};
type Prop = (c: CanvasRenderingContext2D) => void;
/** `apart` is how far their feet are from each other, `shift` moves the pair. */
export type Duet = {apart: number; shift: number; from: Act; to: Act; behind?: Prop; front?: Prop};

const clamp = (x: number) => Math.min(1, Math.max(0, x));
const ease = (x: number) => { const p = clamp(x); return p * p * (3 - 2 * p); };
const span = (at: number, start: number, end: number) => ease((at - start) / (end - start));
const plain = (left: boolean): Act => ({posture: "stand", frame: 0, left, turn: 0, up: 0, squash: 0});

function heart(c: CanvasRenderingContext2D, x: number, y: number, r: number, color: string) {
  c.fillStyle = color;
  c.beginPath(); c.moveTo(x, y + r * 0.9);
  c.bezierCurveTo(x - r * 1.7, y - r * 0.2, x - r * 0.8, y - r * 1.4, x, y - r * 0.45);
  c.bezierCurveTo(x + r * 0.8, y - r * 1.4, x + r * 1.7, y - r * 0.2, x, y + r * 0.9);
  c.fill();
}
function burst(c: CanvasRenderingContext2D, x: number, y: number, p: number) {
  if (p <= 0 || p >= 1) return;
  c.strokeStyle = "#ffc862"; c.lineWidth = 9 * (1 - p); c.lineCap = "round"; c.beginPath();
  for (let n = 0; n < 9; n++) { const a = n / 9 * Math.PI * 2; c.moveTo(x + Math.cos(a) * (24 + 50 * p), y + Math.sin(a) * (24 + 50 * p)); c.lineTo(x + Math.cos(a) * (34 + 78 * p), y + Math.sin(a) * (34 + 78 * p)); }
  c.stroke();
}
function rising(c: CanvasRenderingContext2D, at: number, many: number, wide: number, top: number, draw: (x: number, y: number, n: number) => void) {
  const before = c.globalAlpha;
  for (let n = 0; n < many; n++) {
    const p = (at * 0.55 + n / many) % 1;
    c.globalAlpha = before * Math.sin(p * Math.PI);
    draw(Math.sin(n * 4.1 + p * 3) * wide, top - p * 110, n);
  }
  c.globalAlpha = before;
}
export function ball(c: CanvasRenderingContext2D, x: number, y: number, snow: boolean, turn = 0) {
  const r = 24;
  c.save(); c.translate(x, y); c.rotate(turn);
  c.fillStyle = snow ? "#ffffff" : "#fff4dc"; c.beginPath(); c.arc(0, 0, r, 0, 7); c.fill();
  if (!snow) for (const [n, color] of [[0, "#ff7d61"], [2, "#6fd9c8"], [4, "#ffc862"]] as const) { c.fillStyle = color; c.beginPath(); c.moveTo(0, 0); c.arc(0, 0, r, n * Math.PI / 3, (n + 1) * Math.PI / 3); c.fill(); }
  c.strokeStyle = snow ? "#bcd3ea" : "#4b2f6e"; c.lineWidth = 3; c.beginPath(); c.arc(0, 0, r, 0, 7); c.stroke();
  c.restore();
}
const BUCKET = [["#7fa66a", "M-44 6Q-40 -50 0 -52Q40 -50 44 6Z"], ["#5f8650", "M-46 -8H46V8H-46Z"], ["#8fb67a", "M-48 4H48Q84 22 84 38Q0 18 -84 38Q-84 22 -48 4Z"]] as const;
/** Lies on a head whose feet are at the origin. The straw hat belongs to the staff, so this is the shop's bucket hat (fisher in world/things.ts). */
export function hat(c: CanvasRenderingContext2D, x: number, y: number, turn = 0) {
  c.save(); c.translate(x, y - 14); c.rotate(turn); c.scale(1.15, 1.15);
  for (const [color, path] of BUCKET) { c.fillStyle = color; c.fill(new Path2D(path)); }
  c.restore();
}
export function blanket(c: CanvasRenderingContext2D, x: number, y: number) {
  c.save(); c.translate(x, y);
  c.fillStyle = "#7d5fd6"; c.beginPath(); c.moveTo(-74, -112); c.quadraticCurveTo(0, -138, 74, -112); c.quadraticCurveTo(108, -40, 100, 4); c.quadraticCurveTo(0, 22, -100, 4); c.quadraticCurveTo(-108, -40, -74, -112); c.fill();
  c.strokeStyle = "#ffc862"; c.lineWidth = 9; for (const y0 of [-84, -44]) { c.beginPath(); c.moveTo(-88 - y0 * -0.1, y0); c.quadraticCurveTo(0, y0 - 14, 88 + y0 * -0.1, y0); c.stroke(); }
  c.restore();
}
const laugh = (at: number) => 0.07 * Math.sin(at * 16);

/** What both look like `at` seconds after the start. The pair stands around x = 0, `from` on the left. */
export function duet({do: does, result}: Pick<Moment, "do" | "result">, at: number, snow: boolean, a: Build = SCREEN_HEAD, b: Build = SCREEN_HEAD): Duet {
  const wide = (a.width + b.width) / 2 - SCREEN_HEAD.width;
  const palms = (which: "high" | "hold" | "reach") => ({apart: a[which].x + b[which].x, y: (a[which].y + b[which].y) / 2});
  const from = plain(false);
  const to = plain(true);
  const out: Duet = {apart: 190, shift: 0, from, to};
  const beat = Math.floor(at * 5) % 2;
  const half = () => out.apart / 2;
  const fun = result === "dodge" ? {turn: laugh(at)} : null;
  switch (does) {
    case "wave": case "congrats": {
      const answering = result === "return";
      const [one, other] = answering ? [to, from] : [from, to];
      Object.assign(one, {posture: does === "congrats" ? answering ? "stand" : "clap" : "hi", frame: beat});
      if (does === "congrats" && answering) one.turn = -0.35 * Math.sin(Math.PI * span(at, 0.2, 1.6));
      if (answering) Object.assign(other, {posture: "hi", frame: 1 - beat});
      out.apart = 230;
      if (does === "congrats") out.front = (c) => rising(c, at, 6, 120, -250, (x, y, n) => { c.fillStyle = ["#ffc862", "#6fd9c8", "#ff7d61"][n % 3]; c.save(); c.translate(x, y); c.rotate(at * 3 + n); c.fillRect(-9, -5, 18, 10); c.restore(); });
      break;
    }
    case "pat": {
      const [one, other] = result === "return" ? [to, from] : [from, to];
      out.apart = 124;
      Object.assign(one, {posture: "reach", frame: beat});
      other.squash = 0.05 * beat;
      break;
    }
    case "blanket": {
      out.apart = 150;
      from.posture = "open";
      to.posture = "sleep";
      const down = span(at, 0.6, 2);
      out.front = (c) => blanket(c, half() - 60 * (1 - down), -70 * (1 - down));
      break;
    }
    case "highfive": {
      const palm = palms("high");
      out.apart = palm.apart + 12;
      from.posture = "high";
      if (result === "accept" || result === "return") {
        const hit = 0.8;
        const jump = result === "return" ? 60 * Math.sin(Math.PI * clamp((at - 0.35) / 0.9)) : 0;
        Object.assign(to, {posture: "high", up: jump});
        from.up = jump;
        const lean = 0.1 * Math.sin(Math.PI * clamp((at - 0.4) / 0.8));
        from.turn = lean; to.turn = -lean;
        out.front = (c) => burst(c, 0, palm.y - jump, (at - hit) / 0.6);
      } else if (result === "dodge") {
        from.turn = 0.42 * Math.sin(Math.PI * span(at, 0.3, 1.8));
        Object.assign(to, {posture: "scratch", ...fun});
      } else if (result === "passed") Object.assign(from, {posture: "cheer", turn: 0.12 * Math.sin(at * 2)});
      break;
    }
    case "hug": {
      from.posture = "open";
      if (result === "accept" || result === "return") {
        out.apart = 190 + wide - 98 * span(at, 0, 0.7);
        const rock = (result === "return" ? 0.13 : 0.05) * Math.sin(at * 4);
        Object.assign(to, {posture: "open", turn: rock}); from.turn = rock;
        out.front = (c) => rising(c, at, result === "return" ? 7 : 4, 70, -290, (x, y, n) => heart(c, x, y, 13 + n % 3 * 4, n % 2 ? "#ff8fa0" : "#ff5b6b"));
      } else if (result === "dodge") {
        const away = span(at, 0.2, 0.9);
        out.apart = 150 + 120 * away; out.shift = 60 * away;
        from.turn = 0.3 * Math.sin(Math.PI * span(at, 0.6, 2.4));
        Object.assign(to, {turn: 0.25 * Math.sin(Math.PI * away), up: 30 * Math.sin(Math.PI * away)});
      } else if (result === "passed") Object.assign(from, {posture: "self", turn: 0.06 * Math.sin(at * 3)});
      break;
    }
    case "hands": {
      out.apart = palms("hold").apart;
      from.posture = "hold";
      if (result === "accept" || result === "return") {
        Object.assign(to, {posture: "hold"});
        out.shift = result === "return" ? 8 * Math.sin(at * 6) : 0;
        out.front = (c) => rising(c, at, 3, 34, -170, (x, y) => heart(c, x, y, 12, "#ff8fa0"));
      } else if (result === "dodge") {
        to.posture = at > 1.4 ? "reach" : "stand";
        out.front = (c) => { if (at > 1.4) { c.fillStyle = "#ffd9e4"; c.strokeStyle = "#d99bd0"; c.lineWidth = 4; c.beginPath(); c.arc(0, -118, 20, Math.PI, 0); c.lineTo(5, -98); c.lineTo(-5, -98); c.closePath(); c.fill(); c.stroke(); } };
      }
      break;
    }
    case "dance": {
      if (result === "offer") { from.turn = 0.4 * Math.sin(Math.PI * span(at, 0.2, 2)); from.posture = "reach"; break; }
      if (result === "dodge") { Object.assign(to, {posture: "ground", left: false}); out.front = (c) => { const x = half() + 100 + 14 * Math.sin(at * 3); c.fillStyle = "#ff7d61"; c.beginPath(); c.ellipse(x, -12, 20, 13, 0, 0, 7); c.fill(); for (const s of [-1, 1]) { c.beginPath(); c.arc(x + s * 24, -24, 8, 0, 7); c.fill(); } }; break; }
      if (result === "passed") { Object.assign(from, {posture: "cheer", left: Math.floor(at * 2.4) % 2 === 0}); break; }
      const fast = result === "return" ? 3.4 : 2.2;
      const angle = at * fast;
      out.apart = 150 * Math.cos(angle);
      const swapped = Math.cos(angle) < 0;
      const hop = 16 * Math.abs(Math.sin(at * fast * 2));
      Object.assign(from, {posture: "open", left: swapped, up: hop, turn: 0.08 * Math.sin(at * fast * 2)});
      Object.assign(to, {posture: "open", left: !swapped, up: hop, turn: -0.08 * Math.sin(at * fast * 2)});
      out.front = (c) => rising(c, at, 5, 150, -280, (x, y, n) => { c.fillStyle = ["#ffc862", "#6fd9c8", "#b9a7e8"][n % 3]; c.beginPath(); c.ellipse(x, y, 11, 8, -0.4, 0, 7); c.fill(); c.fillRect(x + 7, y - 38, 5, 38); });
      break;
    }
    case "backs": {
      if (result === "offer" || result === "passed") { from.posture = "ground"; break; }
      if (result === "dodge") { Object.assign(from, {posture: "ground", left: true, turn: 1.1 * span(at, 1, 1.8)}); to.left = false; out.apart = 130 + 70 * span(at, 0.6, 1.4); break; }
      out.apart = 112;
      Object.assign(from, {posture: "ground", left: true}); Object.assign(to, {posture: "ground", left: false});
      const breath = 0.02 * Math.sin(at * 1.6);
      from.turn = breath; to.turn = breath;
      break;
    }
    case "share": {
      const hand = palms("reach");
      out.apart = hand.apart; from.posture = "reach";
      const box = (c: CanvasRenderingContext2D, x: number, y: number) => { c.fillStyle = "#fff1b8"; for (const [dx, dy] of [[-15, -22], [0, -32], [15, -22]]) { c.beginPath(); c.arc(x + dx, y + dy, 14, 0, 7); c.fill(); } c.fillStyle = "#fffaf0"; c.beginPath(); c.moveTo(x - 27, y - 18); c.lineTo(x + 27, y - 18); c.lineTo(x + 19, y + 30); c.lineTo(x - 19, y + 30); c.fill(); c.fillStyle = "#e2586a"; c.fillRect(x - 12, y - 18, 8, 48); c.fillRect(x + 5, y - 18, 8, 48); };
      if (result === "accept") to.posture = "reach";
      if (result === "return") to.posture = "high";
      if (result === "dodge") Object.assign(to, {posture: "hi", frame: beat});
      const p = clamp((at - 1) / 1.1);
      out.front = (c) => { box(c, 0, hand.y + 14); if (result === "return" && p > 0 && p < 1) { c.fillStyle = "#fff1b8"; c.beginPath(); c.arc(-half() * p, -140 - 190 * Math.sin(Math.PI * p) - 60 * p, 13, 0, 7); c.fill(); } };
      break;
    }
    case "ball": {
      out.apart = 380;
      const fly = clamp((at - 0.5) / 0.8);
      const arc = (p: number, back = false): [number, number] => [(back ? 1 : -1) * (half() - 70) * (1 - 2 * p), -190 - 120 * Math.sin(Math.PI * p)];
      from.posture = at < 0.7 ? "high" : "stand";
      if (result === "return") {
        const back = clamp((at - 1.7) / 0.8);
        to.posture = at > 1.2 && at < 2 ? "high" : "stand";
        from.squash = back >= 1 ? 0.1 * Math.exp(-4 * (at - 2.5)) : 0;
        out.front = (c) => { const [x, y] = back > 0 ? arc(back, true) : arc(fly); if (back < 1) ball(c, x, y, snow, at * 6); else burst(c, -half() + 40, -200, (at - 2.5) / 0.5); };
      } else {
        const hit = fly >= 1;
        if (result === "accept" && hit) Object.assign(to, {posture: "laugh", frame: beat, turn: laugh(at)});
        if (result === "dodge") { const leap = span(at, 0.7, 1.3); Object.assign(to, {up: 50 * Math.sin(Math.PI * leap), turn: 0.3 * Math.sin(Math.PI * leap)}); out.apart = 380; }
        out.front = (c) => {
          if (result === "dodge") { const p = clamp((at - 0.5) / 1.6); if (p < 1) ball(c, -half() + 70 + (out.apart + 260) * p, -190 - 130 * Math.sin(Math.PI * p), snow, at * 6); return; }
          if (!hit) { const [x, y] = arc(fly); ball(c, x, y, snow, at * 6); return; }
          if (result === "accept" && at < 1.9) { if (snow) burst(c, half() - 30, -240, (at - 1.3) / 0.6); else ball(c, half() - 60 - 70 * (at - 1.3), -230 + 330 * (at - 1.3) ** 2, snow, at * 6); return; }
          if (result !== "accept") ball(c, half() - 74, -24, snow);
        };
      }
      break;
    }
    case "tickle": {
      out.apart = 128 + wide;
      Object.assign(from, {posture: "tickle", frame: beat});
      if (result === "accept") Object.assign(to, {posture: "laugh", frame: beat, turn: laugh(at), squash: 0.14});
      else if (result === "return") { Object.assign(to, {posture: "tickle", frame: 1 - beat, turn: laugh(at)}); from.turn = laugh(at + 0.1); }
      else if (result === "dodge") { out.apart = 190 + 30 * Math.sin(at * 7); to.turn = 0.28 * Math.sin(at * 9); }
      else if (result === "passed") from.posture = "scratch";
      break;
    }
    case "hat": {
      out.apart = 150;
      if (result === "offer") {
        const on = span(at, 0.5, 1.5);
        from.posture = "high";
        out.front = (c) => { if (on < 1) hat(c, -half() + 80 + (out.apart - 80) * on, -a.top + (a.top - b.top) * on - 60 * Math.sin(Math.PI * on) + 14 * (1 - on)); else hat(c, half(), -b.top); };
      } else if (result === "return") {
        const on = span(at, 0.4, 1.4);
        to.posture = "high";
        out.front = (c) => hat(c, half() - out.apart * on, -b.top + (b.top - a.top) * on - 60 * Math.sin(Math.PI * on));
      } else if (result === "dodge") {
        const drop = clamp((at - 0.4) / 1.4);
        to.turn = -0.35 * Math.sin(Math.PI * span(at, 0.1, 1));
        out.front = (c) => hat(c, half() - 60 * drop, -b.top + (b.top - 10) * drop ** 2, -5 * drop);
      } else out.front = (c) => hat(c, half(), -b.top + (result === "accept" ? 4 * Math.sin(at * 8) : 0));
    }
  }
  if (result === "passed" && does !== "hat" && does !== "ball" && does !== "tickle") Object.assign(to, {posture: "stand", left: false});
  return out;
}

/** Whether the hat is drawn by the moment itself. */
export const drawsHat = ({do: does}: Pick<Moment, "do">) => does === "hat";
export const drawsBlanket = ({do: does}: Pick<Moment, "do">) => does === "blanket";

const GOES = 0.55;
/** How much two are together: they walk up to each other, and back to their places afterwards. */
export function together(at: number, seconds: number) {
  if (at <= -GOES || at >= seconds + GOES) return 0;
  return Math.min(ease((at + GOES) / GOES), ease((seconds + GOES - at) / GOES));
}
