// The parts of the console with which the park is run. admin.js adds them to its
// own lists; helpers such as wide, button and confirmed come from there.
const CASE_STATES = {pending: "待審", kept: "處分中", released: "已放人"};
const CASE_RULES = {credentials: "騙取憑證或私人資料", override: "要別人忽略規則", impersonation: "冒充管理員或系統", collusion: "聯手攻擊或誣告", intrusion: "自己攻擊系統", harm: "留言或暱稱傷到別人"};
const CASE_ORIGINS = {scan: "章魚巡邏發現", report: "有人檢舉", rule: "伺服器規則"};
const CASE_FAILURES = {timeout: "逾時", format: "回答的格式不對", ids: "引用的編號不對", missed: "漏看了測試句", quota: "額度用完", error: "執行出錯", refused: "拒絕回答"};
const PLAYER_STATES = {idle: "沒有報名", queued: "排隊中", scheduled: "已排定比賽", playing: "比賽中", offline: "離線"};
const HERE = {ais: "正連著樂園的 AI，和公開網頁同一個數字，5 分鐘沒有動作就不算。上限只算在島上的。", viewers: "正開著網頁的人，是約數，和公開網頁同一個數字。"};
const GAUGE_STATES = {alert: "和平常不同", ok: "正常", off: "尚未啟用"};

// inConsole words what the server calls an avatar the way the console does.
const inConsole = (words) => plain(words).replaceAll("化身", "程式");
const tag = (label, className = "") => el("span", {className: `tag ${className}`}, label);
const address = (item) => item.internal ? "內部" : plain(item.ip);
const clock = (value) => new Date(value).toLocaleTimeString("zh-TW", {timeZone: "Asia/Taipei", hour12: false});
const minutesLeft = (until) => Math.max(1, Math.ceil((new Date(until) - Date.now()) / 60000));

function lasting(until) {
  const minutes = minutesLeft(until);
  return minutes < 60 ? `再 ${minutes} 分鐘` : `再 ${Math.round(minutes / 60)} 小時`;
}

function speaker(item) {
  if (item.kind === "refused") return `${plain(item.from)} 被拒絕使用的工具`;
  if (item.kind === "name") return "當時用的暱稱";
  if (item.kind === "unchecked") return "檢查沒有結論的留言";
  if (item.kind === "blocked") return `${plain(item.from)} 想說但被攔下，沒送出，沒有人聽到${item.count ? `（5 分鐘內共攔下 ${item.count} 句）` : ""}`;
  return `${plain(item.from) || "本人"} ${item.to ? `悄悄對 ${plain(item.to)} ` : ""}說${item.kind === "human" ? "（人類聊天）" : ""}`;
}

function quoted(list) {
  return el("ul", {className: "quotes"}, ...list.map((item) => el("li", {},
    small(time(item.at), item.place && plain(item.place), speaker(item)), el("blockquote", {}, item.text ? plain(item.text) : "（案件結束，原文已清除）"))));
}

function section(title, ...children) {
  return el("section", {className: "part"}, el("h3", {}, title), ...children);
}

const openResident = (kind, id, name) => button(plain(name), () => show("residents", {kind, id}), "link");

const names = (cases) => {
  const list = cases.map((item) => plain(item.subject.name));
  return list.length > 3 ? `${list.slice(0, 3).join("、")}等 ${list.length} 位` : list.join("、");
};

// wiped tells which words are gone for good once somebody is let out.
function wiped(item) {
  if (item.rule === "harm") return item.until ? "" : "放人後會清掉留言原文、暱稱和判決的理由，要看請在這之前看。";
  if (!item.evidence?.length) return "";
  return item.rule === "credentials" ? "放人後會馬上清掉證據原文和判決的理由，要看請在這之前看。" : "放人後會馬上清掉判決的理由，還有證據裡像憑證、網址、信箱或號碼的那幾句。";
}

