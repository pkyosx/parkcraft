import React from 'react';
import {C, MOTION, PIER_THEME, TAG_COLORS} from './tokens';
import type {IslandMode, PierTheme} from './tokens';
import {FitText, T, clamp01, fitText, lerp, textWidth, toFrame, useSvgId} from './util';
import {Glow} from './island-base';
import {Chip} from './scenes';
import {AI_STRIDE, AiWalker} from './walker';
import type {AiWalkerProps} from './walker';

export type FerryRow = {/** 左欄，例如時間 */ time?: string; /** 主要文字，例如目的地 */ to: string; /** 右側的狀態牌 */ status?: string; tone?: keyof typeof TAG_COLORS};
export type FerryBoardProps = {
  /** 看板底部中央 */ x?: number; y?: number; scale?: number; w?: number; title?: string; rows?: FerryRow[]; /** 最多顯示幾列，其餘合併成最後一行 */ maxRows?: number;
  /** 沒有船班時的文字 */ emptyText?: string; /** 還有更多船班時的文字 */ moreText?: (n: number) => string; mode?: IslandMode; theme?: Partial<PierTheme>;
};
const ROW = 48, HEAD = 64;
/** 看板高度，用來安排版面 */
export const ferryBoardHeight = (rows = 4) => HEAD + Math.max(1, rows) * ROW + 14;
/** 船班看板：文字全部由外面傳入，過長時先縮小再截斷。高度固定為 maxRows 列，換資料時版面不會跳動 */
export const FerryBoard: React.FC<FerryBoardProps> = ({x = 0, y = 0, scale = 1, w = 460, title = '船班', rows = [], maxRows = 4, emptyText = '目前沒有船班', moreText = (n) => `還有 ${n} 班`, mode = 'day', theme}) => {
  const k = {...PIER_THEME[mode], ...theme}, h = ferryBoardHeight(maxRows), L = -w / 2, over = rows.length > maxRows, shown = over ? rows.slice(0, maxRows - 1) : rows, timed = rows.some((r) => r.time), tw = timed ? 92 : 0, cap = w * 0.3;
  const line = (i: number) => -h + HEAD + i * ROW + ROW / 2 - 3;
  return (
    <g transform={`translate(${x} ${y}) scale(${scale})`}>
      <rect x={L} y={-h + 8} width={w} height={h} rx={26} fill={C.night} opacity={0.3} /><rect x={L} y={-h} width={w} height={h} rx={26} fill={k.board} stroke={k.frame} strokeWidth={9} />
      <FitText x={0} cy={-h + 35} text={title} width={w - 60} size={32} min={18} fill={k.title} />
      {Array.from({length: maxRows}, (_, i) => <rect key={i} x={L + 16} y={line(i) - 21} width={w - 32} height={42} rx={12} fill={k.row} />)}
      {!rows.length && <FitText x={0} cy={line(0)} text={emptyText} width={w - 60} size={24} min={16} fill={k.text} o={0.75} />}
      {shown.map((r, i) => {
        const tone = TAG_COLORS[r.tone ?? 'plain'], s = r.status ? fitText(r.status, {width: cap - 22, size: 21, min: 15}) : null, sw = s ? textWidth(s.lines[0]) * s.size + 22 : 0, a = L + 30 + tw, end = w / 2 - 26 - (s ? sw + 10 : 0);
        return <g key={i}>{r.time && <FitText x={L + 30} cy={line(i)} text={r.time} width={tw - 12} size={24} min={13} a="start" fill={k.title} />}<FitText x={a} cy={line(i)} text={r.to} width={end - a} size={25} min={17} a="start" fill={k.text} />
          {s && <g><rect x={w / 2 - 24 - sw} y={line(i) - 16} width={sw} height={32} rx={16} fill={tone.bg} /><T x={w / 2 - 24 - sw / 2} y={line(i) + s.size * 0.36} size={s.size} fill={tone.fg}>{s.lines[0]}</T></g>}</g>;
      })}
      {over && <FitText x={0} cy={line(maxRows - 1)} text={moreText(rows.length - shown.length)} width={w - 60} size={22} min={15} fill={k.text} o={0.75} />}
    </g>
  );
};

