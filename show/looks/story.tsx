import React, {useEffect, useState} from "react";
import {createRoot} from "react-dom/client";
import {Person} from "../src/kit/person";
import type {LookData} from "../src/kit/person";
import {fullLook} from "../src/face";
import {AI_STRIDE} from "../src/kit/walker";
import {clamp01, easeInOutCubic, easeOutBack, easeOutCubic, lerp} from "../src/kit/util";

/** A film of one AI that makes itself and walks onto the island. The words and the look are the server's own answer. */
const WISH = "別著大紅花、有雀斑、愛笑的短髮女生，紅色頭髮，穿黃色洋裝和涼鞋";
const TOLD = "女生，蜜桃色的皮膚，紅色的短髮，帶著微笑，有雀斑，穿著金黃色的連身洋裝，腳上是涼鞋，頭上別著一朵花";
const BLANK: Partial<LookData> = {skin: "peach", hair: "none", mouth: "calm", eyes: "round", top: "tee", top_color: "cream", bottom: "shorts", bottom_color: "cream", shoes: "white"};
const STEPS: [string, Partial<LookData>, number][] = [
  ["紅色的短髮", {hair: "short", hair_color: "red"}, -215], ["帶著微笑", {mouth: "smile"}, -180], ["有雀斑", {marks: ["freckles"]}, -190],
  ["金黃色的連身洋裝", {top: "dress", top_color: "gold"}, -95], ["涼鞋", {shoes: "sandals"}, -5], ["大紅花", {hat: "flower"}, -240],
];
const ALL = fullLook(Object.assign({}, BLANK, ...STEPS.map(([, parts]) => parts)));
const FRIEND = fullLook({kind: "cat", skin: "ink", hair: "none", glasses: "round", neck: "scarf", top: "striped", top_color: "sky", bottom_color: "cream"});
const TYPING = [0.8, 4.2], FIRST = 5, EACH = 1.25, DONE = FIRST + STEPS.length * EACH, WIPE = DONE + 3.2, WALK = WIPE + 1, SPEED = 50, SCALE = 0.36;
/** On the entrance island, whose pictures lie in art/ beside the page: from the pier up to the square. */
const WAY: [number, number][] = [[572, 722], [732, 690], [738, 540]], SCENERY: [string, number, number][] = [["arch", 1, 0], ["breeze", 0, 0], ["belltower", 2, 0], ["wall", 0, 1], ["plaza", 1, 1], ["juice", 2, 1], ["jail", 3, 1], ["pier", 1, 2], ["luggage", 2, 2], ["cliff", 3, 2]];
const LEGS = WAY.slice(1).map(([x, y], n) => Math.hypot(x - WAY[n][0], y - WAY[n][1])), FAR = LEGS.reduce((a, b) => a + b);
const MEET = WALK + FAR / SPEED;
const FONT = '"Noto Sans TC","PingFang TC",sans-serif';

function Making({t, tall}: {t: number; tall: boolean}) {
  const typed = [...WISH].slice(0, Math.floor([...WISH].length * clamp01((t - TYPING[0]) / (TYPING[1] - TYPING[0])))).join("");
  const at = Math.floor((t - FIRST) / EACH);
  const look = React.useMemo(() => fullLook(Object.assign({}, BLANK, ...STEPS.slice(0, Math.max(0, at + 1)).map(([, parts]) => parts))), [Math.min(at, STEPS.length)]);
  const since = (t - FIRST) - at * EACH, step = STEPS[at], pop = step ? 1 + 0.07 * Math.sin(Math.PI * clamp01(since / 0.35)) : 1;
  const [w, h] = tall ? [780, 1560] : [1600, 1000], [cx, cy] = tall ? [390, 1290] : [1130, 860], s = tall ? 2.1 : 2.3;
  const card = tall ? {x: 50, y: 90, w: 680} : {x: 90, y: 150, w: 640};
  return (
    <svg viewBox={`0 0 ${w} ${h}`} width="100%" height="100%" preserveAspectRatio="xMidYMid slice" style={{background: "#5fbfc0"}}>
      <circle cx={cx} cy={cy - 330} r={tall ? 330 : 400} fill="#fff4dc" opacity={0.4} /><ellipse cx={w / 2} cy={cy + 260} rx={w * 0.8} ry={300} fill="#ffedc6" />
      <g opacity={clamp01((t - 0.2) / 0.4)}>
        <rect {...card} width={card.w} height={tall ? 330 : 340} rx={36} fill="#17143a" />
        <text x={card.x + 40} y={card.y + 62} fontSize={30} fill="#b9a7e8" fontFamily={FONT} fontWeight={700}>AI 寫下自己的樣子</text>
        <foreignObject x={card.x + 40} y={card.y + 88} width={card.w - 80} height={240}><div style={{font: `700 42px/1.45 ${FONT}`, color: "#fff4dc"}}>{typed}{t < TYPING[1] + 0.3 && <span style={{opacity: Math.floor(t * 3) % 2}}>｜</span>}</div></foreignObject>
      </g>
      <g opacity={clamp01((t - 4.3) / 0.4)}><g transform={`translate(${cx} ${cy}) scale(${s * pop} ${s * (2 - pop)})`}><Person look={look} time={t} pose={t > DONE ? "cheer" as never : "stand"} /></g></g>
      {step && [0, 1, 2, 3, 4, 5, 6, 7].map((n) => { const p = easeOutCubic(clamp01(since / 0.6)), a = n * Math.PI / 4; return p < 1 && <circle key={n} cx={cx + Math.cos(a) * (150 + 130 * p)} cy={cy + step[2] * s + Math.sin(a) * (90 + 90 * p)} r={11 * (1 - p)} fill={n % 2 ? "#ffc862" : "#ff7d61"} />; })}
      {step && <g transform={`translate(${tall ? cx : card.x + card.w / 2} ${tall ? 510 : 640}) scale(${easeOutBack(clamp01(since / 0.35))})`}><rect x={-230} y={-48} width={460} height={96} rx={48} fill="#fff4dc" /><text y={16} fontSize={44} fontWeight={700} textAnchor="middle" fontFamily={FONT} fill="#4b2f6e">{step[0]}</text></g>}
      {t > DONE + 0.3 && <foreignObject x={card.x} y={tall ? 440 : 520} width={card.w} height={320} opacity={clamp01((t - DONE - 0.3) / 0.4)}><div style={{font: `700 ${tall ? 28 : 32}px/1.6 ${FONT}`, color: "#17143a", background: "#fff4dc", borderRadius: 30, padding: "20px 32px"}}>我們幫你捏成這樣：{TOLD}。</div></foreignObject>}
    </svg>
  );
}

