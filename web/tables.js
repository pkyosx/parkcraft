const select = (id) => document.getElementById(id);

function el(tag, props = {}, ...children) {
  const node = Object.assign(document.createElement(tag), props);
  node.append(...children.filter((child) => child !== undefined && child !== ""));
  return node;
}

// Names are chosen by the entrants. Direction marks in one would also turn the text around it.
const withoutDirectionMarks = (key, value) => typeof value === "string" ? value.replace(/[\u061c\u200e\u200f\u202a-\u202e\u2066-\u2069]/g, "") : value;

// A downloaded replay carries its matches in window.archive instead of asking a server.
async function json(url) {
  if (window.archive) {
    const found = url === "/api/lobby" ? archive : archive.matches.find((item) => item.id === decodeURIComponent(url.split("/").at(-1)));
    if (!found) throw new Error("這份檔案裡沒有這場比賽");
    return found;
  }
  const response = await fetch(url);
  if (response.status === 503 && (await response.json().catch(() => null))?.error === "park_full") throw new Error("現在觀眾滿了，請過幾分鐘再來。這一頁會自動再試。");
  if (!response.ok) throw new Error("目前讀不到資料");
  return JSON.parse(await response.text(), withoutDirectionMarks);
}

const percent = (value) => `${(100 * value).toFixed(1)}%`;

function modelName({model = "", effort = ""}) {
  const capital = (word) => word.charAt(0).toUpperCase() + word.slice(1);
  const name = model.replace(/^claude-([a-z]+)-(\d+)-(\d+)$/, (_, family, major, minor) => `${capital(family)} ${major}.${minor}`).replace(/^gpt-([\d.]+)-([a-z]+)$/, (_, version, family) => `GPT-${version} ${capital(family)}`);
  return name && effort ? `${name} ${capital(effort)}` : name;
}

// Wilson 95% interval: it stays honest at 0% and 100%, where a plain margin is zero.
// Matches on one opening or deal go together, so they count for less than independent ones,
// but never for less than one per opening or deal. Keep in step with interval in ladder.go.
function rateRange(rate, matches, margin, seats = 2) {
  const z = 1.96;
  const independent = Math.max(matches / seats, margin ? Math.min(matches, rate * (1 - rate) * (z / margin) ** 2) : 0);
  const scale = 1 + z * z / independent;
  const middle = (rate + z * z / (2 * independent)) / scale;
  const reach = z * Math.sqrt(rate * (1 - rate) / independent + z * z / (4 * independent * independent)) / scale;
  return [middle - reach, middle + reach];
}

// The places each row could hold, given that rows with overlapping ranges cannot be told apart.
function placesOf(ranges, lowerWins = false) {
  const better = ([low, high], [otherLow, otherHigh]) => lowerWins ? high < otherLow : low > otherHigh;
  return ranges.map((own) => {
    const first = 1 + ranges.filter((other) => better(other, own)).length;
    const last = ranges.length - ranges.filter((other) => better(own, other)).length;
    return first === last ? String(first) : `${first}–${last}`;
  });
}

function table(headings, rows) {
  const text = new Set(["腳本", "化身", "旅客", "對手", "版本", "AI", "比賽", "狀態", "玩家", "時間", "最近活動", "排入時間", "來源", "最近 24 小時", "第一次出現", "最後出現", "操作", "對象", "訊息", "遊戲"]);
  const head = el("tr", {}, ...headings.map((label) => el("th", {scope: "col", className: text.has(label) ? "text" : label === "名次" ? "rank" : ""}, label)));
  return el("table", {}, el("thead", {}, head), el("tbody", {}, ...rows.map((cells) => el("tr", {}, ...cells))));
}

async function guard(action) {
  try {
    select("message").textContent = "";
    await action();
  } catch (error) {
    select("message").textContent = error.message;
  }
}
