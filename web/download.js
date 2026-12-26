// Names come from the entrants. In a file name only plain letters, digits and a few
// marks are kept: no separators, reserved or invisible characters. Four long names
// have to stay under the 255 bytes a file system allows.
function fileName(match, title, extension) {
  const safe = (name) => [...String(name).normalize("NFC").replace(/[^\p{L}\p{M}\p{N}_ -]+/gu, " ").replace(/\s+/g, " ").trim()].slice(0, match.players.length > 2 ? 9 : 20).join("").trim() || "選手";
  const day = new Date(match.started_at);
  const date = [day.getFullYear(), day.getMonth() + 1, day.getDate()].map((part) => String(part).padStart(2, "0")).join("-");
  return `八爪樂園_${safe(title)}_${match.players.map(safe).join("-對-")}_${date}.${extension}`.replaceAll(" ", "-");
}

function save(name, type, content) {
  const url = URL.createObjectURL(new Blob([content], {type}));
  const link = el("a", {href: url, download: name});
  document.body.append(link);
  link.click();
  link.remove();
  setTimeout(() => URL.revokeObjectURL(url), 60000);
}

async function source(path) {
  const response = await fetch(path);
  if (!response.ok) throw new Error("下載失敗，請稍後再試");
  return response.text();
}

async function offlinePage(match, game) {
  const page = new DOMParser().parseFromString(await source("/watch"), "text/html");
  for (const node of page.querySelectorAll("[data-online]")) node.remove();
  page.querySelector(".brand").removeAttribute("href");
  const title = game.rules.title;
  page.title = `${title}：${match.players.join(" 對 ")} · 八爪樂園 ParkCraft`;
  const style = page.createElement("style");
  style.textContent = await source("/style.css");
  page.querySelector('link[rel="stylesheet"]').replaceWith(style);
  const scripts = [...page.querySelectorAll("script[src]")];
  const data = {games: [{id: match.game, version: match.version, kind: game.kind, rules: {...match.rules, title}}], matches: [match]};
  const archive = page.createElement("script");
  archive.textContent = `window.archive = ${JSON.stringify(data).replaceAll("<", "\\u003c")};`;
  scripts[0].before(archive);
  for (const script of scripts) {
    const inline = page.createElement("script");
    inline.textContent = await source(script.getAttribute("src"));
    // Without a source, defer no longer applies, so the scripts go after the page.
    page.body.append(inline);
    script.remove();
  }
  return "<!doctype html>\n" + page.documentElement.outerHTML;
}

// Both files are made here from the public match, so the server does no extra work.
function downloadButtons(id, game) {
  const button = (label, run) => {
    const node = el("button", {type: "button"}, label);
    node.onclick = async () => {
      node.disabled = true;
      try {
        await run(await json("/api/matches/" + encodeURIComponent(id)));
        node.textContent = label;
      } catch {
        node.textContent = "下載失敗，再試一次";
      }
      node.disabled = false;
    };
    return node;
  };
  return [
    button("下載回放網頁", async (match) => save(fileName(match, game.rules.title, "html"), "text/html", await offlinePage(match, game))),
    button("下載比賽資料", (match) => save(fileName(match, game.rules.title, "json"), "application/json", JSON.stringify(match, null, 2))),
  ];
}
