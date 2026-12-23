import React from 'react';
import {C} from './tokens';
import {G, T, lerp, rnd, toFrame} from './util';

export type OctopusProps = {
  /** 腳底中央 */ x?: number; y?: number; /** 顯示寬度（圖形本身是 64×64） */ size?: number; time?: number;
  /** 視線，-1~1 */ look?: [number, number]; /** 離地高度 */ hop?: number; /** 傾斜角度 */ tilt?: number;
  /** 眼睛張開程度 0~1；不給就自動眨眼 */ eyeOpen?: number;
  bodyColor?: string; headphoneColor?: string; eyeColor?: string; blushColor?: string;
};
/** 官方小章魚：形狀逐一取自官方圖示，只加動作（浮動、眨眼、轉視線、短腳擺動） */
export const Octopus: React.FC<OctopusProps> = ({x = 0, y = 0, size = 64, time = 0, look = [0, 0], hop = 0, tilt = 0, eyeOpen, bodyColor = C.octo, headphoneColor = C.lilac, eyeColor = C.ink, blushColor = '#d8667b'}) => {
  const f = toFrame(time);
  const bob = Math.sin(f / 13) * 0.7;
  const sq = 1 + Math.sin(f / 13) * 0.012;
  const bl = eyeOpen !== undefined ? Math.max(0.12, eyeOpen) : f === 0 ? 1 : f % 97 < 5 ? 0.12 : f % 211 < 5 ? 0.12 : 1;
  const leg = (i: number) => Math.sin(f / 7 + i * 1.5) * 0.7;
  const k = size / 64;
  return (
    <g transform={`translate(${x} ${y - hop}) rotate(${tilt}) scale(${k / sq} ${k * sq}) translate(-32 ${-59.5 + bob * 0.4})`}>
      <path fill="none" stroke={headphoneColor} strokeWidth={4.6} strokeLinecap="round" d="M7.4 35V30A24.6 24.6 0 0 1 56.6 30V35" />
      <rect x={19} y={43} width={26} height={12} fill={bodyColor} />
      {[[19.3, 51], [27.8, 54.6], [36.2, 54.6], [44.7, 51]].map(([a, b], i) => <circle key={i} cx={a + leg(i) * 0.35} cy={b + leg(i) * 0.5} r={4.9} fill={bodyColor} />)}
      <path fill={bodyColor} d="M12 30a20 20 0 1 0 40 0a20 20 0 1 0 -40 0Z" />
      <g transform={`translate(${look[0] * 2.2} ${look[1] * 1.8})`}>
        <ellipse cx={23.82} cy={34.09} rx={2.18} ry={2.91 * bl} fill={eyeColor} />
        <ellipse cx={40.18} cy={34.09} rx={2.18} ry={2.91 * bl} fill={eyeColor} />
      </g>
      <path fill="none" stroke={blushColor} strokeWidth={1.18} strokeLinecap="round" d="M21.32 39.45L20.68 42.55M23.59 39.45L22.95 42.55M25.86 39.45L25.23 42.55M38.77 39.45L38.14 42.55M41.05 39.45L40.41 42.55M43.32 39.45L42.68 42.55" />
      {[2.4, 52].map((q) => <g key={q}><rect x={q} y={24.5} width={9.6} height={17} rx={4.6} fill={headphoneColor} /><rect x={q + 2.3} y={27.6} width={5} height={10.8} rx={2.5} fill="#1d3a55" opacity={0.2} /></g>)}
    </g>
  );
};

