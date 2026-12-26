import {Announcement} from "./announcement";
import {choose, mayFollow} from "./choice";
import React, {useEffect, useRef, useState} from "react";
import {createRoot} from "react-dom/client";
import {Station} from "./feed";
import type {Channel, Table} from "./feed";
import {BREATH} from "./finale";
import {lineOf} from "./game";
import type {Game, Scene} from "./game";
import {Home, KINDS, Link, pathOf} from "./home";
import {IslandPage, Said} from "./island";
import {speaking} from "./isle";
import {GAMES} from "./registry";
import {CheerBar} from "./audience";
import {looksOf} from "./look";
import {Guess} from "./guess";
import {Intro} from "./intro";
import type {Upcoming} from "./intro";
import {Story} from "./story";
import {HandsButton} from "./openhands";
import {Recap} from "./recap";
import {Replay} from "./replay";
import {paceOf} from "./moments";
import {skyAt} from "./panorama";
import {BURST_LIFE, Bursts, useRoom} from "./room";
import {useCues} from "./cues";
import {SoundButton} from "./soundbutton";

const calm = matchMedia("(prefers-reduced-motion: reduce)");
const narrow = matchMedia("(max-width: 860px)");

function useMedia(query: MediaQueryList) {
  const [on, set] = useState(query.matches);
  useEffect(() => {
    const change = () => set(query.matches);
    query.addEventListener("change", change);
    return () => query.removeEventListener("change", change);
  }, [query]);
  return on;
}

function useTicks(slow: boolean) {
  const [, draw] = useState(0);
  useEffect(() => {
    let id = 0;
    let last = 0;
    const tick = (at: number) => {
      id = requestAnimationFrame(tick);
      if (at - last < (slow ? 240 : 31)) return;
      last = at;
      draw(at);
    };
    id = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(id);
  }, [slow]);
}

/** The picture of a match at this moment, or at the step where it was paused. */
function sceneOf(channel: Channel, game: Game, held: number | null, reduced: boolean): Scene {
  const {events, station, table} = channel;
  const step = held === null ? channel.aired() : Math.min(held, events.length - 1);
  const event = events[step];
  const still = held !== null || reduced;
  const total = event ? game.framesOf(event) : 0;
  const since = event ? station.now() - Date.parse(event.at) : 0;
  const frame = !event ? 0 : still ? total : Math.min(total, since * 0.03 * paceOf(event));
  const after = still ? Infinity : since - (event ? total / 0.03 / paceOf(event) : 0) - BREATH;
  const ended = step >= 0 && step === events.length - 1 && channel.finished() && after >= 0;
  const next = station.live?.schedule?.find((show) => show.game.kind === table.game.kind);
  return {match: table.show, events, step, frame, since, ended, after, next: next && (Date.parse(next.starts_at) - station.server()) / 1000, still, players: table.players, time: still ? 0 : performance.now() / 1000};
}

