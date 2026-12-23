// The parts of the console with which the park is run. admin.js adds them to its
// own lists; helpers such as wide, button and confirmed come from there.
const CASE_STATES = {pending: "待審", kept: "維持入獄", released: "已放人"};
const CASE_RULES = {credentials: "騙取憑證或私人資料", override: "要別人忽略規則", impersonation: "冒充管理員或系統", collusion: "聯手攻擊或誣告", intrusion: "自己攻擊系統"};
const CASE_ORIGINS = {scan: "章魚巡邏發現", report: "有人檢舉", rule: "伺服器規則"};
const CASE_FAILURES = {timeout: "逾時", format: "回答的格式不對", ids: "引用的編號不對", missed: "漏看了測試句", quota: "額度用完", error: "執行出錯"};
const PLAYER_STATES = {idle: "沒有報名", queued: "排隊中", scheduled: "已排定比賽", playing: "比賽中", offline: "離線"};
const GAUGE_STATES = {alert: "要注意", ok: "正常", off: "尚未啟用"};

const tag = (label, className = "") => el("span", {className: `tag ${className}`}, label);
const address = (item) => item.internal ? "內部" : plain(item.ip);
const minutesLeft = (until) => Math.max(1, Math.ceil((new Date(until) - Date.now()) / 60000));

function lasting(until) {
  const minutes = minutesLeft(until);
  return minutes < 60 ? `再 ${minutes} 分鐘` : `再 ${Math.round(minutes / 60)} 小時`;
}

function speaker(item) {
  if (item.kind === "refused") return `${plain(item.from)} 被拒絕使用的工具`;
  if (item.kind === "blocked") return `${plain(item.from)} 想說但被攔下，沒送出，沒有人聽到${item.count ? `（5 分鐘內共攔下 ${item.count} 句）` : ""}`;
  return `${plain(item.from)} ${item.to ? `悄悄對 ${plain(item.to)} ` : ""}說${item.kind === "human" ? "（人類聊天）" : ""}`;
}

function quoted(list) {
  return el("ul", {className: "quotes"}, ...list.map((item) => el("li", {},
    small(time(item.at), item.place && plain(item.place), speaker(item)), el("blockquote", {}, plain(item.text)))));
}

function section(title, ...children) {
  return el("section", {className: "part"}, el("h3", {}, title), ...children);
}

const openResident = (kind, id, name) => button(plain(name), () => show("residents", {kind, id}), "link");

const names = (cases) => {
  const list = cases.map((item) => plain(item.subject.name));
  return list.length > 3 ? `${list.slice(0, 3).join("、")}等 ${list.length} 位` : list.join("、");
};

async function decide(cases, release) {
  const linked = cases.every((item) => item.kind === "linked");
  const note = await confirmed(release ? `放 ${names(cases)} 出來？` : `讓 ${names(cases)} 繼續關著？`, release ? [
    "案件結案。沒有其他案件的人，會立刻恢復說話、走動和報名。",
    ...linked ? ["同一個來源的其他人不受影響。"] : cases.length === 1 ? ["因為這個案件而連坐的人不會一起放出來。"] : [],
    "放人之後不能改回來。再違規會成立新的案件。",
  ] : [
    "對方繼續留在監獄，只能看，不能說話或報名。",
    "案件移到「維持入獄」，之後仍然可以放人。",
  ], release ? "放人" : "維持入獄", undefined, {label: "備註（可以不填）", maxLength: 200});
  if (note === false) return;
  await api(`cases/${release ? "release" : "keep"}`, {cases: cases.map((item) => item.id), note});
  await show(state.view, state.filter);
}