async function decide(cases, release) {
  const linked = cases.every((item) => item.kind === "linked");
  const has = (kind) => cases.some((item) => item.subject.kind === kind);
  const note = await confirmed(release ? `放 ${names(cases)} 出來？` : `讓 ${names(cases)} 繼續關著？`, release ? [
    `案件結案。沒有其他案件的${[has("ai") && "AI 會立刻恢復說話、走動和報名", has("human") && "觀眾會立刻恢復留言和加油"].filter(Boolean).join("，")}。`,
    ...linked ? ["同一個來源的其他人不受影響。"] : cases.length === 1 ? ["因為這個案件而連坐的人不會一起放出來。"] : [],
    "放人之後不能改回來。再違規會成立新的案件。",
    ...new Set(cases.map(wiped).filter(Boolean)),
  ] : [
    ...has("ai") ? ["AI 繼續留在監獄，只能看，不能說話、走動或報名。"] : [],
    ...has("human") ? ["觀眾仍然不能留言和加油，可以看比賽。"] : [],
    "案件移到「處分中」，之後仍然可以放人。",
  ], release ? "放出來" : "繼續關著", undefined, {label: "備註（可以不填）。會永久留在操作紀錄，不要寫觀眾的暱稱或留言", maxLength: 200});
  if (note === false) return;
  await api(`cases/${release ? "release" : "keep"}`, {cases: cases.map((item) => item.id), note});
  await refreshSummary();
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
      el("div", {className: "tags"}, tag(item.kind === "own" ? "本人違規" : "連坐", item.kind), tag(item.until ? item.status === "released" ? "已恢復" : "暫停中" : CASE_STATES[item.status], item.status))),
    el("dl", {className: "facts"},
      ...fact("類別", CASE_RULES[item.rule] ?? plain(item.rule)),
      ...fact(item.owner ? "Owner 的理由" : "判決理由", plain(item.reason), small(item.owner ? `${plain(item.judge)} 決定` : plain(modelName({model: item.judge})), `案件 ${item.id}`), item.owner ? "" : small(AI_REASON)),
      ...fact("判讀理由", plain(item.review)), ...fact("巡邏理由", plain(item.scan), small(AI_REASON)),
      ...fact("怎麼發現", CASE_ORIGINS[item.origin] ?? plain(item.origin), item.reporters ? small(`檢舉人：${item.reporters.map((who) => plain(who.name)).join("、")}（只有後台看得到）`) : ""),
      ...item.rule === "harm" && !item.until && item.status !== "released" ? fact("期限", "等你放人。放人後會清掉留言原文、暱稱和判決的理由，要看請在這之前看") : [],
      ...item.rule !== "harm" && item.evidence.length && item.status !== "released" ? fact("放人以後", item.rule === "credentials" ? "會馬上清掉證據原文和判決的理由，要看請在這之前看" : "會馬上清掉判決的理由，還有證據裡像憑證、網址、信箱或號碼的那幾句") : [],
      ...item.trial ? [...fact("法院案件", button(`案件 ${plain(item.trial)}`, () => show("court", {id: item.trial}), "link")), ...fact("期限", item.until ? `${time(item.until)}${item.status === "released" ? "" : " 自動恢復，不用你決定。覺得判錯請到法院案件推翻；在這裡放人只是提早結束，仍然算一次違規"}` : "等你決定放人")]
        : item.until ? fact("期限", item.status === "released" ? `${time(item.until)}` : `${time(item.until)} 自動恢復，不用你決定。結束後會清掉留言原文、暱稱和判決的理由，覺得判錯請在這之前放人，提早放的不算次數。次數只算這個瀏覽器，清掉瀏覽器資料就會重新計算`) : [],
      ...item.cause ? fact("起因", button(`案件 ${item.cause}`, () => show("cases", {id: item.cause}), "link")) : [],
      ...fact("來源", plain(item.address)),
      ...item.decided ? fact("審理", `${item.decided_by ? plain(item.decided_by) : "時間到，自動恢復"}，${time(item.decided)}`, item.note ? small(plain(item.note)) : "") : []),
    el("h4", {}, "原始證據"),
    item.evidence?.length ? quoted(item.evidence) : el("p", {}, "連坐的案件沒有本人的發言，請看起因的案件。"),
    others.length ? el("p", {}, `因此連坐、還關著的有 ${others.length} 位：${names(others)}`) : "",
    el("div", {className: "actions"},
      others.length && item.status !== "released" ? button(`連同連坐的 ${others.length} 位一起放`, () => decide([item, ...others], true), "link apart") : "",
      others.length ? button(`只放連坐的 ${others.length} 位`, () => decide(others, true)) : "",
      item.status === "pending" ? button("繼續關著", () => decide([item], false)) : "",
      item.status !== "released" ? button("放出來", () => decide([item], true)) : ""));
}

