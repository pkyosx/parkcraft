import React, {useEffect, useState} from "react";
import type {Team} from "./game";
import type {Player} from "./feed";
import {meetingLine} from "./meeting";
import {tidy} from "./parts";

type Record = {id: string; version: number; matches: number; wins: number; draws: number; losses: number; streak: number; versions: number[]};
export type Told = {show: string; enough: number; players: Record[]; together: {matches: number; wins: number[]; draws: number; last?: {match: string; winners: number[]; versions: number[]}}};

const versions = (list: number[]) => `第 ${list.join("、")} 版`;
const score = ({wins, draws, losses}: Record) => [`${wins} 勝`, draws && `${draws} 和`, `${losses} 敗`].filter(Boolean).join(" ");
const streak = ({streak: count}: Record) => Math.abs(count) < 2 ? "" : count > 0 ? `${count} 連勝中` : `${-count} 連敗中`;

const tallyLine = ({together: {matches, wins, draws, last}}: Told, names: string[]) => matches && last ?
  [`${names.length > 2 ? "同桌" : "交手"} ${matches} 場`, ...wins.map((count, seat) => `${names[seat]} ${count} 勝`), draws && `平手 ${draws} 場`, `上次的版本：${names.map((name, seat) => `${name} 第 ${last.versions[seat]} 版`).join("、")}`].filter(Boolean).join(" · ") : "";

/** Everybody once, as the same avatar can sit in several places. */
export const once = <T extends {id: string}>(list: T[]) => list.filter(({id}, at) => list.findIndex((other) => other.id === id) === at);

/** What the players have done before this match. It never changes while the match is on. */
export function Story({show, players, teams, onTold}: {show: string; players: Player[]; /** They are mixed anew for every match, so there is no past to tell about them. */ teams?: Team[]; onTold?: (told: Told) => void}) {
  const [told, setTold] = useState<Told | null>(null);
  useEffect(() => {
    let here = true;
    fetch(`/api/story/${encodeURIComponent(show)}`).then((response) => response.ok ? response.json() : null).then((found) => { if (!here || !found) return; setTold(found); onTold?.(found); }, () => {});
    return () => { here = false; };
  }, [show]);
  if (!told) return null;
  const names = players.map((player) => player.name);
  const few = told.players.some((record) => record.matches < told.enough);
  return (
    <section className="panel story">
      <h2>對戰故事</h2>
      {!teams && <p>{tidy(meetingLine(told, players))}</p>}
      {!teams && told.together.matches > 0 && <p className="tally">{tidy(tallyLine(told, names))}</p>}
      <ul>{once(told.players).map((record) => (
        <li key={record.id}>
          <b>{players.find(({id}) => id === record.id)?.name}</b>
          <span>{record.matches ? `${record.matches} 場 ${score(record)}（${versions(record.versions)}）` : players.find(({id}) => id === record.id)?.house ? teams ? "樂園選手，兩隊都會上場" : "樂園選手" : "第一場現場賽"}</span>
          <span>{streak(record)}</span>
        </li>
      ))}</ul>
      {few && <p className="few">有選手還不到 {told.enough} 場，看不出誰比較強。</p>}
    </section>
  );
}
