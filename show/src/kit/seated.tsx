import React from 'react';
import {C} from './tokens';
import {toFrame} from './util';

/** front 面向觀眾（坐在桌子上方）、side 面向右（flip 面向左）、back 背對觀眾（坐在桌子下方） */
export type SeatView = 'front' | 'side' | 'back';
/** ok 平常、think 思考、happy 開心、sad 失望。沒列出的值一律當成 ok */
export type SeatMood = 'ok' | 'think' | 'happy' | 'sad';
export const SEAT_VIEWS: SeatView[] = ['front', 'side', 'back'];
export const SEAT_MOODS: SeatMood[] = ['ok', 'think', 'happy', 'sad'];

export type SeatedAvatarProps = {
  /** 腳底中央 */ x?: number; y?: number; /** 倍率；1 倍時高約 90 */ scale?: number; view?: SeatView; /** 左右鏡射；側面時是面向左 */ flip?: boolean; mood?: SeatMood;
  /** 秒數：呼吸、眨眼、發條；不給就靜止 */ time?: number; /** 錯開多個角色的動作 */ seed?: number;
  /** 伸手下棋或出牌 0~1，側面與正面看得到 */ reach?: number; /** 贏家的皇冠 */ crown?: boolean; /** 骰子頭（隨機出招的對手） */ dice?: boolean;
  /** 頭旁邊的心情符號：思考的三個點、開心的光芒、失望的水滴 */ mark?: boolean; /** 簡單的圓凳；換成自己的椅子時設 false */ stool?: boolean; stoolColor?: string; shadow?: boolean;
  /** 眼睛張開程度 0~1，不給就自動眨眼 */ eyeOpen?: number;
  /** 顏色名稱與 Avatar 相同，可以直接展開 avatarColors(palette) */ color?: string; eyeColor?: string; shellColor?: string; screenColor?: string; keyColor?: string; handColor?: string; footColor?: string;
  /** 自訂頭飾，原點在頭中心，頭的範圍 x -72~72、y -62~60（和 Avatar 相同） */ headExtra?: React.ReactNode;
};

const K = 0.36; // 內部用 Avatar 的座標畫，再縮成 90 高
type Eye = [number, number]; // 中心 x、寬度比例
const eyesPath = (m: SeatMood, at: Eye[]) => at.map(([x, w]) => (m === 'happy' ? `M${x - 13 * w} 4Q${x} -18 ${x + 13 * w} 4` : `M${x - 12 * w} -6Q${x} 12 ${x + 12 * w} -6`)).join('');

/** 圓凳。原點與 SeatedAvatar 相同 */
export const Stool: React.FC<{x?: number; y?: number; scale?: number; color?: string; shadow?: boolean}> = ({x = 0, y = 0, scale = 1, color = '#a8714b', shadow = true}) => (
  <g transform={`translate(${x} ${y}) scale(${K * scale})`}>{shadow && <ellipse rx={66} ry={16} fill="#000" opacity={0.22} />}<path d="M-30 -22L-38 0M30 -22L38 0" stroke={color} strokeWidth={13} strokeLinecap="round" /><ellipse cy={-22} rx={50} ry={15} fill={color} /><ellipse cy={-28} rx={50} ry={15} fill={color} /><ellipse cy={-28} rx={50} ry={15} fill="#fff" opacity={0.22} /></g>
);

