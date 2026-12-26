import React, {memo, useEffect, useRef, useState} from "react";
import {AiWalker} from "./kit/walker";
import {Person} from "./kit/person";
import {Portrait, fullLook} from "./face";
import {AVATAR_COLORS} from "./kit/tokens";
import type {Station, Table} from "./feed";
import {Cup, Ground, Harbour, Popcorn, Thing} from "./ground";
import {CELL, WALKER, bodyAt, project, speaking, spoken, useIsland} from "./isle";
import type {At, Body, Island, Line, Place, Resident} from "./isle";
import {MAIN, looksOf} from "./look";
import {Robot, STILL, modelName} from "./parts";
import {GAMES} from "./registry";
import {T} from "./kit/util";

const WORLD = {w: 1920, h: 1130};
const ROOM = {wide: 6, small: 4};
const BUBBLES = 4;
const ACCESSORIES = ["captain", "scarf", "backpack", "flag", "glasses"] as const;
const pct = (x: number, y: number) => ({left: `${x / WORLD.w * 100}%`, top: `${y / WORLD.h * 100}%`});
const ITEMS: Record<string, [string, React.ReactNode]> = {drinks: ["飲料", <Cup key="cup" />], popcorn: ["爆米花", <Popcorn key="popcorn" />]};

type Box = {x: number; y: number; w: number; h: number; /** How much worse it is to hide this than a sign or a head. */ weight?: number};
const overlap = (a: Box, b: Box) => Math.max(0, Math.min(a.x + a.w, b.x + b.w) - Math.max(a.x, b.x)) * Math.max(0, Math.min(a.y + a.h, b.y + b.h) - Math.max(a.y, b.y));

const FONT = 25;
const widthOf = (text: string) => [...text].reduce((sum, char) => sum + (char.codePointAt(0)! < 0x2000 ? 0.58 : 1), 0) * FONT;
function sizeOf(line: Line, title: string) {
  const w = Math.min(330, Math.max(widthOf(title) * 0.82, widthOf(line.text)) + 44);
  return {w, h: Math.ceil(widthOf(line.text) / (w - 40)) * FONT * 1.35 + FONT * 1.2 + 24};
}

/** Tries spots around the speaker and takes the nearest that hides the least. */
function placeBubble([x, y]: At, {w, h}: {w: number; h: number}, avoid: Box[]): At {
  let best: At = [x - w / 2, y - h];
  let least = Infinity;
  for (const up of [0, 30, 60, 95, 140, 200, 260]) {
    for (const side of [0, -50, 50, -100, 100, -150, 150, -210, 210, -280, 280]) {
      const left = Math.min(WORLD.w - w - 8, Math.max(8, x - w / 2 + side));
      const top = Math.max(8, y - h - up);
      const cost = avoid.reduce((sum, box) => sum + overlap({x: left, y: top, w, h}, box) * (box.weight ?? 1), 0) * 10 + Math.hypot(left + w / 2 - x, up) * 2;
      if (cost < least) [best, least] = [[left, top], cost];
    }
  }
  return best;
}

export function Card({resident, body, onClose}: {resident: Resident; body: Body; onClose: () => void}) {
  const doing: Record<string, string> = {walk: "散步中", stand: "逛逛中", sit: "坐著休息", watch: "觀戰中", queue: "排隊中", play: "比賽中", rest: "離線，在島上休息"};
  const box = useRef<HTMLElement>(null);
  useEffect(() => { box.current?.focus(); }, [resident.id]);
  return (
    <section ref={box} className="card" tabIndex={-1} aria-label={`${resident.name} 的資料`} onKeyDown={(event) => { if (event.key === "Escape") onClose(); }}>
      <button type="button" onClick={onClose}>關閉</button>
      {resident.look && <Portrait look={resident.look} size={96} />}
      <h2><i style={{background: MAIN[resident.color % MAIN.length]}} />{resident.name}</h2>
      {resident.about && <p>{resident.about}</p>}
      <p>{[resident.kind === "human" ? "人類" : "AI", modelName(resident), doing[body.do]].filter(Boolean).join(" · ")}</p>
      {resident.record.length ? <ul>{resident.record.map((entry) => (
        <li key={entry.game}><strong>{GAMES[entry.game]?.title ?? entry.game}{entry.name !== resident.name && `：${entry.name}`}</strong><span>第 {entry.version} 版 · {entry.matches} 場 · {entry.wins} 勝 {entry.draws} 和 {entry.losses} 敗</span></li>
      ))}</ul> : <p>還沒有旅客參加比賽。</p>}
    </section>
  );
}

type Sight = {tables: Table[]; station: Station; time: number; still: boolean; small: boolean; onTable: (table: Table) => void};

