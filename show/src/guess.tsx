import React, {useEffect, useState} from "react";
import type {Player} from "./feed";
import {Appeal} from "./audience";
import type {Team} from "./game";
import type {Look} from "./look";
import {tidy} from "./parts";
import {acted} from "./room";

type State = {open: boolean; mine?: number; seats?: number[]; points: number; guesses: number};
/** soon: not started; on: being played; over: the server has the result. */
export type Phase = "soon" | "on" | "over";

const PROBLEMS: {[status: number]: string} = {409: "比賽已經開始，不能再猜了。", 429: "這個網路上的人太多了，請晚點再試。"};

/** A guess for fun. The server takes none after the start and gives points once viewers have seen the end. */
export function Guess({show, players, teams, looks, phase, winners, letters}: {show: string; /** Guesses are about these instead of the players. */ teams?: Team[]; /** People can write to those who run the park. */ letters?: boolean; players: Player[]; looks: Look[]; phase: Phase; /** Seats that won, once that is on screen. */ winners?: number[]}) {
  const [state, setState] = useState<State | null>(null);
  const [mine, setMine] = useState(0);
  const [problem, setProblem] = useState("");
  const [barred, setBarred] = useState(false);
  const shown = !!winners;
  const url = `/api/guess/${encodeURIComponent(show)}`;
  useEffect(() => {
    let here = true;
    let timer = 0;
    // The points come only once every viewer has seen the end, and then the guess itself is gone.
    const ask = (left: number) => {
      const again = () => { if (here && shown && left) timer = window.setTimeout(ask, 1000, left - 1); };
      fetch(url).then((response) => response.ok ? response.json() : null).then((found: State | null) => {
        if (!here || !found) return;
        setState(found);
        if (found.mine) {
          setMine(found.mine);
          again();
        }
      }).catch(again);
    };
    ask(10);
    return () => {
      here = false;
      clearTimeout(timer);
    };
  }, [url, phase, shown]);
  const choose = async (seat: number) => {
    try {
      const response = await fetch(url, {method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify({seat})});
      const {code = "", text = ""} = response.status === 403 ? await response.clone().json() : {};
      setBarred(code === "jailed" || code === "barred");
      setProblem(response.ok ? "" : text || PROBLEMS[response.status] || "沒有送出，請再試一次。");
      if (response.status === 409) setState((old) => old && {...old, open: false});
      if (!response.ok) return;
      const found: State = await response.json();
      setState(found);
      setMine(found.mine ?? 0);
      acted("猜好了！");
    } catch {
      setProblem("沒有送出，請檢查網路後再試。");
    }
  };
  if (!state || (!mine && !state.open)) return null;
  const open = state.open && phase === "soon";
  const sides: Team[] = teams ?? players.map(({name}, at) => ({name, color: looks[at].color, seats: [at]}));
  const named = sides.find(({seats}) => seats.includes(mine - 1))?.name;
  const total = `你有 ${state.points} 分，猜過 ${state.guesses} 場。`;
  return (
    <section className="panel guess">
      <h2>{open ? "下一場，你猜誰會贏？" : tidy(`你猜 ${named} 會贏`)}</h2>
      {open && <div role="group" aria-label="猜贏家">{sides.map(({name, color, seats}) => (
        <button key={seats[0]} type="button" aria-pressed={seats.includes(mine - 1)} onClick={() => choose(seats[0] + 1)}><i style={{background: color}} />{name}</button>
      ))}</div>}
      <p role="status">{problem || (winners ? !winners.length ? "平手，這場不計分。" : winners.includes(mine) ? "猜對了，得 1 分！" : "這次沒猜中。" :
        open ? mine ? "開賽前都可以改。" : "猜對得 1 分，只是好玩。" : state.seats ? tidy(`猜的人：${sides.map(({name, seats}) => `${name} ${seats.reduce((sum, seat) => sum + state.seats![seat], 0)} 位`).join("，")}。`) : "")}{barred && letters && <Appeal />}</p>
      {(phase === "soon" || shown && !state.mine) && state.guesses > 0 && <p>{total}</p>}
      {open && <p className="cheer-privacy">猜贏家會記下你的 IP 和一個識別碼。<a href="/privacy">詳細說明</a></p>}
    </section>
  );
}
