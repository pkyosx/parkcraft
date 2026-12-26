import React from "react";
import {Card, Mark} from "./postcard";
import {useFeed, waiting} from "./feed";
import type {Postcard, Stamp} from "./feed";

function Pages({id}: {id: string}) {
  const {found} = useFeed<{postcards: Postcard[]; stamps: Stamp[]}>(`/api/residents/${encodeURIComponent(id)}/diary`, 15000);
  if (!found || !found.postcards.length && !found.stamps.length) return null;
  return (
    <section className="diary" aria-label="旅遊日記">
      {found.stamps.length > 0 && <div className="marks">{found.stamps.map((stamp) => <Mark key={stamp.id} stamp={stamp} />)}</div>}
      {found.postcards.map((card) => <Card key={card.id} card={card} />)}
    </section>
  );
}

/** The stamps and postcards of a resident. Nothing is shown before there are any. */
export const Diary = ({id}: {id: string}) => <Pages key={id} id={id} />;

/** The newest postcards of everybody. */
export function Latest({most}: {most?: number}) {
  const {found, ...state} = useFeed<{postcards: Postcard[]}>("/api/postcards", 15000);
  if (!found) return <p className="message" role="status">{waiting("明信片", state)}</p>;
  if (!found.postcards.length) return <p className="message">還沒有人寄明信片。</p>;
  return <div className="wall">{found.postcards.slice(0, most).map((card) => <Card key={card.id} card={card} />)}</div>;
}
