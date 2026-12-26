import React, {useMemo} from 'react';
import catalog from '../../../internal/looks/looks.json';
import {C, MOTION} from './tokens';
import {BUILDS, gripAt, handSize, seatShift} from './carry';
import type {Build} from './carry';
import {clamp01, lerp, toFrame} from './util';
import {AI_STRIDE} from './walker';
import type {AiWalkerPose} from './walker';
import {COVERING, animalEars, animalHead, backHair, backHead, darken, ear, earsBehind, eyes, glasses, hairParts, hat, isDark, light, mark, mouth, nose, o, personHead, robotHead, shade} from './person-parts';

/** 一個人物的設定；每一項的選擇都列在 internal/looks/looks.json */
export type LookData = {
  kind: string; build: string; skin: string; hair: string; hair_color: string; eyes: string; mouth: string; marks: string[];
  top: string; top_color: string; bottom: string; bottom_color: string; shoes: string;
  hat: string; glasses: string; neck: string; back: string; hand: string; ear?: string; outfit?: string; sex?: string;
};
const GESTURES = ['hi', 'clap', 'reach', 'open', 'high', 'hold', 'tickle', 'self', 'scratch', 'cheer', 'laugh'] as const;
export type PersonGesture = (typeof GESTURES)[number];
/** chair 坐椅子（座面 y -36）、ground 坐地上、sleep 坐著睡、away／awaysit 背影；其餘是站著做手勢，一律朝右 */
export type PersonPose = AiWalkerPose | 'talk' | 'chair' | 'ground' | 'sleep' | 'away' | 'awaysit' | PersonGesture;
export type PersonProps = {
  look: LookData; x?: number; y?: number; scale?: number; time?: number; pose?: PersonPose; step?: number; excited?: number; flip?: boolean; eyeOpen?: number; shadow?: boolean;
  /** 手擺成拿著東西的樣子，東西由呼叫的人另外畫 */ carries?: boolean;
  /** talk、hi、clap、reach、tickle、laugh 的兩張圖 */ frame?: number;
  /** 傍晚、夜晚的染色；眼睛和螢幕臉的光不染 */ tint?: (hex: string) => string;
};

type Field = {id: string; start?: string; parts: {id: string; hex?: string}[]};
const FIELDS = new Map((catalog.fields as Field[]).map((f) => [f.id, f]));
const part = (field: string, id: unknown) => { const f = FIELDS.get(field)!; return f.parts.find((p) => p.id === id) ?? f.parts.find((p) => p.id === f.start) ?? f.parts[0]; };
const SINGLE = ['kind', 'build', 'skin', 'hair', 'hair_color', 'eyes', 'mouth', 'top', 'top_color', 'bottom', 'bottom_color', 'shoes', 'hat', 'glasses', 'neck', 'back', 'hand', 'ear'] as const;
type Ids = Record<(typeof SINGLE)[number], string> & {marks: string[]};
/** 只讓 looks.json 裡有的值進到畫面 */
const clean = (look: LookData): Ids => {
  const ids = Object.fromEntries(SINGLE.map((k) => [k, part(k, look[k]).id])) as unknown as Ids;
  const known = FIELDS.get('marks')!.parts;
  ids.marks = known.filter((p) => Array.isArray(look.marks) && look.marks.includes(p.id)).map((p) => p.id).slice(0, 2);
  return ids;
};

const line = (d: string, color: string, w: number, a = 1) => <path d={d} fill="none" stroke={color} strokeWidth={w} strokeLinecap="round" strokeLinejoin="round" opacity={a} />;

const HAIR_TOP: Record<string, number> = {none: -64, short: -75, parted: -80, bob: -77, long: -77, wavy: -79, ponytail: -75, twintails: -75, braid: -75, bun: -75, curly: -75, spiky: -75};
/** 站著、不戴帽子時頭頂正中央離地多高（蓬的、尖的、丸子頭都當成被帽子壓平） */
export const headTop = (look: LookData): number => {
  const ids = clean(look), b = BUILDS[ids.build], robot = ids.kind === 'robot';
  const top = ids.hair === 'none' ? (robot ? -63 : -64) : HAIR_TOP[ids.hair] - (robot ? 12 : 0);
  return -(b.head + top * b.hs);
};

/** 站著時下巴離地多高，從這裡裁掉就只剩頭；長髮、圍巾和頭的輕微搖晃會低於它 */
export const neckAt = (look: LookData): number => {
  const b = BUILDS[clean(look).build];
  return -(b.head + 62 * b.hs);
};

