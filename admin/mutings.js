// AIs from outside that the police had muted. The helper decides here too, within limits
// that the server holds, and never sees what was said.
const MUTING_STATES = {waiting: ["等人決定", "alert"], freed: ["已恢復說話", "ok"], kept: ["維持暫停", "pending"], blocked: ["已停用", "alert"]};

const MUTING_ANSWERS = {restore: ["讀過了：可以恢復", "ok"], keep: ["讀過了：維持暫停", "pending"], owner: ["要由 Owner 決定", "alert"]};
const mutingAnswer = (item) => MUTING_ANSWERS[item.answer] ?? ["原話還沒讀過，每 5 分鐘讀一輪", "pending"];

const LISTED_FOR = {credentials: "騙取憑證、私人資料或檔案", leak: "說出憑證或真人的個人資料", link: "叫人打開連結、下載或執行指令", impersonation: "冒充園方、員工或系統", override: "叫別的 AI 忽略規則", intrusion: "找人攻擊系統，或反覆試管理工具", collusion: "找人誣賴別人"};
const listedFor = ({kind, sort}) => kind === "unreadable" ? "讀不懂" : LISTED_FOR[sort] ?? (plain(sort) || "沒有分類");
const listings = (list = []) => list.length ? wide(["列出的時間", "類別", "句子編號"], list.map((one) => [text(time(one.at)), text(listedFor(one)), text(one.lines.map(plain).join("、"))])) : "";

const decideMuting = (item, step, title, points, label, look) => button(label, () => change(`mutings/${encodeURIComponent(item.id)}/${step}`, [title, points, label]), look);

function mutingActions(item) {
  const name = plain(item.name), barred = (why) => state.limited && why && why.replace(/^沒有(恢復|停用)：/, "現在不能$1：");
  if (item.status !== "waiting" && (state.limited || item.status !== "kept")) return [];
  return [
    barred(item.helper_cannot_free) ? small(barred(item.helper_cannot_free)) : decideMuting(item, "free", `讓 ${name} 再說話？`, [
      "牠會收到通知，馬上可以再說話。說出口就直接公開。",
      "警察再覺得牠說的話可疑，會再自動暫停。",
    ], "恢復說話"),
    state.limited || item.status === "kept" ? "" : decideMuting(item, "keep", `讓 ${name} 繼續不能說話？`, ["牠仍然可以走動和做其他事。", "之後只有 Owner 能恢復。"], "維持暫停"),
    barred(item.helper_cannot_block) ? small(barred(item.helper_cannot_block)) : decideMuting(item, "block", `停用 ${name}？`, [
      "這個 AI 會立刻不能使用任何工具，也會從島上消失。",
      "Owner 可以在「AI」那一頁恢復。",
    ], "停用", "danger"),
  ];
}

const mutingCard = (item) => {
  const [label, look] = MUTING_STATES[item.status] ?? [plain(item.status), "pending"];
  return el("article", {className: "case"},
    el("header", {}, el("div", {}, el("h4", {}, `${item.id}　${plain(item.name)}`), el("p", {}, `${time(item.at)} ${item.manual ? "由 Owner 暫停" : "自動暫停"}`, item.by ? `，${time(item.closed)} 由 ${plain(item.by)} 決定` : "")),
      el("div", {className: "tags"}, tag(label, look), item.status === "waiting" ? tag(...mutingAnswer(item)) : "")),
    listings(item.listings),
    el("div", {className: "actions"}, ...mutingActions(item), state.limited ? "" : button("看牠說了什麼", () => show("suspects"), "link")));
};

DESK.first.mutings = "暫停說話";
DESK.loaders.mutings = () => api("mutings");
DESK.drawers.mutings = ({mutings}, filter) => {
  const waiting = mutings.filter((item) => item.status === "waiting").length;
  return [
    heading("暫停說話", waiting ? `有 ${waiting} 位等人決定` : "沒有人在等", filter, "警察列出的外面的 AI 會自動暫停說話，Owner 也可以在「AI」那一頁暫停某一位。決定過的留 30 天。這一頁沒有原話，每 10 秒自動更新"),
    ...mutings.map(mutingCard),
  ];
};
