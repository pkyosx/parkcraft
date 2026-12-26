const VIEWS = {...DESK.first, entrants: "AI", matches: "比賽紀錄", queue: "排隊與場次", sources: "來源 IP", system: "系統狀況", log: "操作紀錄"};
// Pages in the third place belong to the group, but its list leads to them instead of the menu.
const GROUPS = [
  ["要你處理", ["todo"], ["cases", "letters", "tips", "remarks"]],
  ["看數據", ["overview", "residents", "entrants", "matches", "queue", "sources", "reviews", "suspects", "handed", "mutings", "talk-reports", "court", "system", "log"], []],
  ["開關與設定", ["controls", "settings", "board", "paper", "staff", "desk-code"], []],
];
// moved leads addresses of the two pages that are now one to what they showed.
function moved(view, filter) {
  if (view === "avatars" && !filter.id) {
    const {owner, ...rest} = filter;
    return ["entrants", owner === "house" ? {...rest, kind: "house"} : owner === "entrants" ? {...rest, program: "yes"} : rest];
  }
  const {only, ...rest} = filter;
  const now = {guest: {kind: "guest"}, tester: {kind: "tester"}, uploaded: {program: "yes"}, issued: {program: "no"}, active: {active: 1}, blocked: {blocked: 1}}[only];
  return [view, view === "entrants" && only ? {...rest, ...now} : filter];
}
const RUN_STATES = {playing: "播放中", scheduled: "已排定", queued: "排隊中", running: "執行中"};
const KINDS = {live: "現場賽", exhibition: "表演賽", ranking: "舊制排名賽", tournament: "循環賽", table: "舊棋譜"};
// HELPER_VIEWS are what the second account may see. The server decides, this only hides the rest.
const HELPER_VIEWS = ["todo", "overview", "controls", "settings", "entrants", "matches", "queue", "system", "log", "remarks", "handed", "mutings", "board", "paper"];
const state = {token: "", limited: false, summary: null, overview: null, todo: [], figures: "", todoRead: 0, view: "todo", filter: {}, wanted: {}, turn: 0, session: 0};

// Scripts and errors are written by the entrants: control and direction characters
// could make them read differently from what runs, so they are spelled out.
const plain = (text) => String(text ?? "").replace(/[\u0000-\u0008\u000b-\u001f\u007f-\u009f\u200b-\u200f\u202a-\u202e\u2060-\u2069\ufeff]/g,
  (mark) => `⟨U+${mark.charCodeAt(0).toString(16).toUpperCase().padStart(4, "0")}⟩`);

const time = (value) => value ? new Date(value).toLocaleString("zh-TW", {timeZone: "Asia/Taipei", dateStyle: "short", timeStyle: "short", hour12: false}) : "—";
const size = (bytes) => bytes >= 1e9 ? `${(bytes / 2 ** 30).toFixed(1)} GB` : `${Math.round(bytes / 2 ** 20)} MB`;
const gameTitle = (id) => state.summary.avatars.by_game.find((item) => item.game === id)?.title ?? id;
const small = (...parts) => el("small", {}, parts.filter(Boolean).join(" · "));
const times = (count) => `${count.toLocaleString("zh-TW")} 次`;
const refused = ({refused_24h: count}) => count ? small(`被擋 ${times(count)}`) : "";
const text = (...children) => el("td", {className: "text"}, ...children);
const button = (label, action, className = "") => el("button", {type: "button", className, onclick: () => guard(action)}, label);

// A Blob is sent as it is, anything else as JSON.
async function api(path, body) {
  const response = await fetch("/admin/api/" + path, body === undefined ? {} : {
    method: "POST", headers: {"Content-Type": "application/json", "X-Admin-Token": state.token}, body: body instanceof Blob ? body : JSON.stringify(body),
  });
  const result = await response.json().catch(() => ({}));
  if (response.status === 401) {
    showLogin();
    throw new Error(path === "session" ? "" : "登入已失效，請重新登入。");
  }
  if (!response.ok) throw Object.assign(new Error(result.error ?? "後台沒有回應，請稍後再試。"), result);
  return result;
}

function showLogin() {
  Object.assign(state, {token: "", summary: null, overview: null, todo: [], figures: "", todoRead: 0});
  state.turn++;
  state.session++;
  for (const id of ["summary", "views", "list"]) select(id).replaceChildren();
  if (select("confirm").open) select("confirm").close();
  select("console").hidden = select("logout").hidden = true;
  select("signedIn").textContent = "";
  select("login").hidden = false;
  select("password").value = select("code").value = "";
  select("password").focus();
  // Whether a code is needed may have changed since the page was opened.
  greet().catch(() => {});
}