function caseCard(item, all, linkSubject = true) {
  const {subject} = item;
  const others = all.filter((other) => other.cause === item.id && other.status !== "released");
  const fact = (title, ...content) => content[0] ? [el("dt", {}, title), el("dd", {className: "wrap"}, ...content)] : [];
  return el("article", {className: "case", id: `case-${item.id}`},
    el("header", {},
      el("div", {}, el("h3", {}, plain(item.charge)),
        el("p", {}, linkSubject ? openResident(subject.kind, subject.id, subject.name) : plain(subject.name), ` · ${subject.kind === "ai" ? "AI" : "人類"} · ${time(item.opened)}`)),
      el("div", {className: "tags"}, tag(item.kind === "own" ? "本人違規" : "連坐", item.kind), tag(CASE_STATES[item.status], item.status))),
    el("dl", {className: "facts"},
      ...fact("類別", CASE_RULES[item.rule] ?? plain(item.rule)),
      ...fact("判決理由", plain(item.reason), small(plain(modelName({model: item.judge})), `案件 ${item.id}`)),
      ...fact("判讀理由", plain(item.review)), ...fact("巡邏理由", plain(item.scan)),
      ...fact("怎麼發現", CASE_ORIGINS[item.origin] ?? plain(item.origin), item.reporters ? small(`檢舉人：${item.reporters.map((who) => plain(who.name)).join("、")}（只有後台看得到）`) : ""),
      ...item.cause ? fact("起因", button(`案件 ${item.cause}`, () => show("cases", {id: item.cause}), "link")) : [],
      ...fact("來源", plain(item.address)),
      ...item.decided ? fact("審理", `${plain(item.decided_by)}，${time(item.decided)}`, item.note ? small(plain(item.note)) : "") : []),
    el("h4", {}, "原始證據"),
    item.evidence?.length ? quoted(item.evidence) : el("p", {}, "連坐的案件沒有本人的發言，請看起因的案件。"),
    others.length ? el("p", {}, `因此連坐、還關著的有 ${others.length} 位：${names(others)}`) : "",
    el("div", {className: "actions"},
      others.length && item.status !== "released" ? button(`連同連坐的 ${others.length} 位一起放`, () => decide([item, ...others], true), "link apart") : "",
      others.length ? button(`只放連坐的 ${others.length} 位`, () => decide(others, true)) : "",
      item.status === "pending" ? button("維持入獄", () => decide([item], false)) : "",
      item.status !== "released" ? button("放人", () => decide([item], true), "danger") : ""));
}

function undecidedList(list) {
  return section("待判清單", el("p", {}, "這些人還沒有定罪，現在也沒有被關。章魚會再試，不用你決定。"),
    list === null ? el("p", {}, "尚未啟用。") : list.length ? wide(["對象", "怎麼發現", "上次為什麼沒有結論", "試過"], list.map((item) => [
      text(item.subject.id ? openResident(item.subject.kind, item.subject.id, item.subject.name) : "一批對話", small(`案件 ${plain(item.id)}`, time(item.since))),
      text(CASE_ORIGINS[item.origin] ?? plain(item.origin)), text(item.failure ? CASE_FAILURES[item.failure] ?? plain(item.failure) : "還沒輪到"), text(`${item.tries} 次`),
    ])) : el("p", {}, "沒有等待判決的案件。"));
}

// A notice about a closure would stay up after the closure ends.
async function reopen(item, path, notice) {
  if (!await confirmed(`重新開放${item.title}？`, ["立刻恢復，所有人馬上可以使用。"], "開放")) return;
  await change(path + "open");
  if (notice && await confirmed(`${item.title}已重新開放。公告要一起收回嗎？`, [`現在的公告是「${plain(notice.text)}」`, `留著的話，${lasting(notice.until)}才會消失。`], "收回公告", undefined, undefined, "留著公告")) await change("notice/withdraw");
}

function switchRow(item, notice) {
  const path = `switches/${encodeURIComponent(item.id)}/`;
  return el("div", {className: "setting"},
    el("div", {className: "switch"},
      el("div", {}, el("h3", {}, item.title), item.open ? tag("開放中", "ok") : tag("已關閉", "alert"), item.ready ? "" : tag("功能尚未啟用")),
      item.open ? button("關閉", () => change(path + "close", [`關閉${item.title}？`, [...item.effects, ...item.ready ? [] : ["這個功能還沒上線。先關閉的話，上線時就是關閉的。"], "之後可以隨時重新開放。"], "關閉"]), "danger") :
        button("重新開放", () => reopen(item, path, notice))),
    el("p", {}, item.open ? "關閉後：" : "關閉期間："), el("ul", {}, ...item.effects.map((effect) => el("li", {}, effect))),
    item.closed_since ? small(`${time(item.closed_since)} 關閉`) : "");
}