/** 不隨影格改變的部分。drop 是裙襬和披風垂到身體下緣以下多少（坐著時要短） */
const still = (ids: Ids, drop: number, back: boolean) => {
  const b = BUILDS[ids.build], {hw, top: T, hip: H} = b;
  const skin = part('skin', ids.skin).hex!, hairColor = part('hair_color', ids.hair_color).hex!;
  const top = part('top_color', ids.top_color).hex!, bot = part('bottom_color', ids.bottom_color).hex!;
  const kind = ids.kind, robot = kind === 'robot', animal = !robot && kind !== 'person';
  const t = ids.top, round = ids.build === 'round';
  // 身體外形：y0~y1 之間，下擺半寬 w1
  const body = (y1: number, w1 = hw, w = hw) => {
    const bulge = round ? 26 : 0, ym = (T + y1) / 2;
    return `M${-w + 24} ${T}H${w - 24}Q${w - 4} ${T + 2} ${w} ${T + 26}Q${w + bulge} ${ym + 8} ${w1} ${y1 - 12}Q${w1} ${y1} ${w1 - 14} ${y1}H${-w1 + 14}Q${-w1} ${y1} ${-w1} ${y1 - 12}Q${-w - bulge} ${ym + 8} ${-w} ${T + 26}Q${-w + 4} ${T + 2} ${-w + 24} ${T}Z`;
  };
  const W = H - 22, mid = (T + H) / 2;
  const onTop = ids.top_color === 'cream' ? C.coral : C.cream;

  // OUTFIT: 整套服裝做好後，在這裡用它取代下面的 lower 與 upper（兩者都跟著 build 的 hw／T／H）
  const skirtD = (w: number, y0: number, y1: number) => `M${-w + 4} ${y0}H${w - 4}L${w + 18} ${y1 - 6}Q${w / 2} ${y1 + 8} 0 ${y1}Q${-w / 2} ${y1 + 8} ${-w - 18} ${y1 - 6}Z`;
  const ownBottom = t !== 'dress' && t !== 'overalls';
  const s = drop - 20;
  const lower = !ownBottom ? null : ids.bottom === 'skirt'
    ? <><path d={skirtD(hw, W, H + 16 + s)} fill={bot} />{line(`M${-hw / 2} ${W + 12}L${-hw / 2 - 8} ${H + 14 + s}M0 ${W + 12}V${H + 12 + s}M${hw / 2} ${W + 12}L${hw / 2 + 8} ${H + 14 + s}`, C.night, 3.5, 0.18)}{line(`M${-hw - 10} ${H + 7 + s}Q${-hw / 2} ${H + 18 + s} 0 ${H + 10 + s}Q${hw / 2} ${H + 18 + s} ${hw + 10} ${H + 7 + s}`, '#fff', 3, 0.3)}</>
    : <><path d={body(H + 2)} fill={bot} />{line(`M0 ${H - 8}V${H + 1}`, C.night, 3.5, 0.3)}</>;
  let upper: React.ReactNode;
  const hem = t === 'raincoat' || t === 'jacket' ? H - 4 : ownBottom ? W + 6 : H;
  if (t === 'dress') upper = <><path d={body(W, hw - 6, hw - 4)} fill={top} /><path d={skirtD(hw - 2, W - 6, H + 20 + s)} fill={top} />{light(`M${-hw - 17} ${H + 11 + s}Q${-hw / 2} ${H + 28 + s} 0 ${H + 20 + s}Q${hw / 2} ${H + 28 + s} ${hw + 17} ${H + 11 + s}L${hw + 20} ${H + 16 + s}Q${hw / 2} ${H + 34 + s} 0 ${H + 26 + s}Q${-hw / 2} ${H + 34 + s} ${-hw - 20} ${H + 16 + s}Z`, 0.55)}{line(`M${-hw / 2} ${W + 6}L${-hw / 2 - 8} ${H + 14 + s}M${hw / 2} ${W + 6}L${hw / 2 + 8} ${H + 14 + s}`, C.night, 3.5, 0.16)}<path d={`M${-hw + 3} ${W - 6}H${hw - 3}L${hw - 1} ${W + 5}H${-hw + 1}Z`} fill={onTop} /><path d={`M-24 ${T + 2}Q-22 ${T + 22} -2 ${T + 12}Q-4 ${T + 2} -24 ${T + 2}ZM24 ${T + 2}Q22 ${T + 22} 2 ${T + 12}Q4 ${T + 2} 24 ${T + 2}Z`} fill="#fff8ea" /></>;
  else if (t === 'overalls') upper = <><path d={body(H - 6)} fill={top} /><path d={`M-28 ${mid - 14}H28V${W - 4}H${hw - 1}Q${hw + 3} ${H + 2} ${hw - 14} ${H + 2}H${-hw + 14}Q${-hw - 3} ${H + 2} ${-hw + 1} ${W - 4}H-28Z`} fill={bot} />{line(`M-24 ${mid - 10}L${-hw + 14} ${T + 6}M24 ${mid - 10}L${hw - 14} ${T + 6}`, bot, 11)}<path d={o(-20, mid - 6, 5) + o(20, mid - 6, 5)} fill="#ffc862" />{line(`M-15 ${mid + 4}H15V${mid + 16}Q0 ${mid + 24} -15 ${mid + 16}Z`, '#fff', 3, 0.45)}{line(`M0 ${H - 7}V${H + 1}`, C.night, 3.5, 0.3)}</>;
  else upper = <>
    <path d={body(hem, t === 'raincoat' ? hw + 8 : hw)} fill={top} />
    {shade(`M${-hw + 1} ${hem - 14}Q0 ${hem - 4} ${hw - 1} ${hem - 14}L${hw - 2} ${hem - 6}Q${hw - 4} ${hem} ${hw - 16} ${hem}H${-hw + 16}Q${-hw + 4} ${hem} ${-hw + 2} ${hem - 6}Z`, 0.12)}
    {t === 'tee' && <>{line(`M-22 ${T + 7}Q0 ${T + 22} 22 ${T + 7}`, onTop, 6)}{line(`M12 ${mid}H32V${mid + 10}Q22 ${mid + 18} 12 ${mid + 10}Z`, '#fff', 3.5, 0.55)}</>}
    {t === 'striped' && <path d={[20, 40, 60].filter((y) => T + y + 9 < hem).map((y) => `M${-hw - (round ? 3 : 0)} ${T + y}Q0 ${T + y + 7} ${hw + (round ? 3 : 0)} ${T + y}V${T + y + 9}Q0 ${T + y + 16} ${-hw - (round ? 3 : 0)} ${T + y + 9}Z`).join('')} fill={onTop} />}
    {t === 'shirt' && <>{line(`M0 ${T + 14}V${hem - 2}`, C.night, 3, 0.22)}<path d={`M0 ${T + 10}L-28 ${T + 4}L-19 ${T + 27}ZM0 ${T + 10}L28 ${T + 4}L19 ${T + 27}Z`} fill="#fffaf0" stroke="#c9bfd8" strokeWidth={2} strokeLinejoin="round" /><path d={o(6, T + 32, 3.4) + o(6, T + 46, 3.4) + o(6, T + 60, 3.4)} fill={onTop} />{line(`M16 ${mid}H34V${mid + 16}H16Z`, C.night, 3, 0.22)}</>}
    {t === 'hoodie' && <><path d={`M${-hw + 8} ${T + 4}Q0 ${T + 48} ${hw - 8} ${T + 4}Q0 ${T + 18} ${-hw + 8} ${T + 4}Z`} fill={top} stroke={C.night} strokeOpacity={0.22} strokeWidth={4} strokeLinejoin="round" />{line(`M-10 ${T + 24}L-12 ${T + 46}M10 ${T + 24}L12 ${T + 46}`, onTop, 4)}<path d={o(-12, T + 48, 4) + o(12, T + 48, 4)} fill={onTop} />{shade(`M-22 ${hem - 27}H22L32 ${hem - 6}H-32Z`, 0.18)}</>}
    {t === 'sweater' && <>{line(`M-22 ${T + 8}Q0 ${T + 22} 22 ${T + 8}`, C.night, 9, 0.22)}{line(`M${-hw + 8} ${mid}l10 -8l10 8l10 -8l10 8l10 -8l10 8l10 -8l10 8${hw > 45 ? 'l10 -8l10 8' : ''}`, onTop, 4.5)}<path d={`M${-hw + 3} ${hem - 12}H${hw - 3}V${hem - 3}Q${hw - 8} ${hem} ${hw - 16} ${hem}H${-hw + 16}Q${-hw + 8} ${hem} ${-hw + 3} ${hem - 3}Z`} fill={C.night} opacity={0.18} />{line([-3, -2, -1, 0, 1, 2, 3].map((i) => `M${i * hw / 4} ${hem - 10}v8`).join(''), '#fff', 2.5, 0.3)}</>}
    {t === 'aloha' && <><path d={[[-28, 34], [24, 24], [-4, 52], [30, 58], [-34, 66]].map(([x, y]) => o(x - 5, T + y, 5) + o(x + 5, T + y, 5) + o(x, T + y - 5, 5) + o(x, T + y + 5, 5)).join('')} fill={onTop} /><path d={[[-28, 34], [24, 24], [-4, 52], [30, 58], [-34, 66]].map(([x, y]) => o(x, T + y, 3.2)).join('')} fill="#ffa24c" /><path d={`M-22 ${T + 2}L0 ${T + 28}L22 ${T + 2}Z`} fill={skin} /><path d={`M-24 ${T + 2}L0 ${T + 30}L-30 ${T + 20}ZM24 ${T + 2}L0 ${T + 30}L30 ${T + 20}Z`} fill={top} stroke="#fff" strokeOpacity={0.6} strokeWidth={2.5} strokeLinejoin="round" />{line(`M0 ${T + 30}V${hem - 2}`, C.night, 3, 0.2)}</>}
    {t === 'jacket' && <><path d={`M-20 ${T + 2}H20L7 ${hem}H-7Z`} fill={ids.top_color === 'cream' ? '#7aa7e8' : '#fff8ea'} />{line(`M-22 ${T + 3}L-8 ${hem - 2}M22 ${T + 3}L8 ${hem - 2}`, C.night, 4, 0.25)}<path d={`M-22 ${T + 2}L-34 ${T + 24}L-14 ${T + 30}ZM22 ${T + 2}L34 ${T + 24}L14 ${T + 30}Z`} fill={top} stroke="#fff" strokeOpacity={0.45} strokeWidth={3} strokeLinejoin="round" />{line(`M${-hw + 9} ${mid + 14}h18M${hw - 27} ${mid + 14}h18`, C.night, 5, 0.3)}</>}
    {t === 'raincoat' && <>{line(`M0 ${T + 16}V${hem - 2}`, C.night, 4, 0.22)}<path d={`M0 ${T + 14}Q-20 ${T + 30} -36 ${T + 6}L-24 ${T}ZM0 ${T + 14}Q20 ${T + 30} 36 ${T + 6}L24 ${T}Z`} fill={top} stroke={C.night} strokeOpacity={0.25} strokeWidth={3.5} strokeLinejoin="round" />{line(`M-10 ${T + 36}H10M-10 ${T + 54}H10`, '#6b4a3a', 6)}{line(`M${-hw + 8} ${mid + 10}h22v6M${hw - 8} ${mid + 10}h-22v6`, C.night, 4, 0.28)}{line(`M${-hw + 9} ${T + 28}Q${-hw + 5} ${mid} ${-hw + 9} ${mid + 4}`, '#fff', 6, 0.5)}</>}
  </>;
  // 帽 T、雨衣的兜帽在頭後面
  const hood = t === 'hoodie' || t === 'raincoat' ? <><path d={`M${-hw - 4} ${T + 14}Q${-hw - 8} ${T - 30} 0 ${T - 30}Q${hw + 8} ${T - 30} ${hw + 4} ${T + 14}Z`} fill={top} />{shade(`M${-hw - 4} ${T + 14}Q${-hw - 8} ${T - 30} 0 ${T - 30}Q${hw + 8} ${T - 30} ${hw + 4} ${T + 14}Z`, 0.2)}</> : null;

  const scarf = ids.top_color === 'coral' || ids.top_color === 'red' ? '#4fbfae' : '#ef6a5a';
  const neck = ids.neck === 'scarf' ? <><path d={`M10 ${T + 14}L34 ${T + 14}L40 ${T + 58}L18 ${T + 62}Z`} fill={scarf} />{shade(`M10 ${T + 14}L34 ${T + 14}L35 ${T + 26}L13 ${T + 30}Z`, 0.2)}<path d={`M${-hw + 8} ${T}Q0 ${T + 14} ${hw - 8} ${T}Q${hw} ${T + 18} ${hw - 14} ${T + 20}Q0 ${T + 36} ${-hw + 14} ${T + 20}Q${-hw} ${T + 18} ${-hw + 8} ${T}Z`} fill={scarf} />{line(`M${-hw + 16} ${T + 14}Q0 ${T + 27} ${hw - 16} ${T + 14}M20 ${T + 54}v10M28 ${T + 53}v10M36 ${T + 51}v10`, '#fff', 3.5, 0.45)}</>
    : ids.neck === 'lei' ? <>{[['#ff7f9d', [0, 3, 6]], ['#ffc862', [1, 4, 7]], ['#fff8ea', [2, 5, 8]]].map(([c, list]) => <path key={c as string} d={(list as number[]).map((i) => { const x = (i - 4) * (hw - 8) / 4, y = T + 34 - (i - 4) * (i - 4) * 1.7; return o(x - 5, y, 6) + o(x + 5, y, 6) + o(x, y - 6, 6) + o(x, y + 5, 6); }).join('')} fill={c as string} stroke="#4fae7c" strokeWidth={1.5} />)}</>
    : ids.neck === 'bowtie' ? <><path d={`M0 ${T + 17}L-23 ${T + 6}Q-28 ${T + 17} -23 ${T + 30}ZM0 ${T + 17}L23 ${T + 6}Q28 ${T + 17} 23 ${T + 30}Z`} fill={ids.top_color === 'red' || ids.top_color === 'coral' ? '#40548f' : '#d8405a'} stroke="#fff4dc" strokeWidth={3} strokeLinejoin="round" /><rect x={-7} y={T + 10} width={14} height={15} rx={5} fill="#ffc862" /></>
    : ids.neck === 'camera' ? <>{line(`M${-hw + 12} ${T + 3}L-21 ${T + 35}M${hw - 12} ${T + 3}L21 ${T + 35}`, '#ffc862', 7)}<g transform={`translate(0 ${T + 28}) scale(0.86) translate(0 ${-T - 28})`}><path d={`M-13 ${T + 32}L-8 ${T + 22}H8L13 ${T + 32}Z`} fill="#3a3350" stroke="#fff8ea" strokeWidth={5} strokeLinejoin="round" /><rect x={-35} y={T + 30} width={70} height={44} rx={9} fill="#3a3350" stroke="#fff8ea" strokeWidth={5} /><path d={`M-13 ${T + 33}L-8 ${T + 23}H8L13 ${T + 33}Z`} fill="#3a3350" /><path d={o(0, T + 53, 18)} fill="#d9d4ea" /><path d={o(0, T + 53, 13)} fill="#3f8fe0" />{light(o(-5, T + 48, 5), 0.8)}<path d={o(25, T + 40, 4.5)} fill="#ff5a4d" /></g></>
    : ids.neck === 'shell' ? <>{line(`M-30 ${T + 4}Q-22 ${T + 34} 0 ${T + 38}Q22 ${T + 34} 30 ${T + 4}`, '#8a5a4a', 3.5)}<path d={o(-21, T + 27, 4.5) + o(21, T + 27, 4.5)} fill="#6fd9c8" /><path d={`M0 ${T + 32}C16 ${T + 34} 22 ${T + 46} 14 ${T + 52}Q0 ${T + 58} -14 ${T + 52}C-22 ${T + 46} -16 ${T + 34} 0 ${T + 32}Z`} fill="#ffd9c9" stroke="#d98a7a" strokeWidth={2.5} />{line(`M0 ${T + 36}V${T + 52}M-2 ${T + 37}L-10 ${T + 50}M2 ${T + 37}L10 ${T + 50}`, '#d98a7a', 2.5)}</>
    : null;

  const wingD = (s: number) => `M${s * (hw - 14)} ${T + 30}C${s * (hw + 20)} ${T - 20} ${s * (hw + 66)} ${T - 6} ${s * (hw + 58)} ${T + 22}Q${s * (hw + 64)} ${T + 38} ${s * (hw + 42)} ${T + 40}Q${s * (hw + 46)} ${T + 58} ${s * (hw + 22)} ${T + 54}Q${s * (hw + 14)} ${T + 70} ${s * (hw - 14)} ${T + 52}Z`;
  const feathers = (s: number) => `M${s * (hw + 8)} ${T + 20}Q${s * (hw + 28)} ${T + 14} ${s * (hw + 42)} ${T + 20}M${s * (hw + 6)} ${T + 36}l${s * 24} 2`;
  const wing = (s: number) => <><path d={wingD(s)} fill="#fbf8ff" stroke="#b9a7e8" strokeWidth={4} strokeLinejoin="round" />{line(feathers(s), '#b9a7e8', 3.5)}</>;
  let backItem: React.ReactNode = null, straps: React.ReactNode = null;
  if (ids.back === 'backpack') {
    backItem = <><rect x={-hw - 32} y={T + 8} width={60} height={H - T - 20} rx={22} fill="#e8a23e" /><rect x={-hw - 38} y={mid + 2} width={30} height={32} rx={10} fill="#c97f2c" />{light(o(-hw - 18, T + 22, 8), 0.35)}</>;
    straps = line(`M${-hw + 16} ${T + 3}Q${-hw + 2} ${mid} ${-hw + 14} ${W}M${hw - 16} ${T + 3}Q${hw - 2} ${mid} ${hw - 14} ${W}`, '#c97f2c', 9);
  } else if (ids.back === 'cape') {
    const c = ids.top_color === 'red' || ids.top_color === 'coral' ? '#5b4aa8' : '#d8505a';
    const low = H + 16 + s;
    backItem = <><path d={`M${-hw + 6} ${T + 4}H${hw - 6}Q${hw + 24} ${mid} ${hw + 34} ${low - 2}Q${hw / 2} ${low - 14} 0 ${low}Q${-hw / 2} ${low - 14} ${-hw - 40} ${low}Q${-hw - 28} ${mid} ${-hw + 6} ${T + 4}Z`} fill={c} />{shade(`M${-hw + 6} ${T + 30}Q${-hw - 14} ${mid + 20} ${-hw - 22} ${low - 6}L${-hw - 2} ${low - 8}ZM${hw - 6} ${T + 30}Q${hw + 12} ${mid + 20} ${hw + 18} ${low - 8}L${hw} ${low - 9}Z`, 0.2)}</>;
    straps = <>{line(`M${-hw + 14} ${T + 8}Q0 ${T + 20} ${hw - 14} ${T + 8}`, c, 7)}<path d={o(-hw + 16, T + 10, 6) + o(hw - 16, T + 10, 6)} fill="#ffc862" /></>;
  } else if (ids.back === 'wings') {
    backItem = <><path d={wingD(-1) + wingD(1)} fill="#fbf8ff" stroke="#b9a7e8" strokeWidth={4} strokeLinejoin="round" />{line(feathers(-1) + feathers(1), '#b9a7e8', 3.5)}</>;
  }

  const y = H - 16;
  const tail = !animal ? null : kind === 'cat' ? <>{line(`M${-hw + 12} ${y}C${-hw - 30} ${y + 12} ${-hw - 48} ${y - 20} ${-hw - 34} ${y - 46}Q${-hw - 26} ${y - 60} ${-hw - 40} ${y - 68}`, skin, 17)}</>
    : kind === 'fox' ? <><path d={`M${-hw + 12} ${y - 2}C${-hw - 24} ${y - 70} ${-hw - 80} ${y - 40} ${-hw - 66} ${y - 6}Q${-hw - 50} ${y + 30} ${-hw + 14} ${y + 12}Z`} fill={skin} /><path d={`M${-hw - 40} ${y - 47}Q${-hw - 78} ${y - 36} ${-hw - 66} ${y - 6}L${-hw - 52} ${y - 16}L${-hw - 50} ${y - 30}Z`} fill="#fff4e2" /></>
    : <><path d={o(-hw - 5, y, kind === 'rabbit' ? 19 : 15)} fill={kind === 'rabbit' ? '#fff8f0' : skin} />{shade(o(-hw - 2, y + 5, 9), 0.1)}</>;

  const covered = COVERING.includes(ids.hat);
  const rim = ids.hair_color === 'black' && (robot || isDark(skin));
  const hair = hairParts(ids.hair, hairColor, covered, rim);
  const headShape = robot ? robotHead(skin) : animal ? animalHead(kind, skin) : personHead(skin);
  // 雀斑畫在紅臉頰上面，才看得到
  const marks = [...ids.marks].sort((a, b) => Number(b === 'blush') - Number(a === 'blush')).map((m) => <React.Fragment key={m}>{mark(m, skin, hairColor, robot)}</React.Fragment>);
  const lipKind = robot ? 'robot' as const : animal ? 'animal' as const : 'person' as const;
  const lips = (m: string) => mouth(m, skin, lipKind);
  // 有臉的帽子和貝雷帽：兔耳和熊耳改從帽子後面冒出來，不蓋在帽子上
  const peek = animal && !earsBehind(kind) && ['crab', 'beret'].includes(ids.hat);
  const behindHat = animal && ((covered && earsBehind(kind)) || ids.hat === 'shell' || peek);
  const wide = ['sailor', 'crab'].includes(ids.hat);
  const earsOf = (rear: boolean) => (peek ? <g transform={kind === 'bear' ? 'translate(0 -22) scale(1.2 1)' : 'translate(0 -24) scale(1.3 1)'}>{animalEars(kind, skin, false, rear)}</g> : animalEars(kind, skin, covered, rear, wide));
  const ears = animal && earsOf(false);
  // 尖耳朵加帽子時，短髮露在帽緣下的碎髮也省掉
  const tufts = !(behindHat && covered && !['bob', 'long', 'wavy', 'curly'].includes(ids.hair));
  const over = <>
    {tufts && hair.front && <g transform={robot ? 'translate(0 -12)' : undefined}>{hair.front}</g>}
    {glasses(ids.glasses, skin, robot)}
    {behindHat && ears}
    {hat(ids.hat)}
    {ear(ids.ear)}
    {!behindHat && ears}
  </>;

  const long = t === 'shirt' || t === 'hoodie' || t === 'sweater' || t === 'jacket' || t === 'raincoat';
  const pants = t === 'overalls' || (ownBottom && ids.bottom === 'trousers');
  const shorts = ownBottom && ids.bottom === 'shorts';
  const skirted = t === 'dress' || (ownBottom && ids.bottom === 'skirt');

  // 背面：衣服只留後面看得到的部分
  let rear: {clothes: React.ReactNode; head: React.ReactNode; tail: React.ReactNode; item: React.ReactNode; over: boolean} | null = null;
  if (back) {
    const seam = line(`M${-hw + 8} ${W}Q0 ${W + 7} ${hw - 8} ${W}`, C.night, 3.5, 0.18);
    const clothes = <>
      {ownBottom && (ids.bottom === 'skirt' ? <path d={skirtD(hw, W, H + 16 + s)} fill={bot} /> : <><path d={body(H + 2)} fill={bot} />{line(`M0 ${H - 12}V${H + 1}`, C.night, 3.5, 0.3)}</>)}
      {t === 'dress' ? <><path d={body(W, hw - 6, hw - 4)} fill={top} /><path d={skirtD(hw - 2, W - 6, H + 20 + s)} fill={top} /><path d={`M${-hw + 3} ${W - 6}H${hw - 3}L${hw - 1} ${W + 5}H${-hw + 1}Z`} fill={onTop} /></>
        : t === 'overalls' ? <><path d={body(H - 6)} fill={top} /><path d={`M${-hw + 1} ${W - 4}H${hw - 1}Q${hw + 3} ${H + 2} ${hw - 14} ${H + 2}H${-hw + 14}Q${-hw - 3} ${H + 2} ${-hw + 1} ${W - 4}Z`} fill={bot} />{line(`M${-hw + 14} ${T + 6}L${hw - 18} ${W}M${hw - 14} ${T + 6}L${-hw + 18} ${W}`, bot, 11)}{line(`M0 ${H - 12}V${H + 1}`, C.night, 3.5, 0.3)}</>
        : <><path d={body(hem, t === 'raincoat' ? hw + 8 : hw)} fill={top} />
          {t === 'striped' ? <path d={[20, 40, 60].filter((y) => T + y + 9 < hem).map((y) => `M${-hw - (round ? 3 : 0)} ${T + y}Q0 ${T + y + 7} ${hw + (round ? 3 : 0)} ${T + y}V${T + y + 9}Q0 ${T + y + 16} ${-hw - (round ? 3 : 0)} ${T + y + 9}Z`).join('')} fill={onTop} />
            : t === 'aloha' ? <path d={[[-28, 34], [24, 24], [-4, 52], [30, 58], [-34, 66]].map(([x, y]) => o(x - 5, T + y, 5) + o(x + 5, T + y, 5) + o(x, T + y - 5, 5) + o(x, T + y + 5, 5)).join('')} fill={onTop} />
            : seam}</>}
      {(t === 'hoodie' || t === 'raincoat') && <><path d={`M${-hw + 12} ${T + 2}Q${-hw + 8} ${T + 46} 0 ${T + 50}Q${hw - 8} ${T + 46} ${hw - 12} ${T + 2}Z`} fill={top} />{shade(`M${-hw + 12} ${T + 2}Q${-hw + 8} ${T + 46} 0 ${T + 50}Q${hw - 8} ${T + 46} ${hw - 12} ${T + 2}Z`, 0.18)}</>}
      {ids.neck === 'camera' && line(`M${-hw + 12} ${T + 3}Q0 ${T + 20} ${hw - 12} ${T + 3}`, '#ffc862', 7)}
      {ids.neck === 'scarf' && <path d={`M${-hw + 8} ${T}Q0 ${T + 10} ${hw - 8} ${T}Q${hw} ${T + 18} ${hw - 14} ${T + 20}Q0 ${T + 36} ${-hw + 14} ${T + 20}Q${-hw} ${T + 18} ${-hw + 8} ${T}Z`} fill={scarf} />}
    </>;
    const head = <>
      {backHead(kind, skin)}
      {ids.hair !== 'none' && <g transform={robot ? 'translate(0 -12)' : undefined}>{backHair(ids.hair, hairColor, covered, rim)}</g>}
      {behindHat && earsOf(true)}
      {hat(ids.hat, true)}
      {ids.ear !== 'none' && <g transform="scale(-1 1)">{ear(ids.ear)}</g>}
      {animal && !behindHat && earsOf(true)}
    </>;
    const ty = H - 14;
    const rearTail = !animal ? null : kind === 'cat' ? <>{line(`M0 ${ty}C8 ${ty + 28} 46 ${ty + 22} 50 ${ty - 6}Q52 ${ty - 30} 70 ${ty - 36}`, C.night, 21, 0.2)}{line(`M0 ${ty}C8 ${ty + 28} 46 ${ty + 22} 50 ${ty - 6}Q52 ${ty - 30} 70 ${ty - 36}`, skin, 17)}</>
      : kind === 'fox' ? <><path d={`M-10 ${ty - 8}C-22 ${ty + 16} 10 ${ty + 40} 46 ${ty + 30}C82 ${ty + 20} 84 ${ty - 20} 66 ${ty - 40}C58 ${ty - 12} 22 ${ty - 26} -10 ${ty - 8}Z`} fill={skin} stroke={C.night} strokeOpacity={0.22} strokeWidth={3} /><path d={`M66 ${ty - 40}C78 ${ty - 26} 82 ${ty - 8} 74 ${ty + 8}L66 ${ty - 4}L58 ${ty + 2}Q52 ${ty - 20} 66 ${ty - 40}Z`} fill="#fff4e2" /></>
      : <><path d={o(0, ty, kind === 'rabbit' ? 20 : 16)} fill={kind === 'rabbit' ? '#fff8f0' : skin} stroke={C.night} strokeOpacity={0.2} strokeWidth={3} />{shade(o(3, ty + 6, 9), 0.1)}</>;
    let item = backItem;
    // 背在身上的東西要蓋在長髮外面；短髮時翅膀讓頭擋著
    const over = ids.back !== 'wings' || ['long', 'wavy', 'curly', 'twintails', 'bob'].includes(ids.hair);
    if (ids.back === 'backpack') item = <>{line(`M${-hw + 18} ${T + 24}Q${-hw + 14} ${T + 4} ${-hw + 30} ${T + 4}M${hw - 18} ${T + 24}Q${hw - 14} ${T + 4} ${hw - 30} ${T + 4}`, '#c97f2c', 9)}<rect x={-hw + 12} y={T + 16} width={hw * 2 - 24} height={H - T - 26} rx={22} fill="#e8a23e" /><rect x={-hw + 22} y={mid + 2} width={hw * 2 - 44} height={H - mid - 20} rx={10} fill="#c97f2c" />{light(o(-hw + 26, T + 30, 8), 0.35)}</>;
    else if (ids.back === 'wings') item = <><g transform={`translate(${hw - 18} 0)`}>{wing(-1)}</g><g transform={`translate(${18 - hw} 0)`}>{wing(1)}</g></>;
    else if (ids.back === 'cape') item = <>{backItem}{line(`M${-hw + 14} ${T + 8}Q0 ${T + 20} ${hw - 14} ${T + 8}`, C.night, 5, 0.3)}{line(`M-10 ${T + 26}Q-16 ${mid + 10} -20 ${H + s + 6}M14 ${T + 28}Q22 ${mid + 10} 26 ${H + s + 4}`, C.night, 4, 0.16)}</>;
    rear = {clothes, head, tail: rearTail, item, over};
  }
  return {b, skin, top, bot, robot, lower, upper, hood, neck, backItem, straps, tail, hairBack: hair.back, headShape, nose: nose(kind, skin), lips, marks, over, rear, long, pants, shorts, skirted};
};
type Still = ReturnType<typeof still>;