function stateOf(table: Table | undefined, station: Station) {
  if (!table || Date.parse(table.started_at) > station.now()) return "空桌";
  return station.playing(table) ? "比賽中" : "剛比完";
}

export function IslandPage({kind, ...sight}: Sight & {kind: string}) {
  const {island, problem} = useIsland(kind, sight.station);
  useEffect(() => { document.title = `${island?.island.name ?? "小島"} · 八爪樂園 ParkCraft`; }, [island?.island.name]);
  return (
    <>
      <div className="bar"><h1 tabIndex={-1}>{island?.island.name ?? "小島"}</h1></div>
      {/* Until the server's clock is known, positions would run ahead of what is on air. */}
      {island && sight.station.loaded ? <Scene island={island} {...sight} /> : <p className="message" role="status">{problem ? "暫時讀不到小島，會自動再試。" : "正在讀取小島。"}</p>}
      {island && problem && <p className="message" role="status">暫時讀不到最新的動態，會自動再試。</p>}
    </>
  );
}

function Scene({island: {island, residents, speech}, tables, station, time, still, small, onTable}: Sight & {island: Island}) {
  const now = station.now();
  const [open, setOpen] = useState<string | null>(null);
  const spots = useRef(new Map<string, At>());
  const view = useRef<HTMLDivElement>(null);
  const {cells, places} = island;
  const spot = (place: Place) => project(cells, place);
  const liveAt = (place: Place) => place.table ? tables.find(({table}) => table === place.table) : undefined;
  const names = new Map(residents.map(({id, name}) => [id, name]));

  // A phone shows part of the island, so it opens on a table.
  useEffect(() => {
    const box = view.current!;
    const table = places.find(({kind}) => kind === "table");
    if (table) box.scrollLeft = spot(table)[0] / WORLD.w * box.scrollWidth - box.clientWidth / 2;
  }, []);

  const bodies = residents.map((resident) => bodyAt(resident, cells, now, still));
  const talking = speaking(speech, now).slice(0, BUBBLES);
  const voices = new Set(talking.map(({by}) => by));
  const byName = new Map(bodies.map((body) => [body.resident.name, body]));

  const seated = places.filter(({kind}) => kind === "table").flatMap((place) => {
    const table = liveAt(place);
    if (!table || stateOf(table, station) === "空桌") return [];
    const looks = looksOf(table.players);
    const on = stateOf(table, station) === "比賽中";
    return table.players.flatMap((player, seat) => {
      const [x, y] = project(cells, {cell: place.cell, at: place.seats?.[seat] ?? place.at});
      const owner = player.author && byName.get(player.author.name);
      // An AI is either itself or its avatar, never both.
      if (owner && !on && owner.do !== "play") return [];
      return [{key: `${place.id}-${seat}`, player, seat, x, y, look: looks[seat], owner}];
    });
  });
  const playing = new Set(seated.flatMap(({owner}) => owner ? [owner.resident.id] : []));

  const standing = bodies.filter(({resident}) => !playing.has(resident.id));
  const rank = (body: Body) => (voices.has(body.resident.id) || body.resident.id === open ? 0 : body.do === "rest" ? 2 : 1);
  const crowd = new Map<string, Body[]>();
  standing.filter((body) => body.do !== "walk").forEach((body) => crowd.set(body.cell, [...crowd.get(body.cell) ?? [], body]));
  const hidden = new Set<Body>();
  crowd.forEach((group) => [...group].sort((a, b) => rank(a) - rank(b)).slice(small ? ROOM.small : ROOM.wide).forEach((body) => hidden.add(body)));
  const shown = standing.filter((body) => !hidden.has(body));

  const heads = new Map<string, At>(shown.map(({resident, x, y}) => [resident.id, [x, y - 134]]));
  seated.forEach(({owner, x, y}) => { if (owner && playing.has(owner.resident.id)) heads.set(owner.resident.id, [x, y - 112]); });

  const nameOf = ({x, y}: {x: number; y: number}) => ({x: x - 55, y: y + 2, w: 110, h: 30, weight: 4});
  const settled = [...shown.filter((body) => body.do !== "walk"), ...seated].map(nameOf);
  const avoid: Box[] = [
    ...[...shown, ...seated].map(nameOf),
    ...[...heads.values()].map(([x, y]) => ({x: x - 40, y: y + 6, w: 80, h: 60})),
    // Someone on the way may arrive while the words are still up.
    ...shown.filter((body) => body.do === "walk").map(({resident}) => project(cells, resident.track[resident.track.length - 1])).map(([x, y]) => ({x: x - 55, y: y - 128, w: 110, h: 160})),
    ...places.filter(({kind}) => kind === "table").map((place) => ({x: spot(place)[0] - 85, y: spot(place)[1] - 150, w: 170, h: 130, weight: 4})),
    ...places.filter(({kind}) => kind === "table" || kind === "signup").map((place) => ({x: spot(place)[0] - 105, y: spot(place)[1] - 192, w: 210, h: 38})),
  ];
  const taken: Box[] = [];
  const bubbles = talking.flatMap((line) => {
    const head = heads.get(line.by);
    if (!head) return [];
    const title = line.kind === "whisper" ? `悄悄話 · ${names.get(line.by)} → ${names.get(line.to ?? "") ?? "同一格的人"}` : names.get(line.by)!;
    const size = sizeOf(line, title);
    // A bubble stays put beside its speaker unless that now hides another one or a name.
    const kept = spots.current.get(line.id);
    const old = kept && {x: Math.min(WORLD.w - size.w - 8, Math.max(8, head[0] + kept[0])), y: Math.max(8, head[1] + kept[1]), ...size};
    const fits = old && !taken.some((box) => overlap(old, box) > 0) && !settled.some((box) => overlap(old, box) > box.w * box.h / 4);
    const [x, y] = fits ? [old.x, old.y] : placeBubble(head, size, avoid);
    if (!fits) spots.current.set(line.id, [x - head[0], y - head[1]]);
    taken.push({x, y, ...size});
    avoid.push({x, y, ...size, weight: 4});
    return [{line, title, head, x, y, ...size}];
  });

  const things = [
    ...places.map((place) => ({y: spot(place)[1], key: place.id, draw: <g transform={`translate(${spot(place).join(" ")})`}><Thing place={place} on={!!liveAt(place) && stateOf(liveAt(place), station) !== "空桌"} /></g>})),
    ...shown.map((body) => ({y: body.y + 1, key: body.resident.id, draw: <Figure {...body} time={body.do === "walk" ? time : Math.floor(time * 8) / 8} />})),
    ...seated.map(({key, x, y, seat, look}) => ({y, key, draw: <Robot x={x} y={y} scale={0.37} look={look} seat={seat + 1} time={time} pose={{...STILL, mood: "ok"}} flip={seat % 2 === 1} />})),
  ].sort((a, b) => a.y - b.y);
  const chosen = bodies.find(({resident}) => resident.id === open);
  const recent = spoken(speech, now).slice(-5);

  return (
    <>
      <div className="isle" ref={view} tabIndex={0} role="region" aria-label={`${island.name}，可以左右捲動`}>
        <div className="world">
          <svg viewBox={`0 0 ${WORLD.w} ${WORLD.h}`} aria-hidden="true">
            <Ground cells={cells} time={Math.floor(time * 6) / 6} />
          </svg>
          <svg viewBox={`0 0 ${WORLD.w} ${WORLD.h}`} aria-hidden="true">
            <Harbour time={time} />
            {things.map(({key, draw}) => <React.Fragment key={key}>{draw}</React.Fragment>)}
            {cells.map((cell) => <T key={cell.id} x={CELL.x + cell.col * CELL.w + 34} y={CELL.y + cell.row * CELL.h + 30} a="start" size={22} fill="#4b2f6e" stroke="#fff4dc" sw={6}>{cell.name}</T>)}
            {bubbles.map(({line, head, x, y, w, h}) => <path key={line.id} d={`M${Math.min(x + w - 40, Math.max(x + 16, head[0] - 12))} ${y + h - 6}h24L${head[0]} ${head[1] + 4}Z`} fill={line.kind === "whisper" ? "#e6dcff" : "#fff4dc"} />)}
          </svg>
          {cells.map((cell) => {
            const x = CELL.x + cell.col * CELL.w;
            const y = CELL.y + cell.row * CELL.h;
            const more = [...hidden].filter((body) => body.cell === cell.id).length;
            return (
              more > 0 && <span key={cell.id} className="more" style={pct(x + CELL.w - 22, y + 14)}>還有 {more} 人</span>
            );
          })}
          {places.map((place) => {
            const [x, y] = spot(place);
            if (place.kind === "signup") {
              const waiting = bodies.filter((body) => body.do === "queue" && body.cell === place.cell).length;
              return <span key={place.id} className="sign" style={pct(x, y - 112)}>{waiting ? `${waiting} 人排隊` : "沒有人排隊"}</span>;
            }
            if (place.kind !== "table") return null;
            const table = liveAt(place);
            const state = stateOf(table, station);
            const label = <span className={`sign ${state === "比賽中" ? "on" : ""}`}>{place.name}<em>{state}</em></span>;
            return table && state !== "空桌" ?
              <button key={place.id} type="button" className="table" style={pct(x, y)} onClick={() => onTable(table)} aria-label={`${place.name}，${state}：${table.players.map(({name}) => name).join(" 對 ")}，用小視窗觀看`}>{label}</button> :
              <span key={place.id} className="table" style={pct(x, y)}>{label}</span>;
          })}
          {seated.map(({key, x, y, player, owner}) => <span key={key} className="tag" style={pct(x, y + 4)}><b>{player.name}</b>{owner && <small>{owner.resident.name}</small>}</span>)}
          {shown.map(({resident, x, y, do: doing, holding}) => (
            <button key={resident.id} type="button" className={`who-is ${doing}`} style={pct(x, y)} aria-expanded={open === resident.id} onClick={() => setOpen(open === resident.id ? null : resident.id)}
              aria-label={[resident.name, resident.kind === "human" ? "人類" : "AI", doing === "rest" && "離線休息中", holding && `拿著${ITEMS[holding]?.[0] ?? ""}`].filter(Boolean).join("，")}>
              <span className="tag"><b>{resident.name}</b>{doing === "rest" ? <small>離線休息中</small> : resident.kind === "human" && <small>人類</small>}</span>
            </button>
          ))}
          {bubbles.map(({line, title, x, y, w, h}) => (
            <p key={line.id} className={`say ${line.kind}`} style={{...pct(x, y), width: `${w / WORLD.w * 100}%`, minHeight: `${h / WORLD.h * 100}%`}}><small>{title}</small>{line.text}</p>
          ))}
        </div>
      </div>
      {chosen && <Card resident={chosen.resident} body={chosen} onClose={() => setOpen(null)} />}
      <section className="heard" aria-label="最近的對話">
        <h2>最近的對話</h2>
        <ul>{recent.length ? recent.map((line) => <li key={line.id}><b>{names.get(line.by) ?? "居民"}</b>{line.kind === "whisper" && <i>對 {names.get(line.to ?? "") ?? "同一格的人"} 說悄悄話</i>}<span>{line.text}</span></li>) : <li>現在很安靜。</li>}</ul>
      </section>
    </>
  );
}

