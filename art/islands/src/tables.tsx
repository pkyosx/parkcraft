import React from 'react';
import {BOARD_THEME, C, TABLE_SHADE, TABLE_THEME} from './tokens';
import type {TableTheme, TimeOfDay} from './tokens';
import {T, clamp01, rnd, toFrame, useSvgId} from './util';
import {count} from './reversi';
import type {Cells, Color} from './reversi';
import {SAMPLE_BOARD, SAMPLE_GAME} from './sample';
import {Card, Suit} from './cards';
import {Glow} from './island-base';
import {SeatedAvatar, Stool} from './seated';
import type {SeatMood, SeatView, SeatedAvatarProps} from './seated';

/** empty 空桌、playing 比賽中（亮燈）、finished 剛比完 */
export type TableState = 'empty' | 'playing' | 'finished';
export const TABLE_STATES: TableState[] = ['empty', 'playing', 'finished'];
/** 黑白棋島的三張桌：lawn 草地（1 號）、shade 樹蔭（2 號）、sea 海邊（3 號） */
export type ReversiTableVariant = 'lawn' | 'shade' | 'sea';
export const REVERSI_TABLES: ReversiTableVariant[] = ['lawn', 'shade', 'sea'];
/** 傷心小棧島的三張桌：heart 紅心（1 號）、spade 黑桃（2 號）、moon 月光（3 號） */
export type CardTableVariant = 'heart' | 'spade' | 'moon';
export const CARD_TABLES: CardTableVariant[] = ['heart', 'spade', 'moon'];
/** 座位：n 上、e 右、s 下、w 左。兩人棋桌只用 w（黑棋）與 e（白棋） */
export type Seat = 'n' | 'e' | 's' | 'w';
type SeatSpot = {x: number; y: number; view: SeatView; flip: boolean};
/** 座位相對於桌子原點的位置，直接展開給 SeatedAvatar */
export const REVERSI_SEATS: Record<'w' | 'e', SeatSpot> = {w: {x: -112, y: -36, view: 'side', flip: false}, e: {x: 112, y: -36, view: 'side', flip: true}};
export const CARD_SEATS: Record<Seat, SeatSpot> = {n: {x: 0, y: -102, view: 'front', flip: false}, e: {x: 141, y: -46, view: 'side', flip: true}, s: {x: 0, y: 24, view: 'back', flip: false}, w: {x: -141, y: -46, view: 'side', flip: false}};

