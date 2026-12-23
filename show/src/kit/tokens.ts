/** 設計規格：數值全部取自影片原始碼。tokens.css / tokens.json 由這個檔產生。 */
export const FPS = 30;

/** 主色盤 */
export const C = {
  ink: '#231b1e', night: '#17143a', night2: '#241f55', plum: '#4b2f6e', plum2: '#6d4590', dusk: '#e8706a', gold: '#ffc862', mint: '#6fd9c8',
  coral: '#ff7d61', cream: '#fff4dc', octo: '#f4b4bb', octoD: '#e79aa6', lilac: '#b9a7e8', red: '#ff5b6b', green: '#7fe0a0', panel: '#1b1838',
};

/** 影片實際算圖用的是 Noto Sans TC（Regular 400、Bold 700）。網頁請自行載入同名字體，見 README。 */
export const SANS = '"Noto Sans TC","PingFang TC","Microsoft JhengHei",sans-serif';
export const MONO = 'Menlo,Consolas,"Noto Sans TC",monospace';

export type BoardTheme = {
  shadow: string; frameOuter: string; frameInner: string; well: string; cellA: string; cellB: string; legs: string; label: string;
  black: DiscColors; white: DiscColors; discShadow: string;
};
export type DiscColors = {edge: string; face: string; ring: string; shineOpacity: number};
export const BOARD_THEME: BoardTheme = {
  shadow: '#000', frameOuter: '#7a4a63', frameInner: '#94607a', well: '#134b4e', cellA: '#33a097', cellB: '#2c908b', legs: '#5d3b52', label: '#ffe2ef',
  black: {edge: '#1a1630', face: '#322b56', ring: '#4b4279', shineOpacity: 0.35},
  white: {edge: '#d9cfb8', face: '#fff8ea', ring: '#eaddc2', shineOpacity: 0.9},
  discShadow: '#06302f',
};

export type CardTheme = {face: string; faceBorder: string; red: string; black: string; back: string; backBorder: string; backDash: string; backOcto: string; backEye: string};
export const CARD_THEME: CardTheme = {
  face: '#fffdf6', faceBorder: '#e6dcc6', red: '#e2445c', black: '#2a2440', back: '#6d4590', backBorder: '#f3dcff', backDash: '#b9a7e8', backOcto: '#f4b4bb', backEye: '#231b1e',
};

/** 化身的現成配色（影片裡用過的） */
export const AVATAR_COLORS = {coral: C.coral, mint: C.mint, gold: C.gold, blue: '#7aa7e8', grey: '#8f8aa8', pink: '#d99bd0', original: '#a79fc6'};
/** 名牌的底色與字色配對 */
export const TAG_COLORS = {coral: {bg: C.coral, fg: '#3a1510'}, mint: {bg: C.mint, fg: '#0f3a35'}, gold: {bg: C.gold, fg: C.ink}, plain: {bg: '#d9d4ea', fg: C.ink}, dark: {bg: C.panel, fg: C.cream}};

export const GRADIENTS = {
  dusk: ['#2b2a6b 0%', '#8a4a8c 42%', '#ee7f6c 72%', '#ffc27a 100%'], hall: ['#2a2560 0%', '#54397f 100%'], tent: ['#5c1f3f 0%', '#8f3850 100%'],
  lab: ['#1e3a5c 0%', '#3d6a83 100%'], nite: ['#0f1138 0%', '#3b2f72 100%'], sea: ['#8b4b86 0%', '#2b2358 100%'],
  skyDay: ['#5f9fe0 0%', '#a5d3f0 60%', '#fff0d2 100%'], seaDay: ['#58c4c0 0%', '#2a6f9c 100%'],
};

