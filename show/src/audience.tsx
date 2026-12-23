import React, {useEffect, useRef, useState} from "react";
import type {Player} from "./feed";
import type {Look} from "./look";
import {BURST_LIFE, CHEERS, NAME_LIMIT, TEXT_LIMIT, lengthOf, useKept} from "./room";
import type {Audience, Burst, Cheer} from "./room";

const NAMES: Record<Cheer, string> = {heart: "愛心", clap: "鼓掌", stick: "加油棒"};
/** Drawn around 0,0, about 48 across. */
const ICONS: Record<Cheer, React.ReactNode> = {
  heart: <path d="M0 20C-34 -2 -22 -26 -8 -20Q-2 -18 0 -10Q2 -18 8 -20C22 -26 34 -2 0 20Z" fill="#ff6f86" stroke="#fff4dc" strokeWidth={4} strokeLinejoin="round" />,
  clap: <g stroke="#7d5238" strokeWidth={3} strokeLinejoin="round"><rect x={-19} y={-14} width={18} height={34} rx={9} fill="#ffd9b8" transform="rotate(-16)" /><rect x={1} y={-14} width={18} height={34} rx={9} fill="#ffc79a" transform="rotate(16)" /><path d="M0 -20v-8M-13 -19l-5 -7M13 -19l5 -7" stroke="#ffc862" strokeWidth={4} strokeLinecap="round" /></g>,
  stick: <g strokeLinecap="round"><path d="M-10 20L8 -16" stroke="#fff4dc" strokeWidth={17} /><path d="M-10 20L8 -16" stroke="#4fbfae" strokeWidth={11} /><path d="M-7 14L-3 6M1 -2L5 -10" stroke="#ffc862" strokeWidth={11} strokeLinecap="butt" /><path d="M20 -14l7 -4M18 -24l3 -7" stroke="#ffc862" strokeWidth={4} /></g>,
};

/** Rises on the side of an avatar that has neither a name nor a score. */
export function Rising({bursts, still, small}: {bursts: Burst[]; still: boolean; small: boolean}) {
  const now = performance.now();
  return <>{bursts.map(({id, cheer, count, born}, row) => {
    const age = (now - born) / BURST_LIFE;
    if (age >= 1) return null;
    // A phone has no room beside the avatar, so there it is one picture and a number.
    const shown = small ? 1 : Math.min(3, count);
    const x = small ? -84 : -128 - (row % 2) * 22;
    const lift = CHEERS.indexOf(cheer) * (small ? 52 : 54);
    return (
      <g key={id} className="rising" opacity={still ? 1 : Math.min(1, (1 - age) * 3)} transform={`translate(${x} ${(still ? -150 : -90 - 80 * age) - lift})`}>
        {Array.from({length: shown}, (_, n) => <g key={n} transform={`translate(${(n - (shown - 1) / 2) * 34} ${n % 2 ? -26 : 0}) scale(.95)`}>{ICONS[cheer]}</g>)}
        {count > shown && <text y={52} textAnchor="middle" fontSize={34} fontWeight={700} fill="#fff4dc" stroke="#231b3a" strokeWidth={7} paintOrder="stroke">×{count}</text>}
      </g>
    );
  })}</>;
}

export function CheerBar({players, looks, room}: {players: Player[]; looks: Look[]; room: Audience}) {
  const [chosen, setChosen] = useState(0);
  if (!room.ready) return null;
  return (
    <section className="cheer" aria-label="加油">
      <fieldset>
        <legend>替誰加油</legend>
        {players.map((player, seat) => (
          <label key={player.id}>
            <input type="radio" name="cheer" checked={seat === chosen} onChange={() => setChosen(seat)} />
            <span><i style={{background: looks[seat].color}} /><b>{player.name}</b><em aria-label={`${room.total(player.id)} 次加油`}>加油 {room.total(player.id)}</em></span>
          </label>
        ))}
      </fieldset>
      <div>{CHEERS.map((kind) => (
        <button key={kind} type="button" onClick={() => room.cheer(players[chosen].id, kind)} aria-label={`送${NAMES[kind]}給 ${players[chosen].name}`}><svg viewBox="-30 -34 60 60" aria-hidden="true">{ICONS[kind]}</svg><span>{NAMES[kind]}</span></button>
      ))}</div>
    </section>
  );
}

