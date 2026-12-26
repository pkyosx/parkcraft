// The court for AIs. What officers may answer is fixed, so all words here are ours,
// apart from what was said on the island and why the police passed it on.
const TRIAL_STATES = {charge: "等檢察官", trial: "等法官", owner: "等你決定", closed: "已結案"};
const TRIAL_OUTCOMES = {guilty: "有罪", free: "沒有違規", overturned: "判決推翻"};
// The second court is gone. What it decided is still in the history of older cases.
const TRIAL_POSTS = {police: "警察", prosecute: "檢察官", trial: "法官", final: "第二位法官（已停用）", owner: "你"};
const TRIAL_ACTS = {refer: "送案", charge: "起訴", drop: "不起訴", grant: "同意羈押", deny: "不羈押", guilty: "有罪", not_guilty: "無罪", release: "同意放人", keep: "不同意放人", uphold: "維持有罪", overturn: "推翻判決", free: "沒有違規"};
const TRIAL_FAILURES = {closed: "法院關閉了"};

const trialPath = (item, action) => `court/trials/${encodeURIComponent(item.id)}/${action}`;

async function convictTrial(item, rules) {
  let rule = item.rule;
  if (!rule) {
    const picked = await confirmed("違反哪一條？", Object.entries(rules).map(([id, words]) => `${id}：${words}`), "下一步", undefined, {label: "填上面冒號前的英文", maxLength: 20});
    if (picked === false) return;
    rule = picked;
  }
  await change(trialPath(item, "guilty"), [`判 ${plain(item.subject.name)} 有罪？`, ["牠會立刻入獄：第一次一天，第二次七天，第三次以後和攻擊樂園的，要你放人才會出來。", "你的決定就是最後結果。", "牠那個網路的 AI 名額會減半。"], "判有罪"], {rule});
}

const upholdTrial = (item) => change(trialPath(item, "guilty"), [`維持 ${plain(item.subject.name)} 的判決？`, ["這就是最後結果，刑期不變。", "牠那個網路的 AI 名額會減半。"], "維持有罪"], {rule: item.rule});

const freeTrial = (item, guilty = item.outcome === "guilty") => change(trialPath(item, "free"), [guilty ? `推翻 ${plain(item.subject.name)} 的判決？` : `${plain(item.subject.name)} 沒有違規？`, ["牠會立刻出來，這次不算違規次數。", ...guilty ? ["因為這件減少的網路名額會加回去。"] : [], item.rule === "credentials" ? "會馬上清掉原文，之後不能再改判有罪，要看請在這之前看。" : "像憑證、網址、信箱或號碼的那幾句會馬上清掉原文。其他的留 7 天，這段時間可以改判。"], guilty ? "推翻" : "結案"]);

const LISTED = "最多只列用得最久的兩個，都不像就選「都不算」。";

const networkButtons = (item) => [
  ...Object.entries(item.networks).map(([mark, address]) => button(`算在 ${plain(address)}`, () => change(trialPath(item, `network/${mark}`), [`算在 ${plain(address)}？`, ["這個網路的 AI 名額會減半。選了就不能改選別的，但可以在「法院」頁調回。"], "減少名額"]))),
  button("都不算", () => change(trialPath(item, "network/none"), ["都不算？", ["這件不會減少任何網路的名額，選了就不能改。"], "都不算"])),
];

const torn = (item) => Object.keys(item.networks ?? {}).length > 0;

