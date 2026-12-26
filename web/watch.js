let lobby;
let activeGame = "";
let activeMatch = "";
let match;
let cursor = null;
let linked = null;
let closed = false;
let notesKey = "";
/** The match on the page. One that is over starts once, when it is opened. */
let opened = "";
let playing = false;
let ticking;

const PACE = 1200;
const calm = matchMedia("(prefers-reduced-motion: reduce)");

function setPlaying(on) {
  playing = on;
  clearInterval(ticking);
  if (on) ticking = setInterval(() => { if (!document.hidden) advance(); }, PACE);
}

function advance() {
  const last = match.events.length - 1;
  cursor = Math.min(last, (cursor ?? last) + 1);
  if (cursor === last) setPlaying(false);
  display();
}

/** Somebody who picks a step wants to look at it. */
function goTo(step) {
  setPlaying(false);
  cursor = step;
  display();
}

/** Until the next match has been read, the old one must not go on in its place. */
function leave() {
  setPlaying(false);
  opened = "";
  cursor = null;
  closed = false;
}

function button(game) {
  const node = document.createElement("button");
  node.className = "game-option";
  node.type = "button";
  node.setAttribute("aria-pressed", String(game.id === activeGame));
  const title = document.createElement("strong");
  title.textContent = game.rules.title;
  const detail = document.createElement("small");
  detail.textContent = renderers[game.kind].summary(game.rules);
  node.append(title, detail);
  node.onclick = () => {
    activeGame = game.id;
    activeMatch = "";
    leave();
    refresh();
  };
  return node;
}

const rejections = (event) => event.rejected_count ?? event.rejected?.length ?? 0;

function drawNotes(event, renderer, step) {
  const nodes = [];
  const paragraph = (text) => {
    const node = document.createElement("p");
    node.textContent = text;
    nodes.push(node);
  };
  if (event?.fault_detail?.message) {
    const {message, line} = event.fault_detail;
    paragraph(`腳本${line ? `第 ${line} 行` : ""}${event.fault === "error" ? "出錯" : ""}：${message}`);
  }
  const count = event ? rejections(event) : 0;
  const refused = `${event && !faultOf(event) ? `${step} ` : ""}輸出被退回`;
  const listed = event?.rejected ?? [];
  const describe = ({action, reason}) => {
    const text = typeof action === "string" ? action : renderer.action(action ?? {}) || JSON.stringify(action);
    return text ? `${text}，${reason}` : reason;
  };
  if (count === 1 && listed.length) {
    paragraph(`${refused}：${describe(listed[0])}`);
  } else if (listed.length) {
    const box = document.createElement("details");
    const heading = document.createElement("summary");
    heading.textContent = `${refused} ${count} 次`;
    const list = document.createElement("ol");
    for (const item of listed) {
      const row = document.createElement("li");
      row.textContent = describe(item);
      list.append(row);
    }
    box.append(heading, list);
    if (count > listed.length) box.append(`只保留前 ${listed.length} 次`);
    nodes.push(box);
  } else if (count) {
    paragraph(`${refused} ${count} 次，內容於完賽後公開`);
  }
  select("notes").replaceChildren(...nodes);
}

function drawMarks(events, renderer, names) {
  const marks = events.flatMap((event, index) => {
    const count = rejections(event);
    const label = [faultOf(event) && incidentLabel(event), count && `輸出被退回 ${count} 次`].filter(Boolean).join("，");
    if (!label) return [];
    const mark = document.createElement("i");
    mark.style.left = `${100 * index / (events.length-1)}%`;
    mark.title = `${renderer.step(index, event, names)}：${label}`;
    mark.dataset.step = index;
    return [mark];
  });
  select("marks").replaceChildren(...marks);
  select("marks").hidden = select("jumps").hidden = !marks.length;
}

const markedSteps = () => [...select("marks").children].map((mark) => Number(mark.dataset.step));

function drawJumps(index) {
  const steps = markedSteps();
  const jump = (id, step) => {
    select(id).disabled = step === undefined;
    select(id).onclick = () => goTo(step);
  };
  jump("previousMark", steps.findLast((step) => step < index));
  jump("nextMark", steps.find((step) => step > index));
}

const scriptGoal = (goal) => goal.split("。").filter((sentence) => sentence && !/分鐘|\d 秒/.test(sentence)).join("。") + "。";

// The offline copy of this page leaves these parts out.
function drawOnlineParts(game) {
  const back = select("backToResults");
  if (!back) return;
  const ranked = match?.ranking || match?.show;
  back.hidden = !match?.participants;
  back.textContent = ranked ? "看排名" : "回戰績頁";
  back.href = ranked ? `/ranking?game=${encodeURIComponent(match.game)}` : `/results?run=${encodeURIComponent(match?.id.split("-")[0] ?? "")}`;
  const downloads = select("downloads");
  downloads.hidden = !match?.position.result;
  if (!downloads.hidden && downloads.dataset.match !== match.id) {
    downloads.dataset.match = match.id;
    downloads.replaceChildren(...downloadButtons(match.id, game));
  }
}

