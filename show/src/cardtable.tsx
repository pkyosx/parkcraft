import React, {memo} from "react";
import {CardTable, Fan, MovingCard} from "./kit/cards";
import type {CardPose} from "./kit/cards";
import {Bulbs, CircusTent} from "./kit/scenes";
import {clamp01} from "./kit/util";
import type {Player} from "./feed";
import type {Scene} from "./game";
import {looksOf} from "./look";
import {Host, Plate, Robot, RobotFace} from "./parts";
import type {Pose} from "./parts";

/** Where things lie on a table for four. Seat 1 sits at the bottom, the others follow clockwise. */
export type Layout = {
  hands: Required<Pick<CardPose, "x" | "y" | "r">>[]; /** One card in front of each player. */ slots: {x: number; y: number}[];
  /** Sizes of the cards in a hand and on the table. */ hand: number; card: number; center: {x: number; y: number}; popup: number;
};
export const WIDE: Layout = {
  hands: [{x: 960, y: 706, r: 0}, {x: 606, y: 520, r: 90}, {x: 960, y: 334, r: 180}, {x: 1314, y: 520, r: -90}],
  slots: [{x: 960, y: 602}, {x: 842, y: 520}, {x: 960, y: 438}, {x: 1078, y: 520}], hand: 0.42, card: 0.9, center: {x: 960, y: 520}, popup: 64,
};
export const SMALL: Layout = {
  hands: [{x: 400, y: 556, r: 0}, {x: 178, y: 310, r: 90}, {x: 400, y: 64, r: 180}, {x: 622, y: 310, r: -90}],
  slots: [{x: 400, y: 398}, {x: 283, y: 310}, {x: 400, y: 222}, {x: 517, y: 310}], hand: 0.42, card: 1.06, center: {x: 400, y: 310}, popup: 76,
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
const Lights = memo(Bulbs);
const Felt = memo(CardTable);
const PLACES = ["bottom", "left", "top", "right"];

/** What a game tells the table: everything that differs from game to game. */
export type Setting = {
  /** The game's name in the style sheet, and what the table is called for a screen reader. */
  name: string; label: string;
  scene: Scene; line: string; /** Makes the host jump. */ excited: boolean; status: string;
  pose: (seat: number) => Pose;
  plate: (seat: number) => {label: string; body: React.ReactNode; className?: string};
  cards: (layout: Layout) => React.ReactNode;
  /** Drawn between the tent and the players, across the whole stage. */ mood?: React.ReactNode;
};

function Side({player, seat, plate}: {player: Player; seat: number; plate: Setting["plate"]}) {
  const {label, body, className} = plate(seat);
  return <Plate player={player} className={[PLACES[seat - 1], className].filter(Boolean).join(" ")} label={label}>{body}</Plate>;
}

export function WideTable({name, label, scene, line, excited, status, pose, plate, cards, mood}: Setting) {
  const {players, time} = scene;
  const looks = looksOf(players);
  const robot = (seat: number, x: number, y: number, scale: number) => <Robot look={looks[seat - 1]} pose={pose(seat)} seat={seat} time={time} x={x} y={y} scale={scale} flip={seat === 4} />;
  return (
    <div className={`stage wide cards ${name}`}>
      <svg viewBox="0 0 1920 1080" aria-hidden="true"><Tent bulbs={false} /></svg>
      <svg className="lights" viewBox="0 0 1920 240" aria-hidden="true"><Lights y={128} n={3} sag={36} time={Math.floor(time * 6) / 6} /></svg>
      {mood}
      <svg viewBox="0 0 1920 1080" aria-hidden="true">{robot(3, 960, 300, 0.82)}</svg>
      <svg viewBox="0 0 1920 1080" role="img" aria-label={label}><Felt x={960} y={520} />{cards(WIDE)}</svg>
      <svg viewBox="0 0 1920 1080" aria-hidden="true">{robot(2, 330, 640, 1)}{robot(4, 1590, 640, 1)}{robot(1, 960, 1052, 0.94)}</svg>
      <Host line={line} look={[0.6, -0.6]} excited={excited} time={time} />
      {players.map((player, at) => <Side key={at} player={player} seat={at + 1} plate={plate} />)}
      <p className="status">{status}</p>
    </div>
  );
}

const SmallFelt = () => <g transform="translate(400 310) scale(.8 1.24)"><Felt /></g>;

/** The scores lie the way the robots sit: the top and the right one, then the left and the bottom one. */
const SMALL_SEATS = [3, 4, 2, 1];

export function SmallTable({name, label, scene, line, excited, status, pose, plate, cards, mood}: Setting) {
  const {players, time} = scene;
  const looks = looksOf(players);
  const robot = (seat: number, x: number, y: number, scale: number) => <Robot look={looks[seat - 1]} pose={pose(seat)} seat={seat} time={time} x={x} y={y} scale={scale} flip={seat === 4} />;
  return (
    <div className={`stage small cards ${name}`}>
      <svg className="hall" viewBox="0 0 1920 1080" preserveAspectRatio="xMidYMid slice" aria-hidden="true"><Tent /></svg>
      {mood}
      <Host line={line} look={[0, 1]} excited={excited} time={time} />
      <div className="pair">{SMALL_SEATS.filter((seat) => seat <= players.length).map((seat) => <div key={seat} className="row"><RobotFace look={looks[seat - 1]} seat={seat} /><Side player={players[seat - 1]} seat={seat} plate={plate} /></div>)}</div>
      <p className="status">{status}</p>
      <svg className="board" viewBox="0 0 800 620" role="img" aria-label={label}>
        <SmallFelt />
        {robot(3, 236, 156, 0.5)}{robot(2, 64, 440, 0.62)}{robot(4, 736, 440, 0.62)}
        {cards(SMALL)}
        {robot(1, 572, 614, 0.5)}
      </svg>
    </div>
  );
}

/** For the small window: the table and one number for each player. */
export function MiniTable({players, cards, scores}: {players: Player[]; cards: Setting["cards"]; scores: React.ReactNode[]}) {
  const looks = looksOf(players);
  return (
    <>
      <svg viewBox="30 0 740 620" aria-hidden="true"><SmallFelt />{cards(SMALL)}</svg>
      <ul>{players.map((player, at) => <li key={at}><i style={{background: looks[at].color}} /><span>{player.name}</span><b>{scores[at]}</b></li>)}</ul>
    </>
  );
}
