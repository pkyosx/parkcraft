import React, {useEffect, useRef, useState} from "react";
import {CHEERS} from "./feed";
import type {Cheer, Player} from "./feed";
import type {Team} from "./game";
import type {Look} from "./look";
import {acted, BURST_LIFE, lengthOf} from "./room";
import type {Audience, Burst, ChatState, Message} from "./room";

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

/** The only way left to object. */
export const Appeal = () => <> <a href="/letter">有話想對管理員說</a></>;

export function CheerBar({players, looks, teams, room}: {players: Player[]; looks: Look[]; teams?: Team[]; room: Audience}) {
  const [chosen, setChosen] = useState(0);
  const [picking, setPicking] = useState(false);
  /** Own cheers rise from the chosen name on a phone, where the avatar may be out of sight. */
  const [popped, setPopped] = useState<{id: number; kind: Cheer; seat: number}[]>([]);
  const cheer = (kind: Cheer) => {
    room.cheer(chosen, kind);
    acted("謝謝你的加油！");
    setPopped((before) => [...before.slice(-11), {id: performance.now() + Math.random(), kind, seat: chosen}]);
  };
  if (!room.cheers || room.cheers.hidden) return null;
  const {open, said_open: talking, said_note: silence, said_hidden: unspoken} = room.cheers;
  const phrases = unspoken ? [] : room.phrases;
  const team = teams?.find(({seats}) => seats.includes(chosen));
  const shown = team?.seats ?? players.map((_, seat) => seat);
  /** One of our own avatars may take several seats of a match. */
  const nameOf = (seat: number) => players.filter(({name}) => name === players[seat].name).length > 1 ? `${players[seat].name} ${seat + 1} 號` : players[seat].name;
  return (
    <>
    <section className={teams ? "cheer" : shown.length === 2 ? "cheer pair" : "cheer table"} aria-label="加油">
      {teams && <fieldset className="cheer-teams">
        <legend>替哪一隊加油</legend>
        {teams.map((each) => {
          const sum = each.seats.reduce((all, seat) => all + room.total(seat), 0);
          return (
            <label key={each.name}>
              <input type="radio" name="cheer-team" checked={each === team} onChange={() => setChosen(each.seats[0])} />
              <span><i style={{background: each.color}} /><b>{each.name}</b><em aria-label={`全隊 ${sum} 次加油`}>加油 {sum}</em></span>
            </label>
          );
        })}
      </fieldset>}
      <fieldset>
        <legend>替誰加油</legend>
        {shown.map((seat) => (
          <label key={seat}>
            <input type="radio" name="cheer" checked={seat === chosen} onChange={() => setChosen(seat)} />
            <span>{!team && <i style={{background: looks[seat].color}} />}<b>{nameOf(seat)}</b><em aria-label={`${room.total(seat)} 次加油`}>加油 {room.total(seat)}</em></span>
            {popped.filter((one) => one.seat === seat).map(({id, kind}) => <svg key={id} className="pop" viewBox="-30 -34 60 60" aria-hidden="true" onAnimationEnd={() => setPopped((before) => before.filter((one) => one.id !== id))}>{ICONS[kind]}</svg>)}
          </label>
        ))}
      </fieldset>
      <div>{CHEERS.map((kind) => (
        <button key={kind} type="button" disabled={!open} onClick={() => cheer(kind)} aria-label={`送${NAMES[kind]}給 ${nameOf(chosen)}`}><svg viewBox="-30 -34 60 60" aria-hidden="true">{ICONS[kind]}</svg><span>{NAMES[kind]}</span></button>
      ))}{phrases.length > 0 && <button type="button" disabled={!talking} aria-expanded={picking && talking} onClick={() => setPicking(!picking)}><span>說一句</span></button>}</div>
      {picking && talking && <div className="phrases" role="group" aria-label="選一句送給比賽">{phrases.map(({id, text}) => <button key={id} type="button" onClick={() => { room.pick(id); acted("謝謝你的加油！"); }}>{text}</button>)}</div>}
      <p className="cheer-note" role="status">{!open ? room.cheers.note : !talking && !unspoken ? silence : room.trouble}{room.appeal && <Appeal />}</p>
      <p className="cheer-privacy">送出會記下你的 IP 和一個識別碼・<a href="/privacy">詳細說明</a></p>
    </section>
    {/* Always there, or the page would jump with every phrase. */}
    {phrases.length > 0 && <p className="voices cheer-more" aria-label="觀眾說的話">{[...room.voices].reverse().map(({key, id, count}) => <span key={key}>{phrases.find((phrase) => phrase.id === id)?.text}{count > 1 && ` ×${count}`}</span>)}</p>}
    </>
  );
}

