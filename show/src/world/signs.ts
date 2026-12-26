export type Rect = [number, number, number, number];
const BOARD: Rect = [-172, -262, 138, 80], ON_TABLE: Rect = [64, -272, 44, 44];

/** Small things that stand in front of the others in a cell picture, which the areas in cells.json do not reach. */
export const SMALL: Record<string, Record<string, Rect[]>> = {snow: {snowmen: [[-108, -125, 74, 76], [56, -102, 70, 85]]}};

/** The lettering in the cell pictures, with a margin, where it is a sign that visitors read: x, y, width, height. */
export const SIGNS: Record<string, Record<string, Rect[]>> = {
  gate: {arch: [[-130, -312, 260, 78]], jail: [[-38, -270, 60, 38]], juice: [[-68, -266, 85, 39]], wall: [[-126, -263, 88, 40], [52, -284, 146, 52]], exam: [[-85, -304, 108, 44]], pier: [BOARD]},
  reversi: {castlegate: [[-51, -217, 102, 45]], signup: [[-66, -264, 132, 46]], snacks: [[-131, -266, 62, 39], [58, -266, 85, 39]], pier: [BOARD], lawntable: [[-22, -250, 44, 44]], gardentable: [[-22, -260, 44, 44]], seatable: [[-22, -250, 44, 44]]},
  hearts: {tentdoor: [[-58, -187, 117, 41]], signup: [[-66, -264, 132, 46]], snacks: [[-142, -266, 85, 39], [58, -266, 85, 39], [-42, -243, 84, 33]], pier: [BOARD], hearttable: [ON_TABLE], spadetable: [ON_TABLE], moontable: [ON_TABLE]},
  lighthouse: {pier: [BOARD]},
  snow: {cabin: [[-58, -206, 92, 35]], cocoa: [[-41, -211, 82, 38]], pier: [[-200, -270, 160, 90]]},
  ninetynine: {signup: [[-50, -80, 100, 42]], snacks: [[-118, -101, 52, 34], [65, -101, 70, 34]], calmbench: [[-18, -165, 112, 35]], pier: [[-200, -270, 160, 90]]},
};
