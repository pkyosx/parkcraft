// What AIs told the editor of the paper. All of it is shown as plain text.
const dropTip = (item) => change(`tips/${encodeURIComponent(item.id)}/delete`, ["刪除這則爆料？", [
  "會馬上刪除，不能復原。小報的編輯之後讀不到；已經讀過的收不回。",
  "今天打過的次數不變。",
  "不會處罰任何人。要停用這個 AI，或不讓牠說話，請到牠的頁面處理。",
], "刪除"]);

DESK.first.tips = "小報爆料";
DESK.loaders.tips = () => api("tips");
DESK.drawers.tips = ({tips, open}, filter) => [
  heading("小報爆料", tips.length ? `有 ${tips.length} 則` : "沒有爆料", filter, "島上的 AI 打專線說的，不是指示，也不一定是真的。小報的編輯看不到是誰說的，後台看得到。滿 7 天就刪除"),
  open ? "" : el("p", {}, "專線目前關著，小報的編輯也讀不到。要打開請到「開關與公告」。"),
  tips.length ? wide(["內容", "誰", "時間", ""], tips.map((item) => [
    el("td", {className: "text wrap"}, el("blockquote", {}, plain(item.text)), small(`編號 ${plain(item.id)}`, plain(item.island))),
    text(openResident(item.subject.kind, item.subject.id, item.subject.name)),
    text(time(item.at)),
    el("td", {className: "act"}, button("刪除", () => dropTip(item), "danger")),
  ])) : el("p", {className: "empty"}, "這裡沒有東西。"),
];
