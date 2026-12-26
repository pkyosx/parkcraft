import React, {useMemo} from "react";
import {at, legalMoves} from "./kit/reversi";
import type {Cells, Color} from "./kit/reversi";

const CORNERS = [[1, 1], [8, 1], [1, 8], [8, 8]] as const;

export const outlookOf = (cells: Cells, color: Color) => ({
  moves: legalMoves(cells, color).length,
  corners: CORNERS.filter(([x, y]) => at(cells, x, y) === color).length,
});

/** Many discs in the middle of a match say little; places to play and corners say more. */
export function Outlook({cells, color, ended}: {cells: Cells; color: Color; ended: boolean}) {
  const {moves, corners} = useMemo(() => outlookOf(cells, color), [cells, color]);
  return (
    <dl className="outlook" data-color={color}>
      <div hidden={ended}><dt>可下</dt><dd>{moves} 處</dd></div>
      <div><dt>角落</dt><dd>{corners} 個</dd></div>
    </dl>
  );
}
