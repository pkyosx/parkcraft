import React from "react";
import {fullLook} from "../face";
import {Person as Figure} from "../kit/person";
import {AiWalker} from "../kit/walker";
import {Octopus} from "../kit/characters";
import {Sea} from "../kit/islands";
import {C} from "../kit/tokens";
import {T} from "../kit/util";
import {MAIN} from "../main-colors";
import type {Gathering, Guest, Sky} from "./feed";

const W = 1600;
const H = 900;
export const LIGHTS: Record<string, string> = {紅色: "#ff5b6b", 橘色: "#ff9a4d", 黃色: "#ffd95e", 綠色: "#7fe0a0", 藍色: "#7aa7e8", 紫色: "#b08cf0"};
const shade = (guest: Guest) => MAIN[guest.color % MAIN.length];
const short = (name: string) => ([...name].length > 9 ? [...name].slice(0, 8).join("") + "…" : name);

function Person({guest, x, y, scale, time, flip, pose, behind}: {guest: Guest; x: number; y: number; scale: number; time: number; /** Somebody is in front, so the name goes over the head. */ behind?: boolean; /** away: seen from behind */ flip?: boolean; pose: "sit" | "stand" | "away"}) {
  const own = time ? time + guest.color * 1.7 : 0;
  return (
    <g>
      {guest.look ? <Figure look={fullLook(guest.look)} x={x} y={y} scale={scale} time={own} pose={pose === "away" ? "awaysit" : pose} flip={flip} />
        : <AiWalker x={x} y={y} scale={scale} time={own} pose={pose === "away" ? "sit" : pose} flip={flip} bodyColor={shade(guest)} {...(pose === "away" && {label: "", screenColor: "#cdc3e8", eyeColor: "#cdc3e8", shellColor: "#b9add9"})} />}
      <T x={x} y={behind ? y - 290 * scale : y + 34} size={26} fill={C.cream} stroke={C.night} sw={7}>{short(guest.name)}</T>
    </g>
  );
}

/** Spreads guests over places from the middle outwards. */
const spread = (count: number, wide: number) => Array.from({length: count}, (_, n) => (n - (count - 1) / 2) * Math.min(wide / Math.max(1, count), 170));

const Stars = ({many = 40, low = 380}: {many?: number; low?: number}) => <g fill="#fff">{Array.from({length: many}, (_, n) => <circle key={n} cx={(n * 397) % W} cy={(n * 211) % low} r={1.6 + (n % 3)} opacity={0.35 + (n % 5) * 0.12} />)}</g>;

/** The origin is the middle of the ground under the fire. */
export function Campfire({time}: {time: number}) {
  const wave = (speed: number, by: number) => (time ? Math.sin(time * speed) * by : 0);
  const flame = (size: number, fill: string, lean: number) => <path d={`M${-62 * size} -20Q${-80 * size} ${-110 * size} ${-14 * size + lean} ${-150 * size}Q${-8 * size} ${-190 * size} ${lean * 1.6} ${-250 * size}Q${34 * size + lean} ${-180 * size} ${52 * size} ${-130 * size}Q${84 * size} ${-70 * size} ${58 * size} -20Z`} fill={fill} />;
  return (
    <g>
      <ellipse cy={-60} rx={430 + wave(5, 8)} ry={210} fill="#ffb35c" opacity={0.16} /><ellipse cy={-60} rx={240 + wave(7, 8)} ry={130} fill="#ffc862" opacity={0.2} />
      {Array.from({length: 11}, (_, n) => { const a = (n / 11) * Math.PI * 2; return <ellipse key={n} cx={Math.cos(a) * 118} cy={Math.sin(a) * 30} rx={25} ry={16} fill={n % 2 ? "#6b5f8e" : "#7f739f"} />; })}
      <g stroke="#7a4e34" strokeWidth={26} strokeLinecap="round"><path d="M-74 0L58 -44" /><path d="M74 0L-58 -44" stroke="#8f5f40" /></g>
      {flame(1, "#ff7d3d", wave(6, 9))}{flame(0.7, "#ffb347", wave(8, 7))}{flame(0.4, "#fff1b8", wave(10, 4))}
      {time > 0 && Array.from({length: 7}, (_, n) => { const p = (time * 0.35 + n / 7) % 1; return <circle key={n} cx={Math.sin(n * 9 + p * 5) * 60} cy={-200 - p * 230} r={4} fill="#ffd27a" opacity={1 - p} />; })}
    </g>
  );
}