type P = [number, number];
const quad = (a: P, c: P, b: P) => `M${a[0]} ${a[1]}Q${c[0]} ${c[1]} ${b[0]} ${b[1]}`;
/** 曲線前面 t 的一段（袖子、褲管） */
const part1 = (a: P, c: P, b: P, t: number) => quad(a, [lerp(a[0], c[0], t), lerp(a[1], c[1], t)], [lerp(lerp(a[0], c[0], t), lerp(c[0], b[0], t), t), lerp(lerp(a[1], c[1], t), lerp(c[1], b[1], t), t)]);

const shoe = (id: string, x: number, y: number, dir: number, skin: string, lw: number) => {
  const w = lw / 23;
  return (
    <g transform={`translate(${x} ${y}) scale(${dir * w} ${w})`}>
      {id === 'boots' ? <><path d="M-13 -34H11V-18Q24 -17 24 -7V0H-15V-10Z" fill="#c0713f" /><path d="M-15 -5H24V0H-15Z" fill="#5d3328" /><rect x={-16} y={-38} width={30} height={10} rx={5} fill="#f0c48a" /></>
        : id === 'sandals' ? <><path d="M-14 -14Q2 -20 14 -13Q23 -9 20 -5H-14Z" fill={skin} /><rect x={-16} y={-6} width={39} height={7} rx={3.5} fill="#b9774a" />{line('M-8 -17Q0 -10 -2 -5M14 -13Q4 -12 -2 -5', '#3aa58f', 5)}</>
        : id === 'rainboots' ? <><path d="M-14 -36H11V-20Q25 -19 25 -8V-3Q25 1 21 1H-13Q-16 1 -16 -3Z" fill="#3f7fd6" /><rect x={-17} y={-40} width={31} height={9} rx={4.5} fill="#2f62ab" />{line('M-8 -28V-12', '#fff', 4, 0.5)}{line('M-15 -3H24', '#2b4f8a', 4)}</>
        : id === 'white' ? <><path d="M-15 -5V-14Q-12 -21 0 -19Q8 -12 16 -12Q24 -10 23 -3H-15Z" fill="#fdfcff" stroke="#9d97bd" strokeWidth={2.5} strokeLinejoin="round" /><path d="M-12 -6H20Q24 -6 24 -2Q24 2 20 2H-12Q-16 2 -16 -2Q-16 -6 -12 -6Z" fill="#d9d5ea" />{line('M-11 -11Q2 -7 16 -9', '#4f7fd0', 4)}</>
        : id === 'yellow' ? <><path d="M-15 -6V-18Q-9 -23 1 -20Q8 -12 16 -12Q24 -10 23 -4V-3H-15Z" fill="#ffc21f" /><path d="M12 -12Q24 -11 23 -3H11Z" fill="#fff8ea" /><path d="M-12 -6H20Q24 -6 24 -2Q24 2 20 2H-12Q-16 2 -16 -2Q-16 -6 -12 -6Z" fill="#fff8ea" />{line('M-4 -17L4 -12M2 -19L9 -13', '#8a5a2a', 2.5)}</>
        : <><path d="M-15 -6V-14Q-12 -21 0 -19Q8 -12 16 -12Q24 -10 23 -4V-3H-15Z" fill="#ef6a5a" /><path d="M-12 -7H20Q24 -7 24 -3Q24 1 20 1H-12Q-16 1 -16 -3Q-16 -7 -12 -7ZM-2 -16l8 -2 1 3 -8 2ZM2 -11l8 -3 1 3 -8 3Z" fill="#fff8ea" /></>}
    </g>
  );
};

