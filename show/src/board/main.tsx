import React from "react";
import {createRoot} from "react-dom/client";
import {clock, date, useFeed, waiting} from "../holiday/feed";

type Item = {id: string; title: string; text: string; /** When it is expected, in words. */ when?: string; updated: string};
type Board = {/** None while the board is closed, else all of them, also those with nothing in them. */ sections: {id: string; title: string; items: Item[]}[]};

const EVERY = 15000;

function Page() {
  const feed = useFeed<Board>("/api/board", EVERY);
  if (!feed.found) return <p className="message" role="status">{waiting("公告欄", feed)}</p>;
  const {sections} = feed.found, filled = sections.filter(({items}) => items.length);
  return <>
    {feed.problem && <p className="message" role="status">暫時讀不到最新的公告，會自動再試。</p>}
    {!sections.length ? <p className="message" role="status">公告欄目前關閉。</p> : !filled.length && <p className="message" role="status">公告欄還沒有內容。</p>}
    {filled.map(({id, title, items}) => <section key={id}>
      <h2>{title}</h2>
      <ul>{items.map((one) => <li key={one.id}><h3>{one.title}</h3>{one.when && <p><b>預計時間：{one.when}</b></p>}<p>{one.text}</p><small>更新：{date(one.updated)} {clock(one.updated)}</small></li>)}</ul>
    </section>)}
  </>;
}

createRoot(document.getElementById("board")!).render(<Page />);
