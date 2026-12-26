/** 場景裡可以讓居民坐、躺、泡的位置。座標以該格底部中央為原點（一格 425×235，往上是負的） */
export type SeatKind = 'soak' | 'footbath' | 'sand' | 'chair' | 'bench' | 'step' | 'skate' | 'sled' | 'lie';
export type Seat = {kind: SeatKind; x: number; y: number; /** 只有 soak 用：人物倍率 */ scale?: number; /** 只有 chair 用 */ side?: 'back' | 'left' | 'right' | 'front'};

/** 牌桌四把椅子的底部位置（相對桌腳），畫圖和座位表共用 */
export const TABLE_CHAIRS = {back: [0, -80], left: [-112, -10], right: [112, -10], front: [0, 40]} as const;
export const REVERSE_CHAIRS = {back: [0, -108], left: [-134, -56], right: [134, -56], front: [0, -2]} as const;
/** 椅面比椅腳高多少 */
export const CHAIR_SEAT = 34;
const table = (dy: number, chairs: Record<string, readonly [number, number]> = TABLE_CHAIRS): Seat[] =>
  (['back', 'left', 'right', 'front'] as const).map((side) => ({kind: 'chair', side, x: chairs[side][0], y: chairs[side][1] + dy - CHAIR_SEAT}));
/** 長椅：底部中央 (x, y)、寬 w，坐兩個人 */
const bench = (x: number, y: number, w: number): Seat[] => [-1, 1].map((s) => ({kind: 'bench', x: x + (s * w) / 4, y: y - 28}));

export const SOAK_SEATS: Seat[] = [
  {kind: 'soak', x: -68, y: -122, scale: 0.82}, {kind: 'soak', x: 46, y: -136, scale: 0.82}, {kind: 'soak', x: -96, y: -66, scale: 1}, {kind: 'soak', x: 98, y: -82, scale: 0.96}, {kind: 'soak', x: 4, y: -54, scale: 1},
];
export const FOOTBATH_X = [-92, 0, 92];
export const SAND_MOUNDS: [number, number][] = [[-92, -132], [52, -104], [-62, -40]];

export const SEATS: Record<'onsen' | 'ninetynine' | 'bluff' | 'snow' | 'market', Record<string, Seat[]>> = {
  market: {
    noodles: [-92, -2, 88].map((x) => ({kind: 'bench', x, y: -38})),
    square: [...bench(-70, -108, 104), ...bench(74, -108, 104), ...bench(-74, -18, 104), ...bench(74, -18, 104)],
    seawall: [...bench(-96, -150, 104), ...bench(96, -150, 104), {kind: 'lie', x: 0, y: -132}],
  },
  snow: {
    pines: [...bench(14, -116, 92), ...bench(-60, -26, 82)],
    cabin: [...bench(-118, -20, 76), ...bench(78, -20, 76)],
    rink: [{kind: 'skate', x: -120, y: -88}, {kind: 'skate', x: -30, y: -140}, {kind: 'skate', x: 70, y: -74}, {kind: 'skate', x: 126, y: -128}],
    sledhill: [{kind: 'sled', x: -86, y: -214}, {kind: 'sled', x: 160, y: -28}],
    igloo: [{kind: 'lie', x: 95, y: -30}],
    wishbell: bench(110, -36, 100),
  },
  onsen: {
    cedar: [...bench(14, -116, 92), ...bench(-98, -28, 78)],
    bigpool: SOAK_SEATS,
    footbath: FOOTBATH_X.map((x) => ({kind: 'footbath', x, y: -108})),
    sandbath: SAND_MOUNDS.map(([x, y]) => ({kind: 'sand', x: x - 34, y: y - 8})),
    bamboo: bench(-22, -78, 96),
  },
  ninetynine: {
    steps: [{kind: 'step', x: 62, y: -116}],
    reversetable: table(-16, REVERSE_CHAIRS),
    cliffedge: table(-100),
    domino: bench(98, -44, 96),
    calmbench: [-60, 60].map((d) => ({kind: 'bench', x: 38 + d, y: -106})),
  },
  bluff: {
    masktable: table(-40),
    truthtable: table(-40),
    drytable: table(-40),
    confess: bench(104, -34, 104),
  },
};