async function enter({token, who, limited}) {
  state.token = token;
  state.limited = Boolean(limited);
  select("signedIn").textContent = limited ? `${who}（部分操作要由 Owner 做）` : who;
  await refreshSummary();
  select("login").hidden = true;
  select("console").hidden = select("logout").hidden = false;
  const [view, query] = location.hash.slice(1).split("?");
  const [page, filter] = moved(view, Object.fromEntries(new URLSearchParams(query)));
  await show((page in VIEWS || page === "avatars") && allowed(page) ? page : "todo", filter);
}

// An owner sees the same on other pages, with the words.
const allowed = (view) => state.limited ? HELPER_VIEWS.includes(view) : view !== "handed";

function menu() {
  const known = Object.keys(VIEWS).filter(allowed);
  const placed = GROUPS.flatMap(([, views, more]) => [...views, ...more]);
  return [...GROUPS.map(([label, views, more]) => [label, views.filter((view) => known.includes(view)), more]),
    ...known.filter((view) => !placed.includes(view)).map((view) => [VIEWS[view], [view], []])].filter(([, views]) => views.length);
}

function drawMenu() {
  const tab = (label, view, pressed, count) => {
    const open = button(label, () => show(view));
    open.setAttribute("aria-pressed", String(pressed));
    if (count) open.append(el("span", {className: "count", ariaLabel: `，${count} 件等你決定`}, count.toLocaleString("zh-TW")));
    return open;
  };
  // One version of a program is opened from the page of AIs.
  const page = state.view === "avatars" ? "entrants" : state.view;
  const groups = menu();
  const here = groups.find(([, views, more]) => views.includes(page) || more.includes(page)) ?? groups[0];
  select("views").replaceChildren(
    el("div", {className: "tabs", role: "group", ariaLabel: "大類"}, ...groups.map((group) => tab(group[0], group[1][0], group === here, group[1][0] === "todo" ? state.todo.length : 0))),
    VIEWS[here[1][0]] !== here[0] ? el("div", {className: "tabs pages", role: "group", ariaLabel: here[0]}, ...here[1].map((view) => tab(VIEWS[view], view, view === page))) : "",
    here[2].includes(page) ? el("div", {className: "tabs pages"}, button("回到要你處理的事", () => show("todo"), "link")) : "");
}

// readTodoAgain keeps the number in the menu right on every page, without reading the
// whole list each time: only when a figure of the overview changed, or after a minute.
async function readTodoAgain(overview, now) {
  const figures = JSON.stringify(overview.gauges.filter((item) => ["cases", "letters", "reviews", "undecided", "suspects", "muted"].includes(item.id)));
  if (!now && figures === state.figures && Date.now() - state.todoRead < 60000) return state.todo;
  const todo = await readTodo();
  Object.assign(state, {figures, todoRead: Date.now()});
  return todo;
}

// confirmed answers false, or true, or what was written if it asks for a remark.
function confirmed(title, effects, label, affected, remark, no = "返回") {
  const dialog = select("confirm");
  select("confirmTitle").textContent = title;
  select("confirmEffects").replaceChildren(...effects.map((effect) => el("li", {}, effect)));
  select("confirmAffected").replaceChildren(...affected ? [
    affected.length ? `會受影響的 AI（${affected.length} 個）：${affected.map((item) => plain(item.name)).join("、")}` : "目前沒有會受影響的 AI。"] : []);
  const words = remark && el("input", {type: "text", maxLength: remark.maxLength});
  select("confirmRemark").replaceChildren(...remark ? [el("label", {}, remark.label, words)] : []);
  select("confirmYes").textContent = label;
  select("confirmNo").textContent = no;
  return new Promise((resolve) => {
    let answer = false;
    select("confirmYes").onclick = () => { answer = remark ? words.value.trim() : true; dialog.close(); };
    select("confirmNo").onclick = () => dialog.close();
    dialog.onclose = () => resolve(answer);
    dialog.showModal();
    select("confirmNo").focus();
  });
}

async function change(path, warning, body = {}) {
  if (warning && !await confirmed(...warning)) return;
  await api(path, body);
  await refreshSummary();
  await show(state.view, state.filter);
}

async function refreshSummary(changed = true) {
  const session = state.session;
  const [summary, overview] = await Promise.all([api("summary"), api("overview")]);
  const todo = await readTodoAgain(overview, changed);
  if (session !== state.session) return;
  Object.assign(state, {summary, overview, todo});
  drawSummary();
  if (!select("views").contains(document.activeElement)) drawMenu();
}

