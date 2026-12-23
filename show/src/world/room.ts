export type Box = {x: number; y: number; w: number; h: number; /** How much worse it is to cover this than anything else. */ weight?: number};
export const overlap = (a: Box, b: Box) => Math.max(0, Math.min(a.x + a.w, b.x + b.w) - Math.max(a.x, b.x)) * Math.max(0, Math.min(a.y + a.h, b.y + b.h) - Math.max(a.y, b.y));
export const covers = (box: Box, avoid: Box[]) => avoid.reduce((sum, other) => sum + overlap(box, other) * (other.weight ?? 1), 0);

/** The spot that covers least, and the nearest of those. `now` is kept unless another is clearly better. */
export function bestSpot({w, h}: {w: number; h: number}, spots: {x: number; y: number; far: number}[], avoid: Box[], now?: number): number {
  let best = 0;
  let least = Infinity;
  spots.forEach(({x, y, far}, n) => {
    const cost = covers({x, y, w, h}, avoid) + far * w * h * 0.002 - (n === now ? w * h * 0.12 : 0);
    if (cost < least) [best, least] = [n, cost];
  });
  return best;
}