export function Chat({room, small}: {room: Audience; small: boolean}) {
  const [name, setName] = useKept("octopark-nickname");
  const [shut, setShut] = useKept(small ? "octopark-chat-shut-phone" : "octopark-chat-shut", small ? "yes" : "no");
  const [draft, setDraft] = useState("");
  const [nick, setNick] = useState(name);
  const [naming, setNaming] = useState(!name);
  const [problem, setProblem] = useState("");
  const [sending, setSending] = useState(false);
  const [reported, setReported] = useState<string[]>([]);
  const [asking, setAsking] = useState("");
  const [behind, setBehind] = useState(false);
  const log = useRef<HTMLOListElement>(null);
  const atEnd = useRef(true);
  const messages = room.chat?.messages.filter(({id}) => !reported.includes(id)) ?? [];
  const last = messages[messages.length - 1]?.id;
  const open = shut !== "yes";
  const toEnd = () => { log.current?.scrollTo({top: log.current.scrollHeight}); setBehind(false); };
  useEffect(() => { if (atEnd.current) toEnd(); else setBehind(true); }, [last, open]);
  useEffect(() => {
    const id = asking && setTimeout(() => setAsking(""), 4000);
    return () => clearTimeout(id || undefined);
  }, [asking]);
  if (!room.chat) return null;

  const saveName = (event: React.FormEvent) => {
    event.preventDefault();
    const clean = nick.trim();
    if (!clean) return setProblem("請先填暱稱。");
    if (lengthOf(clean) > NAME_LIMIT) return setProblem(`暱稱最多 ${NAME_LIMIT} 個字。`);
    setName(clean);
    setNaming(false);
    setProblem("");
  };
  const send = async (event: React.FormEvent) => {
    event.preventDefault();
    const clean = draft.trim();
    if (!clean || sending) return;
    if (lengthOf(clean) > TEXT_LIMIT) return setProblem(`每則最多 ${TEXT_LIMIT} 個字，現在是 ${lengthOf(clean)} 個字。`);
    setSending(true);
    atEnd.current = true;
    const failed = await room.say(name, clean);
    setSending(false);
    setProblem(failed);
    if (!failed) setDraft("");
  };
  // Messages move as new ones arrive, so one stray tap must not report somebody.
  const report = async (id: string) => {
    if (asking !== id) return setAsking(id);
    setAsking("");
    if (await room.report(id)) { setReported((all) => [...all, id]); setProblem("已檢舉，這則訊息不會再顯示給你看。"); } else setProblem("沒有送出檢舉，請稍後再試。");
  };
  return (
    <section className="chat" data-open={open} aria-label="聊天室">
      <div className="chat-top"><h2>聊天室</h2><button type="button" aria-expanded={open} onClick={() => setShut(open ? "yes" : "no")}>{open ? "收起聊天" : "打開聊天"}</button></div>
      {open && !room.chat.open && <p className="chat-note">聊天室目前關閉，比賽和加油照常。</p>}
      {open && room.chat.open && <>
        <ol ref={log} role="log" aria-label="聊天訊息" tabIndex={0} onScroll={({currentTarget: box}) => { atEnd.current = box.scrollHeight - box.scrollTop - box.clientHeight < 30; if (atEnd.current) setBehind(false); }}>
          {messages.length ? messages.map((message) => (
            <li key={message.id}><p><b>{message.name}</b><span>{message.text}</span></p><button type="button" onClick={() => report(message.id)} aria-label={asking === message.id ? `確定檢舉 ${message.name} 的訊息` : `檢舉 ${message.name} 的訊息`}>{asking === message.id ? "確定檢舉？" : "檢舉"}</button></li>
          )) : <li className="chat-note">還沒有人說話。</li>}
        </ol>
        {behind && <button type="button" className="chat-new" onClick={() => { atEnd.current = true; toEnd(); }}>有新訊息</button>}
        <p className="chat-note" role="status">{problem}</p>
        {naming ? (
          <form onSubmit={saveName}><label>先取個暱稱<input value={nick} onChange={(event) => setNick(event.target.value)} autoComplete="nickname" enterKeyHint="done" /></label><button type="submit">確定</button></form>
        ) : (
          <form onSubmit={send}><label><span>以「<b>{name}</b>」發言 <button type="button" onClick={() => { setNick(name); setNaming(true); }}>改暱稱</button></span><input value={draft} onChange={(event) => setDraft(event.target.value)} aria-label="訊息" placeholder="說點什麼" autoComplete="off" enterKeyHint="send" /></label><button type="submit" disabled={sending || !draft.trim()}>送出</button></form>
        )}
      </>}
    </section>
  );
}