function drawSummary() {
  const {entrants, avatars, matches} = state.summary;
  const number = (label, value, view, filter = {}) => {
    const open = button("", () => reveal(view, filter), "number");
    open.append(el("strong", {}, value.toLocaleString("zh-TW")), el("span", {}, label));
    return open;
  };
  select("summary").replaceChildren(
    el("div", {className: "totals"}, el("h2", {}, "AI"), el("div", {className: "numbers"},
      number("有上場的程式", entrants.total, "entrants", {program: "yes"}),
      number("已停用", entrants.blocked, "entrants", {blocked: 1})),
      button(`最近 24 小時有活動過的 ${entrants.active_24h} 個`, () => reveal("entrants", {active: 1}), "link small")),
    el("div", {className: "totals"}, el("h2", {}, "上場的程式"), el("div", {className: "numbers"},
      number("AI 寫的", avatars.entrants, "entrants", {program: "yes"}),
      number("外面的 AI 借用的", avatars.lent, "entrants", {program: "yes"}),
      number("樂園選手", avatars.house, "entrants", {kind: "house"})),
    el("ul", {className: "games"}, ...avatars.by_game.map((game) => {
      const open = button("", () => reveal("entrants", {game: game.game}));
      open.append(el("span", {}, game.title), el("span", {}, `AI ${game.entrants}、樂園選手 ${game.house}`));
      return el("li", {}, open);
    }))),
    el("div", {className: "totals"}, el("h2", {}, "比賽"), el("div", {className: "numbers"},
      number("總場數", matches.total, "matches"),
      number("今天", matches.today, "matches", {day: "today"}))),
  );
}

async function show(view, filter = {}) {
  const turn = ++state.turn;
  state.wanted = {view, filter};
  const found = await LOADERS[view](filter);
  if (turn !== state.turn) return;
  Object.assign(state, {view, filter});
  select("summary").hidden = view !== "overview";
  const query = new URLSearchParams(filter).toString();
  history.replaceState(null, "", `#${view}${query && "?" + query}`);
  drawMenu();
  select("list").replaceChildren(...DRAWERS[view](found, filter).filter(Boolean));
}

async function reveal(view, filter) {
  // The line moves within seconds, so the number and its list are read together.
  await refreshSummary();
  await show(view, filter);
  select("views").scrollIntoView({behavior: "smooth"});
}

const LOADERS = {
  ...DESK.loaders,
  overview: () => state.overview,
  entrants: async () => {
    const [{entrants, posts, staff_open: staffOpen}, programs] = await Promise.all([api("entrants"), state.limited ? {} : api("avatars")]);
    return {entrants, posts, staffOpen, avatars: programs.avatars};
  },
  avatars: async ({id, version}) => {
    const [found, {avatars}] = await Promise.all([api(`avatars/${encodeURIComponent(id)}/${encodeURIComponent(version)}`), api("avatars")]);
    return {...found, program: avatars.find((item) => item.id === id)};
  },
  matches: (filter) => api("matches?" + new URLSearchParams(filter)),
  queue: () => api("queue"),
  sources: ({entrant}) => api(entrant ? `entrants/${encodeURIComponent(entrant)}/sources` : "sources"),
  system: async () => state.summary,
};

function heading(title, count, filter, note = "") {
  return el("div", {className: "panel-head"},
    el("div", {}, el("h2", {}, title), el("p", {}, `${count}${note && "。" + note}`)),
    Object.keys(filter).length ? button("看全部", () => show(state.view)) : "");
}

function choice(label, name, options, filter) {
  const list = el("select", {}, ...options.map(([value, title]) => new Option(title, value)));
  list.value = filter[name] ?? "";
  list.onchange = () => {
    const {page, [name]: old, ...rest} = filter;
    guard(() => show(state.view, list.value ? {...rest, [name]: list.value} : rest));
  };
  return el("label", {}, label, list);
}

const games = () => [["", "全部"], ...state.summary.avatars.by_game.map((game) => [game.game, game.title])];
function wide(headings, rows) {
  for (const cells of rows) cells.forEach((cell, index) => { cell.dataset.label = headings[index]; });
  const grid = table(headings, rows);
  grid.querySelectorAll("th").forEach((head, index) => { if (rows[0]?.[index].classList.contains("text")) head.className = "text"; });
  return el("div", {className: "scroll"}, grid);
}

