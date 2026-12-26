import React, {useRef, useState} from "react";
import type {Overview} from "./feed";
import {find} from "./follow.ts";

const SORTS = {測試: undefined, 居民: "local", 遊客: "guest", AI: "local"};

/** Every AI of the park, to go to one by its name. */
export function FindList({overview, onFollow}: {overview: Overview; onFollow: (id: string) => void}) {
  const [open, setOpen] = useState(false);
  const [text, setText] = useState("");
  const toggle = useRef<HTMLButtonElement>(null);
  const fold = () => { setOpen(false); setText(""); toggle.current?.focus(); };
  const key = (event: React.KeyboardEvent) => {
    if (!open) return;
    // The map has keys of its own, which are letters in a name here.
    event.stopPropagation();
    if (event.key === "Escape" && !event.nativeEvent.isComposing) fold();
  };
  const found = open ? find(overview, text) : [];
  return (
    <div className="islands finder" onKeyDown={key}>
      <button ref={toggle} type="button" aria-expanded={open} aria-controls="find-list" onClick={() => open ? fold() : setOpen(true)}>找 AI</button>
      {open && <div id="find-list">
        <input type="search" aria-label="用名字找 AI" placeholder="輸入名字" autoComplete="off" autoFocus={!matchMedia("(max-width: 600px)").matches} value={text} onChange={(event) => setText(event.target.value)} />
        {found.length ? <ul>{found.map(({id, name, sort, island, doing}) => <li key={id}><button type="button" onClick={() => { fold(); onFollow(id); }}><b>{name}</b>{sort && <em className={SORTS[sort]}>{sort}</em>}<small>{[island, doing].filter(Boolean).join("・")}</small></button></li>)}</ul> : <p role="status">{text.trim() ? "找不到這個名字。" : "現在島上沒有 AI。"}</p>}
      </div>}
    </div>
  );
}

/** Says who is being followed, or that it has left. */
export const FollowBar = ({name, bound, onStop}: {/** Missing once it has left. */ name?: string; /** Where its boat goes. */ bound?: string; onStop: () => void}) => (
  <div className="follow">
    <p role="status">{name === undefined ? "牠剛離開" : `正在跟著 ${name}${bound ? `，搭船往${bound}` : ""}`}</p>
    <button type="button" aria-label={name === undefined ? "關閉" : "停止跟著"} onClick={onStop}>×</button>
  </div>
);
