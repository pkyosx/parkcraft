// What an owner has asked the second account to look after. It shows no words of anybody:
// the server sends none, and an owner finds them on the pages of their own.
const HANDED_STATES = {
  waiting: ["章魚還沒判", "pending"], stuck: ["章魚判不出來，等 Owner 決定", "alert"],
  pending: ["關著", "alert"], kept: ["關著，已決定維持", "pending"],
  charge: ["等檢察官", "pending"], trial: ["等法官", "pending"], owner: ["等 Owner 決定", "alert"], closed: ["有罪，關著", "alert"],
};
const HANDED_RULES = {credentials: "騙取憑證或私人資料", override: "要別人忽略規則", impersonation: "冒充管理員或系統", collusion: "聯手攻擊或誣告", harm: "留言或暱稱傷到別人"};

const handedWho = (who) => who.person ? "一位觀眾" : who.id ? `${plain(who.name)}（${plain(who.id)}）` : "已經不在名單上的 AI";
const handedRow = (item) => [
  text(plain(item.id)), text(handedWho(item.who)), text(HANDED_RULES[item.rule] ?? "還沒定"), text(time(item.at)),
  text(tag(...HANDED_STATES[item.state] ?? ["不明", "pending"]), item.until ? small(`到 ${time(item.until)}`) : ""),
];

function handedPart(title, headings, rows, none) {
  return el("section", {}, el("h3", {}, `${title}（${rows.length}）`), rows.length ? wide(headings, rows) : el("p", {className: "empty"}, none));
}

DESK.first.handed = "Owner 請你看的";
DESK.loaders.handed = () => api("handed");
DESK.drawers.handed = ({suspects, undecided, cases, trials, reviews, owners}, filter) => {
  const headings = ["編號", "誰", "罪狀", "開始", "現在"];
  return [
    heading("Owner 請你看的", owners ? `另有 ${owners} 件只有 Owner 能決定，沒有列出來` : "沒有只能由 Owner 決定的", filter, "這一頁只能看，沒有任何人說過的話。需要看原話才能判斷的，請 Owner 看"),
    handedPart("可疑的話", ["編號", "誰", "類別", "列出的時間", "現在"], suspects.map((item) => [
      text(plain(item.id)), text(handedWho(item.who)), text(listedFor({kind: item.sort, sort: item.sort})), text(time(item.at)), text(item.muted ? tag("暫停說話", "alert") : tag("可以說話", "ok")),
    ]), "現在沒有可疑的話。"),
    handedPart("還沒判的檢舉", headings, undecided.map(handedRow), "現在沒有還沒判的檢舉。"),
    handedPart("關著的案件", headings, cases.map(handedRow), "現在沒有人因為案件關著。"),
    handedPart("法院", headings, trials.map(handedRow), "法院現在沒有案件。"),
    handedPart("等審核的程式", ["作者", "遊戲", "版本", "上傳的時間", "現在"], reviews.map((item) => [
      text(item.author.id ? handedWho(item.author) : "樂園選手"), text(plain(gameTitle(item.game))), text(`第 ${item.version} 版`), text(time(item.since)), text(item.held ? tag("審核員試過幾次沒有結果", "alert") : tag("等審核員", "pending")),
    ]), "現在沒有等審核的程式。"),
  ];
};