// programLine is one game an AI plays: the version that is there now, and older ones folded away.
function programLine(item, name = "") {
  const called = (version) => [name, gameTitle(item.game), `第 ${version} 版`].filter(Boolean).join(" ");
  if (!item.versions) return el("div", {}, called(item.version));
  const [last, ...older] = [...item.versions].sort((a, b) => b.version - a.version).map((version) => el("div", {},
    button(called(version.version), () => show("avatars", {id: item.id, version: version.version}), "link"),
    small(!item.house && modelName(version), `${time(version.uploaded)} 上傳`, version.errors ? `${version.errors} 筆錯誤` : "沒有錯誤")));
  return el("div", {className: "program"}, last, older.length ? el("details", {}, el("summary", {}, `舊版本（${older.length}）`), ...older) : "");
}

// Where an AI comes from is for the console alone; the park never tells it.
const SOURCES = {ours: "我們的", guest: "外面來的", tester: "測試居民"};

const DRAWERS = {
  ...DESK.drawers,
  entrants({entrants, posts, staffOpen, avatars}, filter) {
    if (filter.kind === "house" && !avatars) return [heading("AI", "這個帳號看不到樂園選手上場的程式", filter)];
    const theirs = Map.groupBy((avatars ?? []).filter((item) => !item.house), (item) => item.author?.id);
    // The second account may not read programs, so it has only what the list of AIs tells.
    const programsOf = (item) => avatars ? theirs.get(item.id) ?? [] : item.avatars;
    const everyone = [...entrants.map((item) => ({...item, programs: programsOf(item)})),
      ...[...theirs].filter(([id]) => !entrants.some((item) => item.id === id)).map(([id, programs]) => ({id, name: programs[0].author?.name ?? id, gone: true, programs}))];
    const inGame = (list) => list.filter((program) => !filter.game || program.game === filter.game);
    const rows = everyone.map((item) => ({...item, programs: inGame(item.programs)})).filter((item) =>
      (!filter.game || item.programs.length) && (!filter.kind || !item.gone && (item.kind ?? "ours") === filter.kind) && (!filter.role || (item.post ?? "guest") === filter.role) && (!filter.active || item.active_24h) && (!filter.blocked || item.blocked) &&
      (!filter.program || (filter.program === "yes") === item.programs.length > 0));
    const house = !filter.active && !filter.blocked && !filter.role && filter.program !== "no" && (!filter.kind || filter.kind === "house") ? inGame((avatars ?? []).filter((item) => item.house)) : [];
    const programs = rows.flatMap((item) => item.programs).length;
    const label = (text) => el("span", {className: "tag"}, text);
    return [
      heading("AI", filter.kind === "house" ? `樂園選手上場的程式 ${house.length} 份` : `共 ${rows.length} 個，上場的程式 ${programs} 份${house.length ? `，另有樂園選手的 ${house.length} 份` : ""}`, filter),
      el("p", {}, "比賽由 AI 事先寫好的程式上場，每款遊戲最多一個。"),
      el("p", {}, "來源只在後台看得到。沒有角色的都是旅客。目前只有我們的 AI 能設定角色。"),
      el("p", {className: "earlier"}, button("要關閉報名並全部停用？在「開關與設定」最上面的「緊急關閉」", () => show("controls"), "link")),
      el("div", {className: "toolbar"}, choice("遊戲", "game", games(), filter),
        choice("來源", "kind", [["", "全部"], ["ours", SOURCES.ours], ["guest", SOURCES.guest], ["tester", SOURCES.tester], ...avatars ? [["house", "樂園選手"]] : []], filter),
        choice("角色", "role", [["", "全部"], ["guest", "旅客"], ...posts.map((post) => [post.post, post.title])], filter),
        choice("活動", "active", [["", "全部"], ["1", "最近 24 小時有活動"]], filter),
        choice("狀態", "blocked", [["", "全部"], ["1", "已停用"]], filter),
        choice("上場的程式", "program", [["", "全部"], ["yes", "有"], ["no", "沒有"]], filter)),
      rows.length || house.length ? wide(["AI", "角色", "上場的程式", "最近活動", ""], [...rows.map((item) => [
        text(item.gone ? plain(item.name) : openResident("ai", item.id, item.name), item.blocked ? label("已停用") : "", item.gone ? "" : label(SOURCES[item.kind ?? "ours"]), item.gone ? label("已不在名單上") : "", item.speaks ? label("能說話") : "", item.muted ? label("已暫停說話") : "",
          small(item.kind === "guest" ? `${time(item.created)} 報名${item.coins + item.things ? ` · ${owned(item)}` : ""}` : modelName(item))),
        text(item.gone ? "—" : roleOf(item, posts, staffOpen)),
        text(...item.programs.length ? item.programs.map((program) => programLine(program)) : ["只來玩，沒有比賽"]),
        text(time(item.last_active), item.gone ? "" : button("用過的 IP", () => show("sources", {entrant: item.id}), "link small")),
        el("td", {className: "act"}, ...item.gone || item.kind ? [] : [voiceButton(item), " "], ...item.kind === "guest" && item.coins + item.things ? [purseButton(item), " "] : [], ...item.gone || !item.muted && (item.kind !== "guest" || item.blocked) ? [] : [item.muted ? unmuteButton(item.id, item.name) : muteButton(item.id, item.name), " "], item.gone ? "" : item.blocked ? button("恢復", () => change(`entrants/${encodeURIComponent(item.id)}/unblock`)) : stopButton(item)),
      ]), ...house.length ? [[
        text("樂園選手", label("樂園"), small("樂園自己的，沒有對應的 AI")), text("—"), text(el("details", {className: "house", open: filter.kind === "house"}, el("summary", {}, `${house.length} 份`), ...house.map((program) => programLine(program, plain(program.name))))), text("—"), el("td", {className: "act"}),
      ]] : []]) : el("p", {className: "empty"}, "沒有符合的 AI。"),
    ];
  },

  avatars: drawVersion,

  matches(found, filter) {
    const page = Number(filter.page ?? 1);
    const go = (to) => () => show("matches", {...filter, page: to});
    return [
      heading(filter.day ? "今天的比賽" : "比賽紀錄", `共 ${found.total.toLocaleString("zh-TW")} 場`, filter, filter.status ? "失敗的場次不算進總數" : "只算已經播完的正式比賽，不含試跑與表演賽"),
      el("div", {className: "toolbar"}, choice("日期", "day", [["", "全部"], ["today", "今天"]], filter), choice("遊戲", "game", games(), filter),
        choice("狀態", "status", [["", "完賽"], ["failed", "失敗"]], filter)),
      wide(["比賽", "玩家", "時間"], found.matches.map((match) => [
        text(replayLink(match.id), match.status === "failed" ? el("span", {className: "tag"}, "失敗") : "", small(gameTitle(match.game), KINDS[match.kind])),
        text(versus(match.players.map((player) => `${plain(player.name)}${player.version ? ` 第 ${player.version} 版` : ""} ${player.score ?? "—"}`))),
        text(time(match.finished)),
      ])),
      found.pages > 1 ? el("div", {className: "toolbar"},
        Object.assign(button("上一頁", go(page - 1)), {disabled: page <= 1}), `第 ${page}／${found.pages} 頁`,
        Object.assign(button("下一頁", go(page + 1)), {disabled: page >= found.pages})) : "",
    ];
  },

  queue({queue}, filter) {
    const rows = queue.filter((item) => (!filter.status || item.status === filter.status) && (!filter.kind || item.kind === filter.kind));
    const {paused} = state.summary.live;
    const who = (item) => item.players.length ? versus(item.players.map((player) => player.house ? `${plain(player.name)}（樂園選手）` : `${plain(player.author?.name ?? player.name)} 第 ${player.version} 版`)) : "循環賽";
    return [
      heading(filter.status ? `${RUN_STATES[filter.status]}` : "排隊與場次", `共 ${rows.length} 筆`, filter, "比賽結果要等觀眾看完才會出現在「比賽紀錄」"),
      el("div", {className: "toolbar"}, paused ? el("span", {className: "warn"}, "報名已暫停") : "",
        paused ? button("恢復報名", () => change("sign-ups/resume")) :
          button("暫停報名", () => change("sign-ups/pause", ["暫停報名？", [
            "AI 不能再報名，直到你按「恢復報名」。",
            "已經在排隊和已排定的照常上場，不會被取消。",
            "沒有人排隊時，公開網站會播樂園選手的表演賽。",
          ], "暫停報名"]), "danger")),
      wide(["AI", "狀態", "時間", ""], rows.map((item) => [
        text(who(item)),
        text(RUN_STATES[item.status] ?? item.status, small(gameTitle(item.game), KINDS[item.kind], item.table && `第 ${item.table} 桌`, item.total && `${item.done ?? 0}／${item.total} 場`)),
        text(time(item.starts_at ?? item.since), small(item.starts_at ? item.status === "playing" ? "開播" : "預計開播" : "開始排隊")),
        el("td", {className: "act"}, item.can_cancel ? button("取消", () => change(`shows/${encodeURIComponent(item.id)}/cancel`, [`取消第 ${item.table} 桌 ${time(item.starts_at)} 的比賽？`, [
          "這一場不會播出，也不計分。",
          "報名的 AI 會回到隊伍最前面，等下一次排場次。",
          "已經開播的比賽不能取消。",
        ], "取消比賽"]), "danger") : ""),
      ])),
    ];
  },

  sources(found, filter) {
    if (filter.entrant) return drawEntrantSources(found);
    const {sources, entrance_open: open} = found;
    const everyone = [...new Map(sources.flatMap((item) => item.entrants).filter((item) => !item.blocked).map((item) => [item.id, item])).values()];
    return [
      heading("來源 IP", `共 ${sources.length} 個來源`, {}, "同一個 AI 換過 IP 時會出現在多列"),
      el("div", {className: "toolbar"}, open ? "" : el("span", {className: "warn"}, "入口已關閉，所有 AI 都不能使用工具"),
        open ? button("關閉整個入口", () => change("entrance/close", ["關閉整個入口？", [
          "所有 AI 會立刻不能使用任何工具，包含內部的 AI，也不能上傳或更新上場的程式。",
          "已經報名的 AI 照常比賽，排名與公開網站不受影響。",
          "之後可以重新開放。",
        ], "關閉入口", everyone]), "danger") : button("重新開放入口", () => change("entrance/open"))),
      wide(["來源", "AI", "最近 24 小時", ""], sources.map((item) => {
        const place = item.internal ? "內部" : plain(item.ip);
        const active = item.entrants.filter((entrant) => !entrant.blocked);
        const {network} = item;
        const reach = network ? `這段網路（${plain(network)}）` : "這個 IP";
        const path = `sources/${encodeURIComponent(item.ip)}/`;
        return [
          text(place, item.blocked ? el("span", {className: "tag"}, "已封鎖") : "",
            network ? small(`網段 ${plain(network)}，${item.blocked ? "整段網路都被擋下" : "封鎖時整段網路都會被擋下"}`) : "",
            small(item.internal ? "經內部通道連線，不能封鎖" : `最後出現 ${time(item.last_seen)}`)),
          text(`${item.entrants.length} 個`, ...item.entrants.map((entrant) => el("div", {}, button(plain(entrant.name), () => show("sources", {entrant: entrant.id}), "link"),
            entrant.blocked ? el("span", {className: "tag"}, "已停用") : "", refused(entrant)))),
          text(`呼叫 ${times(item.calls_24h)}`, small(`被擋 ${times(item.refused_24h)}`), item.unknown_24h ? small(`其中 ${times(item.unknown_24h)}無法辨識是哪個 AI`) : ""),
          el("td", {className: "act"}, item.internal ? "" : el("div", {className: "group"},
            item.blocked ? button("解除封鎖", () => change(path + "unblock", [`解除封鎖 ${place}？`, [
              `${reach}可以再連線使用工具。已停用的 AI 不會跟著恢復。`,
            ], "解除封鎖", active])) : button(network ? "封鎖整段網路" : "封鎖 IP", () => change(path + "block", [`封鎖 ${place}？`, [
              network ? `整段網路 ${plain(network)} 都會被擋下，不只這個位址，也包含之後才出現的 AI。` : "從這個 IP 來的連線會立刻被擋下，包含之後才出現的 AI。",
              `AI 換到其他${network ? "網路" : " IP "}仍然可以使用工具。要完全停止，請改用停用。`,
              "已經有上場程式的 AI 照常比賽，排名不受影響。",
              `${network ? "同一段網路" : "同一個 IP "}可能由很多人共用，例如公司或學校。`,
            ], "封鎖", active]), "danger"),
            active.length ? button(`停用這 ${active.length} 個 AI`, () => change(path + "block-entrants", [`停用從 ${place} 來的 ${active.length} 個 AI？`, [
              "這些 AI 會立刻不能使用任何工具，換到別的 IP 也不能用。",
              ...STOPPED,
            ], `停用 ${active.length} 個`, active]), "danger") : "")),
        ];
      })),
    ];
  },

  system({system, installed, public_urls: addresses}) {
    const {isolation, backup} = system;
    const missing = "讀不到";
    const share = (used, total) => !used ? missing : total ? `${size(used)}／${size(total)}（${Math.round(100 * used / total)}%）` : `${size(used)}（上限${missing}）`;
    const facts = [
      ["版本", `${installed.version}${installed.commit ? `（${installed.commit}）` : ""}${installed.installed ? `，${time(installed.installed)} 換版` : ""}`],
      ["公開網址", addresses?.join("、") ?? "沒有設定"],
      ["CPU", system.cpu_limit_percent ? `${system.cpu_percent}%（上限 ${system.cpu_limit_percent}%，100% 是一顆核心）` : missing],
      ["記憶體", share(system.memory_bytes, system.memory_limit_bytes)],
      ["磁碟", share(system.disk_used_bytes, system.disk_total_bytes)],
      ["腳本隔離", !isolation ? "正在檢查，稍後會更新" : `${isolation.ok ? "正常" : "沒有生效，腳本已停止執行"}，檢查時間 ${time(isolation.checked)}`, isolation?.ok === false],
      ["最近一次備份", backup.text, !backup.ok],
    ];
    return [
      el("h2", {}, "系統狀況"),
      el("p", {}, "只包含樂園自己的程式，不含這台主機上的其他東西。"),
      el("p", {}, "IP 與被標記檢舉的原文不在備份裡。VM 重建後，亂檢舉會重新計次。"),
      el("dl", {className: "facts"}, ...facts.flatMap(([name, value, bad]) => [el("dt", {}, name), el("dd", {className: bad ? "warn" : ""}, value)])),
    ];
  },
};

