const $ = (id) => document.getElementById(id);
const when = (value) => new Date(value).toLocaleString("zh-TW", {timeZone: "Asia/Taipei", dateStyle: "short", timeStyle: "short", hour12: false});
const lengthOf = (text) => [...text.trim()].length;
let limit = 500;
// Read off the page, so that it always goes with the words that were shown.
const notice = document.querySelector("[data-notice]")?.dataset.notice ?? "";

function el(tag, props, ...children) {
  const node = Object.assign(document.createElement(tag), props);
  node.append(...children);
  return node;
}

async function post(path, body) {
  try {
    const answer = await fetch(`/api/letters${path}`, {method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify(body)});
    const found = await answer.json();
    return {ok: answer.ok, text: found.text ?? "沒有成功，請稍後再試。", found};
  } catch {
    return {ok: false, text: "沒有連上，請檢查網路後再試。", found: {}};
  }
}

/** Everything is put in as text, so that an address never turns into a link. */
function card(letter, code, gone) {
  const problem = el("p", {role: "status"});
  let sure = false;
  const button = el("button", {type: "button"}, "刪除這則");
  button.addEventListener("click", async () => {
    if (!sure) {
      sure = true;
      button.textContent = "確定刪除？回覆也會一起刪";
      return;
    }
    button.disabled = true;
    const {ok, text} = await post("/delete", {id: letter.id, code});
    if (ok) return gone();
    button.disabled = false;
    problem.textContent = text;
  });
  return el("article", {},
    el("small", {}, `${when(letter.at)} 送出`), el("blockquote", {}, letter.text),
    ...(letter.replies ?? []).map((reply) => el("div", {className: "reply"}, el("small", {}, `${when(reply.at)} 管理者回覆`), el("blockquote", {}, reply.text))),
    el("p", {}, letter.done ? "已處理完，90 天後自動刪除。" : letter.replies ? "還在處理。" : "還沒有回覆。"), button, problem);
}

async function load() {
  let found;
  try {
    const answer = await fetch("/api/letters");
    if (!answer.ok) throw new Error(String(answer.status));
    found = await answer.json();
  } catch {
    $("letters").replaceChildren(el("p", {}, "暫時讀不到，請重新整理。"));
    return;
  }
  limit = found.limit;
  $("write").hidden = !found.open;
  $("closed").hidden = found.open;
  $("help").hidden = false;
  $("help").textContent = `這裡不會馬上有人看。如果你心裡很難受，可以打 ${found.line} 安心專線，免付費，24 小時都能打；有立即的危險，請打 ${found.emergency}。`;
  $("letters").replaceChildren(...found.letters.length ? found.letters.map((letter) => card(letter, "", load)) : [el("p", {}, "這個瀏覽器沒有送出過，或已經刪除。")]);
  count();
}

function count() {
  const n = lengthOf($("text").value);
  $("count").textContent = `${n}／${limit} 字`;
  $("count").classList.toggle("over", n > limit);
}

$("text").addEventListener("input", count);
$("write").addEventListener("submit", async (event) => {
  event.preventDefault();
  const button = event.submitter ?? $("write").querySelector("button");
  button.disabled = true;
  $("message").textContent = "送出中…";
  const {ok, text, found} = await post("", {text: $("text").value, notice});
  button.disabled = false;
  $("message").textContent = ok ? "已送出。" : text;
  if (!ok) return;
  $("text").value = "";
  $("secret").textContent = found.code;
  $("copy").textContent = "複製";
  $("code").hidden = false;
  $("code").scrollIntoView({block: "nearest"});
  await load();
});
$("copy").addEventListener("click", async () => {
  try {
    await navigator.clipboard.writeText($("secret").textContent);
    $("copy").textContent = "已複製";
  } catch {
    getSelection().selectAllChildren($("secret"));
    $("copy").textContent = "請自己複製選起來的字";
  }
});
$("find").addEventListener("submit", async (event) => {
  event.preventDefault();
  const code = $("typed").value;
  const {ok, text, found} = await post("/find", {code});
  $("missing").textContent = ok ? "" : text;
  $("found").replaceChildren(...ok ? [card(found.letter, code, () => { $("found").replaceChildren(); $("missing").textContent = "已刪除。"; load(); })] : []);
});
load();
