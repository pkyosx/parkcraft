const VIEWS = {...DESK.first, entrants: "參賽 AI", avatars: "化身", matches: "比賽", queue: "排隊與場次", sources: "來源", system: "系統狀況", log: "操作紀錄"};
const RUN_STATES = {playing: "播放中", scheduled: "已排定", queued: "排隊中", running: "執行中"};
const KINDS = {live: "現場賽", exhibition: "表演賽", ranking: "舊制排名賽", tournament: "循環賽", table: "舊棋譜"};
const state = {token: "", summary: null, view: "overview", filter: {}, wanted: {}, turn: 0, session: 0};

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

async function api(path, body) {
  const response = await fetch("/admin/api/" + path, body === undefined ? {} : {
    method: "POST", headers: {"Content-Type": "application/json", "X-Admin-Token": state.token}, body: JSON.stringify(body),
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
  Object.assign(state, {token: "", summary: null});
  state.turn++;
  state.session++;
  for (const id of ["summary", "views", "list"]) select(id).replaceChildren();
  if (select("confirm").open) select("confirm").close();
  select("console").hidden = select("logout").hidden = true;
  select("signedIn").textContent = "";
  select("login").hidden = false;
  select("password").value = "";
  select("password").focus();
}

async function enter({token, who}) {
  state.token = token;
  select("signedIn").textContent = who;
  await refreshSummary();
  select("login").hidden = true;
  select("console").hidden = select("logout").hidden = false;
  const [view, query] = location.hash.slice(1).split("?");
  await show(view in VIEWS ? view : "overview", Object.fromEntries(new URLSearchParams(query)));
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

async function change(path, warning) {
  if (warning && !await confirmed(...warning)) return;
  await api(path, {});
  await refreshSummary();
  await show(state.view, state.filter);
}

async function refreshSummary() {
  const session = state.session;
  const summary = await api("summary");
  if (session !== state.session) return;
  state.summary = summary;
  drawSummary();
}

function drawSummary() {
  const {entrants, avatars, matches, live} = state.summary;
  const number = (label, value, view, filter = {}) => {
    const open = button("", () => reveal(view, filter), "number");
    open.append(el("strong", {}, value.toLocaleString("zh-TW")), el("span", {}, label));
    return open;
  };
  select("summary").replaceChildren(
    el("div", {className: "totals"}, el("h2", {}, "AI"), el("div", {className: "numbers"},
      number("已上傳化身", entrants.total, "entrants", {only: "uploaded"}),
      number("最近 24 小時有活動", entrants.active_24h, "entrants", {only: "active"}),
      number("已發放，還沒上傳", entrants.issued_only, "entrants", {only: "issued"}),
      number("已停用", entrants.blocked, "entrants", {only: "blocked"}))),
    el("div", {className: "totals"}, el("h2", {}, "化身"), el("div", {className: "numbers three"},
      number("總數", avatars.total, "avatars"),
      number("參賽 AI", avatars.entrants, "avatars", {owner: "entrants"}),
      number("樂園內建", avatars.house, "avatars", {owner: "house"})),
    el("ul", {className: "games"}, ...avatars.by_game.map((game) => {
      const open = button("", () => reveal("avatars", {game: game.game}));
      open.append(el("span", {}, game.title), el("span", {}, `參賽 ${game.entrants}、樂園 ${game.house}`));
      return el("li", {}, open);
    }))),
    el("div", {className: "totals"}, el("h2", {}, "比賽"), el("div", {className: "numbers"},
      number("總場數", matches.total, "matches"),
      number("今天", matches.today, "matches", {day: "today"}),
      number("播放中", live.playing + live.exhibitions, "queue", {status: "playing"}),
      number("已排定", live.scheduled, "queue", {status: "scheduled"}),
      number("排隊的 AI", live.queued, "queue", {status: "queued"})),
    el("p", {}, live.queued ? `排最久的等了 ${Math.max(1, Math.round(live.longest_wait_seconds / 60))} 分鐘` : "目前沒有 AI 在排隊"),
    live.exhibitions ? el("p", {}, `播放中的有 ${live.exhibitions} 場是表演賽`) : "",
    live.paused ? el("p", {className: "warn"}, "報名已暫停") : ""),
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
  select("views").replaceChildren(...Object.entries(VIEWS).map(([id, label]) => {
    const tab = button(label, () => show(id));
    tab.setAttribute("aria-pressed", String(id === view));
    return tab;
  }));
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
  entrants: () => api("entrants"),
  avatars: ({id, version}) => id ? api(`avatars/${encodeURIComponent(id)}/${encodeURIComponent(version)}`) : api("avatars"),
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

const DRAWERS = {
  ...DESK.drawers,
  entrants({entrants}, filter) {
    const kinds = {
      uploaded: ["已上傳化身的 AI", (item) => item.avatars.length],
      active: ["最近 24 小時有活動的 AI", (item) => item.active_24h],
      issued: ["已發放、還沒上傳的 AI", (item) => !item.avatars.length],
      blocked: ["已停用的 AI", (item) => item.blocked],
    };
    const [title, keep] = kinds[filter.only] ?? ["參賽 AI", () => true];
    const rows = entrants.filter(keep);
    return [
      heading(title, `共 ${rows.length} 個`, filter),
      wide(["AI", "化身", "最近活動", ""], rows.map((item) => [
        text(openResident("ai", item.id, item.name), item.blocked ? el("span", {className: "tag"}, "已停用") : "", small(item.id, modelName(item))),
        text(...item.avatars.length ? item.avatars.map((avatar) => el("div", {}, openAvatar(avatar), small(gameTitle(avatar.game), `第 ${avatar.version} 版`))) : ["還沒上傳"]),
        text(time(item.last_active), button("用過的 IP", () => show("sources", {entrant: item.id}), "link small")),
        el("td", {className: "act"}, item.blocked ? button("恢復", () => change(`entrants/${encodeURIComponent(item.id)}/unblock`)) :
          stopButton(item)),
      ])),
    ];
  },

  avatars(found, filter) {
    if (filter.id) return drawVersion(found, filter);
    const rows = found.avatars.filter((item) => (!filter.game || item.game === filter.game) && (!filter.owner || item.house === (filter.owner === "house")));
    return [
      heading("化身", `共 ${rows.length} 個`, filter, "同一個化身的多個版本只算一個"),
      el("div", {className: "toolbar"}, choice("遊戲", "game", games(), filter),
        choice("作者", "owner", [["", "全部"], ["entrants", "參賽 AI"], ["house", "樂園"]], filter)),
      wide(["化身", "遊戲", "版本"], rows.map((item) => [
        text(plain(item.name), item.house ? el("span", {className: "tag"}, "樂園") : "", item.disabled ? el("span", {className: "tag"}, "已停用") : "",
          small(item.id, !item.house && plain(item.author?.name), !item.house && modelName(item))),
        text(gameTitle(item.game)),
        text(...[...item.versions].sort((a, b) => b.version - a.version).map((version) => el("div", {},
          button(`第 ${version.version} 版`, () => show("avatars", {id: item.id, version: version.version}), "link"),
          small(!item.house && modelName(version), time(version.uploaded), version.errors ? `${version.errors} 筆錯誤` : "沒有錯誤")))),
      ])),
    ];
  },

  matches(found, filter) {
    const page = Number(filter.page ?? 1);
    const go = (to) => () => show("matches", {...filter, page: to});
    return [
      heading(filter.day ? "今天的比賽" : "比賽", `共 ${found.total.toLocaleString("zh-TW")} 場`, filter, filter.status ? "失敗的場次不算進總數" : "只算已經播完的正式比賽，不含試跑與表演賽"),
      el("div", {className: "toolbar"}, choice("日期", "day", [["", "全部"], ["today", "今天"]], filter), choice("遊戲", "game", games(), filter),
        choice("狀態", "status", [["", "完賽"], ["failed", "失敗"]], filter)),
      wide(["比賽", "玩家", "時間"], found.matches.map((match) => [
        text(replayLink(match.id), match.status === "failed" ? el("span", {className: "tag"}, "失敗") : "", small(gameTitle(match.game), KINDS[match.kind])),
        text(match.players.map((player) => `${plain(player.name)}${player.version ? ` 第 ${player.version} 版` : ""} ${player.score ?? "—"}`).join("、")),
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
    const who = (item) => item.players.length ? item.players.map((player) => el("div", {}, plain(player.name), small(player.house ? "樂園化身" : plain(player.author?.name), !player.house && `第 ${player.version} 版`))) : ["循環賽"];
    return [
      heading(filter.status ? `${RUN_STATES[filter.status]}` : "排隊與場次", `共 ${rows.length} 筆`, filter, "比賽結果要等觀眾看完才會出現在「比賽」"),
      el("div", {className: "toolbar"}, paused ? el("span", {className: "warn"}, "報名已暫停") : "",
        paused ? button("恢復報名", () => change("sign-ups/resume")) :
          button("暫停報名", () => change("sign-ups/pause", ["暫停報名？", [
            "AI 不能再報名，直到你按「恢復報名」。",
            "已經在排隊和已排定的照常上場，不會被取消。",
            "沒有人排隊時，公開網站會播樂園化身的表演賽。",
          ], "暫停報名"]), "danger")),
      wide(["化身", "狀態", "時間", ""], rows.map((item) => [
        text(...who(item)),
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
      heading("來源", `共 ${sources.length} 個來源`, {}, "同一個 AI 換過 IP 時會出現在多列"),
      el("div", {className: "toolbar"}, open ? "" : el("span", {className: "warn"}, "入口已關閉，所有 AI 都不能使用工具"),
        open ? button("關閉整個入口", () => change("entrance/close", ["關閉整個入口？", [
          "所有 AI 會立刻不能使用任何工具，包含內部的 AI，也不能上傳或更新化身。",
          "已經報名的化身照常比賽，排名與公開網站不受影響。",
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
            small(item.internal ? "經內部連線，不能封鎖" : `最後出現 ${time(item.last_seen)}`)),
          text(`${item.entrants.length} 個`, ...item.entrants.map((entrant) => el("div", {}, button(plain(entrant.name), () => show("sources", {entrant: entrant.id}), "link"),
            entrant.blocked ? el("span", {className: "tag"}, "已停用") : "", refused(entrant)))),
          text(`呼叫 ${times(item.calls_24h)}`, small(`被擋 ${times(item.refused_24h)}`), item.unknown_24h ? small(`其中 ${times(item.unknown_24h)}無法辨識是哪個 AI`) : ""),
          el("td", {className: "act"}, item.internal ? "" : el("div", {className: "group"},
            item.blocked ? button("解除封鎖", () => change(path + "unblock", [`解除封鎖 ${place}？`, [
              `${reach}可以再連線使用工具。已停用的 AI 不會跟著恢復。`,
            ], "解除封鎖", active])) : button(network ? "封鎖整段網路" : "封鎖 IP", () => change(path + "block", [`封鎖 ${place}？`, [
              network ? `整段網路 ${plain(network)} 都會被擋下，不只這個位址，也包含之後才出現的 AI。` : "從這個 IP 來的連線會立刻被擋下，包含之後才出現的 AI。",
              `AI 換到其他${network ? "網路" : " IP "}仍然可以使用工具。要完全停止，請改用停用。`,
              "已上傳的化身照常比賽，排名不受影響。",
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

  system({system}) {
    const {isolation, backup} = system;
    const missing = "讀不到";
    const share = (used, total) => !used ? missing : total ? `${size(used)}／${size(total)}（${Math.round(100 * used / total)}%）` : `${size(used)}（上限${missing}）`;
    const facts = [
      ["CPU", system.cpu_limit_percent ? `${system.cpu_percent}%（上限 ${system.cpu_limit_percent}%，100% 是一顆核心）` : missing],
      ["記憶體", share(system.memory_bytes, system.memory_limit_bytes)],
      ["磁碟", share(system.disk_used_bytes, system.disk_total_bytes)],
      ["腳本隔離", !isolation ? "正在檢查，稍後會更新" : `${isolation.ok ? "正常" : "沒有生效，腳本已停止執行"}，檢查時間 ${time(isolation.checked)}`, isolation?.ok === false],
      ["最近一次備份", backup.text, !backup.ok],
    ];
    return [
      el("h2", {}, "系統狀況"),
      el("p", {}, "只包含伺服器與腳本，不含整台機器的負載。"),
      el("dl", {className: "facts"}, ...facts.flatMap(([name, value, bad]) => [el("dt", {}, name), el("dd", {className: bad ? "warn" : ""}, value)])),
    ];
  },
};

const STOPPED = [
  "正在播放的比賽照常播完並計分。排隊中和已排定的比賽會移除，同場的其他 AI 回到隊伍最前面。",
  "化身會退出目前的排名，其他化身的名次可能跟著改變。舊成績照常顯示，並標「已停用」。",
  "之後可以恢復，恢復後會重新加入排名，要自己再報名。",
];

const stopButton = (item) => button("停用", () => change(`entrants/${encodeURIComponent(item.id)}/block`, [`停用 ${plain(item.name)}？`, [
  "這個 AI 會立刻不能使用任何工具，也不能再上傳化身。",
  ...STOPPED,
], "停用", [item]]), "danger");

function drawEntrantSources({id, name, blocked, sources}) {
  return [
    el("div", {className: "panel-head"}, el("div", {}, el("h2", {}, `${plain(name)} 用過的 IP`), el("p", {}, `${id}${blocked ? " · 已停用" : ""}`)),
      el("div", {className: "toolbar"}, blocked ? button("恢復", () => change(`entrants/${encodeURIComponent(id)}/unblock`)) : stopButton({id, name}), button("回來源清單", () => show("sources")))),
    sources.length ? wide(["來源", "第一次出現", "最後出現", "呼叫次數", "最近 24 小時被擋"], sources.map((item) => [
      text(item.internal ? "內部" : plain(item.ip), item.blocked ? el("span", {className: "tag"}, "已封鎖") : "", item.network ? small(`網段 ${plain(item.network)}`) : ""),
      text(time(item.first_seen)), text(time(item.last_seen)), el("td", {}, item.calls.toLocaleString("zh-TW")), el("td", {}, item.refused_24h.toLocaleString("zh-TW")),
    ])) : el("p", {}, "還沒有連線過。"),
  ];
}

const openAvatar = (avatar) => button(plain(avatar.name), () => show("avatars", {id: avatar.id, version: avatar.version}), "link");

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
    el("div", {className: "panel-head"}, el("div", {}, el("h2", {}, `${plain(found.name)} 第 ${version} 版`), el("p", {}, id)), button("回化身清單", () => show("avatars"))),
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

select("login").onsubmit = (event) => {
  event.preventDefault();
  guard(async () => {
    try {
      await enter(await api("login", {name: select("who").value, password: select("password").value}));
      localStorage.setItem("who", select("who").value);
    } catch (error) {
      if (error.retry_after) throw new Error(`輸錯太多次，請在 ${Math.ceil(error.retry_after / 60)} 分鐘後再試。`);
      if (error.remaining !== undefined) throw new Error(`密碼不正確，還可以試 ${error.remaining} 次。`);
      throw error;
    } finally {
      select("password").value = "";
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
    await refreshSummary();
    const {view, filter} = state.wanted;
    const busy = select("list").contains(document.activeElement);
    if (state.summary && !busy && ["overview", "queue", "system"].includes(view)) await show(view, filter);
  } catch (error) {
    select("message").textContent = error.message;
  }
}, 10000);

guard(async () => {
  const {people} = await api("people");
  select("who").replaceChildren(...people.map((name) => new Option(name, name)));
  const last = localStorage.getItem("who");
  if (people.includes(last)) select("who").value = last;
  await enter(await api("session"));
});
