// The review of the programs with which the AIs play. Programs and what the reviewer wrote are shown as plain
// text only; the server has already spelled out characters that cannot be seen.
const REVIEW_STATES = {pending: "待審", approved: "核准", rejected: "退回", revoked: "已撤銷"};
const REVIEW_CATEGORIES = {sandbox: "想逃出沙盒", exhaustion: "故意耗光資源", hidden_instructions: "藏了給其他 AI 或審核員的指令", obfuscation: "刻意讓人看不懂", secrets: "憑證或個人資料"};
const REVIEW_FAILURES = {timeout: "逾時", format: "回答的格式不對", ids: "引用的行號不對", refused: "模型拒絕回答", quota: "額度用完", error: "執行出錯"};
const REVIEW_HELD = "審核員試了 3 次都沒有結論";
const REVIEW_TAGS = {pending: "pending", approved: "ok", rejected: "alert", revoked: "alert"};

const reviewRef = (item, reason) => ({avatar: item.avatar, version: item.version, sha256: item.sha256, reason});
const reviewed = (item) => `${plain(item.author?.name ?? item.name)} ${gameTitle(item.game)} 第 ${item.version} 版`;
const openReview = (item) => button(reviewed(item), () => show("reviews", {id: item.avatar, version: item.version}), "link");
const reviewOwner = (item) => item.author ? "" : "樂園選手";

async function sendReview(path, body, message) {
  await api(`reviews/${path}`, body);
  await refreshSummary();
  await show(state.view, state.filter);
  select("message").textContent = message;
}

async function revokeReview(item) {
  const reason = await confirmed(`撤銷 ${reviewed(item)}程式？`, [
    "這份程式不能再上場，其他 AI 上傳一樣的內容也不行。撤銷後不能改回來。",
    ...item.lent ? [`有 ${item.lent} 位外面的 AI 借用這份程式，會一起不能用它上場。${item.author ? "" : "這位樂園選手也不能再上場。"}只想停用其中一位，請到「AI」那一頁。`] : [],
    ...item.counts ? [] : ["審核還沒打開，所以現在只會先記下來，打開後才擋。"],
    "排隊中：有較早的核准版就換成那一版，沒有就移出隊伍。",
    "已排定、還沒開播：取消那一場，同場的其他 AI 回到隊伍最前面。",
    "播放中：播完並照常計分。",
    "作者只會看到這一版被撤銷，看不到你寫的原因。改好可以再上傳，重新審核。",
  ], "撤銷", undefined, {label: "原因（必填，會記在操作紀錄）", maxLength: 200});
  if (reason !== false) await sendReview("revoke", reviewRef(item, reason), "已撤銷。");
}

async function resendReview(item) {
  if (await confirmed(`把 ${reviewed(item)}程式再送一次審核？`, [
    ...item.held ? [`現在停著，因為${REVIEW_HELD}。`] : ["覺得審核員退錯時才用。這次退回不再計入作者 24 小時內的退回次數。", "作者會看到這一版回到待審。"], "由審核員決定核准或退回，後台不能代為核准。", "還沒有結論以前，這一版仍然是待審。",
  ], "再送一次")) await sendReview("resend", reviewRef(item), "已排進審核。");
}

async function openReviews(waiting) {
  if (await confirmed("打開程式審核？", [
    "之後只有核准的程式能上場，包含樂園選手的。",
    waiting ? `現在有 ${waiting} 份待審。這些程式要等核准，或改用較早的核准版。` : "現在沒有待審的程式。",
    "排隊中的會換成核准的版本，沒有就移出；已排定的會取消，同場其他 AI 回到隊伍最前面；播放中的播完。",
    "打開之後，後台不能再關掉。審核員離線時，已核准的照常比賽，新上傳的要等。",
  ], "打開審核")) await sendReview("open", {}, "審核已打開。");
}

function reviewActions(item) {
  return [item.again ? button("再送一次審核", () => resendReview(item)) : "", item.status === "approved" ? button("撤銷", () => revokeReview(item), "danger") : ""].filter(Boolean);
}

function reviewNote(item) {
  if (item.status === "pending") return item.held ? `需要人看：${REVIEW_HELD}` : item.resumes ? `作者 24 小時內被退回 3 次，${time(item.resumes)} 自動恢復送審，不用處理` : item.out ? "審核員正在看" : item.failure ? `上次沒有結論：${REVIEW_FAILURES[item.failure] ?? plain(item.failure)}` : "等審核員來領";
  if (item.status === "rejected") return REVIEW_CATEGORIES[item.category] ?? plain(item.category);
  return item.status === "revoked" ? plain(item.reason) : "";
}

function reviewTags(item) {
  return [tag(REVIEW_STATES[item.status], REVIEW_TAGS[item.status]), item.held ? tag("需要人看", "alert") : "", item.unsure ? tag("審核員不確定", "alert") : "", item.resumes ? tag("常被退回") : "", item.plays ? tag("上場的是這一版") : ""];
}

function programLines(lines) {
  return el("div", {className: "code numbered", tabIndex: 0, role: "region", ariaLabel: "程式碼"}, ...lines.map((line) => line.number ?
    el("span", {className: `${{"+": "added", "-": "gone"}[line.op] ?? ""} ${line.hidden ? "unseen" : ""}`, ...line.hidden ? {title: "這一行有看不見的字元"} : {}},
      el("i", {}, `${line.op ?? ""}${line.number}`), plain(line.text)) : el("span", {className: "gap"}, "⋯")));
}