const BEACH: Record<Sky, {sky: string; sea: string; wave: string; wet: string; sand: string}> = {
  day: {sky: "#8fd3f0", sea: "#3fa9c9", wave: "#ffffff", wet: "#e5c288", sand: "#ffe0a3"},
  dusk: {sky: "#e88a7d", sea: "#7a4a8c", wave: "#ffd2a8", wet: "#a8697a", sand: "#cf9a8c"},
  night: {sky: "#17143a", sea: "#24407a", wave: "#8fa9e0", wet: "#544a7a", sand: "#80749f"},
};

function StoryScene({guests, time, sky}: {guests: Guest[]; time: number; sky: Sky}) {
  const beach = BEACH[sky];
  const half = Math.ceil(guests.length / 2);
  const seats = guests.map((guest, n) => {
    const left = n < half;
    const row = left ? n : n - half;
    return {guest, left, x: 800 + (left ? -1 : 1) * (290 + (row % 3) * 180 + (row > 2 ? 70 : 0)), y: 690 + (row % 3) * 14 + (row > 2 ? 135 : 0)};
  }).sort((a, b) => a.y - b.y);
  return (
    <>
      <rect width={W} height={H} fill={beach.sky} />{sky === "night" && <Stars />}<circle cx={1290} cy={sky === "dusk" ? 330 : 140} r={sky === "dusk" ? 74 : 52} fill={sky === "night" ? C.cream : "#fff1b8"} />
      <rect y={380} width={W} height={170} fill={beach.sea} />{[410, 450, 495].map((y, n) => <path key={y} d={`M${-60 + n * 30} ${y}q40 -14 80 0t80 0` + "t80 0".repeat(20)} fill="none" stroke={beach.wave} strokeWidth={4} opacity={0.3} />)}
      <path d={`M0 548Q400 512 800 530T${W} 540V${H}H0Z`} fill={beach.wet} /><path d={`M0 566Q400 530 800 548T${W} 558V${H}H0Z`} fill={beach.sand} />
      <g transform="translate(800 720)"><Campfire time={time} /></g>
      <Octopus x={958} y={690} size={92} time={time} />
      {seats.map(({guest, left, x, y}) => <Person key={guest.id} guest={guest} x={x} y={y} scale={0.72} time={time} flip={!left} pose="sit" behind={half > 3 && y < 800} />)}
    </>
  );
}