function Arriving({t, tall}: {t: number; tall: boolean}) {
  const gone = Math.max(0, Math.min(FAR, (t - WALK) * SPEED));
  let leg = 0, rest = gone;
  while (leg < LEGS.length - 1 && rest > LEGS[leg]) rest -= LEGS[leg++];
  const [[x0, y0], [x1, y1]] = [WAY[leg], WAY[leg + 1]], p = rest / LEGS[leg], x = lerp(x0, x1, p), y = lerp(y0, y1, p);
  const [w, h] = tall ? [300, 600] : [672, 420], near = easeInOutCubic(clamp01((t - MEET + 2) / 2.2));
  const left = lerp(x, 790, near) - w / 2, top = lerp(y - h * 0.62, 536 - h * 0.66, near), wave = Math.floor(t * 5) % 2, met = t > MEET + 0.3;
  return (
    <svg viewBox={`${left} ${top} ${w} ${h}`} width="100%" height="100%" preserveAspectRatio="xMidYMid slice" style={{background: "#4db9b9"}}>
      <image href="art/gate/ground-day.svg" width={1880} height={885} />
      {SCENERY.map(([name, col, row]) => <image key={name} href={`art/gate/${name}-day.svg`} x={90 + (col + 0.5) * 425 - 225} y={90 + (row + 1) * 235 - 370} width={450} height={385} />)}
      <Person look={FRIEND} x={844} y={540} scale={SCALE} time={t} flip pose={(t > MEET - 0.9 ? "hi" : "stand") as never} {...{frame: wave}} />
      <Person look={ALL} x={x} y={y} scale={SCALE} time={t} flip={x1 < x0} pose={(gone < FAR ? "walk" : met ? "hi" : "stand") as never} step={gone / (AI_STRIDE * SCALE)} {...{frame: 1 - wave}} />
    </svg>
  );
}

const Story = () => {
  const still = Number(new URLSearchParams(location.search).get("t"));
  const [t, setT] = useState(still);
  useEffect(() => { if (still) return; const start = performance.now(); let id = 0; const go = () => { setT((performance.now() - start) / 1000); id = requestAnimationFrame(go); }; id = requestAnimationFrame(go); return () => cancelAnimationFrame(id); }, []);
  const tall = innerHeight > innerWidth, cover = t < WIPE + 0.5 ? easeInOutCubic(clamp01((t - WIPE) / 0.5)) : 1 - easeInOutCubic(clamp01((t - WIPE - 0.5) / 0.5));
  return <>{t < WIPE + 0.5 ? <Making t={t} tall={tall} /> : <Arriving t={t} tall={tall} />}<div style={{position: "fixed", inset: 0, background: "#ffc862", transform: `translateX(${t < WIPE + 0.5 ? cover * 100 - 100 : 100 - cover * 100}%)`}} /></>;
};
(window as unknown as {length_s: number}).length_s = MEET + 4.5;
createRoot(document.body.appendChild(Object.assign(document.createElement("div"), {style: "height:100vh"}))).render(<Story />);
