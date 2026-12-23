import React, {useEffect, useState} from "react";
import {createRoot} from "react-dom/client";
import {Panorama} from "../src/world/panorama";
import type {Overview} from "../src/world/feed";

/** A stand-in for the home page. ?bare shows the picture alone, as before the islands are online. */
function Home() {
  const [overview, setOverview] = useState<Overview | null>(null);
  const [said, setSaid] = useState("");
  const bare = location.search.includes("bare");
  useEffect(() => { if (!bare) void fetch("/api/islands").then((answer) => answer.json()).then(setOverview); }, []);
  return <><Panorama overview={overview} sky={bare ? "dusk" : undefined} matches={[{island: "reversi", table: 1, text: "比賽中 34：17"}]} onIsland={(id) => setSaid(id)} onTable={(table) => setSaid(`table ${table}`)} /><output>{said}</output></>;
}
createRoot(document.getElementById("home")!).render(<Home />);
