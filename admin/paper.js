// The newspaper of the island. The server checks every quote; a reviewer agrees to the
// text and the video by the hash that is shown here. All words are shown as plain text.
const PAPER_STATES = {draft: ["草稿", "pending"], published: ["刊出中", "ok"], withdrawn: ["已撤下", "alert"], broken: ["檔案讀不出來", "alert"]};

const paperState = (status) => tag(...PAPER_STATES[status] ?? [plain(status)]);
const paperPath = (item) => `paper/${encodeURIComponent(item.paper.issue)}`;

const doubtText = (quote) => `第 ${quote.n} 句：最近提到的${quote.nearest ? `是${plain(quote.nearest)}` : "名字分不出是哪一位"}，稿子寫的是${plain(quote.speaker)}`;

// Where the text names somebody else last, a person has to tick each quote. The ticks are
// for the words as they were sent: any change takes them away.
function handInForm() {
  const words = el("textarea", {rows: 8, required: true, spellcheck: false}), doubts = el("div", {className: "stack"});
  let ticks = [], of = "";
  const ask = (found = [], hash = "") => {
    of = hash;
    ticks = found.map((quote) => [quote.n, el("input", {type: "checkbox"})]);
    doubts.replaceChildren(...found.length ? [el("p", {className: "warn"}, "這幾句要逐句確認說話的人。請讀過那一段再勾，全部勾好後再按「交稿」。確認會留在操作紀錄。"),
      ...found.map((quote, index) => el("label", {className: "tick"}, ticks[index][1], doubtText(quote)))] : []);
  };
  const form = el("form", {className: "stack"}, el("label", {}, "一期的 JSON", words),
    small("期數、狀態和時間由伺服器填，日期看編號的開頭。編號（lead.id）相同會換掉原來那一期的內容；不同的話，會換掉還沒刊出過的草稿。"), doubts, el("div", {className: "toolbar"}, el("button", {type: "submit"}, "交稿")));
  words.oninput = () => ask();
  form.onsubmit = (event) => {
    event.preventDefault();
    guard(async () => {
      if (ticks.some(([, box]) => !box.checked)) throw new Error("還有引用沒有確認說話的人。");
      const sent = words.value;
      try {
        await api(ticks.length ? "paper?" + new URLSearchParams([["of", of], ...ticks.map(([n]) => ["confirm", n])]) : "paper", new Blob([sent]));
      } catch (error) {
        if (words.value === sent) ask(error.doubts ?? [], error.of);
        throw error;
      }
      const {issues} = await api("paper");
      const item = issues.find(({id}) => id === JSON.parse(sent).lead.id);
      await show("paper", item ? {issue: item.issue} : {});
      select("message").textContent = "已收下。還沒刊出，請看過內容。";
    });
  };
  return form;
}

function mediaForm(item, {video_size: video, poster_size: poster}) {
  const file = el("input", {type: "file", accept: "video/mp4,image/png,image/jpeg", required: true});
  const form = el("form", {className: "stack"}, el("label", {}, "選影片或封面", file), small(`影片 mp4 最大 ${size(video)}，封面 PNG 或 JPEG 最大 ${size(poster)}。兩個都要有才能刊出。新的會換掉舊的。`), el("div", {className: "toolbar"}, el("button", {type: "submit"}, "上傳")));
  form.onsubmit = (event) => {
    event.preventDefault();
    guard(async () => {
      const [chosen] = file.files;
      // The server may hang up on a file that is too large before its reason arrives.
      if (chosen.size > (chosen.type.startsWith("image/") ? poster : video)) throw new Error("檔案太大了。");
      const send = form.querySelector("button");
      Object.assign(send, {disabled: true, textContent: "上傳中…"});
      try {
        await api(`${paperPath(item)}/media`, chosen);
      } finally {
        Object.assign(send, {disabled: false, textContent: "上傳"});
      }
      await show(state.view, state.filter);
    });
  };
  return form;
}

async function publishPaper(item, reviewer) {
  const agreed = await confirmed(`放上第 ${item.paper.issue} 期？`, [
    "所有觀眾馬上看得到文字，有影片的話也看得到影片。",
    "放上時會再查一次引用和居民，有一項不行就不會刊出。",
    `內容的雜湊值是 ${item.hash}，要和 ${reviewer} 看過的那份相同。`,
    "下面的訊息編號只是紀錄，系統不會查證。請自己先確認真的有這則訊息。",
  ], "放上", undefined, {label: `${reviewer} 同意刊出的訊息編號`, maxLength: 100});
  if (agreed === false) return;
  await api(`${paperPath(item)}/publish`, {hash: item.hash, agreed});
  await show(state.view, state.filter);
}

