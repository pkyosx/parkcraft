import {sides} from "../tally.ts";
import React, {useEffect, useState} from "react";
import {inTime} from "../outage";
import type {Opened} from "./front";
import {outcome, settled, tieRule} from "./results";
import type {Live, Result} from "./results";

export const clock = (time: string) => new Date(time).toLocaleTimeString("zh-TW", {hour: "2-digit", minute: "2-digit", hour12: false});

/** The matches that ended last. They are read once, when somebody asks for them. */
export function Recent({onOpen}: {onOpen: (page: Opened) => void}) {
  const [results, setResults] = useState<Result[] | null>(null);
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    let gone = false;
    fetch("/api/live", {signal: inTime()}).then((answer) => { if (!answer.ok) throw new Error(String(answer.status)); return answer.json(); }).then((live: Live) => { if (!gone) setResults(settled(live)); }).catch(() => { if (!gone) setFailed(true); });
    return () => { gone = true; };
  }, []);
  if (!results) return <p role="status">{failed ? "暫時讀不到，請關掉再打開一次。" : "正在讀取剛打完的比賽。"}</p>;
  if (!results.length) return <p role="status">還沒有打完的比賽。</p>;
  return (
    <ol className="recent">{results.map(({match, ended_at: end, game, players}) => {
      const at = encodeURIComponent(match);
      return <li key={match}>
        <h3>{game.title}<small>{clock(end)} 結束</small></h3>
        <p>{sides(players, game.kind).map((player, at) => <span key={at} className={player.winner ? "won" : undefined}>{outcome(player, game.kind)}</span>)}{tieRule({game, players}) && <small>（{tieRule({game, players})}）</small>}</p>
        <button type="button" onClick={() => onOpen({title: `${game.title}　精彩回顧`, address: `/recap?match=${at}`, what: "精彩回顧"})}>精彩回顧</button>
        <button type="button" onClick={() => onOpen({title: `${game.title}　回放`, address: `/watch?match=${at}`, what: "回放"})}>看回放與下載</button>
      </li>;
    })}</ol>
  );
}