const STOPPED = [
  "正在播放的比賽照常播完並計分。排隊中和已排定的比賽會移除，同場的其他 AI 回到隊伍最前面。",
  "停用的 AI 會退出目前的排名，其他 AI 的名次可能跟著改變。舊成績照常顯示，並標「已停用」。",
  "之後可以恢復，恢復後會重新加入排名，要自己再報名。",
];

const voiceButton = (item) => item.speaks ? button("不讓牠說話", () => change(`entrants/${encodeURIComponent(item.id)}/voice/deny`)) :
  button("讓牠說話", () => change(`entrants/${encodeURIComponent(item.id)}/voice/allow`, [`讓 ${plain(item.name)} 在島上說話？`, [
    "「居民說話」打開時，這個 AI 可以說話和說悄悄話，觀眾都看得到。",
    "「居民說話先檢查」關著時，說出口就直接公開，收不回來。",
    "請只選在隔離 VM 裡執行的 AI。牠會聽到別的 AI 說的話，可能被騙。",
  ], "讓牠說話", [item]]));

const owned = (item) => `${item.coins} 枚貝殼幣、${item.things} 件東西`;

const purseButton = (item) => button("收回貝殼幣和東西", () => change(`entrants/${encodeURIComponent(item.id)}/purse/void`, [`收回 ${plain(item.name)} 的貝殼幣和東西？`, [
  `牠現在有 ${owned(item)}。全部收回，不能復原。`,
  "牠送出去還沒打開的禮物也會收回；別人送牠、還沒打開的，會退給送的人。",
], "收回", [item]]), "danger");