export type TentacleProps = {/** 起點與終點，和外層同座標 */ from: [number, number]; to: [number, number]; /** 伸出比例 0~1（超過 1 會回彈） */ progress: number; time?: number; /** 彎曲程度與方向 */ bend?: number; /** 根部與尖端粗細 */ w0?: number; w1?: number; color?: string; suckerColor?: string};
/** 小章魚的長觸手。先畫觸手、再畫小章魚，接縫就會被身體蓋住 */
export const Tentacle: React.FC<TentacleProps> = ({from: a, to: b, progress: p, time = 0, bend = -160, w0 = 46, w1 = 20, color = C.octo, suckerColor = '#fbd6da'}) => {
  if (p <= 0.01) return null;
  const f = toFrame(time);
  const e: [number, number] = [lerp(a[0], b[0], p), lerp(a[1], b[1], p)];
  const dx = e[0] - a[0], dy = e[1] - a[1], L = Math.hypot(dx, dy) || 1, nx = -dy / L, ny = dx / L, bd = bend * p;
  const c1 = [a[0] + dx * 0.3 + nx * bd, a[1] + dy * 0.3 + ny * bd], c2 = [a[0] + dx * 0.75 + nx * bd * 0.8, a[1] + dy * 0.75 + ny * bd * 0.8];
  const P = Array.from({length: 31}, (_, i) => {
    const t = i / 30, u = 1 - t, wob = Math.sin(t * 6 - f / 6) * 5 * Math.sin(Math.PI * t);
    return [u ** 3 * a[0] + 3 * u * u * t * c1[0] + 3 * u * t * t * c2[0] + t ** 3 * e[0] + nx * wob, u ** 3 * a[1] + 3 * u * u * t * c1[1] + 3 * u * t * t * c2[1] + t ** 3 * e[1] + ny * wob];
  });
  const l: string[] = [], r: string[] = [], dots: React.ReactNode[] = [];
  P.forEach((q, i) => {
    const n = P[Math.min(30, i + 1)], m = P[Math.max(0, i - 1)], d = Math.hypot(n[0] - m[0], n[1] - m[1]) || 1, w = lerp(w0, w1, i / 30) / 2, x = -(n[1] - m[1]) / d, y = (n[0] - m[0]) / d;
    l.push(`${q[0] + x * w} ${q[1] + y * w}`); r.unshift(`${q[0] - x * w} ${q[1] - y * w}`);
    if (i % 3 === 1 && i > 4) dots.push(<circle key={i} cx={q[0] + x * w * 0.45} cy={q[1] + y * w * 0.45} r={w * 0.26} fill={suckerColor} />);
  });
  return <g><path d={'M' + l.concat(r).join('L') + 'Z'} fill={color} stroke={color} strokeWidth={3} strokeLinejoin="round" /><circle cx={P[30][0]} cy={P[30][1]} r={w1 / 2 + 2} fill={color} /><circle cx={P[0][0]} cy={P[0][1]} r={w0 / 2} fill={color} />{dots}</g>;
};

