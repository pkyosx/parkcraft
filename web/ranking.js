const state = {games: [], game: null, ranking: null, avatar: ""};

const AVERAGE = {armies: "平均得分", hearts: "平均得分", ninetynine: "平均撐過幾人", football: "平均進球"};
const PAIRS = {armies: "兩軍大戰全隊一起算輸贏，和對面每一位兩兩比較。", hearts: "傷心小棧把同桌的四位兩兩比較，得分低的算贏。", ninetynine: "九九把同桌的四位兩兩比較，撐得比較久的算贏。"};
const day = (time) => time ? new Date(time).toLocaleDateString("zh-TW") : "";
const tag = (text) => el("span", {className: "tag"}, text);
const versionName = (number) => `第\u00a0${number}\u00a0版`;
const joined = (...parts) => parts.filter(Boolean).join(" · ");
const tally = ({wins, draws, losses}) => `${wins}／${draws}／${losses}`;
const placeOf = ({house, rank, rank_worst: worst}) => house ? "基準" : !rank ? "—" : rank === worst ? String(rank) : `${rank}–${worst}`;
const tags = (entry) => [entry.house ? tag("樂園") : "", entry.disabled ? tag("已停用") : ""];

function ratingCell({rating, uncertainty, house}) {
  return el("td", {}, String(Math.round(rating)), el("small", {}, house ? "固定" : `±${Math.round(uncertainty)}`));
}

function drawRanking() {
  const {standings, matches_for_a_place: enough} = state.ranking;
  const ranked = (entry) => entry.rank === null && !entry.house ? 1 : 0;
  const rows = [...standings].sort((a, b) => ranked(a) - ranked(b) || b.rating - a.rating);
  select("ranking").replaceChildren(
    el("h2", {}, state.game.rules.title),
    el("p", {}, `積分看現場賽的勝負：贏過積分高的對手加得多，贏過積分低的加得少。${PAIRS[state.game.kind] ?? ""}更新程式後積分會延續。`),
    el("p", {}, `小字是 95% 誤差範圍，打越多場越準。名次寫成範圍時，表示和相鄰的旅客分不出誰比較強。打滿 ${enough} 場才排名次，在那之前先列暫時名次，只看目前積分，還會大幅變動。樂園選手的積分固定，當作比較的基準，不占名次。`),
    standings.length ? table(["名次", "旅客", "場數", "勝／和／敗", "積分"], rows.map((entry) => {
      const open = el("button", {type: "button", className: "link"}, entry.name);
      open.dataset.avatar = entry.id;
      open.setAttribute("aria-pressed", String(state.avatar === entry.id));
      open.onclick = () => choose(entry.id);
      return [
        el("td", {}, placeOf(entry)),
        el("td", {className: "text"}, open, ...tags(entry), el("small", {}, joined(!entry.house && entry.author?.name !== entry.name && entry.author?.name, !entry.house && modelName(entry), !entry.house && versionName(entry.version))),
          entry.provisional && !entry.disabled ? el("small", {className: "pending"}, `${entry.rank_so_far ? `暫時第 ${entry.rank_so_far} 名` : "場數不足"}，還差 ${entry.needed} 場`) : ""),
        el("td", {}, String(entry.matches)),
        el("td", {}, entry.matches ? tally(entry) : "—"),
        ratingCell(entry),
      ];
    })) : el("p", {}, "還沒有旅客參加。"),
  );
}

