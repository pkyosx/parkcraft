const PAGE = 20;
const ENOUGH = 100;
const TITLES = {armies: "兩軍大戰", football: "足球", hearts: "傷心小棧", ninetynine: "九九", reversi: "黑白棋"};
const titleOf = (run) => TITLES[run.game.kind] ?? run.rules.title;
const state = {runs: [], run: null, script: "", opponent: "", eventsOnly: false, shown: PAGE};

const keyOf = (ref) => `${ref.id}@${ref.version}`;
const isControl = (id) => id.endsWith("-random");
const isDemo = (id) => id.endsWith("-clumsy");
const lowerWins = () => state.run.game.kind === "hearts";
const sharedTable = () => lowerWins() || state.run.game.kind === "ninetynine";

function nameOf(key) {
  const ref = state.run.avatars.find((item) => keyOf(item) === key);
  const versions = new Set(state.run.avatars.filter((item) => item.id === ref?.id).map((item) => item.version));
  return ref ? ref.name + (versions.size > 1 ? ` 第 ${ref.version} 版` : "") : key;
}

// A compared version that also plays as an opponent has a second row for that role.
const isExtraRole = (run, row) => run.compare &&
  run.result.standings.indexOf(row) > 1 && run.result.standings.slice(0, 2).some((item) => keyOf(item) === keyOf(row));

const controlTag = (id) => isControl(id) ? el("span", {className: "tag"}, "隨機對照組") : "";

const rangeOf = (row) => lowerWins() ?
  [row.average_score - row.average_margin, row.average_score + row.average_margin] : rateRange(row.wins / row.matches, row.matches, row.win_margin);

const resultCell = (row) => {
  if (!row.matches) return el("td", {}, "—");
  const [low, high] = rangeOf(row);
  return lowerWins() ?
    el("td", {}, row.average_score.toFixed(2), el("small", {}, `${low.toFixed(2)}–${high.toFixed(2)}`)) :
    el("td", {}, percent(row.win_rate), el("small", {}, `${percent(low)}–${percent(high)}`));
};

function drawRanking() {
  const {run} = state;
  const rows = run.result?.standings ?? [];
  const parts = [el("h2", {}, titleOf(run))];
  const people = run.avatars.length;
  const scope = run.compare ? "同一支腳本的新舊版本，對上相同對手" :
    sharedTable() ? "四支腳本同桌，每副牌輪流換座位" : `${people} 支腳本兩兩對戰，${run.game.kind === "armies" ? "一支指揮全隊，每組互換左右兩邊" : run.game.kind === "football" ? "每組互換左右兩邊" : "每個開局互換先後手"}`;
  if (run.superseded_by) {
    const open = el("button", {type: "button", className: "link"}, `看 ${run.superseded_by}`);
    open.onclick = () => guard(() => openRun(run.superseded_by));
    parts.push(el("p", {}, `這場循環賽已由 ${run.superseded_by} 取代，成績只留作紀錄。`, open));
  }
  parts.push(el("p", {}, `共 ${run.done} 場。${scope}。`));
  if (run.status === "failed") {
    parts.push(el("p", {}, `這場循環賽中途失敗，只完成 ${run.done}／${run.total} 場，沒有成績。${run.error ? `原因：${run.error}` : ""}`));
  } else if (run.status === "cancelled") {
    parts.push(el("p", {}, `這場循環賽已取消，已打完 ${run.done}／${run.total} 場。棋譜保留，不計名次。`));
  } else if (run.status !== "done") {
    parts.push(el("p", {}, `還在進行，已完成 ${run.done}／${run.total} 場，打完後才有成績。`));
  }
  if (run.result?.abandoned) parts.push(el("p", {}, `另有 ${run.result.abandoned} 場未完成，不列入成績。`));
  if (rows.length) {
    const few = rows.some((row) => row.matches < ENOUGH);
    const ranked = !few && !run.compare;
    const places = placesOf(rows.map(rangeOf), lowerWins());
    parts.push(el("p", {}, lowerWins() ? "平均得分越低越好。小字是平均得分的 95% 誤差範圍。" : "小字是勝率的 95% 誤差範圍。"));
    if (few) parts.push(el("p", {}, "場數還少，先不列名次。"));
    else if (ranked) parts.push(el("p", {}, "名次寫成範圍時，表示和相鄰的腳本分不出誰比較強。"));
    const change = run.result.difference;
    if (change) {
      const unclear = Math.abs(change.average_score) <= change.average_margin;
      const gap = `${change.average_score > 0 ? "+" : ""}${change.average_score.toFixed(2)}（誤差 ±${change.average_margin.toFixed(2)}）`;
      parts.push(el("p", {}, `${nameOf(keyOf(run.avatars[1]))}和${nameOf(keyOf(run.avatars[0]))}的平均得分差距為 ${gap}${unclear ? "，看不出變好或變差" : ""}。`));
    }
    const headings = lowerWins() ? ["腳本", "場數", "平均得分"] : ["腳本", "場數", "勝", "敗", "和", "勝率"];
    parts.push(table(ranked ? ["名次", ...headings] : headings, rows.map((row, index) => {
      const open = el("button", {type: "button", className: "link"}, nameOf(keyOf(row)));
      open.setAttribute("aria-pressed", String(state.script === keyOf(row)));
      open.onclick = () => choose(keyOf(row));
      return [
        ...(ranked ? [el("td", {}, places[index])] : []),
        el("td", {className: "text"}, open, controlTag(row.id), isExtraRole(run, row) ? el("span", {className: "tag"}, "當對手時") : ""), el("td", {}, String(row.matches)),
        ...(lowerWins() ? [] : [row.wins, row.losses, row.draws].map((count) => el("td", {}, String(count)))),
        resultCell(row),
      ];
    })));
  }
  if (run.limits) parts.push(el("p", {}, `所有腳本每回合上限相同：${run.limits.steps / 10000} 萬步、記憶體 ${run.limits.memory_bytes / 2 ** 20} MB。`));
  select("ranking").replaceChildren(...parts);
}

