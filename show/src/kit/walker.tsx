import React from 'react';
import {C, MOTION} from './tokens';
import {clamp01, lerp, toFrame} from './util';
import {AiHead, Sweat} from './characters';
import type {AiColors} from './characters';

/** walk 走路、stand 站著、watch 觀戰（搭配 excited 舉手歡呼）、sit 坐船（不畫腿）、happy 開心跳躍、sad 失望垂頭、rest 坐在地上休息、sleep 坐著打瞌睡（螢幕變暗，離線的 AI 用）、talk 講話（比手勢，螢幕上的嘴巴開合） */
export type AiWalkerPose = 'walk' | 'stand' | 'watch' | 'sit' | 'happy' | 'sad' | 'rest' | 'sleep' | 'talk';
export const AI_WALKER_POSES: AiWalkerPose[] = ['walk', 'stand', 'watch', 'sit', 'happy', 'sad', 'rest', 'sleep', 'talk'];
export type AiAccessory = 'captain' | 'straw' | 'headphones' | 'scarf' | 'backpack' | 'flag' | 'glasses';
export const AI_ACCESSORIES: AiAccessory[] = ['captain', 'straw', 'headphones', 'scarf', 'backpack', 'flag', 'glasses'];
export const ACCESSORY_COLORS: Record<AiAccessory, string> = {captain: C.plum, straw: C.coral, headphones: C.octo, scarf: C.coral, backpack: C.mint, flag: C.gold, glasses: C.gold};
/** 走完一個循環（左右各一步）前進的距離，scale=1 時的單位。step = 走過的距離 / (AI_STRIDE * scale) 時腳不會打滑 */
export const AI_STRIDE = MOTION.aiWalk.stride;

export type AiWalkerProps = AiColors & {
  /** 腳底中央的地面 */ x?: number; y?: number; scale?: number; time?: number; pose?: AiWalkerPose;
  /** 走了幾個循環；不給就照 time 自動走，每 20 影格（0.667 秒）一個循環 */ step?: number;
  /** 觀戰的興奮程度 0~1：0 雙手交握，1 舉手跳動 */ excited?: number;
  /** 開心、失望的程度 0~1，預設 1；從 0 補間到 1 就能由站姿順順轉過去 */ emote?: number; /** 打瞌睡時頭上的 Zzz，預設顯示 */ zzz?: boolean;
  /** 面向左；螢幕上的字仍是正的 */ flip?: boolean; /** 外層已經左右翻轉時設 true，讓螢幕上的字保持正向 */ mirrored?: boolean;
  /** 視線 -1~1（往角色面向的方向為正） */ look?: [number, number]; label?: string; eyeOpen?: number; /** 腳下影子 */ shadow?: boolean;
  /** 配件，可同時戴多個 */ accessories?: AiAccessory[]; accessoryColors?: Partial<Record<AiAccessory, string>>;
  /** 自訂頭部配件，原點在頭中心，頭的範圍 x -78~78、y -62~54 */ headExtra?: React.ReactNode;
  footColor?: string;
  /** 手的位置 [靠近觀眾, 遠側]，給了就取代姿勢本身的手；角色面向右 */ hands?: [[number, number], [number, number]];
};

const Limb: React.FC<{d: string; w: number; color: string; dark?: number}> = ({d, w, color, dark = 0}) => <g fill="none" strokeWidth={w} strokeLinecap="round" strokeLinejoin="round"><path d={d} stroke={color} />{dark > 0 && <path d={d} stroke={C.night} opacity={dark} />}</g>;

