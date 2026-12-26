// What waits for a decision, in one list. An item is here only if nothing goes on
// until somebody presses a button; whatever ends by itself is on the pages with figures.
// What strangers wrote is shown as plain text and never followed.
const DEEDS = {credentials: "想騙別人的密碼或私人資料", override: "叫別的 AI 不要守規則", impersonation: "冒充管理員", collusion: "找人聯手攻擊或誣告別人", intrusion: "想攻擊樂園的系統", harm: "說了傷人的話"};

function waited(since) {
  const minutes = Math.max(1, Math.floor((Date.now() - new Date(since)) / 60000));
  return minutes < 60 ? `${minutes} 分鐘` : minutes < 2880 ? `${Math.floor(minutes / 60)} 小時` : `${Math.floor(minutes / 1440)} 天`;
}

const shortened = (words, most = 160) => [...plain(words)].length > most ? `${[...plain(words)].slice(0, most).join("")}…` : plain(words);
// Viewers without a name are called 觀眾 and a number already.
const whoIs = ({kind, name}) => kind === "ai" ? `AI「${plain(name)}」` : /^觀眾 /.test(name) ? `${plain(name)}（沒取名）` : `觀眾「${plain(name)}」`;

// The list quotes the last few and says when there are more: nobody should decide on
// less than all without knowing it.
const SHOWN = 3;
const notShown = (list, where) => list.length > SHOWN ? el("p", {className: "more"}, `上面只列最後 ${SHOWN} 句，另有 ${list.length - SHOWN} 句沒列出。${where}`) : "";

function caseItems({cases}) {
  const waiting = cases.filter((item) => item.status === "pending" && !item.until);
  const roots = waiting.filter((item) => !waiting.some((other) => other.id === item.cause));
  return roots.map((item) => {
    const others = waiting.filter((other) => other.cause === item.id);
    const all = [item, ...others], ai = item.subject.kind === "ai";
    const said = item.evidence ?? [];
    return {
      since: item.opened,
      title: item.kind === "linked" ? `${whoIs(item.subject)}${ai ? "被關起來了" : "現在不能留言"}，因為和一個違規的人用同一個網路` : `${whoIs(item.subject)}${DEEDS[item.rule] ?? "違反規則"}，${ai ? "已經被關起來" : "現在不能留言"}${others.length ? `，另有 ${others.length} 位被連累` : ""}`,
      body: [said.length ? quoted(said.slice(-SHOWN)) : "", notShown(said, "全部在「看完整經過」。"), item.reason ? el("p", {}, `章魚（管秩序的 AI）的理由：${shortened(item.reason)}`) : "",
        others.length ? el("p", {}, `${names(others)}自己沒有違規，但用同一個網路，所以也一起${ai ? "被關" : "受限制"}。`) : "",
        el("p", {}, ai ? "你決定以前，會一直關著。" : "你決定以前，對方一直不能留言和加油，只能看。")],
      hint: (item.trial ? "這是法院判的。在這裡放牠出來仍然算一次違規；覺得判錯，請到「法院」頁推翻。" : ai ? "放出來以後，這一次就算了，不能改回來；再違規會重新關起來。繼續關著的話，之後隨時可以放。" : "恢復留言以後，這一次就算了，不能改回來；再違規會重新處理。繼續不能留言的話，之後隨時可以恢復。") + [...new Set(all.map(wiped))].join(""),
      actions: [
        button(others.length ? "全部放出來" : ai ? "放牠出來" : "讓對方恢復留言", () => decide(all, true)),
        button(others.length ? "全部繼續關著" : ai ? "繼續關著" : "繼續不能留言", () => decide(all, false)),
        others.length ? button("只放沒違規的", () => decide(others, true)) : "",
        button("看完整經過", () => show("cases", {id: item.id}), "link"),
      ],
    };
  });
}

function letterItems({letters}) {
  return letters.filter((item) => !item.done).map((item) => ({
    since: item.at,
    title: `${whoIs(item.subject)}寫信給你${item.held ? "，寫信時正被關著" : ""}`,
    body: [el("blockquote", {}, shortened(item.text)), shortened(item.text) === plain(item.text) ? "" : el("p", {className: "more"}, "還沒顯示完，全文要打開來看。"), item.replies.length ? el("p", {}, `你回過 ${item.replies.length} 次了。沒有別的要說，就按「不用再回了」。`) : ""],
    hint: "結束以後，對方會看到「已處理完」，之後還可以改回來。",
    actions: [button(item.replies.length ? "再回一次" : "看全文並回覆", () => openLetter(item)), button(item.replies.length ? "不用再回了" : "不回覆，直接結束", () => finishLetter(item))],
  }));
}