/** Every piece has a place of its own, so that all of them fit at once. Head: r 74 at (0, -330). Belly: r 104 at (0, -190). */
export const PIECES: Record<string, React.ReactNode> = {
  海草頭髮: <g stroke="#3fae8c" strokeWidth={13} strokeLinecap="round" fill="none"><path d="M-66 -372Q-104 -340 -92 -286" /><path d="M-54 -386Q-88 -372 -110 -330" /><path d="M66 -372Q104 -340 92 -286" /><path d="M54 -386Q88 -372 110 -330" /></g>,
  草帽: <g><path d="M-54 -388Q-54 -462 0 -462Q54 -462 54 -388Z" fill="#f3d08a" /><path d="M-54 -406H54V-388H-54Z" fill={C.coral} /><rect x={-104} y={-396} width={208} height={18} rx={9} fill="#e2b878" /></g>,
  貝殼眼睛: <g>{[-28, 28].map((x) => <g key={x} transform={`translate(${x} -340)`}><path d="M-15 9A15 17 0 1 1 15 9Z" fill="#fff8ea" stroke="#b77f9b" strokeWidth={3} /><path d="M0 9V-10M-7 9L-9 -6M7 9L9 -6" stroke="#d99bd0" strokeWidth={3} /></g>)}</g>,
  墨鏡: <g><path d="M-92 -372H92" stroke={C.ink} strokeWidth={0} /><g transform="translate(0 -374)"><rect x={-52} y={-12} width={44} height={27} rx={11} fill={C.ink} /><rect x={8} y={-12} width={44} height={27} rx={11} fill={C.ink} /><path d="M-10 -2H10" stroke={C.ink} strokeWidth={6} /><path d="M-42 -4l10 -4M18 -4l10 -4" stroke="#fff" strokeWidth={4} strokeLinecap="round" opacity={0.7} /></g></g>,
  胡蘿蔔鼻子: <g><path d="M-6 -326L74 -308L-6 -298Q-18 -312 -6 -326Z" fill="#ff9a4d" /><path d="M16 -318v10M36 -314v8" stroke="#e2763a" strokeWidth={4} /></g>,
  條紋圍巾: <g><path d="M-74 -278Q0 -240 74 -278L68 -250Q0 -214 -68 -250Z" fill="#7d5fd6" /><path d="M44 -248L74 -160L42 -152L18 -238Z" fill="#7d5fd6" /><path d="M-44 -262l6 26M-8 -254v26M28 -258l-4 26M34 -214l28 -9M42 -186l28 -9" stroke={C.gold} strokeWidth={9} /></g>,
  海星領結: <g transform="translate(0 -236)"><path d="M0 -26L8 -8L27 -7L12 6L17 25L0 14L-17 25L-12 6L-27 -7L-8 -8Z" fill={C.coral} stroke="#d8553c" strokeWidth={4} strokeLinejoin="round" /></g>,
  椰子殼鈕釦: <g fill="#8a5a3c">{[-190, -150].map((y) => <g key={y}><circle cx={0} cy={y} r={14} /><circle cx={-4} cy={y - 3} r={3} fill="#5d3b2a" /><circle cx={5} cy={y - 3} r={3} fill="#5d3b2a" /><circle cx={0} cy={y + 5} r={3} fill="#5d3b2a" /></g>)}</g>,
  珊瑚手臂: <g stroke="#ff8fa0" strokeWidth={15} strokeLinecap="round" fill="none"><path d="M-98 -212L-176 -266M-146 -245L-182 -224M-160 -255L-158 -296" /><path d="M98 -212L176 -266M146 -245L182 -224M160 -255L158 -296" /></g>,
  小紙傘: <g transform="translate(178 -262) rotate(12)"><path d="M0 40V-70" stroke="#e2b878" strokeWidth={7} strokeLinecap="round" /><path d="M-72 -56Q0 -142 72 -56Z" fill={C.mint} /><path d="M-24 -56Q0 -142 24 -56Z" fill={C.cream} /></g>,
  加油小旗: <g transform="translate(-178 -262) rotate(-12)"><path d="M0 40V-96" stroke="#e2b878" strokeWidth={7} strokeLinecap="round" /><path d="M-3 -96H-92L-74 -70L-92 -44H-3Z" fill={C.gold} /><circle cx={-42} cy={-70} r={11} fill={C.coral} /></g>,
  花圈: <g>{Array.from({length: 13}, (_, n) => { const a = Math.PI * (0.06 + (0.88 * n) / 12); return <circle key={n} cx={Math.cos(a) * 126} cy={-104 + Math.sin(a) * 34} r={14} fill={["#ff8fa0", "#ffd95e", "#fff8ea"][n % 3]} />; })}</g>,
};
const GROWTH = {small: 0.66, middle: 0.95, big: 1.25};