function Watch({channel, here, onOver}: {channel: Channel; here: boolean; onOver: () => void}) {
  const reduced = useMedia(calm);
  const small = useMedia(narrow);
  const [paused, setPaused] = useState(calm.matches);
  const [held, setHeld] = useState<number | null>(null);
  const {table, station} = channel;
  const game = GAMES[table.game.kind];
  const aired = channel.aired();
  if (paused && held === null && aired >= 0) setHeld(aired);
  const room = useRoom(channel);
  const rising = room.bursts.filter(({born}) => performance.now() - born < BURST_LIFE);
  const scene = sceneOf(channel, game, paused ? held : null, reduced);
  const {step, frame, ended, events} = scene;
  useCues(game, scene, paused);
  const event = events[step];
  // Somebody who comes in during a match first hears where it stands.
  const arrival = useRef<{line: string; until: number}>(undefined);
  if (event && !arrival.current) arrival.current = {line: step > 5 && !ended ? game.nowLine({...scene, step: game.landed(scene)}) : "", until: step > 5 ? performance.now() + 4000 : 0};
  // The octopus lets an AI finish first; its remark stays for a few steps.
  const line = speaking(channel.said ?? [], station.now()).length && !ended ? "" : ended ? lineOf(game, scene) : arrival.current && performance.now() < arrival.current.until ? arrival.current.line : lineOf(game, scene);
  const Stage = small ? game.Small : game.Wide;
  const result = event?.position;
  const winners: number[] | undefined = ended ? result.winners ?? (result.winner ? [result.winner] : []) : undefined;
  const next = station.live?.schedule?.find((show) => show.game.kind === table.game.kind);
  const toggle = () => {
    setHeld(null);
    setPaused(!paused);
  };
  useEffect(() => { if (!paused && (channel.over() || channel.rested())) onOver(); });
  useEffect(() => { document.title = `${game.title}正在播放 · 八爪樂園 ParkCraft`; }, [game]);
  return (
    <div className="watch" data-show={table.show} data-here={here || undefined}>
      <div className="show">
      <div className="bar">
        <h1 tabIndex={-1}>{game.title}</h1>
        <p>{[ended ? "剛播完" : step <= 0 ? "" : "正在播放", here ? "" : `第 ${table.table} 桌`, KINDS[table.kind]].filter(Boolean).join(" · ")}</p>
        {events[0]?.hands && <HandsButton />}
        <button type="button" hidden={ended && !paused} onClick={toggle}>{paused ? "跳到目前進度" : "暫停"}</button>
      </div>
      <Bursts.Provider value={{small, seats: table.players.map((_, at) => rising.filter(({seat}) => seat === at))}}><Stage scene={scene} line={line} /></Bursts.Provider>
      <div className="goal">
        <p>怎麼贏：{game.early && step <= game.early.until ? game.early.goal : game.goal}</p>
        {table.kind === "exhibition" && <p>表演賽：沒有旅客報名時，由樂園選手上場表演。</p>}
        {table.kind === "challenge" && <p>挑戰賽：旅客指名挑戰樂園選手，不計入排名。</p>}
        {table.kind === "rematch" && <p>再來一場：剛交過手的旅客約好再打，不計入排名。</p>}
        {table.players.some(({house}) => house) && <p>樂園選手：樂園自己養的角色，陪旅客下棋打牌。</p>}
      </div>
      <CheerBar teams={game.teams} players={table.players} looks={looksOf(table.players)} room={room} />
      {/* Always there, or everything below would jump when an AI speaks. */}
      {channel.said && table.players.some((player) => player.author) && <Said lines={channel.said} now={station.now()} count={2} />}
      {ended && channel.match && <p className="message"><a href={`/recap?match=${encodeURIComponent(channel.match)}`}>看精彩回顧</a>　<a href={`/replay?match=${encodeURIComponent(channel.match)}`}>看整場回放</a></p>}
      <div className="panels">
        <Guess key={table.show} show={table.show} players={table.players} teams={game.teams} looks={looksOf(table.players)} phase={channel.match ? "over" : "on"} winners={winners} letters={channel.station.live?.letters} />
        {next && <Guess key={next.show} show={next.show} players={next.players} teams={game.teams} looks={looksOf(next.players)} phase="soon" letters={channel.station.live?.letters} />}
        <Story key={`story ${table.show}`} show={table.show} players={table.players} teams={game.teams} />
      </div>
      {station.problem && !station.full && <p className="message" role="status">暫時讀不到最新的棋步，會自動再試。</p>}
      <p className="move" data-step={step} data-frame={Math.floor(frame)}>{event ? game.describe(event, table.players) : ""}</p>
      </div>
    </div>
  );
}

/** The match itself, small, on its card on the front page. */
function Preview({station, table}: {station: Station; table: Table}) {
  const reduced = useMedia(calm);
  const [channel] = useState(() => station.open(table));
  useEffect(() => () => station.close(channel), [station, channel]);
  const game = GAMES[table.game.kind];
  return <game.Mini scene={sceneOf(channel, game, null, reduced)} />;
}