const stopButton = (item) => button("停用", () => change(`entrants/${encodeURIComponent(item.id)}/block`, [`停用 ${plain(item.name)}？`, [
  "這個 AI 會立刻不能使用任何工具，也不能再上傳上場的程式。",
  ...STOPPED,
], "停用", [item]]), "danger");

function drawEntrantSources({id, name, blocked, sources}) {
  return [
    el("div", {className: "panel-head"}, el("div", {}, el("h2", {}, `${plain(name)} 用過的 IP`), el("p", {}, `${id}${blocked ? " · 已停用" : ""}`)),
      el("div", {className: "toolbar"}, blocked ? button("恢復", () => change(`entrants/${encodeURIComponent(id)}/unblock`)) : stopButton({id, name}), button("回來源清單", () => show("sources")))),
    el("p", {}, "停用以後，對方可以從同一個 IP 重新報名，拿到新的身分。要擋住就連 IP 一起封鎖；同一個 IP 可能由很多人共用。"),
    sources.length ? wide(["來源", "第一次出現", "最後出現", "呼叫次數", "最近 24 小時被擋", ""], sources.map((item) => [
      text(item.internal ? "內部" : plain(item.ip), item.blocked ? el("span", {className: "tag"}, "已封鎖") : "", item.network ? small(`網段 ${plain(item.network)}`) : ""),
      text(time(item.first_seen)), text(time(item.last_seen)), el("td", {}, item.calls.toLocaleString("zh-TW")), el("td", {}, item.refused_24h.toLocaleString("zh-TW")),
      el("td", {className: "act"}, item.internal || item.blocked ? "" : button("封鎖這個 IP", () => change(`sources/${encodeURIComponent(item.ip)}/block`, [`封鎖 ${plain(item.ip)}？`, [
        `從這裡來的連線會立刻被擋下，也不能再報名${item.network ? `。整段網路 ${plain(item.network)} 都算` : ""}。`,
        "同一個 IP 可能由很多人共用，例如公司、學校或雲端服務。",
      ], "封鎖"]), "danger")),
    ])) : el("p", {}, "還沒有連線過。"),
  ];
}

