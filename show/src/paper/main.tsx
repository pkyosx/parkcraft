import React, {useEffect, useState} from "react";
import {createRoot} from "react-dom/client";
import {useFeed, waiting} from "../holiday/feed";
import {issueIn, nothingYet} from "./issue";
import type {Front, Issue} from "./issue";
import {List, Shown} from "./view";

/** From the map of the park, by build-paper.mjs. */
declare const ISLAND_NAMES: Record<string, string>;
const EVERY = 15000;

function Chosen({number}: {number: number}) {
  const feed = useFeed<Issue>(`/api/paper/${number}`, EVERY);
  if (feed.missing) return <p className="message">沒有這一期</p>;
  if (!feed.found) return <p className="message" role="status">{waiting("小報", feed)}</p>;
  return <Shown issue={feed.found} names={ISLAND_NAMES} />;
}

function Latest({feed}: {feed: ReturnType<typeof useFeed<Front>>}) {
  if (!feed.found) return <p className="message" role="status">{waiting("小報", feed)}</p>;
  const {latest} = feed.found;
  return latest ? <Shown key={latest.issue} issue={latest} names={ISLAND_NAMES} /> : <p className="message">{nothingYet(feed.found)}</p>;
}

function Page() {
  const [chosen, setChosen] = useState(() => issueIn(location.search));
  const feed = useFeed<Front>("/api/paper", EVERY);
  useEffect(() => {
    const back = () => setChosen(issueIn(location.search));
    addEventListener("popstate", back);
    return () => removeEventListener("popstate", back);
  }, []);
  const open = (address: string) => {
    history.pushState(null, "", address);
    setChosen(issueIn(location.search));
    scrollTo(0, 0);
    document.querySelector("h1")!.focus({preventScroll: true});
  };
  const shown = chosen ?? feed.found?.latest?.issue;
  const rows = feed.found?.issues.filter(({issue}) => issue !== shown) ?? [];
  return (
    <>
      {chosen ? <Chosen key={chosen} number={chosen} /> : <Latest feed={feed} />}
      {rows.length > 0 && <List rows={rows} onOpen={open} />}
    </>
  );
}

// The small window of the front page has a title bar of its own.
if (self !== top) document.documentElement.classList.add("inside");
createRoot(document.getElementById("paper")!).render(<Page />);
