import React from "react";
import {createRoot} from "react-dom/client";
import {useClock} from "../kit/hooks";
import {Latest} from "./diary";
import {Scene} from "./scenes";
import {clock, useFeed} from "./feed";
import type {Gathering, Gatherings} from "./feed";

const still = matchMedia("(prefers-reduced-motion: reduce)").matches;

function Now({gathering}: {gathering: Gathering}) {
  const time = useClock(!still, 12);
  return (
    <section className={`gathering ${gathering.story ? "" : "short"}`} aria-label={gathering.title}>
      <div className="scene"><Scene gathering={gathering} time={still ? 0 : time + 0.01} /></div>
      <div className="told">
        <h2>{gathering.title}<small>到 {clock(gathering.end)}</small></h2>
        <p>{gathering.text}</p>
        <p className="with">{gathering.guests.filter(({here}) => here).map(({name}) => name).join("、")}</p>
        {gathering.story && <ol>{gathering.story.map((line, n) => <li key={line.id ?? n}><b>{line.by}</b>{line.text}</li>)}</ol>}
      </div>
    </section>
  );
}

const crowd = ({guests}: Gathering) => guests.filter(({here}) => here).length;

function Page() {
  const {found: gatherings} = useFeed<Gatherings>("/api/gatherings", 5000);
  const next = gatherings?.today.find(({start}) => Date.parse(start) > Date.parse(gatherings.now));
  const last = gatherings?.past.find(({kind, story}) => kind === "story" && (story?.length ?? 0) > 2);
  return (
    <>
      {[...(gatherings?.running ?? [])].sort((a, b) => crowd(b) - crowd(a)).map((gathering) => <Now key={gathering.id} gathering={gathering} />)}
      {gatherings && !gatherings.running.length && next && <p className="next">下一場聚會：{clock(next.start)} {next.title}</p>}
      {last && <section className="tale" aria-label="上一個營火故事"><h2>上一個營火故事</h2><p>{last.story!.map(({text}) => text).join("")}</p><small>{[...new Set(last.story!.map(({by}) => by))].join("、")} 一起說的</small></section>}
      <h2 className="wall-title">最近的明信片</h2>
      <Latest />
    </>
  );
}

createRoot(document.getElementById("holiday")!).render(<Page />);
