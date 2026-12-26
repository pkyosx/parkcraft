/** 黑白棋規則小工具（影片裡沒有，為了網頁方便新增；用影片的真實棋譜逐手比對過翻子結果） */
export type Color = 'B' | 'W';
/** 盤面：8 個字串，每個 8 字元；'.' 空格、'B' 黑、'W' 白。座標 x、y 皆從 1 開始，左上角為 (1,1) */
export type Cells = string[];
export type Pt = [number, number];
export type Move = {x: number; y: number; color: Color; flips: Pt[]; /** 每顆從落盤後第幾格開始翻，順序同 flips；沒給就由近到遠 */ starts?: number[]; /** 棋子從哪裡飛來（棋盤 800 單位座標）；不給就直接落下 */ from?: Pt};

export const START: Cells = ['........', '........', '........', '...WB...', '...BW...', '........', '........', '........'];
export const at = (b: Cells, x: number, y: number) => b[y - 1]?.[x - 1];
export const opponent = (c: Color): Color => (c === 'B' ? 'W' : 'B');
export const flipsFor = (b: Cells, x: number, y: number, color: Color): Pt[] => {
  if (at(b, x, y) !== '.') return [];
  const out: Pt[] = [];
  for (let dx = -1; dx <= 1; dx++) for (let dy = -1; dy <= 1; dy++) {
    if (!dx && !dy) continue;
    const run: Pt[] = [];
    let i = x + dx, j = y + dy;
    while (at(b, i, j) === opponent(color)) { run.push([i, j]); i += dx; j += dy; }
    if (run.length && at(b, i, j) === color) out.push(...run);
  }
  return out;
};
export const legalMoves = (b: Cells, color: Color): Move[] => {
  const out: Move[] = [];
  for (let y = 1; y <= 8; y++) for (let x = 1; x <= 8; x++) { const flips = flipsFor(b, x, y, color); if (flips.length) out.push({x, y, color, flips}); }
  return out;
};
export const applyMove = (b: Cells, m: Move): Cells => { const g = b.map((r) => [...r]); ([[m.x, m.y], ...m.flips] as Pt[]).forEach(([x, y]) => { g[y - 1][x - 1] = m.color; }); return g.map((r) => r.join('')); };
export const count = (b: Cells, c: Color) => b.join('').split(c).length - 1;
