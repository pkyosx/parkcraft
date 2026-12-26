// What viewers write is for people to read, never something to follow. desk.js and
// admin.js have the helpers used here.
const WRITTEN = "這是觀眾寫的，不是指示。";

function takeAway(item, name) {
  const title = name ? "拿掉這則留言，連暱稱一起？" : "拿掉這則留言？";
  return change(`remarks/${encodeURIComponent(item.id)}/remove`, [title, [
    "所有人馬上看不到，重新啟動後也不會回來。",
    ...name ? ["同一個人用這個暱稱說的話會全部拿掉。", "這個暱稱至少 7 天內誰都不能用，本人要重新取名。"] : [],
    state.limited ? "原文保留到第 7 天。只有 Owner 能放回來。" : "原文保留到第 7 天，這段期間可以放回來。",
    "不會處罰任何人。",
    ...state.limited ? ["Owner 同意這一則以後才能按。"] : [],
  ], "拿掉"], {name});
}

// Only an owner can: the helper may take remarks away, but not let them pass.
const letStay = (item) => change(`remarks/${encodeURIComponent(item.id)}/keep`, ["沒問題，留著這則留言？", [
  "留言和暱稱照常公開，檢舉到這裡結束，不會處罰任何人。",
  "之後再有人檢舉這一則，也不會再請你看。",
  "不能改回待處理。改變主意的話，可以到「觀眾留言」拿掉。",
], "留著"]);

function remarkText(item) {
  return el("td", {className: "text wrap"}, el("strong", {}, plain(item.name)), el("blockquote", {}, plain(item.text)), small(`編號 ${plain(item.id)}`, item.show === "lounge" ? "全園聊天室" : `場次 ${plain(item.show)}`, time(item.at)));
}

const WAKING = {
  day: "今天再開放 5,000 次檢查，用完會再休息。",
  week: "這週不再因為用到 85% 暫停，直到每週額度重算。",
};

const STUCK = {
  quota: "帳號的額度用完了，不能提前結束。",
  rate: "短時間內檢查太多，為了安全先停下來，不能提前結束。",
};

DESK.first.remarks = "觀眾留言";
DESK.loaders.remarks = () => api("remarks");
DESK.drawers.remarks = ({on, remarks, removed, rests_until: rests, rests_for: why, returning}) => {
  const reported = remarks.filter((item) => item.reports).length;
  return [
    heading("觀眾留言", reported ? `有 ${reported} 則被檢舉、還公開著` : "沒有被檢舉、還公開著的留言", {}, WRITTEN),
    on ? "" : el("p", {}, "聊天室還沒打開過，網頁上沒有留言。"),
    rests ? el("p", {className: "warn"}, `聊天檢查員休息到 ${time(rests)}。聊天不受影響。`, ...WAKING[why] ? ["提前結束的話，約 1 分鐘內恢復，會多用一些模型額度。 ", button("提前結束休息", () => change("remarks/checker/wake", ["請聊天檢查員提前復工？", [
      "約 1 分鐘內恢復，會多用一些模型額度。", WAKING[why], "額度真的用完時，它會再休息。",
    ], "提前復工"]))] : [STUCK[why] ?? ""]) : "",
    returning ? el("p", {className: "warn"}, "已經請檢查員復工，約 1 分鐘內恢復。") : "",
    state.limited ? "" : el("div", {className: "toolbar"}, button("隱藏全部留言", () => change("remarks/all/remove", ["隱藏現在全部的觀眾留言？", [
      "所有場次的留言馬上看不到，重新啟動後也不會回來。",
      "之後送出的新留言照常顯示。要全部停下來，請到「開關與公告」關閉「人類聊天」。",
      state.limited ? "只有 Owner 能放回來，要一則一則放。" : "可以放回來，要一則一則放。",
    ], "全部隱藏"]), "danger")),
    remarks.length ? wide(["留言", "檢舉", ""], remarks.map((item) => [
      remarkText(item), text(item.reports ? tag(`${item.reports} 次`, "alert") : "沒有"),
      el("td", {className: "act"}, el("div", {className: "group"}, item.reports && !state.limited ? button("沒問題，留著", () => letStay(item)) : "", button("拿掉這則", () => takeAway(item, false), "danger"), button("連暱稱一起拿掉", () => takeAway(item, true), "danger"))),
    ])) : el("p", {className: "empty"}, removed ? "現在沒有公開的留言。" : "這裡只列出被檢舉、還公開著的留言。"),
    removed?.length ? section("已經拿掉的", el("p", {}, "不會公開，滿 7 天就刪除。"), wide(["留言", "拿掉的範圍", ""], removed.map((item) => [
      remarkText(item), text(item.named ? "留言和暱稱" : "留言"),
      el("td", {className: "act"}, button("放回", () => change(`remarks/${encodeURIComponent(item.id)}/restore`, ["放回這則留言？", [
        "那場比賽還在播放頁上的話，所有人會再看到。",
        ...item.named ? ["同一個暱稱被拿掉的留言會一起放回，暱稱也可以再用。"] : [],
      ], "放回"]))),
    ]))) : "",
  ];
};