/** The origin is the middle of the ground under it. */
export function Snowman({pieces, size, snow}: {pieces: string[]; size: "small" | "middle" | "big"; snow: boolean}) {
  const [ball, edge, spot] = snow ? ["#ffffff", "#bcd3ea", "#dbe8f5"] : ["#ffe8ba", "#e2b878", "#e8c284"];
  return (
    <g transform={`scale(${GROWTH[size]})`}>
      <ellipse cy={2} rx={190} ry={26} fill={snow ? "#6f8fb5" : "#a8704a"} opacity={0.3} />
      {pieces.includes("海草頭髮") && PIECES.海草頭髮}
      <g fill={ball} stroke={edge} strokeWidth={6}><path d="M-150 0Q-160 -120 0 -124Q160 -120 150 0Z" /><circle cy={-190} r={104} /><circle cy={-330} r={74} /></g>
      <g fill={spot}>{[[-70, -40], [60, -60], [-40, -230], [66, -190], [-50, -160], [90, -26], [-24, -384]].map(([x, y]) => <circle key={x} cx={x} cy={y} r={5} />)}</g>
      <path d="M-20 -288Q0 -274 22 -290" fill="none" stroke="#a8704a" strokeWidth={6} strokeLinecap="round" />
      {Object.keys(PIECES).filter((thing) => thing !== "海草頭髮" && pieces.includes(thing)).map((thing) => <g key={thing}>{PIECES[thing]}</g>)}
    </g>
  );
}

function SnowmanScene({guests, pieces, size, time, snow}: {snow: boolean; guests: Guest[]; pieces: string[]; size: "small" | "middle" | "big"; time: number}) {
  const half = Math.ceil(guests.length / 2);
  return (
    <>
      <Sea mode="day" css={time > 0} w={W} h={H} horizon={330} idPrefix="snowsea" />
      <path d={`M0 500Q400 452 800 470T${W} 480V${H}H0Z`} fill={snow ? "#d3e2f1" : "#fff4dc"} /><path d={`M0 516Q400 468 800 486T${W} 496V${H}H0Z`} fill={snow ? "#f4f9ff" : "#ffe0a6"} />
      {snow && [[150, 620, 1.1], [330, 566, 0.8], [1290, 570, 0.85], [1470, 630, 1.15]].map(([x, y, s]) => <g key={x} transform={`translate(${x} ${y}) scale(${s})`}><rect x={-12} y={-30} width={24} height={34} fill="#7a4e34" />{[0, 1, 2].map((n) => <g key={n}><path d={`M${-92 + n * 20} ${-24 - n * 58}L0 ${-150 - n * 50}L${92 - n * 20} ${-24 - n * 58}Z`} fill="#3f8f7c" /><path d={`M${-40 + n * 9} ${-96 - n * 54}L0 ${-150 - n * 50}L${40 - n * 9} ${-96 - n * 54}Q0 ${-112 - n * 54} ${-40 + n * 9} ${-96 - n * 54}Z`} fill="#fff" /></g>)}</g>)}
      {!snow && [[210, 560, "#7aa7e8"], [300, 580, C.coral], [1330, 566, C.mint]].map(([x, y, fill]) => <g key={x} transform={`translate(${x} ${y})`}><path d="M-20 -72v-20h40v20" fill="none" stroke="#6a4c3a" strokeWidth={8} /><rect x={-46} y={-72} width={92} height={72} rx={12} fill={String(fill)} /><path d="M-22 -72V0M22 -72V0" stroke="#17143a" strokeWidth={6} opacity={0.25} /></g>)}
      <g transform="translate(800 770)"><Snowman pieces={pieces} size={size} snow={snow} /></g>
      {guests.map((guest, n) => { const left = n < half; const row = left ? n : n - half; return {guest, left, x: 800 + (left ? -1 : 1) * (330 + (row % 3) * 165 + (row > 2 ? 60 : 0)), y: 720 + (row > 2 ? 125 : 0)}; })
        .sort((a, b) => a.y - b.y).map(({guest, left, x, y}) => <Person key={guest.id} guest={guest} x={x} y={y} scale={0.66} time={time} flip={!left} pose="stand" behind={half > 3 && y < 800} />)}
    </>
  );
}