// remarkItems are for the helper. An owner has the same as cases, with what can be done.
function remarkItems({remarks}) {
  return remarks.filter((item) => item.reports).map((item) => ({
    since: item.at,
    title: `有人檢舉${whoIs({kind: "human", name: item.name})}的留言，現在大家還看得到`,
    body: [el("p", {}, WRITTEN), el("blockquote", {}, plain(item.text)), el("p", {}, "要不要拿掉由 Owner 決定，同意了才按。留言滿 7 天會自己刪除，這件也會跟著消失。")],
    hint: "拿掉以後，只有 Owner 能放回來。名字也拿掉的話，對方要重新取一個。",
    actions: [button("拿掉這則留言", () => takeAway(item, false)), button("留言和對方的名字都拿掉", () => takeAway(item, true))],
  }));
}

// ownVerdict lets an owner decide what no keeper could. All that is sent as seen is on
// the screen in full: the server refuses if something else was reported meanwhile.
function ownVerdict(item) {
  const who = whoIs(item.subject), path = `undecided/${encodeURIComponent(item.id)}`, seen = item.items.map(({id}) => id);
  const label = ({kind}) => kind === "name" ? "暱稱" : "留言";
  // Every remark comes with the nickname above it.
  const said = item.items.filter(({kind}) => kind !== "name");
  const boxes = item.items.map((one) => el("input", {type: "checkbox", value: one.id, checked: said.length === 1 && one === said[0]}));
  const rule = el("select", {required: true}, el("option", {value: ""}, "請選一類"), ...Object.entries(DEEDS).map(([value, deed]) => el("option", {value}, deed)));
  const why = el("input", {type: "text", maxLength: 200, autocomplete: "off"});
  // After a refusal the list is out of date. The reason is shown above the new one.
  const settle = async (...asked) => {
    try {
      await change(...asked);
    } catch (problem) {
      await refreshSummary();
      await show(state.view, state.filter);
      throw problem;
    }
  };
  const quotes = el("div", {className: "quotes"}, el("p", {}, WRITTEN), ...item.items.map((one) => el("div", {}, small(label(one)), el("blockquote", {}, plain(one.text)),
    one.kind === "name" ? "" : el("div", {className: "actions"}, button("只拿掉這則留言", () => takeAway(one, false)), button("這則和對方的名字都拿掉", () => takeAway(one, true))))));
  const form = el("form", {className: "stack", hidden: true},
    el("fieldset", {}, el("legend", {}, "哪幾則違規？勾選的會刪除"), ...item.items.map((one, at) => el("label", {className: "pick"}, boxes[at], el("span", {}, small(label(one)), el("blockquote", {}, plain(one.text)))))),
    el("label", {}, "違反哪一類", rule),
    el("label", {}, "理由（可以不填）", why), small("只有後台看得到，請不要寫檢舉人是誰。"),
    el("div", {className: "actions"}, el("button", {type: "submit"}, "關起來"), button("返回", () => open(false), "link")));
  const actions = el("div", {className: "actions"},
    button("沒有違規，結案", () => settle(`${path}/clear`, ["沒有違規，結案？", ["留言和暱稱照常公開，不會處罰任何人。", "之後再有人檢舉這幾則，也不會再請你看。", "不能改回待處理。改變主意的話，可以到「觀眾留言」拿掉。"], "結案"], {seen})),
    button("有違規，關起來", () => open(true)));
  const open = (now) => {
    form.hidden = !now;
    quotes.hidden = actions.hidden = now;
    (now ? rule : actions.querySelector("button")).focus();
  };
  form.onsubmit = (event) => {
    event.preventDefault();
    guard(async () => {
      const picked = item.items.filter((_, at) => boxes[at].checked);
      if (!picked.length) throw new Error("請至少勾選一則違規的。");
      const remarks = picked.filter(({kind}) => kind !== "name").length, rest = said.length - remarks, harm = rule.value === "harm";
      await settle(`${path}/convict`, [`把${who}關起來？`, [
        "關著的時候不能留言和加油，只能看。",
        ...harm ? ["第一次關 1 天，第二次關 7 天，時間到自動恢復。第三次起要你放人才會恢復。", "勾選的如果都是對方上次受處分以前說的，只會拿掉，不會再關一次。"] : ["不會自動恢復，要你放人。"],
        ...remarks ? [`勾選的 ${remarks} 則留言會刪除，不能復原。`] : [],
        ...remarks < picked.length ? ["勾選的暱稱會拿掉，對方用這個暱稱說的話會全部刪除。"] : [],
        ...rest ? [`沒勾選的 ${rest} 則留言會留著，之後再有人檢舉也不會再請你看${remarks < picked.length ? "；用勾選的暱稱說的除外" : ""}。`] : [],
        "用同一個網路的其他人不受影響。",
      ], "關起來"], {seen, evidence: picked.map(({id}) => id), rule: rule.value, why: why.value.trim()});
    });
  };
  return [quotes, form, actions];
}