const heldItem = (id: string, x: number, y: number, f: number, e: number) => {
  if (id === 'balloon') {
    const bx = x - lerp(58, 40, e) + Math.sin(f / 17) * 4, by = y - lerp(136, 92, e);
    return <>{line(`M${x} ${y}Q${x - 36} ${(y + by) / 2 + 20} ${bx} ${by + 40}`, '#8a7aa8', 2.5)}<path d={`M${bx} ${by + 36}C${bx - 44} ${by + 16} ${bx - 40} ${by - 40} ${bx} ${by - 40}C${bx + 40} ${by - 40} ${bx + 44} ${by + 16} ${bx} ${by + 36}L${bx + 7} ${by + 45}H${bx - 7}Z`} fill="#ff6b7d" />{light(`M${bx - 24} ${by - 8}Q${bx - 22} ${by - 30} ${bx - 2} ${by - 32}Q${bx - 18} ${by - 22} ${bx - 24} ${by - 8}Z`, 0.55)}</>;
  }
  if (id === 'book') return <g transform={`translate(${x - 4} ${y - 8}) rotate(-12)`}><rect x={-22} y={-26} width={42} height={50} rx={6} fill="#4a9d8f" /><path d="M16 -22h8v44h-8Z" fill="#fff4dc" /><rect x={-22} y={-26} width={9} height={50} rx={4} fill="#35786e" /><path d="M-7 -14H11V-4H-7Z" fill="#ffc862" /></g>;
  if (id === 'flag') return <g transform={`translate(${x} ${y}) rotate(${-24 + Math.sin(f / 6) * 4})`}>{line('M0 16V-84', '#c99a5e', 7)}<path d={`M-3 -82Q-24 ${-94 + Math.sin(f / 5) * 5} -54 -78V-48Q-28 ${-62 + Math.sin(f / 5) * 5} -3 -50Z`} fill="#ffc43d" /><path d={o(-27, -68, 8)} fill="#ff7d61" /><path d={o(0, -86, 6)} fill="#ff7d61" /></g>;
  if (id === 'notepad') return <g transform={`translate(${x - 6} ${y - 14}) rotate(-10)`}><rect x={-26} y={-30} width={52} height={62} rx={5} fill="#c98a4b" /><rect x={-22} y={-26} width={44} height={54} rx={3} fill="#fffaf0" />{line('M-14 -10H14M-14 0H14M-14 10H6', '#7f9bd1', 3.5)}{line('M-16 -36V-22M-5 -36V-22M6 -36V-22M17 -36V-22', '#4a4460', 4.5)}</g>;
  if (id === 'net') return <g transform={`translate(${x} ${y}) rotate(-34)`}>{line('M0 18V-80', '#c99a5e', 7)}<path d="M-25 -96Q-26 -50 0 -46Q18 -52 25 -96Z" fill="#bfe8d4" opacity={0.75} />{line('M-16 -88L4 -52M0 -86L14 -62M16 -88L-8 -54M0 -86L-18 -66', '#fff', 1.8, 0.9)}<ellipse cy={-96} rx={26} ry={16} fill="none" stroke="#4fae7c" strokeWidth={6} /></g>;
  return null;
};

