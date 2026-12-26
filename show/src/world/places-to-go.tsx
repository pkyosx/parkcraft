import React, {useState} from "react";
import {PeopleMap} from "./people-map";
import {aisOn} from "./counts";
import {matchesOf, shutNote} from "./park";
import type {Overview} from "./feed";
import type {At, Panorama} from "./map";

/** Every island with its AIs, the liveliest first. */
export function IslandList({overview, here, onIsland}: {overview: Overview; here?: string; onIsland: (id: string) => void}) {
  const [open, setOpen] = useState(false);
  const islands = overview.islands.map(({id, name, closed, unopened}) => ({id, name, closed, unopened, count: aisOn(overview, id), matches: matchesOf(overview, id)})).sort((a, b) => Number(a.closed ?? false) - Number(b.closed ?? false) || b.count - a.count);
  const go = (id: string) => { setOpen(false); onIsland(id); };
  return (
    <div className="islands" onKeyDown={(event) => { if (event.key === "Escape" && open) { event.stopPropagation(); setOpen(false); } }}>
      {/* Safari does not focus a button that is clicked, and then Escape would not reach this list. */}
      <button type="button" aria-expanded={open} aria-controls="island-list" onClick={(event) => { event.currentTarget.focus(); setOpen(!open); }}>島嶼</button>
      {open && <ul id="island-list">
        {islands.map(({id, name, closed, unopened, count, matches}) => <li key={id}><button type="button" disabled={closed} aria-current={id === here ? "location" : undefined} onClick={() => go(id)}><b>{name}</b>{matches > 0 && <em>比賽中</em>}{(closed || count > 0) && <small>{closed ? shutNote({unopened}) : `${count} 位 AI`}</small>}</button></li>)}
        {overview.coming_soon.map(({id, name}) => <li key={id}><button type="button" disabled><b>{name}</b><small>建造中</small></button></li>)}
      </ul>}
    </div>
  );
}

/** The whole park in the corner, with a frame around what is on the screen. An island is chosen by its dot, any other place by pointing at it. */
export function MiniMap({park, overview, frame, onPoint, onIsland, onMatch}: {park: Panorama; overview: Overview; /** Moved by the map itself, many times a second. */ frame: React.Ref<HTMLSpanElement>; onPoint: (at: At) => void; onIsland: (id: string) => void; /** Leads to a match, while one is on. */ onMatch?: () => void}) {
  const [shown, setShown] = useState(() => !matchMedia("(max-width: 600px)").matches);
  const point = (event: React.MouseEvent) => {
    const box = event.currentTarget.getBoundingClientRect();
    onPoint([(event.clientX - box.left) / box.width * park.w, (event.clientY - box.top) / box.height * park.h]);
  };
  return (
    <div className={`minimap ${park.wide ? "wide" : "tall"}`}>
      <div>
        {onMatch && <button type="button" onClick={onMatch}><em />去看比賽</button>}
        <button type="button" className="fold" aria-expanded={shown} onClick={() => setShown(!shown)}>{shown ? "收起小地圖" : "小地圖"}</button>
      </div>
      {shown && <PeopleMap plain matches park={park} overview={overview} onClick={point} onIsland={onIsland}><span ref={frame} className="frame" /></PeopleMap>}
    </div>
  );
}