const SUN = {high: 250, touching: 372, low: 452, gone: 560};
function SunsetScene({guests, pieces, phase, time}: {guests: Guest[]; pieces: string[]; phase: "high" | "touching" | "low" | "gone"; time: number}) {
  return (
    <>
      <defs>
        <linearGradient id="dusk-sky" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stopColor={phase === "gone" ? "#17143a" : "#2b2a6b"} /><stop offset=".45" stopColor={phase === "gone" ? "#4a3a78" : "#8a4a8c"} /><stop offset=".8" stopColor={phase === "gone" ? "#8a4a8c" : "#ee7f6c"} /><stop offset="1" stopColor={phase === "gone" ? "#c96f7c" : "#ffc27a"} /></linearGradient>
        <linearGradient id="dusk-sea" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stopColor="#8b4b86" /><stop offset="1" stopColor="#2b2358" /></linearGradient>
        <clipPath id="above-sea"><rect width={W} height={430} /></clipPath>
      </defs>
      <rect width={W} height={432} fill="url(#dusk-sky)" />
      <g clipPath="url(#above-sea)"><circle cx={800} cy={SUN[phase]} r={210} fill="#ffc862" opacity={0.22} /><circle cx={800} cy={SUN[phase]} r={104} fill="#ffe3aa" /></g>
      <rect y={430} width={W} height={H - 430} fill="url(#dusk-sea)" />
      {phase !== "gone" && Array.from({length: 7}, (_, n) => <rect key={n} x={800 - (150 - n * 14) / 2 + (time ? Math.sin(time * 1.3 + n) * 12 : 0)} y={444 + n * 24} width={150 - n * 14} height={8} rx={4} fill="#ffd9a0" opacity={0.8 - n * 0.08} />)}
      {pieces.map((thing, n) => { const x = 180 + ((n * 467) % 1240); const y = 492 + ((n * 83) % 130) + (time ? Math.sin(time + n) * 4 : 0); return <g key={n} transform={`translate(${x} ${y})`}><ellipse cy={10} rx={46} ry={14} fill={LIGHTS[thing]} opacity={0.35} /><path d="M-26 4H26L18 16H-18Z" fill="#8a5a3c" /><path d="M-17 4V-26Q0 -40 17 -26V4Z" fill={LIGHTS[thing]} /><path d="M0 -24Q9 -12 0 -4Q-9 -12 0 -24Z" fill="#fff8ea" /></g>; })}
      <path d={`M0 700Q260 640 620 662T1180 654T${W} 690V${H}H0Z`} fill="#3a2a5a" /><path d={`M0 716Q260 656 620 678T1180 670T${W} 706V${H}H0Z`} fill="#4f7f84" />
      {spread(guests.length, 1400).map((dx, n) => <Person key={guests[n].id} guest={guests[n]} x={800 + dx} y={812 + (n % 2) * 26} scale={0.6} time={time} pose="away" flip={dx > 0} />)}
    </>
  );
}

