import type {Box} from "./room";

/** What may not begin a row: it stays with the word before it, even if that row gets a little longer. */
const CLOSES = "。，！？、；：」』）》〉】”’…～．,.!?;:)]";

/** Breaks a text into rows of at most `width`, as `measure` has it. */
export function rowsOf(text: string, width: number, measure: (text: string) => number): string[] {
  const rows = [""];
  for (const char of text) {
    const last = rows.length - 1;
    if (rows[last] && measure(rows[last] + char) > width && !CLOSES.includes(char)) rows.push(char);
    else rows[last] += char;
  }
  return rows;
}

/** The first `most` rows; dots at the end tell that there is more. */
export function cut(rows: string[], most: number, width: number, measure: (text: string) => number): string[] {
  if (rows.length <= most) return rows;
  const last = [...rows[most - 1]];
  while (last.length && (CLOSES.includes(last[last.length - 1]) || measure(`${last.join("")}…`) > width)) last.pop();
  return [...rows.slice(0, most - 1), `${last.join("")}…`];
}

/** Between two rows of names, in pixels. */
const GAP = 2;
/** The first place for a name that is `free`: under the feet, or over a head whose feet are behind a table; then the next rows, also moved to the side, and at last the other end. */
export function nameAt({x, y, size, over}: {x: number; y: number; size: number; over: boolean}, {w, h}: {w: number; h: number}, free: (box: Box, first: boolean) => boolean): Box | null {
  const head = y - size * 0.78 - h, foot = y + 3, step = h + GAP;
  const rows = over ? [head, head - step] : [foot, foot + step, foot + 2 * step, head, head - step];
  const places = [[0, rows[0]], ...rows.flatMap((top, n) => (n ? [0, -0.3, 0.3] : [-0.3, 0.3]).map((aside) => [aside * w, top]))];
  const at = places.map(([aside, top]) => ({x: x - w / 2 + aside, y: top, w, h})).findIndex((box, n) => free(box, !n));
  return at < 0 ? null : {x: x - w / 2 + places[at][0], y: places[at][1], w, h};
}
