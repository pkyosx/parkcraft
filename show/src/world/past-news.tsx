import React, {useEffect, useState} from "react";
import {inTime} from "../outage";
import {Words} from "./bulletin-bar";
import type {Named} from "./bulletins";
import type {Who} from "./follow";
import type {Opened} from "./front";
import {longer, see, seenLast, told, unread, whereNow} from "./past";
import type {Page, Past} from "./past";

type Place = {island: string; zone?: number; cell?: string};

const EVERY = 60000;
const read = async (before = ""): Promise<Page> => {
  const answer = await fetch(`/api/news${before && `?before=${encodeURIComponent(before)}`}`, {signal: inTime()});
  if (!answer.ok) throw new Error(String(answer.status));
  return answer.json();
};

/** Opens what was told before. It is not there while there is nothing to read. */
export function PastButton({onOpen}: {onOpen: () => void}) {
  const [newest, setNewest] = useState<string | null>(null);
  useEffect(() => {
    let gone = false;
    const look = () => { if (!document.hidden) read().then(({news}) => { if (!gone) setNewest(news[0]?.id ?? null); }).catch(() => { /* Asked again in a minute. */ }); };
    look();
    const again = setInterval(look, EVERY);
    return () => { gone = true; clearInterval(again); };
  }, []);
  if (newest === null) return null;
  const fresh = unread(newest, seenLast());
  return <button type="button" className="past" aria-label={`歷史廣播${fresh ? "，有新的" : ""}`} onClick={onOpen}><span>歷史</span>廣播{fresh && <em />}</button>;
}

/** What the park has told everybody, the newest first. It is read each time, as names are taken out later. */
export function PastNews({everybody, now, onGo, onWho, onOpen}: {everybody?: Who[]; now: number; onGo: (place: Place) => void; onWho: (who: Named) => void; onOpen: (page: Opened) => void}) {
  const [list, setList] = useState<Past[] | null>(null), [next, setNext] = useState(""), [state, setState] = useState<"reading" | "failed" | "">("reading"), [missed, setMissed] = useState<{id: string; name: string} | null>(null);
  const more = (before = "") => {
    setState("reading");
    read(before).then((page) => {
      setList((all) => longer(all ?? [], page.news));
      setNext(page.next);
      setState("");
      if (!before && page.news[0]) see(page.news[0].id);
    }).catch(() => setState("failed"));
  };
  useEffect(() => more(), []);
  if (!list) return <p role="status">{state === "failed" ? "暫時讀不到，請關掉再打開一次。" : "正在讀取過去的廣播。"}</p>;
  if (!list.length) return <p role="status">還沒有廣播。</p>;
  return (
    <section className="recent past-news">
      <ol>{list.map((one) => {
        const {id, at, island, zone, cell, match} = one;
        return <li key={id}>
          <small>{told(at, now)}</small>
          <p><Words told={one} onName={(who, name) => { const to = whereNow(who, everybody); if (to.is === "away") setMissed({id, name}); else onWho(to); }} /></p>
          {missed?.id === id && <p role="status">{missed.name}現在不在樂園裡</p>}
          {match ? <button type="button" onClick={() => onOpen({title: "回放", address: `/replay?match=${encodeURIComponent(match)}`, what: "回放"})}>看回放</button> : island && <button type="button" onClick={() => onGo({island, zone, cell})}>去看看</button>}
        </li>;
      })}</ol>
      {next && <button type="button" disabled={state === "reading"} onClick={() => more(next)}>{state === "failed" ? "暫時讀不到，再試一次" : "看更早的"}</button>}
    </section>
  );
}