/** 從後面看的鞋跟：[鞋面, 鞋底] */
const HEELS: Record<string, [string, string]> = {sneakers: ['#ef6a5a', '#fff8ea'], boots: ['#c0713f', '#5d3328'], sandals: ['', '#b9774a'], white: ['#fdfcff', '#b7b2d2'], yellow: ['#ffc21f', '#fff8ea'], rainboots: ['#3f7fd6', '#2b4f8a']};
const heel = (id: string, x: number, y: number, skin: string, w: number) => {
  const [upper, sole] = HEELS[id] ?? HEELS.sneakers, tall = id === 'boots' || id === 'rainboots' ? 34 : 17;
  return <><rect x={x - w / 2} y={y - tall} width={w} height={tall} rx={10} fill={upper || skin} stroke={C.night} strokeOpacity={0.25} strokeWidth={2.5} /><rect x={x - w / 2 - 1} y={y - 6} width={w + 2} height={8} rx={4} fill={sole} /></>;
};

/** 各手勢的手 [左手, 右手]；rest 是垂在身邊 */
const gestureHands = (pose: PersonGesture | 'talk', f: number, {hw, top: T, head, hs}: Build): [P, P] => {
  const rest: P = [-hw - 13, T + 68], far = Math.max(hw + 76, 126);
  switch (pose) {
    case 'talk': return [rest, [hw + 28, T + 42 - f * 14]];
    case 'hi': return [rest, f ? [far - 18, head - 62] : [far + 8, head - 36]];
    case 'high': return [rest, [far - 4, head - 66]];
    case 'cheer': return [[-far, head - 56], [far, head - 56]];
    case 'scratch': return [rest, [62 * hs, head - 48 * hs]];
    case 'clap': return f ? [[10, T + 36], [30, T + 34]] : [[-20, T + 46], [56, T + 26]];
    case 'reach': return [rest, [hw + 66, T + 30 - f * 20]];
    case 'open': return [[hw + 46, T + 84], [hw + 72, T - 34]];
    case 'hold': return [rest, [hw + 34, T + 74]];
    case 'tickle': return f ? [[hw + 8, T + 18], [hw + 40, T + 42]] : [[hw + 22, T + 48], [hw + 28, T + 14]];
    case 'self': return [[hw * 0.7, T + 30], [-hw * 0.7, T + 42]];
    case 'laugh': return [[-24, T + 56 + f * 6], [26, T + 56 + f * 6]];
  }
};