/** ok 平常、happy 開心、wow 驚訝、greedy 星星眼、sad 難過、think 思考、off 沒電、angry 認真（輪到自己時用） */
export type Mood = 'ok' | 'happy' | 'wow' | 'greedy' | 'sad' | 'think' | 'off' | 'angry';
export const MOODS: Mood[] = ['ok', 'happy', 'wow', 'greedy', 'sad', 'think', 'off', 'angry'];
const Eyes: React.FC<{m: Mood; f: number; look: number; color: string; open?: number}> = ({m, f, look, color, open}) => {
  const c = m === 'off' ? '#565074' : color;
  const bl = open !== undefined ? Math.max(0.15, open) : f !== 0 && f % 83 < 4 ? 0.15 : 1;
  const at = (x: number) => {
    if (m === 'happy') return <path d={`M${x - 13} 4Q${x} -18 ${x + 13} 4`} fill="none" stroke={c} strokeWidth={8} strokeLinecap="round" />;
    if (m === 'sad') return <path d={`M${x - 12} -6Q${x} 12 ${x + 12} -6`} fill="none" stroke={c} strokeWidth={8} strokeLinecap="round" />;
    if (m === 'off') return <path d={`M${x - 11} 0H${x + 11}`} stroke={c} strokeWidth={8} strokeLinecap="round" />;
    if (m === 'wow') return <circle cx={x} cy={0} r={15} fill="none" stroke={c} strokeWidth={7} />;
    if (m === 'greedy') return <path transform={`translate(${x} 0) scale(${1 + 0.12 * Math.sin(f / 3)})`} fill={C.gold} d="M0 -17L5 -5L17 -5L8 4L11 16L0 9L-11 16L-8 4L-17 -5L-5 -5Z" />;
    if (m === 'angry') return <g><ellipse cx={x + look * 5} cy={3} rx={8} ry={11 * bl} fill={c} /><path d={`M${x - 15} ${x < 0 ? -18 : -8}L${x + 15} ${x < 0 ? -8 : -18}`} stroke={c} strokeWidth={6} strokeLinecap="round" /></g>;
    return <ellipse cx={x + look * 6} cy={m === 'think' ? -6 : 0} rx={9} ry={13 * bl} fill={c} />;
  };
  return <g>{at(-27)}{at(27)}</g>;
};
export type AvatarProps = {
  /** 腳底中央 */ x?: number; y?: number; /** 倍率；1 倍時高約 275 */ scale?: number; time?: number; /** 身體顏色 */ color?: string; mood?: Mood;
  /** 視線左右 -1~1（以畫面為準，flip 時已自動換邊） */ look?: number; /** true = 骰子人（隨機出招的對手） */ dice?: boolean;
  /** 背後發條轉速倍率，0 停止 */ wind?: number; /** 直接指定發條角度 */ keyAngle?: number; /** 錯開多個角色的搖擺與眨眼 */ seed?: number;
  /** 手臂抬起角度：0 垂下、15 平常、105 丟出、150 舉高。arm 是發條的另一側，armL 是發條那側 */ arm?: number; armL?: number;
  /** 左右鏡射（面向左） */ flip?: boolean; o?: number; hop?: number; /** 肚子的程式插槽 */ slot?: boolean; /** 眼睛張開程度，不給就自動眨眼 */ eyeOpen?: number;
  eyeColor?: string; shellColor?: string; screenColor?: string; keyColor?: string; handColor?: string; footColor?: string;
  /** 自訂頭飾，跟著頭動；原點在頭中心，頭的範圍 x -72~72、y -62~60 */ headExtra?: React.ReactNode;
};
/** 化身：發條小機器人；dice 時是骰子頭。骰子頭只有 ok、wow、off 三種外觀，其他 mood 看起來和 ok 相同 */
export const Avatar: React.FC<AvatarProps> = ({x = 0, y = 0, scale: s = 1, time = 0, color = C.coral, mood = 'ok', look = 0, dice, wind = 1, keyAngle, seed = 0, arm = 0, armL = 0, flip, o = 1, hop = 0, slot, eyeOpen, eyeColor = '#9ff3e6', shellColor = '#fffaf0', screenColor = '#2a2440', keyColor = C.gold, handColor = C.cream, footColor = '#3b335c', headExtra}) => {
  const g = toFrame(time) + seed * 17;
  const b = mood === 'off' ? 0 : Math.sin(g / 8) * 3;
  return (
    <g transform={`translate(${x} ${y - hop}) scale(${flip ? -s : s} ${s})`} opacity={o}>
      <ellipse cx={0} cy={2 + hop / s} rx={70} ry={11} fill="#000" opacity={0.25} />
      <g transform={`translate(-58 -78) rotate(${mood === 'off' ? 20 : keyAngle ?? g * 6 * wind})`}><circle cx={0} cy={-15} r={13} fill="none" stroke={keyColor} strokeWidth={8} /><circle cx={0} cy={15} r={13} fill="none" stroke={keyColor} strokeWidth={8} /></g>
      <rect x={-58} y={-83} width={20} height={10} fill={keyColor} />
      <rect x={-34} y={-24} width={24} height={26} rx={10} fill={footColor} /><rect x={10} y={-24} width={24} height={26} rx={10} fill={footColor} />
      <g transform={`translate(-38 ${-92 + b * 0.5}) rotate(${armL})`}><rect x={-11} y={-4} width={22} height={54} rx={11} fill={color} /><circle cx={0} cy={50} r={13} fill={handColor} /></g>
      <rect x={-46} y={-112 + b * 0.5} width={92} height={96} rx={30} fill={color} /><rect x={-46} y={-50 + b * 0.5} width={92} height={34} rx={17} fill="#000" opacity={0.1} />
      {slot && <rect x={-26} y={-78 + b * 0.5} width={52} height={12} rx={6} fill="#2a2440" />}
      <g transform={`translate(38 ${-92 + b * 0.5}) rotate(${-arm})`}><rect x={-11} y={-4} width={22} height={54} rx={11} fill={color} /><rect x={-11} y={-4} width={22} height={54} rx={11} fill="#fff" opacity={0.12} /><circle cx={0} cy={50} r={13} fill={handColor} /></g>
      <g transform={`translate(0 ${-172 + b + (mood === 'off' ? 14 : 0)}) rotate(${mood === 'off' ? 9 : mood === 'think' ? -6 + Math.sin(g / 11) * 3 : Math.sin(g / 15) * 2})`}>
        {dice ? (
          <g><rect x={-66} y={-60} width={132} height={122} rx={26} fill={shellColor} /><rect x={-66} y={30} width={132} height={32} rx={16} fill="#000" opacity={0.06} />
            {mood === 'wow' ? [-30, 30].map((q) => <circle key={q} cx={q} cy={-6} r={15} fill="none" stroke={C.ink} strokeWidth={8} />) : [-32, 32].map((q) => <g key={q}><ellipse cx={q + look * 5} cy={-22} rx={12} ry={12 * (eyeOpen !== undefined ? Math.max(0.2, eyeOpen) : g !== 0 && g % 91 < 4 ? 0.2 : 1)} fill={C.ink} /><circle cx={q} cy={28} r={12} fill={color} /></g>)}
            <circle cx={0} cy={3} r={12} fill={color} /></g>
        ) : (
          <g><path d="M0 -60V-84" stroke="#d8d2ea" strokeWidth={7} /><circle cx={0} cy={-90} r={12} fill={mood === 'off' ? '#565074' : color} />
            <rect x={-72} y={-62} width={144} height={122} rx={50} fill={shellColor} /><rect x={-56} y={-36} width={112} height={68} rx={32} fill={screenColor} /><rect x={-46} y={-30} width={40} height={10} rx={5} fill="#fff" opacity={0.14} />
            <Eyes m={mood} f={g} look={look * (flip ? -1 : 1)} color={eyeColor} open={eyeOpen} /></g>
        )}{headExtra}
      </g>
    </g>
  );
};
/** 汗滴，兩滴循環。配 1 倍化身時放在 (67, -220) 附近 */
export const Sweat: React.FC<{x?: number; y?: number; time?: number; o?: number; color?: string}> = ({x = 0, y = 0, time = 0, o = 1, color = '#8fd8ff'}) => { const f = toFrame(time); return <g opacity={o}>{[0, 1].map((i) => { const p = ((f + i * 13) % 26) / 26; return <path key={i} transform={`translate(${x + i * 24 + p * 12} ${y - 20 * p}) scale(${1 - p * 0.4})`} d="M0 -14C8 -3 9 9 0 10C-9 9 -8 -3 0 -14Z" fill={color} opacity={1 - p} />; })}</g>; };
/** 沒電的閃電標誌 */
export const Bolt: React.FC<{x?: number; y?: number; s?: number; color?: string}> = ({x, y, s, color = C.gold}) => <G x={x} y={y} s={s}><path d="M14 -80L-44 12H-6L-18 80L46 -18H8Z" fill={color} stroke="#3a1a30" strokeWidth={8} strokeLinejoin="round" /></G>;

