import React, {useEffect, useState} from "react";
import type {Player, Station, Table} from "./feed";
import type {Game, Scene, Team} from "./game";
import {Guess} from "./guess";
import {lastBefore, resultLine} from "./last";
import {looksOf} from "./look";
import {modelName, tidy} from "./parts";
import {meetingLine} from "./meeting";
import {Story, once} from "./story";
import type {Told} from "./story";

export type Upcoming = Pick<Table, "table" | "kind" | "game" | "players"> & {show: string; starts_at: string};

const COUNTDOWN = 5;
const TURN = 4;
/** The introduction is timed back from the start, so everybody hears the same line and a long wait only repeats it. */
export function introLine(left: number, players: Player[], title: string, told: Told | null, teams?: Team[]) {
  if (left <= 0) return "開賽！";
  if (left <= COUNTDOWN) return "準備開始！";
  const names = players.map((player) => player.name);
  const about = once(players).map((player) => player.house ? `${player.name} 是樂園選手。` : `${player.name} 是來渡假的 AI${player.model ? `，用的是 ${modelName({model: player.model})}` : ""}。`);
  const lines = [`下一場${title}：${teams ? teams.map(({name}) => name).join(" 對 ") : names.join(names.length > 2 ? "、" : " 對 ")}！`, ...about, ...told && !teams ? [meetingLine(told, players)] : []];
  return lines[(lines.length - Math.ceil((left - COUNTDOWN) / TURN) % lines.length) % lines.length];
}

/** What is on between two matches: who comes next, what they did before, and a guess. */
export function Intro({next, game, station, small, still}: {next: Upcoming; game: Game; station: Station; small: boolean; still: boolean}) {
  const [told, setTold] = useState<Told | null>(null);
  // Guesses close with the start on the server, which is ahead of the picture.
  const left = (Date.parse(next.starts_at) - station.server()) / 1000;
  const count = Math.ceil(left);
  useEffect(() => { document.title = `下一場${game.title} · 八爪樂園 ParkCraft`; }, [game]);
  const scene: Scene = {match: next.show, events: [], step: -1, frame: 0, since: 0, ended: false, still, players: next.players, time: still ? 0 : performance.now() / 1000};
  const Stage = small ? game.Small : game.Wide;
  const last = lastBefore(next, station.live?.recent ?? [], station.now(), station.hold);
  return (
    <div className="watch">
      <div className="show">
        <div className="bar"><h1 tabIndex={-1}>{game.title}</h1><p>下一場 · 第 {next.table} 桌{left > 60 ? ` · 約 ${Math.ceil(left / 60)} 分鐘後開始` : ""}</p></div>
        <div className="prologue" data-left={count}>
          <Stage scene={scene} line={introLine(left, next.players, game.title, told, game.teams)} />
          {count > 0 && count <= COUNTDOWN && <b key={count} className="count-down" role="timer" aria-label={`${count} 秒後開始`}>{count}</b>}
        </div>
        {/* Always there, or the panels would jump when the result leaves the list. */}
        <p className="goal former">{last && tidy(resultLine(last))}</p>
        <div className="panels">
          <Guess key={next.show} show={next.show} players={next.players} teams={game.teams} looks={looksOf(next.players)} phase={left > 0 ? "soon" : "on"} letters={station.live?.letters} />
          <Story show={next.show} players={next.players} teams={game.teams} onTold={setTold} />
        </div>
      </div>
    </div>
  );
}
