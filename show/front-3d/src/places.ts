// Written by live-world-ring/tools/ring.py from island-places.json. Change the numbers there, not here.
/** Middle of each island, seen from the middle of 入口島: x to the east, y to the south, in widths and heights of an island. */
export const PLACES: Record<string, [number, number]> = {"gate": [0, 0], "armies": [-0.7, -2.5], "reversi": [0.7, -2.5], "hearts": [1.95, -1.3], "ninetynine": [2.3, 0], "bluff": [-1.95, -1.3], "market": [0.7, 2.5], "lighthouse": [-0.7, 2.5], "onsen": [-1.95, 1.3], "snow": [-2.3, 0], "football": [1.95, 1.3]};
/** What one unit is in the 3D world. */
const UNIT = [180, 150], SMALL: [number, number][] = [[-1.8, -2.3], [1.78, -2.4], [-1.75, 2.38], [1.87, 2.25]];
let small = 0;
export const settle = (q: {id: string; x: number; z: number}) => { const at = q.id ? PLACES[q.id] : SMALL[small++]; if (!at) throw new Error('no place for ' + q.id); q.x = at[0] * UNIT[0]; q.z = 8 + at[1] * UNIT[1]; };
