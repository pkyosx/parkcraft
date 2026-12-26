import React, {useEffect, useRef, useState} from "react";
import {inTime} from "../../src/outage";

type Group = {title: string; sentences: {id: string; text: string}[]};
type View = {open: boolean; why?: string; groups: Group[]; said?: "waiting" | "heard" | "lost"};
type Sent = {ticket: string; said: NonNullable<View["said"]>};

const EVERY = 5000;
const BECAME: Record<Sent["said"], string> = {waiting: "已經告訴牠了。", heard: "牠聽到了。", lost: "這句沒有送到，牠可能睡著了或暫時離開了。"};
const UNSENT = "沒有送出，請稍後再試。";

/** What can be said to a resident, and what became of it. The server tells who can be spoken to. It goes on while the sentences are folded away. */
export function useGreeting(id: string) {
  const [view, setView] = useState<View | null>(null);
  const [sent, setSent] = useState<Sent | null>(null);
  const [problem, setProblem] = useState("");
  const [busy, setBusy] = useState(false);
  const waiting = useRef("");
  const address = `/api/hello/${encodeURIComponent(id)}`;

  useEffect(() => {
    let timer = 0, stopped = false;
    const ask = async () => {
      const ticket = waiting.current;
      let open = true;
      if (!document.hidden) try {
        const response = await fetch(ticket ? `${address}?ticket=${encodeURIComponent(ticket)}` : address, {signal: inTime()});
        if (response.status === 404) open = false;
        if (response.ok && !stopped) {
          const next: View = await response.json();
          if (stopped) return;
          open = next.open;
          setView(next);
          // Another sentence may have been sent while this was on its way.
          if (ticket && ticket === waiting.current && next.said && next.said !== "waiting") { waiting.current = ""; setSent({ticket, said: next.said}); }
        }
      } catch { /* The next turn asks again. */ }
      if (!stopped && open) timer = window.setTimeout(() => void ask(), EVERY);
    };
    void ask();
    return () => { stopped = true; clearTimeout(timer); };
  }, [address]);

  const pick = async (sentence: string) => {
    if (busy) return;
    setBusy(true);
    setProblem("");
    try {
      const response = await fetch(address, {method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify({sentence}), signal: inTime()});
      const answer: {ticket?: string; text?: string} = await response.json();
      if (response.ok && answer.ticket) { waiting.current = answer.ticket; setSent({ticket: answer.ticket, said: "waiting"}); } else setProblem(answer.text ?? UNSENT);
    } catch { setProblem(UNSENT); }
    setBusy(false);
  };

  return {view, sent, problem, busy, pick, shown: Boolean(view?.open || problem)};
}

export function Greeting({view, sent, problem, busy, pick}: ReturnType<typeof useGreeting>) {
  if (!view) return null;
  return (
    <section className="hello" aria-label="跟牠打招呼">
      <p role="status">{problem || sent && BECAME[sent.said]}</p>
      {view.open && <p>{view.why ?? "選一句告訴牠。牠可能正在忙，不一定會回答；回答時，牠說的話會出現在身邊的泡泡裡。"}</p>}
      {view.open && view.groups.filter(({sentences}) => sentences.length).map(({title, sentences}) => (
        <details key={title} name="hello">
          <summary>{title}</summary>
          <div>{sentences.map(({id: sentence, text}) => <button key={sentence} type="button" aria-disabled={busy} onClick={() => void pick(sentence)}>{text}</button>)}</div>
        </details>
      ))}
    </section>
  );
}
