import React, {createContext, useContext, useSyncExternalStore} from "react";
import {CARD_THEME, C} from "./kit/tokens";
import {Suit, rankOf, suitOf} from "./kit/cards";
import {T} from "./kit/util";

const KEY = "octopark-hands", CLOSED = "closed";
const listeners = new Set<() => void>();
const stored = () => { try { return localStorage.getItem(KEY) !== CLOSED; } catch { return true; } };
let open: boolean | undefined;
/** What this viewer sees right now; for drawing use useFaces, which follows the button. */
export const isOpen = () => open ??= stored();
/** Whether this viewer wants to see everybody's cards. Every table on the page follows. */
const useOpen = () => useSyncExternalStore((changed) => { listeners.add(changed); return () => listeners.delete(changed); }, isOpen);
/** Tables too small for cards that can be read keep the backs. */
export const Backs = createContext(false);
export const useFaces = () => useOpen() && !useContext(Backs);

export function HandsButton() {
  const shown = useOpen();
  const toggle = () => {
    open = !shown;
    try { localStorage.setItem(KEY, shown ? CLOSED : "open"); } catch { /* Private windows may refuse. */ }
    listeners.forEach((changed) => changed());
  };
  return <button type="button" className="hands" onClick={toggle}>{shown ? "蓋牌" : "亮牌"}</button>;
}

/** Where the open cards of one seat lie: rows around a point, never turned, so that they can be read. */
export type Rows = {x: number; y: number; columns: number};
const W = 48, H = 66;
function spot({x, y, columns}: Rows, n: number, count: number) {
  const rows = Math.ceil(count / columns), row = Math.floor(n / columns);
  const inRow = row === rows - 1 ? count - row * columns : columns;
  return {x: x + (n % columns - (inRow - 1) / 2) * W, y: y + (row - (rows - 1) / 2) * H};
}

/** Open hands for any card game. With `few`, only those cards show and the others are counted. */
export function OpenHands({hands, rows, few, special}: {hands: string[][]; rows: Rows[]; few?: (card: string) => boolean; /** These shine, so that everybody sees who has them. */ special?: (card: string) => boolean}) {
  return (
    <>{hands.map((cards, at) => {
      const faces = few ? cards.filter(few) : cards;
      const rest = cards.length - faces.length;
      const tiles = rest ? ["", ...faces] : faces;
      return cards.length > 0 && <g key={at} data-hand={at + 1} data-open={cards.join(" ")}>{tiles.map((card, n) => {
        const {x, y} = spot(rows[at], n, tiles.length);
        const red = "HD".includes(suitOf(card || "S"));
        return (
          <g key={card || "rest"} transform={`translate(${x} ${y})`}>
            {card && special?.(card) && <rect x={-W / 2 - 4} y={-H / 2 - 4} width={W + 8} height={H + 8} rx={14} fill={C.gold} />}
            <rect x={-W / 2 + 1.5} y={-H / 2 + 1.5} width={W - 3} height={H - 3} rx={9} fill={card ? CARD_THEME.face : CARD_THEME.back} stroke={card ? CARD_THEME.faceBorder : CARD_THEME.backBorder} strokeWidth={2} />
            {card ? <><T x={0} y={-3} size={31} fill={red ? CARD_THEME.red : CARD_THEME.black}>{rankOf(card)}</T><Suit k={suitOf(card)} y={16} s={22} /></> :
              <><T x={0} y={-2} size={30} fill={C.cream}>{String(rest)}</T><T x={0} y={21} size={20} fill={C.cream}>張</T></>}
          </g>
        );
      })}</g>;
    })}</>
  );
}
