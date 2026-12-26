import React, {memo} from "react";
import {CardTable, Fan, MovingCard} from "./kit/cards";
import type {CardPose} from "./kit/cards";
import {Backs} from "./openhands";
import type {Rows} from "./openhands";
import {Bulbs, CircusTent} from "./kit/scenes";
import {clamp01} from "./kit/util";
import type {Player} from "./feed";
import type {Scene} from "./game";
import {looksOf} from "./look";
import {Camera, closeUp, closeness, whole, winnerOf} from "./moments";
import {Host, Plate, Robot, RobotFace, tidy} from "./parts";
import type {Pose} from "./parts";

/** Where things lie on a table for four. Seat 1 sits at the bottom, the others follow clockwise. */
export type Layout = {
  hands: Required<Pick<CardPose, "x" | "y" | "r">>[]; /** One card in front of each player. */ slots: {x: number; y: number}[];
  /** Sizes of the cards in a hand and on the table. */ hand: number; card: number; center: {x: number; y: number}; popup: number;
  /** Where open hands lie. */ open: Rows[]; /** Only the cards that matter fit. */ few?: boolean;
};
export const WIDE: Layout = {
  hands: [{x: 960, y: 706, r: 0}, {x: 606, y: 520, r: 90}, {x: 960, y: 334, r: 180}, {x: 1314, y: 520, r: -90}],
  slots: [{x: 960, y: 602}, {x: 842, y: 520}, {x: 960, y: 438}, {x: 1078, y: 520}], hand: 0.42, card: 0.9, center: {x: 960, y: 520}, popup: 64,
  open: [{x: 960, y: 716, columns: 13}, {x: 636, y: 520, columns: 5}, {x: 960, y: 324, columns: 13}, {x: 1284, y: 520, columns: 5}],
};
export const SMALL: Layout = {
  hands: [{x: 400, y: 556, r: 0}, {x: 178, y: 310, r: 90}, {x: 400, y: 64, r: 180}, {x: 622, y: 310, r: -90}],
  slots: [{x: 400, y: 398}, {x: 283, y: 310}, {x: 400, y: 222}, {x: 517, y: 310}], hand: 0.42, card: 1.06, center: {x: 400, y: 310}, popup: 76,
  open: [{x: 310, y: 556, columns: 8}, {x: 168, y: 250, columns: 2}, {x: 490, y: 62, columns: 8}, {x: 632, y: 250, columns: 2}], few: true,
};

/** A card lying face down in a player's hand, and in front of that player. */
export const inHand = (layout: Layout, seat: number): CardPose => ({...layout.hands[seat - 1], s: layout.hand, up: 0});
export const inFront = (layout: Layout, seat: number): CardPose => ({...layout.slots[seat - 1], r: 0, s: layout.card, up: 1});

/** The backs of every hand, by number of cards. */
export const Hands = ({counts, layout}: {counts: number[]; layout: Layout}) => (
  <>{counts.map((count, at) => count > 0 && <g key={at} data-hand={at + 1}><Fan {...layout.hands[at]} n={count} s={layout.hand} /></g>)}</>
);

export type Lying = {/** Left out while nobody may know the card; it then shows its back. */ card?: string; /** Keeps the card apart from the others in the pile. */ id: string | number; seat?: number; glow?: string};
/** How a card came to lie a little askew in a pile. The same place always gives the same angle. */
export const askew = (n: number) => ({x: (n * 37) % 23 - 11, y: (n * 53) % 17 - 8, r: (n * 71) % 31 - 15});

/** Cards on top of each other. They can turn over, or all go to one player's hand. */
export function Pile({cards, layout, up = 1, to, progress = 0, first = 0, at = layout.center, size = layout.card}: {
  cards: Lying[]; layout: Layout; /** 0 shows the backs, 1 the faces, and between them the cards turn. */ up?: number;
  /** The seat that takes the pile, as far as `progress` says. */ to?: number; progress?: number;
  /** The number of the first card shown, when those below are left out. */ first?: number; at?: {x: number; y: number}; size?: number;
}) {
  return (
    <>{cards.map(({card, id, seat, glow}, n) => {
      const lean = askew(first + n);
      const rest: CardPose = {x: at.x + lean.x, y: at.y + lean.y, r: lean.r, s: size, up: card ? up : 0};
      const target: CardPose = to ? {...layout.hands[to - 1], s: layout.hand, up: 0, o: 0} : rest;
      const go = to ? clamp01(progress * 1.4 - 0.4 * n / cards.length) : 0;
      return go < 1 && <g key={id} data-card={card} data-seat={seat}><MovingCard card={card} from={rest} to={target} progress={go} glow={glow} /></g>;
    })}</>
  );
}

