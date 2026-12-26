import React from 'react';
import type {GroundColors, GroundKind, ShoreTheme, TimeOfDay} from './tokens';
import {CORNERS, GROUND_ORDER, GroundSeam, GroundTile, SIDES, ShoreCorner, ShoreEdge, TILE_H, TILE_W} from './terrain';
import type {Corner, GroundSeamProps, GroundTileProps, ShoreCornerProps, ShoreEdgeProps, Side} from './terrain';

/** 地圖的字元：g 草地、s 沙地、t 石板、w 木棧板，其他字元（建議用 .）是海 */
export const GROUND_CHARS: Record<string, GroundKind> = {g: 'grass', s: 'sand', t: 'stone', w: 'wood'};
export type Zone = {/** 左上角那一格的 [欄, 列]，可以是負數 */ at: [number, number]; cells: string[]};
/** 把多個區（例如 4×3）拼成一張地圖。後面的區蓋過前面的區；offset 傳給 IslandMap，加新的區時舊的花樣就不會變 */
export const joinZones = (zones: Zone[]): {cells: string[]; offset: [number, number]} => {
  const c0 = Math.min(...zones.map((z) => z.at[0])), r0 = Math.min(...zones.map((z) => z.at[1])), c1 = Math.max(...zones.map((z) => z.at[0] + Math.max(...z.cells.map((s) => s.length)))), r1 = Math.max(...zones.map((z) => z.at[1] + z.cells.length));
  const out = Array.from({length: r1 - r0}, () => Array<string>(c1 - c0).fill('.'));
  for (const z of zones) z.cells.forEach((s, r) => [...s].forEach((ch, c) => { if (GROUND_CHARS[ch]) out[z.at[1] - r0 + r][z.at[0] - c0 + c] = ch; }));
  return {cells: out.map((q) => q.join('')), offset: [c0, r0]};
};
export const islandSize = (cells: string[]) => ({width: Math.max(0, ...cells.map((s) => s.length)) * TILE_W, height: cells.length * TILE_H});
/** 某一格的底部中央；整張地圖的原點也是底部中央 */
export const cellAt = (cells: string[], col: number, row: number): [number, number] => { const {width, height} = islandSize(cells); return [(col + 0.5) * TILE_W - width / 2, (row + 1) * TILE_H - height]; };

type Keyed<T> = T & {key: string};
export type IslandLayout = {tiles: Keyed<GroundTileProps>[]; seams: Keyed<GroundSeamProps>[]; edges: Keyed<ShoreEdgeProps>[]; corners: Keyed<ShoreCornerProps>[]};
const STEP: Record<Side, [number, number]> = {n: [0, -1], e: [1, 0], s: [0, 1], w: [-1, 0]};
const OPPOSITE: Record<Side, Side> = {n: 's', e: 'w', s: 'n', w: 'e'};
const hash = (a: number, b: number, c: number) => (Math.imul(a + 101, 73856093) ^ Math.imul(b + 211, 19349663) ^ Math.imul(c + 7, 83492791)) >>> 12;
/** 由地圖算出每一塊地面、收邊、直邊與轉角的 props，可以自己畫，也可以交給 IslandMap */
export const islandLayout = (cells: string[], {seed = 0, offset = [0, 0]}: {seed?: number; offset?: [number, number]} = {}): IslandLayout => {
  const kind = (c: number, r: number): GroundKind | undefined => GROUND_CHARS[cells[r]?.[c]], rows = cells.length, cols = Math.max(0, ...cells.map((s) => s.length));
  const h = (c: number, r: number, k: number) => hash(c + offset[0], r + offset[1], k + seed * 8), o: IslandLayout = {tiles: [], seams: [], edges: [], corners: []};
  for (let r = -1; r <= rows; r++) for (let c = -1; c <= cols; c++) {
    const me = kind(c, r), [x, y] = cellAt(cells, c, r), id = `${c + offset[0]},${r + offset[1]}`, near = (s: Side) => kind(c + STEP[s][0], r + STEP[s][1]);
    if (me) {
      o.tiles.push({key: id, x, y, kind: me, seed: h(c, r, 0), edges: [near('n') === me ? h(c, r, 1) : -1, near('e') === me ? h(c + 1, r, 2) : -1, near('s') === me ? h(c, r + 1, 1) : -1, near('w') === me ? h(c, r, 2) : -1]});
      for (const s of SIDES) { const q = near(s); if (q && GROUND_ORDER[me] > GROUND_ORDER[q]) o.seams.push({key: id + s, x, y, kind: me, side: s, seed: h(c, r, 3 + SIDES.indexOf(s))}); }
      continue;
    }
    // 海的格子：看四周的陸地決定要畫哪些邊
    for (const s of SIDES) if (near(s)) {
      const ends: [Side, Side] = s === 'n' || s === 's' ? ['w', 'e'] : ['n', 's'], [dx, dy] = STEP[s];
      o.edges.push({key: id + s, x: x + dx * TILE_W, y: y + dy * TILE_H, side: OPPOSITE[s], trim: [!!near(ends[0]), !!near(ends[1])]});
    }
    for (const k of CORNERS) {
      const v = k[0] as Side, u = k[1] as Side, a = near(v), b = near(u), dc = STEP[u][0], dr = STEP[v][1];
      if (a && b) o.corners.push({key: id + k, x, y, type: 'inner', corner: k});
      else if (!a && !b && kind(c + dc, r + dr)) o.corners.push({key: id + k, x: x + dc * TILE_W, y: y + dr * TILE_H, type: 'outer', corner: `${OPPOSITE[v]}${OPPOSITE[u]}` as Corner});
    }
  }
  // 收邊的疊法：沙先畫、草後畫
  o.seams.sort((a, b) => GROUND_ORDER[a.kind!] - GROUND_ORDER[b.kind!]);
  return o;
};

