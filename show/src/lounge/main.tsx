import React, {useEffect, useLayoutEffect, useRef, useState} from "react";
import {createRoot} from "react-dom/client";
import {Chat} from "../audience";
import {CHAT} from "../float";
import type {Told} from "../float";
import {barring, lengthOf, NAMED, POLL, post, problemOf, useNickname} from "../room";
import type {ChatState} from "../room";

type Person = {name: string; number: number; mine?: boolean};
type Inside = ChatState & {people: Person[]; others: number};
type Door = {/** Closed for everybody, or not joined. */ code: "closed" | "join"; open: boolean; note?: string; name_limit: number; kept_days: number; here: number; others: number};
type State = {inside?: Inside; door?: Door; failed?: boolean};

const URL = "/api/lounge";
/** Set once somebody has agreed to be listed, so that a restart of the server does not ask again. */
const JOINED = "octopark-lounge";
const agreed = () => { try { return localStorage.getItem(JOINED) === "yes"; } catch { return false; } };
const agree = () => { try { localStorage.setItem(JOINED, "yes"); } catch { /* Private windows may refuse. */ } };
const tell = (name: string) => { for (const page of new Set([window, window.top!])) page.dispatchEvent(new CustomEvent(NAMED, {detail: name})); };

/** In the window over the park, which has a title of its own. */
const FLOATS = parent !== window && new URLSearchParams(location.search).has("here");
/** While the window is small. Whoever has not asked for a minute is not listed any more. */
const REST = 10000;
const DRAFT = "octopark-chat-draft";
const typed = (): string => { try { return sessionStorage.getItem(DRAFT) ?? ""; } catch { return ""; } };
const type = (text: string) => { try { if (text) sessionStorage.setItem(DRAFT, text); else sessionStorage.removeItem(DRAFT); } catch { /* Private windows may refuse. */ } };

