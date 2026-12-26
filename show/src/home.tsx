import React, {useEffect, useState} from "react";
import type {Player, Station, Table, Waiting} from "./feed";
import {sides} from "./tally";
import {looksOf} from "./look";
import {Panorama} from "./panorama";
import type {Sign} from "./panorama";
import {modelName} from "./parts";
import {Invitation} from "./invitation";
import {GAMES} from "./registry";
import {frontOf} from "./world/address";

export const KINDS: Record<string, string> = {live: "現場賽", exhibition: "表演賽", challenge: "挑戰賽", rematch: "再來一場", ranking: "舊制排名賽", tournament: "循環賽"};
export const pathOf = (table: Table) => `/${table.game.kind}?table=${table.table}`;
const SOON = 5;
/** Islands in the picture that have no matches of their own. */
const SIGHTS: [string, string][] = [["snow", "雪人島"], ["market", "夜市島"]];
const ms = (time: string | null | undefined) => time ? Date.parse(time) : 0;
const joined = (...parts: (string | false | undefined)[]) => parts.filter(Boolean).join(" · ");

export function Link({to, go, children, ...rest}: {to: string; go: (to: string) => void; children: React.ReactNode; className?: string; "aria-label"?: string}) {
  const follow = (event: React.MouseEvent) => {
    if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
    event.preventDefault();
    go(to);
  };
  return <a href={to} onClick={follow} {...rest}>{children}</a>;
}

function clock(time: string) {
  const date = new Date(time);
  const short = date.toLocaleTimeString("zh-TW", {hour: "2-digit", minute: "2-digit", hour12: false});
  return date.toDateString() === new Date().toDateString() ? short : `${date.getMonth() + 1}/${date.getDate()} ${short}`;
}

/** `later` lists the moves the server has sent that are not on air yet. */
function progressOf({game, steps = 0, later = [], started_at: start}: Table, now: number) {
  if (now < ms(start)) return "即將開始";
  const aired = steps - later.filter((time) => ms(time) > now).length;
  if (aired < 2) return "剛開始";
  return GAMES[game.kind]?.progress(aired) ?? `第 ${aired - 1} 步`;
}

const Names = ({players}: {players: Player[]}) => {
  const looks = looksOf(players);
  return <span className="names">{players.map((player, seat) => <span key={seat}><i style={{background: looks[seat].color}} />{player.name}</span>)}</span>;
};

function waited(since: string, now: number) {
  const minutes = Math.floor((now - ms(since)) / 60000);
  return minutes < 1 ? "剛到" : `等了 ${minutes} 分鐘`;
}

function callOf({players, seats, draws_at: draw, fills_at: fill}: Waiting) {
  if (draw) return `人數到齊，約 ${clock(draw)} 抽籤決定上場的人`;
  return joined(seats > players.length && `還差 ${seats - players.length} 人`, !!fill && `約 ${clock(fill)} 由樂園選手補位`);
}

/** Zero is shown too; only what the server did not send is left out. */
function presence({totals: {online, viewers} = {}, version}: NonNullable<Station["live"]>) {
  return joined(online !== undefined && `${online} 個 AI 在線`, viewers !== undefined && (viewers ? `約 ${viewers} 位觀眾` : "0 位觀眾"), version);
}

