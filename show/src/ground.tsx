import React, {memo} from "react";
import {Boat, CastleIsland, Sea} from "./kit/islands";
import {ISLAND_THEME} from "./kit/tokens";
import {T} from "./kit/util";
import {CELL} from "./isle";
import type {Cell, Place} from "./isle";

const DAY = ISLAND_THEME.day;
const FILL: Record<string, string> = {grass: DAY.grass, sand: "#ffedc6", stone: "#e4d3e6", dock: "#b9805a"};
const box = ({col, row}: Cell) => ({x: CELL.x + col * CELL.w, y: CELL.y + row * CELL.h});

const Castle = memo(({time}: {time: number}) => (
  <g clipPath="url(#castle-only)"><CastleIsland x={966} y={424} scale={0.68} mode="day" lit={1} liveText="" sign="黑白棋" time={time}
    theme={{foam: FILL.stone, rock: FILL.stone, sand: FILL.stone, sandEdge: FILL.stone, grass: FILL.stone, grassEdge: FILL.stone}} /></g>
));

/** Stand-in ground until the art for an island seen from above exists. */
export const Ground = memo(({cells, time}: {cells: Cell[]; time: number}) => (
  <>
    <defs><clipPath id="castle-only"><rect x={761} y={0} width={560} height={382} /></clipPath></defs>
    <Sea mode="day" css h={1130} horizon={170} mountains={false} sun={false} />
    <g>
      <g strokeLinejoin="round">
        {([[34, 74, DAY.foam, 0.45], [22, 52, DAY.sandEdge, 1], [8, 52, DAY.sand, 1]] as const).map(([drop, width, color, opacity]) => (
          <g key={drop} fill={color} stroke={color} strokeWidth={width} opacity={opacity}>
            {cells.filter(({ground}) => ground !== "dock").map((cell) => <rect key={cell.id} {...box(cell)} y={box(cell).y + drop} width={CELL.w} height={CELL.h} rx={30} />)}
          </g>
        ))}
      </g>
      {cells.map((cell) => {
        const {x, y} = box(cell);
        const dock = cell.ground === "dock";
        return (
          <g key={cell.id}>
            {dock && [0.12, 0.5, 0.88].map((at) => <path key={at} d={`M${x + CELL.w * at} ${y + CELL.h - 20}v64`} stroke="#8a5a3c" strokeWidth={18} strokeLinecap="round" />)}
            <rect x={x + 7} y={y + 7} width={CELL.w - 14} height={CELL.h - 14} rx={dock ? 14 : 44} fill={FILL[cell.ground]} />
            {dock && <path d={[1, 2, 3, 4, 5].map((n) => `M${x + 12} ${y + n * CELL.h / 6}h${CELL.w - 24}`).join("")} stroke="#8a5a3c" strokeWidth={4} opacity={0.6} />}
          </g>
        );
      })}
    </g>
    <Castle time={time} />
  </>
));

const Berth = memo(({time}: {time: number}) => <Boat x={80} y={1010} scale={0.42} time={time} passenger={false} />);
export const Harbour = ({time}: {time: number}) => <Berth time={Math.floor(time * 10) / 10} />;

const wood = "#a8714b";
const dark = "#7d5238";
const Stall = ({top, children}: {top: string; children: React.ReactNode}) => (
  <g>
    <ellipse cy={2} rx={84} ry={12} opacity={0.2} />
    <path d="M-66 0V-126M66 0V-126" stroke={dark} strokeWidth={9} />
    <rect x={-76} y={-56} width={152} height={56} rx={8} fill={wood} />
    <rect x={-82} y={-64} width={164} height={14} rx={7} fill="#fff4dc" />
    {children}
    {[0, 1, 2, 3, 4].map((n) => <path key={n} d={`M${-90 + n * 36} -142h36v26a18 14 0 0 1 -36 0z`} fill={n % 2 ? "#fff4dc" : top} />)}
  </g>
);
export const Cup = () => <g><path d="M-13 -34h26l-4 34h-18z" fill="#6fd9c8" /><path d="M-15 -36h30" stroke="#fff4dc" strokeWidth={6} strokeLinecap="round" /><path d="M3 -38l7 -20" stroke="#ff7d61" strokeWidth={5} strokeLinecap="round" /></g>;
export const Popcorn = () => <g>{[[-9, -36], [0, -43], [9, -36]].map(([x, y]) => <circle key={x} cx={x} cy={y} r={9} fill="#fff1b8" />)}<path d="M-16 -34h32l-5 34h-22z" fill="#fffaf0" /><path d="M-9 -34l2 34M9 -34l-2 34" stroke="#d8505a" strokeWidth={7} /></g>;

const Chair = () => <g><ellipse cy={2} rx={48} ry={8} opacity={0.2} /><path d="M-32 0V-34M32 0V-34" stroke={dark} strokeWidth={9} strokeLinecap="round" /><rect x={-42} y={-108} width={84} height={66} rx={18} fill="#ff9d7e" /><rect x={-46} y={-48} width={92} height={18} rx={9} fill="#d8674f" /></g>;

/** The board only shows that a game is on; the moves are in the small window. */
const Board = ({on}: {on: boolean}) => (
  <g>
    <ellipse cy={4} rx={92} ry={14} opacity={0.2} />
    <path d="M-48 0L-34 -44M48 0L34 -44" stroke={dark} strokeWidth={11} strokeLinecap="round" />
    <ellipse cy={-50} rx={82} ry={32} fill={dark} /><ellipse cy={-58} rx={82} ry={32} fill={wood} />
    <path d="M-34 -78H34L46 -42H-46Z" fill="#2d8a70" stroke="#4b2f6e" strokeWidth={5} strokeLinejoin="round" />
    <path d="M-38 -66H38M-42 -54H42M-12 -78L-16 -42M12 -78L16 -42" stroke="#1e6b56" strokeWidth={2} />
    {on && ([[-14, -61, 1], [5, -61, 0], [-16, -50, 0], [6, -49, 1], [26, -60, 1]] as const).map(([x, y, white]) => <ellipse key={`${x}${y}`} cx={x} cy={y} rx={8} ry={4.5} fill={white ? "#fff8ea" : "#231b3a"} />)}
  </g>
);

export const Thing = memo(({place, on}: {place: Place; on: boolean}) => {
  switch (place.kind) {
    case "table": return <Board on={on} />;
    case "chair": return <Chair />;
    case "drinks": return <Stall top="#4fbfae"><g transform="translate(-34 -64)"><Cup /></g><g transform="translate(4 -64)"><Cup /></g></Stall>;
    case "popcorn": return <Stall top="#e0565f"><g transform="translate(-34 -64)"><Popcorn /></g><g transform="translate(6 -64)"><Popcorn /></g></Stall>;
    case "signup": return <Stall top="#8768bd"><T x={0} y={-20} size={26} fill="#fff4dc">報名</T></Stall>;
    default: return null;
  }
});