/** One row of names; the others are behind a button. */
function Row({people, others}: {people: Person[]; others: number}) {
  const list = useRef<HTMLUListElement>(null);
  const [all, setAll] = useState(false);
  const [fit, setFit] = useState(people.length);
  const names = people.map(({name, number}) => name + number).join();
  useLayoutEffect(() => {
    const row = list.current!, box = row.parentElement!;
    const measure = () => {
      const items = [...row.children] as HTMLElement[], width = box.clientWidth;
      if (!width || all || !items.length) return;
      const ends = items.map((item) => item.offsetLeft - items[0].offsetLeft + item.offsetWidth);
      // Room for the button is kept as soon as not all of them fit.
      setFit(ends[ends.length - 1] > width ? Math.max(1, ends.filter((end) => end <= width - 100).length) : items.length);
    };
    measure();
    const watch = new ResizeObserver(measure);
    watch.observe(box);
    return () => watch.disconnect();
  }, [names, all]);
  const own = [...people].sort((a, b) => Number(!!b.mine) - Number(!!a.mine)), rest = people.length - fit;
  return (
    <section className={`row${all ? " all" : ""}`} aria-label="在聊天室的人">
      <p>在線 {people.length} 人{others > 0 && `・另外 ${others} 人只看不加入`}</p>
      <div>
        <ul ref={list}>{own.map(({name, number, mine}, n) => <li key={number} aria-hidden={!all && n >= fit || undefined}><b>{name}</b> <span>#{number}</span>{mine && <small>你</small>}</li>)}</ul>
        {(all || rest > 0) && <button type="button" aria-expanded={all} onClick={() => setAll(!all)}>{all ? "收起" : `還有 ${rest} 人`}</button>}
      </div>
    </section>
  );
}

function People({people, others}: {people: Person[]; others: number}) {
  if (FLOATS) return <Row people={people} others={others} />;
  return (
    <details className="people" open={innerWidth > 700 || innerHeight > 500}>
      <summary>在線 {people.length} 人{others > 0 && <small>，另外 {others} 人在看，沒有加入</small>}</summary>
      <ul>{people.map(({name, number, mine}) => <li key={number}><b>{name}</b> <span>#{number}</span>{mine && <small>你</small>}</li>)}</ul>
    </details>
  );
}

function Join({door, letters, onJoined, onBack}: {door: Door; letters: boolean; onJoined: () => void; /** For somebody who is inside and wants another name. */ onBack?: () => void}) {
  const [known] = useNickname();
  const [typed, setTyped] = useState<string | null>(null);
  const [problem, setProblem] = useState("");
  const [barred, setBarred] = useState(false);
  const [busy, setBusy] = useState(false);
  const name = typed ?? known;
  const join = async (event: React.FormEvent) => {
    event.preventDefault();
    const clean = name.trim();
    if (!clean || lengthOf(clean) > door.name_limit) return setProblem(`名字要 1 到 ${door.name_limit} 個字。`);
    setBusy(true);
    setProblem("");
    const answer = await post(`${URL}/join`, {name: clean});
    setBusy(false);
    setBarred(barring(answer));
    if (!answer.ok) return setProblem(problemOf(answer));
    agree();
    tell(answer.body.name);
    onJoined();
  };
  if (door.code === "closed") return <section className="chat join" aria-label="聊天室"><p role="status">{door.note}</p></section>;
  return (
    <section className="chat join" aria-label="加入聊天室">
      <p>這裡是給人類聊天的地方。樂園不會把留言傳給島上的 AI，但這裡是公開的，請不要說出個人資料。</p>
      {door.open && <p>現在有 {door.here} 人在聊天室。</p>}
      {door.open ? <form onSubmit={join}>
        <label>取個名字<input value={name} onChange={(event) => setTyped(event.target.value)} autoComplete="nickname" enterKeyHint="done" /></label>
        <button type="submit" disabled={busy || !name.trim()}>{onBack ? "改名" : "加入"}</button>{onBack && <button type="button" onClick={onBack}>不改了</button>}
      </form> : <p className="chat-note">{door.note}</p>}
      <p className="chat-note" role="status">{problem}{barred && letters && <> <a href="/letter">寫給管理員</a></>}</p>
      <ul>
        <li>加入以後，聊天室裡的其他人會看到你的名字和一個編號，例如「小明 #4821」。關掉約 1 分鐘後就不再列出。</li>
        <li>名字和留言說了就公開。留言保留 {door.kept_days} 天。</li>
        <li>我們會擋下島上的 AI，但擋不住有人用 AI 開瀏覽器假裝成人類，所以請不要聊祕密。</li>
        <li>加入時會記下你的 IP 和一個識別碼。<a href="/privacy" target="_blank">詳細說明</a></li>
      </ul>
    </section>
  );
}

function Lounge() {
  const [state, setState] = useState<State>({});
  const [letters, setLetters] = useState(false);
  const [barred, setBarred] = useState(false);
  const [renaming, setRenaming] = useState(false);
  const kick = useRef(async () => {});
  useEffect(() => {
    let live = true, next = 0, tried = false;
    const read = async (): Promise<State> => {
      const answer = await fetch(`${URL}/chat`);
      const found = await answer.json();
      if (answer.ok) return {inside: found};
      if (found.code !== "join" && found.code !== "closed") return {failed: true};
      // The server forgets who joined when it starts again. Joining is noted there, so whoever had their data deleted is asked first.
      if (found.code === "join" && found.open && agreed() && !tried) {
        tried = true;
        const {name} = await (await fetch("/api/viewer")).json();
        if (name && (await post(`${URL}/join`, {})).ok) return read();
      }
      return {door: found};
    };
    const again = async () => {
      clearTimeout(next);
      if (!document.hidden) {
        const found = await read().catch((): State => ({failed: true}));
        if (!live) return;
        if (found.inside) tried = false;
        setState((old) => found.failed && (old.inside || old.door) ? {...old, failed: true} : found);
      }
      next = window.setTimeout(again, FLOATS && !innerWidth ? REST : POLL);
    };
    const seen = () => { if (!document.hidden) void again(); };
    let shown = innerWidth > 0;
    const grown = () => { if (innerWidth > 0 && !shown) seen(); shown = innerWidth > 0; };
    kick.current = again;
    void again();
    document.addEventListener("visibilitychange", seen);
    if (FLOATS) addEventListener("resize", grown);
    fetch("/api/live").then((answer) => answer.json()).then((found) => { if (live) setLetters(!!found.letters); }).catch(() => { /* The chat works without the link. */ });
    return () => { live = false; clearTimeout(next); document.removeEventListener("visibilitychange", seen); removeEventListener("resize", grown); };
  }, []);
  const say = async (text: string) => {
    const answer = await post(`${URL}/chat`, {text});
    if (answer.ok || answer.code === "join" || answer.code === "closed") await kick.current();
    setBarred(barring(answer));
    return answer.ok ? "" : problemOf(answer);
  };
  const report = async (id: string) => {
    const answer = await post(`${URL}/chat/${encodeURIComponent(id)}/report`, {});
    if (answer.ok) await kick.current();
    setBarred(barring(answer));
    return answer.ok ? "" : problemOf(answer);
  };
  const {inside, door, failed} = state;
  useEffect(() => {
    if (!FLOATS || !inside && !door) return;
    const told: Told = {here: inside ? inside.people.length : door!.open ? door!.here : null, ids: inside?.messages.filter(({mine}) => !mine).map(({id}) => id) ?? []};
    parent.dispatchEvent(new CustomEvent(CHAT, {detail: told}));
  }, [inside, door]);
  const trouble = failed && <p className="chat-note" role="status">暫時連不上，會自動再試。</p>;
  const own = inside?.people.find(({mine}) => mine)?.name ?? "";
  if (inside && !renaming) return <>{trouble}<People people={inside.people} others={inside.others} /><Chat room={{chat: inside, name: own, say, report, rename: () => setRenaming(true), letters, appeal: letters && (barred || inside.why === "jailed"), typed: FLOATS ? [typed(), type] : undefined}} /></>;
  const at: Door | undefined = inside ? {code: "join", open: true, name_limit: inside.name_limit, kept_days: inside.kept_days, here: inside.people.length, others: inside.others} : door;
  const joined = async () => { await kick.current(); setRenaming(false); };
  return at ? <>{trouble}<Join door={at} letters={letters} onJoined={() => void joined()} onBack={inside && (() => setRenaming(false))} /></> : trouble || <p className="chat-note">正在打開聊天室。</p>;
}

// Old links to the page open the park with the window.
if (parent === window && !new URLSearchParams(location.search).has("here")) location.replace("/?chat");
else {
  if (FLOATS) document.documentElement.dataset.floats = "";
  createRoot(document.getElementById("lounge")!).render(<Lounge />);
}