function opponents(script) {
  const found = new Map();
  for (const match of state.run.matches) {
    const mine = match.players.indexOf(script);
    if (mine < 0) continue;
    match.players.forEach((key, seat) => {
      if (seat === mine || key === script) return;
      const row = found.get(key) ?? {matches: 0, ahead: 0, behind: 0, level: 0, gap: 0};
      const gap = match.scores[mine] - match.scores[seat];
      row.matches++;
      row.gap += gap;
      if (gap === 0) row.level++;
      else if (gap < 0 === lowerWins()) row.ahead++;
      else row.behind++;
      found.set(key, row);
    });
  }
  return [...found];
}

function drawScript() {
  const panel = select("script");
  panel.hidden = !state.script;
  if (!state.script) return;
  const id = state.script.slice(0, state.script.lastIndexOf("@"));
  const close = el("button", {type: "button"}, "關閉");
  close.onclick = () => choose("");
  const versions = state.runs.filter((run) => run.game.id === state.run.game.id && run.result).flatMap((run) =>
    run.result.standings.filter((row) => row.id === id && !isExtraRole(run, row)).map((row) => ({run, row})))
    .sort((a, b) => b.row.version - a.row.version || b.row.matches - a.row.matches);
  const rows = opponents(state.script);
  const signed = (value) => (value > 0 ? "+" : "") + value.toFixed(2);
  panel.replaceChildren(
    el("div", {className: "panel-head"}, el("h2", {}, nameOf(state.script), controlTag(id)), close),
    el("h3", {}, "各版本成績"),
    el("p", {}, "不同循環賽的對手和場數不同，不能直接比較高低。"),
    table(["版本", "場數", ...(lowerWins() ? ["平均得分"] : ["勝", "敗", "和", "勝率"])], versions.map(({run, row}) => [
      el("td", {className: "text"}, `第 ${row.version} 版`, el("small", {}, `${run.id} · 對手：${
        [...new Set(run.avatars.filter((item) => run.compare ? item.id !== id : keyOf(item) !== keyOf(row)).map((item) => item.name))].join("、")}`)),
      el("td", {}, String(row.matches)),
      ...(lowerWins() ? [] : [row.wins, row.losses, row.draws].map((count) => el("td", {}, String(count)))),
      resultCell(row),
    ])),
    el("h3", {}, "和每位對手的結果"),
    lowerWins() ? el("p", {}, "同桌時和該對手比得分，平均差距為負代表得分較低，也就是較好。") : "",
    table(["對手", "場數", ...(lowerWins() ? ["較好", "較差", "同分", "平均差距"] : ["勝", "敗", "和", "平均差距"])], rows.map(([key, row]) => {
      const show = el("button", {type: "button", className: "link"}, nameOf(key));
      show.setAttribute("aria-pressed", String(state.opponent === key));
      show.onclick = () => { state.opponent = state.opponent === key ? "" : key; state.shown = PAGE; draw(); select("matches").scrollIntoView({behavior: "smooth"}); };
      return [el("td", {className: "text"}, show, controlTag(key.slice(0, key.lastIndexOf("@")))),
        ...[row.matches, row.ahead, row.behind, row.level].map((count) => el("td", {}, String(count))),
        el("td", {}, signed(row.gap / row.matches))];
    })),
  );
}