const GAP = 112, DECK = -58, AI = 0.5;
/** 碼頭寬度，依排隊位置的數量決定 */
export const pierWidth = (slots = 5) => slots * GAP + 150;
/** 第 i 個排隊位置（0 是最前面，靠近船），碼頭的座標 */
export const pierSlot = (i: number, slots = 5): [number, number] => [pierWidth(slots) / 2 - 80 - i * GAP, DECK];
/** 船停靠的位置（給 Boat 用 scale 0.5），碼頭的座標 */
export const pierBerth = (slots = 5): [number, number] => [pierWidth(slots) / 2 + 96, 6];
/** 建議的 viewBox，包含看板與停在右邊的船 */
export const pierViewBox = (slots = 5, boardRows = 4) => { const w = pierWidth(slots), h = 262 + ferryBoardHeight(boardRows); return `${-w / 2 - 24} ${-h} ${w + 236} ${h + 66}`; };
export type PierProps = {
  /** 水面中央 */ x?: number; y?: number; scale?: number; time?: number; mode?: IslandMode; /** 排隊位置數量；窄畫面建議 3 */ slots?: number;
  /** 排隊的 AI，第一個最靠近船；超過位置數量時在隊尾顯示「+N」 */ queue?: AiWalkerProps[];
  /** 0~1，整排往前走一格；第一個走到船邊。走完後由外面把第一個移出 queue、歸零 */ advance?: number;
  /** 看板內容；false 不畫看板 */ board?: Omit<FerryBoardProps, 'x' | 'y' | 'scale' | 'mode'> | false; /** 燈柱 0~1，預設傍晚亮 */ lantern?: number;
  /** 船或其他東西（碼頭的座標） */ children?: React.ReactNode; theme?: Partial<PierTheme>; idPrefix?: string;
};
/** 碼頭：排隊位置與船班看板 */
export const Pier: React.FC<PierProps> = ({x = 0, y = 0, scale = 1, time = 0, mode = 'day', slots = 5, queue = [], advance = 0, board = {}, lantern = mode === 'dusk' ? 1 : 0, children, theme, idPrefix}) => {
  const id = useSvgId(idPrefix), k = {...PIER_THEME[mode], ...theme}, f = toFrame(time), w = pierWidth(slots), l = -w / 2, more = queue.length - slots, go = clamp01(advance), bw = Math.min(board && board.w ? board.w : 470, w - 20), px = bw / 2 - 40, lamp = w / 2 - 22;
  const posts = Array.from({length: slots + 2}, (_, i) => l + 26 + (i * (w - 52)) / (slots + 1));
  return (
    <g transform={`translate(${x} ${y}) scale(${scale})`}><defs><Glow id={`${id}-glow`} /></defs>
      {board && <g><path d={`M${-px} -86V-262M${px} -86V-262`} stroke={k.post} strokeWidth={14} strokeLinecap="round" /><FerryBoard {...board} w={bw} y={-246} mode={mode} theme={theme} /></g>}
      {/* 橋墩、橋面 */}
      {posts.map((q, i) => <g key={i}><path d={`M${q} -30V12`} stroke={k.post} strokeWidth={18} strokeLinecap="round" /><ellipse cx={q} cy={12} rx={21 + Math.sin(f / 14 + i) * 2} ry={5} fill={k.foam} opacity={0.55} /></g>)}
      <rect x={l} y={-88} width={w} height={56} rx={12} fill={k.deck} /><path d={Array.from({length: Math.floor(w / 56) - 1}, (_, i) => `M${l + 56 * (i + 1)} -88V-36`).join('')} stroke={k.deckEdge} strokeWidth={4} opacity={0.6} /><rect x={l} y={-42} width={w} height={22} rx={9} fill={k.deckEdge} />
      {/* 燈柱 */}
      <path d={`M${lamp} -80V-176`} stroke={k.post} strokeWidth={10} strokeLinecap="round" /><rect x={lamp - 13} y={-206} width={26} height={34} rx={9} fill="#8f8aa8" />{lantern > 0 && <g opacity={clamp01(lantern)}><circle cx={lamp} cy={-189} r={78} fill={`url(#${id}-glow)`} /><rect x={lamp - 13} y={-206} width={26} height={34} rx={9} fill="#ffe98f" /></g>}
      {/* 排隊位置 */}
      {Array.from({length: slots}, (_, i) => <ellipse key={i} cx={pierSlot(i, slots)[0]} cy={DECK} rx={38} ry={10} fill="none" stroke={k.slot} strokeWidth={4} strokeDasharray="12 8" opacity={0.8} />)}
      {queue.slice(0, slots + (go > 0 ? 1 : 0)).map((q, i) => { const move = i ? GAP : 62, sx = pierSlot(i, slots)[0]; return { i, node: <AiWalker key={i} time={time + i * 0.7} {...q} scale={AI} x={lerp(sx, sx + move, go)} y={DECK} {...(go > 0 && go < 1 ? {pose: 'walk' as const, step: (go * move) / (AI_STRIDE * AI)} : {})} /> }; }).reverse().map((q) => q.node)}
      {more > 0 && go === 0 && <Chip x={pierSlot(slots - 1, slots)[0] - 100} y={DECK - 74} text={`+${more > 99 ? '99' : more}`} size={28} bg={C.panel} fg={C.cream} />}
      {children}
    </g>
  );
};
/** 往前走一格的建議秒數 */
export const PIER_STEP_SECONDS = MOTION.pier.stepUpFrames / MOTION.fps;