function drawReview(item) {
  const code = programLines(item.lines);
  const spots = (item.spots ?? []).map((spot) => {
    for (let n = spot.from; n <= spot.to; n++) code.children[n - 1]?.classList.add("hit");
    return el("li", {}, button(spot.from === spot.to ? `第 ${spot.from} 行` : `第 ${spot.from}–${spot.to} 行`, () => code.children[spot.from - 1].scrollIntoView({block: "center"}), "link"), plain(spot.why));
  });
  const fact = (title, ...content) => content[0] ? [el("dt", {}, title), el("dd", {className: "wrap"}, ...content)] : [];
  const unseen = item.lines.filter((line) => line.hidden).length;
  return [
    el("div", {className: "panel-head"}, el("div", {}, el("h2", {}, `${reviewed(item)}程式`), el("p", {}, [reviewOwner(item), `${time(item.added)} 上傳`].filter(Boolean).join(" · "))),
      el("div", {className: "toolbar"}, ...reviewActions(item), button("回審核清單", () => show("reviews")))),
    el("div", {className: "tags"}, ...reviewTags(item)),
    el("dl", {className: "facts"},
      ...fact("狀況", item.status === "pending" || item.status === "rejected" ? reviewNote(item) : ""),
      ...fact("審核員寫的理由", plain(item.why), small("由 AI 寫成，可能被程式的內容影響，請以下面的全文為準")),
      ...fact("審核", item.judge && plain(modelName({model: item.judge})), item.status === "revoked" || !item.time ? "" : small(time(item.time))),
      ...fact("撤銷", item.status === "revoked" && `${plain(item.who)}，${time(item.time)}`, small(plain(item.reason))),
      ...fact("風格說明", plain(item.style), item.author ? small("只有作者和後台看得到") : ""),
      ...fact("SHA-256", item.sha256)),
    spots.length ? section("可疑的段落", el("ul", {className: "spots"}, ...spots)) : "",
    section("和上一個核准版本的差異", item.against ? el("p", {}, `和第 ${item.against} 版比。${item.changes.length ? "綠色是新增，橘色是刪除，行號各自對應原本的版本。" : "內容相同。"}`) : el("p", {}, "沒有更早的核准版本。"),
      item.changes.length ? programLines(item.changes) : ""),
    section("全文", el("p", {}, `由 AI 撰寫，只當文字顯示。看不見或會改變文字方向的字元寫成 \\u{…}${unseen ? `，這份有 ${unseen} 行，標紅線` : "，這份沒有"}。`), code),
  ];
}

DESK.first.reviews = "程式審核";
DESK.loaders.reviews = ({id, version}) => api(id ? `reviews/${encodeURIComponent(id)}/${encodeURIComponent(version)}` : "reviews");
DESK.drawers.reviews = (found, filter) => {
  if (filter.id) return drawReview(found);
  const count = (status) => found.reviews.filter((item) => item.status === status).length;
  const status = filter.status ?? "pending";
  const rows = found.reviews.filter((item) => status === "all" || item.status === status)
    .sort((a, b) => Boolean(b.held) - Boolean(a.held) || (status === "pending" ? new Date(a.added) - new Date(b.added) : new Date(b.time ?? 0) - new Date(a.time ?? 0)));
  const waiting = count("pending");
  const seen = found.seen ? `最後一次領工作 ${time(found.seen)}` : "還沒有來領過工作";
  return [
    heading("程式審核", waiting ? `有 ${waiting} 份待審` : "沒有待審的程式", filter, "由 AI 審核員核准或退回，後台只能撤銷"),
    el("dl", {className: "facts"},
      el("dt", {}, "審核"), el("dd", {className: found.opened && !found.on ? "warn" : ""}, found.on ? `打開中，${time(found.opened)} 打開。只有核准的程式能上場。` : found.opened ? "已由伺服器指令停止。待審的也能上場，退回和已撤銷的仍然不能。" : "還沒打開。結論會先記下來，不影響上場。"),
      el("dt", {}, "審核員"), el("dd", {className: found.working || !waiting ? "" : "warn"}, `${found.working ? "運作中" : "沒有在運作"}，${seen}`)),
    found.unsaved ? el("p", {className: "warn"}, "有審核結論沒有存檔成功。現在已經擋下，伺服器會一直重試；存好以前請不要重新啟動。") : "",
    found.on ? "" : el("div", {className: "toolbar"}, button(found.opened ? "重新打開審核" : "打開審核", () => openReviews(waiting))),
    el("div", {className: "toolbar"}, choice("狀態", "status", [["", `待審（${waiting}）`], ...["approved", "rejected", "revoked"].map((id) => [id, `${REVIEW_STATES[id]}（${count(id)}）`]), ["all", "全部"]], filter)),
    rows.length ? wide(["程式", "狀態", "時間", ""], rows.map((item) => [
      text(openReview(item), item.author ? "" : small(reviewOwner(item))),
      el("td", {className: "text wrap"}, el("div", {className: "tags"}, ...reviewTags(item)), reviewNote(item) ? small(reviewNote(item)) : ""),
      text(time(item.status === "pending" ? item.added : item.time), small(item.status === "pending" ? "上傳" : REVIEW_STATES[item.status])),
      el("td", {className: "act"}, el("div", {className: "group"}, ...reviewActions(item))),
    ])) : el("p", {className: "empty"}, "這裡沒有程式。"),
  ];
};