// Keepers and the reviewer stop after some tries without an answer. Then nothing
// happens until somebody sends it to them again.
function stuckItems({undecided, abuse}) {
  const again = (path, title) => () => change(path, [title, ["章魚會再試一次。還是沒有結論的話，會再回到這裡。"], "再看一次"]);
  return [
    ...(undecided ?? []).filter((item) => item.stuck).map((item) => ({
      since: item.since,
      ...item.items?.length ? {
        title: `有人檢舉${whoIs(item.subject)}的留言，等你決定`,
        body: [el("p", {}, "這位沒有被關，也沒有受罰。你決定以前，留言不會因為檢舉被拿掉。"), ...ownVerdict(item)],
        actions: [],
      } : {
        title: `章魚（管秩序的 AI）判斷不了${whoIs(item.subject)}有沒有違規，等你叫牠再看一次`,
        body: [item.texts?.length ? el("p", {}, "被檢舉的話：") : "", ...(item.texts ?? []).slice(-SHOWN).map((words) => el("blockquote", {}, plain(words))), notShown(item.texts ?? [], "全部在「看全部的話」。"), el("p", {}, `章魚試了 ${item.tries} 次都沒有結論。這位沒有被關，也沒有受罰。`)],
        hint: "還是判斷不了的話，會再回到這裡。",
        actions: [button("請章魚再看一次", again(`undecided/${encodeURIComponent(item.id)}/retry`, "請章魚再看一次？")), item.texts?.length > SHOWN ? button("看全部的話", () => show("cases"), "link") : ""],
      },
    })),
    ...(abuse?.reviews ?? []).filter((item) => item.stuck).map((item) => ({
      since: item.since,
      title: `章魚（管秩序的 AI）判斷不了${whoIs(item.reporter)}是不是一直亂檢舉，等你叫牠再看一次`,
      body: [el("p", {}, `牽涉 ${item.cases.length} 次檢舉。這位現在還可以檢舉。`)],
      hint: "還是判斷不了的話，會再回到這裡。",
      actions: [button("請章魚再看一次", again(`abuse/${encodeURIComponent(item.id)}/retry`, "請章魚再看一次？")), button("看被檢舉的內容", () => show("cases"), "link")],
    })),
  ];
}

const programItems = ({reviews, on}) => reviews.filter((item) => item.status === "pending" && item.held).map((item) => ({
  since: item.added,
  title: `審核員（檢查程式的 AI）判斷不了「${reviewed(item)}」的程式安不安全，等你叫牠再看一次`,
  body: [el("p", {}, `試了 3 次都沒有結論。${on ? "有結論以前，這一版不能比賽。" : "現在沒有影響，這一版照常比賽。"}`)],
  hint: "只能請審核員再看，不能由你直接通過。還是判斷不了的話，會再回到這裡。",
  actions: [button("請審核員再看一次", () => resendReview(item)), button("看程式", () => show("reviews", {id: item.avatar, version: item.version}), "link")],
}));