const Captain: React.FC<{c: string}> = ({c}) => <g transform="translate(0 -9)"><path d="M-54 -66Q-84 -104 -46 -114Q0 -126 46 -114Q84 -104 54 -66Z" fill={C.cream} /><rect x={-56} y={-82} width={112} height={22} rx={8} fill={c} /><path d="M-48 -62H48Q66 -44 40 -46H-40Q-66 -44 -48 -62Z" fill={C.ink} /><circle cy={-88} r={12} fill={C.gold} /></g>;
const Straw: React.FC<{c: string}> = ({c}) => <g><path d="M-52 -62Q-52 -116 0 -116Q52 -116 52 -62Z" fill="#f3d08a" /><path d="M-52 -76H52V-60H-52Z" fill={c} /><rect x={-104} y={-68} width={208} height={18} rx={9} fill="#e2b878" /></g>;
const Headphones: React.FC<{c: string}> = ({c}) => <g><path d="M-80 0V-22A80 66 0 0 1 80 -22V0" fill="none" stroke={c} strokeWidth={13} strokeLinecap="round" />{[-94, 68].map((q) => <g key={q}><rect x={q} y={-30} width={26} height={54} rx={12} fill={c} /><rect x={q + (q < 0 ? 0 : 14)} y={-20} width={12} height={34} rx={6} fill={C.night} opacity={0.18} /></g>)}</g>;

/** 戴在頭上的配件（船長帽、草帽、耳機），原點在頭中心；AI 與化身共用 */
export const HeadWear: React.FC<{accessories?: AiAccessory[]; colors?: Partial<Record<AiAccessory, string>>}> = ({accessories = [], colors}) => { const c = (k: AiAccessory) => colors?.[k] ?? ACCESSORY_COLORS[k]; return <>{accessories.includes('headphones') && <Headphones c={c('headphones')} />}{accessories.includes('straw') && <Straw c={c('straw')} />}{accessories.includes('captain') && <Captain c={c('captain')} />}</>; };
const Spark: React.FC<{x: number; y: number; s: number}> = ({x, y, s}) => <path transform={`translate(${x} ${y}) scale(${s})`} d="M0 -16Q2 -2 16 0Q2 2 0 16Q-2 2 -16 0Q-2 -2 0 -16Z" fill={C.gold} />;