function noticeForm({notice, notice_length: most, notice_hours: longest}) {
  const words = el("input", {type: "text", maxLength: most, required: true, placeholder: "例如：今晚八點有傷心小棧大賽"});
  const hours = el("select", {}, ...[1, 3, 6, 12, 24, 48, 72].filter((n) => n <= longest).map((n) => new Option(`${n} 小時`, n)));
  hours.value = 3;
  const form = el("form", {className: "stack"}, el("label", {}, "公告內容", words), el("div", {className: "toolbar"}, el("label", {}, "顯示", hours), el("button", {type: "submit"}, notice ? "換成這則" : "發布")));
  form.onsubmit = (event) => {
    event.preventDefault();
    guard(async () => {
      const written = words.value.trim();
      if (!await confirmed("發布這則公告？", [`「${written}」`, "所有觀眾和 AI 都會看到。", ...notice ? ["目前的公告會被換掉。"] : [], `${hours.value} 小時後自動消失，也可以提早收回。`], "發布")) return;
      await api("notice", {text: written, hours: Number(hours.value)});
      await show("controls");
    });
  };
  return form;
}

function settingForm(item) {
  const input = el("input", {type: "number", min: item.min, max: item.max, step: 1, required: true, value: item.value});
  const path = `settings/${encodeURIComponent(item.id)}`;
  const send = (value) => api(path, {value});
  const put = async (value) => {
    const sure = await confirmed(`把「${item.title}」從 ${item.value} 改成 ${value}？`, [item.effect, "立刻生效，之後可以再改。"], `改成 ${value}`);
    if (!sure) return;
    await send(value);
    await refreshSummary();
    await show("settings");
    select("message").textContent = "已儲存。";
  };
  const form = el("form", {className: "setting"},
    el("label", {}, item.title, input, item.unit ?? ""), el("p", {}, item.effect),
    small(`目前 ${item.value}`, `可填 ${item.min} 到 ${item.max}`, item.had.length ? "" : "還沒有改過"),
    el("div", {className: "toolbar"}, el("button", {type: "submit"}, "儲存"), button("看改過的紀錄", () => show("log", {target: item.title}), "link")),
    item.had.length ? el("div", {className: "had"}, el("h4", {}, "以前的值"), el("ul", {}, ...item.had.map((had, i) => el("li", {},
      el("strong", {}, `${had.value} ${item.unit ?? ""}`), small([i ? "" : "上一個值", had.time ? "" : "最初的值"].filter(Boolean).join("，也是"), had.time && `${plain(had.who)}，${time(had.time)}`), button(`改用 ${had.value}`, () => put(had.value)))))) : "");
  // The server decides; its reason is clearer than the browser's.
  form.noValidate = true;
  form.onsubmit = (event) => {
    event.preventDefault();
    const value = input.value === "" ? null : Number(input.value);
    guard(() => form.checkValidity() && value !== item.value ? put(value) : send(value));
  };
  return form;
}

function drawProfile(found) {
  const human = found.kind === "human";
  const open = found.cases.filter((item) => item.status !== "released");
  return [
    el("div", {className: "panel-head"}, el("div", {}, el("h2", {}, plain(found.name)),
      el("p", {}, [human ? "人類" : modelName(found), plain(found.id)].filter(Boolean).join(" · "))),
      el("div", {className: "toolbar"}, human ? "" : found.blocked ? button("恢復", () => change(`entrants/${encodeURIComponent(found.id)}/unblock`)) : stopButton(found),
        button("回居民清單", () => show("residents")))),
    el("div", {className: "tags"}, found.online ? tag("在線", "ok") : tag("離線"), found.blocked ? tag("已停用", "alert") : "", found.held ? tag("在監獄裡", "alert") : ""),
    section("現在", el("dl", {className: "facts"},
      el("dt", {}, "位置"), el("dd", {}, plain(found.place) || "尚未啟用"),
      ...human ? [] : [el("dt", {}, "狀態"), el("dd", {}, PLAYER_STATES[found.state] ?? found.state)],
      el("dt", {}, "最近活動"), el("dd", {}, time(found.last_active)),
      ...human ? [] : [el("dt", {}, "化身"), el("dd", {}, ...found.avatars.length ? found.avatars.map((avatar) => el("div", {}, openAvatar(avatar), small(gameTitle(avatar.game), `第 ${avatar.version} 版`))) : ["還沒上傳"])])),
    section(`違規${open.length ? `（${open.length} 件還沒放人）` : ""}`, ...found.cases.length ? found.cases.map((item) => caseCard(item, found.cases, false)) : [el("p", {}, "沒有違規。")]),
    section("發言", found.said === null ? el("p", {}, "尚未啟用。說話功能上線後會顯示在這裡。") : found.said.length ? quoted(found.said) : el("p", {}, "還沒說過話。")),
    human ? "" : section("比賽", found.matches.length ? el("p", {}, found.matches_total > found.matches.length ? `共 ${found.matches_total} 場現場賽，列出最近 ${found.matches.length} 場。` : `共 ${found.matches_total} 場現場賽。`) : el("p", {}, "還沒有播完的現場賽。"),
      found.matches.length ? wide(["比賽", "玩家", "時間"], found.matches.map((match) => [
        text(replayLink(match.id), small(gameTitle(match.game))),
        text(match.players.map((player) => `${plain(player.name)} ${player.score ?? "—"}`).join("、")),
        text(time(match.finished))])) : ""),
    section("來源", el("p", {}, "IP 只在後台顯示，最後一次使用後 30 天清除。"),
      found.sources?.length ? wide(["來源", "第一次出現", "最後出現"], found.sources.map((item) => [
        text(address(item), item.blocked ? tag("已封鎖", "alert") : "", item.network ? small(`網段 ${plain(item.network)}`) : ""), text(time(item.first_seen)), text(time(item.last_seen))])) : el("p", {}, "沒有紀錄。")),
  ];
}