const rgb = (c: string) => [1, 3, 5].map((i) => parseInt(c.slice(i, i + 2), 16));
/** 混色；不是 #rrggbb（例如 CSS 變數）就原樣傳回 */
const mix = (a: string, b: string, p: number) => { if (p <= 0 || !/^#[\da-f]{6}$/i.test(a)) return a; const q = rgb(b); return '#' + rgb(a).map((v, i) => Math.round(v + (q[i] - v) * p).toString(16).padStart(2, '0')).join(''); };
const r1 = (n: number) => Math.round(n * 10) / 10;
const oval = (x: number, y: number, rx: number, ry: number) => `M${r1(x - rx)} ${r1(y)}a${rx} ${ry} 0 1 0 ${r1(rx * 2)} 0a${rx} ${ry} 0 1 0 ${r1(-rx * 2)} 0Z`;

export type TableBaseProps = {
  /** 桌腳底部中央 */ x?: number; y?: number; scale?: number; state?: TableState; mode?: TimeOfDay; /** 秒數，燈泡輪流閃爍；不給就靜止 */ time?: number;
  /** 亮燈 0~1；不給時比賽中是 1、剛比完 0.4、空桌 0 */ lit?: number; /** 桌號牌；false 不畫，不給就用設定集的桌號 */ number?: number | false; /** 剛比完的彩紙 */ confetti?: boolean; /** 單獨匯出成 260×172 的圖時設 true：光暈收在圖框內，才不會被切成方形 */ boxed?: boolean; colors?: Partial<TableTheme>; idPrefix?: string;
};
const NUMBER = {lawn: 1, shade: 2, sea: 3, heart: 1, spade: 2, moon: 3};
const litOf = (state: TableState, lit?: number) => clamp01(lit ?? (state === 'playing' ? 1 : state === 'finished' ? 0.4 : 0));

/** 兩種桌子共用：影子、桌腳、桌面、燈泡、桌號、彩紙 */
const Base: React.FC<TableBaseProps & {variant: keyof typeof TABLE_THEME; rx: number; ry: number; cy: number; art: (k: TableTheme, tone: (c: string) => string) => React.ReactNode; over?: React.ReactNode}> = ({x = 0, y = 0, scale = 1, state = 'empty', mode = 'day', time = 0, lit, number, confetti = true, colors, idPrefix, variant, rx, ry, cy, art, over, boxed}) => {
  const id = useSvgId(idPrefix), L = litOf(state, lit), f = toFrame(time), [sc, sp] = TABLE_SHADE[mode], tone = (c: string) => mix(c, sc, sp * (1 - L * 0.75));
  const raw = {...TABLE_THEME[variant], ...colors}, k = Object.fromEntries(Object.entries(raw).map(([n, c]) => [n, tone(c)])) as TableTheme, big = rx > 100, num = number === undefined ? NUMBER[variant] : number;
  const n = big ? 28 : 22, twinkle = (i: number) => (time ? 0.72 + 0.28 * Math.sin(f / 7 + i * Math.PI) : 1), ring = {cy: cy + 2, rx: rx - 4, ry: ry - 3, pathLength: n, fill: 'none', strokeLinecap: 'round' as const};
  const px = big ? -66 : 0, py = big ? cy + ry * Math.sqrt(1 - (px / rx) ** 2) + 10 : -19;
  return (
    <g transform={`translate(${x} ${y}) scale(${scale})`}>
      {L > 0 && <><defs><Glow id={`${id}-glow`} /></defs><ellipse cy={cy + 34} rx={boxed ? 128 : rx * 1.75} ry={boxed ? Math.min(cy + 34 + 152, 20 - (cy + 34)) : ry * 2} fill={`url(#${id}-glow)`} opacity={L * (mode === 'day' ? 0.75 : 0.95)} /></>}
      <ellipse cy={-11} rx={rx * 0.86} ry={13} fill="#000" opacity={0.24} />
      {big ? <><path d={`M-78 ${cy + 40}L-84 -7M78 ${cy + 40}L84 -7`} stroke={k.leg} strokeWidth={13} strokeLinecap="round" /><path d={`M-22 ${cy + 40}H22L30 -7Q0 3 -30 -7Z`} fill={k.leg} /></> : <><path d="M-34 -9Q-30 -19 -14 -21V-44H14V-21Q30 -19 34 -9Q0 5 -34 -9Z" fill={k.leg} /><path d="M4 -44H14V-21Q30 -19 34 -9Q20 -2 4 -2Z" fill="#000" opacity={0.12} /></>}
      <path d={`M${-rx} ${cy}V${cy + 9}A${rx} ${ry} 0 0 0 ${rx} ${cy + 9}V${cy}Z`} fill={k.edge} />
      <ellipse cy={cy} rx={rx} ry={ry} fill={k.rim} /><ellipse cy={cy} rx={rx - 9} ry={ry - 7} fill={k.top} />
      {art(k, tone)}
      {/* 桌邊燈泡：一圈虛線畫成一顆顆圓點，亮燈時兩組輪流閃 */}
      <ellipse {...ring} strokeDasharray="0 1" strokeWidth={4.6} stroke={k.bulb} />
      {L > 0 && [0, 1].map((i) => <g key={i} opacity={L * twinkle(i)}><ellipse {...ring} strokeDasharray="0 2" strokeDashoffset={i} strokeWidth={11} stroke="#ffd27a" strokeOpacity={0.45} /><ellipse {...ring} strokeDasharray="0 2" strokeDashoffset={i} strokeWidth={5.4} stroke="#fff3b0" /></g>)}
      {num !== false && <><circle cx={px} cy={py} r={8.6} fill={tone('#fff4dc')} stroke={k.edge} strokeWidth={2} /><T x={px} y={py + 4} size={11} fill={C.ink}>{num}</T></>}
      {over}
      {state === 'finished' && confetti && [C.gold, C.coral, C.mint, C.lilac].map((c, j) => <path key={c} stroke={c} strokeWidth={3.4} strokeLinecap="round" d={Array.from({length: 7}, (_, i) => { const q = j * 7 + i, a = ((i + j * 0.25) / 7) * Math.PI * 2, d = q % 2 ? 0.84 : 1.12 + rnd(q) * 0.12, w = (rnd(q + 50) - 0.5) * 6; return `M${r1(Math.cos(a) * rx * d)} ${r1(Math.min(2, cy + (q % 2 ? 0 : 14) + Math.sin(a) * ry * d))}l${r1(w)} ${r1(3 - Math.abs(w) / 3)}`; }).join('')} />)}
    </g>
  );
};

export type ReversiTableProps = TableBaseProps & {variant?: ReversiTableVariant; /** 盤面，格式同 Board；不給時空桌沒有棋子，其他狀態用示範局面 */ cells?: Cells; /** 最後一手，畫金框 */ last?: {x: number; y: number}};
const BW = 88, BH = 46, RCY = -70, CW = BW / 8, CH = BH / 8;
const EMPTY: Cells = Array(8).fill('........');
const cellsOf = (state: TableState, cells?: Cells) => cells ?? (state === 'playing' ? SAMPLE_BOARD : state === 'finished' ? SAMPLE_GAME[SAMPLE_GAME.length - 1].after : EMPTY);
const discs = (cells: Cells, c: Color, dy: number) => cells.map((row, j) => [...row].map((q, i) => (q === c ? oval(-BW / 2 + (i + 0.5) * CW, RCY - BH / 2 + (j + 0.5) * CH + dy, 4.5, 2.3) : '')).join('')).join('');
const checker = Array.from({length: 64}, (_, n) => (((n % 8) + (n >> 3)) % 2 ? `M${-BW / 2 + (n % 8) * CW} ${RCY - BH / 2 + (n >> 3) * CH}h${CW}v${CH}h${-CW}Z` : '')).join('');
/** 兩人棋桌，170×110。原點在桌腳底部中央 */
export const ReversiTable: React.FC<ReversiTableProps> = React.memo(({variant = 'lawn', cells, last, ...p}) => {
  const b = cellsOf(p.state ?? 'empty', cells), th = BOARD_THEME, d = React.useMemo(() => ({be: discs(b, 'B', 1.1), bf: discs(b, 'B', -0.7), we: discs(b, 'W', 1.1), wf: discs(b, 'W', -0.7)}), [b.join('')]);
  return <Base {...p} variant={variant} rx={85} ry={40} cy={RCY} art={(k, tone) => <>
    {variant === 'lawn' && <path d="M-71 -73H-52M-73 -66H-53M52 -73H71M53 -66H73" stroke={k.inner} strokeWidth={2.4} strokeLinecap="round" />}
    {variant === 'shade' && <path d={[[-62, -74, 25], [-66, -64, -20], [61, -78, 150], [66, -66, 200], [57, -59, 160]].map(([a, c, r]) => { const q = (r * Math.PI) / 180, u = Math.cos(q) * 13, v = Math.sin(q) * 7; return `M${a - u / 2} ${c - v / 2}q${r1(u * 0.5 - v)} ${r1(v * 0.5 - 4)} ${r1(u)} ${r1(v)}q${r1(-u * 0.5 + v)} ${r1(-v * 0.5 + 4)} ${r1(-u)} ${r1(-v)}Z`; }).join('')} fill={k.accent} />}
    {variant === 'sea' && <><path d="M-73 -72q5 -4 10 0t10 0M-73 -65q5 -4 10 0t10 0" fill="none" stroke={k.rim} strokeWidth={2} strokeLinecap="round" /><path d="M62 -79l3 5l7 .5l-5 4l2 6l-7 -3l-7 3l2 -6l-5 -4l7 -.5Z" fill={k.accent} stroke={k.accent} strokeWidth={2} strokeLinejoin="round" /></>}
    <rect x={-BW / 2 - 4} y={RCY - BH / 2 + 1} width={BW + 8} height={BH + 8} rx={5} fill={tone('#5d3b52')} /><rect x={-BW / 2 - 4} y={RCY - BH / 2 - 3} width={BW + 8} height={BH + 6} rx={5} fill={tone(th.frameInner)} />
    <rect x={-BW / 2} y={RCY - BH / 2} width={BW} height={BH} fill={tone(th.cellA)} /><path d={checker} fill={tone(th.cellB)} />
    {d.be && <><path d={d.be} fill={th.black.edge} /><path d={d.bf} fill={tone('#3a3264')} /></>}{d.we && <><path d={d.we} fill={tone('#c9bd9f')} /><path d={d.wf} fill={tone(th.white.face)} /></>}
    {last && <rect x={-BW / 2 + (last.x - 1) * CW} y={RCY - BH / 2 + (last.y - 1) * CH} width={CW} height={CH} rx={1} fill="none" stroke={C.gold} strokeWidth={1.4} />}
  </>} />;
});
ReversiTable.displayName = 'ReversiTable';

export type HeartsTableProps = TableBaseProps & {
  variant?: CardTableVariant;
  /** 桌面中央打出的牌，例如 {n: '5S', w: 'QS'}；不給時比賽中有示範的牌 */ trick?: Partial<Record<Seat, string>>;
  /** 每個座位剩幾張手牌，最多畫 5 張；不給時比賽中各 5 張 */ hands?: Partial<Record<Seat, number>>;
  /** 收下黑桃 Q 的座位，剛比完時把牌攤在那個人面前 */ loser?: Seat;
};
const CCY = -80, SPOT: Record<Seat, [number, number, number]> = {n: [0, -102, 0], e: [31, -84, 6], s: [0, -74, 0], w: [-31, -84, -6]}, HAND: Record<Seat, [number, number]> = {n: [0, -121], e: [84, -80], s: [0, -40], w: [-84, -80]};
const SEATS: Seat[] = ['n', 'w', 'e', 's'];
const DEMO_TRICK: Partial<Record<Seat, string>> = {n: '5S', w: 'KS', e: 'QS'}, DEMO_HANDS = {n: 5, e: 5, s: 5, w: 5};
const heart = (x: number, y: number, s: number) => `M${r1(x)} ${r1(y + 3 * s)}q${-6 * s} ${-4 * s} ${-4 * s} ${-6.4 * s}q${2.4 * s} ${-2 * s} ${4 * s} ${1 * s}q${1.6 * s} ${-3 * s} ${4 * s} ${-1 * s}q${2 * s} ${2.4 * s} ${-4 * s} ${6.4 * s}Z`;
const HEARTS = Array.from({length: 14}, (_, i) => { const a = ((i + 0.5) / 14) * Math.PI * 2; return heart(Math.cos(a) * 93, CCY + Math.sin(a) * 34, 0.95); }).join('');
const Shell: React.FC<{x: number; y: number; fill: string}> = ({x, y, fill}) => <path transform={`translate(${x} ${y})`} d="M0 4L-6 -1Q-5 -6 -2 -5Q0 -8 2 -5Q5 -6 6 -1ZM0 4V-4M0 4L-3 -3M0 4L3 -3" fill={fill} stroke="#c9775f" strokeWidth={0.8} strokeLinejoin="round" />;
/** 四人牌桌，230×130。原點在桌腳底部中央 */
export const HeartsTable: React.FC<HeartsTableProps> = React.memo(({variant = 'heart', trick, hands, loser, ...p}) => {
  const state = p.state ?? 'empty', on = state === 'playing', cards: Partial<Record<Seat, string>> = trick ?? (on ? DEMO_TRICK : {}), left = hands ?? (on ? DEMO_HANDS : {}), L = litOf(state, p.lit), f = toFrame(p.time ?? 0);
  return <Base {...p} variant={variant} rx={115} ry={50} cy={CCY} art={(k, tone) => <>
    <ellipse cy={CCY} rx={99} ry={37} fill="none" stroke={k.inner} strokeWidth={1.6} strokeDasharray={variant === 'heart' ? '1 200' : '2 5'} />
    {variant === 'heart' && <path d={HEARTS} fill={k.accent} />}
    {variant === 'spade' && <><g transform={`translate(0 ${CCY + 1}) scale(1 .62)`} opacity={0.9}><circle r={41} fill="none" stroke={k.accent} strokeWidth={2} /><Suit k="S" s={62} fill={k.accent} /><T x={0} y={12} size={26} fill={k.top}>Q</T></g></>}
    {variant === 'moon' && <><path d={`M8 ${CCY - 18}A24 19 0 1 0 8 ${CCY + 18}A30 22 0 0 1 8 ${CCY - 18}Z`} fill={k.accent} /><path d={[[-66, -96], [58, -104], [72, -62], [-52, -56], [34, -80]].map(([a, b]) => `M${a} ${b - 3}l1 2l3 1l-3 1l-1 2l-1 -2l-3 -1l3 -1Z`).join('')} fill={k.accent} /></>}
    {SEATS.map((s) => { const n = Math.min(5, Math.max(0, Math.floor(left[s] ?? 0))), [a, b] = HAND[s], v = s === 'e' || s === 'w'; return n > 0 && <g key={s} transform={`translate(${a} ${b})`} fill={tone('#6d4590')} stroke={tone('#f3dcff')} strokeWidth={1}>{Array.from({length: n}, (_, i) => { const q = i - (n - 1) / 2; return v ? <rect key={i} x={-8} y={q * 5.4 - 5} width={16} height={10} rx={2} /> : <rect key={i} x={q * 7 - 5.5} y={-5.5} width={11} height={11} rx={2} />; })}</g>; })}
    {SEATS.map((s) => { const c = cards[s], [a, b, r] = SPOT[s]; return c && <g key={s} transform={`translate(${a} ${b}) rotate(${r}) scale(.2 .155)`}><Card card={c} /></g>; })}
    {variant === 'moon' && SEATS.map((s) => cards[s] && <Shell key={s} x={SPOT[s][0] + 8} y={SPOT[s][1] - 8} fill="#ffc9b0" />)}
    {state === 'finished' && !trick && <g>{[[-24, -86, -14], [-6, -76, 8], [18, -87, 20], [30, -76, -6]].map(([a, b, r], i) => <g key={i} transform={`translate(${a} ${b}) rotate(${r}) scale(.2 .155)`}><Card /></g>)}</g>}
    {state === 'finished' && loser && <g transform={`translate(${{n: 0, s: 0, e: 72, w: -72}[loser]} ${{n: -110, s: -52, e: -80, w: -80}[loser]}) scale(.2 .155)`}><Card card="QS" glow={C.red} /></g>}
  </>} over={variant === 'spade' && [-52, 52].map((a) => <g key={a} transform={`translate(${a} -112)`}><ellipse cy={2} rx={7} ry={2.8} fill="#c9942f" /><rect x={-3} y={-10} width={6} height={12} rx={2} fill="#fff4dc" />{L > 0 && <g opacity={L}><circle cy={-15} r={11} fill="#ffd27a" opacity={0.35 + (f ? 0.1 * Math.sin(f / 4 + a) : 0)} /><path d="M0 -22Q5 -15 0 -10Q-5 -15 0 -22Z" fill="#ffb347" /></g>}</g>)} />;
});
HeartsTable.displayName = 'HeartsTable';

/** 座位上的化身；false 或不給是空位 */
export type SeatPlayer = Omit<SeatedAvatarProps, 'x' | 'y' | 'view' | 'flip' | 'time'> | false;
type SetProps = {/** 圓凳（含空位）；換成自己的椅子時設 false */ stools?: boolean};
const Sitter: React.FC<{spot: SeatSpot; who?: SeatPlayer; mood: SeatMood; crown: boolean; reach?: number; time?: number; seed: number; stools: boolean}> = ({spot, who, mood, crown, reach, time, seed, stools}) => (who ? <SeatedAvatar mood={mood} crown={crown} reach={reach} seed={seed} stool={stools} {...who} {...spot} time={time} /> : stools ? <Stool x={spot.x} y={spot.y} /> : null);

export type ReversiTableSetProps = Omit<ReversiTableProps, 'scale'> & SetProps & {scale?: number; /** 左邊的黑棋 */ black?: SeatPlayer; /** 右邊的白棋 */ white?: SeatPlayer; /** 輪到誰，那一位會思考 */ turn?: Color; /** 正在伸手下棋 0~1，配合 turn */ reach?: number; /** 贏家，draw 是平手；剛比完又沒給時，用 cells 的棋子數判斷 */ winner?: Color | 'draw'};
/** 兩人棋桌加上兩個座位，前後順序已排好。整組寬約 310、高約 145；和其他東西排前後時用桌子的 y */
export const ReversiTableSet: React.FC<ReversiTableSetProps> = ({x = 0, y = 0, scale = 1, black, white, turn, reach, winner, stools = true, state = 'empty', ...p}) => {
  const b = cellsOf(state, p.cells), nb = count(b, 'B'), nw = count(b, 'W'), win = state !== 'finished' ? undefined : winner ?? (nb === nw ? 'draw' : nb > nw ? 'B' : 'W');
  const mood = (c: Color): SeatMood => (win === 'draw' ? 'ok' : win ? (win === c ? 'happy' : 'sad') : state === 'playing' && turn === c ? 'think' : 'ok');
  return <g transform={`translate(${x} ${y}) scale(${scale})`}><ReversiTable {...p} state={state} />{(['B', 'W'] as const).map((c, i) => <Sitter key={c} spot={REVERSI_SEATS[c === 'B' ? 'w' : 'e']} who={c === 'B' ? black : white} mood={mood(c)} crown={win === c} reach={turn === c ? reach : 0} time={p.time} seed={i * 3 + 1} stools={stools} />)}</g>;
};

export type HeartsTableSetProps = Omit<HeartsTableProps, 'scale'> & SetProps & {scale?: number; players?: Partial<Record<Seat, SeatPlayer>>; turn?: Seat; reach?: number; /** 贏家，可以多位 */ winner?: Seat | Seat[]};
/** 四人牌桌加上四個座位，前後順序已排好。整組寬約 350、高約 220 */
export const HeartsTableSet: React.FC<HeartsTableSetProps> = ({x = 0, y = 0, scale = 1, players = {}, turn, reach, winner, stools = true, state = 'empty', loser, ...p}) => {
  const end = state === 'finished', wins = end ? ([] as Seat[]).concat(winner ?? []) : [];
  const sit = (s: Seat, i: number) => <Sitter key={s} spot={CARD_SEATS[s]} who={players[s]} mood={wins.includes(s) ? 'happy' : end && loser === s ? 'sad' : state === 'playing' && turn === s ? 'think' : 'ok'} crown={wins.includes(s)} reach={turn === s ? reach : 0} time={p.time} seed={i * 3 + 1} stools={stools} />;
  return <g transform={`translate(${x} ${y}) scale(${scale})`}>{sit('n', 0)}<HeartsTable {...p} state={state} loser={loser} />{sit('w', 1)}{sit('e', 2)}{sit('s', 3)}</g>;
};
