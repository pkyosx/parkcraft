// Asks once what somebody wants to be called, after the first cheer or guess in a match.
// The front page and the map only greet those who have been asked.
(() => {
  const map = document.getElementById("grid") ?? document.getElementById("world");
  if (map && window.top !== window) return;
  const LATER = "octopark-name-later";
  const later = () => { try { return localStorage.getItem(LATER); } catch { return null; } };
  const box = Object.assign(document.createElement("section"), {className: "name-card"});
  box.setAttribute("aria-label", "你的名字");
  box.dataset.on = map ? map.id === "world" ? "world" : "map" : "match";
  box.setAttribute("aria-live", "polite");
  let name = "", limit = 20, removed = false;

  function el(tag, props, ...children) {
    const node = Object.assign(document.createElement(tag), props);
    node.append(...children);
    return node;
  }
  function chip() {
    if (!map) return box.remove();
    document.body.append(box);
    const button = el("button", {type: "button", onclick: () => ask(true)}, name ? "改名" : "取個名字");
    box.replaceChildren(el("div", {className: "hello"}, ...name ? [el("span", {}, `你好，${name}`)] : [], button));
  }
  function ask(wanted, thanks = "") {
    const field = el("input", {value: name, autocomplete: "nickname", enterKeyHint: "done", required: true});
    const problem = el("p", {}), save = el("button", {type: "submit"}, "就用這個名字");
    problem.setAttribute("role", "status");
    if (removed) problem.textContent = "你的名字已移除，請重新取一個。";
    const leave = el("button", {type: "button", onclick: () => {
      try { localStorage.setItem(LATER, removed ? "removed" : "yes"); } catch { /* Private windows may refuse. */ }
      chip();
    }}, name ? "不改了" : "先不取名");
    const form = el("form", {}, el("label", {}, name ? "換個名字" : `${thanks}要怎麼稱呼你？`, field), problem, el("div", {}, save, leave),
      el("small", {}, "別用真名或聯絡方式。我們會記下名字、瀏覽器識別碼和 IP；名字和識別碼隨時可以刪除，IP 會另外保留一段時間。", el("a", {href: "/privacy", target: map ? "" : "_blank"}, "詳細說明")));
    form.addEventListener("submit", async (event) => {
      event.preventDefault();
      const wish = field.value.trim();
      if (!wish || [...wish].length > limit) { problem.textContent = `名字要 1 到 ${limit} 個字。`; return; }
      save.disabled = true;
      problem.textContent = "";
      try {
        const answer = await fetch("/api/viewer/name", {method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify({name: wish})});
        const found = await answer.json();
        if (answer.ok) {
          dispatchEvent(new CustomEvent("octopark-name", {detail: found.name}));
          // The map greets behind the window of the match.
          if (window.top !== window) window.top.dispatchEvent(new CustomEvent("octopark-name", {detail: found.name}));
          return;
        }
        problem.textContent = found.text ?? "沒有存好，請再試一次。";
      } catch {
        problem.textContent = "沒有連上，請再試一次。";
      }
      save.disabled = false;
    });
    box.replaceChildren(form);
    // Nobody asked for the first one, so it must not take the keyboard away.
    if (wanted) field.focus();
  }
  // The chat of a match tells of a new name the same way.
  addEventListener("octopark-name", ({detail}) => { name = detail; removed = false; chip(); });
  const known = () => fetch("/api/viewer").then((answer) => answer.json()).then((found) => {
    ({name, limit, removed} = found);
    return found.open;
  }).catch(() => false /* The page works without a name. */);
  if (map) known().then((open) => { if (open && (name || removed || later())) chip(); });
  else addEventListener("octopark-acted", async ({detail}) => {
    if (!await known() || name || later() === (removed ? "removed" : "yes")) return;
    ask(false, detail);
    document.body.append(box);
  }, {once: true});
})();