/** 海島系列（islands.html）的配色；dusk 的城堡取自影片外景的棋館，day 是同色系調亮 */
export const ISLAND_THEME = {
  day: {
    mountain: '#8fa3d8', cloud: '#fff8ea', sun: '#fff4c8', waves: ['#4db9b9', '#3fa9b3', '#3598ab', '#2d87a3', '#26769a'], crest: '#fff4dc', glint: '#e8fbf4',
    tower: '#8768bd', wall: '#7353a6', checkA: '#cdbbf0', checkB: '#4b2f6e', windowOff: '#3f2b66', rock: '#8c6b98', sand: '#ffe0a6', sandEdge: '#e2b878', grass: '#6cc9a0', grassEdge: '#45a588', leaf: '#3fae8c', foam: '#e8fbf4',
  },
  dusk: {
    mountain: '#6b3f77', cloud: '#ffc4b0', sun: '#ffe3aa', waves: ['#84477f', '#6f3f79', '#5a3670', '#472e66', '#36275c'], crest: '#ffb98a', glint: '#ffb98a',
    tower: '#5b3d86', wall: '#492f73', checkA: '#8f73c4', checkB: '#2d1f55', windowOff: '#2d1f55', rock: '#4a2c5e', sand: '#dd9a78', sandEdge: '#a8637a', grass: '#4f7f84', grassEdge: '#3a5f74', leaf: '#3a7a78', foam: '#e9b3b4',
  },
};
export type IslandMode = keyof typeof ISLAND_THEME;
export type IslandTheme = typeof ISLAND_THEME.day;

/** 帳篷島（傷心小棧）；配色取自影片的馬戲團帳篷 */
export const TENT_THEME = {
  day: {red: '#d84f55', cream: '#fff4dc', wallA: '#a8475a', wallB: '#7a2c4a', dark: '#4a1c38', sign: '#5a2548', signText: '#ffe2ea', suitRed: '#d8413c', suitBlack: '#2a2440', stall: '#6fd9c8'},
  dusk: {red: '#ac3c56', cream: '#efc9b8', wallA: '#83334f', wallB: '#5c2042', dark: '#351230', sign: '#43193f', signText: '#e8b9c6', suitRed: '#b52f42', suitBlack: '#2a2440', stall: '#4c9a99'},
};
/** 碼頭與船班看板 */
export const PIER_THEME = {
  day: {deck: '#c98d5f', deckEdge: '#a8714b', post: '#8a5a3c', slot: '#fff4dc', foam: '#e8fbf4', board: '#1b1838', row: '#2b2658', frame: '#6d4590', title: '#ffc862', text: '#fff4dc'},
  dusk: {deck: '#a3695a', deckEdge: '#7f4b50', post: '#5d3b52', slot: '#ffd9b8', foam: '#e9b3b4', board: '#17143a', row: '#27224f', frame: '#5b3d86', title: '#ffc862', text: '#fff4dc'},
};
export type TentTheme = typeof TENT_THEME.day;
/** 三種時段。原有的海島系列仍是 IslandMode（白天、傍晚）；地面、邊緣與獨立建築支援夜晚 */
export type TimeOfDay = 'day' | 'dusk' | 'night';
export const TIMES_OF_DAY: TimeOfDay[] = ['day', 'dusk', 'night'];
/** 獨立建築（CastleBuilding、TentBuilding）的夜晚配色 */
export const NIGHT_ISLAND_THEME: IslandTheme = {
  mountain: '#2c2a5e', cloud: '#6f6aa8', sun: '#fff4dc', waves: ['#24407a', '#20376e', '#1c2f62', '#182856', '#14214a'], crest: '#8fa9e0', glint: '#c9d8ff',
  tower: '#4a3a86', wall: '#3b2d70', checkA: '#8a78c8', checkB: '#1d1746', windowOff: '#1d1746', rock: '#2c2550', sand: '#80749f', sandEdge: '#544a7a', grass: '#2f6470', grassEdge: '#234c5e', leaf: '#28606a', foam: '#a9bdec',
};
export const NIGHT_TENT_THEME: TentTheme = {red: '#8c2f58', cream: '#bfb0cf', wallA: '#632a58', wallB: '#431c48', dark: '#210e2c', sign: '#2e1438', signText: '#d9b4d0', suitRed: '#a03050', suitBlack: '#1f1a3a', stall: '#3d7f92'};

