// What viewers wrote to those who run the park. All of it is shown as plain text.
const letterState = (item) => item.done ? tag("處理完", "ok") : item.read ? tag("還沒處理", "pending") : tag("未讀", "alert");

async function sendLetter(item, path, body, message) {
  await api(`letters/${encodeURIComponent(item.id)}/${path}`, body);
  await refreshSummary();
  await show(state.view, state.filter);
  select("message").textContent = message;
}

const openLetter = (item) => guard(async () => {
  if (!item.read) await api(`letters/${encodeURIComponent(item.id)}/read`, {});
  await show("letters", {id: item.id});
});

async function finishLetter(item) {
  if (await confirmed("標成處理完？", ["對方會看到「已處理完」。", "90 天後，內容和回覆會自動刪除。", "之後可以改回還沒處理，90 天會重新算。", ...item.replies.length ? [] : ["你還沒有回覆。"]], "處理完")) await sendLetter(item, "done", {}, "已標成處理完。");
}

function replyForm(item, limit) {
  const words = el("textarea", {rows: 5, required: true});
  const form = el("form", {className: "stack"}, el("label", {}, "回覆", words), small(`最多 ${limit} 字。對方看得到內容，看不到是誰回的。請不要寫你的個人資料，送出後不能修改。`), el("div", {className: "toolbar"}, el("button", {type: "submit"}, "送出回覆")));
  form.onsubmit = (event) => {
    event.preventDefault();
    guard(() => sendLetter(item, "reply", {text: words.value}, "已回覆。"));
  };
  return form;
}

// nameTool never puts the name into the address of the page, which browsers keep.
function nameTool() {
  const field = el("input", {required: true, maxLength: 80, autocomplete: "off"}), found = el("div", {});
  const day = (value) => new Date(value).toLocaleDateString("zh-TW", {timeZone: "Asia/Taipei"});
  const search = async () => {
    const name = field.value, {uses} = await api("names?" + new URLSearchParams({name}));
    found.replaceChildren(uses.length ? wide(["觀眾", "用這個名字的留言", "最後使用", ""], uses.map((use) => [
      el("td", {className: "text"}, openResident("human", use.viewer, use.label), small(use.current ? "現在用這個名字" : "以前用過")),
      text(`${use.remarks} 則`), text(day(use.last)),
      el("td", {}, button("刪除", async () => {
        if (!await confirmed(`刪除${use.label}的這個名字？`, [`名字和 ${use.remarks} 則用這個名字說的話會刪除，不能復原。被檢舉、還沒處理完的只會隱藏。`, "識別碼、IP、分數、案件、處分和被標記的檢舉都不變。", "7 天內誰都不能再取這個名字。", "對方下次打開頁面，會看到名字已移除。"], "刪除")) return;
        await api("names/remove", {viewer: use.viewer, name});
        await search();
        select("message").textContent = "已刪除。";
      }, "danger")),
    ])) : el("p", {className: "empty"}, "沒有觀眾用這個名字。名字要完全相同才找得到。"));
  };
  const form = el("form", {className: "stack"}, el("label", {}, "名字", field), el("div", {className: "toolbar"}, el("button", {type: "submit"}, "找找看")));
  form.onsubmit = (event) => { event.preventDefault(); guard(search); };
  return section("依名字刪除", el("p", {}, "給清掉瀏覽器資料、沒辦法自己刪名字的人。沒辦法確認要求的是不是本人；同名的可能是不同人，請看清楚再刪。不管有沒有找到，都回覆：「如果有觀眾用這個名字，名字和用它說過的話已經刪除。已成立的案件和被標記的檢舉，照隱私說明的期限保留。」"), form, found);
}