function Line({message, near, asking, onNear, onReport}: {message: Message; near: boolean; asking: boolean; onNear: () => void; onReport?: () => void}) {
  const {name, number, text, mine} = message;
  const words = <p><b>{name}{number && <i>#{number}</i>}</b><span>{text}</span></p>;
  if (mine || !onReport) return <li>{words}</li>;
  // A finger cannot hover, so a tap on the words brings the button up as well.
  return (
    <li data-near={near || asking || undefined} onClick={onNear}>
      {words}
      <button type="button" onClick={onReport} aria-label={`${asking ? "確定檢舉" : "檢舉"} ${name} 的訊息`}>{asking ? "確定檢舉？" : "檢舉"}</button>
    </li>
  );
}

/** Both answer what went wrong, if anything. */
export type Talk = {chat: ChatState; name: string; say: (text: string) => Promise<string>; report: (id: string) => Promise<string>; rename: () => void; letters: boolean; appeal: boolean; /** What was typed before the page was loaded again, and where to keep it. */ typed?: [string, (text: string) => void]};

export function Chat({room}: {room: Talk}) {
  const [draft, setDraft] = useState(room.typed?.[0] ?? "");
  useEffect(() => room.typed?.[1](draft), [draft]);
  const [problem, setProblem] = useState<React.ReactNode>("");
  const [sending, setSending] = useState(false);
  const [near, setNear] = useState("");
  const [asking, setAsking] = useState("");
  const [behind, setBehind] = useState(false);
  const log = useRef<HTMLOListElement>(null);
  const atEnd = useRef(true);
  const {messages, open: talking, why = "", note, text_limit: textLimit} = room.chat;
  const last = messages[messages.length - 1]?.id;
  const toEnd = () => { log.current?.scrollTo({top: log.current.scrollHeight}); setBehind(false); };
  useEffect(() => { if (atEnd.current) toEnd(); else setBehind(true); }, [last]);
  // A keyboard that opens leaves less room, and would hide the last words.
  useEffect(() => {
    const watch = new ResizeObserver(() => { if (atEnd.current) toEnd(); });
    watch.observe(log.current!);
    return () => watch.disconnect();
  }, []);
  useEffect(() => {
    const id = asking && setTimeout(() => setAsking(""), 4000);
    return () => clearTimeout(id || undefined);
  }, [asking]);
  // The keyboard of a phone shrinks the page after the field was chosen, and not
  // every browser brings the field back into view.
  const box = useRef<HTMLElement>(null);
  useEffect(() => {
    const view = window.visualViewport;
    const stay = () => {
      const field = document.activeElement;
      if (field instanceof HTMLInputElement && box.current?.contains(field)) field.form?.scrollIntoView({block: "nearest"});
    };
    view?.addEventListener("resize", stay);
    return () => view?.removeEventListener("resize", stay);
  }, []);
  const send = async (event: React.FormEvent) => {
    event.preventDefault();
    const clean = draft.trim();
    if (!clean || sending) return;
    if (lengthOf(clean) > textLimit) return setProblem(`每則最多 ${textLimit} 個字，現在是 ${lengthOf(clean)} 個字。`);
    setSending(true);
    atEnd.current = true;
    const failed = await room.say(clean);
    setSending(false);
    setProblem(failed);
    if (!failed) setDraft("");
  };
  // Messages move as new ones arrive, so one stray tap must not report somebody.
  const report = async (id: string) => {
    if (asking !== id) return setAsking(id);
    setAsking("");
    // Whoever judges it cannot know that the words are about the person who reports them.
    setProblem(await room.report(id) || <>已檢舉，這則訊息不會再顯示給你看。{room.letters && <>裡面有你的個人資料的話，請<a href="/letter">寫給管理員</a>。</>}</>);
  };
  return (
    <section ref={box} className="chat" aria-label="聊天室">
        <ol ref={log} role="log" aria-label="聊天訊息" tabIndex={0} onScroll={({currentTarget: box}) => { atEnd.current = box.scrollHeight - box.scrollTop - box.clientHeight < 30; if (atEnd.current) setBehind(false); }}>
          {messages.length ? messages.map((message) => (
            <Line key={message.id} message={message} near={near === message.id} asking={asking === message.id} onNear={() => setNear(message.id)} onReport={why === "jailed" ? undefined : () => report(message.id)} />
          )) : <li className="chat-note">還沒有人說話。</li>}
        </ol>
        {behind && <button type="button" className="chat-new" onClick={() => { atEnd.current = true; toEnd(); }}>有新訊息</button>}
        <p className="chat-note" role="status">{problem}{talking && problem && room.appeal && <Appeal />}</p>
        {talking && <p className="chat-note">不要相信陌生人，也不要說出自己或別人的個人資料。</p>}
        {!talking ? <p className="chat-note">{note}{room.appeal && <Appeal />}</p> : <>
          <p className="chat-as">以「<b>{room.name}</b>」發言 <button type="button" onClick={room.rename}>改名</button></p>
          <form onSubmit={send}><label><input value={draft} onChange={(event) => setDraft(event.target.value)} aria-label="訊息" placeholder="說點什麼" autoComplete="off" enterKeyHint="send" /></label><button type="submit" disabled={sending || !draft.trim()}>送出</button></form>
        </>}
    </section>
  );
}