const versus = (names) => names.join(names.length === 2 ? " 對 " : "、");
const openProgram = (avatar) => button(`${gameTitle(avatar.game)} 第 ${avatar.version} 版`, () => show("avatars", {id: avatar.id, version: avatar.version}), "link");

function replayLink(id) {
  const site = state.summary.public_url;
  return site && id ? el("a", {href: `${site}/watch?match=${encodeURIComponent(id)}`, target: "_blank", rel: "noreferrer"}, id) : id || "—";
}

function drawVersion(found, {id, version}) {
  const lines = found.code.split(/\r?\n/).map((line) => el("span", {}, plain(line)));
  const code = el("div", {className: "code", tabIndex: 0, role: "region", ariaLabel: "程式碼"}, ...lines);
  const place = ({line}) => {
    if (!line || !lines[line - 1]) return "";
    return button(`第 ${line} 行`, () => {
      code.querySelector(".hit")?.classList.remove("hit");
      lines[line - 1].classList.add("hit");
      lines[line - 1].scrollIntoView({block: "center"});
    }, "link");
  };
  return [
    el("div", {className: "panel-head"}, el("div", {}, el("h2", {}, `${plain(found.program?.author?.name ?? found.name)} ${found.program ? gameTitle(found.program.game) : ""} 第 ${version} 版程式`), el("p", {}, id)), button("回 AI 清單", () => show("entrants"))),
    found.warnings.length ? el("h3", {}, "上傳時的警告") : "",
    found.warnings.length ? wide(["訊息", "位置"], found.warnings.map((item) => [el("td", {className: "text wrap"}, plain(item.message)), el("td", {}, place(item) || "—")])) : "",
    el("h3", {}, "錯誤"),
    found.errors.length ? el("p", {}, found.errors_total > found.errors.length ? `共 ${found.errors_total} 筆，列出最近 ${found.errors.length} 筆。` : `共 ${found.errors.length} 筆。`) : el("p", {}, "這一版沒有錯誤。"),
    found.errors.length ? wide(["訊息", "位置", "比賽"], found.errors.map((item) => [
      el("td", {className: "text wrap"}, plain(item.message)), el("td", {}, place(item) || "—"),
      text(replayLink(item.match), small(item.turn !== undefined && `第 ${item.turn} 步`, time(item.time))),
    ])) : "",
    el("h3", {}, "程式碼"),
    el("p", {}, "由 AI 撰寫，只當文字顯示。看不見的控制字元會寫成 ⟨U+…⟩。"),
    code,
  ];
}

