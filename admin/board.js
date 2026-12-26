// What the park has and what is being made, for everybody to read.
function boardForm(found, item, part) {
  const where = el("select", {}, ...found.sections.map((one) => new Option(one.title, one.id, false, one.id === (part ?? "making"))));
  const title = el("input", {type: "text", required: true, maxLength: found.title_length, value: item?.title ?? ""});
  const when = el("input", {type: "text", maxLength: found.when_length, value: item?.when ?? ""});
  const words = el("input", {type: "text", required: true, maxLength: found.text_length, value: item?.text ?? ""});
  return el("form", {className: "stack", onsubmit: (event) => {
    event.preventDefault();
    guard(async () => {
      await api(item ? `board/${encodeURIComponent(item.id)}` : "board", {section: where.value, title: title.value.trim(), text: words.value.trim(), when: when.value.trim()});
      await show("board");
    });
  }},
    el("label", {}, "分區", where),
    el("label", {}, `名稱（最多 ${found.title_length} 個字）`, title),
    el("label", {}, `一句話（最多 ${found.text_length} 個字）`, words),
    el("label", {}, `預計時間（可以留空，最多 ${found.when_length} 個字）`, when),
    el("div", {className: "toolbar"}, el("button", {type: "submit"}, item ? "儲存" : "新增"), item ? button("取消", () => show("board")) : ""));
}

// The titles of the parts, each with its own button.
const boardTitles = (found) => found.sections.map((part) => {
  const title = el("input", {type: "text", required: true, maxLength: found.part_length, value: part.title});
  return el("form", {className: "toolbar", onsubmit: (event) => {
    event.preventDefault();
    guard(() => change(`board-parts/${encodeURIComponent(part.id)}`, null, {title: title.value.trim()}));
  }}, title, el("button", {type: "submit"}, "改名稱"));
});

DESK.first.board = "樂園公告欄";
DESK.loaders.board = () => api("board");
DESK.drawers.board = (found, filter) => {
  const count = found.sections.reduce((sum, part) => sum + part.items.length, 0);
  const move = (item, way, label, off) => off ? "" : button(label, () => change(`board/${encodeURIComponent(item.id)}/${way}`, null));
  return [
    heading("樂園公告欄", `${count}／${found.most} 項`, {}, "所有人都看得到，請只寫可以公開的事"),
    el("p", {}, found.open ? "公告欄開著，改了之後，開著的網頁約 15 秒會更新。" : "公告欄目前關著，網頁上看不到。可以先寫好，再到「開關與公告」打開。"),
    el("p", {}, "別人出的點子，請用自己的話重寫：不要直接貼留言，也不要寫留言者的名字。這裡寫的每一句，AI 都會當成樂園說的話來讀。"),
    ...found.sections.map((part) => section(part.title, part.items.length ? "" : el("p", {}, "這一區沒有東西。"),
      ...part.items.map((item, at) => el("div", {className: "current"}, ...filter.edit === item.id ? [boardForm(found, item, part.id)] : [
        el("strong", {}, plain(item.title)), el("p", {}, plain(item.text)), small(item.when ? `預計時間：${plain(item.when)}` : "", `${time(item.updated)} 更新`),
        el("div", {className: "toolbar"}, button("修改", () => show("board", {edit: item.id})), move(item, "up", "往前移", at === 0), move(item, "down", "往後移", at === part.items.length - 1),
          button("刪除", () => change(`board/${encodeURIComponent(item.id)}/delete`, ["刪除這一項？", [`「${plain(item.title)}」會從網頁上消失。`, "不能復原，操作紀錄裡會留下原來的內容。"], "刪除"]), "danger")),
      ])))),
    filter.edit ? "" : section("新增一項", boardForm(found)),
    filter.edit ? "" : section("分區的名稱", ...boardTitles(found)),
  ];
};