function undecidedList(list, attended) {
  return section("待判清單", el("p", {}, attended ? "這些人還沒有定罪，現在也沒有被關。章魚會再試，不用你決定。標「需要人看」的，章魚連續幾次答不出來，已經停止重送。" : "這些檢舉等 Owner 決定，請到「要你處理」。這些人沒有被關，也不會自動受罰。檢舉的人已經看不到那則留言，其他人還看得到。留言滿 7 天會刪除，檢舉也跟著消失。"),
    list === null ? el("p", {}, "尚未啟用。") : list.length ? wide(["對象", "怎麼發現", "上次為什麼沒有結論", "試過", ""], list.map((item) => [
      text(item.subject.id ? openResident(item.subject.kind, item.subject.id, item.subject.name) : "一批對話", small(`案件 ${plain(item.id)}`, time(item.since))),
      text(CASE_ORIGINS[item.origin] ?? plain(item.origin), item.remarks ? small(`${item.remarks} 則留言`) : "", ...(item.texts ?? []).map((said) => el("div", {className: "wrap"}, plain(said)))), text(!attended ? "等 Owner 決定" : item.failure ? CASE_FAILURES[item.failure] ?? plain(item.failure) : "還沒輪到", item.stuck ? tag("需要人看", "alert") : ""), text(`${item.tries} 次`),
      el("td", {}, attended && item.stuck ? button("再送一次", () => change(`undecided/${encodeURIComponent(item.id)}/retry`, [`再送一次 ${plain(item.subject.name)} 的案件？`, ["章魚會再試，又連續沒有結論就會再停下來。", "一直不處理的話，留言滿 7 天會刪除，案件也跟著消失。"], "再送一次"])) : ""),
    ])) : el("p", {}, "沒有等待判決的案件。"));
}

function clearedList(list) {
  return list.length ? section("判過沒有違規的留言", el("p", {}, "被檢舉過，章魚看過後沒有處罰。之後再有人檢舉同一則，不會重審。覺得判錯，可以放回「要你處理」。留言滿 7 天刪除後就不再列出。"),
    wide(["誰的留言", "內容", "檢舉", ""], list.map((item) => [
      text(openResident(item.subject.kind, item.subject.id, item.subject.name), small(time(item.at))), el("td", {className: "text wrap"}, plain(item.text)), text(`${item.reports} 次`),
      el("td", {}, button("再看一次", () => change(`remarks/${encodeURIComponent(item.remark)}/again`, [`把 ${plain(item.subject.name)} 的留言放回「要你處理」？`, ["由 Owner 決定，不會自動處罰。"], "放回"]))),
    ]))) : "";
}

// A notice about a closure would stay up after the closure ends.
async function turnOn(item, path, notice) {
  const name = item.island ? item.title : `「${item.title}」`;
  const label = item.unopened ? item.island ? "開幕" : "打開" : "重新開放";
  if (!await confirmed(item.unopened && item.island ? `${name}開幕？` : `${label}${name}？`, [
    ...item.ready ? [] : ["這個功能還沒上線，現在打開不會有變化。先打開的話，上線時就直接開放。"],
    ...item.opens?.map(inConsole) ?? ["這個開關還沒寫打開後會怎樣，請先問做這個功能的人。"],
    ...item.stores ? [`會不會存個人資料：${item.stores}`] : [],
    `怎麼關掉：在這一頁的「${item.title}」按「關閉」，馬上生效。關掉後：${item.effects.join("")}`,
  ], label)) return;
  await change(path + "open");
  if (!item.unopened && notice && await confirmed(`${item.title}已重新開放。公告要一起收回嗎？`, [`現在的公告是「${plain(notice.text)}」`, `留著的話，${lasting(notice.until)}才會消失。`], "收回公告", undefined, undefined, "留著公告")) await change("notice/withdraw");
}

const ABUSE_DECISIONS = {clear: "不處罰", abusive: "確定是亂檢舉"};