/** What is painted on a lantern, about 64 wide around the origin. */
const PATTERNS: Record<string, React.ReactNode> = {
  章魚: <g><path d="M-18 8Q-32 12 -28 26M-7 12Q-12 20 -8 29M7 12Q12 20 8 29M18 8Q32 12 28 26" fill="none" stroke="#d8506e" strokeWidth={8} strokeLinecap="round" /><ellipse cy={-7} rx={25} ry={23} fill="#ee6c88" /><g fill={C.ink}><circle cx={-9} cy={-5} r={4} /><circle cx={9} cy={-5} r={4} /></g></g>,
  金魚: <g><path d="M-8 0Q-22 -30 -36 -22Q-28 -8 -30 0Q-28 8 -36 22Q-22 30 -8 0Z" fill="#ffa53d" /><path d="M-2 -14Q8 -32 20 -13Z" fill="#ffa53d" /><ellipse cx={11} rx={23} ry={17} fill="#f0582e" /><circle cx={22} cy={-4} r={4} fill={C.ink} /></g>,
  月亮: <path d="M10 -28A30 30 0 1 0 28 14A24 24 0 1 1 10 -28Z" fill="#eda400" stroke="#b87400" strokeWidth={3} strokeLinejoin="round" />,
  星星: <path d="M0 -31L9 -11L30 -9L14 5L19 26L0 15L-19 26L-14 5L-30 -9L-9 -11Z" fill="#8a5fe0" stroke="#6340b0" strokeWidth={3} strokeLinejoin="round" />,
  小船: <g><path d="M0 8V-31" stroke="#7a4e34" strokeWidth={5} strokeLinecap="round" /><path d="M5 -29L27 3H5Z" fill="#3d7ad8" /><path d="M-5 -21L-21 3H-5Z" fill="#7aa7e8" /><path d="M-32 9H32Q26 28 14 28H-14Q-26 28 -32 9Z" fill="#c9503a" /></g>,
  海浪: <g><path d="M-34 26Q-32 -26 6 -27Q31 -25 27 -2Q17 -15 6 -6Q-3 6 10 13Q22 17 34 11V26Z" fill="#2f86c9" /><path d="M-20 18Q-16 -14 6 -16M-4 21Q14 26 28 19" fill="none" stroke="#fff" strokeWidth={4} strokeLinecap="round" /></g>,
  貓: <g><path d="M-27 -28L-8 -17H8L27 -28V4Q25 26 0 26Q-25 26 -27 4Z" fill="#4a3f70" stroke="#4a3f70" strokeWidth={4} strokeLinejoin="round" /><g fill="#ffd95e"><ellipse cx={-11} cy={-1} rx={5} ry={6} /><ellipse cx={11} cy={-1} rx={5} ry={6} /></g><path d="M-4 9H4L0 14Z" fill="#ff8fa0" /><path d="M-15 12L-34 9M-15 17L-33 21M15 12L34 9M15 17L33 21" stroke="#4a3f70" strokeWidth={3} strokeLinecap="round" /></g>,
  笑臉: <g><circle r={29} fill="#ffc23d" stroke="#c98a10" strokeWidth={3} /><g fill={C.ink}><circle cx={-10} cy={-7} r={4.5} /><circle cx={10} cy={-7} r={4.5} /></g><path d="M-15 6Q0 24 15 6" fill="none" stroke={C.ink} strokeWidth={5} strokeLinecap="round" /></g>,
};
const PAPER = ["#ff5b4d", "#ff8a3d", "#e8447a"];

/** 100 wide and 130 high, hung up at the origin. Without a pattern it is not lit. */
function Lantern({thing, nth = 0}: {thing?: string; nth?: number}) {
  const paper = thing ? PAPER[nth % PAPER.length] : "#8d7f9c";
  return (
    <g>
      {thing && <circle cy={63} r={84} fill="#ffb35c" opacity={0.2} />}
      <path d="M0 0V14M0 110V128" stroke={thing ? C.gold : "#6f6485"} strokeWidth={5} strokeLinecap="round" />
      <ellipse cy={63} rx={50} ry={44} fill={paper} /><ellipse cy={63} rx={40} ry={41} fill={thing ? "#fff3cf" : "#a89bb5"} />
      <rect x={-20} y={12} width={40} height={10} rx={4} fill="#5a3040" /><rect x={-20} y={104} width={40} height={9} rx={4} fill="#5a3040" />
      {thing && <g transform="translate(0 63)">{PATTERNS[thing]}</g>}
    </g>
  );
}

/** In as many rows as make the lanterns largest. */
function hang(count: number) {
  const sizes = [1, 2, 3, 4, 5].map((rows) => ({rows, across: Math.ceil(count / rows), wide: Math.min(190, 1440 / Math.ceil(count / rows) / 1.1, 500 / rows / 1.32)}));
  return sizes.reduce((best, one) => (one.wide > best.wide ? one : best));
}