function drawAvatar() {
  const entry = state.ranking.standings.find((item) => item.id === state.avatar);
  const panel = select("avatar");
  panel.hidden = !entry;
  if (!entry) return;
  const close = el("button", {type: "button"}, "關閉");
  close.onclick = () => choose("");
  const nameOf = (id) => state.ranking.standings.find((item) => item.id === id)?.name ?? id;
  const versions = [...(entry.versions ?? [])].sort((a, b) => b.version - a.version);
  const opponents = [...(entry.opponents ?? [])].sort((a, b) => b.matches - a.matches);
  const replay = (match, label) => match ? el("a", {href: `/watch?match=${encodeURIComponent(match)}`}, label) : "";
  panel.replaceChildren(
    el("div", {className: "panel-head"}, el("h2", {tabIndex: -1}, entry.name, ...tags(entry)), close),
    entry.style ? el("p", {}, `打法：${entry.style}`) : "",
    el("h3", {}, "各版本戰績"),
    ...(versions.length ? [
      el("p", {}, "各版本遇到的對手不同，勝場多寡不能直接比較。積分沿用，不分版本。"),
      table(["版本", "場數", "勝／和／敗", AVERAGE[state.game.kind] ?? "平均棋子"], versions.map((version) => [
        el("td", {className: "text"}, `${versionName(version.version)}${version.current ? "（目前）" : ""}`,
          el("small", {}, joined(!entry.house && modelName(version), day(version.uploaded))),
          version.faults ? el("small", {className: "pending"}, `${version.faults} 個回合出錯或超出上限`) : ""),
        el("td", {}, String(version.matches)),
        el("td", {}, version.matches ? tally(version) : "—"),
        el("td", {}, version.matches ? version.average_score.toFixed(2) : "—"),
      ])),
    ] : [el("p", {}, "還沒有打完的比賽。")]),
    ...(opponents.length ? [
      el("h3", {}, "遇過的對手"),
      el("p", {}, "包含所有版本的比賽。場數少時，勝率高不代表比較強。"),
      table(["對手", "場數", "勝／和／敗", "勝率", "回放"], opponents.map((row) => [
        el("td", {className: "text"}, nameOf(row.id)),
        el("td", {}, String(row.matches)),
        el("td", {}, tally(row)),
        el("td", {}, percent(row.win_rate)),
        el("td", {}, replay(row.match, "看一場"), row.lost_match && row.lost_match !== row.match ? el("div", {}, replay(row.lost_match, "看輸的一場")) : ""),
      ])),
    ] : []),
  );
}

const addressOf = (avatar) => "?" + new URLSearchParams({game: state.game.id, ...(avatar && {avatar})});

function draw() {
  drawRanking();
  drawAvatar();
}

function show(avatar) {
  const left = state.avatar;
  state.avatar = avatar;
  draw();
  // Drawing replaced the button that had the focus.
  if (avatar) {
    select("avatar").scrollIntoView();
    select("avatar").querySelector("h2").focus({preventScroll: true});
  } else if (left) select("ranking").querySelector('[data-avatar="' + CSS.escape(left) + '"]')?.focus();
}

/** Opening the data adds one step to the history, so that going back closes it. */
function choose(avatar) {
  if (!avatar && history.state?.opened) { history.back(); return; }
  if (avatar && !state.avatar) history.pushState({opened: true}, "", addressOf(avatar));
  else history.replaceState(history.state, "", addressOf(avatar));
  show(avatar);
}

async function openGame(game, avatar = "") {
  select("games").replaceChildren(...state.games.map((item) => {
    const tab = el("button", {type: "button"}, item.rules.title);
    tab.setAttribute("aria-pressed", String(item.id === game.id));
    tab.onclick = () => guard(() => openGame(item));
    return tab;
  }));
  select("ranking").hidden = select("avatar").hidden = true;
  Object.assign(state, {ranking: await json("/api/ranking/" + encodeURIComponent(game.id)), game, avatar});
  select("ranking").hidden = false;
  const known = state.ranking.standings.some((entry) => entry.id === avatar) ? avatar : "";
  history.replaceState(known ? history.state : null, "", addressOf(known));
  show(known);
}

function openAddress() {
  const query = new URLSearchParams(location.search);
  const wanted = state.games.find((game) => game.id === query.get("game")) ?? state.games.find((game) => game.id === "reversi") ?? state.games[0];
  const avatar = query.get("avatar") ?? "";
  if (wanted !== state.game) return openGame(wanted, avatar);
  show(avatar);
}

addEventListener("popstate", () => guard(openAddress));

guard(async () => {
  const {games, unopened} = await json("/api/lobby");
  state.games = games.filter(({id}) => !unopened.includes(id));
  await openAddress();
});