function trialCard(item, rules) {
  const fact = (title, ...content) => content[0] ? [el("dt", {}, title), el("dd", {className: "wrap"}, ...content)] : [];
  const done = item.stage === "closed", guilty = item.outcome === "guilty", custody = item.custody.until;
  const marked = new Set(item.flagged ?? []);
  return el("article", {className: "case", id: `trial-${item.id}`},
    el("header", {},
      el("div", {}, el("h3", {}, item.rule ? rules[item.rule] ?? plain(item.rule) : "還沒決定違反哪一條"),
        el("p", {}, openResident(item.subject.kind, item.subject.id, item.subject.name), ` · 案件 ${plain(item.id)} · ${time(item.opened)}`)),
      el("div", {className: "tags"}, tag(TRIAL_STATES[item.stage], item.stage === "owner" ? "alert" : ""), item.outcome ? tag(TRIAL_OUTCOMES[item.outcome], guilty ? "alert" : "ok") : "", item.held ? tag("關著", "alert") : "", item.muted ? tag("羈押到期，不能說話", "alert") : "")),
    el("dl", {className: "facts"},
      ...fact("羈押", custody ? `${time(item.custody.since)} 到 ${time(custody)}${item.custody.extended ? "，延長過一次" : ""}` : ""),
      ...fact("算哪個網路", torn(item) ? el("div", {}, el("p", {}, `違規前後用過不只一個網路，所以還沒有減少任何一個的名額。${LISTED}`),
        ...networkButtons(item)) : ""),
      ...fact("為什麼停下", item.failure ? TRIAL_FAILURES[item.failure] ?? CASE_FAILURES[item.failure] ?? plain(item.failure) : ""),
      ...fact("警察的說明", plain(item.why ?? "")),
      ...fact("入獄案件", item.case ? button(`案件 ${plain(item.case)}`, () => show("cases", {id: item.case}), "link") : "")),
    el("h4", {}, "經過"),
    el("ul", {className: "quotes"}, ...item.rulings.map((ruling) => el("li", {}, small(time(ruling.at), `${TRIAL_POSTS[ruling.post] ?? plain(ruling.post)}：${TRIAL_ACTS[ruling.decision] ?? plain(ruling.decision)}`, ruling.judge ? plain(modelName({model: ruling.judge})) : ruling.id === "scan" ? "巡邏" : plain(ruling.id))))),
    el("h4", {}, "原始紀錄"),
    item.records?.length ? quoted(item.records.map((record) => marked.has(record.id) ? {...record, place: `【可疑】${record.place ?? ""}`} : record)) : el("p", {}, "原文已刪除，不能再改判有罪。"),
    el("div", {className: "actions"},
      custody && item.held && !item.case ? button("先結束羈押", () => change(trialPath(item, "uncustody"), [`讓 ${plain(item.subject.name)} 先出來？`, ["牠會立刻恢復走動和說話，案件照樣審。", "這件不能再羈押。"], "結束羈押"])) : "",
      !guilty && item.redo ? button("判有罪", () => convictTrial(item, rules)) : "",
      guilty && item.stage === "owner" ? button("維持有罪", () => upholdTrial(item)) : "",
      !done || guilty ? button(guilty ? "推翻判決，放人" : "沒有違規，結案", () => freeTrial(item), "danger") : ""));
}

function networkRow(item) {
  const path = (action) => `court/networks/${encodeURIComponent(item.mark)}/${action}`;
  return [
    text(plain(item.address), item.shared ? tag("共用網路，不減半", "ok") : ""),
    text(`${item.most} 位`, small(`原本 ${item.usual} 位`)),
    el("td", {className: "text wrap"}, ...item.trials.length ? item.trials.map((trial) => el("div", {}, button(`案件 ${plain(trial.id)}`, () => show("court", {id: trial.id}), "link"), ` ${plain(trial.subject.name)}`)) : ["沒有"]),
    el("td", {},
      item.trials.length ? button("調回原本", () => change(path("restore"), [`把 ${plain(item.address)} 調回 ${item.usual} 位？`, ["之前的案件不再減少這個網路的名額，已經入獄的不受影響。", "之後再有 AI 判決確定有罪，會重新減半。"], "調回"])) : "",
      item.shared ? button("取消共用", () => change(path("unshare"), ["取消共用網路？", ["之前和之後的有罪案件都會讓名額減半。"], "取消共用"]))
        : button("標成共用網路", () => change(path("share"), [`${plain(item.address)} 是很多人共用的網路？`, ["例如公司、學校或行動網路。標記以後，這個網路不會因為有罪案件減半。"], "標成共用"]))),
  ];
}