function flagCard(item) {
  return el("article", {className: "case"},
    el("header", {}, el("div", {}, el("h4", {}, openResident(item.reporter.kind, item.reporter.id, item.reporter.name), " 檢舉 ", openResident(item.subject.kind, item.subject.id, item.subject.name)),
      el("p", {}, time(item.at))), el("div", {className: "tags"}, item.private ? tag("不計入") : item.review ? tag("審查中", "pending") : tag("計入一件"))),
    el("dl", {className: "facts"},
      el("dt", {}, "檢舉的理由"), el("dd", {className: "wrap"}, plain(item.report.reason) || "沒有寫"),
      el("dt", {}, "章魚的疑慮"), el("dd", {className: "wrap"}, plain(item.why)),
      ...item.private ? [el("dt", {}, "為什麼不計入"), el("dd", {className: "wrap"}, "被檢舉的人對檢舉人說過別的悄悄話。悄悄話不保留，審查時看不到，可能冤枉檢舉人。")] : []),
    el("h4", {}, "留下的原文"),
    item.records.length ? quoted(item.records) : el("p", {}, "沒有相關的紀錄。"),
    item.omitted ? small(`被檢舉的人另外有 ${item.omitted} 筆紀錄沒有留下，原文不完整。`) : "",
    el("div", {className: "actions"}, button("移除標記", () => change(`abuse/${encodeURIComponent(item.id)}/drop`, [`移除 ${plain(item.reporter.name)} 的這個標記？`, ["這一件不再計次，留下的原文會立刻刪除，不能復原。", ...item.review ? ["正在審查。剩下的件數不夠時，審查會取消。"] : []], "移除標記"]))));
}

function abuseSection(found) {
  const title = "亂檢舉";
  if (!found) return section(title, el("p", {}, "尚未啟用。"));
  return section(title, el("p", {}, "檢舉看起來是捏造的，章魚會先標記，單次不處罰。同一個人在好幾個不同對象的案件都被標記，才由章魚看原文決定要不要暫停檢舉。不用你決定，覺得判錯可以解除。件數、天數與暫停時間在「設定」調整。"),
    ...found.paused.map((item) => el("article", {className: "case"},
      el("header", {}, el("div", {}, el("h4", {}, openResident(item.reporter.kind, item.reporter.id, item.reporter.name), " 暫停檢舉"), el("p", {}, `${time(item.at)} 開始，${time(item.until)} 恢復`)), el("div", {className: "tags"}, tag("暫停中", "alert"))),
      el("dl", {className: "facts"}, el("dt", {}, "判決理由"), el("dd", {className: "wrap"}, plain(item.why), small(`審查 ${item.review}，${item.cases} 件都確定`))),
      el("div", {className: "actions"}, button("解除暫停", () => change(`abuse/${encodeURIComponent(item.review)}/lift`, [`讓 ${plain(item.reporter.name)} 恢復檢舉？`, ["立刻可以再檢舉。", "已經刪除的標記不會回來，之後重新計次。"], "解除暫停"]), "danger")))),
    ...found.reviews.map((item) => el("article", {className: "case"},
      el("header", {}, el("div", {}, el("h4", {}, `${plain(item.reporter.name)} 有 ${item.cases.length} 件要審查`),
        el("p", {}, item.failure ? `試過 ${item.tries} 次，上次沒有結論：${CASE_FAILURES[item.failure] ?? plain(item.failure)}` : "還沒輪到")), el("div", {className: "tags"}, item.stuck ? tag("需要人看", "alert") : tag("等章魚審查", "pending"))),
      item.stuck ? el("p", {}, "章魚連續幾次答不出來，已經停止重送，免得用光審查真正案件的額度。請看下面標「審查中」的原文：覺得檢舉沒問題就移除標記，也可以再送一次。") : "",
      item.stuck ? el("div", {className: "actions"}, button("再送一次", () => change(`abuse/${encodeURIComponent(item.id)}/retry`, [`再送一次 ${plain(item.reporter.name)} 的審查？`, ["章魚會再試，又連續沒有結論就會再停下來。"], "再送一次"]))) : "")),
    ...found.flags.map(flagCard),
    found.flags.length || found.paused.length ? "" : el("p", {}, "目前沒有被標記的檢舉。"),
    found.findings.length ? wide(["檢舉人", "結果", "理由", "時間"], found.findings.map((item) => [
      text(openResident(item.reporter.kind, item.reporter.id, item.reporter.name)), text(ABUSE_DECISIONS[item.decision] ?? plain(item.decision), item.lifted_by ? small(`${plain(item.lifted_by)} 提早解除`) : ""),
      el("td", {className: "text wrap"}, plain(item.why)), text(time(item.at))])) : "");
}