const FOAM_CSS = '@keyframes op-foam{50%{stroke-width:5.4px}}.op-foam-on .op-foam{animation:op-foam 4s ease-in-out infinite}@media(prefers-reduced-motion:reduce){.op-foam-on .op-foam{animation:none}}';
export type IslandMapProps = {
  /** 地圖的底部中央 */ x?: number; y?: number; scale?: number; /** 每列一個字串，見 GROUND_CHARS */ cells: string[]; mode?: TimeOfDay; seed?: number; /** joinZones 回傳的 offset */ offset?: [number, number];
  /** 浪花用 CSS 動畫，不必每格重畫 React */ css?: boolean; colors?: Partial<Record<GroundKind, Partial<GroundColors>>>; shoreTheme?: Partial<ShoreTheme>;
  /** 站在島上的東西（地圖座標，請依 y 由小到大排） */ children?: React.ReactNode;
};
const Land = React.memo<Omit<IslandMapProps, 'x' | 'y' | 'scale' | 'children'>>(({cells, mode = 'day', seed, offset, css, colors, shoreTheme}) => {
  const id = cells.join('/'), ox = offset?.[0] ?? 0, oy = offset?.[1] ?? 0;
  // eslint-disable-next-line react-hooks/exhaustive-deps
  const o = React.useMemo(() => islandLayout(cells, {seed, offset: [ox, oy]}), [id, seed, ox, oy]);
  return (
    <g className={css ? 'op-foam-on' : undefined}>{css && <style>{FOAM_CSS}</style>}
      {o.tiles.map(({key, ...p}) => <GroundTile key={key} {...p} mode={mode} colors={colors?.[p.kind!]} />)}
      {o.seams.map(({key, ...p}) => <GroundSeam key={key} {...p} mode={mode} colors={colors?.[p.kind!]} />)}
      {o.edges.map(({key, ...p}) => <ShoreEdge key={key} {...p} mode={mode} theme={shoreTheme} />)}
      {o.corners.map(({key, ...p}) => <ShoreCorner key={key} {...p} mode={mode} theme={shoreTheme} />)}
    </g>
  );
});
Land.displayName = 'Land';
/** 用一張文字地圖拼出整座島：地面、材質收邊、沙灘、浪花 */
export const IslandMap: React.FC<IslandMapProps> = ({x = 0, y = 0, scale = 1, children, ...p}) => <g transform={`translate(${x} ${y}) scale(${scale})`}><Land {...p} />{children}</g>;