/** 地面塊的四種材質 */
export type GroundKind = 'grass' | 'sand' | 'stone' | 'wood';
export const GROUND_KINDS: GroundKind[] = ['grass', 'sand', 'stone', 'wood'];
/** base 底色（石板、木棧板是縫的顏色）；a、b、c 是花樣的三個色階；line 細線；dotA、dotB 小點綴 */
export type GroundColors = {base: string; a: string; b: string; c: string; line: string; dotA: string; dotB: string};
export const GROUND_THEME: Record<TimeOfDay, Record<GroundKind, GroundColors>> = {
  day: {
    grass: {base: '#6cc9a0', a: '#62bf96', b: '#77d1aa', c: '#77d1aa', line: '#45a588', dotA: '#fff8ea', dotB: '#ffc862'},
    sand: {base: '#ffe0a6', a: '#fbd799', b: '#ffe8ba', c: '#ffe8ba', line: '#e8c284', dotA: '#fff8ea', dotB: '#ff9d86'},
    stone: {base: '#b9abd0', a: '#d8cee8', b: '#cfc3e2', c: '#e2daef', line: '#ab9cc5', dotA: '#8fcfae', dotB: '#8fcfae'},
    wood: {base: '#8f5f40', a: '#c98d5f', b: '#c18457', c: '#d2986a', line: '#ae7449', dotA: '#7a4e34', dotB: '#7a4e34'},
  },
  dusk: {
    grass: {base: '#5b8f86', a: '#52847f', b: '#669a8d', c: '#669a8d', line: '#3a6a70', dotA: '#ffd9b8', dotB: '#ffb35c'},
    sand: {base: '#e8a982', a: '#dd9c79', b: '#f0b78f', c: '#f0b78f', line: '#bf7f6e', dotA: '#ffe3c4', dotB: '#c9566a'},
    stone: {base: '#7a5788', a: '#a27ba6', b: '#97709d', c: '#ae87ae', line: '#744f82', dotA: '#5b8f86', dotB: '#5b8f86'},
    wood: {base: '#6a3f49', a: '#a3695a', b: '#985f54', c: '#ae7362', line: '#854f4c', dotA: '#5d3b52', dotB: '#5d3b52'},
  },
  night: {
    grass: {base: '#2f6470', a: '#2a5b69', b: '#366e78', c: '#366e78', line: '#1f4858', dotA: '#c9d8ff', dotB: '#ffd27a'},
    sand: {base: '#80749f', a: '#766a96', b: '#8b7fa9', c: '#8b7fa9', line: '#62577f', dotA: '#c9c4ea', dotB: '#a85f8c'},
    stone: {base: '#38305f', a: '#574c84', b: '#4e4479', c: '#61568f', line: '#3a3163', dotA: '#2f6470', dotB: '#2f6470'},
    wood: {base: '#33213f', a: '#61465f', b: '#583f58', c: '#6b4e67', line: '#46304a', dotA: '#2a1a36', dotB: '#2a1a36'},
  },
};
/** 島的邊緣：sand 乾沙、wet 濕沙、face 正面看得到的厚度、shallow 淺水、foam 浪花、water 建議搭配的海面底色 */
export type ShoreTheme = {sand: string; wet: string; face: string; shallow: string; foam: string; water: string};
export const SHORE_THEME: Record<TimeOfDay, ShoreTheme> = {
  day: {sand: '#ffe0a6', wet: '#f0c88c', face: '#cf9f66', shallow: '#7ed3cd', foam: '#f2fffa', water: '#3fa9b3'},
  dusk: {sand: '#e8a982', wet: '#cf8a74', face: '#95556c', shallow: '#a3648f', foam: '#ffd3bd', water: '#6f3f79'},
  night: {sand: '#80749f', wet: '#6a5f8b', face: '#3f3664', shallow: '#33508a', foam: '#b9caf5', water: '#20376e'},
};
export type PierTheme = typeof PIER_THEME.day;
/** 比賽桌的白天配色。top 桌面、inner 桌面上的線、rim 桌緣、edge 桌子側面、leg 桌腳、accent 圖案、bulb 沒亮的燈泡 */
export type TableTheme = {top: string; inner: string; rim: string; edge: string; leg: string; accent: string; bulb: string};
export const TABLE_THEME = {
  lawn: {top: '#f3cf9c', inner: '#e2b57e', rim: '#c98d5f', edge: '#a8714b', leg: '#8a5a3c', accent: '#6cc9a0', bulb: '#f6e3c6'},
  shade: {top: '#bfe3b4', inner: '#9fd09b', rim: '#5fb58c', edge: '#3d8f72', leg: '#8a5a3c', accent: '#2f8f6c', bulb: '#eaf6df'},
  sea: {top: '#d8eef2', inner: '#b3dbe6', rim: '#74b4d4', edge: '#4a8bb0', leg: '#8d7a68', accent: '#ff9d86', bulb: '#ffffff'},
  heart: {top: '#2f7f6d', inner: '#5db39d', rim: '#d84f55', edge: '#a83a48', leg: '#7a2c4a', accent: '#ff8a94', bulb: '#ffe2ea'},
  spade: {top: '#54418a', inner: '#7f69ba', rim: '#322b56', edge: '#1f1a3c', leg: '#4b2f6e', accent: '#cdbbf0', bulb: '#cfc3e2'},
  moon: {top: '#3d6f9e', inner: '#76a5cc', rim: '#efe2c6', edge: '#c9b48f', leg: '#9a836a', accent: '#fff0b8', bulb: '#ffffff'},
};
/** 傍晚、夜晚把白天配色混入的顏色與比例；桌子亮燈後會再混回白天配色 */
export const TABLE_SHADE: Record<TimeOfDay, [string, number]> = {day: ['#ffffff', 0], dusk: ['#7a3a6a', 0.3], night: ['#17143a', 0.5]};