const STREET = {dusk: {top: "#3b2f72", low: "#e88a7d", house: "#5a3a68", ground: "#8a5f78", stone: "#a3748a"}, night: {top: "#0f1138", low: "#4a2f68", house: "#2c2350", ground: "#4a3a66", stone: "#5f4c7c"}};
function LanternScene({guests, pieces, time, sky}: {guests: Guest[]; pieces: string[]; time: number; sky: Sky}) {
  const late = sky === "night" ? "night" : "dusk";
  const street = STREET[late];
  const {rows, across, wide} = hang(Math.max(1, pieces.length));
  const pitch = wide * 1.32, top = 36 + (500 - rows * pitch) / 3, sag = 26;
  const step = Math.min(1440 / across, wide * 1.35);
  return (
    <>
      <defs><linearGradient id={`street-${late}`} x1="0" y1="0" x2="0" y2="1"><stop offset="0" stopColor={street.top} /><stop offset="1" stopColor={street.low} /></linearGradient></defs>
      <rect width={W} height={H} fill={`url(#street-${late})`} />{late === "night" && <Stars />}
      {[130, 450, 1150, 1470].map((x, n) => <g key={x} transform={`translate(${x} 650)`}>
        <rect x={-130} y={-190} width={260} height={190} fill={street.house} /><rect x={-104} y={-122} width={208} height={66} rx={6} fill="#ffb35c" opacity={0.55} /><rect x={-140} y={-56} width={280} height={16} rx={6} fill="#8a5a3c" />
        {Array.from({length: 6}, (_, i) => <path key={i} d={`M${-150 + i * 50} -140L${-126 + i * 42} -200H${-84 + i * 42}L${-100 + i * 50} -140a25 18 0 0 1 -50 0Z`} fill={i % 2 ? "#e9d2b4" : ["#b8455a", "#3f7f86"][n % 2]} />)}
      </g>)}
      <path d={`M0 640Q400 622 800 630T${W} 636V${H}H0Z`} fill={street.ground} />
      <g stroke={street.stone} strokeWidth={8} strokeLinecap="round">{Array.from({length: 14}, (_, n) => <path key={n} d={`M${60 + ((n * 317) % 1420)} ${690 + ((n * 67) % 180)}h${50 + (n % 3) * 22}`} />)}</g>
      {pieces.length > 0 && <ellipse cx={800} cy={760} rx={680} ry={90} fill="#ffb35c" opacity={0.16} />}
      {Array.from({length: rows}, (_, row) => <path key={row} d={`M0 ${top + row * pitch}Q800 ${top + row * pitch + sag * 2} ${W} ${top + row * pitch}`} fill="none" stroke={C.ink} strokeWidth={5} />)}
      {pieces.map((thing, n) => {
        const row = Math.floor(n / across), inRow = Math.min(across, pieces.length - row * across);
        const x = 800 + (n % across - (inRow - 1) / 2) * step, t = x / W;
        return <g key={n} transform={`translate(${x} ${top + row * pitch + sag * 4 * t * (1 - t)}) rotate(${time ? Math.sin(time * 1.2 + n * 1.7) * 3 : 0}) scale(${wide / 100})`}><Lantern thing={thing} nth={n} /></g>;
      })}
      {!pieces.length && <g transform="translate(800 690)">
        {[-84, 0, 84].map((x, n) => <g key={x} transform={`translate(${x} ${n % 2 ? -176 : -160})`}><Lantern /></g>)}
        <path d="M-160 -90H160L146 0H-146Z" fill="#a8714b" /><path d="M-160 -90H160M-153 -46H153" stroke="#7a4e34" strokeWidth={9} strokeLinecap="round" />
      </g>}
      {spread(guests.length, 1400).map((dx, n) => <Person key={guests[n].id} guest={guests[n]} x={800 + dx} y={812 + (n % 2) * 26} scale={0.6} time={time} flip={dx > 0} pose="stand" />)}
    </>
  );
}

export function Scene({gathering: {kind, island, guests, pieces = [], phase = "high", size = "small", text, sky}, time}: {gathering: Gathering; time: number}) {
  const here = guests.filter((guest) => guest.here);
  return (
    <svg viewBox={`0 0 ${W} ${H}`} role="img" aria-label={text}>
      {kind === "story" ? <StoryScene sky={sky} guests={here} time={time} /> : kind === "snowman" ? <SnowmanScene snow={island === "snow"} guests={here} pieces={pieces} size={size} time={time} /> : kind === "lanterns" ? <LanternScene sky={sky} guests={here} pieces={pieces} time={time} /> : <SunsetScene guests={here} pieces={pieces} phase={phase} time={time} />}
    </svg>
  );
}