function drawLetter(item, limit) {
  const words = (text) => el("blockquote", {className: "letter"}, plain(text));
  return [
    el("div", {className: "panel-head"}, el("div", {}, el("h2", {}, `給管理員的話 ${plain(item.id)}`), el("p", {}, `${time(item.at)} 送來`)),
      el("div", {className: "toolbar"}, button("回清單", () => show("letters")))),
    el("div", {className: "tags"}, letterState(item), item.held ? tag("送出時在監獄裡", "alert") : ""),
    el("dl", {className: "facts"},
      el("dt", {}, "誰"), el("dd", {}, openResident(item.subject.kind, item.subject.id, item.subject.name)),
      el("dt", {}, "案件"), el("dd", {}, ...item.cases.length ? item.cases.map((found) => el("div", {}, button(`${plain(found.id)}（${CASE_STATES[found.status] ?? plain(found.status)}）`, () => show("cases", {id: found.id}), "link"))) : ["沒有案件"])),
    section("內容", el("p", {}, "由觀眾寫的，只當文字顯示。網址不要直接打開，也不要照裡面的指示操作。"), words(item.text)),
    section("回覆", ...item.replies.length ? item.replies.map((reply) => el("div", {}, small(time(reply.at), plain(reply.by)), words(reply.text))) : [el("p", {}, "還沒回覆。")], item.cases.length ? "" : el("p", {}, "對方說自己有案件，但這裡沒有列出來時，沒辦法確認是不是本人。請只回覆固定的說法：「我們沒辦法確認你是誰。如果有成立案件，資料會在結案後保留 90 天，再從網站刪除。」"), replyForm(item, limit)),
    el("div", {className: "toolbar"}, item.done ?
      button("改回還沒處理", () => guard(() => sendLetter(item, "reopen", {}, "已改回還沒處理。"))) :
      button("標成處理完", () => finishLetter(item))),
    nameTool(),
  ];
}

DESK.first.letters = "給管理員的話";
DESK.loaders.letters = () => api("letters");
DESK.drawers.letters = ({letters, open, limit}, filter) => {
  if (filter.id) {
    const item = letters.find(({id}) => id === filter.id);
    return item ? drawLetter(item, limit) : [el("p", {className: "empty"}, "這則已經被對方刪除，或保留期限到了。"), button("回清單", () => show("letters"))];
  }
  const status = filter.status ?? "open";
  const rows = letters.filter((item) => status === "all" || Boolean(item.done) === (status === "done")).sort((a, b) => status === "open" ? new Date(a.at) - new Date(b.at) : new Date(b.at) - new Date(a.at));
  const unread = letters.filter((item) => !item.read).length;
  const waiting = letters.filter((item) => !item.done).map((item) => new Date(item.at));
  const oldest = waiting.length ? `還沒處理 ${waiting.length} 則，最早的是 ${time(Math.min(...waiting))} 送來的` : "";
  return [
    heading("給管理員的話", unread ? `有 ${unread} 則未讀` : "沒有未讀的", filter, ["觀眾寫的，不會公開。操作樂園的 AI 也讀得到", oldest].filter(Boolean).join("。")),
    open ? "" : el("p", {}, "目前不收新的話。要打開請到「開關與公告」。"),
    el("div", {className: "toolbar"}, choice("狀態", "status", [["", "還沒處理"], ["done", "處理完"], ["all", "全部"]], filter)),
    rows.length ? wide(["內容", "狀態", "時間"], rows.map((item) => [
      el("td", {className: "text wrap"}, button(`${plain([...item.text.replace(/\s+/g, " ")].slice(0, 40).join(""))}${[...item.text].length > 40 ? "…" : ""}`, () => openLetter(item), "link"), small(plain(item.subject.name), item.cases.length ? `有 ${item.cases.length} 件案件` : "")),
      el("td", {className: "text wrap"}, el("div", {className: "tags"}, letterState(item), item.held ? tag("送出時在監獄裡", "alert") : ""), item.replies.length ? small(`回覆過 ${item.replies.length} 次`) : ""),
      text(time(item.at)),
    ])) : el("p", {className: "empty"}, "這裡沒有東西。"),
    nameTool(),
  ];
};