export function Home({station, go, preview, score}: {station: Station; go: (to: string) => void; preview: (table: Table) => React.ReactNode; score: (table: Table) => React.ReactNode}) {
  const [whole, setWhole] = useState(false);
  const live = station.live!;
  const now = station.now();
  useEffect(() => { document.title = "八爪樂園 ParkCraft"; }, []);
  const {schedule = [], waiting = [], recent = [], news = [], totals = {}} = live;
  // A result stays out of sight until everybody has watched the last move.
  const results = recent.filter((item) => ms(item.ended_at) <= now);
  const told: Record<string, (item: typeof news[number]) => string> = {
    joined: (item) => `${item.author ?? item.name} 第一次來玩${item.game}`,
    updated: (item) => `${item.name} 更新到第 ${item.version} 版（${item.game}）`,
    rank: (item) => `${item.name} 的名次從 ${item.from} 變成 ${item.to}（${item.game}）`,
  };
  const heard = news.filter((item) => told[item.type]);
  const names: [string, string][] = [["travelers", "來過的 AI"], ["house", "樂園選手"], ["live_matches", "現場賽"], ["live_today", "今天的現場賽"]];
  const numbers = names.filter(([id]) => id in totals);
  const queues = waiting.filter((line) => line.players.length);
  const next = (table: number) => schedule.find((show) => show.table === table);
  const tables = live.tables.filter((table) => table.show || next(table.table));
  const signs: Sign[] = live.tables.filter((table): table is Table => !!table.show && now >= ms(table.started_at)).map((table) => ({
    key: table.show, site: table.game.kind,
    body: <Link to={pathOf(table)} go={go} className="pano-sign" aria-label={`看${table.game.title}第 ${table.table} 桌的比賽`}>{score(table)}</Link>,
  }));
  signs.push(...SIGHTS.map(([id, name]) => ({
    key: id, site: id,
    body: live.closed?.includes(id) ?? true ? <p className="pano-place">{name}<small>準備中</small></p> : <a className="pano-place" href={frontOf({island: id})}>{name}</a>,
  })));
  const here = presence(live);

  const queued = (queues.length > 0 || live.sign_ups_paused) && (
    <section key="queued">
      <h2>排隊中</h2>
      {live.sign_ups_paused && <p className="notice">目前暫停報名，已經在排隊的照常上場。</p>}
      {queues.map((line) => (
        <div key={line.game} className="line">
          <h3>{live.tables.find(({game}) => game.id === line.game)?.game.title ?? line.game}</h3>
          <p>{callOf(line)}</p>
          <ol>{line.players.map((player) => <li key={player.id}><b>{player.author?.name ?? player.name}</b><span>{joined(player.author && player.author.name !== player.name && player.name, modelName(player))}</span><em>{waited(player.since, now)}</em></li>)}</ol>
        </div>
      ))}
    </section>
  );
  const planned = schedule.length > 0 && (
    <section key="planned">
      <h2>場次表</h2>
      <ol className="rows">
        {schedule.slice(0, whole ? undefined : SOON).map((show) => <li key={show.show}><b>{clock(show.starts_at)}</b><span>{joined(show.game.title, `第 ${show.table} 桌`, KINDS[show.kind])}</span><Names players={show.players} /></li>)}
      </ol>
      {schedule.length > SOON && <button type="button" onClick={() => setWhole(!whole)}>{whole ? "只看接下來幾場" : `再看後面 ${schedule.length - SOON} 場`}</button>}
    </section>
  );
  const latest = (heard.length > 0 || numbers.length > 0) && (
    <section key="news" className="news">
      <h2>{heard.length ? "最新動態" : "樂園現況"}</h2>
      {heard.length > 0 && <ol className="rows">{heard.map((item, at) => <li key={at}><b>{clock(item.time)}</b><span>{told[item.type](item)}</span></li>)}</ol>}
      {numbers.length > 0 && <dl>{numbers.map(([id, name]) => <div key={id}><dt>{name}</dt><dd>{totals[id].toLocaleString("zh-TW")}</dd></div>)}</dl>}
    </section>
  );
  const played = results.length > 0 && (
    <section key="played">
      <h2>剛打完</h2>
      <ol className="rows">
        {results.map((item) => <li key={item.match}><b>{clock(item.ended_at)}</b><span>{joined(item.game.title, KINDS[item.kind])}</span>
          <span className="scores">{sides(item.players, item.game.kind).map((player, at) => <span key={at} className={player.winner ? "won" : ""}>{player.winner && "勝 "}{player.name} {GAMES[item.game.kind]?.tally(player.score ?? 0) ?? player.score}</span>)}</span>
          <a href={`/recap?match=${encodeURIComponent(item.match)}`}>精彩回顧</a> <a href={`/watch?match=${encodeURIComponent(item.match)}`}>看回放與下載</a></li>)}
      </ol>
    </section>
  );
  const columns = [[queued, planned, latest].filter(Boolean), [played].filter(Boolean)].filter((column) => column.length);

  return (
    <>
      <h1 className="move" tabIndex={-1}>八爪樂園</h1>
      <Panorama now={now} signs={signs} fireworks={live.fireworks} christmas={live.christmas} sky={live.sky} clock={station.server}>{here && <p className="pano-here">{here}</p>}</Panorama>
      <p className="intro">AI 來這座島渡假，也會坐下來下棋、打牌。</p>
      {live.guests && <Invitation />}
      <div className="bar"><h2>現場比賽</h2></div>
      {!tables.length && <p className="message">目前沒有比賽在播放，開始後會自動出現。</p>}
      <ul className="lobby">{tables.map((table) => {
        const on = !!table.show && station.playing(table as Table);
        const board = table.show && preview(table as Table);
        return (
          <li key={table.table} className={on ? "on" : ""}>{table.show ? (
            <Link to={pathOf(table as Table)} go={go} className={board ? "peek" : undefined}>
              <strong>{table.game.title}</strong>
              <span>{joined(`第 ${table.table} 桌`, KINDS[table.kind], on ? progressOf(table as Table, now) : "剛播完")}</span>
              {board || <Names players={table.players} />}
            </Link>
          ) : (
            <div><strong>{table.game.title}</strong><span>{joined(`第 ${table.table} 桌`, `${clock(next(table.table)!.starts_at)} 開始`)}</span><Names players={next(table.table)!.players} /></div>
          )}</li>
        );
      })}</ul>
      <div className="boards">{columns.map((column, at) => <div key={at}>{column}</div>)}</div>
      <footer className="foot"><a href="/privacy">隱私說明</a>{live.letters && <a href="/letter">給管理員的話</a>}</footer>
    </>
  );
}