/** What the sign on the panorama says about a match. */
function Score({station, table}: {station: Station; table: Table}) {
  const reduced = useMedia(calm);
  const [channel] = useState(() => station.open(table));
  useEffect(() => () => station.close(channel), [station, channel]);
  const scene = sceneOf(channel, GAMES[table.game.kind], null, reduced);
  const scores = scene.step >= 0 && GAMES[table.game.kind].scores?.(scene);
  const looks = looksOf(table.players);
  return (
    <>
      <strong>{station.playing(table) ? "比賽中" : "剛播完"}</strong>
      {scores && <span>{scores.map((score, seat) => <span key={seat}><i className={table.game.kind === "reversi" ? ["black", "white"][seat] : undefined} style={table.game.kind === "reversi" ? undefined : {background: looks[seat].color}} />{score}</span>)}</span>}
    </>
  );
}

type Corner = "top-left" | "top-right" | "bottom-left" | "bottom-right";
const moves: Record<string, [RegExp, string]> = {ArrowLeft: [/right/, "left"], ArrowRight: [/left/, "right"], ArrowUp: [/bottom/, "top"], ArrowDown: [/top/, "bottom"]};
const CORNERS: Corner[] = ["bottom-right", "bottom-left", "top-left", "top-right"];

/** The match that was left keeps playing here. */
function Mini({channel, corner, onMove, onOpen, onClose, onOver}: {channel: Channel; corner: Corner; onMove: (corner: Corner) => void; onOpen: () => void; onClose: () => void; onOver: () => void}) {
  const reduced = useMedia(calm);
  const small = useMedia(narrow);
  const box = useRef<HTMLElement>(null);
  const dragged = useRef(false);
  const [shift, setShift] = useState({x: 0, y: 0});
  const {table} = channel;
  const game = GAMES[table.game.kind];
  const scene = sceneOf(channel, game, null, reduced);
  useEffect(() => { if (channel.over()) onOver(); });

  // A quick mouse leaves the window before its first move arrives, so the page is listened to instead.
  const down = (start: React.PointerEvent) => {
    if (start.button) return;
    const {left, top, width, height} = box.current!.getBoundingClientRect();
    const watch = new AbortController();
    const mine = (then: (x: number, y: number) => void) => (event: PointerEvent) => {
      if (event.pointerId === start.pointerId) then(event.clientX - start.clientX, event.clientY - start.clientY);
    };
    dragged.current = false;
    const end = mine((x, y) => {
      watch.abort();
      if (!dragged.current) return;
      onMove(`${top + height / 2 + y < innerHeight / 2 ? "top" : "bottom"}-${left + width / 2 + x < innerWidth / 2 ? "left" : "right"}`);
      setShift({x: 0, y: 0});
    });
    addEventListener("pointermove", mine((x, y) => {
      dragged.current ||= Math.hypot(x, y) >= 8;
      if (dragged.current) setShift({x, y});
    }), watch);
    addEventListener("pointerup", end, watch);
    addEventListener("pointercancel", end, watch);
  };
  /** The click that ends a drag must not do anything else. */
  const unlessDragged = (action: () => void) => (event: React.MouseEvent) => { if (!event.detail || !dragged.current) action(); };
  const steer = (event: React.KeyboardEvent) => {
    const move = moves[event.key];
    if (!move) return;
    event.preventDefault();
    onMove(corner.replace(...move) as Corner);
  };
  return (
    <section ref={box} className={`mini ${table.game.kind}`} data-corner={corner} data-dragging={shift.x || shift.y ? "" : undefined} data-step={scene.step} aria-label={`小視窗：${game.title}`}
      style={{transform: `translate(${shift.x}px, ${shift.y}px)`}} onPointerDown={down}>
      <button type="button" className="mini-open" aria-label={`換回大畫面：${game.title}，${table.players.map((player) => player.name).join("、")}`} onClick={unlessDragged(onOpen)}>
        <game.Mini scene={scene} />
        {channel.said && channel.said.length > 0 && <Said lines={channel.said} now={channel.station.now()} count={1} />}
      </button>
      <button type="button" className="mini-move" aria-label="移動小視窗，可用方向鍵" title={small ? "移到另一邊" : "移到下一個角落"} onKeyDown={steer}
        onClick={unlessDragged(() => onMove(small ? corner.startsWith("top") ? "bottom-right" : "top-right" : CORNERS[(CORNERS.indexOf(corner) + 1) % 4]))}><svg viewBox="0 0 20 20" aria-hidden="true"><path d="M10 2v16M2 10h16M7 5l3-3 3 3M7 15l3 3 3-3M5 7l-3 3 3 3M15 7l3 3-3 3" /></svg></button>
      <button type="button" className="mini-close" aria-label="關閉小視窗" title="關閉" onClick={onClose}><svg viewBox="0 0 20 20" aria-hidden="true"><path d="M4 4l12 12M16 4L4 16" /></svg></button>
    </section>
  );
}