export type AiColors = {
  /** 身體與手臂 */ bodyColor?: string; /** 螢幕外殼 */ shellColor?: string; /** 螢幕底色 */ screenColor?: string; /** 眼睛 */ eyeColor?: string;
  /** 螢幕上的字 */ labelColor?: string; /** 墨鏡 */ glassesColor?: string; /** 手掌（工作間） */ handColor?: string;
};
/** AI 螢幕上的表情 */
export type AiMood = 'ok' | 'happy' | 'sad' | 'talk' | 'sleep';
export type AiHeadProps = AiColors & {/** 表情；戴墨鏡時看不到眼睛 */ mood?: AiMood; /** 戴墨鏡 */ glasses?: boolean; /** 螢幕上的字 */ label?: string; time?: number; /** 眼睛張開程度，不給就自動眨眼 */ eyeOpen?: number; /** 視線，-1~1 */ look?: [number, number]};
/** AI 的螢幕頭，單獨使用時原點在頭的中心附近（範圍 x -78~78、y -62~54） */
export const AiHead: React.FC<AiHeadProps> = ({glasses, mood = 'ok', label = 'AI', time = 0, eyeOpen, look = [0, 0], shellColor = '#e9e3ff', screenColor = '#27204f', eyeColor = C.gold, labelColor = C.cream, glassesColor = C.gold}) => {
  const f = toFrame(time);
  const ry = eyeOpen !== undefined ? Math.max(2, 13 * eyeOpen) : f !== 0 && f % 70 < 4 ? 2 : 13;
  return (
    <g><rect x={-78} y={-62} width={156} height={116} rx={22} fill={shellColor} /><rect x={-64} y={-49} width={128} height={86} rx={12} fill={screenColor} />
      {glasses ? <g><path d="M-52 -26H52V-14Q50 10 26 10Q6 10 3 -12H-3Q-6 10 -26 10Q-50 10 -52 -14Z" fill={glassesColor} /><path d="M-40 -20L-26 -20L-38 -4Z" fill="#fff" opacity={0.6} /></g>
        : mood === 'sleep' ? <path d="M-37 -8Q-24 0 -11 -8M11 -8Q24 0 37 -8" fill="none" stroke={eyeColor} strokeWidth={6} strokeLinecap="round" />
        : mood === 'happy' || mood === 'sad' ? <path d={[-24, 24].map((q) => (mood === 'happy' ? `M${q - 13} -4Q${q} -28 ${q + 13} -4` : `M${q - 12} -14Q${q} 4 ${q + 12} -14`)).join('')} transform={`translate(${look[0] * 8} ${look[1] * 6})`} fill="none" stroke={eyeColor} strokeWidth={8} strokeLinecap="round" />
        : <g>{[-24, 24].map((q) => <ellipse key={q} cx={q + look[0] * 12} cy={-10 + look[1] * 9} rx={8} ry={ry} fill={eyeColor} />)}</g>}
      {mood === 'talk' ? <rect x={-13} y={22 - (3 + 8 * Math.abs(Math.sin(f / 3.6)))} width={26} height={6 + 16 * Math.abs(Math.sin(f / 3.6))} rx={Math.min(11, 3 + 8 * Math.abs(Math.sin(f / 3.6)))} fill={labelColor} /> : <T x={0} y={34} size={26} fill={labelColor} w={700}>{label}</T>}
      {mood === 'sleep' && <rect x={-64} y={-49} width={128} height={86} rx={12} fill="#100d2c" opacity={0.5} />}</g>
  );
};
/** 影片裡 AI 只有這三種姿勢：desk 坐在桌前、typing 打字、lounge 戴墨鏡躺沙灘椅喝飲料 */
export type AiPose = 'desk' | 'typing' | 'lounge';
export const AI_POSES: AiPose[] = ['desk', 'typing', 'lounge'];
export type AiCharacterProps = AiColors & {
  /** 桌腳／椅腳的地面中央 */ x?: number; y?: number; scale?: number; time?: number; pose?: AiPose; label?: string; eyeOpen?: number;
  /** false 時不畫桌子、鍵盤、沙灘椅與飲料（影片沒有畫腿，拿掉後只剩頭、身體、手） */ furniture?: boolean;
  deskColor?: string; legColor?: string; keyboardColor?: string; chairColor?: string; chairStripeColor?: string; drinkColor?: string;
};
/** AI：螢幕頭、寫程式的角色。和化身 Avatar（發條小機器人）是不同角色 */
export const AiCharacter: React.FC<AiCharacterProps> = ({x = 0, y = 0, scale: s = 1, time = 0, pose = 'desk', label, eyeOpen, furniture = true, bodyColor = C.lilac, shellColor, screenColor, eyeColor, labelColor, glassesColor, handColor = C.cream, deskColor = '#a8714b', legColor = '#8a5a3c', keyboardColor = '#3b335c', chairColor = C.coral, chairStripeColor = C.cream, drinkColor = '#8fe6f2'}) => {
  const f = toFrame(time), lounge = pose === 'lounge', typing = pose === 'typing';
  const head = <AiHead glasses={lounge} label={label} time={time} eyeOpen={eyeOpen} shellColor={shellColor} screenColor={screenColor} eyeColor={eyeColor} labelColor={labelColor} glassesColor={glassesColor} />;
  if (lounge) return (
    <g transform={`translate(${x} ${y}) scale(${s})`}>
      {furniture && <><ellipse cx={10} cy={6} rx={190} ry={13} fill="#000" opacity={0.25} />
      <path d="M-170 0L-120 -60M150 0L110 -52" stroke={legColor} strokeWidth={13} strokeLinecap="round" /><path d="M-185 -150L-95 -52H175" fill="none" stroke={chairColor} strokeWidth={26} strokeLinecap="round" strokeLinejoin="round" /><path d="M-185 -150L-95 -52H175" fill="none" stroke={chairStripeColor} strokeWidth={26} strokeDasharray="16 26" strokeLinejoin="round" /></>}
      <rect x={-92} y={-112} width={150} height={52} rx={26} fill={bodyColor} transform="rotate(-4)" /><path d="M50 -84Q90 -110 128 -72" fill="none" stroke={bodyColor} strokeWidth={22} strokeLinecap="round" />
      <g transform={`translate(-118 ${-168 + Math.sin(f / 14) * 3}) rotate(-20)`}>{head}</g>
      {furniture && <g transform={`translate(66 ${-148 + Math.sin(f / 10) * 4})`}><path d="M-22 -26H22L15 32H-15Z" fill={drinkColor} opacity={0.92} /><path d="M6 -26L18 -58" stroke={C.coral} strokeWidth={6} strokeLinecap="round" /><circle cx={-20} cy={-28} r={14} fill={C.gold} /></g>}
      <path d="M-20 -96Q30 -92 56 -128" fill="none" stroke={bodyColor} strokeWidth={18} strokeLinecap="round" />
    </g>
  );
  const h = typing ? Math.abs(Math.sin(f / 1.7)) * 12 : 0, h2 = typing ? Math.abs(Math.cos(f / 1.7)) * 12 : 0;
  return (
    <g transform={`translate(${x} ${y}) scale(${s})`}>
      <rect x={-52} y={-130} width={104} height={104} rx={34} fill={bodyColor} />
      <g transform={`translate(0 ${-188 + Math.sin(f / 9) * 3})`}>{head}</g>
      {furniture && <><rect x={-165} y={-44} width={330} height={24} rx={12} fill={deskColor} /><path d="M-130 -24V6M130 -24V6" stroke={legColor} strokeWidth={18} strokeLinecap="round" />
      <rect x={-72} y={-62} width={144} height={20} rx={8} fill={keyboardColor} /></>}
      <circle cx={-36} cy={-68 - h} r={16} fill={handColor} /><circle cx={36} cy={-68 - h2} r={16} fill={handColor} />
    </g>
  );
};
/** 程式捲軸；open 0~1 是展開程度 */
export const Scroll: React.FC<{x?: number; y?: number; s?: number; open?: number; r?: number}> = ({x = 0, y = 0, s = 1, open = 1, r = 0}) => {
  const h = 40 + 150 * open;
  return <G x={x} y={y} s={s} r={r}><rect x={-70} y={-h / 2} width={140} height={h} fill={C.cream} />{Array.from({length: 6}, (_, i) => { const yy = -h / 2 + 30 + i * 24; return yy < h / 2 - 16 ? <rect key={i} x={-52 + (i % 3) * 14} y={yy} width={40 + rnd(i) * 40} height={9} rx={4} fill={[C.coral, '#5a86d8', '#3aa58f'][i % 3]} /> : null; })}<rect x={-82} y={-h / 2 - 12} width={164} height={24} rx={12} fill="#e2b878" /><rect x={-82} y={h / 2 - 12} width={164} height={24} rx={12} fill="#e2b878" /></G>;
};
