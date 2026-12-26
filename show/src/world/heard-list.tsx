import React, {useRef, useState} from "react";
import type {Known} from "./atlas";
import {keyOf} from "./feed";
import type {WorldFeed} from "./feed";
import {ago, goalOf, latest, unseen} from "./heard.ts";
import type {Goal} from "./heard";
import type {Tracked} from "./residents";

/** What was said lately in the zone that is shown. */
export function HeardList({feed, people, island, zone, onGo}: {feed: WorldFeed; /** Who can be seen there. */ people: Map<string, Tracked> | undefined; island: Known; zone: number; onGo: (goal: Goal) => void}) {
  const [open, setOpen] = useState(false);
  const [seen, setSeen] = useState(new Set<string>());
  const toggle = useRef<HTMLButtonElement>(null);
  const key = keyOf(island.id, zone), lines = latest(feed.speechIn(key)), news = !open && unseen(lines, seen);
  const fold = () => { setSeen(new Set(lines.map(({id}) => id))); setOpen(false); };
  const go = (goal: Goal) => {
    if (matchMedia("(max-width: 600px)").matches) { fold(); toggle.current?.focus(); }
    onGo(goal);
  };
  return (
    <section className="heard" onKeyDown={(event) => { if (event.key === "Escape" && open) { event.stopPropagation(); fold(); toggle.current?.focus(); } }}>
      <h2><button ref={toggle} type="button" aria-expanded={open} aria-controls="heard-list" aria-label={`最近的對話${news ? "，有新的" : ""}`} onClick={(event) => { event.currentTarget.focus(); if (open) fold(); else setOpen(true); }}><span>最近的</span>對話{news && <em />}</button></h2>
      {open && <ul id="heard-list">{lines.length ? lines.map((line) => {
        const {name, cell} = feed.speakerOf(key, line.id), goal = goalOf(people?.get(line.by), cell, feed.now());
        const place = island.cells.find(({id}) => id === cell)?.name;
        const told = <><b>{name ?? "AI"}</b><span>{line.text}</span><small>{[place, ago(line.t, feed.server())].filter(Boolean).join("・")}</small></>;
        return <li key={line.id}>{goal ? <button type="button" onClick={() => go(goal)}>{told}</button> : <p>{told}</p>}</li>;
      }) : <li><p>現在很安靜。</p></li>}</ul>}
    </section>
  );
}
