import React, {useEffect, useRef, useState} from "react";
import {clock, date} from "../holiday/feed";
import {addressOf, dayOf, paragraphs, placesOf, replaysOf} from "./issue";
import type {Issue, Other, Row, Story} from "./issue";

/** Nothing of the video is loaded before somebody asks for it, and the cover comes back if it cannot be played. */
function Video({url, poster}: NonNullable<Story["video"]>) {
  const [playing, setPlaying] = useState<boolean | null>(null);
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => {
    // What had the focus has just been taken away.
    if (playing !== null && document.activeElement === document.body) box.current!.querySelector<HTMLElement>("button, video")!.focus();
  }, [playing]);
  return (
    <div ref={box}>
      {playing ? <div className="video"><video src={url} poster={poster} controls autoPlay playsInline onError={() => setPlaying(false)} /></div> :
        <button type="button" className="video" aria-label="播放影片" onClick={() => setPlaying(true)}><img src={poster} alt="" /><span aria-hidden="true">▶</span></button>}
    </div>
  );
}

const Others = ({others}: {others: Other[]}) => (
  <section className="others">
    <h3>這一期的其他故事</h3>
    {others.map(({title, reporter_name: reporter, why_not: reason}, n) => <details key={n}><summary>{title}<small>{reporter}</small></summary><p>沒有選上的原因：{reason}</p></details>)}
  </section>
);

export function Shown({issue, names}: {issue: Issue; names: Record<string, string>}) {
  if (issue.status === "withdrawn") return <p className="message">這一期已下架</p>;
  const {lead, editor, others = [], corrected_at: corrected} = issue;
  const places = placesOf(lead.islands, names), replays = replaysOf(lead.matches);
  return (
    <article className="issue">
      <p className="number">第 {issue.issue} 期　<time dateTime={issue.date}>{dayOf(issue.date)}</time></p>
      <h2>{lead.title}</h2>
      <p className="point">{lead.news_point}</p>
      <p className="by"><span>{lead.reporter_name}</span>{places && <span>{places}</span>}</p>
      {corrected && <p className="corrected">{date(corrected)} {clock(corrected)} 更正過</p>}
      {lead.video && <Video {...lead.video} />}
      <div className="body">{paragraphs(lead).map((text, n) => <p key={n}>{text}</p>)}</div>
      {replays.length > 0 && <p className="replays">{replays.map(({address, label}) => <a key={address} href={address}>{label}</a>)}</p>}
      <section className="comment"><h3>{editor.name}的評語</h3><p>{editor.comment}</p></section>
      {others.length > 0 && <Others others={others} />}
    </article>
  );
}

export const List = ({rows, onOpen}: {rows: Row[]; onOpen: (address: string) => void}) => (
  <nav className="older" aria-labelledby="older">
    <h2 id="older">看其他期</h2>
    <ul>{rows.map(({issue, title, date: day}) => <li key={issue}><a href={addressOf(issue)} onClick={(event) => {
      if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
      event.preventDefault();
      onOpen(addressOf(issue));
    }}><span>{title}</span><time dateTime={day}>{dayOf(day)}</time></a></li>)}</ul>
  </nav>
);
