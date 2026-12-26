/** Shapes on a grid of cells, to measure them without a browser: which cells an animal covers, and whether it holds together. */
const STEP = 3, LEFT = -210, TOP = -230, W = 146, H = 120;
export const at = (n) => [LEFT + (n % W + 0.5) * STEP, TOP + (Math.floor(n / W) + 0.5) * STEP];
export const CELL = STEP * STEP;

/** Lines of points; knows M L H V C Q T Z with absolute numbers, as shadow.ts writes them. */
export function flatten(d) {
  const lines = [];
  let line, x = 0, y = 0, cx = 0, cy = 0, before = '';
  const curve = (points) => { const n = 10; for (let i = 1; i <= n; i++) { let q = points; while (q.length > 1) q = q.slice(1).map(([a, b], k) => [q[k][0] + (a - q[k][0]) * i / n, q[k][1] + (b - q[k][1]) * i / n]); line.push(q[0]); } };
  for (const [, letter, rest] of d.matchAll(/([A-Za-z])([^A-Za-z]*)/g)) {
    const numbers = (rest.match(/-?[\d.]+/g) ?? []).map(Number), size = {M: 2, L: 2, H: 1, V: 1, C: 6, Q: 4, T: 2, Z: 0}[letter];
    if (size === undefined || size && (!numbers.length || numbers.length % size)) throw new Error(`cannot read ${letter}${rest} in ${d}`);
    if (letter === 'Z') { line.push(line[0]); [x, y] = line[0]; }
    for (let i = 0; i < numbers.length; i += size) {
      const n = numbers.slice(i, i + size);
      if (letter === 'M') lines.push(line = [n]);
      else if (letter === 'H') line.push([n[0], y]);
      else if (letter === 'V') line.push([x, n[0]]);
      else if (letter === 'L') line.push(n);
      else if (letter === 'C') curve([[x, y], [n[0], n[1]], [n[2], n[3]], [n[4], n[5]]]);
      else { [cx, cy] = letter === 'Q' ? n : 'QT'.includes(before) ? [2 * x - cx, 2 * y - cy] : [x, y]; curve([[x, y], [cx, cy], n.slice(-2)]); }
      [x, y] = line.at(-1); before = letter;
    }
  }
  return lines;
}
function cover(mask, {d, w}, move) {
  const lines = flatten(d).map((line) => line.map(move));
  for (let row = 0; row < H; row++) {
    const y = TOP + (row + 0.5) * STEP;
    if (!w) {
      const hits = [];
      for (const line of lines) for (let i = 0; i < line.length; i++) {
        const [[x1, y1], [x2, y2]] = [line[i], line[(i + 1) % line.length]];
        if (y1 <= y !== y2 <= y) hits.push([x1 + (y - y1) / (y2 - y1) * (x2 - x1), y2 > y1 ? 1 : -1]);
      }
      hits.sort((a, b) => a[0] - b[0]);
      let turns = 0, k = 0;
      for (let col = 0; col < W; col++) { const x = LEFT + (col + 0.5) * STEP; while (k < hits.length && hits[k][0] <= x) turns += hits[k++][1]; if (turns) mask[row * W + col] = 1; }
      continue;
    }
    for (const line of lines) for (let i = 1; i < line.length; i++) {
      const [[x1, y1], [x2, y2]] = [line[i - 1], line[i]], r = w / 2;
      if (y < Math.min(y1, y2) - r || y > Math.max(y1, y2) + r) continue;
      const long = (x2 - x1) ** 2 + (y2 - y1) ** 2;
      for (let col = Math.max(0, Math.floor((Math.min(x1, x2) - r - LEFT) / STEP)); col < W; col++) {
        const x = LEFT + (col + 0.5) * STEP;
        if (x > Math.max(x1, x2) + r) break;
        const p = long ? Math.max(0, Math.min(1, ((x - x1) * (x2 - x1) + (y - y1) * (y2 - y1)) / long)) : 0;
        if ((x - x1 - p * (x2 - x1)) ** 2 + (y - y1 - p * (y2 - y1)) ** 2 <= r * r) mask[row * W + col] = 1;
      }
    }
  }
}
export function maskOf(shapes, [px, py] = [0, 0], turn = 0) {
  const mask = new Uint8Array(W * H), [cos, sin] = [Math.cos(turn), Math.sin(turn)];
  for (const shape of shapes) cover(mask, shape, ([x, y]) => [px + (x - px) * cos - (y - py) * sin, py + (x - px) * sin + (y - py) * cos]);
  return mask;
}
export const union = (...masks) => masks[0].map((_, n) => Number(masks.some((mask) => mask[n])));
export const area = (mask) => mask.reduce((sum, on) => sum + on, 0) * CELL;
export const shared = (a, b) => area(a.map((on, n) => on & b[n]));
/** The pieces of a mask as lists of cells. */
export function pieces(mask, value = 1) {
  const seen = new Uint8Array(mask.length), found = [];
  for (let start = 0; start < mask.length; start++) {
    if (seen[start] || mask[start] !== value) continue;
    const list = [start]; seen[start] = 1;
    for (let i = 0; i < list.length; i++) { const n = list[i], col = n % W; for (const next of [col && n - 1, col < W - 1 && n + 1, n - W, n + W]) if (next !== false && next >= 0 && next < mask.length && !seen[next] && mask[next] === value) { seen[next] = 1; list.push(next); } }
    found.push(list);
  }
  return found;
}
/** Closed gaps: light that no edge lets out. */
export const gaps = (mask) => pieces(mask, 0).filter((list) => !list.some((n) => n < W || n >= W * (H - 1) || n % W === 0 || n % W === W - 1));
/** The mask as text, two rows of cells in one line. */
export function text(mask) {
  const rows = [];
  for (let row = 0; row < H; row += 2) rows.push(Array.from({length: W}, (_, col) => [' ', '▀', '▄', '█'][mask[row * W + col] + 2 * (mask[(row + 1) * W + col] ?? 0)]).join('').trimEnd());
  return rows.filter((row, n) => row || rows[n - 1]).join('\n');
}