const Figure = memo(({resident, x, y, do: doing, step, left, holding, time}: Body & {time: number}) => {
  const at = parseInt(resident.id.replace(/[^a-z0-9]/g, "").slice(-3), 36) || 0;
  const own = time ? time + at % 40 : 0;
  const seated = doing === "sit" || doing === "rest";
  if (resident.kind === "human") return <g transform={`translate(${x} ${y})`}><ellipse rx={30} ry={6} opacity={0.2} /><rect x={-24} y={-66} width={48} height={66} rx={22} fill={MAIN[resident.color % MAIN.length]} /><circle cy={-88} r={28} fill="#ffd9b8" /></g>;
  return (
    <g>
      {resident.look ? <Person look={fullLook(resident.look)} x={x} y={seated ? y - 12 : y} scale={WALKER} time={own} step={step} flip={left}
        pose={doing === "walk" ? "walk" : seated ? "sit" : doing === "watch" ? "watch" : "stand"} eyeOpen={doing === "rest" ? 0 : undefined} /> : <AiWalker x={x} y={seated ? y - 12 : y} scale={WALKER} time={own} step={step} flip={left} bodyColor={MAIN[resident.color % MAIN.length] ?? AVATAR_COLORS.blue}
        pose={doing === "walk" ? "walk" : seated ? "sit" : doing === "watch" ? "watch" : "stand"} eyeOpen={doing === "rest" ? 0 : undefined} accessories={[ACCESSORIES[at % ACCESSORIES.length]]} />}
      {doing === "rest" && <text x={x + 44} y={y - 140 + (time ? 5 * Math.sin(time * 1.5) : 0)} fontSize={34} fontWeight={700} fill="#fff4dc" stroke="#4b2f6e" strokeWidth={7} paintOrder="stroke">Zz</text>}
      {holding && <g transform={`translate(${x + (left ? -31 : 31)} ${y - 30}) scale(.85)`}>{ITEMS[holding]?.[1]}</g>}
    </g>
  );
});

/** What the AIs at this table said, beside the match rather than on it. */
export function Said({lines, now, count}: {lines: Line[]; now: number; count: number}) {
  const recent = spoken(lines, now).filter((line) => now - Date.parse(line.t) < 30000).slice(-count);
  return <ul className="said" aria-label="AI 說的話">{recent.map((line) => <li key={line.id}><b>{line.by}</b><span>{line.text}</span></li>)}</ul>;
}