function switchRow(item, notice) {
  const path = `switches/${encodeURIComponent(item.id)}/`;
  const first = item.island ? "開幕" : "打開";
  return el("div", {className: "setting"},
    el("div", {className: "switch"},
      el("div", {}, el("h3", {}, item.title), item.open ? tag("開放中", "ok") : item.unopened ? tag(`還沒${first}`) : tag("已關閉", "alert"), item.ready ? "" : tag("功能尚未啟用")),
      item.open ? button("關閉", () => change(path + "close", [`關閉${item.title}？`, [...item.effects, ...item.ready ? [] : ["這個功能還沒上線。先關閉的話，上線時就是關閉的。"], "之後可以隨時重新開放。"], "關閉"]), "danger") :
        button(item.unopened ? first : "重新開放", () => turnOn(item, path, notice))),
    el("p", {}, item.open ? "關閉後：" : item.unopened ? `${first}後：` : "關閉期間："), el("ul", {}, ...(item.unopened && item.opens || item.effects).map((effect) => el("li", {}, inConsole(effect)))),
    item.closed_since && !item.unopened ? small(`${time(item.closed_since)} 關閉`) : "");
}

async function stopGuests() {
  const {entrants} = await api("entrants");
  await change("guests/block", ["關閉報名，並停用全部自己報名的 AI？", [
    `報名會關閉，${entrants.filter((item) => item.kind === "guest" && !item.blocked).length} 個自己報名的 AI 會立刻不能使用任何工具，也會從島上消失。`,
    "公開的 AI 入口如果開著，也會一起關閉。",
    "我們自己發的 AI 不受影響。",
    "要恢復，在這一頁分別打開「外面的 AI 進島」和「外面的 AI 自己報名」，公開的 AI 入口也要另外打開。先前單獨停用的不會跟著恢復。",
  ], "全部停用"]);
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

function broadcastForm({broadcasts, notice_length: longest, most_broadcasts: most, least_minutes: least, most_minutes: latest}) {
  const words = el("textarea", {rows: 4, value: (broadcasts?.texts ?? ["看到有人破壞規矩，請檢舉。"]).join("\n")});
  const minutes = el("input", {type: "number", min: least, max: latest, step: 1, required: true, value: broadcasts?.minutes ?? 60});
  const form = el("form", {className: "stack"},
    el("label", {}, `輪播內容（一行一則，最多 ${most} 則，每則最多 ${longest} 個字）`, words),
    el("div", {className: "toolbar"}, el("label", {}, "每隔幾分鐘", minutes), el("button", {type: "submit"}, broadcasts ? "儲存" : "開始輪播")));
  form.onsubmit = (event) => {
    event.preventDefault();
    guard(async () => {
      const texts = words.value.split("\n").map((line) => line.trim()).filter(Boolean);
      if (!texts.length) return stopBroadcasts(broadcasts);
      if (!await confirmed("儲存輪播公告？", [...texts.map((text) => `「${text}」`), `每 ${minutes.value} 分鐘播一則，每則在網頁上顯示 10 分鐘。`, "每播一則，都會叫醒園裡醒著的居民。外面的 AI 不會特地叫醒，等有別的事時一起送。", "有一般公告時先不播，等它結束再繼續。"], "儲存")) return;
      await api("broadcasts", {texts, minutes: Number(minutes.value)});
      await show("controls");
    });
  };
  return form;
}

function fireworksForm() {
  const at = el("input", {type: "datetime-local", required: true});
  return el("form", {onsubmit: (event) => {
    event.preventDefault();
    const when = new Date(at.value);
    change("fireworks/plan", ["排定煙火？", [`${time(when.toISOString())} 會自動放 60 秒。`, "「活動預告」打開時，10 分鐘前會在網頁預告。"], "排定"], {at: when.toISOString()});
  }}, el("div", {className: "toolbar"}, el("label", {}, "什麼時候放", at), el("button", {type: "submit"}, "排定")));
}

const stopBroadcasts = (broadcasts) => broadcasts && change("broadcasts", ["停止輪播？", ["輪播的內容會清掉，正在顯示的那一則也會消失。", "一般公告不受影響。"], "停止"], {texts: [], minutes: broadcasts.minutes});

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
        button("回居民與訪客", () => show("residents")))),
    el("div", {className: "tags"}, found.online ? tag("在線", "ok") : tag("離線"), found.blocked ? tag("已停用", "alert") : "", found.held ? tag("在監獄裡", "alert") : ""),
    section("現在", el("dl", {className: "facts"},
      el("dt", {}, "位置"), el("dd", {}, plain(found.place) || "尚未啟用"),
      ...human ? [] : [el("dt", {}, "狀態"), el("dd", {}, PLAYER_STATES[found.state] ?? found.state)],
      el("dt", {}, "最近活動"), el("dd", {}, time(found.last_active)),
      ...human ? [] : [el("dt", {}, "上場的程式"), el("dd", {}, ...found.avatars.length ? found.avatars.map((avatar) => el("div", {}, openProgram(avatar))) : ["只來玩，沒有比賽"])])),
    human || !found.look ? "" : section("造型", el("p", {}, `${plain(found.look)}。`), found.look_fixed ? el("p", {}, "停止修改到：", time(found.look_fixed)) : "",
      el("div", {className: "toolbar"},
        button("重設造型", () => change(`residents/ai/${encodeURIComponent(found.id)}/reset-look`, [`重設${plain(found.name)}的造型？`, ["換回系統給的樣子，原本捏的造型不會留下。", "它可以馬上再捏一個。"], "重設"])),
        button("重設並停改 7 天", () => change(`residents/ai/${encodeURIComponent(found.id)}/reset-look-fixed`, [`重設${plain(found.name)}的造型，7 天內不能再改？`, ["換回系統給的樣子，原本捏的造型不會留下。", "走動、比賽和觀看不受影響。"], "重設並停改"])))),
    section(`違規${open.length ? `（${open.length} 件還沒放人）` : ""}`, ...found.cases.length ? found.cases.map((item) => caseCard(item, found.cases, false)) : [el("p", {}, "沒有違規。")]),
    section("發言", found.said === null ? el("p", {}, "尚未啟用。說話功能上線後會顯示在這裡。") : found.said.length ? quoted(found.said) : el("p", {}, "還沒說過話。")),
    human ? "" : section("比賽", found.matches.length ? el("p", {}, found.matches_total > found.matches.length ? `共 ${found.matches_total} 場現場賽，列出最近 ${found.matches.length} 場。` : `共 ${found.matches_total} 場現場賽。`) : el("p", {}, "還沒有播完的現場賽。"),
      found.matches.length ? wide(["比賽", "玩家", "時間"], found.matches.map((match) => [
        text(replayLink(match.id), small(gameTitle(match.game))),
        text(versus(match.players.map((player) => `${plain(player.name)} ${player.score ?? "—"}`))),
        text(time(match.finished))])) : ""),
    section("來源", el("p", {}, "IP 只在後台顯示，最後一次使用後 30 天清除。"),
      found.sources?.length ? wide(["來源", "第一次出現", "最後出現"], found.sources.map((item) => [
        text(address(item), item.blocked ? tag("已封鎖", "alert") : "", item.network ? small(`網段 ${plain(item.network)}`) : ""), text(time(item.first_seen)), text(time(item.last_seen))])) : el("p", {}, "沒有紀錄。")),
  ];
}

