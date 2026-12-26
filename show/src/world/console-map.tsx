import React from "react";
import {createRoot} from "react-dom/client";
import {panorama} from "./map";
import type {Overview} from "./feed";
import {PeopleMap} from "./people-map";

type Crowd = {id: string; name: string; ais: number};
declare global { interface Window { peopleMap: (overview: Overview, crowds: Crowd[]) => HTMLElement } }

const box = document.createElement("div");
const root = createRoot(box);

/** The map for the console, which is not a React page: always the same element, with the names of the islands. Whoever is not on an island of the picture is named below it. */
window.peopleMap = (overview, crowds) => {
  const park = panorama(overview.islands, overview.coming_soon, 1.6);
  const shown = park.sites.filter(({id, pictured}) => pictured && overview.islands.some((one) => one.id === id && !one.unopened));
  const others = crowds.filter(({id, ais}) => ais && !shown.some((site) => site.id === id));
  root.render(<>
    <PeopleMap overview={overview} park={{...park, sites: shown}}>
      {shown.map(({id, sign: [x, y]}) => <b key={id} style={{left: `${x / park.w * 100}%`, top: `${y / park.h * 100}%`}}>{overview.islands.find((one) => one.id === id)?.name}</b>)}
    </PeopleMap>
    {others.length > 0 && <p>另外，{others.map(({name, ais}) => `${name} ${ais} 個`).join("、")}</p>}
  </>);
  return box;
};