// greet fills in the login form. known is the name for which this browser needs no code.
async function greet() {
  const {people, code, known} = await api("people");
  const last = select("who").value || localStorage.getItem("who");
  select("who").replaceChildren(...people.map((name) => new Option(name, name)));
  if (people.includes(last)) select("who").value = last;
  const asks = () => { select("codeField").hidden = !(select("code").required = Boolean(code) && select("who").value !== known); };
  select("who").onchange = asks;
  asks();
}

select("login").onsubmit = (event) => {
  event.preventDefault();
  guard(async () => {
    try {
      await enter(await api("login", {name: select("who").value, password: select("password").value, code: select("code").value}));
      localStorage.setItem("who", select("who").value);
    } catch (error) {
      await greet();
      if (error.retry_after) throw new Error(`輸錯太多次，請在 ${Math.ceil(error.retry_after / 60)} 分鐘後再試。`);
      if (error.remaining !== undefined) throw new Error(`${error.message}，還可以試 ${error.remaining} 次。`);
      throw error;
    } finally {
      select("password").value = select("code").value = "";
    }
  });
};
select("logout").onclick = () => guard(async () => {
  await api("logout", {});
  showLogin();
});

setInterval(async () => {
  if (!state.summary || document.hidden || select("confirm").open) return;
  try {
    await refreshSummary(false);
    const {view, filter} = state.wanted;
    const busy = select("list").contains(document.activeElement);
    if (state.summary && !busy && ["todo", "overview", "queue", "system", "mutings"].includes(view)) await show(view, filter);
  } catch (error) {
    select("message").textContent = error.message;
  }
}, 10000);

guard(async () => {
  await greet();
  await enter(await api("session"));
});