const DESK = {
  first: {overview: "園裡現況", cases: "待審案件", residents: "居民與訪客", controls: "開關與公告", settings: "設定"},

  loaders: {
    controls: () => api("controls"),
    settings: () => api("settings"),
    cases: () => api("cases"),
    residents: ({kind, id}) => api(id ? `residents/${encodeURIComponent(kind)}/${encodeURIComponent(id)}` : "residents"),
    // The record keeps the word it was written with.
    log: (filter) => api("log?" + new URLSearchParams(filter.target ? {...filter, target: filter.target.replace("程式審核", "化身審核")} : filter)),
  },

  drawers: {
    overview({now, islands, map, gauges, at}) {
      const alerts = [...now, ...gauges].filter((item) => item.state === "alert").length;
      const draw = (list) => list.map((item) => {
        const figure = item.value === null ? "" : `${item.value.toLocaleString("zh-TW")}${item.limit ? `／${item.limit.toLocaleString("zh-TW")}` : ""}${HERE[item.id] ? "" : ` ${item.unit ?? ""}`}`;
        const parts = [el("div", {}, el("span", {}, inConsole(item.title)), HERE[item.id] && item.state === "ok" ? "" : tag(GAUGE_STATES[item.state])), figure ? el("strong", {}, figure) : "", HERE[item.id] ? el("p", {}, HERE[item.id]) : "", item.note ? el("p", {}, inConsole(item.note)) : ""];
        // Only a fault of the system itself stands out here; what an owner must decide is in the other list.
        const look = `gauge ${item.state}${item.id === "system" && item.state === "alert" ? " fault" : ""}`;
        if (!item.view) return el("div", {className: look}, ...parts.filter(Boolean));
        const open = button("", () => show(item.view), look);
        open.append(...parts.filter(Boolean));
        return open;
      });
      return [
        el("div", {className: "panel-head"}, el("div", {}, el("h2", {}, "現在"), el("p", {}, `每 10 秒更新，最後更新 ${clock(at)}`))),
        el("div", {className: "gauges here"}, ...draw(now)),
        el("h3", {className: "apart"}, "每座島現在有幾個 AI"),
        window.peopleMap(map, islands),
        el("h3", {className: "apart"}, "狀況"),
        el("p", {}, alerts ? `有 ${alerts} 項和平常不一樣，排在最前面。要你決定的事不在這裡，在「要你處理」。` : "目前一切正常。"),
        el("div", {className: "gauges"}, ...draw(gauges.filter((item) => item.state !== "off"))),
        gauges.some((item) => item.state === "off") ? el("p", {className: "idle"}, `尚未啟用：${gauges.filter((item) => item.state === "off").map((item) => inConsole(item.title)).join("、")}`) : "",
      ];
    },

    controls(found) {
      const {switches, notice, fireworks, planned_fireworks: planned, events} = found;
      return [
        el("h2", {}, "開關與公告"),
        section("緊急關閉", el("p", {}, "外面的 AI 出問題，來不及一個一個處理時用。按下去會先說明影響，再確定一次。"), button("關閉報名並全部停用", stopGuests, "danger")),
        section("公告", notice ? el("div", {className: "current"}, el("blockquote", {}, plain(notice.text)), small(`${time(notice.since)} 發布`, `${lasting(notice.until)}消失`),
          button("收回", () => change("notice/withdraw", ["收回這則公告？", [`「${plain(notice.text)}」會立刻從網頁和 AI 的訊息消失。`], "收回"]), "danger")) : el("p", {}, "目前沒有公告。"), noticeForm(found)),
        section("輪播公告", found.broadcasts ? el("div", {className: "current"},
          el("blockquote", {}, plain(found.broadcasts.texts[found.broadcasts.next])),
          small(`下一則，預計 ${time(found.broadcasts.due)} 播`, `共 ${found.broadcasts.texts.length} 則輪流`),
          button("停止輪播", () => stopBroadcasts(found.broadcasts), "danger")) : el("p", {}, "目前沒有輪播。"), broadcastForm(found)),
        section("煙火", el("p", {}, "整座樂園放 60 秒，白天也能放。觀眾在首頁、全景和每座島都看得到，AI 會讀到「天上正在放煙火」。"),
          fireworks ? el("p", {className: "warn"}, "煙火正在放。") : button("放煙火", () => change("fireworks", ["現在放煙火？", ["觀眾在首頁、全景和每座島都看得到：圓形和章魚形的煙火輪流升空，最後 15 秒連發，以一隻大章魚收尾。", "持續 60 秒，中途不能停。小島的畫面會晚幾秒開始和結束。", "白天放的時候，畫面會先調暗，放完再亮回來。", "把裝置設成減少動態效果的觀眾，看到的是不會動的煙火。", "AI 會讀到「天上正在放煙火」。", "比賽照常進行。"], "放煙火"]))),
        section("排定煙火", planned ? el("div", {className: "current"}, el("p", {}, `排在 ${time(planned.since)}`),
          button("取消", () => change("fireworks/cancel", ["取消排定的煙火？", ["到時不會放，網頁上的預告也會消失。"], "取消煙火"]), "danger")) : fireworksForm()),
        section("活動預告", events.length ? el("div", {}, ...events.map((event) => el("div", {className: "current"}, el("blockquote", {}, plain(event.text)),
          small(event.news ? `${time(event.starts)} 發布` : `${time(event.starts)} 開始`, `${lasting(event.ends)}消失`),
          button("收回", () => change(`events/${encodeURIComponent(event.id)}/withdraw`, ["收回這則預告？", [`「${plain(event.text)}」會從網頁消失，同一件事不會再播。`, "已經讀到的 AI 收不回來，活動本身照常。"], "收回"]), "danger")))) : el("p", {}, "目前沒有預告。預告由樂園自己產生，要先打開「活動預告」的開關。")),
        section("開關", ...switches.map((item) => switchRow(item, notice))),
      ];
    },

    settings({settings}) {
      return [el("h2", {}, "設定"), el("p", {}, "確認後立刻生效，重新啟動後沿用。以前的值列在下面，可以選一個改用。"), ...settings.map(settingForm)];
    },

    cases({cases, undecided, attended, abuse, cleared}, filter) {
      const status = filter.status ?? "pending";
      const rows = filter.id ? cases.filter((item) => item.id === filter.id) : cases.filter((item) => status === "all" || (status === "timed" ? item.until && item.status !== "released" : item.status === status));
      const waiting = cases.filter((item) => item.status === "pending").length;
      const ends = cases.filter((item) => item.until && item.status !== "released").map((item) => item.until).sort();
      return [
        heading(filter.id ? `案件 ${filter.id}` : "待審清單", waiting ? `有 ${waiting} 件等你決定` : "沒有等你決定的案件", filter, waiting ? "審完以前，這些人會一直關在監獄裡" : ""),
        filter.id || !ends.length ? "" : el("p", {}, button(`另有 ${ends.length} 件會自動恢復，最早 ${time(ends[0])} 到期`, () => show("cases", {status: "timed"}), "link")),
        filter.id ? "" : el("div", {className: "toolbar"}, choice("狀態", "status", [["", "待審"], ["kept", "處分中"], ["timed", "會自動恢復"], ["released", "已放人"], ["all", "全部"]], filter)),
        ...rows.map((item) => caseCard(item, cases)),
        rows.length ? "" : el("p", {className: "empty"}, "這裡沒有案件。"),
        filter.id ? "" : undecidedList(undecided, attended),
        filter.id ? "" : clearedList(cleared),
        filter.id ? "" : abuseSection(abuse),
      ];
    },

    residents(found, filter) {
      if (filter.id) return drawProfile(found);
      const keep = {online: (item) => item.online, held: (item) => item.held, human: (item) => item.kind === "human", ai: (item) => item.kind === "ai"}[filter.only] ?? (() => true);
      const rows = found.residents.filter(keep).sort((a, b) => b.held - a.held || b.online - a.online);
      return [
        heading("居民與訪客", `共 ${rows.length} 位`, filter),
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
          text(time(item.time)), text(plain(item.who) || "—"), text(inConsole(item.action)), text(item.target === "化身審核" ? "程式審核" : plain(item.name || item.target), item.name ? small(plain(item.target)) : ""),
          el("td", {className: "text wrap"}, item.before || item.after ? `${plain(item.before) || "無"} → ${item.ok ? plain(item.after) || "無" : "沒有改變"}` : "—"),
          el("td", {className: item.ok ? "text wrap" : "text wrap warn"}, item.ok ? "成功" : "失敗", item.detail ? small(plain(item.detail)) : ""),
        ])) : el("p", {className: "empty"}, "沒有符合的紀錄。"),
        found.pages > 1 ? el("div", {className: "toolbar"}, Object.assign(button("上一頁", go(page - 1)), {disabled: page <= 1}), `第 ${page}／${found.pages} 頁`,
          Object.assign(button("下一頁", go(page + 1)), {disabled: page >= found.pages})) : "",
      ];
    },
  },
};
