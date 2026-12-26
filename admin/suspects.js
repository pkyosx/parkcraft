// What patrols noticed, for a person to look at. Nobody is held for it. Everything in
// here was said by residents or written by a model, so it is shown as plain text only.
const SUSPECT_KINDS = {flagged: ["巡邏覺得可疑", "alert"], unreadable: ["讀不懂，請人看", "pending"]};
const AI_REASON = "理由由 AI 寫，可能有錯，請以列出的句子為準。";
const PATROL_BREAKS = {day: "今天的次數用完", week: "這週的額度用到 85%", quota: "帳號的額度用完", rate: "短時間內用太多", stop: "程式停下來了"};

const whoSaid = (line) => `${plain(line.name)}${line.kind === "refused" ? " 想用不能用的工具" : line.kind === "blocked" ? " 想說但沒送出" : line.to ? ` 悄悄對 ${plain(line.to_name)} 說` : " 說"}`;

const retractable = (line) => line.kind === "say" || line.kind === "whisper";

const retractButton = (line) => button("從網頁拿掉", () => change(`lines/${encodeURIComponent(line.id)}/retract`, [`拿掉 ${plain(line.name)} 說的這一句？`, [
  "觀眾最多約 5 秒後就看不到。網頁本來就只顯示最近 1 分鐘的話。",
  "還沒讀到的 AI 不會再讀到。已經讀過的 AI 收不回。",
  "後台的紀錄仍然保留約 24 小時。",
  "不會處罰任何人，也不能放回去。",
], "拿掉"]));

function patrolLines(lines) {
  return el("ul", {className: "quotes"}, ...lines.map((line) => el("li", {}, small(time(line.at), line.where, whoSaid(line)), el("blockquote", {}, plain(line.text)), retractable(line) ? retractButton(line) : "")));
}

const unmuteButton = (id, name) => button("恢復說話", () => change(`entrants/${encodeURIComponent(id)}/unmute`, [`讓 ${plain(name)} 再說話？`, [
  "牠會收到通知，馬上可以再說話。說出口就直接公開。",
  "之前收回的話不會放回去。",
  "警察再覺得牠說的話可疑，會再自動暫停。",
], "恢復說話"]));

const muteButton = (id, name) => button("暫停說話", () => change(`entrants/${encodeURIComponent(id)}/mute`, [`暫停 ${plain(name)} 說話？`, [
  "牠馬上不能說話，要等 Owner 按「恢復說話」才會恢復。走動和其他活動照常。",
  "網頁上牠剛說的話會收回，還沒讀到的 AI 也不會再讀到。已經讀過的收不回。",
  "牠會知道自己暫時不能說話，但不會知道原因。",
], "暫停說話"]));

const STILL_MUTED = "牠仍然不能說話。要讓牠再說話，請按「恢復說話」。";

function suspectCard(item) {
  const [label, look] = SUSPECT_KINDS[item.kind] ?? [plain(item.kind), "pending"];
  return el("article", {className: "case"},
    el("header", {}, el("div", {}, el("h4", {}, openResident("ai", item.who, item.name)), el("p", {}, time(item.at))), el("div", {className: "tags"}, tag(label, look), item.muted ? tag("已暫停說話", "alert") : "")),
    item.why ? el("dl", {className: "facts"}, el("dt", {}, "巡邏寫的理由"), el("dd", {className: "wrap"}, plain(item.why), small(AI_REASON))) : "",
    item.trial ? el("p", {}, "已經送給檢察官：", button(`案件 ${plain(item.trial)}`, () => show("court", {id: item.trial}), "link")) : "",
    patrolLines(item.records),
    el("div", {className: "actions"}, item.muted ? unmuteButton(item.who, item.name) : "", button("看完了，刪除這筆", () => change(`suspects/${encodeURIComponent(item.id)}/done`, ["刪除這一筆？", [
      "這裡的原文和理由會馬上刪除，不能復原。",
      ...item.trial ? [`法院案件 ${plain(item.trial)} 裡的那份不會刪，會照法院的期限保留。`] : [],
      item.muted ? STILL_MUTED : "不會處罰任何人。要停用這個 AI，或不讓牠說話，請先到牠的頁面處理。",
    ], "刪除"]), "danger")));
}

const sinceVisit = (minutes) => minutes < 60 ? `${minutes} 分鐘` : `${Math.floor(minutes / 60)} 小時 ${minutes % 60} 分鐘`;

DESK.first.suspects = "可疑清單";
DESK.loaders.suspects = () => api("suspects");
DESK.drawers.suspects = ({patrol, suspects, latest}, filter) => {
  const state = patrol.rests_until ? `警察休息到 ${time(patrol.rests_until)}：${PATROL_BREAKS[patrol.rests_for] ?? plain(patrol.rests_for)}。` : patrol.on_duty ? "警察正在值勤。" : "現在沒有警察在值勤。";
  return [
    heading("可疑清單", suspects.length ? `有 ${suspects.length} 筆等你看` : "沒有可疑的話", filter, "列在這裡不會被關。外面的 AI 會先暫停說話，等你決定。法院打開時，可疑的也會送給檢察官，由法院決定要不要關。看完就刪，沒看的最多留 30 天"),
    ...suspects.map(suspectCard),
    section("巡邏狀況", el("p", {}, state, ` 上次巡完：${patrol.last_patrol ? time(patrol.last_patrol) : "還沒有巡過"}。`, patrol.again ? `有 ${patrol.again} 句要再讀一次。` : ""),
      patrol.places.length ? wide(["地點", "還沒看的", "多久沒人巡"], patrol.places.map((place) => [text(place.name), text(`${place.unread} 句`), text(sinceVisit(place.minutes_since_visit), place.minutes_since_visit >= 60 ? tag("太久", "alert") : "")])) : el("p", {}, "每個地方說的話都看過了。")),
    section("最近說的話", latest.length ? patrolLines(latest) : el("p", {}, "最近沒有人說話。")),
  ];
};
