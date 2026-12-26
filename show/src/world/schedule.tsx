import React, {useEffect, useState} from "react";
import {inTime} from "../outage";
import {against, ahead} from "./coming";
import type {Coming} from "./coming";
import {clock} from "./recent";

/** Most matches are planned only half a minute ahead, so an open list has to keep up. */
const AGAIN = 10000;

export function Schedule() {
  const [matches, setMatches] = useState<Coming[] | null>(null);
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    let gone = false;
    const read = () => {
      if (document.hidden) return;
      fetch("/api/live", {signal: inTime()}).then((answer) => { if (!answer.ok) throw new Error(String(answer.status)); return answer.json(); }).then((live) => { if (!gone) { setMatches(ahead(live)); setFailed(false); } }).catch(() => { if (!gone) setFailed(true); });
    };
    read();
    const timer = setInterval(read, AGAIN);
    document.addEventListener("visibilitychange", read);
    return () => { gone = true; clearInterval(timer); document.removeEventListener("visibilitychange", read); };
  }, []);
  if (failed) return <p role="status">暫時讀不到，會自動再試。</p>;
  if (!matches) return <p role="status">正在讀取場次表。</p>;
  if (!matches.length) return <p role="status">現在沒有排好的比賽。旅客約好下一場，就會出現在這裡。</p>;
  return (
    <ol className="recent">{matches.map((match) => <li key={match.show}>
      <h3>{match.game.title}<small>{clock(match.starts_at)} 開打 · 第 {match.table} 桌</small></h3>
      <p>{against(match)}</p>
    </li>)}</ol>
  );
}