declare const ISLANDS: string[];
const read = () => ({kind: location.pathname.slice(1), island: ISLANDS.find((kind) => location.pathname === `/island/${kind}`), number: Number(new URLSearchParams(location.search).get("table")), /** Inside another page, for this table alone: no other match may take its place. */ here: new URLSearchParams(location.search).has("here"), match: new URLSearchParams(location.search).get("match") ?? ""});

function App() {
  const station = useRef<Station>(undefined as never);
  station.current ??= new Station();
  const {tables, playing, loaded, problem} = station.current;
  const [route, setRoute] = useState(read);
  const [main, setMain] = useState<Channel | null>(null);
  const [mini, setMini] = useState<Channel | null>(null);
  const [corner, setCorner] = useState<Corner>("bottom-right");
  const moved = useRef(false);
  const reduced = useMedia(calm);
  const small = useMedia(narrow);
  useTicks(reduced);
  useEffect(() => station.current.start(), []);

  const shown = tables.filter((table) => table.game.kind in GAMES);
  const watching = route.kind in GAMES;

  const arrive = () => {
    moved.current = true;
    const next = read();
    const listed = [...tables, ...[main, mini].flatMap((channel) => channel?.table ?? [])];
    const fits = (table: Table) => table.game.kind === next.kind && (!next.number || table.table === next.number);
    setRoute(next);
    if (main && fits(main.table)) return;
    if (mini && fits(mini.table)) {
      setMain(mini);
      setMini(main);
      return;
    }
    const table = listed.find(fits);
    setMain(table ? station.current.open(table) : null);
    if (!main) return;
    if (mini) station.current.close(mini);
    setMini(main);
  };
  /** A table on the island plays in the small window; the island stays. */
  const peek = (table: Table) => {
    if (table.show === mini?.table.show) return;
    if (mini) station.current.close(mini);
    setMini(station.current.open(table));
  };
  const go = (to: string) => {
    if (to !== location.pathname + location.search) history.pushState(null, "", to);
    scrollTo(0, 0);
    arrive();
  };
  const latest = useRef(arrive);
  latest.current = arrive;
  useEffect(() => {
    const back = () => latest.current();
    addEventListener("popstate", back);
    return () => removeEventListener("popstate", back);
  }, []);
  useEffect(() => {
    if (moved.current) document.querySelector<HTMLElement>("h1")?.focus();
  }, [route, main?.table.show]);
  useEffect(() => {
    if (mini?.gone) setMini(null);
    if (main?.gone) setMain(null);
    else if (watching && !main) {
      const fit = shown.filter((table) => table.game.kind === route.kind && table.show !== mini?.table.show);
      const table = choose(fit, route, playing);
      if (table) setMain(station.current.open(table));
    }
  });

  const follow = (channel: Channel, other: Channel | null, set: (channel: Channel) => void) => () => {
    const next = station.current.after(channel);
    if (!mayFollow(channel.table, next, route) || next.show === other?.table.show) return;
    station.current.close(channel);
    set(station.current.open(next));
  };
  // Between two matches the next one is introduced, once the result has been on for a while.
  const upcoming = watching ? station.current.live?.schedule?.find(({game}) => game.kind === route.kind) as Upcoming | undefined : undefined;
  // A match that is on opens a moment after the page has read of it; until then there is nothing to introduce.
  const opening = shown.some((table) => table.game.kind === route.kind && table.show !== mini?.table.show);
  const introducing = !route.here && !!upcoming && (main ? main.rested() && !station.current.after(main) : loaded && !opening);
  const front = !watching && !route.island && !["replay", "recap"].includes(route.kind);
  const others = shown.filter(({show}) => show !== main?.table.show && show !== mini?.table.show);
  /** The front page has a footer of its own. */
  const atHome = loaded && !watching && !route.island && route.kind !== "replay" && route.kind !== "recap";
  return (
    <>
    {!route.here && <Announcement outage={station.current.outage} told={station.current.live} now={station.current.server()} />}
    {/* Those who still see a match may be anywhere on the page. */}
    {loaded && station.current.full && <p className="full" role="status">{station.current.trouble("")}</p>}
    <div className={`page${front ? " front" : ""}`} data-mini={mini ? corner : undefined}>
      {!route.here && <header><a href="/">八爪樂園 <span>ParkCraft</span></a><nav aria-label="導覽">{ISLANDS.includes("reversi") && <Link to="/island/reversi" go={go}>黑白棋島</Link>}<a href="/ranking">排名</a><a href="/results">戰績</a><a href="/watch">回放</a><a href="/AGENTS.md"><span className="long">給 AI 的說明 </span>AGENTS.md</a></nav><SoundButton christmas={!!station.current.live?.christmas} sky={station.current.live?.sky ?? skyAt(station.current.server())} island={route.island ?? route.kind} /></header>}
      <main>
        {route.kind === "replay" ? <Replay key={route.match} id={route.match} games={GAMES} small={small} reduced={reduced} /> : route.kind === "recap" ? <Recap key={route.match} id={route.match} games={GAMES} small={small} reduced={reduced} /> : route.island ? <IslandPage key={route.island} kind={route.island} tables={tables} station={station.current} time={reduced ? 0 : performance.now() / 1000} still={reduced} small={small} onTable={peek} /> : !watching ? loaded ? <Home station={station.current} go={go} preview={(table) => table.game.kind in GAMES && <Preview key={table.show} station={station.current} table={table} />} score={(table) => table.game.kind in GAMES && <Score station={station.current} table={table} />} /> : <p className="message" role="status">{problem ? station.current.trouble("暫時讀不到比賽，會自動再試。") : "正在讀取比賽。"}</p> :
          introducing ? <Intro key={upcoming.show} next={upcoming} game={GAMES[route.kind]} station={station.current} small={small} still={reduced} /> : !main ? <p className="message" role="status">{problem ? loaded ? "暫時讀不到比賽，會自動再試。" : station.current.trouble("暫時讀不到比賽，會自動再試。") : loaded ? "目前沒有比賽在播放，開始後會自動出現。" : "正在讀取比賽。"}</p> :
            <Watch key={main.table.show} channel={main} here={route.here} onOver={follow(main, mini, setMain)} />}
        {watching && !route.here && others.length > 0 && <nav className="others" aria-label="其他比賽">{others.map((table) => (
          <Link key={table.table} to={pathOf(table)} go={go}><strong>{table.game.title}</strong><span>{table.players.map((player) => player.name).join("、")}</span></Link>
        ))}</nav>}
      </main>
      {!atHome && <footer><a href="/privacy">隱私說明</a>{station.current.live?.letters && <a href="/letter">給管理員的話</a>}</footer>}
      {mini && <Mini channel={mini} corner={corner} onMove={setCorner} onOpen={() => go(pathOf(mini.table))} onClose={() => { station.current.close(mini); setMini(null); }} onOver={follow(mini, main, setMini)} />}
    </div>
    </>
  );
}

const wanted = new URLSearchParams(location.search).get("match");
if (wanted && !["recap", "replay"].includes(read().kind)) location.replace(`/watch?match=${encodeURIComponent(wanted)}`);
else createRoot(document.getElementById("show")!).render(<App />);
