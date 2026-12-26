import React, {useEffect, useReducer, useState} from "react";
import {createRoot} from "react-dom/client";
import {ROW, SIDES, countdown, date, headline, listed, pressing, reasonOf, speaker, tally} from "./hearings";
import type {Hearing, Result, Side} from "./hearings";
import {fresh, serverNow, useHearings} from "./watch";
import type {Every} from "./watch";

const every: Every = (answer) => answer?.hearings.some((one) => pressing(one, serverNow(answer))) ? 2 : 15;

function Progress({step}: {step: string}) {
  const at = ROW.findIndex(([one]) => one === step);
  return at < 0 ? null : <ol className="steps" aria-label="進度">{ROW.map(([one, name], n) => <li key={one} className={n < at ? "done" : undefined} aria-current={n === at ? "step" : undefined}>{name}</li>)}</ol>;
}

function Verdict({says, outcome, name, until}: Result & {says: string}) {
  const guilty = outcome === "guilty";
  return (
    <div className={`verdict ${guilty ? "guilty" : outcome === "not_guilty" || outcome === "overturned" ? "clear" : ""}`}>
      <h3>{says}</h3>
      {guilty && name && <p className="name">{name}</p>}
      {guilty && name && until !== undefined && <p>{until === null ? "在靜靜小屋待到什麼時候，等園方決定" : `在靜靜小屋待到 ${date(until)}`}</p>}
      {guilty && name && until !== undefined && <p>在那裡只能看，不能說話和走動{until !== null && "，時間到會自動恢復"}。</p>}
      {outcome === "not_guilty" && <p>所以不公開是誰。</p>}
      {outcome === "overturned" && <p>改判沒有違規，之前的結果不算。</p>}
    </div>
  );
}

/** Two buttons while the hearing is on, and the numbers later. The server never tells what was chosen, so only this page knows. */
function Opinions({one}: {one: Hearing}) {
  const [mine, setMine] = useState<Side | null>(null), [problem, setProblem] = useState("");
  const open = !!one.opinions?.open, told = tally(one);
  const choose = async (opinion: Side) => {
    try {
      const response = await fetch(`/api/court/hearings/${encodeURIComponent(one.case)}/opinion`, {method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify({opinion})});
      if (response.ok) setMine(opinion);
      const {text = ""} = response.ok ? {} : await response.json().catch(() => ({}));
      setProblem(response.ok ? "" : text || "沒有送出，請再試一次。");
    } catch {
      setProblem("沒有送出，請檢查網路後再試。");
    }
  };
  if (!open && !told.length) return null;
  const chosen = SIDES.find(([side]) => side === mine)?.[1];
  return (
    <section className="opinions">
      <h4>{open ? "猜猜看：法官會怎麼判？" : "觀眾猜的結果"}</h4>
      {open && <p>為了保護當事人，宣布結果前看不到是誰、是哪一類違規，憑感覺猜就好。</p>}
      {open && <div role="group" aria-label="你猜的結果">{SIDES.map(([side, name]) => <button key={side} type="button" aria-pressed={side === mine} onClick={() => choose(side)}>{name}</button>)}</div>}
      {open && <p role="status">{problem || (mine ? "收到了。宣布結果前都可以改，以最後選的為準。" : "宣布結果前都可以猜。")}</p>}
      {open ? <p>觀眾猜的不影響判決。同一個網路有很多人猜時，只會算一部分。</p> : told.map((says) => <p key={says}>{says}</p>)}
      {!open && chosen && <p>你猜「{chosen}」。</p>}
      {open && <p className="small">猜的時候會記下你的 IP 和一個識別碼。<a href="/privacy" target="_blank">詳細說明</a></p>}
    </section>
  );
}

function Case({one, now, past}: {one: Hearing; now: number; /** Only its numbers are new. */ past?: boolean}) {
  const left = countdown(one, now), says = headline(one, now), lines = one.lines ?? [], outcome = one.step === "result" ? one.result : null;
  return (
    <article>
      <h2>案號 {one.case}<small>{one.place?.name}</small></h2>
      {outcome ? <Verdict {...outcome} says={says} /> : <div className="now"><h3>{says}</h3>{left && <p role="timer">{left.says} <b>{left.left}</b></p>}</div>}
      {!past && <Progress step={one.step} />}
      {one.step === "scheduled" && <p>{date(one.starts)} 開庭{one.moved > 0 && `，改期過 ${one.moved} 次`}</p>}
      {one.step === "cancelled" && reasonOf(one) && <p>{reasonOf(one)}</p>}
      {one.rule && <p>違規類別：{one.rule}</p>}
      <Opinions one={one} />
      {!past && lines.length > 0 && <>
        <h4>{outcome?.outcome === "overturned" ? "改判以前說的話" : "現場說的話"}</h4>
        <ol className="lines">{lines.map(({who, text, at}, n) => <li key={`${at}-${n}`}><b>{speaker(who)}</b>{text}</li>)}</ol>
      </>}
    </article>
  );
}

const PROBLEMS = {full: "現在觀眾滿了，會自動再試。", failed: "暫時讀不到，會自動再試。"};

function Page() {
  const found = useHearings(every), answer = fresh(found);
  const [, tick] = useReducer((n: number) => n + 1, 0);
  useEffect(() => { const timer = setInterval(tick, 250); return () => clearInterval(timer); }, []);
  const now = answer ? serverNow(answer) : 0, all = answer ? listed(answer.hearings, now) : [], past = answer ? listed(answer.decided, now) : [];
  return (
    <>
      <div className="aloud" aria-live="polite">{all.map((one) => <p key={one.case}>案號 {one.case}：{headline(one, now)}</p>)}</div>
      {all.map((one) => <Case key={one.case} one={one} now={now} />)}
      {past.length > 0 && <h2 className="past">剛公布觀眾猜的結果</h2>}
      {past.map((one) => <Case key={one.case} one={one} now={now} past />)}
      {answer && !all.length && !past.length && <p className="none">現在沒有公開審理。<br />有案子時，開庭前幾分鐘會出現在這裡。晚上 11:30 到早上 8:00 不開庭。</p>}
      {found.problem ? <p className="problem">{PROBLEMS[found.problem]}</p> : !answer && <p className="problem">正在讀取。</p>}
    </>
  );
}

if (self !== top) document.documentElement.classList.add("framed");
createRoot(document.getElementById("court")!).render(<Page />);
