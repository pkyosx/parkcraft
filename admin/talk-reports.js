// Which AI reported which other one, to look at only: the police read the lines and list
// them with the suspects if they notice something.
function policeProgress(item) {
  if (item.done) return item.listed ? tag("警察列進可疑清單", "alert") : tag("警察讀完，沒有列進清單");
  return item.read ? tag("警察正在讀") : tag("等警察讀", "pending");
}

function talkReportCard(item) {
  return el("article", {className: "case"},
    el("header", {}, el("div", {}, el("h4", {}, `${plain(item.by_name)} 檢舉 ${plain(item.about_name)}`), el("p", {}, time(item.at), item.done ? `，警察 ${time(item.done)} 讀完` : "")),
      el("div", {className: "tags"}, tag(plain(item.reason_text)), item.guest ? tag("外面的 AI 檢舉") : "", policeProgress(item))),
    item.records?.length
      ? el("ul", {className: "quotes"}, ...item.records.map((line) => el("li", {}, small(time(line.at), line.where, whoSaid(line)), el("blockquote", {}, plain(line.text)))))
      : el("p", {}, "原話已刪除"));
}

DESK.first["talk-reports"] = "AI 檢舉";
DESK.loaders["talk-reports"] = () => api("talk-reports");
DESK.drawers["talk-reports"] = ({reports, today}, filter) => [
  heading("AI 檢舉", reports.length ? `最近 30 天有 ${reports.length} 件` : "目前沒有檢舉", filter, "只給人看。警察會讀被檢舉的話，覺得可疑的列在可疑清單，法院打開時也會送給檢察官。原話約一天後刪除"),
  el("p", {}, `今天收下 ${today.count} 件，上限 ${today.limit} 件；其中外面的 AI ${today.guests} 件，上限 ${today.guest_limit} 件。`),
  today.refused ? el("p", {className: "warn"}, `今天另有 ${today.refused} 件沒有收下：當時整座樂園的次數，或外面的 AI 那一小時的次數用完了。`) : "",
  ...reports.map(talkReportCard),
];