function drawPaper(item, about) {
  const {paper} = item, {lead} = paper, out = paper.status === "published";
  const fact = (title, ...content) => [el("dt", {}, title), el("dd", {className: "wrap"}, ...content)];
  const file = (found) => found ? [`${(found.size / 2 ** 20).toFixed(1)} MB`, small(`SHA-256 ${plain(found.sha256)}`)] : ["沒有"];
  const source = `/admin/api/${paperPath(item)}/`;
  return [
    el("div", {className: "panel-head"}, el("div", {}, el("h2", {}, `小報第 ${paper.issue} 期`), el("p", {}, plain(paper.date))), el("div", {className: "toolbar"}, button("回清單", () => show("paper")))),
    el("div", {className: "tags"}, paperState(paper.status)),
    item.fault && !out ? el("p", {className: "warn"}, `現在不能放上：${plain(item.fault)}`) : "",
    section("讀者看到的文字", el("blockquote", {}, plain(item.text)), el("dl", {className: "facts"},
      ...fact("大銀幕標題", plain(lead.screen_title)), ...fact("新聞點", plain(lead.news_point)), ...fact("記者", plain(lead.reporter_name)),
      ...fact(plain(paper.editor.name), plain(paper.editor.comment)),
      ...(paper.others ?? []).flatMap((other) => fact("其他篇", plain(other.title), small(plain(other.reporter_name), plain(other.why_not)))))),
    section("檢查", el("dl", {className: "facts"},
      ...fact("內容的 SHA-256", item.hash), ...fact("引用", `伺服器比對過，警察也讀過，${time(item.review.quotes_checked_at)}`), ...item.doubts?.length ? fact("人工確認說話的人", ...item.doubts.map((quote) => el("div", {}, doubtText(quote)))) : [], ...fact("同意刊出", item.agreed ? `${plain(item.agreed)}，${time(item.review.safety_checked_at)}（系統沒有查證）` : "還沒有"),
      ...fact("刊出", time(paper.published_at)), ...item.withdrawn_at ? fact("撤下", time(item.withdrawn_at)) : [])),
    section("影片", el("dl", {className: "facts"}, ...fact("影片", ...file(item.video)), ...fact("封面", ...file(item.poster))),
      item.poster ? el("img", {className: "preview", src: `${source}poster?${item.poster.sha256}`, alt: "封面"}) : "",
      item.video ? el("video", {className: "preview", src: `${source}video?${item.video.sha256}`, controls: true, preload: "none"}) : "",
      out ? el("p", {}, "刊出中不能換影片或封面，要先撤下。") : mediaForm(item, about),
      !out && (item.video || item.poster) ? button("拿掉影片和封面", () => change(`${paperPath(item)}/media/remove`, ["拿掉影片和封面？", ["檔案會從伺服器刪除，不能復原。"], "拿掉"]), "danger") : ""),
    el("div", {className: "toolbar"}, out ? button("撤下", () => change(`${paperPath(item)}/withdraw`, [`撤下第 ${paper.issue} 期？`, [
      "文字、影片和封面馬上一起從網頁消失，網頁會寫這一期已經下架。", "不會自動放回來，要由人重新放上。",
    ], "撤下"]), "danger") : button("放上", () => publishPaper(item, about.reviewer))),
  ];
}

DESK.first.paper = "島上小報";
DESK.loaders.paper = async ({issue}) => {
  const [about, item] = await Promise.all([api("paper"), issue ? api(`paper/${encodeURIComponent(issue)}`) : null]);
  return {about, item};
};
DESK.drawers.paper = ({about, item}) => item ? drawPaper(item, about) : [
  heading("島上小報", `共 ${about.issues.length} 期`, {}, "引用被收回，或報導裡的居民入獄、停用時，會自動撤下"),
  about.issues.length ? wide(["期數", "標題", "狀態"], about.issues.map((row) => [
    text(button(`第 ${row.issue} 期`, () => show("paper", {issue: row.issue}), "link"), small(plain(row.date))),
    el("td", {className: "text wrap"}, plain(row.title)), text(paperState(row.status)),
  ])) : el("p", {className: "empty"}, "還沒有小報。"),
  section("交稿", handInForm()),
];