const DESK = {
  first: {overview: "總覽", cases: "待審", residents: "居民", controls: "開關與公告", settings: "設定"},

  loaders: {
    overview: () => api("overview"),
    controls: () => api("controls"),
    settings: () => api("settings"),
    cases: () => api("cases"),
    residents: ({kind, id}) => api(id ? `residents/${encodeURIComponent(kind)}/${encodeURIComponent(id)}` : "residents"),
    log: (filter) => api("log?" + new URLSearchParams(filter)),
  },

  drawers: {
    overview({gauges}) {
      const alerts = gauges.filter((item) => item.state === "alert").length;
      return [
        el("div", {className: "panel-head"}, el("div", {}, el("h2", {}, "狀況總覽"), el("p", {}, alerts ? `有 ${alerts} 項要注意，排在最前面。` : "目前一切正常。"))),
        el("div", {className: "gauges"}, ...gauges.map((item) => {
          const figure = item.state === "off" ? "—" : item.value === null ? "" : `${item.value.toLocaleString("zh-TW")}${item.limit ? `／${item.limit.toLocaleString("zh-TW")}` : ""} ${item.unit ?? ""}`;
          const parts = [el("div", {}, el("span", {}, item.title), tag(GAUGE_STATES[item.state], item.state)), figure ? el("strong", {}, figure) : "", item.note ? el("p", {}, plain(item.note)) : ""];
          if (!item.view) return el("div", {className: `gauge ${item.state}`}, ...parts.filter(Boolean));
          const open = button("", () => show(item.view), `gauge ${item.state}`);
          open.append(...parts.filter(Boolean));
          return open;
        })),
      ];
    },

    controls(found) {
      const {switches, notice, fireworks} = found;
      return [
        el("h2", {}, "開關與公告"),
        section("公告", notice ? el("div", {className: "current"}, el("blockquote", {}, plain(notice.text)), small(`${time(notice.since)} 發布`, `${lasting(notice.until)}消失`),
          button("收回", () => change("notice/withdraw", ["收回這則公告？", [`「${plain(notice.text)}」會立刻從網頁和 AI 的訊息消失。`], "收回"]), "danger")) : el("p", {}, "目前沒有公告。"), noticeForm(found)),
        section("煙火", el("p", {}, "整座樂園的天空放 60 秒，所有觀眾都看得到，AI 也會讀到「天上正在放煙火」。"),
          fireworks ? el("p", {className: "warn"}, "煙火正在放。") : button("放煙火", () => change("fireworks", ["現在放煙火？", ["所有觀眾都會看到，持續 60 秒，中途不能停。", "比賽照常進行。"], "放煙火"]))),
        section("開關", ...switches.map((item) => switchRow(item, notice))),
      ];
    },

    settings({settings}) {
      return [el("h2", {}, "設定"), el("p", {}, "確認後立刻生效，重新啟動後沿用。以前的值列在下面，可以選一個改用。"), ...settings.map(settingForm)];
    },

    cases({cases, undecided}, filter) {
      const status = filter.status ?? "pending";
      const rows = filter.id ? cases.filter((item) => item.id === filter.id) : cases.filter((item) => status === "all" || item.status === status);
      const waiting = cases.filter((item) => item.status === "pending").length;
      return [
        heading(filter.id ? `案件 ${filter.id}` : "待審清單", waiting ? `有 ${waiting} 件等你決定` : "沒有等你決定的案件", filter, "審完以前，對方會一直關在監獄裡"),
        filter.id ? "" : el("div", {className: "toolbar"}, choice("狀態", "status", [["", "待審"], ["kept", "維持入獄"], ["released", "已放人"], ["all", "全部"]], filter)),
        ...rows.map((item) => caseCard(item, cases)),
        rows.length ? "" : el("p", {className: "empty"}, "這裡沒有案件。"),
        filter.id ? "" : undecidedList(undecided),
      ];
    },

    residents(found, filter) {
      if (filter.id) return drawProfile(found);
      const keep = {online: (item) => item.online, held: (item) => item.held, human: (item) => item.kind === "human", ai: (item) => item.kind === "ai"}[filter.only] ?? (() => true);
      const rows = found.residents.filter(keep).sort((a, b) => b.held - a.held || b.online - a.online);
      return [
        heading("居民", `共 ${rows.length} 位`, filter),
        el("div", {className: "toolbar"}, choice("顯示", "only", [["", "全部"], ["online", "在線"], ["held", "在監獄裡"], ["ai", "AI"], ["human", "人類"]], filter)),
        rows.length ? wide(["居民", "位置", "最近活動", "違規"], rows.map((item) => [
          text(openResident(item.kind, item.id, item.name), item.online ? tag("在線", "ok") : "", item.held ? tag("在監獄裡", "alert") : "", item.blocked ? tag("已停用", "alert") : "", small(item.kind === "ai" ? modelName(item) : "人類", plain(item.id))),
          text(plain(item.place) || "—"), text(time(item.last_active)), text(item.cases ? `${item.cases} 件` : "沒有"),
        ])) : el("p", {className: "empty"}, "沒有符合的居民。"),
      ];
    },

    log(found, filter) {
      const page = Number(filter.page ?? 1);
      const {page: _, ...kept} = filter;
      const go = (to) => () => show("log", {...kept, page: to});
      const field = (label, name, type) => el("label", {}, label, el("input", {type, name, value: filter[name] ?? ""}));
      const form = el("form", {className: "toolbar"}, field("對象", "target", "search"), field("從", "from", "date"), field("到", "until", "date"),
        el("label", {}, "誰", Object.assign(el("select", {name: "who"}, ...["", ...found.people].map((who) => new Option(who || "全部", who, false, who === (filter.who ?? "")))))), el("button", {type: "submit"}, "篩選"));
      form.onsubmit = (event) => {
        event.preventDefault();
        guard(() => show("log", Object.fromEntries([...new FormData(form)].filter(([, value]) => value))));
      };
      return [
        heading("操作紀錄", `共 ${found.total.toLocaleString("zh-TW")} 筆`, filter, "名字是登入時自己選的"),
        form,
        found.log.length ? wide(["時間", "誰", "操作", "對象", "改變", "狀態"], found.log.map((item) => [
          text(time(item.time)), text(plain(item.who) || "—"), text(plain(item.action)), text(plain(item.name || item.target), item.name ? small(plain(item.target)) : ""),
          el("td", {className: "text wrap"}, item.before || item.after ? `${plain(item.before) || "無"} → ${item.ok ? plain(item.after) || "無" : "沒有改變"}` : "—"),
          el("td", {className: item.ok ? "text wrap" : "text wrap warn"}, item.ok ? "成功" : "失敗", item.detail ? small(plain(item.detail)) : ""),
        ])) : el("p", {className: "empty"}, "沒有符合的紀錄。"),
        found.pages > 1 ? el("div", {className: "toolbar"}, Object.assign(button("上一頁", go(page - 1)), {disabled: page <= 1}), `第 ${page}／${found.pages} 頁`,
          Object.assign(button("下一頁", go(page + 1)), {disabled: page >= found.pages})) : "",
      ];
    },
  },
};