const Tent = memo(CircusTent);
const Strings = memo(Bulbs);
export const Lights = ({time}: {time: number}) => <Strings y={128} n={3} sag={36} time={Math.floor(time * 6) / 6} />;
const Felt = memo(CardTable);
/** The edge behind a seat: a camera that comes closer from there keeps both the cards and that player in view. */
const EDGE = [[960, 1080], [0, 560], [960, 0], [1920, 560]];
const edgeOf = ({events, step}: Scene) => whole(events[step]) ? [960, 560] : EDGE[(events[step]?.moment?.seat ?? 1) - 1];
const PLACES = ["bottom", "left", "top", "right"];

export type Stunt = {x: number; y: number; r: number; s: number; /** Carried in front, drawn at the feet. */ held?: React.ReactNode};

/** What a game tells the table: everything that differs from game to game. */
export type Setting = {
  /** The game's name in the style sheet, and what the table is called for a screen reader. */
  name: string; label: string;
  scene: Scene; line: string; /** Makes the host jump. */ excited: boolean; status: string;
  pose: (seat: number) => Pose;
  /** Moves a whole player, in the player's own measure: from the feet, turning around the belly. */
  stunt?: (seat: number) => Stunt | undefined;
  plate: (seat: number) => {label: string; body: React.ReactNode; className?: string};
  /** The seat in the spotlight, with the others in the dark; 0 leaves the lights on. */ lit?: number;
  cards: (layout: Layout) => React.ReactNode;
  /** Over the whole stage: big words and how the match ended. */ over?: React.ReactNode;
  /** Painted on the table itself, below players and cards. */ cloth?: (layout: Layout) => React.ReactNode;
  /** Drawn over the players. */ above?: (layout: Layout) => React.ReactNode;
  /** Drawn between the tent and the players, across the whole stage. */ mood?: React.ReactNode;
  /** Where the match is held, 1920 by 1080, and its table, instead of the green one in the tent. */ place?: (layout: Layout) => {scene: React.ReactNode; table: React.ReactNode};
  /** On a phone, a line of its own below the status. */ note?: React.ReactNode;
};

/** A beam from above and its pool on the floor, in the player's own measure. */
const Beam = memo(() => (
  <>
    <defs><linearGradient id="beam" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stopColor="#fff1c4" stopOpacity="0" /><stop offset="1" stopColor="#fff1c4" stopOpacity="0.62" /></linearGradient></defs>
    <path d="M-46 -640H46L158 0H-158Z" fill="url(#beam)" /><ellipse rx="158" ry="34" fill="#fff1c4" opacity="0.62" />
  </>
));

function Acting({stunt, lit, ...rest}: {stunt?: Stunt; lit?: number; x: number; y: number; scale: number} & React.ComponentProps<typeof Robot>) {
  if (lit === undefined) return <Stunting stunt={stunt} {...rest} />;
  return (
    <>
      <g transform={`translate(${rest.x} ${rest.y}) scale(${rest.scale})`}><g className="beam" data-lit={lit === rest.seat ? rest.seat : undefined} style={{opacity: lit === rest.seat ? 1 : 0}}><Beam />{/* Only the end of this beam shows. */}{rest.seat === 3 && <Beam />}</g></g>
      <filter id={`dim-${rest.seat}`} colorInterpolationFilters="sRGB"><feComponentTransfer><feFuncR type="linear" slope="0.64" /><feFuncG type="linear" slope="0.6" /><feFuncB type="linear" slope="0.7" /></feComponentTransfer></filter>
      {/* Not opacity: the table would shine through. */}
      <g filter={lit && lit !== rest.seat ? `url(#dim-${rest.seat})` : undefined}><Stunting stunt={stunt} {...rest} /></g>
    </>
  );
}

function Stunting({stunt, x, y, scale, ...rest}: {stunt?: Stunt; x: number; y: number; scale: number} & React.ComponentProps<typeof Robot>) {
  if (!stunt) return <Robot x={x} y={y} scale={scale} {...rest} />;
  return (
    <g transform={`translate(${x + stunt.x * scale} ${y + stunt.y * scale}) scale(${stunt.s}) rotate(${stunt.r} 0 ${-130 * scale})`}>
      <Robot scale={scale} {...rest} />
      {stunt.held && <g transform={`scale(${rest.flip ? -scale : scale} ${scale})`}>{stunt.held}</g>}
    </g>
  );
}

function Side({player, seat, plate}: {player: Player; seat: number; plate: Setting["plate"]}) {
  const {label, body, className} = plate(seat);
  return <Plate player={player} className={[PLACES[seat - 1], className].filter(Boolean).join(" ")} label={label}>{body}</Plate>;
}

