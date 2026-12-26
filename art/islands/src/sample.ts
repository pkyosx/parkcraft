import {applyMove, flipsFor, START} from "./reversi";
import type {Cells, Color, Move} from "./reversi";

/** 影片開場用的完整一局（60 手，真實可下的棋譜），格式 [x, y, 顏色] */
const RAW: [number, number, Color][] = [
  [4,3,"B"], [3,5,"W"], [2,6,"B"], [5,3,"W"], [6,2,"B"], [2,5,"W"], [2,4,"B"], [3,3,"W"], [4,2,"B"], [4,1,"W"],
  [3,1,"B"], [1,5,"W"], [5,1,"B"], [1,3,"W"], [2,3,"B"], [3,7,"W"], [1,7,"B"], [2,2,"W"], [2,1,"B"], [7,1,"W"],
  [4,8,"B"], [1,1,"W"], [6,3,"B"], [6,4,"W"], [7,3,"B"], [2,7,"W"], [2,8,"B"], [4,6,"W"], [6,5,"B"], [8,2,"W"],
  [8,3,"B"], [7,5,"W"], [8,1,"B"], [5,2,"W"], [6,1,"B"], [3,2,"W"], [8,5,"B"], [3,4,"W"], [4,7,"B"], [1,2,"W"],
  [1,4,"B"], [5,6,"W"], [1,6,"B"], [5,7,"W"], [5,8,"B"], [7,6,"W"], [8,7,"B"], [6,6,"W"], [7,4,"B"], [6,7,"W"],
  [6,8,"B"], [8,4,"W"], [3,6,"B"], [7,2,"W"], [7,7,"W"], [8,8,"B"], [7,8,"W"], [8,6,"B"], [1,8,"W"], [3,8,"W"],
];
export const SAMPLE_GAME: {before: Cells; move: Move; after: Cells}[] = [];
{
  let b = START;
  for (const [x, y, color] of RAW) { const move: Move = {x, y, color, flips: flipsFor(b, x, y, color)}; const after = applyMove(b, move); SAMPLE_GAME.push({before: b, move, after}); b = after; }
}
/** 影片第 3 段的示範局面（輪到黑棋） */
export const SAMPLE_BOARD: Cells = ["........",".....B..","WWWBB...",".WWWBBB.","BW.BWB..",".WWBBWBB","WWBBBBBB",".BB.WWWW"];