/** 坐著的化身，高約 90（不含心情符號與皇冠）。造型與 Avatar 相同，多了側面與背面 */
export const SeatedAvatar: React.FC<SeatedAvatarProps> = React.memo(({x = 0, y = 0, scale = 1, view = 'front', flip, mood: m0 = 'ok', time = 0, seed = 0, reach = 0, crown, dice, mark = true, stool = true, stoolColor, shadow = true, eyeOpen, color = C.coral, eyeColor = '#9ff3e6', shellColor = '#fffaf0', screenColor = '#2a2440', keyColor = C.gold, handColor = C.cream, footColor = '#3b335c', headExtra}) => {
  const mood: SeatMood = SEAT_MOODS.includes(m0) ? m0 : 'ok', g = toFrame(time) + seed * 17, moving = time > 0, side = view === 'side', back = view === 'back', s = K * scale;
  const b = moving ? Math.sin(g / 8) * 2.4 : 0, hop = mood === 'happy' && moving ? Math.abs(Math.sin(g / 5)) * 9 : 0, sad = mood === 'sad', happy = mood === 'happy', think = mood === 'think';
  const bl = eyeOpen !== undefined ? Math.max(0.15, eyeOpen) : moving && g % 83 < 4 ? 0.15 : 1, r = Math.min(1, Math.max(0, reach)), turn = moving ? g * 6 : 60;
  const arm = (d: string, hx: number, hy: number, lit = false) => <><path d={d} fill="none" stroke={color} strokeWidth={22} strokeLinecap="round" strokeLinejoin="round" />{lit && <path d={d} fill="none" stroke="#fff" strokeOpacity={0.14} strokeWidth={22} strokeLinecap="round" strokeLinejoin="round" />}<circle cx={hx} cy={hy} r={13} fill={handColor} /></>;
  const rings = (sy: number) => <g transform={`scale(1 ${sy})`} fill="none" stroke={keyColor} strokeWidth={8}><circle cy={-15} r={13} /><circle cy={15} r={13} /></g>;
  // 手的位置：n 是靠近觀眾（或畫面右邊）的手
  const near: [number, number] = happy ? [82, -156] : sad ? [40, -44] : think && !r ? [54, -92] : [68 + r * 26, -88 - r * 10];
  const far: [number, number] = happy ? [66, -170] : sad ? [48, -46] : [66, -80];
  const eyes: Eye[] = side ? [[6, 1], [42, 0.8]] : [[-27, 1], [27, 1]], ey = think ? -7 : side ? 2 : sad ? 0 : 3, ex = side ? 4 : 0;
  const tilt = sad ? (side ? 10 : 5) : think ? -7 + (moving ? Math.sin(g / 11) * 3 : 0) : moving ? Math.sin(g / 15) * 2 : 0;
  const antenna = sad ? 'M0 -58Q2 -78 20 -80' : 'M0 -58V-80', tip = sad ? [24, -80] : [0, -86];
  const head = (
    <g transform={`translate(${side ? 4 : 0} ${-150 + b + (sad ? 8 : 0)}) rotate(${tilt})`}>
      {!dice && <><path d={antenna} fill="none" stroke="#d8d2ea" strokeWidth={7} strokeLinecap="round" /><circle cx={tip[0]} cy={tip[1]} r={12} fill={color} /></>}
      <rect x={side ? -66 : -72} y={-62} width={side ? 132 : 144} height={122} rx={dice ? 26 : 50} fill={shellColor} />
      {back ? (dice ? <g fill={color}>{[[-32, -30], [32, -30], [0, 0], [-32, 30], [32, 30]].map(([a, c]) => <circle key={`${a}${c}`} cx={a} cy={c} r={12} />)}</g>
        : <><path d="M-34 -30H34M-34 -10H34" stroke="#000" strokeOpacity={0.13} strokeWidth={9} strokeLinecap="round" /><rect x={-46} y={24} width={92} height={36} rx={18} fill="#000" opacity={0.07} /></>)
        : dice ? <>{eyes.map(([a, w]) => <React.Fragment key={a}>{happy || sad ? null : <ellipse cx={a + ex} cy={ey - 22} rx={12 * w} ry={12 * bl} fill={C.ink} />}<circle cx={a + ex} cy={30} r={11 * w} fill={color} /></React.Fragment>)}{(happy || sad) && <path transform={`translate(${ex} -20)`} d={eyesPath(mood, eyes)} fill="none" stroke={C.ink} strokeWidth={8} strokeLinecap="round" />}</>
        : <><rect x={side ? -24 : -56} y={-36} width={side ? 86 : 112} height={68} rx={side ? 28 : 32} fill={screenColor} /><rect x={side ? -14 : -46} y={-30} width={side ? 30 : 40} height={10} rx={5} fill="#fff" opacity={0.14} />
          {happy || sad ? <path transform={`translate(${ex} 0)`} d={eyesPath(mood, eyes)} fill="none" stroke={eyeColor} strokeWidth={8} strokeLinecap="round" /> : eyes.map(([a, w]) => <ellipse key={a} cx={a + ex} cy={ey} rx={9 * w} ry={13 * bl} fill={eyeColor} />)}</>}
      {headExtra}
      {crown && <><path d="M-34 -58L-42 -98L-18 -80L0 -108L18 -80L42 -98L34 -58Q0 -48 -34 -58Z" fill={C.gold} stroke="#d9942f" strokeWidth={5} strokeLinejoin="round" /><circle cy={-72} r={6} fill={C.coral} /></>}
    </g>
  );
  const markNode = mark && mood !== 'ok' && (
    think ? [0, 1, 2].map((i) => <circle key={i} cx={70 + i * 17} cy={-212 - i * 13} r={5 + i * 2.4} fill="#fffaf0" stroke="#6d4590" strokeWidth={3} opacity={moving ? 0.35 + 0.65 * Math.max(0, Math.sin(g / 9 - i * 0.9)) : 1} />)
      : happy ? <path d="M78 -196L98 -212M86 -172L110 -176M-78 -196L-98 -212M-86 -172L-110 -176" stroke={C.gold} strokeWidth={8} strokeLinecap="round" />
        : <path transform={`translate(84 ${-196 + (moving ? (g % 48) * 0.5 : 0)})`} d="M0 -16C9 -4 11 10 0 11C-11 10 -9 -4 0 -16Z" fill="#8fd8ff" stroke="#4a8bb0" strokeWidth={3} opacity={moving ? 1 - (g % 48) / 60 : 1} />
  );
  return (
    <g transform={`translate(${x} ${y})`}>
      {stool ? <Stool scale={scale} color={stoolColor} shadow={shadow} /> : shadow && <ellipse rx={24 * scale} ry={5.4 * scale} fill="#000" opacity={0.22} />}
      <g transform={`scale(${flip ? -s : s} ${s})`}>
        <g transform={`translate(0 ${-hop})`}>
          {side ? <>
            <g transform="translate(-66 -58)">{rings(Math.max(0.2, Math.abs(Math.cos((turn * Math.PI) / 180))))}</g><rect x={-62} y={-63} width={32} height={10} fill={keyColor} />
            {arm(`M14 -78L${far[0]} ${far[1]}`, far[0], far[1])}
            <rect x={-36} y={-106} width={72} height={88} rx={28} fill={color} /><rect x={-36} y={-50} width={72} height={32} rx={16} fill="#000" opacity={0.1} />
            <path d="M2 -26H40" stroke={color} strokeWidth={24} strokeLinecap="round" /><path d="M46 -26V-6H54" fill="none" stroke={footColor} strokeWidth={18} strokeLinecap="round" strokeLinejoin="round" />
            {!happy && !think && arm(`M0 -80L${near[0]} ${near[1]}`, near[0], near[1], true)}{head}{(happy || think) && arm(`M2 -80Q${near[0] * 0.75} -76 ${near[0]} ${near[1]}`, near[0], near[1], true)}
          </> : back ? <>
            {happy ? <>{arm('M-38 -82L-88 -146', -90, -150)}{arm('M38 -82L88 -146', 90, -150)}</> : <path d={sad ? 'M-40 -80L-50 -44M40 -80L50 -44' : 'M-38 -80L-60 -78M38 -80L60 -78'} stroke={color} strokeWidth={22} strokeLinecap="round" />}
            <rect x={-46} y={-108} width={92} height={90} rx={30} fill={color} /><rect x={-46} y={-50} width={92} height={32} rx={16} fill="#000" opacity={0.1} />
            {head}<circle cy={-56} r={11} fill="#000" opacity={0.18} /><g transform={`translate(0 -56) rotate(${turn})`}>{rings(1)}<circle r={7} fill={keyColor} /></g>
          </> : <>
            <rect x={-46} y={-108} width={92} height={90} rx={30} fill={color} /><rect x={-46} y={-50} width={92} height={32} rx={16} fill="#000" opacity={0.1} />
            <path d="M-24 -24V-10M24 -24V-10" stroke={color} strokeWidth={24} strokeLinecap="round" /><path d="M-24 -7V-5M24 -7V-5" stroke={footColor} strokeWidth={26} strokeLinecap="round" />
            {!happy && !think && head}
            {happy ? <>{arm('M-38 -82L-88 -146', -90, -150)}{arm('M38 -82L88 -146', 90, -150, true)}</> : think ? null : <>{arm(`M-40 -82L${sad ? -48 : -42} ${sad ? -50 : -80}`, sad ? -48 : -36, sad ? -46 : -78)}{arm(`M40 -82L${sad ? 48 : 42} ${sad ? -50 : -80}`, sad ? 48 : 36, (sad ? -46 : -78) + r * 8, true)}</>}
            {(happy || think) && head}{think && <>{arm('M-40 -82L-42 -80', -36, -78)}{arm('M42 -80L30 -92', 26, -96, true)}</>}
          </>}
        </g>
        {markNode}
      </g>
    </g>
  );
});
SeatedAvatar.displayName = 'SeatedAvatar';