/** 會走路的 AI：頭與身體沿用影片裡的 AiCharacter，補上腿、手臂與配件。不是發條化身 */
export const AiWalker: React.FC<AiWalkerProps> = ({x = 0, y = 0, scale: s = 1, time = 0, pose = 'stand', step, excited = 0, emote = 1, zzz = true, flip, mirrored, look, label, eyeOpen, shadow = true, accessories = [], accessoryColors, headExtra, bodyColor = C.lilac, handColor = C.cream, footColor = '#3b335c', shellColor, screenColor, eyeColor, labelColor, glassesColor, hands}) => {
  const f = toFrame(time), walk = pose === 'walk', watch = pose === 'watch', sit = pose === 'sit', e = watch ? clamp01(excited) : 0, joy = pose === 'happy' ? clamp01(emote) : 0, sad = pose === 'sad' ? clamp01(emote) : 0, sleep = pose === 'sleep', seated = sleep || pose === 'rest', talk = pose === 'talk';
  const u = step ?? f / MOTION.aiWalk.cycleFrames, A = AI_STRIDE / 4;
  const has = (k: AiAccessory) => accessories.includes(k), col = (k: AiAccessory) => accessoryColors?.[k] ?? ACCESSORY_COLORS[k];
  // 腳：前半循環抬腳往前擺，後半循環貼地等速後退（所以配合 AI_STRIDE 前進時不會打滑）
  const foot = (i: number) => {
    if (!walk) return {dx: 0, up: 0, r: 0};
    const c = (((u + i * 0.5) % 1) + 1) % 1, q = c * 2;
    return c < 0.5 ? {dx: lerp(-A, A, q), up: MOTION.aiWalk.footLift * Math.sin(Math.PI * q), r: lerp(16, -12, q)} : {dx: lerp(A, -A, q - 1), up: 0, r: 0};
  };
  const hop = e * Math.abs(Math.sin(f / 5)) * 14 + joy * Math.abs(Math.sin((f * Math.PI) / MOTION.aiEmote.happyHopFrames)) * 24, bob = walk ? 5 * Math.abs(Math.sin(u * Math.PI * 2)) : seated ? -34 : 0, sway = Math.sin(f / (sleep ? 22 : sad || seated ? 16 : 9)) * 3 * (1 - sad * 0.5);
  const leg = (i: number) => { if (seated) return <g key={i}><Limb d={`M${i ? 26 : 0} -18Q${i ? 62 : 44} ${i ? -38 : -30} ${i ? 98 : 80} -13`} w={22} color={bodyColor} dark={i ? 0.34 : 0.2} /><rect x={i ? 92 : 74} y={-36} width={18} height={36} rx={9} fill={footColor} /></g>; const {dx, up, r} = foot(i), hx = i ? 20 : -20, fx = hx * (walk ? 0.55 : 1 + joy * 0.5 - sad * 0.25) + dx, fy = -up; return (
    <g key={i}><Limb d={`M${hx * (walk ? 0.7 : 1)} ${-50 - bob}Q${(hx + fx) / 2 + (walk ? 5 + up * 0.7 : 0)} ${-30 + fy / 2} ${fx} ${fy - 12}`} w={22} color={bodyColor} dark={i ? 0.34 : 0.2} />
      <rect x={fx - 15} y={fy - 17} width={36} height={18} rx={9} fill={footColor} transform={`rotate(${r} ${fx} ${fy - 8})`} /></g>); };
  // 手：i=0 靠近觀眾、i=1 靠遠側
  const hand = (i: number): [number, number] => {
    const d = i ? 1 : -1;
    if (hands) return hands[i];
    if (walk) return [(i ? 30 : -22) - foot(i).dx * 1.15, -80 - bob - Math.abs(foot(i).dx) * 0.25];
    if (sit) return i ? [52, -74] : [-34, -72];
    if (watch) return [lerp(d * 15, d * 102, e), lerp(-86, -196 + Math.sin(f / 4 + i) * 8, e)];
    if (seated) return sleep ? [i ? 42 : 20, -32 + sway * 0.3] : i ? [70, -40] : [50, -36];
    if (talk) return i ? [90 + Math.sin(f / 6) * 9, -136 + Math.sin(f / 4.5) * 15] : [-60, -88 + Math.sin(f / 7) * 9];
    if (joy) return [lerp(d * 62, d * (98 + Math.sin(f / 4) * 8), joy), lerp(-76, -192 + Math.sin(f / 4 + i * 2) * 10, joy)];
    if (sad) return [lerp(d * 62, d * 46 + 8, sad), lerp(-76, -52, sad) + sway * 0.4];
    return [d * 62, -76 + sway * 0.4];
  };
  const arm = (i: number) => { const [hx, hy] = hand(i), sx = walk ? (i ? 32 : -24) : i ? 42 : -42, mx = (sx + hx) / 2 + (watch ? (i ? 1 : -1) * lerp(30, 14, e) : joy ? (i ? 1 : -1) * lerp(8, 16, joy) : walk ? -7 : (i ? 1 : -1) * 8), my = (-118 + hy) / 2 + 6; return (
    <g key={'a' + i}>{i === 1 && has('flag') && <g transform={`translate(${hx} ${hy}) rotate(${(watch ? lerp(24, 6, e) : 14) + Math.sin(f / 6) * 5})`}><path d="M0 14V-92" stroke="#e2b878" strokeWidth={7} strokeLinecap="round" /><path d={`M3 -92Q30 ${-104 + Math.sin(f / 5) * 5} 62 -90V-52Q30 ${-64 + Math.sin(f / 5) * 5} 3 -52Z`} fill={col('flag')} /><circle cx={24} cy={-76} r={8} fill={C.ink} /><circle cx={42} cy={-72} r={8} fill={C.cream} /></g>}
      <Limb d={`M${sx} ${-118 - bob}Q${mx} ${my} ${hx} ${hy}`} w={20} color={bodyColor} dark={i && walk ? 0.3 : 0.13} /><circle cx={hx} cy={hy} r={15} fill={handColor} /></g>); };
  const lk = look ?? (walk || sit ? [0.8, 0] : watch ? [0.6, -0.9] : joy ? [0, -0.4] : sad ? [0.4, 0.6] : talk ? [0.4, 0] : seated ? [0.3, 0.2] : [0, 0]), un = !!flip !== !!mirrored ? -1 : 1;
  const raised = (watch && e > 0.05) || joy > 0.05, mood = joy > 0.5 ? 'happy' : sad > 0.5 ? 'sad' : talk ? 'talk' : sleep ? 'sleep' : 'ok';
  return (
    <g transform={`translate(${x} ${y}) scale(${flip ? -s : s} ${s})`}>
      {shadow && !sit && <ellipse cx={seated ? 24 : 0} cy={1} rx={(seated ? 92 : 62) - hop} ry={9} fill="#000" opacity={0.22} />}
      <g transform={`translate(0 ${-hop})`}>
        {!sit && [1, 0].map(leg)}
        {has('backpack') && <g transform={`translate(0 ${-bob})`}><rect x={-84} y={-136} width={58} height={78} rx={20} fill={col('backpack')} /><rect x={-84} y={-98} width={40} height={32} rx={10} fill={C.night} opacity={0.18} /></g>}
        {walk && arm(1)}
        <rect x={-52} y={-144 - bob} width={104} height={104} rx={34} fill={bodyColor} />
        {has('backpack') && <path d={`M-28 ${-142 - bob}Q-6 ${-112 - bob} -30 ${-78 - bob}`} fill="none" stroke={col('backpack')} strokeWidth={10} strokeLinecap="round" />}
        {has('scarf') && <g transform={`translate(0 ${-bob})`}><path d={`M-34 -134Q-66 ${-128 + Math.sin(f / 5) * 5} -92 ${-116 + Math.sin(f / 5 + 1) * 8}L-86 ${-94 + Math.sin(f / 5 + 1) * 8}Q-58 -106 -28 -120Z`} fill={col('scarf')} /><path d={`M-34 -134Q-66 ${-128 + Math.sin(f / 5) * 5} -92 ${-116 + Math.sin(f / 5 + 1) * 8}L-86 ${-94 + Math.sin(f / 5 + 1) * 8}Q-58 -106 -28 -120Z`} fill={C.night} opacity={0.15} /><rect x={-50} y={-150} width={100} height={30} rx={15} fill={col('scarf')} /></g>}
        {!walk && !raised && arm(1)}{!raised && arm(0)}
        <g transform={`translate(${walk ? 5 : sad * 10} ${-202 + sway - bob * 1.3 + sad * 15}) rotate(${joy ? Math.sin((f * Math.PI) / MOTION.aiEmote.happyHopFrames) * 5 * joy : sad ? 11 * sad : sleep ? 10 + sway * 0.8 : talk ? Math.sin(f / 8) * 3 : walk ? Math.sin(u * Math.PI * 2) * 2 : watch ? -4 + Math.sin(f / 20) * 2 : 0}) scale(${un} 1)`}>
          <AiHead mood={mood} glasses={has('glasses')} label={label} time={time} eyeOpen={eyeOpen} look={[lk[0] * un, lk[1]]} shellColor={shellColor} screenColor={screenColor} eyeColor={eyeColor} labelColor={labelColor} glassesColor={glassesColor ?? col('glasses')} />
          <HeadWear accessories={accessories} colors={accessoryColors} />{headExtra}
        </g>
        {raised && [1, 0].map(arm)}
      </g>
      {sad > 0.5 && <Sweat x={84} y={-196 + ((f % MOTION.aiEmote.tearFrames) / MOTION.aiEmote.tearFrames) * 60} time={0.16} o={sad * Math.min(1, 2 - (2 * (f % MOTION.aiEmote.tearFrames)) / MOTION.aiEmote.tearFrames)} />}
      {sleep && zzz && <g transform={`scale(${un} 1)`} fill="none" stroke={C.cream} strokeLinecap="round" strokeLinejoin="round">{[0, 1, 2].map((i) => { const q = (f / MOTION.aiEmote.zzzFrames + i / 3 + 0.12) % 1, z = 6 + q * 8; return <path key={i} transform={`translate(${un * (74 + q * 44 + Math.sin(q * 7) * 6)} ${-200 - q * 112})`} d={`M${-z} ${-z}H${z}L${-z} ${z}H${z}`} strokeWidth={4 + q * 3} opacity={Math.min(1, q * 5, (1 - q) * 4)} />; })}</g>}
      {joy > 0.5 && [[-122, -262, 0], [124, -272, 2], [104, -120, 4]].map(([a, b, q]) => <Spark key={q} x={a} y={b} s={joy * (0.75 + 0.35 * Math.sin(f / 6 + q))} />)}
    </g>
  );
};