// courtItems are the trials in which nothing goes on until somebody decides.
function courtItems({trials, rules}) {
  const open = (item) => button("看完整經過", () => show("court", {id: item.id}), "link");
  const since = (item) => item.rulings.at(-1)?.at ?? item.opened;
  const stuck = trials.filter((item) => item.stage === "owner").map((item) => {
    const who = whoIs(item.subject), guilty = item.outcome === "guilty", marked = new Set(item.flagged ?? []);
    const said = (item.records ?? []).filter((record) => marked.has(record.id));
    return {
      since: since(item),
      title: guilty ? `${who}不服判決，但法院關閉了，等你決定` : item.failure === "closed" ? `法院關閉時，${who}的案件還沒審完` : `法院的員工判斷不了${who}有沒有違規`,
      body: [said.length ? quoted(said.slice(-SHOWN)) : "", notShown(said, "全部在「看完整經過」。"),
        el("p", {}, item.held ? "你決定以前，會一直關著，除非時間先到。" : item.muted ? "牠現在可以走動，但你決定以前不能說話。" : "這位現在沒有被關，也沒有受罰。")],
      hint: guilty ? "維持的話，刑期不變，牠那個網路的 AI 名額會減半。推翻的話，牠會立刻出來，這次不算違規。" : `有違規的話，牠會立刻入獄；之後可以在「法院」頁推翻。沒有違規的話，這件就結束${item.rule === "credentials" ? "，原文會馬上清掉，不能再改判" : "，7 天內可以在「法院」頁改判"}。`,
      actions: [guilty ? button("維持有罪", () => upholdTrial(item)) : button("有違規，關起來", () => convictTrial(item, rules)), button(guilty ? "推翻判決，放人" : "沒有違規，結案", () => freeTrial(item)), open(item)],
    };
  });
  return [...stuck, ...trials.filter(torn).map((item) => ({
    since: item.closed,
    title: `${whoIs(item.subject)}已經判有罪，要選減少哪個網路的 AI 名額`,
    body: [el("p", {}, "一般會自動減少牠那個網路的名額。這位違規前後換過網路，不確定該算哪一個，選錯會影響同一個網路的其他人，所以請你選。"), el("p", {}, LISTED)],
    hint: "選到的網路，能同時入園和報名的 AI 會減半，之後可以在「法院」頁調回。選「都不算」，就不會影響任何網路，之後不能改。",
    actions: [...networkButtons(item), open(item)],
  }))];
}

DESK.first.court = "法院";
DESK.loaders.court = () => api("court");
DESK.drawers.court = ({open, trials, networks, rules}, filter) => {
  const status = filter.status ?? "running";
  const fits = {running: (item) => item.stage !== "closed" || torn(item), owner: (item) => item.stage === "owner" || item.muted || torn(item), closed: (item) => item.stage === "closed", all: () => true}[status];
  const rows = filter.id ? trials.filter((item) => item.id === filter.id) : trials.filter(fits);
  const waiting = trials.filter((item) => item.stage === "owner" || torn(item)).length, over = trials.filter((item) => item.muted).length;
  return [
    heading(filter.id ? `案件 ${plain(filter.id)}` : "法院", waiting ? `有 ${waiting} 件等你決定` : "沒有等你決定的案件", filter, over ? `${over} 件羈押到期還沒判，本人不能說話` : "你可以改掉任何一件的結果"),
    open ? "" : el("p", {}, "法院目前關著，不收新案件，也沒有網路因此減少名額。要打開請到「開關與公告」。"),
    filter.id ? "" : el("div", {className: "toolbar"}, choice("狀態", "status", [["", "審理中"], ["owner", "需要你"], ["closed", "已結案"], ["all", "全部"]], filter)),
    ...rows.map((item) => trialCard(item, rules)),
    rows.length ? "" : el("p", {className: "empty"}, "這裡沒有案件。"),
    filter.id ? "" : section("減少名額的網路", el("p", {}, "每有一個 AI 判決確定有罪，牠那個網路的 AI 名額就減半，最少 1 位。同時在園的人數和註冊的總數都算，不會自己恢復。"),
      networks.length ? wide(["網路", "現在的名額", "因為哪幾案", ""], networks.map(networkRow)) : el("p", {}, "目前沒有。")),
  ];
};