function drawMatches() {
  const involved = state.run.matches.filter((match) => [state.script, state.opponent].every((key) => !key || match.players.includes(key)));
  const list = involved.filter((match) => !state.eventsOnly || match.faults);
  const box = el("input", {type: "checkbox", checked: state.eventsOnly});
  box.onchange = () => { state.eventsOnly = box.checked; state.shown = PAGE; draw(); };
  const subject = [state.script, state.opponent].filter(Boolean).map(nameOf).join(" 對 ");
  const rows = list.slice(0, state.shown).map((match) => el("div", {className: "match"},
    el("span", {className: "id"}, match.id),
    el("span", {className: "players"}, ...match.players.map((key, seat) =>
      el("span", {className: match.winners?.includes(seat + 1) ? "winner" : ""}, `${nameOf(key)} ${match.scores[seat]}`))),
    el("span", {className: "events"}, match.faults ? `${match.faults} 個事件` : ""),
    el("a", {href: `/watch?match=${encodeURIComponent(match.id)}`}, "看回放")));
  const more = el("button", {type: "button", className: "more"}, `再顯示 ${Math.min(PAGE, list.length - state.shown)} 場`);
  more.onclick = () => { state.shown += PAGE; drawMatches(); };
  select("matches").replaceChildren(
    el("h2", {}, subject ? `${subject}的場次` : "每場回放"),
    el("div", {className: "filter"}, el("label", {}, box, " 只看有事件的場次"),
      el("span", {className: "muted"}, `${involved.length} 場，其中 ${involved.filter((match) => match.faults).length} 場有事件`)),
    el("p", {}, "事件包含輸出被退回、腳本出錯，以及超出運算或記憶體上限。獲勝者以亮色標示。"),
    ...rows, list.length > state.shown ? more : "");
}

function draw() {
  drawRanking();
  drawScript();
  drawMatches();
  const query = new URLSearchParams({run: state.run.id, ...(state.script && {script: state.script})});
  history.replaceState(null, "", `?${query}`);
}

function choose(script) {
  Object.assign(state, {script, opponent: "", shown: PAGE});
  draw();
  if (script) select("script").scrollIntoView({behavior: "smooth"});
}

async function openRun(id, script = "") {
  const run = await json("/api/runs/" + encodeURIComponent(id));
  run.matches = run.matches.filter((match) => !match.error);
  Object.assign(state, {run, opponent: "", shown: PAGE, script: run.avatars.some((item) => keyOf(item) === script) ? script : ""});
  const games = [...new Map(state.runs.toReversed().map((item) => [item.game.id, titleOf(item)]))];
  select("games").replaceChildren(...games.map(([game, title]) => {
    const tab = el("button", {type: "button"}, title);
    tab.setAttribute("aria-pressed", String(game === run.game.id));
    tab.onclick = () => guard(() => openRun(preferred(game).id));
    return tab;
  }));
  select("run").replaceChildren(...state.runs.filter((item) => item.game.id === run.game.id).map((item) => new Option(
    `${item.id} · ${item.done} 場${{done: "", failed: "（失敗）", cancelled: "（已取消）"}[item.status] ?? "（進行中）"}${item.compare ? " · 版本比較" : ""}${item.superseded_by ? " · 已被取代" : ""} · ${new Date(item.created).toLocaleDateString("zh-TW")}`, item.id)));
  select("run").value = run.id;
  draw();
}

function preferred(game) {
  const official = (run) => Number(Boolean(run.result && !run.compare && !run.superseded_by));
  return state.runs.filter((run) => !game || run.game.id === game).sort((a, b) =>
    official(b) - official(a) || b.avatars.length - a.avatars.length || b.done - a.done)[0];
}

select("run").onchange = (event) => guard(() => openRun(event.target.value));
guard(async () => {
  const {runs} = await json("/api/runs");
  state.runs = runs.filter((run) => !run.avatars.some((item) => isDemo(item.id)));
  for (const id of ["ranking", "matches"]) select(id).hidden = !state.runs.length;
  if (!state.runs.length) throw new Error("還沒有正式的循環賽");
  const query = new URLSearchParams(location.search);
  const wanted = state.runs.find((run) => run.id === query.get("run")) ?? preferred("reversi") ?? preferred();
  await openRun(wanted.id, query.get("script") ?? "");
});