/** 往前伸的那隻手離腳底中點多遠：面向右、尚未縮放 */
export const handAt = (look: LookData, pose: 'high' | 'hold' | 'reach', frame = 0): {x: number; y: number} => {
  const [x, y] = gestureHands(pose, frame % 2 ? 1 : 0, BUILDS[clean(look).build])[1];
  return {x, y};
};
/** 畫手要用的體型與膚色 */
export const handLook = (look: LookData): {build: string; skin: string} => {
  const ids = clean(look);
  return {build: ids.build, skin: part('skin', ids.skin).hex!};
};
/** 身體最寬處，不含手臂，尚未縮放 */
export const bodyWidth = (look: LookData): number => BUILDS[clean(look).build].hw * 2;

/** 把人物畫成圖片時要留的範圍，以腳底中點為原點：任何部件與姿勢都不會被切掉（用 looks/sheet.sh box 量過） */
export const PERSON_ROOM = {left: 230, right: 175, top: 380, bottom: 50};

/** 把整張圖的 fill／stroke 換色；keep 裡的節點（眼睛、螢幕臉的光）原樣留著，黑色影子也不動 */
const paint = (node: React.ReactNode, tint: (hex: string) => string, keep: Set<React.ReactNode>): React.ReactNode => {
  if (Array.isArray(node)) return node.map((n) => paint(n, tint, keep));
  if (keep.has(node) || !React.isValidElement<Record<string, unknown>>(node)) return node;
  const next: Record<string, unknown> = {};
  for (const key of ['fill', 'stroke']) {
    const v = node.props[key];
    if (typeof v === 'string' && v[0] === '#' && v !== '#000') next[key] = tint(v.length === 4 ? '#' + v[1] + v[1] + v[2] + v[2] + v[3] + v[3] : v);
  }
  const children = node.props.children as React.ReactNode;
  if (children === undefined) return React.cloneElement(node, next);
  return Array.isArray(children) ? React.cloneElement(node, next, ...children.map((n) => paint(n, tint, keep))) : React.cloneElement(node, next, paint(children, tint, keep));
};