function display() {
  if (!lobby) return;
  const game = lobby.games.find((item) => item.id === activeGame);
  if (!game) return;
  const renderer = renderers[game.kind];
  const rules = match?.rules ?? game.rules;
  const events = match?.events ?? [];
  const recorded = cursor !== null ? events[cursor] : undefined;
  const shown = recorded?.position ?? match?.position ?? renderer.initial(rules);
  const position = match?.simulation ? {...shown, clock_ms: undefined, turn_deadline: undefined} : shown;
  const players = match?.players ?? [];
  const names = renderer.names(match?.players ?? Array(position.card_counts?.length ?? 2).fill(""));
  const remaining = !recorded && position.turn_deadline && !position.result && match?.started_at && events.length ?
    clock(Date.parse(position.turn_deadline) - Date.now()) : null;
  select("roomTitle").textContent = game.kind === "board" ? rules.title : game.rules.title;
  select("roomInfo").textContent = `規則第 ${match?.version ?? game.version} 版`;
  select("goal").textContent = match?.simulation ? scriptGoal(rules.goal) : rules.goal;
  const limits = match?.simulation && match.limits;
  select("limits").hidden = !limits;
  if (limits) select("limitsText").textContent = `腳本每回合最多 ${limits.steps / 10000} 萬步、記憶體 ${limits.memory_bytes / 2 ** 20} MB，超出就中斷。`;
  drawOnlineParts(game);
  // A screen reader would read out every step.
  select("matchStatus").setAttribute("aria-live", playing ? "off" : "polite");
  select("matchStatus").textContent = match ?
    renderer.status(match, position, names, remaining) + (match.show ? "" : match.simulation ? " · 模擬" : "") : "這款遊戲還沒有可看的比賽，循環賽的回放在戰績頁。";
  drawScores(select("scoreboard"), renderer, position, names, remaining);
  const board = select("board");
  board.removeAttribute("style");
  const event = recorded ?? events.at(-1);
  renderer.draw(board, rules, position, players, remaining, event);
  select("replay").hidden = events.length < 2;
  select("scrub").max = Math.max(0, events.length-1);
  select("scrub").value = cursor ?? events.length-1;
  const index = events.indexOf(event);
  const finished = Boolean(match?.position.result);
  select("play").hidden = !finished;
  select("play").textContent = playing ? "暫停" : index === events.length - 1 ? "重播" : "播放";
  select("live").textContent = finished ? "看結果" : "最新局面";
  const label = event ? incidentLabel(event) : "";
  select("event").textContent = event ?
    (label ? `${label}（${renderer.step(index, event, names)}）：` : "") + renderer.event(event, names) : "";
  // Redrawing on every poll would close the list a viewer has just opened.
  const key = [match?.id, index, events.length, Boolean(match?.position.result)].join();
  if (key !== notesKey) {
    notesKey = key;
    drawNotes(event, renderer, event && index > 0 ? renderer.step(index, event, names) : "");
    drawMarks(events, renderer, names);
    drawJumps(index);
  }
}

// Played to check the server before the park opened. A link still opens it.
const UNLISTED = new Set(["DOAZSRS33Z5AIWKXGM7PRYTZDO"]);
const KINDS = {live: "現場賽", exhibition: "表演賽", challenge: "挑戰賽", rematch: "再來一場"};
const PAGE = 20;
let listed = PAGE;
let listedAt = 0;
let listProblem = "";

