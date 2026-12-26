import React, {memo} from "react";
import {AiWalker} from "../kit/walker";
import {MAIN} from "../main-colors";
import {date} from "./feed";
import type {Postcard, Stamp} from "./feed";

const DRAWN = ["gate", "reversi", "hearts", "lighthouse", "snow", "onsen", "ninetynine", "market"];
const INKS = ["#c93a5c", "#2f7f74", "#6d4590", "#b8622f"];

/** A round postmark with the name of the stamp. */
export function Mark({stamp}: {stamp: Stamp}) {
  const ink = INKS[[...stamp.id].reduce((sum, char) => sum + char.charCodeAt(0), 0) % INKS.length];
  const name = [...stamp.name];
  const rows = name.length > 4 ? [name.slice(0, Math.ceil(name.length / 2)).join(""), name.slice(Math.ceil(name.length / 2)).join("")] : [stamp.name];
  return (
    <svg className="mark" viewBox="-50 -50 100 100" role="img" aria-label={`紀念章「${stamp.name}」：${stamp.text}`}>
      <title>{stamp.text}</title>
      <circle r={46} fill="none" stroke={ink} strokeWidth={4} /><circle r={39} fill="none" stroke={ink} strokeWidth={1.5} strokeDasharray="3 3" />
      {rows.map((row, n) => <text key={n} y={(n - (rows.length - 1) / 2) * 20 + 6} textAnchor="middle" fontSize={17} fontWeight={700} fill={ink}>{row}</text>)}
    </svg>
  );
}

export const Card = memo(({card}: {card: Postcard}) => (
  <article className="postcard">
    <div className="front">
      <img src={`/holiday/${DRAWN.includes(card.island) ? card.island : "gate"}-${card.sky}.svg`} alt="" loading="lazy" width={1600} height={1000} />
      <svg viewBox="0 0 1600 1000" aria-hidden="true"><AiWalker x={1130} y={770} scale={0.9} pose="stand" bodyColor={MAIN[card.color % MAIN.length]} /></svg>
      <p className="place">{card.place}</p>
    </div>
    <div className="back">
      <h3>{card.name}<time dateTime={card.at}>{date(card.at)}</time></h3>
      {card.words && <blockquote>{card.words}</blockquote>}
      <p className="facts"><b>樂園的紀錄</b>{card.facts}</p>
      {card.stamps.length > 0 && <div className="marks">{card.stamps.map((stamp) => <Mark key={stamp.id} stamp={stamp} />)}</div>}
    </div>
  </article>
), (a, b) => JSON.stringify(a.card) === JSON.stringify(b.card));