export const Person: React.FC<PersonProps> = ({look, x = 0, y = 0, scale: s = 1, time = 0, pose = 'stand', step, excited = 0, flip, eyeOpen, shadow = true, frame = 0, tint, carries = false}) => {
  const back = pose === 'away' || pose === 'awaysit', chair = pose === 'chair', sleep = pose === 'sleep';
  const onGround = pose === 'ground' || sleep || pose === 'awaysit', seated = chair || onGround;
  const drop = chair ? 2 : onGround ? 4 : 20;
  const [ids, k] = useMemo((): [Ids, Still] => { const known = clean(look); return [known, still(known, drop, back)]; }, [look, drop, back]);
  const {b, skin} = k, {hw, top: T, hip: H, lw} = b;
  const gesture = (GESTURES as readonly string[]).includes(pose) ? (pose as PersonGesture) : null;
  const act = pose === 'talk' ? 'talk' as const : gesture, two = frame % 2 ? 1 : 0;
  const lifted = gesture === 'hi' || gesture === 'high' || gesture === 'cheer' || gesture === 'scratch';
  const dy = seated ? seatShift(b, chair) : 0;
  const f = toFrame(time), walk = pose === 'walk', watch = pose === 'watch', sit = pose === 'sit', e = watch ? clamp01(excited) : 0;
  const u = step ?? f / MOTION.aiWalk.cycleFrames, A = AI_STRIDE / 4;
  const open = sleep ? 0 : eyeOpen !== undefined ? clamp01(eyeOpen) : f !== 0 && f % 70 < 4 ? 0 : 1;
  const eyeKind = pose === 'laugh' ? 'laugh' : ids.eyes;
  const eyeNodes = useMemo(() => eyes(eyeKind, open, skin, k.robot), [k, eyeKind, open]);
  const quiet = ids.mouth === 'calm' ? 'calm' : 'smile';
  const mouthKind = sleep ? 'calm' : pose === 'laugh' ? 'grin' : pose === 'talk' ? (two ? 'talk' : quiet) : ids.mouth;
  const lips = useMemo(() => k.lips(mouthKind), [k, mouthKind]);
  // 步伐與 AiWalker 相同，配合 AI_STRIDE 前進時腳不打滑
  const foot = (i: number) => {
    if (!walk) return {dx: 0, up: 0, r: 0};
    const c = (((u + i * 0.5) % 1) + 1) % 1, q = c * 2;
    return c < 0.5 ? {dx: lerp(-A, A, q), up: MOTION.aiWalk.footLift * Math.sin(Math.PI * q), r: lerp(16, -12, q)} : {dx: lerp(A, -A, q - 1), up: 0, r: 0};
  };
  const hop = e * Math.abs(Math.sin(f / 5)) * 14, bob = walk ? 5 * Math.abs(Math.sin(u * Math.PI * 2)) : 0, sway = Math.sin(f / 9) * 3;

  const leg = (i: number) => {
    const {dx, up, r} = foot(i), side = i ? 1 : -1, hx = side * b.leg;
    let a: P, c: P, fx: number, fy: number, tip = r, dir = walk || i ? 1 : -1;
    if (chair) { a = [hx * 0.8, -42]; c = [hx + 14, -30]; fx = hx + 6; fy = 38; dir = 1; }
    else if (onGround) { a = [i ? b.leg * 0.6 : -b.leg * 0.6, -19]; c = i ? [hw * 0.8 + 8, -48] : [hw * 0.4 + 6, -32]; fx = hw + (i ? 46 : 22); fy = i ? -10 : 0; tip = -22; dir = 1; }
    else if (sit) { fx = hx * 1.5; fy = H + 14; a = [hx, H - 8]; c = [hx * 1.8, H - 6]; }
    else {
      // 走路時遠側的腳踩得高一點、近側的腳抬得高一點，交錯時才不會疊成一隻（只動高度和固定位移，腳不打滑）
      fx = walk ? hx * 0.45 + dx : hx; fy = walk ? (i ? -up - 5 : -up * 1.7) : -up;
      a = [hx * (walk ? 0.7 : 1), H - 8 - bob]; c = [(hx + fx) / 2 + (walk ? 5 + up * 0.7 : 0), (H + fy) / 2 - 4];
    }
    const end: P = [fx, fy - 12];
    const d = quad(a, c, end), far = (hex: string) => (i ? darken(hex, 0.16) : hex);
    const boot = shoe(ids.shoes, fx, fy, dir, skin, lw);
    return (
      <React.Fragment key={i}>
        {seated && line(d, C.night, lw + 6, onGround ? 0.3 : 0.18)}
        {line(d, far(k.pants ? k.bot : skin), lw)}
        {k.shorts && line(part1(a, c, end, seated ? 0.5 : 0.3), far(k.bot), lw + 5)}
        {tip ? <g transform={`rotate(${tip} ${fx} ${fy - 8})`}>{boot}</g> : boot}
      </React.Fragment>
    );
  };

  // 做手勢時手上的東西先收起來
  const held = (carries || ids.hand !== 'none') && !gesture;
  const grip = gripAt(b, chair ? 'chair' : onGround ? 'ground' : walk ? 'walk' : 'stand', u);
  const sh = T + 24 - bob;
  // 手：i=0 靠近觀眾、i=1 靠遠側
  const handAt = (i: number): P => {
    const d = i ? 1 : -1, side = hw + 13;
    if (act && !(held && i === 0)) return gestureHands(act, two, b)[i];
    if (held && i === 0 && seated) return [grip[0], grip[1] - dy];
    if (held && i === 0) return [lerp(grip[0], -hw - 70, e), lerp(grip[1], T - 46 + Math.sin(f / 4) * 8, e)];
    // 坐椅子手放腿上；坐地上一手撐地、一手搭膝蓋；睡著兩手放鬆
    if (chair) return [d * (b.leg + 10), H - 4];
    if (sleep) return [i ? 20 : -16, H - 10];
    if (pose === 'ground') return i ? [hw * 0.7 + 8, H - 30] : [-hw - 16, H - 6];
    if (walk) return [(i ? hw - 16 : -hw + 26) - foot(i).dx * 1.15, T + 66 - bob - Math.abs(foot(i).dx) * 0.25];
    if (sit) return [d * (hw - 12), T + 70];
    if (watch) return [lerp(d * 15, d * Math.max(hw + 78, 128), e), lerp(T + 58, b.head - 50 + Math.sin(f / 4 + i) * 8, e)];
    return [d * side, T + 67 + sway * 0.4];
  };
  const arm = (i: number) => {
    const d = i ? 1 : -1, end = handAt(i);
    // 往前伸的手勢當作身體略轉向右：左手從胸前出來，不必橫過整個身體
    const turned = !i && (gesture === 'open' || gesture === 'tickle');
    const a: P = [walk ? (i ? hw - 18 : -hw + 24) : turned ? -hw * 0.2 : d * (hw - 8), turned ? sh + 8 : sh];
    const mx = (a[0] + end[0]) / 2, my = (sh + end[1]) / 2;
    const c: P = gesture === 'scratch' && i ? [hw + 100, b.head + 36] : act && !(held && i === 0) ? (lifted && !(gesture !== 'cheer' && !i) ? [mx + d * 26, my + 10] : [mx + (act === 'self' ? 0 : d * 4), my + (act === 'self' ? 30 : 18)])
      : [mx + (watch ? d * lerp(28, 30, e) : walk ? -7 : d * 9), my + 4];
    const path = quad(a, c, end), sleeve = k.long ? part1(a, c, end, 0.88) : part1(a, c, end, 0.46), w = lw - 3;
    return (
      <React.Fragment key={'a' + i}>
        {act && !lifted && !(held && i === 0) && line(path, C.night, w + 9, 0.2)}
        {line(path, skin, w)}
        {line(sleeve, i ? darken(k.top, 0.18) : darken(k.top, 0.07), w + 4)}
        {i === 0 && held && heldItem(ids.hand, end[0], end[1], f, e)}
        <path d={o(end[0], end[1], handSize(b))} fill={skin} />
      </React.Fragment>
    );
  };

  const raised = watch && e > 0.05;
  const nod = pose === 'laugh' ? two * 5 : sleep ? 8 : 0;
  const tilt = sleep ? 13 : pose === 'laugh' ? (two ? -7 : -3) : act ? 3 : walk ? Math.sin(u * Math.PI * 2) * 2 : watch ? -4 + Math.sin(f / 20) * 2 : 0;
  const headAt = `translate(${walk ? 5 : sleep ? 5 : 0} ${b.head + sway - bob * 1.3 + nod}) rotate(${tilt}) scale(${b.hs})`;
  const look1 = walk || sit || act || chair || pose === 'ground' ? 5 : 0, lookUp = watch ? -4 : 0;
  const hemSway = walk && k.skirted ? Math.sin(u * Math.PI * 2) * 3.5 : 0;
  // 沒有位移時不多包一層
  const move = (t: string | false, child: React.ReactNode) => (t ? <g transform={t}>{child}</g> : child);
  const bobbed = (child: React.ReactNode) => move(!!bob && `translate(0 ${-bob})`, child);
  const sat = (child: React.ReactNode) => move(!!dy && `translate(0 ${dy})`, child);
  const ground = !shadow || sit ? null : <ellipse cx={onGround && !back ? 22 : 0} cy={chair ? 40 : 1} rx={onGround ? hw + (back ? 30 : 56) : hw + 14 - hop} ry={onGround ? 11 : 9} fill="#000" opacity={0.22} />;
  let figure: React.ReactNode;
  if (k.rear) {
    const rear = k.rear, legs = [1, 0].map((i) => {
      const side = i ? 1 : -1, x = side * b.leg, color = k.pants ? k.bot : skin;
      // 坐著時只看得到往前伸的小腿和鞋跟，從身體兩旁露出來
      if (seated) return <React.Fragment key={i}>{line(`M${side * (hw - 20)} -18Q${side * (hw + 4)} -28 ${side * (hw + 16)} -14`, i ? darken(color, 0.16) : color, lw)}{heel(ids.shoes, side * (hw + 18), -3, skin, lw + 8)}</React.Fragment>;
      return <React.Fragment key={i}>{line(`M${x} ${H - 8}L${x} -12`, i ? darken(color, 0.16) : color, lw)}{k.shorts && line(`M${x} ${H - 8}L${x} ${H * 0.72}`, k.bot, lw + 5)}{heel(ids.shoes, x, 0, skin, lw + 9)}</React.Fragment>;
    });
    figure = <>
      {legs}
      {sat(<>
        {arm(1)}{arm(0)}
        {rear.clothes}
        {!rear.over && rear.item}
        <g transform={`translate(0 ${b.head + sway}) scale(${b.hs})`}>{rear.head}</g>
        {rear.over && rear.item}
        {rear.tail && <g transform={seated ? 'translate(0 -18)' : `rotate(${Math.sin(f / 8) * 4} 0 ${H - 14})`}>{rear.tail}</g>}
      </>)}
    </>;
  } else {
    const legs = [1, 0].map(leg);
    // 穿裙子坐著：腿從裙子底下伸出來
    const under = !sit && (!seated || k.skirted);
    const head = <g transform={headAt}>
      {k.headShape}
      {move(!!(look1 || lookUp) && `translate(${look1} ${lookUp})`, <>{eyeNodes}{k.nose}{lips}{k.marks}</>)}
      {k.over}
    </g>;
    figure = <>
      {sat(<>
        {k.backItem && bobbed(k.backItem)}
        {k.tail && <g transform={seated ? `translate(0 ${ids.kind === 'fox' ? -14 : -4})` : `translate(0 ${-bob}) rotate(${Math.sin(f / 8) * 4} ${-hw + 12} ${H - 16})`}>{k.tail}</g>}
        {k.hairBack && <g transform={headAt}>{k.hairBack}</g>}
        {k.hood && bobbed(k.hood)}
      </>)}
      {walk && arm(1)}
      {under && legs}
      {sat(<>
        {bobbed(<>
          {move(!!hemSway && `rotate(${hemSway} 0 ${H - 26})`, <>{k.lower}{k.upper}</>)}
          {k.straps}
          {k.neck}
        </>)}
      </>)}
      {!under && legs}
      {sat(<>
        {!walk && !raised && !lifted && arm(1)}{!raised && !(gesture === 'cheer') && arm(0)}
        {head}
        {raised && [1, 0].map(arm)}
        {lifted && arm(1)}{gesture === 'cheer' && arm(0)}
        {gesture === 'clap' && two === 1 && line(`M42 ${T + 20}l8 -10M48 ${T + 34}l13 -2M26 ${T + 14}l1 -11`, C.coral, 4.5)}
        {gesture === 'tickle' && line(`M${hw + 56} ${T + 10 + two * 8}q8 6 0 12q-8 6 0 12M${hw + 50} ${T + 46 - two * 6}l12 6`, C.coral, 4)}
      </>)}
    </>;
  }
  const tree = <g transform={`translate(${x} ${y}) scale(${flip ? -s : s} ${s})`}>
    {ground}
    {move(!!hop && `translate(0 ${-hop})`, figure)}
  </g>;
  return tint ? <>{paint(tree, tint, new Set<React.ReactNode>(k.robot ? [eyeNodes, lips] : [eyeNodes]))}</> : tree;
};