/** Every finished live match, and the exhibitions that the server still lists. Who won is left for the replay to tell. */
async function drawFinished() {
  if (Date.now() - listedAt < 30000) return;
  listedAt = Date.now();
  const live = await json("/api/live").catch((error) => { listProblem = error.message; });
  if (!live) return;
  listProblem = "";
  const seen = Date.parse(live.now) - live.delay_ms;
  const found = new Map();
  await Promise.all(lobby.games.map(async (game) => {
    const url = "/api/ranking/" + encodeURIComponent(game.id);
    const first = await json(url + "/matches").catch(() => null);
    if (!first?.total) return;
    // The oldest come first, so the newest are on the last two pages.
    const pages = [first.pages, first.pages - 1].filter((page) => page > 1);
    const [ranking, ...later] = await Promise.all([json(url), ...pages.map((page) => json(`${url}/matches?page=${page}`))]);
    const names = new Map(ranking.standings.map(({id, name}) => [id, name]));
    for (const item of [...(pages.length < 2 ? first.matches : []), ...later.flatMap(({matches}) => matches)]) {
      found.set(item.match, {...item, kind: "live", title: game.rules.title, players: item.players.map((ref) => {
        const id = ref.slice(0, ref.lastIndexOf("@"));
        return {name: names.get(id) ?? id};
      })});
    }
  }));
  for (const item of live.recent) found.set(item.match, {...item, title: item.game.title});
  // A result stays out of sight until everybody has watched the last move.
  const rows = [...found.values()].filter((item) => Date.parse(item.ended_at) <= seen).sort((a, b) => Date.parse(b.ended_at) - Date.parse(a.ended_at));
  const draw = () => {
    select("finishedList").replaceChildren(...(rows.length ? rows.slice(0, listed).map((item) => {
      const time = new Date(item.ended_at).toLocaleString("zh-TW", {month: "numeric", day: "numeric", hour: "2-digit", minute: "2-digit", hour12: false});
      // The replay page sends games without a stage of their own back here.
      const link = el("a", {href: `/replay?match=${encodeURIComponent(item.match)}`},
        el("strong", {}, `${item.title} · ${KINDS[item.kind] ?? item.kind}`), el("time", {}, time),
        el("span", {}, ...item.players.map((player) => el("span", {}, player.name))));
      return el("li", {}, link);
    }) : [el("li", {}, "還沒有播完的比賽。")]));
    select("moreFinished").hidden = rows.length <= listed;
  };
  select("moreFinished").onclick = () => { listed += PAGE; draw(); };
  draw();
}

async function refresh() {
  try {
    lobby = await json("/api/lobby");
    if (!window.archive) lobby.matches = lobby.matches.filter(({id}) => !UNLISTED.has(id));
    const desired = new URL(location.href).searchParams.get("match");
    if (desired && !linked && !lobby.matches.some((item) => item.id === desired)) {
      linked = await json("/api/matches/" + encodeURIComponent(desired)).catch(() => null) ?? {missing: !activeGame};
    }
    const tables = linked?.id && !lobby.matches.some((item) => item.id === linked.id) ? [linked, ...lobby.matches] : lobby.matches;
    const linkedMatch = !activeGame && tables.find((item) => item.id === desired);
    if (linkedMatch) {
      activeGame = linkedMatch.game;
      activeMatch = linkedMatch.id;
    }
    if (!activeGame) {
      const wanted = new URL(location.href).searchParams.get("game");
      activeGame = (lobby.games.find((item) => item.id === wanted) ?? lobby.games[0])?.id;
    }
    const list = tables.filter((item) => item.game === activeGame);
    if (!list.some((item) => item.id === activeMatch)) {
      if (activeMatch) {
        leave();
        closed = true;
      }
      activeMatch = list[0]?.id ?? "";
    }
    const options = list.map((item) => new Option(
      `${item.position.result ? "已結束" : item.players.every(Boolean) ? "進行中" : "候場"} · ${item.players.filter(Boolean).join(" ／ ")}`, item.id));
    select("tables").replaceChildren(...(options.length ? options : [new Option("還沒有比賽", "")]));
    select("tables").value = activeMatch;
    select("catalog").replaceChildren(...lobby.games.map(button));
    if (!activeMatch) match = null;
    else if (match?.id !== activeMatch || !match.position.result) match = await json("/api/matches/" + encodeURIComponent(activeMatch));
    if (match && match.id !== opened) {
      opened = match.id;
      const over = Boolean(match.position.result) && match.events?.length > 1;
      cursor = over ? 0 : null;
      setPlaying(over && !calm.matches);
    }
    display();
    const finished = select("finished");
    if (finished) {
      finished.hidden = Boolean(desired) && !linked?.missing;
      select("games").hidden = !finished.hidden && !lobby.matches.length;
      if (!finished.hidden) await drawFinished();
    }
    select("error").textContent = closed ? "剛才觀看的比賽已不在清單上" : linked?.missing ? "找不到連結指定的對局" : select("finished")?.hidden === false ? listProblem : "";
  } catch (error) {
    select("error").textContent = error.message;
  }
}
select("tables").onchange = (event) => { activeMatch = event.target.value; leave(); refresh(); };
select("scrub").oninput = (event) => goTo(Number(event.target.value));
select("marks").onclick = ({clientX}) => {
  const distance = (mark) => Math.abs(mark.getBoundingClientRect().x - clientX);
  const nearest = [...select("marks").children].sort((a, b) => distance(a) - distance(b))[0];
  goTo(Number(nearest.dataset.step));
};
select("previous").onclick = () => goTo(Math.max(0, (cursor ?? match.events.length-1)-1));
select("next").onclick = () => goTo(Math.min(match.events.length-1, (cursor ?? match.events.length-1)+1));
select("live").onclick = () => goTo(null);
select("play").onclick = () => {
  if (!playing && (cursor ?? match.events.length-1) === match.events.length-1) cursor = 0;
  setPlaying(!playing);
  display();
};
refresh();
if (!window.archive) setInterval(() => { if (!document.hidden) refresh(); }, 5000);