export function WideTable({name, label, scene, line, excited, status, pose, stunt, lit, plate, cards, cloth, above, mood, place, over}: Setting) {
  const {players, time} = scene;
  const looks = looksOf(players);
  const venue = place?.(WIDE);
  const robot = (seat: number, x: number, y: number, scale: number) => <Acting stunt={stunt?.(seat)} lit={lit} look={looks[seat - 1]} pose={pose(seat)} seat={seat} time={time} x={x} y={y} scale={scale} flip={seat === 4} />;
  const [x, y] = edgeOf(scene);
  return (
    <div className={`stage wide cards ${name}`}>
      <Camera scene={filmed(scene, over)} x={x} y={y} zoom={whole(scene.events[scene.step]) ? 1.05 : 1.4} spots={[[960, 1000], [330, 560], [960, 220], [1590, 560]]}>
      <svg viewBox="0 0 1920 1080" aria-hidden="true">{venue?.scene ?? <Tent bulbs={false} />}</svg>
      {!venue && <svg className="lights" viewBox="0 0 1920 240" aria-hidden="true"><Lights time={time} /></svg>}
      {mood}
      <svg viewBox="0 0 1920 1080" aria-hidden="true">{robot(3, 960, 300, 0.82)}</svg>
      <svg viewBox="0 0 1920 1080" role="img" aria-label={label}>{venue?.table ?? <Felt x={960} y={520} />}{cloth?.(WIDE)}{cards(WIDE)}</svg>
      <svg viewBox="0 0 1920 1080" aria-hidden="true">{robot(2, 330, 640, 1)}{robot(4, 1590, 640, 1)}{robot(1, 960, 1052, 0.94)}{above?.(WIDE)}</svg>
      {players.map((player, at) => <Side key={at} player={player} seat={at + 1} plate={plate} />)}
      <p className="status">{tidy(status)}</p>
      </Camera>
      <Host line={line} look={[0.6, -0.6]} excited={excited} time={time} />
      {over}
    </div>
  );
}

const SmallFelt = () => <g transform="translate(400 310) scale(.8 1.24)"><Felt /></g>;

/** The camera goes to the winner only in games that close with big words; the others show their own end. */
const filmed = (scene: Scene, over: React.ReactNode): Scene => over ? scene : {...scene, ended: false};

/** The scores lie the way the robots sit: the top and the right one, then the left and the bottom one. */
const SMALL_SEATS = [3, 4, 2, 1];

export function SmallTable({name, label, scene, line, excited, status, pose, stunt, lit, plate, cards, cloth, above, mood, place, note, over}: Setting) {
  const {players, time} = scene;
  const looks = looksOf(players);
  const venue = place?.(SMALL);
  const robot = (seat: number, x = 0, y = 0, scale = 1) => <Acting stunt={stunt?.(seat)} lit={lit} look={looks[seat - 1]} pose={pose(seat)} seat={seat} time={time} x={x} y={y} scale={scale} flip={seat === 4} />;
  const view = filmed(scene, over);
  const winner = view.ended ? winnerOf(scene.events[scene.step]) : 0;
  const [across, down] = winner ? EDGE[winner - 1] : edgeOf(scene);
  const zoom = !winner && whole(scene.events[scene.step]) ? 1 : 1.25;
  return (
    <div className={`stage small cards ${name}`}>
      <svg className="hall" viewBox="0 0 1920 1080" preserveAspectRatio="xMidYMid slice" aria-hidden="true">{venue?.scene ?? <Tent />}</svg>
      {mood}
      <Host line={line} look={[0, 1]} excited={excited} time={time} />
      <div className="pair">{SMALL_SEATS.filter((seat) => seat <= players.length).map((seat) => <div key={seat} className="row"><RobotFace look={looks[seat - 1]} seat={seat} /><Side player={players[seat - 1]} seat={seat} plate={plate} /></div>)}</div>
      <p className="status">{tidy(status)}</p>
      {note}
      <svg className="board" data-close={closeness(view) > 0 || undefined} viewBox={closeUp(view, [0, 0, 800, 620], across / 2.4, down / 1080 * 620, zoom)} role="img" aria-label={label}>
        {venue?.table ?? <SmallFelt />}{cloth?.(SMALL)}
        {robot(2, 64, 440, 0.62)}{robot(4, 736, 440, 0.62)}
        {cards(SMALL)}
        {/* A long hand would hide these two if it were drawn over them. */}
        {robot(3, 236, 156, 0.5)}{robot(1, 572, 614, 0.5)}
        {above?.(SMALL)}
      </svg>
      {over}
    </div>
  );
}

/** For the small window: the table and one number for each player. */
export function MiniTable({players, cards, scores}: {players: Player[]; cards: Setting["cards"]; scores: React.ReactNode[]}) {
  const looks = looksOf(players);
  return (
    <>
      <svg viewBox="30 0 740 620" aria-hidden="true"><SmallFelt /><Backs value>{cards(SMALL)}</Backs></svg>
      <ul>{players.map((player, at) => <li key={at}><i style={{background: looks[at].color}} /><span>{player.name}</span><b>{scores[at]}</b></li>)}</ul>
    </>
  );
}
