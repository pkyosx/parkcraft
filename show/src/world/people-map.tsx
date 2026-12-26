import React from "react";
import {panorama} from "./map";
import type {Panorama} from "./map";
import type {Overview} from "./feed";
import {aisOn} from "./counts";
import {matchesOf, shutNote} from "./park";
import {pictureOf} from "./season";

const dotOf = (count: number) => count ? Math.min(34, 19 + Math.sqrt(count) * 1.8) : 9;

type Props = {
  /** The answer of /api/islands. */ overview: Overview;
  /** Where the islands are, for a page that has it already. */ park?: Panorama;
  /** Shapes on the sea instead of the picture. */ plain?: boolean;
  /** Marks the islands where a match is on; the console has no style for it. */ matches?: boolean;
  /** Without it the islands cannot be chosen. */ onIsland?: (id: string) => void;
  onClick?: (event: React.MouseEvent<HTMLDivElement>) => void; children?: React.ReactNode;
};
/** The whole park in small, with how many AIs are awake on every island. It is as wide as its container; the styles are in world.css under `.people-map`. */
export function PeopleMap({overview, park = panorama(overview.islands, overview.coming_soon, 1.6), plain, matches, onIsland, onClick, children}: Props) {
  const picture = `/art/park-${park.wide ? "wide" : "tall"}-${pictureOf(overview.sky, Date.parse(overview.now), overview.christmas)}`;
  return (
    <div className="people-map" onClick={onClick} style={{aspectRatio: `${park.w} / ${park.h}`, ...!plain && {backgroundImage: `url(${picture}.webp), url(${picture}-small.webp)`}}}>
      {plain && park.sites.map(({id, box}) => <span key={id} className="land" style={{left: `${box.x / park.w * 100}%`, top: `${box.y / park.h * 100}%`, width: `${box.w / park.w * 100}%`, height: `${box.h / park.h * 100}%`}} />)}
      {children}
      {park.sites.filter(({pictured}) => pictured).map(({id, box, open, ...site}) => {
        const [x, y] = plain ? [box.x + box.w / 2, box.y + box.h / 2] : [site.x, site.y];
        const island = overview.islands.find((one) => one.id === id), count = aisOn(overview, id), size = dotOf(count), plays = matches && matchesOf(overview, id) > 0;
        const name = `${island?.name ?? overview.coming_soon.find((one) => one.id === id)?.name ?? id}，${open ? `${count} 位 AI` : island ? shutNote(island) : "建造中"}${plays ? "，比賽中" : ""}`;
        const place = {left: `${x / park.w * 100}%`, top: `${y / park.h * 100}%`};
        const dot = <i className={count ? "lit" : undefined} style={{width: size, height: size}}>{count > 0 && count}{plays && <em />}</i>;
        return open && onIsland ? <button key={id} type="button" aria-label={name} title={name} style={place} onClick={(event) => { event.stopPropagation(); onIsland(id); }}>{dot}</button> :
          <span key={id} role="img" aria-label={name} title={name} className={open ? undefined : "soon"} style={place}>{dot}</span>;
      })}
    </div>
  );
}
