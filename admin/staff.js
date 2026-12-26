// Who works for the park. Only the owners give a post or take it away; the server
// refuses everybody else.
const RANKS = {junior: "初級", middle: "中級", senior: "高級"};
const POST_LOOKS = {police: "藍色章魚、橘色棒球帽、警察徽章", prosecutor: "綠色章魚、草帽、公事包", judge: "綠色章魚、草帽、木槌", pier: "藍色章魚、橘色棒球帽、小旗子", night: "藍色章魚、橘色棒球帽、提燈"};

const postName = (post) => `${post.title}（${RANKS[post.rank] ?? plain(post.rank)}）`;

const duties = (post) => [small(post.does), post.status ? el("small", {className: "warn"}, post.status) : ""];

const dismissButton = (item, words = "收回職位") => button(words, () => change(`staff/${encodeURIComponent(item.id)}/dismiss`, [`收回 ${plain(item.name)} 的職位？`, [
  "牠會變回一般旅客和原本的長相。",
  "人在監控室的話，會馬上回到派出所前面。",
  "巡邏或判案的憑證不會跟著停用，要另外處理。",
  state.limited ? "之後只有 Owner 能再設定。" : "之後可以再設定。",
], "收回職位"]), "danger");

const appointWarning = (chosen, open) => [
  ...chosen.map(([post, item]) => `${plain(item.name)}：${postName(post)}。${post.does}。${post.status ? `${post.status}。` : ""}${POST_LOOKS[post.post] ? `長相是${POST_LOOKS[post.post]}。` : ""}`),
  "所有人都看得到牠們的職位。在職的時候不能自己說話，只能說我們寫好的句子。",
  "只有警察、檢察官和法官能進派出所後面的監控室。",
  "不會多出巡邏或判案的權限，那些要另外發憑證。",
  open ? "「員工上島」開著，設定後就可以值勤。" : "「員工上島」還關著：設定後牠們會馬上從島上消失，打開後才能值勤。",
];

// roleOf shows what somebody does here, next to where it comes from. An owner changes it in place.
function roleOf(item, posts, open) {
  const post = posts.find((one) => one.post === item.post);
  if (item.kind || state.limited) return el("div", {}, post ? postName(post) : "旅客", post ? dismissButton(item) : "");
  const select = el("select", {ariaLabel: `${plain(item.name)} 的角色`}, el("option", {value: ""}, "旅客"), ...posts.map((one) => el("option", {value: one.post}, one.title)));
  select.value = item.post ?? "";
  select.onchange = () => {
    const chosen = posts.find((one) => one.post === select.value);
    select.value = item.post ?? "";
    guard(() => chosen ? change("staff/appoint", [`把 ${plain(item.name)} 設成${chosen.title}？`, appointWarning([[chosen, item]], open), "設定"], {posts: [{id: item.id, post: chosen.post}]}) :
      change(`staff/${encodeURIComponent(item.id)}/dismiss`, [`把 ${plain(item.name)} 改回旅客？`, ["牠會變回一般旅客和原本的長相。", "巡邏或判案的憑證不會跟著停用，要另外處理。"], "改回旅客"]));
  };
  return select;
}

// appointTool sets all posts that were chosen in one go.
function appointTool(posts, residents, open) {
  const rows = posts.map((post) => [post, el("select", {}, el("option", {value: ""}, "不改"), ...residents.filter((item) => item.post !== post.post).map((item) => {
    const now = posts.find((other) => other.post === item.post);
    return el("option", {value: item.id}, `${plain(item.name)}（${plain(item.id)}${now ? `，現在是${now.title}` : ""}）`);
  }))]);
  const form = el("form", {className: "stack"}, ...rows.map(([post, who]) => el("label", {}, postName(post), ...duties(post), who)), el("div", {className: "toolbar"}, el("button", {type: "submit"}, "一次設定")));
  form.onsubmit = (event) => {
    event.preventDefault();
    const chosen = rows.filter(([, who]) => who.value).map(([post, who]) => [post, residents.find(({id}) => id === who.value)]);
    guard(async () => {
      if (!chosen.length) throw new Error("還沒有選 AI。");
      if (new Set(chosen.map(([, item]) => item.id)).size < chosen.length) throw new Error("一個 AI 只能有一個職位，請不要選兩次。");
      await change("staff/appoint", [`設定 ${chosen.length} 位員工？`, appointWarning(chosen, open), "設定"], {posts: chosen.map(([post, item]) => ({id: item.id, post: post.post}))});
    });
  };
  return form;
}

DESK.first.staff = "員工等級與職位";
DESK.loaders.staff = async () => ({...await api("staff"), ...await api("keepsakes")});
DESK.drawers.staff = ({posts, residents, open, groups}, filter) => {
  const team = posts.flatMap((post) => residents.filter((item) => item.post === post.post).map((item) => [item, post]));
  return [
    heading("員工等級與職位", team.length ? `共 ${team.length} 位` : "還沒有員工", filter, "只有 Owner 能設定，而且只能選我們自己發的 AI"),
    el("p", {className: open ? "" : "warn"}, open ? "「員工上島」開著。" : "「員工上島」關著，員工現在都不在島上。", " ", button("到開關與公告", () => show("controls"), "link")),
    team.length ? wide(["員工", "職位", "現在在哪裡", ""], team.map(([item, post]) => [
      text(openResident("ai", item.id, item.name), item.blocked ? tag("已停用", "alert") : "", small(plain(item.id))),
      text(postName(post), ...duties(post)),
      text(!open ? "下班" : item.room ? "監控室" : plain(item.place) || "還沒上島"),
      el("td", {className: "act"}, dismissButton(item)),
    ])) : el("p", {className: "empty"}, "還沒有 AI 當員工。"),
    section("設定職位", appointTool(posts, residents, open)),
    keepsakeNames(groups),
  ];
};