/** 圓角（影片座標 1920×1080 的 px；棋盤為 800 單位座標、牌為 110×156 座標） */
export const RADIUS = {
  chip: '高度的一半（全圓）', panel: 26, dialCard: 44, bubble: 36, tile: 20, highlightBox: 16,
  board: {frameOuter: 52, frameInner: 42, well: 16, cell: 10}, card: {face: 14, glow: 20, backDash: 9},
  avatar: {head: 50, screen: 32, body: 30, arm: 11, foot: 10, diceHead: 26},
};
/** 陰影一律是「不模糊的位移色塊」，不是 blur 陰影 */
export const SHADOW = {
  board: {dx: 0, dy: 8, color: '#000', opacity: 0.28}, disc: {dx: 2, dy: 8, color: '#06302f', opacity: 0.45}, card: {dx: 2, dy: 4, color: '#000', opacity: 0.25},
  panel: {dx: 6, dy: 12, color: '#000', opacity: 0.3}, avatarFloor: {rx: 70, ry: 11, color: '#000', opacity: 0.25},
};
/** 時間單位：影格（30fps）。毫秒 = 影格 / 30 * 1000 */
export const MOTION = {
  fps: 30,
  default: {frames: 12, ease: 'easeOutCubic'}, pop: {frames: 13, ease: 'easeOutBack(1.7)'}, fadeInOut: {frames: 8, ease: 'easeOutCubic'},
  disc: {throwFrames: 9, throwEase: 'easeInOutCubic', throwArc: 130, throwScale: 1.35, landFrames: 7, landEase: 'easeOutCubic', landScaleFrom: 1.35, flipDelayBase: 3, flipDelayPerCell: 3, flipFrames: 9, flipEase: 'easeInOutCubic', flipLift: 16, flipScale: 1.12},
  card: {moveFrames: 12, dealFrames: 12, dealStagger: 1.5, playFrames: 10, collectFrames: 13, liftFrames: 8, flipFrames: 10, ease: 'easeInOutCubic'},
  avatar: {armIdleDeg: 15, armThrowDeg: 105, armCheerDeg: 150, armThrowLeadFrames: 10, windDegPerFrame: 6, blinkEvery: 83, blinkFrames: 4},
  octopus: {blinkEvery: [97, 211], blinkFrames: 5}, tentacle: {frames: 14, ease: 'easeOutBack(1.7) 或 easeInOutCubic'},
  burst: {frames: 16, ease: 'easeOutCubic'}, wipe: {coverFrames: 13, uncoverFrames: 13, ease: 'easeInOutCubic'}, gameStepFrames: 9,
  sea: {loopFrames: 240, ease: 'linear'},
  boat: {arriveFrames: 165, leaveFrames: 150, cruiseUntil: 0.55, turnUntil: 0.2, bobFrames: 82, ease: '等速航行，後段 easeOutCubic 減速；離開時相反'},
  aiWalk: {cycleFrames: 20, stride: 96, footLift: 16, hopAshoreFrames: 18},
  castleLight: {frames: 18, ease: 'easeOutCubic'},
  islandLight: {frames: 18, ease: 'easeOutCubic'},
  aiEmote: {inFrames: 10, happyHopFrames: 19, tearFrames: 48, zzzFrames: 90, ease: 'easeOutCubic'},
  morph: {frames: 30, ringFrom: '腳底', ringTo: '頭頂', swapAt: 0.5, ease: 'easeInOutCubic'},
  seaOctopus: {riseFrames: 15, holdFrames: 75, sinkFrames: 15, hiddenFrames: 45, swimFrames: 420, ease: 'easeInOutCubic'},
  pier: {stepUpFrames: 47, ease: 'linear'},
};