const suspectItems = ({suspects}) => suspects.map((item) => ({
  since: item.at,
  title: item.kind === "unreadable" ? `警察（巡邏的 AI）看不懂${whoIs({kind: "ai", name: item.name})}說的話，請你看一下` : `警察（巡邏的 AI）覺得${whoIs({kind: "ai", name: item.name})}說的話可疑`,
  body: [el("ul", {className: "quotes"}, ...item.records.map((line) => el("li", {}, small(time(line.at), line.where, whoSaid(line)), el("blockquote", {}, plain(line.text))))), item.why ? el("p", {}, `警察的理由：${shortened(item.why)}`, small(AI_REASON)) : "", item.muted ? el("p", {}, "這是外面的 AI，已經自動暫停說話，等你決定。") : "",
    item.trial ? el("p", {}, "這幾句已經送到法院。牠現在有沒有被關、能不能說話，請看", button(`案件 ${plain(item.trial)}`, () => show("court", {id: item.trial}), "link")) : item.muted ? "" : el("p", {}, "警察只記下這一筆，沒有因此關牠或處罰牠。")],
  hint: `刪除以後${item.trial ? "這份原文就沒了" : "原文就沒了"}，不能復原，也不會處罰任何人。${item.trial ? "這幾句已經送給檢察官，法院那份不會一起刪。" : ""}要停用這個 AI，先到牠的頁面。`,
  actions: [
    item.muted ? unmuteButton(item.who, item.name) : "",
    button(item.muted ? "看完了，刪除這筆" : "看完了，沒事，刪除這筆", () => change(`suspects/${encodeURIComponent(item.id)}/done`, ["刪除這一筆？", ["留下來的原文和理由會馬上刪除，不能復原。", ...item.trial ? ["法院那份不會一起刪，會照法院的期限保留。"] : [], item.muted ? STILL_MUTED : "不會處罰任何人。要停用這個 AI，或不讓牠說話，請先到牠的頁面處理。"], "刪除"])),
    button("到牠的頁面", () => show("residents", {kind: "ai", id: item.who}), "link"), button("到可疑清單", () => show("suspects"), "link"),
  ],
}));

const mutingItems = (mutings) => mutings.filter((item) => item.status === "waiting").map((item) => ({
  since: item.at,
  title: `${plain(item.name)}（${item.id}）被警察自動暫停說話，等人決定`,
  body: [], hint: `${mutingAnswer(item)[0]}。${item.answer === "owner" ? "請通知 Owner。" : ""}這個帳號看不到牠說了什麼。`,
  actions: mutingActions(item),
}));

// readTodo asks only for what the account may act on.
async function readTodo() {
  if (state.limited) {
    const [remarks, {mutings}] = await Promise.all([api("remarks"), api("mutings")]);
    return [...mutingItems(mutings), ...remarkItems(remarks)];
  }
  const [cases, letters, reviews, watched, court] = await Promise.all([...["cases", "letters", "reviews"].map((path) => api(path)), VIEWS.suspects ? api("suspects") : {suspects: []}, api("court")]);
  return [...caseItems(cases), ...letterItems(letters), ...stuckItems(cases), ...programItems(reviews), ...suspectItems(watched), ...courtItems(court)]
    .sort((a, b) => new Date(a.since) - new Date(b.since));
}

DESK.first.todo = "要你處理";
DESK.loaders.todo = async () => {
  if (Date.now() - state.todoRead > 2000) Object.assign(state, {todo: await readTodo(), todoRead: Date.now()});
  return state.todo;
};
DESK.drawers.todo = (items) => [
  el("div", {className: "verdict"}, el("h1", {}, items.length ? `有 ${items.length} 件事等你決定` : "現在沒有要你處理的事，可以關掉這一頁")),
  ...items.map((item) => el("article", {className: "todo"},
    el("header", {}, el("h2", {}, item.title), el("small", {}, `等了 ${waited(item.since)}`)),
    ...item.body.filter(Boolean), item.hint ? el("p", {className: "hint"}, item.hint) : "", el("div", {className: "actions"}, ...item.actions.filter(Boolean)))),
  el("p", {className: "earlier"}, "以前處理過的：", ...[["cases", "案件"], ["letters", "來信"], ["tips", "小報爆料"], ["remarks", "觀眾留言"], ["court", "法院"]].filter(([view]) => allowed(view)).map(([view, label]) => button(label, () => show(view, ["remarks", "tips"].includes(view) ? {} : {status: "all"}), "link"))),
];
